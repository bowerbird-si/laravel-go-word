package word

import (
	"os"
	"strings"
	"testing"
)

func TestPicture(t *testing.T) {
	var d Document
	d.Section().Text("left ${logo:50x20} right")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.SetImage("absent", ImageOptions{}, func() ([]byte, error) { panic("called supplier") }); e != nil {
		t.Fatal(e)
	}
	if e = w.SetImage("logo", ImageOptions{}, func() ([]byte, error) { return os.ReadFile("conformance/assets/tile.png") }); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(w.parts["word/document.xml"]), "width:40px;height:20px") {
		t.Fatal("size")
	}
	v, e := w.Variables()
	if e != nil || len(v) != 0 {
		t.Fatal(v, e)
	}
}
