package word

import (
	"strings"
	"testing"
)

func TestChart(t *testing.T) {
	var d Document
	d.Section().Paragraph().Chart = &Chart{Kind: "scatter", GridY: true, ValueTitle: "Rainfall", Labels: DataLabels{Percent: true}, Title: "Water & ice", Series: []Series{{Name: "Rain", Categories: []string{"1", "2"}, Values: []float64{0, -4}}}}
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	xml := string(parts["word/charts/chart1.xml"])
	if !strings.Contains(xml, "<c:majorGridlines/>") || !strings.Contains(xml, "Rainfall") || !strings.Contains(xml, `<c:showPercent val="1"/>`) || !strings.Contains(xml, "<c:xVal><c:numLit>") || !strings.Contains(xml, "Water &amp; ice") || !strings.Contains(xml, "<c:v>-4</c:v>") {
		t.Fatal(xml)
	}
}
func TestTemplateChart(t *testing.T) {
	var d Document
	d.Section().Text("${plot}")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	w, e := OpenTemplate(b)
	if e != nil {
		t.Fatal(e)
	}
	c := Chart{Kind: "line", Series: []Series{{Categories: []string{"A", "B"}, Values: []float64{3, 7}}}}
	if e = w.SetChart("plot", c); e != nil {
		t.Fatal(e)
	}
	vars, e := w.Variables()
	if e != nil || len(vars) != 0 || len(w.parts["word/charts/chart1.xml"]) == 0 {
		t.Fatal(vars, e)
	}
}

func TestPalette(t *testing.T) {
	var d Document
	c := &Chart{Kind: "pie", ThreeD: true, Colors: []string{"123456", "abcdef"}, Series: []Series{{Categories: []string{"X", "Y", "Z"}, Values: []float64{1, 2, 3}}}}
	d.Section().Paragraph().Chart = c
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	x := string(parts["word/charts/chart1.xml"])
	if !strings.Contains(x, "<c:pie3DChart>") || strings.Count(x, "123456") != 2 || strings.Count(x, "abcdef") != 1 {
		t.Fatal(x)
	}
	c.Colors = []string{"invalid"}
	if _, e = d.DOCX(); e == nil {
		t.Fatal("invalid color")
	}
}
