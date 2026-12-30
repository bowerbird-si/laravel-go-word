package word

import (
	"strings"
	"testing"
)

func TestChart(t *testing.T) {
	var d Document
	d.Section().Paragraph().Chart = &Chart{Kind: "scatter", Title: "Water & ice", Series: []Series{{Name: "Rain", Categories: []string{"1", "2"}, Values: []float64{0, -4}}}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	xml := string(parts["word/charts/chart1.xml"])
	if !strings.Contains(xml, "<c:xVal><c:numLit>") || !strings.Contains(xml, "Water &amp; ice") || !strings.Contains(xml, "<c:v>-4</c:v>") {
		t.Fatal(xml)
	}
}
