package word

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMeasureDocuments(t *testing.T) {
	if os.Getenv("WORD_MEASURE") == "" {
		t.Skip("set WORD_MEASURE for local measurements")
	}
	for _, n := range []int{2500, 5000, 10000} {
		var d Document
		s := d.Section()
		for i := range n {
			s.Text(fmt.Sprintf("Row %d — ${item}", i))
		}
		start := time.Now()
		doc, e := d.DOCX()
		if e != nil {
			t.Fatal(e)
		}
		generated := time.Since(start)
		start = time.Now()
		w, e := OpenTemplate(doc)
		if e != nil {
			t.Fatal(e)
		}
		if e = w.SetValue("item", "Lake & sky", -1); e != nil {
			t.Fatal(e)
		}
		filled, e := w.Save()
		if e != nil {
			t.Fatal(e)
		}
		elapsed := time.Since(start)
		start = time.Now()
		read, e := ReadDOCX(filled)
		if e != nil {
			t.Fatal(e)
		}
		if len(read.Sections[0].Paragraphs) != n {
			t.Fatal("missing content")
		}
		t.Logf("MEASURE Go rows=%d bytes=%d generate=%s fill=%s read=%s", n, len(doc), generated, elapsed, time.Since(start))
	}
}
