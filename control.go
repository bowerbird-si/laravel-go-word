package word

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"path"
	"strings"
)

const checkNS = "http://schemas.microsoft.com/office/word/2010/wordml"

// SetCheckbox toggles a Word 2010 content control containing a named macro.
func (t *Template) SetCheckbox(name string, checked bool) error {
	data := t.parts[t.stories[0]]
	marker := t.left + name + t.right
	type control struct{ start, end int }
	var stack []control
	var edit *patch
	inside := false
	e := walkXML(data, func(tok xml.Token, start, end int) error {
		if edit != nil {
			return nil
		}
		switch v := tok.(type) {
		case xml.StartElement:
			if v.Name == (xml.Name{Space: wordNS, Local: "sdt"}) {
				stack = append(stack, control{})
			}
			if len(stack) > 0 && v.Name == (xml.Name{Space: checkNS, Local: "checked"}) {
				stack[len(stack)-1].start = start
			}
			inside = v.Name == (xml.Name{Space: wordNS, Local: "t"})
		case xml.EndElement:
			inside = false
			if len(stack) > 0 {
				if v.Name == (xml.Name{Space: checkNS, Local: "checked"}) {
					stack[len(stack)-1].end = end
				}
				if v.Name == (xml.Name{Space: wordNS, Local: "sdt"}) {
					stack = stack[:len(stack)-1]
				}
			}
		case xml.CharData:
			if inside && len(stack) > 0 && string(v) == marker {
				c := stack[len(stack)-1]
				if c.end <= c.start || c.end > start {
					return nil
				}
				val, glyph := 0, "☐"
				if checked {
					val, glyph = 1, "☒"
				}
				edit = &patch{c.start, end, fmt.Sprintf(`<w14:checked xmlns:w14="%s" w14:val="%d"/>%s%s`, checkNS, val, data[c.end:start], glyph)}
			}
		}
		return nil
	})
	if e != nil || edit == nil {
		return e
	}
	return t.patchMain(*edit)
}
func insertXML(b []byte, fragment string) ([]byte, error) {
	depth := 0
	pos, root := 0, ""
	selfClosing := false
	e := walkXML(b, func(tok xml.Token, start, end int) error {
		switch tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				root = strings.FieldsFunc(string(b[start+1:end]), func(c rune) bool { return c == '/' || c == '>' || c <= ' ' })[0]
			}
			depth++
		case xml.EndElement:
			depth--
			if depth == 0 {
				pos = start
				selfClosing = start == end
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if selfClosing && pos >= 2 && bytes.Equal(b[pos-2:pos], []byte("/>")) {
		return apply(b, []patch{{pos - 2, pos, ">" + fragment + "</" + root + ">"}})
	}
	return apply(b, []patch{{pos, pos, fragment}})
}

// SetUpdateFields requests field refresh when the file opens.
func (t *Template) SetUpdateFields(enabled bool) error {
	if len(t.stories) == 0 {
		return errors.New("word: missing main story")
	}
	dir, leaf := path.Split(t.stories[0])
	key := dir + "settings.xml"
	relKey := dir + "_rels/" + leaf + ".rels"
	field := fmt.Sprintf(`<w:updateFields xmlns:w="%s" w:val="%t"/>`, wordNS, enabled)
	if b, ok := t.parts[key]; ok {
		start, end, before, depth := -1, -1, -1, 0
		e := walkXML(b, func(tok xml.Token, a, z int) error {
			switch v := tok.(type) {
			case xml.StartElement:
				depth++
				if depth == 2 && before < 0 {
					switch v.Name.Local {
					case "hdrShapeDefaults", "footnotePr", "endnotePr", "compat", "docVars", "rsids", "mathPr", "attachedSchema", "themeFontLang", "clrSchemeMapping", "doNotIncludeSubdocsInStats", "doNotAutoCompressPictures", "forceUpgrade", "captions", "readModeInkLockDown", "smartTagType", "schemaLibrary", "shapeDefaults", "doNotEmbedSmartTags", "decimalSymbol", "listSeparator":
						before = a
					}
				}
				if depth == 2 && v.Name == (xml.Name{Space: wordNS, Local: "updateFields"}) {
					start = a
				}
			case xml.EndElement:
				depth--
				if depth == 1 && v.Name == (xml.Name{Space: wordNS, Local: "updateFields"}) {
					end = z
				}
			}
			return nil
		})
		if e != nil {
			return e
		}
		var out []byte
		if start >= 0 {
			out, e = apply(b, []patch{{start, end, field}})
		} else if before >= 0 {
			out, e = apply(b, []patch{{before, before, field}})
		} else {
			out, e = insertXML(b, field)
		}
		if e != nil {
			return e
		}
		t.parts[key] = out
		return nil
	}
	var m markup
	m.add(`<Override PartName="/`)
	m.literal(key)
	m.add(`" ContentType="` + contentType + `settings+xml"/>`)
	if m.err != nil {
		return m.err
	}
	types, e := insertXML(t.parts["[Content_Types].xml"], m.String())
	if e != nil {
		return e
	}
	rels, ok := t.parts[relKey]
	if !ok {
		rels = []byte(relsStart + "</Relationships>")
	}
	ids := map[string]bool{}
	e = walkXML(rels, func(tok xml.Token, _, _ int) error {
		if el, ok := tok.(xml.StartElement); ok {
			for _, a := range el.Attr {
				if a.Name.Local == "Id" {
					ids[a.Value] = true
				}
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	id := ""
	for i := 1; ; i++ {
		id = fmt.Sprintf("settings%d", i)
		if !ids[id] {
			break
		}
	}
	rels, e = insertXML(rels, relationship(id, "settings", "settings.xml"))
	if e != nil {
		return e
	}
	t.parts[relKey] = rels
	t.parts["[Content_Types].xml"] = types
	t.parts[key] = []byte(`<w:settings xmlns:w="` + wordNS + `">` + field + "</w:settings>")
	return nil
}
