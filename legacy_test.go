package word

import (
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
