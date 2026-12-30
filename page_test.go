package word

import (
	"strings"
	"testing"
)

func TestPaper(t *testing.T) {
	var d Document
	s := d.Section()
	if e := s.Page.Paper("Legal"); e != nil {
		t.Fatal(e)
	}
	s.Page.Landscape(true)
	s.Page.Landscape(true)
	s.Page.Gutter = 125
	s.Page.Vertical = "center"
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	xml := string(parts["word/document.xml"])
	for _, want := range []string{`w:w="20160"`, `w:h="12240"`, `w:gutter="125"`, `<w:vAlign w:val="center"/>`} {
		if !strings.Contains(xml, want) {
			t.Fatal(want)
		}
	}
}
