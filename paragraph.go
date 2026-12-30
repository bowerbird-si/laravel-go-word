package word

import (
	"errors"
	"math"
)

// Indentation sets paragraph offsets in twips and first-line character hundredths.
type Indentation struct{ Left, Right, FirstLine, Hanging, FirstLineChars int32 }

// TabStop defines a horizontal tab in twips.
type TabStop struct {
	Type, Leader string
	Position     int32
}

// ParagraphFormat sets direct paragraph properties. Nil distances inherit the style.
type ParagraphFormat struct {
	Alignment, TextAlignment                                                           string
	KeepNext, KeepLines, PageBreakBefore, ContextualSpacing, SuppressAutoHyphens, Bidi bool
	WidowControl                                                                       *bool
	Before, After, Spacing                                                             *int32
	LineHeight                                                                         *float64
	LineRule                                                                           string
	Indentation                                                                        *Indentation
	Tabs                                                                               []TabStop
	Fill                                                                               string
	BorderBottomColor                                                                  string
	BorderBottomSize                                                                   uint16
}

func (m *markup) paragraphFormat(f ParagraphFormat, list *ListItem) {
	for _, p := range []struct {
		k   string
		set bool
	}{{"keepNext", f.KeepNext}, {"keepLines", f.KeepLines}, {"pageBreakBefore", f.PageBreakBefore}} {
		if p.set {
			m.property(p.k, "1")
		}
	}
	if f.WidowControl != nil && !*f.WidowControl {
		m.property("widowControl", "0")
	}
	if list != nil {
		if m.lists == nil {
			m.err = ErrLimit
			return
		}
		id, e := m.lists.resolve(*list)
		if e != nil {
			m.err = e
			return
		}
		m.format(`<w:numPr><w:ilvl w:val="%d"/><w:numId w:val="%d"/></w:numPr>`, list.Level, id)
	}
	if f.BorderBottomSize != 0 {
		m.add(`<w:pBdr><w:bottom`)
		if validColour(f.BorderBottomColor) {
			m.add(` w:color="` + f.BorderBottomColor + `"`)
		}
		m.format(` w:val="single" w:sz="%d"/></w:pBdr>`, f.BorderBottomSize)
	}
	if f.Fill != "" {
		m.add(`<w:shd w:val="clear" w:fill="`)
		m.literal(f.Fill)
		m.add(`"/>`)
	}
	if len(f.Tabs) > 0 {
		m.add("<w:tabs>")
		for _, tab := range f.Tabs {
			m.add(`<w:tab w:val="`)
			m.literal(tab.Type)
			m.add(`" w:leader="`)
			m.literal(tab.Leader)
			m.format(`" w:pos="%d"/>`, tab.Position)
		}
		m.add("</w:tabs>")
	}
	if f.SuppressAutoHyphens {
		m.add("<w:suppressAutoHyphens/>")
	}
	if f.Bidi {
		m.add("<w:bidi/>")
	}
	if f.Before != nil || f.After != nil || f.Spacing != nil || f.LineHeight != nil || f.LineRule != "" {
		m.add("<w:spacing")
		if f.Before != nil {
			m.format(` w:before="%d"`, *f.Before)
		}
		if f.After != nil {
			m.format(` w:after="%d"`, *f.After)
		}
		if f.LineHeight != nil {
			h := *f.LineHeight
			if h <= 0 || h > 1000000 || math.IsNaN(h) {
				m.err = errors.New("word: invalid line height")
				return
			}
			m.format(` w:line="%.0f" w:lineRule="auto"`, math.Round(240*h))
		} else if f.Spacing != nil {
			rule := f.LineRule
			line := int64(*f.Spacing)
			if rule != "exact" && rule != "atLeast" {
				line += 240
				rule = "auto"
			}
			m.format(` w:line="%d" w:lineRule="%s"`, line, rule)
		}
		m.add("/>")
	}
	if v := f.Indentation; v != nil {
		m.format(`<w:ind w:left="%d" w:right="%d" w:firstLine="%d" w:hanging="%d"`, v.Left, v.Right, v.FirstLine, v.Hanging)
		if v.FirstLineChars != 0 {
			m.format(` w:firstLineChars="%d"`, v.FirstLineChars)
		}
		m.add("/>")
	}
	if f.ContextualSpacing {
		m.add("<w:contextualSpacing/>")
	}
	switch f.Alignment {
	case "start", "end", "left", "right", "center", "both", "distribute", "numTab", "lowKashida", "mediumKashida", "highKashida", "thaiDistribute":
		m.property("jc", f.Alignment)
	case "justify":
		m.property("jc", "both")
	}
	switch f.TextAlignment {
	case "auto", "top", "center", "baseline", "bottom":
		m.property("textAlignment", f.TextAlignment)
	}
}
