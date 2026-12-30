package word

import (
	"errors"
	"fmt"
	"math"
)

// Defaults provide document-wide typefaces, size, colour, paper and reading direction.
type Defaults struct {
	FontName, AsianFontName, FontColor, Paper string
	FontSize                                  float64
	RTL                                       *bool
}

// Style describes a named paragraph, character, heading or table style.
type Style struct {
	Name, BasedOn, Next string
	Heading             *uint8
	Font                *Font
	Paragraph           *ParagraphFormat
	Table               *TableFormat
	Border              *uint16
	FirstRow            *Shading
}

// RegisterStyle registers a name once and returns the one-based index.
func (d *Document) RegisterStyle(s Style) int {
	for i, v := range d.Styles {
		if v.Name == s.Name {
			return i + 1
		}
	}
	d.Styles = append(d.Styles, s)
	return len(d.Styles)
}
func (d *Document) writeStyles(m *markup) error {
	f := d.Defaults
	if f.FontName == "" {
		f.FontName = "Arial"
	}
	if f.AsianFontName == "" {
		f.AsianFontName = "Arial"
	}
	if f.FontColor == "" {
		f.FontColor = "000000"
	}
	if f.FontSize == 0 {
		f.FontSize = 10
	}
	if f.FontSize < 1 || f.FontSize > 819 || math.IsNaN(f.FontSize) {
		return errors.New("word: invalid default size")
	}
	m.add(`<w:styles xmlns:w="` + wordNS + `"><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts`)
	for _, k := range []string{"ascii", "hAnsi", "cs", "eastAsia"} {
		m.add(" w:" + k + `="`)
		if k == "eastAsia" {
			m.literal(f.AsianFontName)
		} else {
			m.literal(f.FontName)
		}
		m.add(`"`)
	}
	m.add("/>")
	m.property("color", f.FontColor)
	n := fmt.Sprint(math.Round(2 * f.FontSize))
	m.property("sz", n)
	m.property("szCs", n)
	m.property("lang", "en-US")
	m.add(`</w:rPr></w:rPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/>`)
	if d.Normal != nil {
		m.add("<w:pPr>")
		m.paragraphFormat(*d.Normal, nil)
		m.add("</w:pPr>")
	}
	m.add("</w:style>")
	for _, v := range d.Styles {
		if m.err != nil {
			return m.err
		}
		kind := "character"
		name := v.Name
		if v.Table != nil {
			kind = "table"
		} else if v.Paragraph != nil || v.Heading != nil {
			kind = "paragraph"
		}
		m.add(`<w:style w:type="` + kind + `" w:styleId="`)
		m.literal(name)
		m.add(`"`)
		if kind != "character" && v.Heading == nil {
			m.add(` w:customStyle="1"`)
		}
		m.add(">")
		display, link := name, ""
		if v.Heading != nil {
			display = fmt.Sprintf("heading %d", *v.Heading)
			link = name + "Char"
			if *v.Heading == 0 {
				display = "title"
				link = "titleChar"
			}
		}
		m.property("name", display)
		if kind == "paragraph" && v.BasedOn == "" {
			v.BasedOn = "Normal"
		}
		m.property("basedOn", v.BasedOn)
		m.property("next", v.Next)
		m.property("link", link)
		if v.Paragraph != nil {
			m.add("<w:pPr>")
			m.paragraphFormat(*v.Paragraph, nil)
			m.add("</w:pPr>")
		}
		if v.Font != nil {
			m.font(*v.Font)
		}
		if v.Table != nil {
			m.property("uiPriority", "99")
			m.tableProperties(&Table{Format: v.Table, Border: v.Border})
			if v.FirstRow != nil {
				m.add(`<w:tblStylePr w:type="firstRow"><w:tcPr>`)
				m.shade(*v.FirstRow)
				m.add("</w:tcPr></w:tblStylePr>")
			}
		}
		m.add("</w:style>")
	}
	return m.err
}
