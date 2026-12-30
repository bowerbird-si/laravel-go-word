package word

import "testing"

func TestEscaping(t *testing.T) {
	var d Document
	p := d.Section().Text("${x}")
	if e := p.PushEncoded("A &amp; B", Font{}, PreEscapedXML); e != nil {
		t.Fatal(e)
	}
	if e := p.PushEncoded("<br/>", Font{}, PreEscapedXML); e == nil {
		t.Fatal("markup accepted")
	}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.SetEncodedValue("x", "&lt;ok&gt;", -1, PreEscapedXML); e != nil {
		t.Fatal(e)
	}
	b, e = tmpl.Save()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadDOCX(b)
	if e != nil {
		t.Fatal(e)
	}
	runs := doc.Sections[0].Paragraphs[0].Runs
	if len(runs) != 2 || runs[0].Text != "<ok>" || runs[1].Text != "A & B" {
		t.Fatal(runs)
	}
}
