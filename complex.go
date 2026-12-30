package word

import (
	"errors"
	"strings"
)

func (t *Template) patchMain(edit patch) error {
	key := t.stories[0]
	data, e := applyLimit(t.parts[key], []patch{edit}, t.limits.EntryBytes)
	if e != nil {
		return e
	}
	left := maxOutput - len(data)
	for n, b := range t.parts {
		if n != key {
			left -= len(b)
			if left < 0 {
				return ErrLimit
			}
		}
	}
	if _, e = spans(data); e != nil {
		return e
	}
	t.parts[key] = data
	return nil
}

// SetRich replaces the first single-run macro in the main story with formatted text.
func (t *Template) SetRich(name, text string, font Font) error {
	data := t.parts[t.stories[0]]
	list, e := elements(data)
	if e != nil {
		return e
	}
	nodes, e := spans(data)
	if e != nil {
		return e
	}
	key := t.left + name + t.right
	for _, s := range nodes {
		before, after, ok := strings.Cut(s.text, key)
		if !ok {
			continue
		}
		for _, r := range list {
			if r.kind != "r" || r.start > s.start || r.end < s.end {
				continue
			}
			props := ""
			count := 0
			for _, c := range list {
				if c.parent < 0 || list[c.parent] != r {
					continue
				}
				if c.kind == "rPr" {
					props = string(data[c.start:c.end])
				} else {
					count++
				}
			}
			if count != 1 {
				return errors.New("word: use a separate run for rich values")
			}
			var m markup
			run := func(value string, styled bool) {
				m.add("<w:r>")
				if styled {
					m.font(font)
				} else {
					m.add(props)
				}
				m.add(`<w:t xml:space="preserve">`)
				m.literal(value)
				m.add("</w:t></w:r>")
			}
			if before != "" {
				run(before, false)
			}
			run(text, true)
			if after != "" {
				if props == "<w:rPr></w:rPr>" || props == "<w:rPr/>" {
					props = ""
				}
				run(after, false)
			}
			if m.err != nil {
				return m.err
			}
			return t.patchMain(patch{r.start, r.end, m.String()})
		}
		return errors.New("word: no enclosing run")
	}
	return nil
}

// SetTable replaces the first macro paragraph in the main story with a table.
func (t *Template) SetTable(name string, table Table) error {
	list, e := elements(t.parts[t.stories[0]])
	if e != nil {
		return e
	}
	key := t.left + name + t.right
	for _, p := range list {
		if p.kind == "p" && strings.Contains(p.text.String(), key) {
			var m markup
			m.table(&table)
			if m.err != nil {
				return m.err
			}
			return t.patchMain(patch{p.start, p.end, m.String()})
		}
	}
	return nil
}
