package word

import (
	"errors"
	"strconv"
)

// FormField holds a legacy textinput, checkbox or dropdown. Dropdown values are zero-based indices.
type FormField struct {
	Kind, Name, Default, Value string
	Entries                    []string
	// Labelled selects the compact checkbox followed by a label in the paragraph's runs.
	Labelled bool
}

// Choice pairs a machine value with the displayed label.
type Choice struct{ Value, Label string }

// Control represents a structured plainText, comboBox, dropDownList or date control.
type Control struct {
	Kind, Alias, Tag, Value string
	Choices                 []Choice
}

// Ruby annotates base text with pronunciation. Sizes use half-points.
type Ruby struct {
	Base, Annotation, Alignment, Language string
	Size, Raise, BaseSize                 uint16
}

// Revision records the author and optional ISO timestamp of an insertion or deletion.
type Revision struct {
	Author, Date string
	Deleted      bool
}

func (m *markup) beginRevision(r *Revision) string {
	tag := "ins"
	if r.Deleted {
		tag = "del"
	}
	m.markID++
	m.format(`<w:%s w:id="%d" w:author="`, tag, m.markID)
	m.literal(r.Author)
	if r.Date != "" {
		m.add(`" w:date="`)
		m.literal(r.Date)
	}
	m.add(`">`)
	return tag
}
func (m *markup) ruby(r *Ruby) {
	align := r.Alignment
	switch align {
	case "":
		align = "distributeSpace"
	case "center", "distributeSpace", "distributeLetter", "left", "right", "rightVertical":
	default:
		m.err = errors.New("word: invalid ruby alignment")
		return
	}
	m.add("<w:p><w:r><w:ruby><w:rubyPr>")
	m.property("rubyAlign", align)
	for _, v := range []struct {
		tag  string
		n, d uint16
	}{{"hps", r.Size, 12}, {"hpsRaise", r.Raise, 22}, {"hpsBaseText", r.BaseSize, 24}} {
		if v.n == 0 {
			v.n = v.d
		}
		m.property(v.tag, strconv.Itoa(int(v.n)))
	}
	lang := r.Language
	if lang == "" {
		lang = "ja-JP"
	}
	m.property("lid", lang)
	m.add("</w:rubyPr><w:rt><w:r><w:rPr/><w:t>")
	m.literal(r.Annotation)
	m.add("</w:t></w:r></w:rt><w:rubyBase><w:r><w:rPr/><w:t>")
	m.literal(r.Base)
	m.add("</w:t></w:r></w:rubyBase></w:ruby></w:r></w:p>")
}
func (m *markup) control(c *Control) {
	m.markID++
	m.add("<w:sdt><w:sdtPr>")
	m.property("alias", c.Alias)
	m.property("tag", c.Tag)
	m.property("id", strconv.Itoa(m.markID))
	m.property("lock", "sdtLocked")
	kind := c.Kind
	if kind == "" {
		kind = "comboBox"
	}
	switch kind {
	case "plainText":
		m.add("<w:text/>")
	case "date":
		m.add(`<w:date><w:dateFormat w:val="d/M/yyyy"/><w:lid w:val="en-US"/><w:storeMappedDataAs w:val="dateTime"/><w:calendar w:val="gregorian"/></w:date>`)
	case "comboBox", "dropDownList":
		m.add("<w:" + kind + ">")
		for _, item := range c.Choices {
			m.add(`<w:listItem w:displayText="`)
			m.literal(item.Label)
			m.add(`" w:value="`)
			m.literal(item.Value)
			m.add(`"/>`)
		}
		m.add("</w:" + kind + ">")
	default:
		m.err = errors.New("word: invalid control")
		return
	}
	m.add(`</w:sdtPr><w:sdtContent><w:r><w:t xml:space="preserve">`)
	m.literal(c.Value)
	m.add("</w:t></w:r></w:sdtContent></w:sdt>")
}
func (m *markup) form(f *FormField) {
	m.add(`<w:r><w:fldChar w:fldCharType="begin"><w:ffData>`)
	pr := "<w:rPr/>"
	if f.Labelled {
		pr = ""
	} else {
		m.property("enabled", "1")
	}
	m.property("name", f.Name)
	m.property("calcOnExit", "0")
	value := f.Value
	if value == "" {
		value = f.Default
	}
	instruction := "FORMTEXT"
	switch f.Kind {
	case "", "textinput":
		m.add("<w:textInput>")
		m.property("default", f.Default)
		m.add("</w:textInput>")
	case "checkbox":
		instruction = "FORMCHECKBOX"
		m.add("<w:checkBox><w:sizeAuto/>")
		flag := func(s string) string {
			if s == "" || s == "0" || s == "false" {
				return "0"
			}
			return "1"
		}
		m.property("default", flag(f.Default))
		if f.Labelled {
			instruction = " FORMCHECKBOX "
		} else {
			m.property("checked", flag(value))
		}
		m.add("</w:checkBox>")
	case "dropdown":
		instruction = "FORMDROPDOWN"
		m.add("<w:ddList>")
		for _, s := range []string{value, f.Default} {
			if s != "" {
				if i, e := strconv.Atoi(s); e != nil || i < 0 || i >= len(f.Entries) {
					m.err = errors.New("word: invalid choice index")
					return
				}
			}
		}
		m.property("result", value)
		m.property("default", f.Default)
		for _, entry := range f.Entries {
			m.add(`<w:listEntry w:val="`)
			m.literal(entry)
			m.add(`"/>`)
		}
		m.add("</w:ddList>")
	default:
		m.err = errors.New("word: invalid control")
		return
	}
	m.add(`</w:ffData></w:fldChar></w:r><w:r>` + pr + `<w:instrText xml:space="preserve">` + instruction + `</w:instrText></w:r><w:r>` + pr + `<w:fldChar w:fldCharType="separate"/></w:r>`)
	if !f.Labelled {
		m.add(`<w:r><w:rPr/><w:t xml:space="preserve">`)
		m.literal(value)
		m.add("</w:t></w:r>")
	}
	m.add(`<w:r>` + pr + `<w:fldChar w:fldCharType="end"/></w:r>`)
}
