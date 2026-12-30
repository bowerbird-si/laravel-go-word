package word

import (
	"os"
	"testing"
)

func TestReadStructure(t *testing.T) {
	var d Document
	s := d.Section()
	s.Header = []*Paragraph{new(Paragraph).Push("Header", Font{})}
	s.Paragraph().Table = &Table{Rows: [][]Cell{{TextCell(1500, "Lake & sea")}}}
	s.Paragraph().Formula = []Atom{{Kind: "fraction", Value: "1", Second: "3"}}
	p := s.Text("A").LineBreak().Link("https://example.org", "site", false)
	p.Runs = append(p.Runs, Run{Note: &Note{Runs: []Run{{Text: "Below"}}}})
	p.Runs[0].Comment = &Comment{Author: "Ada", Span: 2, Runs: []Run{{Text: "Review"}}}
	raw, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	img, e := NewPicture(raw, Frame{})
	if e != nil {
		t.Fatal(e)
	}
	s.Paragraph().Picture = img
	data, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadDOCX(data)
	if e != nil {
		t.Fatal(e)
	}
	section := doc.Sections[0]
	ps := section.Paragraphs
	if section.Header[0].Runs[0].Text != "Header" || ps[0].Table.Rows[0][0].Content[0].Runs[0].Text != "Lake & sea" || ps[1].Formula[0].Second != "3" || !ps[2].Runs[1].LineBreak || ps[2].Runs[2].Link.Target != "https://example.org" || ps[2].Runs[3].Note.Runs[1].Text != "Below" || ps[3].Picture == nil {
		t.Fatal("missing content")
	}
	if c := ps[2].Runs[0].Comment; c == nil || c.Author != "Ada" || c.Span != 2 || c.Runs[0].Text != "Review" {
		t.Fatal("comment range")
	}
	skipped, e := (ReadOptions{SkipImages: true}).ReadDOCX(data)
	if e != nil || !skipped.Sections[0].Paragraphs[3].SkippedImage {
		t.Fatal("image loading")
	}
}
