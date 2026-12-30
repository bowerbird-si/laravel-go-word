package word

import (
	"bytes"
	"testing"
)

func TestLiteralBlock(t *testing.T) {
	d := new(Document)
	s := d.Section()
	s.Header = []*Paragraph{new(Paragraph).Push("[[a.(]]", Font{})}
	s.Text("[[A.(]]")
	s.Paragraph().Push("[[x]]", Font{Bold: new(true)})
	s.Text("[[/a.(]]")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Delimiters("[[", "]]"); e != nil {
		t.Fatal(e)
	}
	old := bytes.Clone(w.parts["word/header1.xml"])
	if ok, err := w.CloneBlock("aX(", 2, true); ok || err != nil {
		t.Fatal("nonliteral lookup")
	}
	if ok, err := w.CloneBlock("a.(", 2, true); !ok || err != nil {
		t.Fatal("block not found", err)
	}
	x := w.parts["word/document.xml"]
	if !bytes.Contains(x, []byte("[[x#1]]")) || !bytes.Contains(x, []byte("[[x#2]]")) || bytes.Count(x, []byte(`<w:b w:val="1"`)) != 2 || !bytes.Equal(old, w.parts["word/header1.xml"]) {
		t.Fatal("block copy")
	}
}
