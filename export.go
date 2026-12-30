package word

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

// HTMLOptions configures standalone HTML delivery.
type HTMLOptions struct {
	IncludeHeadersAndFooters bool
	GenericFont, WhiteSpace  string
	Edit                     func(string) (string, error)
}

// HTML writes escaped HTML. Running stories are omitted by default.
func (d *Document) HTML() (string, error) { return d.HTMLWith(HTMLOptions{}) }

type htmlOutput struct {
	names map[string]int
	markup
	notes   []*Note
	numbers []Numbering
}

// Use the same HTML entity spellings as the Rust writer.
var htmlEntities = strings.NewReplacer("&#39;", "'", "&#34;", "&quot;", "&#x9;", "\t", "&#xA;", "\n", "&#xD;", "&#13;")

func (m *htmlOutput) literal(s string) { m.escape(s, htmlEntities) }

// HTMLWith renders HTML using the supplied options.
func (d *Document) HTMLWith(o HTMLOptions) (string, error) {
	if e := d.checkNumbering(); e != nil {
		return "", e
	}
	if e := d.Validate(); e != nil {
		return "", e
	}
	m := htmlOutput{names: numberIndex(d.Numbering), numbers: d.Numbering}
	m.add(`<!doctype html><html><head><meta charset="utf-8"/><title>`)
	m.literal(d.Properties.Title)
	m.add("</title><style>body{")
	switch o.GenericFont {
	case "serif", "sans-serif", "monospace", "cursive", "fantasy", "system-ui", "math", "emoji", "fangsong":
		m.add("font-family:" + o.GenericFont + ";")
	}
	switch o.WhiteSpace {
	case "normal", "nowrap", "pre", "pre-line", "pre-wrap", "initial", "inherit":
		m.add("white-space:" + o.WhiteSpace + ";")
	}
	m.add("}</style></head><body>")
	for i, s := range d.Sections {
		m.format(`<div style="page:page%d">`, i+1)
		if o.IncludeHeadersAndFooters && len(s.Header) > 0 {
			m.add("<header>")
			m.blocks(s.Header, 0)
			m.add("</header>")
		}
		m.blocks(s.Paragraphs, 0)
		if o.IncludeHeadersAndFooters && len(s.Footer) > 0 {
			m.add("<footer>")
			m.blocks(s.Footer, 0)
			m.add("</footer>")
		}
		m.add("</div>")
	}
	if len(m.notes) > 0 {
		m.add("<hr/>")
	}
	for i, n := range m.notes {
		m.format(`<p id="note-%d">`, i+1)
		// The DOCX note separator is already implicit in the HTML paragraph.
		m.inline(n.content(), true)
		m.add("</p>")
	}
	m.add("</body></html>")
	if m.err != nil {
		return "", m.err
	}
	if o.Edit != nil {
		return o.Edit(m.String())
	}
	return m.String(), nil
}
func (m *htmlOutput) blocks(ps []*Paragraph, depth int) {
	if depth > 30 {
		m.err = ErrLimit
		return
	}
	var tags []string
	var previous *ListItem
	for _, p := range ps {
		if m.err != nil {
			return
		}
		if p == nil {
			m.err = errors.New("word: nil paragraph")
			return
		}
		if p.Field != "" && len(p.Runs) == 0 {
			continue
		}
		var item *ListItem
		if p.List != nil {
			item = p.List
		}
		target := 0
		if item != nil {
			target = int(item.Level) + 1
			if target > 9 {
				m.err = errors.New("word: invalid list depth")
				return
			}
		}
		if previous != nil && item != nil && (item.Instance != previous.Instance || item.Preset != previous.Preset || item.Name != previous.Name) {
			closeLists(m, tags, 0)
			tags = nil
		}
		if len(tags) > target {
			closeLists(m, tags, target)
			tags = tags[:target]
		}
		if target > 0 {
			if target == len(tags) {
				m.add("</li><li>")
			}
			for len(tags) < target {
				i := len(tags)
				levels := preset(item.Preset).Levels
				if j, ok := m.names[item.Name]; ok && len(m.numbers[j].Levels) > i {
					levels = m.numbers[j].Levels
				}
				level := levels[i]
				tag := "ul"
				if level.Format != "bullet" {
					tag = "ol"
				}
				tags = append(tags, tag)
				m.add("<" + tag)
				if tag == "ol" {
					if marker := map[string]string{"upperLetter": "A", "lowerLetter": "a", "upperRoman": "I", "lowerRoman": "i"}[level.Format]; marker != "" {
						m.add(` type="` + marker + `"`)
					}
					if level.Start != nil && *level.Start != 1 {
						m.format(` start="%d"`, *level.Start)
					}
				}
				m.add("><li>")
			}
		}
		previous = item
		if p.TextBox != nil {
			m.add("<div>")
			m.blocks(p.TextBox.Content, depth+1)
			m.add("</div>")
			continue
		}
		if t := p.Table; t != nil {
			m.add("<table")
			if t.Border != nil {
				w := strconv.FormatFloat(float64(*t.Border)/20, 'f', -1, 64)
				m.add(` style="table-layout:auto`)
				for _, side := range []string{"left", "top", "right", "bottom"} {
					m.add(";border-" + side + "-width:" + w + "pt")
				}
				m.add(`"`)
			}
			m.add(">")
			for _, row := range t.Rows {
				m.add("<tr>")
				for _, c := range row {
					m.add("<td")
					if c.Span > 1 {
						m.format(` colspan="%d"`, c.Span)
					}
					m.add(">")
					m.blocks(c.Content, depth+1)
					m.add("</td>")
				}
				m.add("</tr>")
			}
			m.add("</table>")
			continue
		}
		if p.PageBreak {
			m.add(`<div style="height:0;margin:0;overflow:hidden;padding:0;page-break-before:always">&#160;</div>`)
			continue
		}
		if p.TextBreak {
			m.add("<p>&#160;</p>")
			continue
		}
		if f := p.Instruction; f != nil {
			if f.Text != "" {
				m.add("<p>")
				m.literal(f.Text)
				m.add("</p>")
			}
			continue
		}
		if len(p.Formula) > 0 {
			xml, e := mathML(p.Formula)
			if e != nil {
				m.err = e
				return
			}
			m.add(`<math alttext="`)
			m.literal(linear(p.Formula))
			m.add(`"` + strings.TrimPrefix(xml, "<math"))
			continue
		}
		if r := p.Ruby; r != nil {
			lang := r.Language
			if lang == "" {
				lang = "ja-JP"
			}
			align := "space-between"
			switch r.Alignment {
			case "center":
				align = "center"
			case "left":
				align = "start"
			case "distributeLetter":
				align = "space-around"
			}
			m.add(`<ruby lang="`)
			m.literal(lang)
			m.format(`" style="font-size:%dpt;ruby-align:%s">`, fallbackSize(r.BaseSize, 24), align)
			m.literal(r.Base)
			m.format(` <rp>(</rp><rt style="font-size:%dpt">`, fallbackSize(r.Size, 12))
			m.literal(r.Annotation)
			m.add("</rt><rp>)</rp></ruby>")
			continue
		}
		tag := "p"
		if p.Heading != nil {
			tag = "h" + strconv.Itoa(int(*p.Heading))
		} else if len(p.Style) == 8 && strings.HasPrefix(p.Style, "Heading") && p.Style[7] >= '1' && p.Style[7] <= '6' {
			tag = "h" + p.Style[7:]
		}
		m.add("<" + tag)
		switch p.Format.Alignment {
		case "start", "left":
			m.add(` style="text-align:left"`)
		case "end", "right":
			m.add(` style="text-align:right"`)
		case "center":
			m.add(` style="text-align:center"`)
		case "both":
			m.add(` style="text-align:justify"`)
		}
		m.add(">")
		if p.Bookmark != "" {
			m.add(`<a name="`)
			m.literal(p.Bookmark)
			m.add(`"></a>`)
		}
		if pic := p.Picture; pic != nil {
			w, h := pic.Dimensions()
			if len(pic.data) == 0 || base64.StdEncoding.EncodedLen(len(pic.data)) > maxOutput-m.Len() {
				m.err = ErrLimit
				return
			}
			m.add(`<img border="0"`)
			if pic.Alt != "" {
				m.add(` alt="`)
				m.literal(pic.Alt)
				m.add(`"`)
			}
			m.format(` style="width:%gpx;height:%gpx" src="data:image/%s;base64,%s"/>`, w, h, pic.kind, base64.StdEncoding.EncodeToString(pic.data))
		}
		m.inline(p.Runs, false)
		m.add("</" + tag + ">")
	}
	closeLists(m, tags, 0)
}
func closeLists(m *htmlOutput, tags []string, keep int) {
	for i := len(tags) - 1; i >= keep; i-- {
		m.add("</li></" + tags[i] + ">")
	}
}
func fallbackSize(n, d uint16) uint16 {
	if n == 0 {
		return d
	}
	return n
}
func (m *htmlOutput) inline(runs []Run, inNote bool) {
	for _, r := range runs {
		if m.err != nil {
			return
		}
		if r.LineBreak {
			m.add("<br/>\n")
			continue
		}
		if n := r.Note; n != nil {
			if inNote {
				m.err = errors.New("word: nested note")
				return
			}
			i := len(m.notes)
			m.notes = append(m.notes, n)
			kind := "footnote"
			if n.Endnote {
				kind = "endnote"
			}
			m.format(`<a name="%s-%d"></a><a class="NoteRef" href="#note-%d"><sup>%d</sup></a>`, kind, i, i+1, i+1)
			continue
		}
		if r.Link != nil {
			href, e := r.Link.destination()
			if e != nil {
				m.err = e
				return
			}
			m.add(`<a href="`)
			m.literal(href)
			m.add(`">`)
		}
		tag := "ins"
		if rev := r.Revision; rev != nil {
			if rev.Deleted {
				tag = "del"
			}
			prop, _ := json.Marshal(map[string]any{"changed": map[string]string{"author": rev.Author}})
			m.add("<" + tag + ` data-phpword-prop="`)
			m.literal(string(prop))
			m.add(`" title="`)
			m.literal(rev.Author)
			if rev.Date != "" {
				m.literal(" - " + strings.TrimSuffix(strings.Replace(rev.Date, "T", " ", 1), "Z"))
			}
			m.add(`">`)
		}
		f := r.Font
		var css []string
		if f.Bold != nil && *f.Bold {
			css = append(css, "font-weight:bold")
		}
		if f.Italic != nil && *f.Italic {
			css = append(css, "font-style:italic")
		}
		if f.RTL {
			css = append(css, "direction:rtl")
		} else if f.LTR {
			css = append(css, "direction:ltr")
		}
		if f.Hidden {
			css = append(css, "display:none")
		}
		if f.Size > 0 && f.Size <= 819 {
			css = append(css, "font-size:"+strconv.FormatFloat(f.Size, 'f', -1, 64)+"pt")
		}
		if validColour(f.Colour) {
			css = append(css, "color:#"+f.Colour)
		}
		if f.Underline != "" {
			css = append(css, "text-decoration:underline")
		}
		if f.Strike != nil && *f.Strike {
			css = append(css, "text-decoration:line-through")
		}
		if f.Name != "" && !strings.ContainsAny(f.Name, ";'\\\n\r{}") {
			css = append(css, "font-family:'"+f.Name+"'")
		}
		if len(css) > 0 {
			m.add(`<span style="`)
			m.literal(strings.Join(css, ";"))
			m.add(`">`)
		}
		if r.Text == "" && len(css) > 0 && len(runs) == 1 {
			m.add("&#160;")
		} else {
			m.literal(r.Text)
		}
		if len(css) > 0 {
			m.add("</span>")
		}
		if r.Revision != nil {
			m.add("</" + tag + ">")
		}
		if r.Link != nil {
			m.add("</a>")
		}
	}
}
func linear(atoms []Atom) string {
	group := func(s string) string {
		if strings.ContainsAny(s, "+-*/ ") {
			return "(" + s + ")"
		}
		return s
	}
	var out strings.Builder
	for _, a := range atoms {
		switch a.Kind {
		case "fraction":
			out.WriteString(group(a.Value) + "/" + group(a.Second))
		case "power":
			out.WriteString(group(a.Value) + "^" + group(a.Second))
		default:
			out.WriteString(a.Value)
		}
	}
	return out.String()
}
