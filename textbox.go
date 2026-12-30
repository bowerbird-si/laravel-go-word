package word

import "errors"

// TextBox places an ordered story in a frame. Insets run clockwise from the left.
type TextBox struct {
	Frame
	BorderColor, BgColor string
	BorderSize           *uint16
	Insets               *[4]uint32
	Content              []*Paragraph
}

func (m *markup) textBox(box *TextBox) {
	if m.depth >= 30 {
		m.err = ErrLimit
		return
	}
	for _, p := range box.Content {
		if p == nil || p.TextBox != nil || p.Chart != nil {
			m.err = errors.New("word: invalid text box content")
			return
		}
	}
	m.add(pictStart + `<v:shape type="#_x0000_t0202"`)
	if box.BgColor == "" {
		m.add(` filled="f"`)
	} else {
		m.add(` fillcolor="`)
		m.literal(box.BgColor)
		m.add(`"`)
	}
	if box.BorderColor == "" {
		m.add(` strokecolor="white" stroked="f"`)
	} else {
		m.add(` strokecolor="`)
		m.literal(box.BorderColor)
		m.add(`"`)
	}
	m.add(` style="`)
	m.frame(box.Frame)
	m.add("<v:stroke")
	if box.BorderSize != nil {
		m.format(` weight="%dpt"`, *box.BorderSize)
	}
	m.add("/><v:textbox")
	if a := box.Insets; a != nil {
		m.format(` inset="%d, %d, %d, %d"`, a[0], a[1], a[2], a[3])
	}
	m.add("><w:txbxContent>")
	m.depth++
	m.paragraphs(box.Content)
	m.depth--
	m.add("</w:txbxContent></v:textbox></v:shape></w:pict></w:r>")
}
