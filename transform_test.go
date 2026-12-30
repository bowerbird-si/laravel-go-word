package word

import (
	"bytes"
	"errors"
	"testing"
)

func TestFiniteAndTransform(t *testing.T) {
	var d Document
	s := d.Section()
	s.Text("${x} ${x}")
	s.Header = []*Paragraph{new(Paragraph).Push("header", Font{})}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.SetValue("x", `$0/\0/$1/${99}`, 1); e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(tmpl.parts[tmpl.stories[0]], []byte("${x}/${x}// ${x}")) {
		t.Fatal("finite references")
	}
	fail := errors.New("transform")
	calls := 0
	e = tmpl.TransformStories(func(xml []byte) ([]byte, error) {
		calls++
		if calls == 2 {
			return nil, fail
		}
		return bytes.ReplaceAll(xml, []byte("${x}"), []byte("edited")), nil
	})
	if !errors.Is(e, fail) {
		t.Fatal(e)
	}
	vars, e := tmpl.Variables()
	if e != nil || len(vars) != 1 || vars[0].Count != 3 {
		t.Fatal(vars, e)
	}
}

func TestReplaceXMLBlock(t *testing.T) {
	var d Document
	d.Section().Text("old ${x}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	tmpl, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = tmpl.ReplaceXMLBlock("x", "p", "<w:p>"); e == nil {
		t.Fatal("unclosed paragraph")
	}
	if e = tmpl.ReplaceXMLBlock("x", "", "<w:p><w:r><w:t>Cloud</w:t></w:r></w:p>"); e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(tmpl.parts[tmpl.stories[0]], []byte(">Cloud<")) {
		t.Fatal("missing replacement")
	}
}
