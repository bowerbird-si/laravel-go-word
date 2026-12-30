package word

import "testing"

func TestODTStructure(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().Table = &Table{Rows: [][]Cell{{TextCell(1400, "Lake")}}}
	s.Text("nest").List = &ListItem{Level: 2}
	s.Paragraph().Link("https://example.org", "Blue", false)
	s.Paragraph().Formula = []Atom{{Kind: "fraction", Value: "3", Second: "5"}}
	s.Paragraph().Runs = []Run{{Note: &Note{Runs: []Run{{Text: "Below"}}}}}
	bytes, e := d.ODT()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadODT(bytes)
	if e != nil {
		t.Fatal(e)
	}
	ps := doc.Sections[0].Paragraphs
	if ps[0].Table.Rows[0][0].Content[0].Runs[0].Text != "Lake" || ps[1].List.Level != 2 || ps[2].Runs[0].Link.Target != "https://example.org" || ps[3].Formula[0].Value != "3" || ps[4].Runs[0].Note.Runs[0].Text != "Below" {
		t.Fatal("missing ODT content")
	}
}
