package word

import (
	"errors"
	"strconv"
	"strings"
)

// Outline sets the stroke of a VML drawing.
type Outline struct {
	Weight                                          float64
	Color, Dash, Line, EndCap, StartArrow, EndArrow string
}

// Shape draws an arc, curve, line, polyline, rect or oval. Points are space-separated coordinate pairs.
type Shape struct {
	Kind, Points                                    string
	Frame                                           Frame
	Roundness                                       uint16
	Fill, Shadow, Offset, Extrusion, ExtrusionColor string
	Outline                                         *Outline
	// Connector uses the Word straight line connector with arrows.
	Connector bool
}

func (m *markup) attr(name, value string) {
	if value != "" {
		m.add(" " + name + `="`)
		m.literal(value)
		m.add(`"`)
	}
}
func (m *markup) shape(s *Shape) {
	tag := s.Kind
	switch tag {
	case "arc", "curve", "line", "polyline", "oval":
	case "rect":
		if s.Roundness > 0 {
			tag = "roundrect"
		}
	default:
		m.err = errors.New("word: invalid shape")
		return
	}
	m.add("<w:p>")
	if s.Connector {
		m.add("<w:pPr/>" + pictStart + `<v:shapetype coordsize="21600,21600" filled="f" id="_x0000_t32" o:oned="t" o:spt="32" path="m,l21600,21600e"><v:path arrowok="t" fillok="f" o:connecttype="none"/><o:lock shapetype="t" v:ext="edit"/></v:shapetype><v:shape type="#_x0000_t32" style="`)
		m.frame(s.Frame)
		tag = "shape"
	} else {
		m.add(pictStart + "<v:" + tag + ` style="`)
		m.dimensions(s.Frame)
		m.add(`"`)
		if s.Fill != "" {
			m.attr("on", "t")
			m.attr("fillcolor", s.Fill)
		}
		if tag == "roundrect" {
			m.attr("arcsize", strconv.Itoa(int(s.Roundness)))
		}
		pts := strings.Fields(s.Points)
		attrs := []string{"from", "to"}
		switch tag {
		case "arc":
			attrs = []string{"startAngle", "endAngle"}
		case "curve":
			attrs = append(attrs, "control1", "control2")
		case "polyline":
			m.attr("points", s.Points)
			attrs = nil
		case "line":
		default:
			attrs = nil
		}
		for i, k := range attrs {
			if i < len(pts) {
				m.attr(k, pts[i])
			}
		}
		m.add(">")
	}
	if o := s.Outline; o != nil {
		m.add("<v:stroke")
		if !s.Connector {
			m.attr("on", "t")
		}
		m.attr("color", o.Color)
		if o.Weight > 0 {
			m.attr("weight", strconv.FormatFloat(o.Weight, 'f', -1, 64)+"pt")
		}
		m.attr("dashstyle", o.Dash)
		m.attr("linestyle", o.Line)
		m.attr("endcap", o.EndCap)
		m.attr("startarrow", o.StartArrow)
		m.attr("endarrow", o.EndArrow)
		m.add("/>")
	}
	if s.Shadow != "" || s.Offset != "" {
		m.add(`<v:shadow on="t"`)
		m.attr("color", s.Shadow)
		m.attr("offset", s.Offset)
		m.add("/>")
	}
	if s.Extrusion != "" {
		m.add(`<o:extrusion on="t"`)
		m.attr("type", s.Extrusion)
		m.attr("color", s.ExtrusionColor)
		m.add("/>")
	}
	m.add("</v:" + tag + "></w:pict></w:r></w:p>")
}

// Object holds an opaque Office attachment and a separate caller-supplied preview.
type Object struct {
	Extension string
	Data      []byte
	Preview   *Picture
}

func (m *markup) object(o *Object) {
	switch strings.ToLower(o.Extension) {
	case "doc", "xls", "ppt", "docx", "xlsx", "pptx":
	default:
		m.err = errors.New("word: invalid object")
		return
	}
	store := m.pictures
	pic := o.Preview
	if store == nil || m.rels == nil || pic == nil || len(pic.data) == 0 || len(o.Data) == 0 {
		m.err = errors.New("word: invalid object")
		return
	}
	if len(store.parts) >= 4090 || len(o.Data) > 32<<20 || len(o.Data)+len(pic.data) > maxOutput-*store.total {
		m.err = ErrLimit
		return
	}
	store.count++
	index := strconv.Itoa(store.count)
	id, preview := "object"+index, "icon"+index
	file, icon := "embeddings/"+id+".bin", "media/"+preview+"."+pic.kind
	*store.total += len(o.Data) + len(pic.data)
	store.parts["word/"+file] = o.Data
	store.parts["word/"+icon] = pic.data
	store.types.format(`<Override PartName="/word/%s" ContentType="application/vnd.openxmlformats-officedocument.oleObject"/><Override PartName="/word/%s" ContentType="image/%s"/>`, file, icon, pic.kind)
	m.rels.add(relationship(id, "oleObject", file) + relationship(preview, "image", icon))
	m.format(`<w:r><w:object xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:r="%s" w:dxaOrig="249" w:dyaOrig="160"><v:shape id="%s" type="#_x0000_t75" style="width:104px;height:67px" o:ole=""><v:imagedata o:title="" r:id="%s"/></v:shape><o:OLEObject DrawAspect="Icon" ProgID="Package" Type="Embed" ShapeID="%s" ObjectID="_%s" r:id="%s"/></w:object></w:r>`, relNS, id, preview, id, index, id)
}
