package word

import (
	"strings"
	"testing"
)

func TestLinks(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().Link("https://example.org/a?x=3&y=4", "Site", false).Link("chapter", "Chapter", true)
	s.Header = []*Paragraph{new(Paragraph).Link("https://example.org/", "Header", false)}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(parts["word/_rels/header1.xml.rels"]), `TargetMode="External"`) || !strings.Contains(string(parts["word/_rels/document.xml.rels"]), "&amp;y=4") {
		t.Fatal("relationships")
	}
	s.Paragraph().Link("file:///local", "No", false)
	if _, e = d.DOCX(); e == nil {
		t.Fatal("file link")
	}
}
