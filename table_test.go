package word

import (
	"bytes"
	"testing"
)

func TestRows(t *testing.T) {
	var d Document
	d.Section().Paragraph().Table = &Table{Rows: [][]Cell{{TextCell(1600, "${x}"), TextCell(1600, "${y}")}}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(w.parts[w.stories[0]], []byte("<w:tblPr/><w:tblGrid>")) {
		t.Fatal("missing table properties")
	}
	if e = w.CloneRow("x", 3); e != nil {
		t.Fatal(e)
	}
	v, e := w.Variables()
	if e != nil || len(v) != 6 {
		t.Fatal(v, e)
	}
	if e = w.DeleteRow("x#2"); e != nil {
		t.Fatal(e)
	}
	v, e = w.Variables()
	if e != nil || len(v) != 4 {
		t.Fatal(v, e)
	}
}

func TestFillRows(t *testing.T) {
	var d Document
	d.Section().Paragraph().Table = &Table{Rows: [][]Cell{{TextCell(900, "${x}"), TextCell(900, "${y}")}}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.FillRows("x", []map[string]string{{"x": "A", "y": "B"}, {"x": "C"}}); e != nil {
		t.Fatal(e)
	}
	vars, e := tmpl.Variables()
	if e != nil || len(vars) != 1 || vars[0] != (Variable{"y#2", 1}) {
		t.Fatal(vars, e)
	}
}
