package word

import "errors"

// Table contains ordered rows of physical cells and an optional border width.
type Table struct {
	Rows   [][]Cell
	Border *uint16
}

// Cell holds a twip width, grid span, vertical merge marker and paragraph blocks.
type Cell struct {
	Width   uint32
	Span    uint16
	Merge   string
	Content []*Paragraph
}

// TextCell creates a cell with a single paragraph, e.g. TextCell(1200,"Price").
func TextCell(width uint32, text string) Cell {
	return Cell{Width: width, Content: []*Paragraph{new(Paragraph).Push(text, Font{})}}
}
func (m *markup) table(t *Table) {
	if m.depth >= 30 {
		m.err = errors.New("word: table depth")
		return
	}
	m.depth++
	defer func() { m.depth-- }()
	m.add("<w:tbl>")
	if t.Border == nil {
		m.add("<w:tblPr/>")
	}
	if t.Border != nil {
		m.add("<w:tblPr><w:tblBorders>")
		for _, k := range []string{"top", "left", "bottom", "right", "insideH", "insideV"} {
			m.format(`<w:%s w:val="single" w:sz="%d" w:color="000000"/>`, k, *t.Border)
		}
		m.add("</w:tblBorders></w:tblPr>")
	}
	var grid []Cell
	for _, row := range t.Rows {
		if len(row) > len(grid) {
			grid = row
		}
	}
	m.add("<w:tblGrid>")
	for _, c := range grid {
		m.format(`<w:gridCol w:w="%d"/>`, c.Width)
	}
	m.add("</w:tblGrid>")
	for _, row := range t.Rows {
		m.add("<w:tr><w:trPr/>")
		for _, c := range row {
			if m.err != nil {
				return
			}
			m.format(`<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>`, c.Width)
			if c.Span > 1 {
				m.format(`<w:gridSpan w:val="%d"/>`, c.Span)
			}
			if c.Merge != "" {
				if c.Merge != "restart" && c.Merge != "continue" {
					m.err = errors.New("word: invalid cell merge")
					return
				}
				m.property("vMerge", c.Merge)
			}
			m.add("<w:noWrap/></w:tcPr>")
			for _, p := range c.Content {
				if p == nil || p.Chart != nil {
					m.err = errors.New("word: invalid cell content")
					return
				}
			}
			m.paragraphs(c.Content)
			if len(c.Content) == 0 || c.Content[len(c.Content)-1].Table != nil {
				m.add("<w:p/>")
			}
			m.add("</w:tc>")
		}
		m.add("</w:tr>")
	}
	m.add("</w:tbl>")
}
