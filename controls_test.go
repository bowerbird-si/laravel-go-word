package word

import (
	"strings"
	"testing"
)

func TestControls(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().Form = &FormField{Kind: "checkbox", Name: "A&B", Default: "1", Value: "0"}
	s.Paragraph().Form = &FormField{Kind: "dropdown", Entries: []string{"one", "two"}, Default: "1"}
	for range 2 {
		s.Paragraph().Control = &Control{Choices: []Choice{{"key", "a<b"}}, Value: "a<b"}
	}
	s.Paragraph().Ruby = &Ruby{Base: "海", Annotation: "うみ", Alignment: "center"}
	p := s.Text("old").Push("new", Font{})
	p.Runs[0].Revision = &Revision{Author: "A&B", Deleted: true}
	p.Runs[1].Revision = &Revision{Author: "C"}
	raw, err := d.DOCX()
	if err != nil {
		t.Fatal(err)
	}
	parts, err := unpack(raw)
	if err != nil {
		t.Fatal(err)
	}
	xml := string(parts["word/document.xml"])
	for _, want := range []string{`<w:sizeAuto/>`, `<w:checked w:val="0"/>`, `<w:result w:val="1"/>`, `w:displayText="a&lt;b" w:value="key"`, `<w:id w:val="1"/>`, `<w:id w:val="2"/>`, `<w:rubyAlign w:val="center"/>`, ">うみ<", ">海<", `w:author="A&amp;B"`, ">old</w:delText>", `<w:ins `} {
		if !strings.Contains(xml, want) {
			t.Error(want)
		}
	}
	s.Paragraph().Form = &FormField{Kind: "dropdown", Value: "5"}
	if _, err = d.DOCX(); err == nil {
		t.Fatal("missing entry")
	}
}
