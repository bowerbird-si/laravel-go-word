package word

import (
	"encoding/binary"
	"os"
	"testing"
)

func seedDOCX(f *testing.F) {
	var d Document
	d.Section().Text("${x}")
	b, e := d.DOCX()
	if e != nil {
		f.Fatal(e)
	}
	f.Add(b)
	f.Add([]byte("PK"))
}
func FuzzPackage(f *testing.F) {
	seedDOCX(f)
	f.Add([]byte("<w:p/>"))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = ReadDOCX(b); _, _ = ReadODT(b); _, _ = spans(b) })
}
func FuzzMarkup(f *testing.F) {
	f.Add([]byte("<p><i>text</i><br>"))
	f.Add([]byte(`{\rtf1\uc1\u233?}`))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = ReadRTF(b); _, _ = ReadHTML(string(b)) })
}
func FuzzWord97(f *testing.F) {
	var docs [][]byte
	for _, n := range []string{"ink", "lines", "lake"} {
		b, e := os.ReadFile("conformance/cases/" + n + ".doc")
		if e != nil {
			f.Fatal(e)
		}
		docs = append(docs, b)
		// A one-byte seed selects the entire original document. Mutate small
		// patches so the fuzzer can also explore streams beyond the CFB header.
		f.Add([]byte{byte(len(docs) - 1)})
		f.Add([]byte{byte(len(docs) - 1), 0, 2, 1})
	}
	f.Add([]byte("DOC"))
	f.Fuzz(func(t *testing.T, b []byte) {
		_, _ = ReadDOC(b)
		if len(b) == 0 {
			return
		}
		data := append([]byte(nil), docs[int(b[0])%len(docs)]...)
		for patch := b[1:]; len(patch) >= 3; patch = patch[3:] {
			at := int(binary.LittleEndian.Uint16(patch)) % len(data)
			data[at] = patch[2]
		}
		_, _ = ReadDOC(data)
	})
}
func FuzzTemplate(f *testing.F) {
	seedDOCX(f)
	f.Add([]byte("${x}"))
	f.Fuzz(func(t *testing.T, b []byte) {
		w, e := OpenTemplate(b)
		if e != nil {
			var d Document
			d.Section().Text(string(b))
			z, e := d.DOCX()
			if e != nil {
				return
			}
			w, e = OpenTemplate(z)
			if e != nil {
				return
			}
		}
		_, _ = w.Variables()
		_ = w.SetValue("x", "<&\r\n🌍", -1)
		_, _ = w.CloneBlock("group", 2, true)
		_ = w.CloneRow("x", 2)
		_ = w.DeleteRow("x")
		_, _ = w.Save()
	})
}
