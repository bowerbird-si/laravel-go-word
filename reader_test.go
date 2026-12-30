package word

import "testing"

func TestReadRuns(t *testing.T) {
	var d Document
	d.Section().Paragraph().Push("blue", Font{Bold: new(true)}).Push(" hills", Font{Italic: new(true), Size: 14, Colour: "0088AA"})
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	read, e := ReadDOCX(b)
	if e != nil {
		t.Fatal(e)
	}
	runs := read.Sections[0].Paragraphs[0].Runs
	if runs[0].Text != "blue" || runs[0].Font.Bold == nil || !*runs[0].Font.Bold || runs[1].Text != " hills" || runs[1].Font.Size != 14 || runs[1].Font.Colour != "0088AA" || runs[1].Font.Italic == nil || !*runs[1].Font.Italic {
		t.Fatal(runs)
	}
}

func TestRunFlags(t *testing.T) {
	var d Document
	d.Section().Paragraph().Push("Ink", Font{RTL: true, Hidden: true, NoProof: true, Position: -2, Scale: 125})
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadDOCX(b)
	if e != nil {
		t.Fatal(e)
	}
	f := doc.Sections[0].Paragraphs[0].Runs[0].Font
	if !f.RTL || !f.Hidden || !f.NoProof || f.Position != -2 || f.Scale != 125 {
		t.Fatal(f)
	}
}

func TestExtractVariables(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().Push("${na", Font{}).Push("me}", Font{})
	s.Text("${ a }")
	s.Text("${a}")
	s.Paragraph().Table = &Table{Rows: [][]Cell{{TextCell(900, "${cell}")}}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	names, e := ExtractVariables(b)
	if e != nil || len(names) != 3 || names[0] != "name" || names[1] != "a" || names[2] != "a" {
		t.Fatal(names, e)
	}
}
