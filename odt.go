package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"strconv"
	"strings"
)

// ODT writes an OpenDocument text package with automatic character styles.
func (d *Document) ODT() ([]byte, error) {
	var styles, body markup
	index := 0
	var objects []string
	var manifest markup
	manifest.add(strings.TrimSuffix(odManifest, "</manifest:manifest>"))
	para, objectBytes := 0, 0
	styles.add("<office:document-content " + odNS + "><office:automatic-styles>")
	body.add("<office:body><office:text><text:tracked-changes/>")
	for i, s := range d.Sections {
		if s == nil {
			return nil, errors.New("word: nil section")
		}
		body.format(`<text:section text:name="Section%d" text:style-name="Section%d"><text:p text:style-name="SB%d"/>`, i+1, i+1, i+1)
		styles.format(`<style:style style:name="Section%d" style:family="section"/><style:style style:name="SB%d" style:family="paragraph"/>`, i+1, i+1)
		for _, p := range s.Paragraphs {
			if p == nil {
				return nil, errors.New("word: nil paragraph")
			}
			if len(p.Formula) > 0 {
				id := len(objects)
				if id >= 4090 {
					return nil, ErrLimit
				}
				xml, e := mathML(p.Formula)
				if e != nil {
					return nil, e
				}
				objectBytes += len(xml)
				if objectBytes > maxOutput {
					return nil, ErrLimit
				}
				objects = append(objects, xml)
				manifest.format(`<manifest:file-entry manifest:full-path="Formula%d/" manifest:media-type="application/vnd.oasis.opendocument.formula"/><manifest:file-entry manifest:full-path="Formula%d/content.xml" manifest:media-type="text/xml"/>`, id, id)
				styles.format(`<style:style style:name="OB%d" style:family="paragraph"/>`, id)
				body.format(`<text:p text:style-name="OB%d"><draw:frame text:anchor-type="as-char"><draw:object xlink:href="Formula%d" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/></draw:frame></text:p>`, id, id)
				if len(p.Runs) == 0 {
					continue
				}
			}
			para++
			styles.format(`<style:style style:name="P%d" style:family="paragraph"/>`, para)
			body.format(`<text:p text:style-name="P%d">`, para)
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
	if styles.err != nil || body.err != nil || styles.Len()+body.Len()+objectBytes+manifest.Len() > maxOutput {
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
	// ODF sniffers expect the MIME value immediately after a complete local header.
	mime := []byte(odMime)
	w, e := z.CreateRaw(&zip.FileHeader{Name: "mimetype", Method: zip.Store, ReaderVersion: 10, CreatorVersion: 20, CRC32: crc32.ChecksumIEEE(mime), CompressedSize64: uint64(len(mime)), UncompressedSize64: uint64(len(mime))})
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(mime); e != nil {
		return nil, e
	}
	manifest.add("</manifest:manifest>")
	for id, xml := range objects {
		if e := write(fmt.Sprintf("Formula%d/content.xml", id), xml, zip.Deflate); e != nil {
			return nil, e
		}
	}
	if e := write("META-INF/manifest.xml", manifest.String(), zip.Deflate); e != nil {
		return nil, e
	}
	if e := write("content.xml", styles.String()+body.String(), zip.Deflate); e != nil {
		return nil, e
	}
	metadata, e := d.Properties.core(true)
	if e != nil {
		return nil, e
	}
	if e = write("meta.xml", metadata, zip.Deflate); e != nil {
		return nil, e
	}
	for _, n := range []string{"styles", "settings"} {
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
	return PackageLimits{}.ReadODT(data)
}

// ReadODT reads an OpenDocument text file with these package budgets.
func (l PackageLimits) ReadODT(data []byte) (*Document, error) {
	parts, e := l.unpack(data)
	if e != nil {
		return nil, e
	}
	if string(parts["mimetype"]) != odMime {
		return nil, errors.New("word: expected ODT")
	}
	d := new(Document)
	if e = d.Properties.read(parts["meta.xml"]); e != nil {
		return nil, e
	}
	var s *Section
	var p *Paragraph
	var sectionBreak bool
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
				sectionBreak = strings.HasPrefix(odAttr(v, textNS, "style-name"), "SB")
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
					if sectionBreak && p != nil && len(p.Runs) == 0 {
						s.Paragraphs = s.Paragraphs[:len(s.Paragraphs)-1]
					}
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
