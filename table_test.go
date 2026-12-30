package word

import "testing"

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
