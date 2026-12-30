package word

import (
	"strings"
	"testing"
)

func TestRich(t *testing.T) {
	var d Document
	d.Section().Text("before ${x} after")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.SetRich("x", "Rich", Font{Bold: new(true)}); e != nil {
		t.Fatal(e)
	}
	b, e = w.Save()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadDOCX(b)
	if e != nil {
		t.Fatal(e)
	}
	runs := doc.Sections[0].Paragraphs[0].Runs
	if len(runs) != 3 || runs[0].Text != "before " || runs[2].Text != " after" || runs[1].Font.Bold == nil || !*runs[1].Font.Bold {
		t.Fatal(runs)
	}
}
func TestControl(t *testing.T) {
	var d Document
	d.Section().Text("${flag}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.SetCheckbox("flag", true); e != nil {
		t.Fatal(e)
	}
	vars, e := w.Variables()
	if e != nil || len(vars) != 1 {
		t.Fatal("plain macro was modified")
	}
	if e = w.SetUpdateFields(true); e != nil {
		t.Fatal(e)
	}
	if e = w.SetUpdateFields(false); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(string(w.parts["word/settings.xml"]), `w:val="false"`) {
		t.Fatal("settings")
	}
}
