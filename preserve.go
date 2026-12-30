package word

import (
	"errors"
	"strings"
)

func (m *markup) preserve(text string) {
	m.add("<w:p>")
	for len(text) > 0 {
		before, rest, opened := strings.Cut(text, "{")
		code, after, closed := strings.Cut(rest, "}")
		if !opened || !closed {
			before = text
		}
		if before != "" {
			m.add(`<w:r><w:t xml:space="preserve">`)
			m.literal(before)
			m.add("</w:t></w:r>")
		}
		if !opened || !closed {
			break
		}
		m.add(`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve">`)
		m.literal(code)
		m.add(`</w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r>`)
		text = after
	}
	m.add("</w:p>")
}

// SetStory replaces a default, first or even header or footer.
func (s *Section) SetStory(footer bool, variant string, body []*Paragraph) error {
	var slot *[]*Paragraph
	switch variant {
	case "default":
		slot = &s.Header
		if footer {
			slot = &s.Footer
		}
	case "first":
		slot = &s.FirstHeader
		if footer {
			slot = &s.FirstFooter
		}
	case "even":
		slot = &s.EvenHeader
		if footer {
			slot = &s.EvenFooter
		}
	default:
		return errors.New("word: invalid story type")
	}
	*slot = body
	return nil
}
