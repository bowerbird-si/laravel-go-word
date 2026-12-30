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

func TestImageBatch(t *testing.T) {
	var d Document
	d.Section().Text("${a} ${a} ${b}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	tile, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	if w.SetImages([]string{"a", "b"}, []ImageOptions{{}, {}}, func(i int) ([]byte, error) {
		if i == 0 {
			return tile, nil
		}
		return []byte("bad"), nil
	}) == nil {
		t.Fatal("expected invalid image")
	}
	vars, e := w.Variables()
	if e != nil || len(vars) != 2 || vars[0].Count != 2 {
		t.Fatal("partial batch")
	}
	limit := 1
	calls := 0
	e = w.SetImages([]string{"a", "absent", "b"}, []ImageOptions{{Limit: &limit}, {}}, func(i int) ([]byte, error) {
		calls++
		if i != 0 {
			t.Fatal("unused image loaded")
		}
		return tile, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	vars, e = w.Variables()
	if e != nil || calls != 1 || len(vars) != 1 || vars[0].Count != 1 {
		t.Fatal(vars, e, calls)
	}
}
