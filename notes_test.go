package word

import (
	"strings"
	"testing"
)

func TestAnnotations(t *testing.T) {
	var d Document
	s := d.Section()
	s.NoteNumbering = &NoteNumbering{Pos: "pageBottom", NumStart: new(uint16(3))}
	p := s.Text("Lake").Push(" end", Font{})
	p.Runs[0].Comment = &Comment{Author: "E", Span: 2, Runs: []Run{{Text: "check"}}}
	p.Runs = append(p.Runs, Run{Note: &Note{Runs: []Run{{Text: "Site", Link: &Link{Target: "https://example.org"}}}}}, Run{Note: &Note{Endnote: true, Runs: []Run{{Text: "last"}}}})
	raw, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(raw)
	if e != nil {
		t.Fatal(e)
	}
	for path, want := range map[string]string{"document.xml": `<w:numStart w:val="3"/>`, "comments.xml": "check", "footnotes.xml": "Site", "endnotes.xml": "last", "_rels/footnotes.xml.rels": "https://example.org"} {
		if !strings.Contains(string(parts["word/"+path]), want) {
			t.Error(path)
		}
	}
	body := string(parts["word/document.xml"])
	if strings.Index(body, "commentRangeEnd") < strings.Index(body, " end") || !strings.Contains(body, "commentRangeStart") {
		t.Error("wrong range")
	}
	p.Runs[0].Comment.Runs[0].Comment = &Comment{}
	if _, e = d.DOCX(); e == nil {
		t.Fatal("nested comment accepted")
	}
}
