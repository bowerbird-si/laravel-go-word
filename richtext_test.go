package word

import (
	"strings"
	"testing"
)

func TestRichContent(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().Formula = []Atom{{Kind: "fraction", Value: "a+b", Second: "2"}}
	s.Paragraph().TextBox = &TextBox{Content: []*Paragraph{new(Paragraph).Push("Box", Font{})}}
	s.Paragraph().Table = &Table{Rows: [][]Cell{{TextCell(1500, "Blue")}}}
	s.Paragraph().Link("https://example.org", "Visit", false)
	s.Paragraph().Runs = []Run{{Note: &Note{Runs: []Run{{Text: "Below"}}}}}
	raw, e := d.RTF()
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{"(a+b)/2", "Box", "Blue", `\cellx1500`, "HYPERLINK", "Visit", `\footnote`, "Below"} {
		if !strings.Contains(raw, v) {
			t.Fatal(v)
		}
	}
}
