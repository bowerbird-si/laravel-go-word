package word

import "testing"

func TestSplit(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().Push("a $", Font{}).Push("{na", Font{}).Push("me} b", Font{})
	s.Text("${name}")
	s.Header = []*Paragraph{new(Paragraph).Push("${name}", Font{})}
	data, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(data)
	if e != nil {
		t.Fatal(e)
	}
	check := func(n int) {
		v, e := tmpl.Variables()
		if e != nil || len(v) != 1 || v[0].Name != "name" || v[0].Count != n {
			t.Fatal(v, e)
		}
	}
	check(3)
	if e = tmpl.SetValue("name", "<x>&\r\nΩ", 1); e != nil {
		t.Fatal(e)
	}
	check(1)
	data, e = tmpl.Save()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e = OpenTemplate(data)
	if e != nil {
		t.Fatal(e)
	}
	check(1)
}
func TestFailedEditsPreserveValues(t *testing.T) {
	if _, e := OpenTemplate([]byte("not a package")); e == nil {
		t.Fatal("invalid input")
	}
	var d Document
	s := d.Section()
	s.Text("${g}")
	s.Text("${x}")
	s.Text("${/g}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	_, cloneErr := w.CloneBlock("g", int(^uint(0)>>1), true)
	if w.Delimiters("", "}") == nil || cloneErr == nil || w.SetValue("x", "\x00", -1) == nil || w.DeleteRow("x") == nil {
		t.Fatal("expected error")
	}
	out, e := w.Save()
	if e != nil || string(b) != string(out) {
		t.Fatal("edits committed", e)
	}
}
func TestSinglePass(t *testing.T) {
	var d Document
	d.Section().Text("${x} ${y}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.SetValues([][2]string{{"x", "${y}"}, {"y", "done"}}); e != nil {
		t.Fatal(e)
	}
	b, e = w.Save()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadDOCX(b)
	if e != nil || doc.Sections[0].Paragraphs[0].Runs[0].Text != "${y} done" {
		t.Fatal(e)
	}
}

func TestScopedBlockValues(t *testing.T) {
	var d Document
	s := d.Section()
	for _, text := range []string{"${x}", "${group}", "${x} ${y}", "${/group}"} {
		s.Text(text)
	}
	data, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(data)
	if e != nil {
		t.Fatal(e)
	}
	if xml, ok, e := tmpl.BlockXML("group"); e != nil || !ok || xml == "" {
		t.Fatal(xml, ok, e)
	}
	if tmpl.ReplaceBlockXML("group", "<w:p>") == nil {
		t.Fatal("unbalanced XML")
	}
	if e = tmpl.FillBlock("group", []map[string]string{{"x": "A&B"}, {"x": "B", "y": "C"}}); e != nil {
		t.Fatal(e)
	}
	vars, e := tmpl.Variables()
	if e != nil || len(vars) != 2 || vars[0] != (Variable{"x", 1}) || vars[1] != (Variable{"y", 1}) {
		t.Fatal(vars, e)
	}
}

func TestRepairAtOpen(t *testing.T) {
	var d Document
	d.Section().Paragraph().Push("a $", Font{}).Push("{na", Font{Italic: new(true)}).Push("me} b", Font{})
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.SetRich("name", "Ridge", Font{Bold: new(true)}); e != nil {
		t.Fatal(e)
	}
	if vars, e := tmpl.Variables(); e != nil || len(vars) != 0 {
		t.Fatal(vars, e)
	}
}

func TestParallelValues(t *testing.T) {
	var d Document
	d.Section().Text("[[a]]/[[b]]/[[c]]")
	data, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(data)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.Delimiters("[[", "]]"); e != nil {
		t.Fatal(e)
	}
	if e = tmpl.SetParallel([]string{"a", "b", "c"}, []string{"[[b]]", "ok"}); e != nil {
		t.Fatal(e)
	}
	b, e := tmpl.Save()
	if e != nil {
		t.Fatal(e)
	}
	out, e := ReadDOCX(b)
	if e != nil {
		t.Fatal(e)
	}
	if got := out.Sections[0].Paragraphs[0].Runs[0].Text; got != "[[b]]/ok/" {
		t.Fatal(got)
	}
}
