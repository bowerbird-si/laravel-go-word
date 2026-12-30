package word

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
)

type element struct {
	kind                                     string
	start, end, parent                       int
	text                                     strings.Builder
	restart, continued, implicit, properties bool
}

func elements(data []byte) ([]*element, error) {
	var stack []int
	var list []*element
	err := walkXML(data, func(tok xml.Token, start, end int) error {
		switch v := tok.(type) {
		case xml.StartElement:
			parent := -1
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			kind := ""
			if v.Name.Space == wordNS {
				kind = v.Name.Local
			}
			if kind == "trPr" && parent >= 0 && list[parent].kind == "tr" {
				list[parent].properties = true
			}
			if kind == "vMerge" {
				for i := len(stack) - 1; i >= 0; i-- {
					r := list[stack[i]]
					if r.kind == "tr" {
						restart, explicit := false, false
						for _, a := range v.Attr {
							if a.Name.Space == wordNS && a.Name.Local == "val" {
								explicit = true
							}
							if a.Name.Space == wordNS && a.Name.Local == "val" && a.Value == "restart" {
								restart = true
							}
						}
						if restart {
							r.restart = true
						} else {
							r.continued = true
							r.implicit = r.implicit || !explicit
						}
						break
					}
				}
			}
			stack = append(stack, len(list))
			list = append(list, &element{kind: kind, start: start, parent: parent})
		case xml.EndElement:
			if len(stack) == 0 {
				return errors.New("word: unmatched end")
			}
			list[stack[len(stack)-1]].end = end
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if len(stack) > 0 && list[stack[len(stack)-1]].kind == "t" {
				for i := len(stack) - 2; i >= 0; i-- {
					p := list[stack[i]]
					if p.kind == "p" {
						p.text.Write(v)
						break
					}
				}
			}
		}
		return nil
	})
	return list, err
}
func (t *Template) repeat(start, end, from, to, count int, index bool, els []*element) error {
	key := t.stories[0]
	data := t.parts[key]
	unit := data[from:to]
	if count < 0 {
		count = 0
	}
	if count > 1000000 || len(unit) > 0 && count > (t.limits.EntryBytes-(len(data)-(end-start)))/len(unit) {
		return ErrLimit
	}
	nodes := 0
	for _, el := range els {
		if el.start >= from && el.end <= to {
			nodes++
		}
	}
	if nodes != 0 && count > 1000000/nodes {
		return ErrLimit
	}
	var buf bytes.Buffer
	buf.Write(data[:start])
	var positions []int
	if index && count > 0 {
		spans, e := spans(data)
		if e != nil {
			return e
		}
		for _, s := range spans {
			if s.start < from || s.end > to {
				continue
			}
			raw := string(data[s.start:s.end])
			at := 0
			for at < len(raw) {
				a := strings.Index(raw[at:], t.left)
				if a < 0 {
					break
				}
				a += at + len(t.left)
				b := strings.Index(raw[a:], t.right)
				if b < 0 {
					break
				}
				b += a
				at = b + len(t.right)
				if colon := strings.IndexByte(raw[a:b], ':'); colon >= 0 {
					b = a + colon
				}
				positions = append(positions, s.start-from+b)
			}
		}
	}
	if len(unit) > 0 {
		for i := 1; i <= count; i++ {
			suffix := "#" + strconv.Itoa(i)
			if len(unit)+len(positions)*len(suffix) > t.limits.EntryBytes-buf.Len() {
				return ErrLimit
			}
			cursor := 0
			for _, pos := range positions {
				buf.Write(unit[cursor:pos])
				buf.WriteString(suffix)
				cursor = pos
			}
			buf.Write(unit[cursor:])
		}
	}
	if len(data)-end > t.limits.EntryBytes-buf.Len() {
		return ErrLimit
	}
	buf.Write(data[end:])
	if _, e := spans(buf.Bytes()); e != nil {
		return e
	}
	t.parts[key] = buf.Bytes()
	return nil
}

// CloneBlock replaces the marker paragraphs and their contents with count copies.
// The boolean reports whether the block was found. Indexing turns x into x#1 in the first copy.
func (t *Template) CloneBlock(name string, count int, index bool) (bool, error) {
	first, last, list, e := t.block(name)
	if e != nil || first == nil {
		return false, e
	}
	return true, t.repeat(first.start, last.end, first.end, last.start, count, index, list)
}
func (t *Template) block(name string) (*element, *element, []*element, error) {
	list, e := elements(t.parts[t.stories[0]])
	if e != nil {
		return nil, nil, nil, e
	}
	var first *element
	for _, p := range list {
		if p.kind != "p" {
			continue
		}
		text := p.text.String()
		inner, opened := strings.CutPrefix(text, t.left)
		inner, closed := strings.CutSuffix(inner, t.right)
		if !opened || !closed {
			continue
		}
		switch {
		case strings.EqualFold(inner, name):
			if first != nil {
				return nil, nil, nil, errors.New("word: nested block markers")
			}
			first = p
		case strings.EqualFold(inner, "/"+name):
			if first == nil || first.parent != p.parent || first.end > p.start {
				return nil, nil, nil, errors.New("word: invalid block markers")
			}
			return first, p, list, nil
		}
	}
	if first != nil {
		return nil, nil, nil, errors.New("word: unclosed block")
	}
	return nil, nil, nil, nil
}

// BlockXML returns the interior XML without removing the marker paragraphs.
func (t *Template) BlockXML(name string) (string, bool, error) {
	first, last, _, e := t.block(name)
	if e != nil || first == nil {
		return "", false, e
	}
	return string(t.parts[t.stories[0]][first.end:last.start]), true, nil
}

// ReplaceBlockXML replaces the markers and contents with trusted Word XML from the application.
func (t *Template) ReplaceBlockXML(name, trustedXML string) error {
	first, last, _, e := t.block(name)
	if e != nil || first == nil {
		return e
	}
	return t.patchMain(patch{first.start, last.end, trustedXML})
}

// FillBlock renders one block per set of literal values. Unspecified names remain in each copy.
func (t *Template) FillBlock(name string, rows []map[string]string) error {
	first, last, _, e := t.block(name)
	if e != nil || first == nil {
		return e
	}
	data := t.parts[t.stories[0]]
	unit := data[first.end:last.start]
	if len(rows) > 1000000 || len(unit) > 0 && len(rows) > (t.limits.EntryBytes)/len(unit) {
		return ErrLimit
	}
	all, e := spans(data)
	if e != nil {
		return e
	}
	var nodes []span
	for _, s := range all {
		if s.start >= first.end && s.end <= last.start {
			s.start -= first.end
			s.end -= first.end
			nodes = append(nodes, s)
		}
	}
	var out strings.Builder
	for _, values := range rows {
		b, e := t.scanNodes(unit, nodes, false, func(k string) (string, bool) { v, ok := values[k]; return v, ok })
		if e != nil {
			return e
		}
		if len(b) > t.limits.EntryBytes-out.Len() {
			return ErrLimit
		}
		out.Write(b)
	}
	return t.patchMain(patch{first.start, last.end, out.String()})
}

// CloneRow repeats the row containing name, including vertically merged continuation rows.
func (t *Template) CloneRow(name string, count int) error { return t.rows(name, count, false) }

// DeleteRow removes the matching row and implicit continuations. A row with properties leaves the table grid.
func (t *Template) DeleteRow(name string) error { return t.rows(name, 0, true) }
func (t *Template) rows(name string, count int, remove bool) error {
	list, e := elements(t.parts[t.stories[0]])
	if e != nil {
		return e
	}
	for _, p := range list {
		if p.kind != "p" || !strings.Contains(p.text.String(), t.left+name+t.right) {
			continue
		}
		i := p.parent
		for i >= 0 && list[i].kind != "tr" {
			i = list[i].parent
		}
		if i < 0 || list[i].parent < 0 || list[list[i].parent].kind != "tbl" {
			break
		}
		row := list[i]
		table := list[row.parent]
		last := row
		others := false
		for _, r := range list {
			if r.kind != "tr" || r.parent != row.parent || r == row {
				continue
			}
			if r.start > row.start && row.restart && r.continued && (!remove || r.implicit) {
				last = r
				continue
			}
			others = true
			if r.start > row.start {
				break
			}
		}
		if remove && !others && !row.properties {
			return t.repeat(table.start, table.end, 0, 0, 0, false, list)
		}
		return t.repeat(row.start, last.end, row.start, last.end, count, true, list)
	}
	return errors.New("word: no matching table row")
}

// FillRows clones a row group per record, then fills its indexed placeholders in one pass.
// Missing fields keep their indexed names. Replacement text is literal.
func (t *Template) FillRows(name string, rows []map[string]string) error {
	next := *t
	next.parts = make(map[string][]byte, len(t.parts))
	for k, v := range t.parts {
		next.parts[k] = v
	}
	if e := next.CloneRow(name, len(rows)); e != nil {
		return e
	}
	left := maxOutput
	for _, b := range next.parts {
		left -= len(b)
	}
	for _, part := range next.stories {
		src := next.parts[part]
		out, e := next.scan(src, false, func(key string) (string, bool) {
			pos := strings.LastIndexByte(key, '#')
			if pos < 0 {
				return "", false
			}
			n, e := strconv.Atoi(key[pos+1:])
			if e != nil || n < 1 || n > len(rows) || strconv.Itoa(n) != key[pos+1:] {
				return "", false
			}
			val, ok := rows[n-1][key[:pos]]
			return val, ok
		})
		if e != nil {
			return e
		}
		left += len(src) - len(out)
		if left < 0 {
			return ErrLimit
		}
		next.parts[part] = out
	}
	t.parts = next.parts
	return nil
}
