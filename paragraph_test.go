package word

import (
	"strings"
	"testing"
)

func TestParagraphFormat(t *testing.T) {
	var d Document
	p := d.Section().Text("Ink")
	p.Format = ParagraphFormat{KeepNext: true, Alignment: "center", LineHeight: new(1.5), Before: new(int32(33)), Indentation: &Indentation{Left: 720}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	xml := string(parts["word/document.xml"])
	for _, want := range []string{`<w:keepNext w:val="1"/>`, `w:line="360"`, `w:before="33"`, `w:left="720"`, `<w:jc w:val="center"/>`} {
		if !strings.Contains(xml, want) {
			t.Fatal(want)
		}
	}
	p.Format.LineHeight = new(0.0)
	if _, e = d.DOCX(); e == nil {
		t.Fatal("zero line height")
	}
}
