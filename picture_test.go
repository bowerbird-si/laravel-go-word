package word

import (
	"bytes"
	"os"
	"testing"
)

func TestPictureStories(t *testing.T) {
	raw, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	img, e := NewPicture(raw, Frame{Width: 31})
	if e != nil {
		t.Fatal(e)
	}
	d := new(Document)
	s := d.Section()
	s.Paragraphs = []*Paragraph{{Picture: img}}
	s.Header = []*Paragraph{{Picture: img}}
	data, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(data)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"document", "header1"} {
		file := "picture1.png"
		if parts["word/media/picture2.png"] != nil {
			t.Fatal("duplicate media")
		}
		if !bytes.Contains(parts["word/"+name+".xml"], []byte("height:15.5pt;")) || !bytes.Contains(parts["word/_rels/"+name+".xml.rels"], []byte(file)) || !bytes.Equal(parts["word/media/"+file], raw) {
			t.Fatal(name)
		}
	}
	if _, e = NewPicture(raw[:10], Frame{}); e == nil {
		t.Fatal("truncated image")
	}
}
