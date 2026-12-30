package word

import (
	"strings"
	"testing"
)

func TestHTML(t *testing.T) {
	d, e := ReadHTML("<p><b>blue</b><i style='font-size:14pt;color:#0088AA'> hills</i><p>&lt;Lake&gt;<br>Ω<script>ignored</script>")
	if e != nil {
		t.Fatal(e)
	}
	p := d.Sections[0].Paragraphs
	if len(p) != 2 || p[0].Runs[0].Font.Bold == nil || !*p[0].Runs[0].Font.Bold || p[0].Runs[1].Font.Size != 14 {
		t.Fatal(p)
	}
	h, e := d.HTML()
	if e != nil || !strings.Contains(h, "font-weight:bold") || !strings.Contains(h, "#0088AA") || !strings.Contains(h, "&lt;Lake&gt;") || strings.Contains(h, "ignored") {
		t.Fatal(h, e)
	}
}
