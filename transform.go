package word

import (
	"bytes"
	"encoding/xml"
	"errors"
	"strings"
)

// TransformStories applies a trusted, caller-configured transformer to each story atomically.
// Disable external resources and extensions in the application's XSLT engine.
// Capture validated parameters in the callback and return any engine error unchanged.
func (t *Template) TransformStories(transform func([]byte) ([]byte, error)) error {
	if transform == nil {
		return errors.New("word: missing transformer")
	}
	left := maxOutput
	for _, b := range t.parts {
		left -= len(b)
	}
	edits := map[string][]byte{}
	for _, name := range t.stories {
		src := t.parts[name]
		result, e := transform(bytes.Clone(src))
		if e != nil {
			return e
		}
		left += len(src) - len(result)
		if left < 0 || len(result) > t.limits.EntryBytes {
			return ErrLimit
		}
		root := func(b []byte) (xml.Name, error) {
			var name xml.Name
			e := walkXML(b, func(tok xml.Token, _, _ int) error {
				if el, ok := tok.(xml.StartElement); ok && name.Local == "" {
					name = el.Name
				}
				return nil
			})
			return name, e
		}
		before, e := root(src)
		if e != nil {
			return e
		}
		after, e := root(result)
		if e != nil {
			return e
		}
		if before != after {
			return errors.New("word: transformed story has a different root")
		}
		edits[name] = bytes.Clone(result)
	}
	for k, v := range edits {
		t.parts[k] = v
	}
	return nil
}

func finiteValue(limit int, value, marker string) (string, error) {
	var out strings.Builder
	for i := 0; i < len(value); {
		c := value[i]
		i++
		if out.Len() >= limit {
			return "", ErrLimit
		}
		if c != '$' && c != '\\' || i == len(value) {
			out.WriteByte(c)
			continue
		}
		if c == '\\' && (value[i] == '\\' || value[i] == '$') {
			out.WriteByte(value[i])
			i++
			continue
		}
		j := i
		braced := c == '$' && value[j] == '{'
		if braced {
			j++
		}
		start := j
		n := 0
		for j < len(value) && j-start < 2 && value[j] >= '0' && value[j] <= '9' {
			n = n*10 + int(value[j]-'0')
			j++
		}
		if j == start || braced && (j == len(value) || value[j] != '}') {
			out.WriteByte(c)
			continue
		}
		if braced {
			j++
		}
		i = j
		if n == 0 {
			if len(marker) > limit-out.Len() {
				return "", ErrLimit
			}
			out.WriteString(marker)
		}
	}
	return out.String(), nil
}

// ReplaceXMLBlock replaces the nearest Word ancestor of a macro with trusted application XML.
// Use an empty ancestor for a paragraph or a local name such as "r" or "tr".
func (t *Template) ReplaceXMLBlock(name, ancestor, trustedXML string) error {
	if ancestor == "" {
		ancestor = "p"
	}
	data := t.parts[t.stories[0]]
	list, e := elements(data)
	if e != nil {
		return e
	}
	nodes, e := spans(data)
	if e != nil {
		return e
	}
	marker := t.left + name + t.right
	i := 0
	for _, s := range nodes {
		if !strings.Contains(s.text, marker) {
			continue
		}
		for i+1 < len(list) && list[i+1].start <= s.start {
			i++
		}
		for ; i >= 0; i = list[i].parent {
			if list[i].kind == ancestor && list[i].end >= s.end {
				return t.patchMain(patch{list[i].start, list[i].end, trustedXML})
			}
		}
		return nil
	}
	return nil
}
