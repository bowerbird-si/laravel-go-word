package word

import "testing"

func TestParagraphs(t *testing.T) {
	var d Document
	s := d.Section()
	s.Text("Quartz")
	s.Paragraph().Push("blue", Font{Bold: new(true)}).Push(" hills", Font{Italic: new(true), Size: 14, Colour: "0088AA"})
	if len(s.Paragraphs) != 2 || s.Paragraphs[1].Runs[1].Text != " hills" || s.Page.Width != 11906 {
		t.Fatal(s)
	}
}
