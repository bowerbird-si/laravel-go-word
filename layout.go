package word

import (
	"errors"
	"strings"
)

// LineNumbering controls the first visible line and number interval.
type LineNumbering struct {
	Start, Increment, Distance uint32
	Restart                    string
}

// Orientation selects portrait or landscape, retaining the chosen paper dimensions.
func (p *Page) Orientation(name string) error {
	if name != "portrait" && name != "landscape" {
		return errors.New("word: invalid orientation")
	}
	p.Landscape(name == "landscape")
	return nil
}
func (m *markup) pageDetails(p Page) {
	switch p.Vertical {
	case "", "top", "center", "both", "bottom":
	default:
		m.err = errors.New("word: invalid vertical alignment")
		return
	}
	if p.BorderSize != nil {
		m.add(`<w:pgBorders w:offsetFrom="page">`)
		for _, side := range []string{"top", "left", "bottom", "right"} {
			m.format(`<w:%s w:val="single" w:sz="%d" w:space="24"`, side, *p.BorderSize)
			if p.BorderColor != "" {
				m.add(` w:color="`)
				m.literal(p.BorderColor)
				m.add(`"`)
			}
			m.add("/>")
		}
		m.add("</w:pgBorders>")
	}
	if l := p.LineNumbering; l != nil {
		m.format(`<w:lnNumType w:start="%d" w:countBy="%d" w:distance="%d"`, max(l.Start, 1)-1, max(l.Increment, 1), l.Distance)
		if l.Restart != "" {
			m.add(` w:restart="`)
			m.literal(l.Restart)
			m.add(`"`)
		}
		m.add("/>")
	}
}
func (m *markup) language(f Font) {
	if f.Shading != nil {
		m.shade(*f.Shading)
	}
	if f.Lang == "" {
		return
	}
	lang := strings.ReplaceAll(f.Lang, "_", "-")
	switch {
	case lang == "und":
		lang = "en-EN"
	case lang == "zxx":
	case len(lang) == 2 && lang[0] < 128 && lang[1] < 128:
		lang = strings.ToLower(lang) + "-" + strings.ToUpper(lang)
	case !strings.Contains(lang, "-"):
		m.err = errors.New("word: invalid language")
		return
	}
	m.add(`<w:lang w:val="`)
	m.literal(lang)
	if f.RTL {
		m.add(`" w:bidi="`)
		m.literal(lang)
	}
	m.add(`"/>`)
}
