package word

import (
	"strings"
	"testing"
)

func TestDocumentBlocks(t *testing.T) {
	var d Document
	s := d.Section()
	s.Title("Waves", 1)
	s.Paragraph().Push("one", Font{}).LineBreak().Push("two", Font{})
	s.PageBreak()
	s.Title("Lake", 2)
	s.Field(PageField)
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	xml := string(parts["word/document.xml"])
	for _, want := range []string{`w:name="_Toc0"`, `w:name="_Toc1"`, `<w:br/>`, `<w:br w:type="page"/>`, `<w:instrText xml:space="preserve"> PAGE </w:instrText>`} {
		if !strings.Contains(xml, want) {
			t.Fatal(want)
		}
	}
	s.Field(Field("unknown"))
	if _, e = d.DOCX(); e == nil {
		t.Fatal("unknown field")
	}
}
