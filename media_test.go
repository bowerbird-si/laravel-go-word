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

func TestEmptyImageDimensions(t *testing.T) {
	var d Document
	d.Section().Text("${x::} ${x::2cm} ${x:30pt:}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.SetImage("x", ImageOptions{}, func() ([]byte, error) { return os.ReadFile("conformance/assets/tile.png") }); e != nil {
		t.Fatal(e)
	}
	xml := string(tmpl.parts["word/document.xml"])
	for _, want := range []string{"width:6px;height:3px", "width:4cm;height:2cm", "width:30pt;height:15pt"} {
		if !strings.Contains(xml, want) {
			t.Fatal(want)
		}
	}
}
