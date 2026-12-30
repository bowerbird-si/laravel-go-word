package word

import (
	"bytes"
	"testing"
)

func TestNumbering(t *testing.T) {
	d := new(Document)
	s := d.Section()
	s.Text("first").List = &ListItem{Preset: 9}
	s.Text("pause")
	s.Text("second").List = &ListItem{Preset: 9, Level: 2}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Count(parts["word/document.xml"], []byte(`<w:numId w:val="2"/>`)) != 2 || !bytes.Contains(parts["word/numbering.xml"], []byte(`w:val="lowerRoman"`)) {
		t.Fatal("missing or restarted sequence")
	}
	s.Text("invalid").List = &ListItem{Level: 9}
	if _, e = d.DOCX(); e == nil {
		t.Fatal("accepted invalid level")
	}
}
