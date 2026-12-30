package word

import (
	"os"
	"strings"
	"testing"
)

func TestODTContent(t *testing.T) {
	var d Document
	s := d.Section()
	s.Text("one").List = &ListItem{Preset: 9}
	s.Text("two").List = &ListItem{Preset: 9, Level: 1}
	s.Text("star").List = &ListItem{Preset: 1}
	s.Text("body").Runs = append([]Run{{Text: "body"}}, Run{Note: &Note{Runs: []Run{{Text: "below"}}}})
	s.Text("a\nb")
	raw, e := d.ODT()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := (PackageLimits{}).unpack(raw)
	if e != nil {
		t.Fatal(e)
	}
	content := string(parts["content.xml"])
	for _, want := range []string{`text:list-style style:name="List9"`, `text:list-level-style-number text:level="2" style:num-format="a"`, `text:bullet-char="▪"`, `<text:list-item><text:list text:style-name="List9"`, "<text:note-body>", "below", "a<text:line-break/>b"} {
		if !strings.Contains(content, want) {
			t.Fatal(want)
		}
	}
}

func TestPictureDescription(t *testing.T) {
	raw, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	pic, e := NewPicture(raw, Frame{})
	if e != nil {
		t.Fatal(e)
	}
	pic.Alt = "Blue & <green>"
	var d Document
	d.Section().Paragraph().Picture = pic
	data, e := d.ODT()
	if e != nil {
		t.Fatal(e)
	}
	doc, e := ReadODT(data)
	if e != nil {
		t.Fatal(e)
	}
	p := doc.Sections[0].Paragraphs[0]
	if p.Picture == nil || p.Picture.Alt != pic.Alt || len(p.Runs) != 0 {
		t.Fatal("description lost or duplicated")
	}
}
