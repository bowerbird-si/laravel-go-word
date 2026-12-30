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
