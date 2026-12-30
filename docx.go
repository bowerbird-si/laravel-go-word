package word

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"unicode/utf8"
)

const maxOutput = 128 << 20

// ErrLimit signals a document exceeding a resource budget.
var ErrLimit = errors.New("word: resource limit exceeded")

type markup struct {
	runIndex    int
	closing     map[int][]int
	headings    []*Paragraph
	annotations *annotations
	markID      int
	titles      map[uint8]string
	rtl         bool
	titleIndex  int
	lists       *numbering
	pictures    *pictures
	rels        *markup
	linkID      int
	bookmark    int
	depth       int
	chartID     int
	strings.Builder
	err error
}

func (m *markup) add(s string) {
	if m.err != nil {
		return
	}
	if len(s) > maxOutput-m.Len() {
		m.err = ErrLimit
		return
	}
	m.WriteString(s)
}
func (m *markup) format(f string, args ...any) {
	if m.err == nil {
		m.add(fmt.Sprintf(f, args...))
	}
}
func (m *markup) literal(s string) { m.escape(s, nil) }
func (m *markup) escape(s string, entities *strings.Replacer) {
	if m.err != nil {
		return
	}
	if len(s) > maxOutput-m.Len() {
		m.err = ErrLimit
		return
	}
	if !utf8.ValidString(s) {
		m.err = errors.New("word: invalid UTF-8")
		return
	}
	for _, r := range s {
		if r < 32 && r != 9 && r != 10 && r != 13 || r == 0xfffe || r == 0xffff {
			m.err = errors.New("word: invalid XML character")
			return
		}
	}
	var b bytes.Buffer
	for len(s) > 0 {
		end := min(len(s), 4096)
		for end < len(s) && !utf8.RuneStart(s[end]) {
			end--
		}
		b.Reset()
		if e := xml.EscapeText(&b, []byte(s[:end])); e != nil {
			m.err = e
			return
		}
		if entities == nil {
			m.add(b.String())
		} else {
			m.add(entities.Replace(b.String()))
		}
		if m.err != nil {
			return
		}
		s = s[end:]
	}
}
func (m *markup) property(tag, value string) {
	if value != "" {
		m.add("<w:" + tag + " w:val=\"")
		m.literal(value)
		m.add("\"/>")
	}
}
func (m *markup) font(f Font) {
	m.add("<w:rPr>")
	m.property("rStyle", f.Style)
	if f.Name != "" {
		m.add("<w:rFonts")
		for _, n := range []string{"ascii", "hAnsi", "eastAsia", "cs"} {
			m.add(" w:" + n + "=\"")
			m.literal(f.Name)
			m.add("\"")
		}
		m.add("/>")
	}
	m.property("color", f.Colour)
	if f.Size != 0 {
		if f.Size < 0.5 || f.Size > 819 || math.IsNaN(f.Size) {
			m.err = errors.New("word: invalid font size")
			return
		}
		n := fmt.Sprint(math.Round(f.Size * 2))
		m.property("sz", n)
		m.property("szCs", n)
	}
	for _, p := range []struct {
		k string
		v *bool
	}{{"b", f.Bold}, {"bCs", f.Bold}, {"i", f.Italic}, {"iCs", f.Italic}, {"strike", f.Strike}, {"smallCaps", f.SmallCaps}, {"caps", f.AllCaps}} {
		if p.v != nil {
			v := "0"
			if *p.v {
				v = "1"
			}
			m.property(p.k, v)
		}
	}
	if f.Underline != "none" {
		m.property("u", f.Underline)
	}
	if f.Hidden {
		m.property("vanish", "1")
	}
	if f.NoProof {
		m.property("noProof", "1")
	}
	m.language(f)
	if f.RTL {
		m.add("<w:rtl/>")
	}
	if f.DoubleStrike {
		m.property("dstrike", "1")
	}
	m.property("vertAlign", f.Vertical)
	m.property("highlight", f.Highlight)
	for _, pair := range []struct {
		k string
		v int
	}{{"w", int(f.Scale)}, {"spacing", int(f.Spacing)}, {"kern", 2 * int(f.Kerning)}, {"position", int(f.Position)}} {
		if pair.v != 0 {
			m.property(pair.k, fmt.Sprint(pair.v))
		}
	}
	m.add("</w:rPr>")
}
func (m *markup) paragraphs(ps []*Paragraph) {
	for _, p := range ps {
		if m.err != nil {
			return
		}
		if p == nil {
			m.err = errors.New("word: nil paragraph")
			return
		}
		if p.Ruby != nil {
			m.ruby(p.Ruby)
			continue
		}
		if p.TOC != nil {
			m.contents(p.TOC)
			continue
		}
		if p.Shape != nil {
			m.shape(p.Shape)
			continue
		}
		if m.block(p) {
			continue
		}
		if p.Table != nil {
			m.table(p.Table)
			if m.err != nil {
				return
			}
			if len(p.Runs) == 0 && len(p.Formula) == 0 && p.Chart == nil {
				continue
			}
		}
		if (p.Chart != nil || p.Preserve != "") && p.Style == "" && reflect.DeepEqual(p.Format, ParagraphFormat{}) || p.Picture != nil && p.Picture.Watermark || len(p.Runs) == 1 && p.Runs[0].Link != nil && !p.Runs[0].HTMLLink && p.Style == "" && p.List == nil && reflect.DeepEqual(p.Format, ParagraphFormat{}) {
			m.add("<w:p>")
		} else if len(p.Formula) > 0 && p.Style == "" {
			m.add("<w:p><w:r><w:rPr/></w:r>")
		} else {
			m.add("<w:p><w:pPr>")
			m.property("pStyle", p.Style)
			format := p.Format
			format.Bidi = format.Bidi || m.rtl
			m.paragraphFormat(format, p.List)
			m.add("</w:pPr>")
		}
		if p.Preserve != "" && len(p.Runs) == 0 && len(p.importedFields) == 0 {
			m.preserve(p.Preserve)
		}
		if p.Object != nil {
			m.object(p.Object)
		}
		if p.Picture != nil {
			m.picture(p.Picture)
		}
		if p.TextBox != nil {
			m.textBox(p.TextBox)
		}
		if p.Form != nil {
			m.form(p.Form)
		}
		if p.Control != nil {
			m.control(p.Control)
		}
		m.formula(p.Formula)
		if p.Chart != nil {
			m.chartID++
			p.Chart.inline(m, m.chartID)
		}
		pos := 0
		for _, f := range p.importedFields {
			if f.start < pos || f.end < f.start || f.end > len(p.Runs) {
				continue
			}
			m.runs(p.Runs[pos:f.start])
			m.add(`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve">`)
			m.literal(f.code)
			m.add(`</w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r>`)
			m.runs(p.Runs[f.start:f.end])
			m.add(`<w:r><w:fldChar w:fldCharType="end"/></w:r>`)
			pos = f.end
		}
		m.runs(p.Runs[pos:])
		m.add("</w:p>")
	}
}
func relationship(id, kind, target string) string {
	return fmt.Sprintf(`<Relationship Id="%s" Type="%s/%s" Target="%s"/>`, id, relNS, kind, target)
}

// DOCX serializes a Word2007 package in memory. For example, data, err := doc.DOCX().
func (d *Document) DOCX() ([]byte, error) {
	if e := d.checkNumbering(); e != nil {
		return nil, e
	}
	parts := map[string][]byte{"_rels/.rels": []byte(relsStart + relationship("doc", "officeDocument", "word/document.xml") + "</Relationships>")}
	var body, styles, types, rels markup
	body.annotations = &annotations{}
	body.rels = &rels
	body.titles = map[uint8]string{}
	for _, v := range d.Styles {
		if v.Heading != nil {
			body.titles[*v.Heading] = v.Name
		}
	}
	body.rtl = d.Defaults.RTL != nil && *d.Defaults.RTL
	body.lists = &numbering{defs: append([]Numbering(nil), d.Numbering...)}
	body.add(docStart)
	for _, s := range d.Sections {
		if s != nil {
			for _, p := range s.Paragraphs {
				if p != nil && p.Heading != nil {
					body.headings = append(body.headings, p)
				}
			}
		}
	}
	types.add(typesStart)
	if err := d.Properties.write(parts, &types); err != nil {
		return nil, err
	}
	rels.add(relsStart + relationship("styles", "styles", "styles.xml"))
	rels.add(relationship("settings", "settings", "settings.xml"))
	types.format(`<Override PartName="/word/settings.xml" ContentType="%ssettings+xml"/>`, contentType)
	settings, err := d.Settings.xml(d.Editing)
	if err != nil {
		return nil, err
	}
	parts["word/settings.xml"] = settings
	if err := d.writeStyles(&styles); err != nil {
		return nil, err
	}
	for _, f := range d.Fonts {
		styles.add(`<w:style w:type="character" w:styleId="`)
		styles.literal(f.Name)
		styles.add(`">`)
		styles.property("name", f.Name)
		styles.font(f.Font)
		styles.add("</w:style>")
	}
	styles.add("</w:styles>")
	if styles.err != nil {
		return nil, styles.err
	}
	parts["word/styles.xml"] = []byte(styles.String())
	total := styles.Len()
	body.pictures = &pictures{parts: parts, types: &types, total: &total}
	storyCount := map[string]int{}
	for i, s := range d.Sections {
		if s == nil {
			return nil, errors.New("word: nil section")
		}
		id := body.chartID
		for _, p := range s.Paragraphs {
			if p == nil || p.Chart == nil {
				continue
			}
			id++
			if len(parts) >= 4093 {
				return nil, ErrLimit
			}
			b, e := p.Chart.xml()
			if e != nil {
				return nil, e
			}
			total += len(b)
			if total > maxOutput {
				return nil, ErrLimit
			}
			name := fmt.Sprintf("charts/chart%d.xml", id)
			parts["word/"+name] = b
			rels.add(relationship(fmt.Sprintf("chart%d", id), "chart", name))
			types.format(`<Override PartName="/word/%s" ContentType="%s"/>`, name, chartType)
		}
		body.paragraphs(s.Paragraphs)
		if i+1 < len(d.Sections) {
			body.add("<w:p><w:pPr>")
		}
		body.add("<w:sectPr>")
		for _, story := range []struct {
			kind, root, variant string
			ps                  []*Paragraph
		}{{"header", "hdr", "first", s.FirstHeader}, {"header", "hdr", "even", s.EvenHeader}, {"header", "hdr", "default", s.Header}, {"footer", "ftr", "first", s.FirstFooter}, {"footer", "ftr", "even", s.EvenFooter}, {"footer", "ftr", "default", s.Footer}} {
			if len(story.ps) == 0 {
				continue
			}
			if len(parts) >= 4093 {
				return nil, errors.New("word: too many stories")
			}
			storyCount[story.kind]++
			id := fmt.Sprintf("%s%d", story.kind, storyCount[story.kind])
			name := id + ".xml"
			var x, links markup
			x.rels = &links
			x.titles = body.titles
			x.rtl = body.rtl
			x.lists = body.lists
			x.pictures = body.pictures
			x.format(`<w:%s xmlns:w="%s">`, story.root, wordNS)
			x.paragraphs(story.ps)
			x.format("</w:%s>", story.root)
			if x.err != nil {
				return nil, x.err
			}
			if links.Len() > 0 {
				parts["word/_rels/"+name+".rels"] = []byte(relsStart + links.String() + "</Relationships>")
				total += links.Len()
			}
			total += x.Len()
			if total > maxOutput {
				return nil, ErrLimit
			}
			parts["word/"+name] = []byte(x.String())
			rels.add(relationship(id, story.kind, name))
			types.format(`<Override PartName="/word/%s" ContentType="%s%s+xml"/>`, name, contentType, story.kind)
			body.format(`<w:%sReference w:type="%s" r:id="%s"/>`, story.kind, story.variant, id)
		}
		body.noteNumbering(s.NoteNumbering)
		p := s.Page
		if p.Width == 0 || p.Height == 0 || p.Columns == 0 {
			return nil, errors.New("word: invalid page layout")
		}
		orientation := "portrait"
		if p.Width > p.Height {
			orientation = "landscape"
		}
		switch p.BreakType {
		case "nextPage", "continuous", "nextColumn", "evenPage", "oddPage":
			body.property("type", p.BreakType)
		}
		body.format(`<w:pgSz w:w="%d" w:h="%d" w:orient="%s"/><w:pgMar w:top="%d" w:right="%d" w:bottom="%d" w:left="%d" w:header="%d" w:footer="%d" w:gutter="%d"/>`, p.Width, p.Height, orientation, p.Margins[0], p.Margins[1], p.Margins[2], p.Margins[3], p.HeaderHeight, p.FooterHeight, p.Gutter)
		body.pageDetails(p)
		if p.NumberStart != nil {
			body.format(`<w:pgNumType w:start="%d"/>`, *p.NumberStart)
		}
		body.format(`<w:cols w:num="%d" w:space="%d"/>`, p.Columns, p.Gap)
		switch p.Vertical {
		case "top", "center", "both", "bottom":
			body.property("vAlign", p.Vertical)
		}
		if len(s.FirstHeader)+len(s.FirstFooter) > 0 {
			body.add("<w:titlePg/>")
		}
		body.add("</w:sectPr>")
		if i+1 < len(d.Sections) {
			body.add("</w:pPr></w:p>")
		}
		if body.err != nil {
			return nil, body.err
		}
	}
	body.add("</w:body></w:document>")
	if len(body.lists.defs) > 0 {
		data, e := body.lists.xml()
		if e != nil {
			return nil, e
		}
		parts["word/numbering.xml"] = data
		rels.add(relationship("numbering", "numbering", "numbering.xml"))
		types.format(`<Override PartName="/word/numbering.xml" ContentType="%snumbering+xml"/>`, contentType)
	}
	if len(body.closing) != 0 {
		return nil, errors.New("word: invalid comment range")
	}
	if e := body.annotations.write(parts, &rels, &types); e != nil {
		return nil, e
	}
	types.add("</Types>")
	rels.add("</Relationships>")
	for name, m := range map[string]*markup{"word/document.xml": &body, "[Content_Types].xml": &types, "word/_rels/document.xml.rels": &rels} {
		if m.err != nil {
			return nil, m.err
		}
		parts[name] = []byte(m.String())
	}
	return pack(parts)
}
func pack(parts map[string][]byte) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	keys := make([]string, 0, len(parts))
	left := maxOutput
	for name, data := range parts {
		if len(data) > left {
			return nil, ErrLimit
		}
		left -= len(data)
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		w, e := z.Create(name)
		if e != nil {
			return nil, e
		}
		if _, e = w.Write(parts[name]); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	if buf.Len() > maxOutput {
		return nil, ErrLimit
	}
	return buf.Bytes(), nil
}

func (m *markup) run(r Run) {
	if r.LineBreak {
		m.add("<w:r><w:br/></w:r>")
		return
	}
	rev := ""
	if r.Revision != nil {
		rev = m.beginRevision(r.Revision)
	}
	if r.Link != nil {
		m.hyperlink(*r.Link)
	}
	m.add("<w:r>")
	if r.Link == nil || r.HTMLLink || r.Font != (Font{}) {
		r.Font.RTL = r.Font.RTL || m.rtl
		m.font(r.Font)
	}
	tag := "t"
	if rev == "del" {
		tag = "delText"
	}
	m.add(`<w:` + tag + ` xml:space="preserve">`)
	m.literal(r.Text)
	m.add("</w:" + tag + "></w:r>")
	if r.Link != nil {
		m.add("</w:hyperlink>")
	}
	if rev != "" {
		m.add("</w:" + rev + ">")
	}
	if m.err != nil {
		return
	}
}
