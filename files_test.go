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
