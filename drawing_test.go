package word

import (
	"bytes"
	"os"
	"testing"
)

func TestDrawing(t *testing.T) {
	raw, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	pic, e := NewPicture(raw, Frame{})
	if e != nil {
		t.Fatal(e)
	}
	var d Document
	s := d.Section()
	s.Paragraph().Shape = &Shape{Kind: "curve", Points: "0,0 1,1 2,3 4,5", Frame: Frame{Width: 100, Height: 30}, Outline: &Outline{Weight: 2, EndArrow: "block"}}
	o := &Object{Extension: "xlsx", Preview: pic, Data: []byte("opaque")}
	s.Paragraph().Object = o
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	for path, want := range map[string][]byte{"document.xml": []byte(`control2="4,5"`), "media/icon1.png": raw, "embeddings/object1.bin": o.Data} {
		if !bytes.Contains(parts["word/"+path], want) {
			t.Error(path)
		}
	}
	o.Extension = "unknown"
	if _, e = d.DOCX(); e == nil {
		t.Fatal("unknown object type")
	}
}
