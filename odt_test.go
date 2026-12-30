package word

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestODT(t *testing.T) {
	var d Document
	d.Section().Paragraph().Push("blue", Font{Bold: new(true)}).Push(" hills  Ω\t<&\n", Font{})
	b, e := d.ODT()
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		t.Fatal(e)
	}
	if z.File[0].Name != "mimetype" || z.File[0].Method != zip.Store || z.File[0].Flags&8 != 0 || !bytes.HasPrefix(b[38:], []byte(odMime+"PK\x03\x04")) {
		t.Fatal("mimetype")
	}
	out, e := ReadODT(b)
	if e != nil {
		t.Fatal(e)
	}
	runs := out.Sections[0].Paragraphs[0].Runs
	var text string
	for _, r := range runs {
		text += r.Text
	}
	if runs[0].Font.Bold == nil || !*runs[0].Font.Bold || text != "blue hills  Ω\t<&\n" {
		t.Fatal(runs)
	}
}
