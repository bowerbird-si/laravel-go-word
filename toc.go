package word

import "errors"

// TOC inserts a table of contents with links to headings, including later additions.
// A nil maximum selects nine, while an explicit zero includes every depth.
type TOC struct {
	Font           Font
	Min            uint8
	Max            *uint8
	TabPos, Indent uint16
	TabLeader      string
}

func (m *markup) contents(t *TOC) {
	minDepth, maxDepth := max(t.Min, 1), uint8(9)
	if t.Max != nil {
		maxDepth = *t.Max
	}
	pos, step, leader := t.TabPos, t.Indent, t.TabLeader
	if pos == 0 {
		pos = 9062
	}
	if step == 0 {
		step = 200
	}
	if leader == "" {
		leader = "dot"
	}
	switch leader {
	case "none", "dot", "hyphen", "underscore", "heavy", "middleDot":
	default:
		m.err = errors.New("word: invalid tab leader")
		return
	}
	first := true
	for index, p := range m.headings {
		depth := *p.Heading
		if depth < minDepth || maxDepth > 0 && depth > maxDepth {
			continue
		}
		m.format(`<w:p><w:pPr><w:tabs><w:tab w:leader="%s" w:pos="%d" w:val="right"/></w:tabs>`, leader, pos)
		if depth > 1 {
			m.format(`<w:ind w:left="%d"/>`, int(depth-1)*int(step))
		}
		m.add("</w:pPr>")
		if first {
			m.format(`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>TOC \o %d-%d \h \z \u</w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r>`, minDepth, maxDepth)
			first = false
		}
		m.format(`<w:hyperlink w:anchor="_Toc%d" w:history="1"><w:r>`, index)
		m.font(t.Font)
		m.add(`<w:t xml:space="preserve">`)
		for _, r := range p.Runs {
			m.literal(r.Text)
		}
		m.format(`</w:t></w:r><w:r><w:tab/></w:r><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>PAGEREF %d \h</w:instrText></w:r>`, index)
		if p.KnownPage != 0 {
			m.format(`<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>%d</w:t></w:r>`, p.KnownPage)
		}
		m.add(`<w:r><w:fldChar w:fldCharType="end"/></w:r></w:hyperlink></w:p>`)
		if m.err != nil {
			return
		}
	}
	if !first {
		m.add(`<w:p><w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`)
	}
}
