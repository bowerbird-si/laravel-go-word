package word

import "testing"

func TestRepeat(t *testing.T) {
	var d Document
	s := d.Section()
	for _, line := range []string{"before", "${group}", "Line ${x} ${pic:60x40}", "${/group}", "after"} {
		s.Text(line)
	}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.CloneBlock("group", 2, true); e != nil {
		t.Fatal(e)
	}
	v, e := w.Variables()
	if e != nil || len(v) != 4 || v[0].Name != "x#1" || v[3].Name != "pic#2:60x40" {
		t.Fatal(v, e)
	}
}
