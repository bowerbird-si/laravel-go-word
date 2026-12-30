package word

import (
	"strings"
	"testing"
)

func TestHTMLStories(t *testing.T) {
	var d Document
	s := d.Section()
	s.Header = []*Paragraph{new(Paragraph).Push("running title", Font{})}
	s.Footer = []*Paragraph{new(Paragraph).Push("end marker", Font{})}
	s.Paragraph().Formula = []Atom{{Kind: "fraction", Value: "a+b", Second: "2"}}
	s.Paragraph().TextBox = &TextBox{Content: []*Paragraph{new(Paragraph).Push("Box & text", Font{})}}
	s.Field(PageField)
	s.Paragraph().Instruction = &Instruction{Kind: "DATE", Text: "today"}
	s.Text("0")
	body, e := d.HTML()
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []string{"running title", "end marker", "PAGE", "DATE"} {
		if strings.Contains(body, x) {
			t.Fatal(x)
		}
	}
	for _, x := range []string{`alttext="(a+b)/2"`, "<mfrac>", "Box &amp; text", "today", ">0</p>"} {
		if !strings.Contains(body, x) {
			t.Fatal(x)
		}
	}
	full, e := d.HTMLWith(HTMLOptions{IncludeHeadersAndFooters: true})
	if e != nil || !strings.Contains(full, "<header><p>running title") || !strings.Contains(full, "<footer><p>end marker") {
		t.Fatal("running content")
	}
}

func TestHTMLListLevels(t *testing.T) {
	var d Document
	s := d.Section()
	s.Text("one").List = &ListItem{Preset: 9}
	s.Text("two").List = &ListItem{Preset: 9, Level: 1}
	s.Text("three").List = &ListItem{Preset: 9}
	body, e := d.HTML()
	if e != nil || !strings.Contains(body, `<ol><li><p>one</p><ol type="a"><li><p>two</p></li></ol></li><li><p>three</p></li></ol>`) {
		t.Fatal(e, body)
	}
}
