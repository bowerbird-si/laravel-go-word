package word

import "errors"

// Field is a Word instruction with an unevaluated cached result.
type Field string

const (
	PageField     Field = "PAGE"
	PagesField    Field = "NUMPAGES"
	DateField     Field = "DATE"
	FilenameField Field = "FILENAME"
)

// Title appends a heading. Depth zero denotes the document title.
func (s *Section) Title(text string, depth uint8) *Paragraph {
	p := s.Text(text)
	p.Heading = &depth
	return p
}

// Field adds a simple field, e.g. section.Field(PageField).
func (s *Section) Field(kind Field) *Paragraph { p := s.Paragraph(); p.Field = kind; return p }

// PageBreak starts a new page in the current section.
func (s *Section) PageBreak() { s.Paragraph().PageBreak = true }

// TextBreak appends a blank paragraph.
func (s *Section) TextBreak() { s.Paragraph().TextBreak = true }

// LineBreak inserts a soft line break between runs.
func (p *Paragraph) LineBreak() *Paragraph {
	p.Runs = append(p.Runs, Run{Text: "\n", LineBreak: true})
	return p
}
func (m *markup) block(p *Paragraph) bool {
	switch {
	case p.Instruction != nil:
		m.instruction(*p.Instruction)
	case p.Bookmark != "":
		m.format(`<w:bookmarkStart w:id="%d" w:name="`, m.bookmark)
		m.literal(p.Bookmark)
		m.format(`"/><w:bookmarkEnd w:id="%d"/>`, m.bookmark)
		m.bookmark++
	case p.PageBreak:
		m.add(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`)
	case p.TextBreak:
		m.add("<w:p/>")
	case p.Field != "":
		switch p.Field {
		case PageField, PagesField, DateField, FilenameField:
		default:
			m.err = errors.New("word: unknown field")
			return true
		}
		m.format(`<w:p><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve"> %s </w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:rPr><w:noProof/></w:rPr><w:t>1</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`, p.Field)
	case p.Heading != nil && p.Style == "" && !p.hasNote():
		m.add("<w:p>")
		if name := m.titles[*p.Heading]; name != "" {
			m.add("<w:pPr>")
			m.property("pStyle", name)
			m.add("</w:pPr>")
		}
		if *p.Heading != 0 {
			m.format(`<w:bookmarkStart w:id="%d" w:name="_Toc%d"/>`, m.bookmark, m.titleIndex)
		}
		for _, run := range p.Runs {
			m.add(`<w:r><w:t xml:space="preserve">`)
			m.literal(run.Text)
			m.add("</w:t></w:r>")
		}
		if *p.Heading != 0 {
			m.format(`<w:bookmarkEnd w:id="%d"/>`, m.bookmark)
			m.bookmark++
		}
		m.titleIndex++
		m.add("</w:p>")
	default:
		return false
	}
	return true
}

func (p *Paragraph) hasNote() bool {
	for _, r := range p.Runs {
		if r.Note != nil {
			return true
		}
	}
	return false
}
