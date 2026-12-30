package word

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestWriter(t *testing.T) {
	var d Document
	d.Section().Text("Lake")
	dir := t.TempDir()
	w := Writer{Directory: dir, UseDiskCaching: true}
	for _, f := range []Format{Word2007, ODText, HTML, RTF} {
		w.Format = f
		var buf bytes.Buffer
		if err := w.Write(&buf, &d); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Read(&buf); err != nil {
			t.Fatal(err)
		}
	}
	if entries, e := os.ReadDir(dir); e != nil || len(entries) > 0 {
		t.Fatal("cache file survived")
	}
	w.Directory = dir + "/missing"
	if w.Write(new(bytes.Buffer), &d) == nil {
		t.Fatal("missing directory")
	}
	w.Format = MsDoc
	if !errors.Is(w.Write(new(bytes.Buffer), &d), ErrFormat) {
		t.Fatal("binary writer")
	}
	if _, err := Format("unknown").Read(new(bytes.Buffer)); !errors.Is(err, ErrFormat) {
		t.Fatal(err)
	}
}
