package word

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTemplateFiles(t *testing.T) {
	var d Document
	d.Section().Text("${name}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "example.docx")
	if e = tmpl.SaveAs(path); e != nil {
		t.Fatal(e)
	}
	copy, e := OpenTemplateFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = copy.SetValue("name", "Ada", -1); e != nil {
		t.Fatal(e)
	}
	if e = copy.SaveAs(path); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	out, e := ReadDOCX(data)
	if e != nil {
		t.Fatal(e)
	}
	if out.Sections[0].Paragraphs[0].Runs[0].Text != "Ada" {
		t.Fatal("not replaced")
	}
}

func TestPackageView(t *testing.T) {
	var d Document
	d.Section().Text("Ink")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.RejectActiveContent(); e != nil {
		t.Fatal(e)
	}
	key := "word/document.xml"
	data, ok := w.Part(key)
	if !ok || len(w.Parts()) == 0 {
		t.Fatal("missing part")
	}
	data[0] = 0
	if w.ReplacePart(key, data) == nil {
		t.Fatal("invalid XML")
	}
	original, _ := w.Part(key)
	if original[0] == 0 {
		t.Fatal("uncommitted edit")
	}
	if e = w.ReplacePart(key, original); e != nil {
		t.Fatal(e)
	}
	var path string
	e = w.WithTemporaryFile(t.TempDir(), func(p string) error { path = p; _, e := OpenTemplateFile(p); return e })
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("temporary file remained")
	}
	d.Section().Paragraph().Link("https://example.org", "Blue", false)
	b, e = d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e = OpenTemplate(b)
	if e != nil || w.RejectActiveContent() == nil {
		t.Fatal("external link policy", e)
	}
}
