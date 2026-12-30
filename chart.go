package word

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// Series is a named chart data set in display order.
type Series struct {
	Name       string
	Categories []string
	Values     []float64
}

// DataLabels controls per-series labels. Values and categories default to visible.
type DataLabels struct {
	Value, Category                                         *bool
	LegendKey, SeriesName, Percent, BubbleSize, LeaderLines bool
}

func (d DataLabels) write(m *markup) {
	m.add("<c:dLbls>")
	for _, opt := range []struct {
		name string
		on   bool
	}{
		{"showLegendKey", d.LegendKey}, {"showVal", d.Value == nil || *d.Value}, {"showCatName", d.Category == nil || *d.Category}, {"showSerName", d.SeriesName}, {"showPercent", d.Percent}, {"showBubbleSize", d.BubbleSize}, {"showLeaderLines", d.LeaderLines}} {
		n := 0
		if opt.on {
			n = 1
		}
		m.format(`<c:%s val="%d"/>`, opt.name, n)
	}
	m.add("</c:dLbls>")
}
func chartTitle(m *markup, title string) {
	if title == "" {
		return
	}
	m.add("<c:title><c:tx><c:rich><a:bodyPr/><a:lstStyle/><a:p><a:pPr><a:defRPr/></a:pPr><a:r><a:rPr/><a:t>")
	m.literal(title)
	m.add("</a:t></a:r><a:endParaRPr/></a:p></c:rich></c:tx></c:title>")
}

// Chart describes an inline chart. For example, Chart{Kind:"bar",Series:data}.
type Chart struct {
	Colors                                               []string
	ThreeD                                               bool
	Labels                                               DataLabels
	CategoryTitle, ValueTitle                            string
	GridX, GridY, ShowAxisLabels                         bool
	MajorTick, CategoryLabelPosition, ValueLabelPosition string
	Kind, Title, Legend                                  string
	Series                                               []Series
	Width, Height                                        uint32
}

const chartNS = "http://schemas.openxmlformats.org/drawingml/2006/chart"
const drawingNS = "http://schemas.openxmlformats.org/drawingml/2006/main"
const chartType = "application/vnd.openxmlformats-officedocument.drawingml.chart+xml"

func (c *Chart) xml() ([]byte, error) {
	var m markup
	m.format(`<c:chartSpace xmlns:c="%s" xmlns:a="%s"><c:chart>`, chartNS, drawingNS)
	chartTitle(&m, c.Title)
	if c.Title == "" {
		m.add(`<c:autoTitleDeleted val="1"/>`)
	}
	kind := c.Kind
	group := "clustered"
	if strings.HasPrefix(kind, "percent_stacked_") {
		group = "percentStacked"
		kind = kind[16:]
	} else if strings.HasPrefix(kind, "stacked_") {
		group = "stacked"
		kind = kind[8:]
	}
	extra := ""
	switch kind {
	case "bar", "column":
		dir := "bar"
		if kind == "column" {
			dir = "col"
		}
		extra = `<c:barDir val="` + dir + `"/><c:grouping val="` + group + `"/>`
		kind = "bar"
	case "scatter":
		extra = `<c:scatterStyle val="marker"/>`
	case "radar":
		extra = `<c:radarStyle val="standard"/>`
	case "line", "area":
		extra = `<c:grouping val="standard"/>`
	case "doughnut":
	default:
		kind = "pie"
	}
	axes := kind != "pie" && kind != "doughnut"
	tagName := kind
	if c.ThreeD && kind != "radar" && kind != "scatter" && kind != "doughnut" {
		tagName += "3D"
	}
	m.add("<c:plotArea><c:layout/><c:" + tagName + "Chart>" + extra)
	if axes {
		m.add(`<c:varyColors val="0"/>`)
	} else {
		m.add(`<c:varyColors val="1"/>`)
	}
	if len(c.Series) == 0 {
		return nil, errors.New("word: missing chart series")
	}
	point := 0
	for i, s := range c.Series {
		if len(s.Values) == 0 && len(s.Categories) == 0 {
			return nil, errors.New("word: missing chart data")
		}
		m.format(`<c:ser><c:idx val="%d"/><c:order val="%d"/>`, i, i)
		if s.Name != "" {
			m.add("<c:tx><c:v>")
			m.literal(s.Name)
			m.add("</c:v></c:tx>")
		}
		if kind == "scatter" {
			m.add("<c:spPr><a:ln><a:noFill/></a:ln></c:spPr>")
		} else if len(c.Colors) > 0 {
			for j := range s.Values {
				color := c.Colors[point%len(c.Colors)]
				point++
				if !validColour(color) {
					return nil, errors.New("word: invalid chart colour")
				}
				m.format(`<c:dPt><c:idx val="%d"/><c:spPr><a:solidFill><a:srgbClr val="%s"/></a:solidFill></c:spPr></c:dPt>`, j, color)
			}
		}
		c.Labels.write(&m)
		x, y, lit := "cat", "val", "strLit"
		if kind == "scatter" {
			x, y, lit = "xVal", "yVal", "numLit"
		}
		m.format(`<c:%s><c:%s><c:ptCount val="%d"/>`, x, lit, len(s.Categories))
		for j, v := range s.Categories {
			if kind == "scatter" {
				n, e := strconv.ParseFloat(v, 64)
				if e != nil || math.IsNaN(n) || math.IsInf(n, 0) {
					return nil, errors.New("word: scatter requires numeric categories")
				}
				v = strconv.FormatFloat(n, 'g', -1, 64)
			}
			m.format(`<c:pt idx="%d"><c:v>`, j)
			m.literal(v)
			m.add("</c:v></c:pt>")
		}
		m.format(`</c:%s></c:%s><c:%s><c:numLit><c:ptCount val="%d"/>`, lit, x, y, len(s.Values))
		for j, v := range s.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, errors.New("word: invalid chart value")
			}
			m.format(`<c:pt idx="%d"><c:v>%g</c:v></c:pt>`, j, v)
		}
		m.add("</c:numLit></c:" + y + "></c:ser>")
	}
	if kind == "bar" && group != "clustered" && !c.ThreeD {
		m.add(`<c:overlap val="100"/>`)
	}
	if kind == "doughnut" {
		m.add(`<c:holeSize val="75"/>`)
	}
	if axes {
		m.add(`<c:axId val="1"/><c:axId val="2"/>`)
	}
	m.add("</c:" + tagName + "Chart>")
	if axes {
		for i, pos := range []string{"b", "l"} {
			tag := "valAx"
			if i == 0 && kind != "scatter" {
				tag = "catAx"
			}
			m.format(`<c:%s><c:axId val="%d"/><c:scaling><c:orientation val="minMax"/></c:scaling><c:delete val="0"/><c:axPos val="%s"/>`, tag, i+1, pos)
			if kind == "radar" || []bool{c.GridX, c.GridY}[i] {
				m.add("<c:majorGridlines/>")
			}
			if title := []string{c.CategoryTitle, c.ValueTitle}[i]; title != "" {
				m.add(`<c:title><c:tx><c:rich><a:bodyPr/><a:lstStyle/><a:p><a:pPr><a:defRPr/></a:pPr><a:r><a:rPr lang="en-US"/><a:t>`)
				m.literal(title)
				m.add(`</a:t></a:r></a:p></c:rich></c:tx><c:overlay val="0"/></c:title>`)
			}
			tick := c.MajorTick
			switch tick {
			case "in", "out", "cross":
			default:
				tick = "none"
			}
			label := "none"
			if c.ShowAxisLabels {
				label = []string{c.CategoryLabelPosition, c.ValueLabelPosition}[i]
				if label != "low" && label != "high" {
					label = "nextTo"
				}
			}
			m.format(`<c:majorTickMark val="%s"/><c:minorTickMark val="none"/><c:tickLblPos val="%s"/><c:spPr><a:ln><a:solidFill><a:schemeClr val="tx1"/></a:solidFill></a:ln></c:spPr><c:crossAx val="%d"/><c:crosses val="autoZero"/>`, tick, label, 2-i)
			if tag == "catAx" {
				m.add(`<c:auto val="1"/>`)
			}
			m.add("</c:" + tag + ">")
		}
	}
	m.add("</c:plotArea>")
	switch c.Legend {
	case "b", "r", "t", "l", "tr":
		m.format(`<c:legend><c:legendPos val="%s"/></c:legend>`, c.Legend)
	}
	m.add("</c:chart><c:spPr><a:ln><a:noFill/></a:ln></c:spPr></c:chartSpace>")
	if m.err != nil {
		return nil, m.err
	}
	return []byte(m.String()), nil
}
func (c *Chart) inline(m *markup, id int) {
	w, h := c.Width, c.Height
	if w == 0 {
		w = 1000000
	}
	if h == 0 {
		h = 1000000
	}
	m.format(`<w:r><w:drawing><wp:inline xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" xmlns:a="%s" xmlns:c="%s"><wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="Chart%d"/><a:graphic><a:graphicData uri="%s"><c:chart r:id="chart%d"/></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>`, drawingNS, chartNS, w, h, id, id+6, chartNS, id)
}
