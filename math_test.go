package word

import (
	"strings"
	"testing"
)

func TestFraction(t *testing.T) {
	var d Document
	d.Section().Paragraph().Formula = []Atom{{"fraction", "2", "7"}}
	d.Editing = "readOnly"
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	s := string(parts["word/document.xml"])
	if !strings.Contains(s, "<m:f><m:num>") || !strings.Contains(s, "<m:t>7</m:t>") || !strings.Contains(string(parts["word/settings.xml"]), `w:edit="readOnly"`) {
		t.Fatal(s)
	}
	d.Sections[0].Paragraphs[0].Formula = []Atom{{"power", "y", "2"}}
	if _, e = d.DOCX(); e == nil {
		t.Fatal("expected unsupported expression")
	}
}
