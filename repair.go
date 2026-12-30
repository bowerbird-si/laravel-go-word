package word

import (
	"bytes"
	"strings"
)

// Join only adjacent simple runs. Never remove bookmarks, drawings, breaks or fields.
func repairMacros(data []byte) ([]byte, error) {
	if !bytes.Contains(data, []byte("$")) {
		return data, nil
	}
	nodes, e := spans(data)
	if e != nil {
		return nil, e
	}
	list, e := elements(data)
	if e != nil {
		return nil, e
	}
	type fragment struct {
		run *element
		s   span
	}
	var group []fragment
	var edits []patch
	flush := func() {
		if len(group) < 2 {
			group = group[:0]
			return
		}
		var text strings.Builder
		for _, v := range group {
			text.WriteString(v.s.text)
		}
		joined := text.String()
		start := 0
		boundary := len(group[0].s.text)
		i := 1
		for start < len(joined) {
			a := strings.Index(joined[start:], "${")
			if a < 0 {
				break
			}
			a += start
			b := strings.IndexByte(joined[a+2:], '}')
			if b < 0 {
				break
			}
			b += a + 2
			start = b + 1
			if strings.ContainsAny(joined[a:b], "\r\n") {
				continue
			}
			for i < len(group) && boundary <= b {
				if boundary > a {
					edits = append(edits, patch{group[i-1].s.end, group[i].s.start, ""})
				}
				boundary += len(group[i].s.text)
				i++
			}
		}
		group = group[:0]
	}
	j := 0
	for i, r := range list {
		if r.kind != "r" {
			continue
		}
		var text *element
		valid := true
		for k := i + 1; k < len(list) && list[k].start < r.end; k++ {
			if list[k].parent != i {
				continue
			}
			if list[k].kind == "t" && text == nil {
				text = list[k]
			} else if list[k].kind != "rPr" {
				valid = false
				break
			}
		}
		if !valid || text == nil {
			flush()
			continue
		}
		for j < len(nodes) && nodes[j].start < text.start {
			j++
		}
		if j == len(nodes) || nodes[j].end > text.end || j+1 < len(nodes) && nodes[j+1].start < text.end {
			flush()
			continue
		}
		if len(group) > 0 {
			prev := group[len(group)-1]
			if prev.run.parent != r.parent || prev.run.end > r.start || len(bytes.TrimSpace(data[prev.run.end:r.start])) != 0 || prev.s.prefix != nodes[j].prefix {
				flush()
			}
		}
		group = append(group, fragment{r, nodes[j]})
	}
	flush()
	out, e := apply(data, edits)
	if e == nil && len(edits) > 0 {
		_, e = spans(out)
	}
	return out, e
}
