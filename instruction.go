package word

import (
	"errors"
	"strings"
)

// Instruction describes a trusted Word field and its cached display text.
// The writer never evaluates it.
type Instruction struct {
	Kind                                                       string
	Text, Format, NumberFormat, DateFormat, Name, Style, Macro string
	Options                                                    []string
}

func (f Instruction) code() (string, error) {
	var parts []string
	parts = append(parts, f.Kind)
	bad := errors.New("word: invalid instruction")
	quote := func(v string) string { return `"` + strings.ReplaceAll(v, `"`, `\"`) + `"` }
	if f.Text != "" && f.Kind != "REF" && f.Kind != "MACROBUTTON" {
		parts = append(parts, quote(f.Text))
	}
	if f.Format != "" && f.Kind != "PAGE" && f.Kind != "NUMPAGES" && f.Kind != "FILENAME" || f.NumberFormat != "" && f.Kind != "NUMPAGES" || f.DateFormat != "" && f.Kind != "DATE" || f.Name != "" && f.Kind != "REF" || f.Style != "" && f.Kind != "STYLEREF" || f.Macro != "" && f.Kind != "MACROBUTTON" {
		return "", bad
	}
	switch f.Kind {
	case "PAGE", "NUMPAGES", "FILENAME":
		if f.Format != "" {
			parts = append(parts, `\*`, f.Format)
		}
		if f.NumberFormat != "" {
			parts = append(parts, `\#`, f.NumberFormat)
		}
	case "DATE":
		if f.DateFormat != "" {
			parts = append(parts, `\@`, quote(f.DateFormat))
		}
	case "XE", "INDEX":
	case "STYLEREF":
		parts = append(parts, quote(f.Style))
	case "MACROBUTTON":
		parts = append(parts, f.Macro, f.Text)
	case "REF":
		parts = append(parts, f.Name)
	default:
		return "", bad
	}
	for _, option := range f.Options {
		code, ok := map[string]string{"PreserveFormat": `\* MERGEFORMAT`, "CreateHyperLink": `\h`, "LunarCalendar": `\h`, "SakaEraCalendar": `\s`, "LastUsedFormat": `\l`, "Bold": `\b`, "Italic": `\i`, "Path": `\p`}[option]
		if !ok {
			return "", bad
		}
		parts = append(parts, code)
	}
	return " " + strings.Join(parts, " ") + " ", nil
}
func (m *markup) instruction(f Instruction) {
	code, e := f.code()
	if e != nil {
		m.err = e
		return
	}
	m.add(`<w:p><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve">`)
	m.literal(code)
	m.add("</w:instrText></w:r>")
	if f.Kind != "MACROBUTTON" {
		m.add(`<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:rPr><w:noProof/></w:rPr><w:t xml:space="preserve">`)
		if f.Text == "" {
			f.Text = "1"
		}
		m.literal(f.Text)
		m.add("</w:t></w:r>")
	}
	m.add(`<w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`)
}
