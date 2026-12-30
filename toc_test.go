package word

import (
	"strings"
	"testing"
)

func TestContents(t *testing.T) {
	var d Document
	s := d.Section()
	s.Paragraph().TOC = &TOC{Min: 2, Max: new(uint8(2))}
	s.Title("One", 1)
	s.Title("Two", 2).KnownPage = 42
	s.Title("Three", 3)
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	x := string(parts["word/document.xml"])
	if !strings.Contains(x, `w:anchor="_Toc1"`) || strings.Count(x, "<w:hyperlink") != 1 || !strings.Contains(x, ">42</w:t>") {
		t.Fatal("wrong level or page")
	}
}
