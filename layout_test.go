package word

import (
	"strings"
	"testing"
)

func TestLayout(t *testing.T) {
	var d Document
	d.Defaults = Defaults{FontName: "Metro", FontSize: 12, Paper: "A5"}
	heading := Style{Name: "Heading2", Heading: new(uint8(2)), Font: &Font{Bold: new(true), Size: 14}}
	first := d.RegisterStyle(heading)
	second := d.RegisterStyle(heading)
	if first != 1 || second != first || len(d.Styles) != 1 {
		t.Fatal("duplicate style")
	}
	d.RegisterStyle(Style{Name: "Grid", Table: &TableFormat{}, FirstRow: &Shading{Fill: "AABBCC"}})
	s := d.Section()
	s.Page.Columns = 2
	s.Page.Gap = 500
	s.Title("Lake", 2)
	s.Paragraph().Push("one", Font{Lang: "nl-BE", Bold: new(true), Italic: new(true), Size: 10.5, Position: 2, Kerning: 1})
	a, b := TextCell(1800, "A"), TextCell(1800, "B")
	a.Merge = "restart"
	b.Merge = "continue"
	a.Span = 2
	b.Span = 2
	s.Paragraph().Table = &Table{Rows: [][]Cell{{a}, {b}}, Format: &TableFormat{Name: "Grid", BorderColor: "114477"}, Border: new(uint16(4))}
	s.Paragraph().Instruction = &Instruction{Kind: "DATE", Text: "today"}
	raw, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(raw)
	if e != nil {
		t.Fatal(e)
	}
	for path, values := range map[string][]string{"styles": {"Metro", "Heading2", "AABBCC"}, "document": {"Heading2", "nl-BE", `w:num="2"`, `w:space="500"`, `<w:gridCol w:w="1800"`, `w:gridSpan w:val="2"`, `w:vMerge w:val="restart"`, `w:vMerge w:val="continue"`, "tblBorders", "114477", "today", "DATE", "w:kern"}} {
		for _, v := range values {
			if !strings.Contains(string(parts["word/"+path+".xml"]), v) {
				t.Error(path, v)
			}
		}
	}
	s.Paragraph().Instruction = &Instruction{Kind: "BAD"}
	if _, e = d.DOCX(); e == nil {
		t.Fatal("unknown field")
	}
}
