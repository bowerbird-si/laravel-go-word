package word

import (
	"bytes"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestLegacy(t *testing.T) {
	for file, want := range map[string]string{"ink": "Ink", "lines": "First line\nSecond line", "lake": "Quartz lake\nNorth 72"} {
		b, e := os.ReadFile("conformance/cases/" + file + ".doc")
		if e != nil {
			t.Fatal(e)
		}
		d, e := ReadDOC(b)
		if e != nil {
			t.Fatal(file, e)
		}
		var lines []string
		bold := false
		for _, p := range d.Sections[0].Paragraphs {
			var line string
			for _, r := range p.Runs {
				line += r.Text
				if r.Text == "lake" && r.Font.Bold != nil && *r.Font.Bold {
					bold = true
				}
			}
			lines = append(lines, line)
		}
		if strings.Join(lines, "\n") != want || file == "lake" && !bold {
			t.Fatal(file, lines, bold)
		}
	}
	if _, e := ReadDOC([]byte("invalid")); e == nil {
		t.Fatal("invalid DOC")
	}
}

func TestBinaryControls(t *testing.T) {
	b, e := os.ReadFile("conformance/cases/lines.doc")
	if e != nil {
		t.Fatal(e)
	}
	// Reuse the compound container, replacing its story at equal length.
	pos, width := bytes.Index(b, []byte("First")), 1
	if pos < 0 {
		pos = bytes.Index(b, []byte("F\x00i\x00r\x00s\x00t\x00"))
		width = 2
	}
	if pos < 0 {
		t.Fatal("missing story")
	}
	for i, v := range []byte{19, 'x', 19, 'y', 20, 'z', 21, 20, 'A', 21, 7, 1, 2, 5, 8, 11, 30, 31, 12, 14, 'B'} {
		b[pos+width*i] = v
	}
	off := int(binary.LittleEndian.Uint32(b[76:]))*512 + 1024
	b[off-1] = 0
	b = bytes.ReplaceAll(b, []byte("W\x00o\x00r\x00d\x00"), []byte("W\x00O\x00R\x00D\x00"))
	d, e := ReadDOC(append(b, 0))
	if e != nil {
		t.Fatal(e)
	}
	h, e := d.HTML()
	if e != nil || !strings.Contains(h, ">A<") || !strings.Contains(h, "\u2011\u00ad") || strings.Contains(h, "xyz") || !strings.Contains(h, "page-break-before") {
		t.Fatal(e, h)
	}
	if _, e = d.DOCX(); e != nil {
		t.Fatal(e)
	}
	if _, e = d.ODT(); e != nil {
		t.Fatal(e)
	}
	if _, e = d.RTF(); e != nil {
		t.Fatal(e)
	}
}
