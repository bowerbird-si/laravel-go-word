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
		if left < 0 || len(result) > 32<<20 {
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

func finiteValue(value, marker string) (string, error) {
	var out strings.Builder
	for i := 0; i < len(value); {
		c := value[i]
		i++
		if out.Len() >= 32<<20 {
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
			if len(marker) > 32<<20-out.Len() {
				return "", ErrLimit
			}
			out.WriteString(marker)
		}
	}
	return out.String(), nil
}
