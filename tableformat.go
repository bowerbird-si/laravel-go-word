package word

import "errors"

// TableFormat controls grid layout, margins and visible rules.
type TableFormat struct {
	Name, Unit, Layout, Alignment, BgColor, BorderColor string
	Width                                               uint32
	BidiVisual                                          bool
	CellMargin, CellSpacing                             *uint32
	BorderInsideHSize                                   *uint16
	Indent                                              *TableIndent
	Position                                            *TablePosition
}

// TableIndent specifies an offset in twips or percent units.
type TableIndent struct {
	Value int32
	Type  string
}

// TablePosition anchors a floating table.
type TablePosition struct {
	VertAnchor, HorzAnchor string
	TblpX, TblpY           *int32
}

// RowFormat sets the row height and pagination flags.
type RowFormat struct {
	Height                            *uint32
	TblHeader, CantSplit, ExactHeight bool
}

// Shading selects a foreground pattern over a fill colour.
type Shading struct{ Fill, Color, Pattern string }

// CellFormat sets cell layout, background, insets and rules.
type CellFormat struct {
	VAlign, TextDirection, BgColor                                       string
	NoWrap                                                               *bool
	Shading                                                              *Shading
	PaddingTop, PaddingLeft, PaddingBottom, PaddingRight                 *uint32
	BorderTopSize, BorderLeftSize, BorderBottomSize, BorderRightSize     *uint16
	BorderTopColor, BorderLeftColor, BorderBottomColor, BorderRightColor string
}

func (m *markup) shade(s Shading) {
	switch s.Pattern {
	case "":
		s.Pattern = "clear"
	case "clear", "solid", "horzStripe", "vertStripe", "diagStripe", "horzCross", "diagCross":
	default:
		m.err = errors.New("word: invalid shading pattern")
		return
	}
	m.add(`<w:shd w:val="` + s.Pattern + `"`)
	if s.Fill != "" {
		m.add(` w:fill="`)
		m.literal(s.Fill)
		m.add(`"`)
	}
	if s.Color != "" {
		m.add(` w:color="`)
		m.literal(s.Color)
		m.add(`"`)
	}
	m.add("/>")
}
func (m *markup) rule(edge string, n uint16, color string) {
	m.format(`<w:%s w:val="single" w:sz="%d"`, edge, n)
	if color != "" {
		m.add(` w:color="`)
		m.literal(color)
		m.add(`"`)
	}
	m.add("/>")
}
func (m *markup) tableProperties(t *Table) {
	if t.Format == nil && t.Border == nil {
		m.add("<w:tblPr/>")
		return
	}
	var f TableFormat
	if t.Format != nil {
		f = *t.Format
	}
	m.add("<w:tblPr>")
	m.property("tblStyle", f.Name)
	if p := f.Position; p != nil {
		m.add("<w:tblpPr")
		for i, v := range []string{p.HorzAnchor, p.VertAnchor} {
			if v != "" {
				m.add([]string{` w:horzAnchor="`, ` w:vertAnchor="`}[i])
				m.literal(v)
				m.add(`"`)
			}
		}
		if p.TblpX != nil {
			m.format(` w:tblpX="%d"`, *p.TblpX)
		}
		if p.TblpY != nil {
			m.format(` w:tblpY="%d"`, *p.TblpY)
		}
		m.add("/>")
	}
	if f.BidiVisual {
		m.property("bidiVisual", "1")
	}
	if f.Unit == "" {
		f.Unit = "auto"
	}
	if f.Unit != "nil" && f.Name == "" {
		m.format(`<w:tblW w:w="%d" w:type="`, f.Width)
		m.literal(f.Unit)
		m.add(`"/>`)
	}
	m.property("jc", f.Alignment)
	if f.CellSpacing != nil {
		m.format(`<w:tblCellSpacing w:type="dxa" w:w="%d"/>`, *f.CellSpacing)
	}
	if v := f.Indent; v != nil {
		unit := v.Type
		if unit == "" {
			unit = "dxa"
		}
		m.format(`<w:tblInd w:w="%d" w:type="`, v.Value)
		m.literal(unit)
		m.add(`"/>`)
	}
	edges := []string{"top", "left", "bottom", "right", "insideH", "insideV"}
	if t.Border != nil || f.BorderInsideHSize != nil {
		m.add("<w:tblBorders>")
		for _, edge := range edges {
			size := t.Border
			if edge == "insideH" && f.BorderInsideHSize != nil {
				size = f.BorderInsideHSize
			}
			if size != nil {
				m.rule(edge, *size, f.BorderColor)
			}
		}
		m.add("</w:tblBorders>")
	}
	if f.BgColor != "" {
		m.shade(Shading{Fill: f.BgColor})
	}
	if f.Layout == "" {
		f.Layout = "autofit"
	}
	if f.Name == "" {
		m.add(`<w:tblLayout w:type="`)
		m.literal(f.Layout)
		m.add(`"/>`)
	}
	if f.CellMargin != nil {
		m.add("<w:tblCellMar>")
		for _, edge := range edges[:4] {
			m.format(`<w:%s w:type="dxa" w:w="%d"/>`, edge, *f.CellMargin)
		}
		m.add("</w:tblCellMar>")
	}
	m.add("</w:tblPr>")
}
func (m *markup) rowProperties(f RowFormat) {
	m.add("<w:trPr>")
	if f.Height != nil {
		m.format(`<w:trHeight w:val="%d"`, *f.Height)
		if f.ExactHeight {
			m.add(` w:hRule="exact"`)
		}
		m.add("/>")
	}
	if f.TblHeader {
		m.property("tblHeader", "1")
	}
	if f.CantSplit {
		m.property("cantSplit", "1")
	}
	m.add("</w:trPr>")
}
func (m *markup) cellProperties(f CellFormat) {
	open := false
	for i, n := range []*uint16{f.BorderTopSize, f.BorderLeftSize, f.BorderBottomSize, f.BorderRightSize} {
		if n == nil {
			continue
		}
		if !open {
			m.add("<w:tcBorders>")
			open = true
		}
		color := []string{f.BorderTopColor, f.BorderLeftColor, f.BorderBottomColor, f.BorderRightColor}[i]
		if color == "" {
			color = "000000"
		}
		m.rule([]string{"top", "left", "bottom", "right"}[i], *n, color)
	}
	if open {
		m.add("</w:tcBorders>")
	}
	if f.Shading != nil {
		m.shade(*f.Shading)
	} else if f.BgColor != "" {
		m.shade(Shading{Fill: f.BgColor})
	}
	if f.NoWrap == nil || *f.NoWrap {
		m.add("<w:noWrap/>")
	}
	open = false
	for i, n := range []*uint32{f.PaddingTop, f.PaddingLeft, f.PaddingBottom, f.PaddingRight} {
		if n == nil {
			continue
		}
		if !open {
			m.add("<w:tcMar>")
			open = true
		}
		m.format(`<w:%s w:type="dxa" w:w="%d"/>`, []string{"top", "start", "bottom", "end"}[i], *n)
	}
	if open {
		m.add("</w:tcMar>")
	}
	m.property("textDirection", f.TextDirection)
	m.property("vAlign", f.VAlign)
}
