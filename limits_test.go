package word

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestPackageBudgets(t *testing.T) {
	var d Document
	d.Section().Text("Ink")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	for _, opts := range []PackageLimits{{InputBytes: 1}, {EntryBytes: 1}, {ExpandedBytes: 1}, {Entries: 1}, {Depth: 1}, {Attributes: 1}, {Relationships: 1}, {Nodes: 1}} {
		_, e := opts.OpenTemplate(b)
		var limit *LimitError
		if !errors.As(e, &limit) || limit.Threshold != 1 || limit.Resource == "" {
			t.Fatal(e)
		}
	}
	if _, e = (PackageLimits{InputBytes: -1}).ReadDOCX(b); e != nil {
		t.Fatal(e)
	}
}

func TestStreamBudgets(t *testing.T) {
	check := func(e error) {
		t.Helper()
		var le *LimitError
		if !errors.As(e, &le) || le.Threshold != 1 {
			t.Fatal(e)
		}
	}
	var d Document
	d.Section().Text("Ink")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	small := PackageLimits{OutputBytes: 1}
	w, e := small.OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	_, e = w.Save()
	check(e)
	var out bytes.Buffer
	check((Writer{Limits: small}).Write(&out, &d))
	if out.Len() != 0 {
		t.Fatal("partial output")
	}
	_, e = (PackageLimits{Depth: 1}).ReadRTF([]byte(`{\rtf1{\b Ink}}`))
	check(e)
	_, e = (PackageLimits{Nodes: 1}).Read(HTML, bytes.NewBufferString("<p>Ink</p><p>Sky</p>"))
	check(e)
	tile, e := os.ReadFile("conformance/assets/tile.png")
	if e != nil {
		t.Fatal(e)
	}
	for _, l := range []PackageLimits{{ImageBytes: 1}, {Pixels: 1}} {
		_, e = l.NewPicture(tile, Frame{})
		check(e)
	}
}
