package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"slices"
	"testing"
)

func TestDocx(t *testing.T) {
	var d Document
	s := d.Section()
	s.Text("Quartz")
	s.Text("<& Ω")
	data, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml", "word/_rels/document.xml.rels", "word/styles.xml"} {
		f, e := z.Open(name)
		if e != nil {
			t.Fatal(e)
		}
		dec := xml.NewDecoder(f)
		var texts []string
		for {
			token, e := dec.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if start, ok := token.(xml.StartElement); ok && start.Name.Local == "t" {
				var text string
				if e := dec.DecodeElement(&text, &start); e != nil {
					t.Fatal(e)
				}
				texts = append(texts, text)
			}
		}
		f.Close()
		if name == "word/document.xml" && !slices.Equal(texts, []string{"Quartz", "<& Ω"}) {
			t.Fatal(texts)
		}
	}
}
