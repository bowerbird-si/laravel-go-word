package word

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestRunningContent(t *testing.T) {
	raw, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	img, e := NewPicture(raw, Frame{Width: 100})
	if e != nil {
		t.Fatal(e)
	}
	img.Watermark = true
	var d Document
	s := d.Section()
	s.FirstHeader = []*Paragraph{{Picture: img}}
	s.EvenHeader = []*Paragraph{{Preserve: "Page {PAGE}"}}
	s.Header = []*Paragraph{new(Paragraph).Push("regular", Font{})}
	s.Footer = []*Paragraph{{Preserve: "{NUMPAGES}"}}
	s.Text("Lake").TextBox = &TextBox{Frame: Frame{Width: 140, Height: 90}, Content: []*Paragraph{new(Paragraph).Push("frame", Font{})}}
	d.Settings.EvenAndOddHeaders = true
	d.Settings.Zoom = 125
	d.Settings.AutoHyphenation = new(true)
	d.Properties.Title = "Sea & sky"
	d.Properties.Custom = []Property{{"Created", time.Unix(946684800, 0)}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	for path, text := range map[string]string{"word/document.xml": "<w:titlePg/>", "word/header1.xml": "position:absolute", "word/header2.xml": "PAGE", "word/header3.xml": "regular", "word/footer1.xml": "NUMPAGES", "word/settings.xml": `evenAndOddHeaders w:val="true"`, "docProps/custom.xml": "2000-01-01T00:00:00+00:00"} {
		if !bytes.Contains(parts[path], []byte(text)) {
			t.Fatal(path)
		}
	}
	if !bytes.Contains(parts["word/document.xml"], []byte("frame")) {
		t.Fatal("missing box content")
	}
	doc, e := ReadDOCX(b)
	if e != nil || doc.Properties.Title != d.Properties.Title || doc.Settings.Zoom != 125 {
		t.Fatal("readback", e)
	}
}
func TestMergedRowDeletion(t *testing.T) {
	a, b := TextCell(1600, "${x}"), TextCell(1600, "${y}")
	a.Merge = "restart"
	b.Merge = "continue"
	d := new(Document)
	d.Section().Paragraph().Table = &Table{Rows: [][]Cell{{a}, {b}}}
	raw, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(raw)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.CloneRow("x", 2); e != nil {
		t.Fatal(e)
	}
	if e = w.DeleteRow("x#1"); e != nil {
		t.Fatal(e)
	}
	v, e := w.Variables()
	if e != nil || len(v) != 3 || v[0].Name != "y#1" {
		t.Fatal(v, e)
	}
}
func TestLegacyHelpers(t *testing.T) {
	if n, ok := Drawing("pixelsToEmu", 96); !ok || n != 914400 {
		t.Fatal(n)
	}
	if n, ok := Decimal(23.455, 2); !ok || n != "23.46" {
		t.Fatal(n)
	}
	if ControlEscapes(ControlEscapes("\x01\t\x0b", false), true) != "\x01\t\x0b" || UTF8([]byte{0xe9}) != "é" || UnicodeControls("AΩ") != `A\uc0{\u937}` {
		t.Fatal("legacy strings")
	}
}
