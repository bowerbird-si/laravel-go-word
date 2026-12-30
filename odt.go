package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ODT writes an OpenDocument text package with automatic character styles.
func (d *Document) ODT() ([]byte, error) {
	var styles, body markup
	index := 0
	styles.add("<office:document-content " + odNS + "><office:automatic-styles>")
	body.add("<office:body><office:text><text:tracked-changes/>")
	for i, s := range d.Sections {
		if s == nil {
			return nil, errors.New("word: nil section")
		}
		body.format(`<text:section text:name="Section%d">`, i+1)
		for _, p := range s.Paragraphs {
			if p == nil {
				return nil, errors.New("word: nil paragraph")
			}
			body.add("<text:p>")
			for _, r := range p.Runs {
				index++
				f := r.Font
				styles.format(`<style:style style:name="T%d" style:family="text"><style:text-properties`, index)
				if f.Bold != nil && *f.Bold {
					styles.add(` fo:font-weight="bold"`)
				}
				if f.Italic != nil && *f.Italic {
					styles.add(` fo:font-style="italic"`)
				}
				if f.Size > 0 && f.Size <= 819 {
					styles.format(` fo:font-size="%gpt"`, f.Size)
				}
				if validColour(f.Colour) {
					styles.format(` fo:color="#%s"`, f.Colour)
				}
				styles.add("/></style:style>")
				body.format(`<text:span text:style-name="T%d">`, index)
				start := 0
				for j, ch := range r.Text {
					if ch != ' ' && ch != '\t' && ch != '\n' {
						continue
					}
					body.literal(r.Text[start:j])
					switch ch {
					case ' ':
						body.add("<text:s/>")
					case '\t':
						body.add("<text:tab/>")
					case '\n':
						body.add("<text:line-break/>")
					}
					start = j + 1
				}
				body.literal(r.Text[start:])
				body.add("</text:span>")
				if body.err != nil {
					return nil, body.err
				}
				if styles.err != nil {
					return nil, styles.err
				}
			}
			body.add("</text:p>")
		}
		body.add("</text:section>")
	}
	styles.add("</office:automatic-styles>")
	body.add("</office:text></office:body></office:document-content>")
	if styles.err != nil || body.err != nil || styles.Len()+body.Len() > maxOutput {
		return nil, ErrLimit
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	write := func(name, value string, method uint16) error {
		w, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if e != nil {
			return e
		}
		_, e = w.Write([]byte(value))
		return e
	}
	if e := write("mimetype", odMime, zip.Store); e != nil {
		return nil, e
	}
	if e := write("META-INF/manifest.xml", odManifest, zip.Deflate); e != nil {
		return nil, e
	}
	if e := write("content.xml", styles.String()+body.String(), zip.Deflate); e != nil {
		return nil, e
	}
	for _, n := range []string{"styles", "meta", "settings"} {
		if e := write(n+".xml", fmt.Sprintf("<office:document-%s %s><office:%s/></office:document-%s>", n, odNS, n, n), zip.Deflate); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return buf.Bytes(), nil
}
func odAttr(s xml.StartElement, ns, key string) string {
	for _, a := range s.Attr {
		if a.Name.Space == ns && a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}

// ReadODT reads paragraphs, spans, headings, tabs, line breaks and counted spaces.
func ReadODT(data []byte) (*Document, error) {
	parts, e := unpack(data)
	if e != nil {
		return nil, e
	}
	if string(parts["mimetype"]) != odMime {
		return nil, errors.New("word: expected ODT")
	}
	d := new(Document)
	var s *Section
	var p *Paragraph
	var f Font
	var stack []Font
	styles := map[string]Font{}
	name := ""
	remaining := maxOutput
	push := func(v string) error {
		if p == nil {
			return nil
		}
		if len(v) > remaining {
			return ErrLimit
		}
		remaining -= len(v)
		p.Push(v, f)
		return nil
	}
	visit := func(tok xml.Token, _, _ int) error {
		switch v := tok.(type) {
		case xml.StartElement:
			if v.Name.Space == styleNS {
				switch v.Name.Local {
				case "style":
					name = odAttr(v, styleNS, "name")
				case "text-properties":
					if name != "" {
						var font Font
						for _, a := range v.Attr {
							if a.Name.Space == foNS {
								cssFont(&font, a.Name.Local+":"+a.Value)
							}
						}
						styles[name] = font
					}
				}
			}
			if v.Name.Space != textNS {
				return nil
			}
			switch v.Name.Local {
			case "section":
				s = d.Section()
			case "p", "h":
				if s == nil {
					s = d.Section()
				}
				p = s.Paragraph()
				if v.Name.Local == "h" {
					p.Style = "Heading" + odAttr(v, textNS, "outline-level")
				}
			case "span":
				stack = append(stack, f)
				if style, ok := styles[odAttr(v, textNS, "style-name")]; ok {
					f = style
				}
			case "s":
				n := 1
				if count := odAttr(v, textNS, "c"); count != "" {
					n, e = strconv.Atoi(count)
					if e != nil || n < 1 || n > remaining {
						return ErrLimit
					}
				}
				if p != nil {
					return push(strings.Repeat(" ", n))
				}
			case "tab":
				return push("\t")
			case "line-break":
				return push("\n")
			}
		case xml.EndElement:
			if v.Name.Space == styleNS && v.Name.Local == "style" {
				name = ""
			}
			if v.Name.Space == textNS {
				switch v.Name.Local {
				case "p", "h":
					p = nil
				case "span":
					if len(stack) > 0 {
						f = stack[len(stack)-1]
						stack = stack[:len(stack)-1]
					}
				}
			}
		case xml.CharData:
			if p != nil {
				return push(string(v))
			}
		}
		return nil
	}
	if b, ok := parts["styles.xml"]; ok {
		if e = walkXML(b, visit); e != nil {
			return nil, e
		}
	}
	if e = walkXML(parts["content.xml"], visit); e != nil {
		return nil, e
	}
	return d, nil
}
