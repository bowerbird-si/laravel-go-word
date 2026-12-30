package word

import (
	"encoding/xml"
	"errors"
	"strconv"
	"strings"
)

const mathNS = "http://schemas.openxmlformats.org/officeDocument/2006/math"

func attr(s xml.StartElement, key string) string {
	for _, a := range s.Attr {
		if a.Name.Space == wordNS && a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}
func number(s xml.StartElement, key string, def uint32) uint32 {
	v, e := strconv.ParseUint(attr(s, key), 10, 32)
	if e != nil {
		return def
	}
	return uint32(v)
}
func readFont(f *Font, s xml.StartElement) {
	v := attr(s, "val")
	on := v != "false" && v != "off" && v != "0"
	n, _ := strconv.ParseInt(v, 10, 16)
	switch s.Name.Local {
	case "rtl":
		f.RTL = on
	case "vanish":
		f.Hidden = on
	case "noProof":
		f.NoProof = on
	case "position":
		f.Position = int16(n)
	case "w":
		f.Scale = int16(n)
	case "spacing":
		f.Spacing = int16(n)
	case "kern":
		f.Kerning = int16(n / 2)
	case "dstrike":
		f.DoubleStrike = on
	case "smallCaps":
		f.SmallCaps = &on
	case "caps":
		f.AllCaps = &on
	case "vertAlign":
		f.Vertical = v
	case "highlight":
		f.Highlight = v
	case "rStyle":
		f.Style = v
	case "rFonts":
		f.Name = attr(s, "ascii")
	case "b":
		f.Bold = &on
	case "i":
		f.Italic = &on
	case "strike":
		f.Strike = &on
	case "sz":
		f.Size = float64(number(s, "val", 0)) / 2
	case "color":
		f.Colour = v
	case "u":
		f.Underline = v
	}
}

// ReadDOCX reads Word2007 paragraphs and direct formatting from a byte slice.
func ReadDOCX(data []byte) (*Document, error) {
	return PackageLimits{}.ReadDOCX(data)
}

// ReadDOCX reads a Word2007 document with these package budgets.
func (l PackageLimits) ReadDOCX(data []byte) (*Document, error) {
	t, e := l.openPackage(data, false)
	if e != nil {
		return nil, e
	}
	d := new(Document)
	if e = d.Settings.read(t.parts["word/settings.xml"]); e != nil {
		return nil, e
	}
	for _, path := range []string{"docProps/core.xml", "docProps/app.xml"} {
		if e = d.Properties.read(t.parts[path]); e != nil {
			return nil, e
		}
	}
	var s *Section
	var p *Paragraph
	var f Font
	var text strings.Builder
	body, found, inText, props, section, inRun := false, false, false, false, false, false
	e = walkXML(t.parts[t.stories[0]], func(tok xml.Token, _, _ int) error {
		switch v := tok.(type) {
		case xml.StartElement:
			if v.Name.Space != wordNS && v.Name.Space != mathNS {
				return nil
			}
			if v.Name.Local == "body" && v.Name.Space == wordNS {
				body = true
				found = true
				return nil
			}
			if !body {
				return nil
			}
			if props {
				readFont(&f, v)
				return nil
			}
			switch v.Name.Local {
			case "p":
				if s == nil {
					s = d.Section()
				}
				p = s.Paragraph()
			case "pStyle":
				if p != nil {
					p.Style = attr(v, "val")
				}
			case "r":
				f = Font{}
				text.Reset()
				inRun = true
			case "rPr":
				props = true
			case "t", "delText", "instrText":
				inText = true
			case "br", "cr":
				text.WriteByte('\n')
			case "tab":
				text.WriteByte('\t')
			case "noBreakHyphen":
				text.WriteRune('\u2011')
			case "softHyphen":
				text.WriteRune('\u00ad')
			case "sectPr":
				if s == nil {
					s = d.Section()
				}
				section = true
				if p != nil && len(p.Runs) == 0 && len(s.Paragraphs) > 0 {
					s.Paragraphs = s.Paragraphs[:len(s.Paragraphs)-1]
				}
			case "pgSz":
				if section && s != nil {
					s.Page.Width = number(v, "w", s.Page.Width)
					s.Page.Height = number(v, "h", s.Page.Height)
				}
			case "type":
				if section && s != nil {
					s.Page.BreakType = attr(v, "val")
				}
			case "vAlign":
				if section && s != nil {
					s.Page.Vertical = attr(v, "val")
				}
			case "pgNumType":
				if section && s != nil && attr(v, "start") != "" {
					s.Page.NumberStart = new(number(v, "start", 1))
				}
			case "pgMar":
				if section && s != nil {
					s.Page.HeaderHeight = number(v, "header", 720)
					s.Page.FooterHeight = number(v, "footer", 720)
					s.Page.Gutter = number(v, "gutter", 0)
					for i, k := range []string{"top", "right", "bottom", "left"} {
						s.Page.Margins[i] = number(v, k, 1440)
					}
				}
			case "cols":
				if section && s != nil {
					n := number(v, "num", 1)
					if n <= 65535 {
						s.Page.Columns = uint16(n)
					}
					s.Page.Gap = number(v, "space", 720)
				}
			}
		case xml.CharData:
			if inText && inRun {
				text.Write(v)
			}
		case xml.EndElement:
			if v.Name.Space != wordNS && v.Name.Space != mathNS {
				return nil
			}
			switch v.Name.Local {
			case "body":
				body = false
			case "p":
				p = nil
			case "rPr":
				props = false
			case "r":
				if inRun && p != nil {
					p.Push(text.String(), f)
				}
				inRun = false
			case "t", "delText", "instrText":
				inText = false
			case "sectPr":
				s = nil
				section = false
			}
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if !found {
		return nil, errors.New("word: missing body")
	}
	return d, nil
}
