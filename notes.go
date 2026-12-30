package word

import (
	"errors"
	"strconv"
)

// Note is an inline reference with its own story. Notes cannot contain notes.
type Note struct {
	Endnote bool
	Runs    []Run
	Style   string
}

// The DOCX writer supplies its own space after the reference mark.
func (n *Note) content() []Run {
	if len(n.Runs) > 0 && n.Runs[0].Text == " " {
		return n.Runs[1:]
	}
	return n.Runs
}

// Comment starts on the containing run and covers Span runs (zero means one).
type Comment struct {
	Author, Initials, Date string
	Span                   int
	Runs                   []Run
}

// NoteNumbering controls the position and numbering in one section.
type NoteNumbering struct {
	Pos, NumFmt, NumRestart string
	NumStart                *uint16
}

func (m *markup) noteNumbering(v *NoteNumbering) {
	if v == nil {
		return
	}
	kind := "footnote"
	switch v.Pos {
	case "docEnd", "sectEnd":
		kind = "endnote"
	case "", "pageBottom", "beneathText":
	default:
		m.err = errors.New("word: invalid note position")
		return
	}
	m.add("<w:" + kind + "Pr>")
	m.property("pos", v.Pos)
	m.property("numFmt", v.NumFmt)
	if v.NumStart != nil {
		m.property("numStart", strconv.Itoa(int(*v.NumStart)))
	}
	m.property("numRestart", v.NumRestart)
	m.add("</w:" + kind + "Pr>")
}

type annotations struct {
	footnotes, endnotes []*Note
	comments            []*Comment
}

func (m *markup) runs(runs []Run) {
	for _, r := range runs {
		index := m.runIndex
		m.runIndex++
		if m.err != nil {
			return
		}
		if r.Note != nil || r.Comment != nil {
			if m.annotations == nil {
				m.err = errors.New("word: annotation outside body")
				return
			}
			if c := r.Comment; c != nil {
				if c.Span < 0 || c.Span > 1000000 {
					m.err = errors.New("word: invalid comment range")
					return
				}
				id := len(m.annotations.comments)
				m.annotations.comments = append(m.annotations.comments, c)
				if m.closing == nil {
					m.closing = make(map[int][]int)
				}
				last := index + max(1, c.Span) - 1
				m.closing[last] = append(m.closing[last], id)
				m.format(`<w:commentRangeStart w:id="%d"/>`, id)
			}
		}
		if n := r.Note; n != nil {
			kind, style, notes := "footnote", "Footnote", &m.annotations.footnotes
			if n.Endnote {
				kind, style, notes = "endnote", "Endnote", &m.annotations.endnotes
			}
			*notes = append(*notes, n)
			m.format(`<w:r><w:rPr><w:rStyle w:val="%sReference"/></w:rPr><w:%sReference w:id="%d"/></w:r>`, style, kind, len(*notes))
		} else {
			m.run(r)
		}
		for _, id := range m.closing[index] {
			m.format(`<w:commentRangeEnd w:id="%d"/><w:r><w:commentReference w:id="%d"/></w:r>`, id, id)
		}
		delete(m.closing, index)
	}
}
func (a *annotations) write(parts map[string][]byte, rels, types *markup) error {
	for _, part := range []struct {
		kind, style string
		notes       []*Note
	}{{"footnote", "Footnote", a.footnotes}, {"endnote", "Endnote", a.endnotes}, {"comment", "", nil}} {
		kind := part.kind
		role := kind + "s"
		name := role + ".xml"
		if len(part.notes) == 0 && (kind != "comment" || len(a.comments) == 0) {
			continue
		}
		var x, links markup
		x.rels = &links
		links.add(relsStart)
		x.format(`<w:%s xmlns:w="%s">`, role, wordNS)
		if kind == "comment" {
			for i, c := range a.comments {
				x.format(`<w:comment w:id="%d" w:author="`, i)
				x.literal(c.Author)
				x.add(`" w:initials="`)
				x.literal(c.Initials)
				if c.Date != "" {
					x.add(`" w:date="`)
					x.literal(c.Date)
				}
				x.add(`"><w:p><w:pPr/>`)
				x.runs(c.Runs)
				x.add("</w:p></w:comment>")
			}
		} else {
			for i, k := range []string{"separator", "continuationSeparator"} {
				x.format(`<w:%s w:id="%d" w:type="%s"><w:p><w:r><w:%s/></w:r></w:p></w:%s>`, kind, i-1, k, k, kind)
			}
			for i, n := range part.notes {
				x.format(`<w:%s w:id="%d"><w:p>`, kind, i+1)
				if n.Style != "" {
					x.add("<w:pPr>")
					x.property("pStyle", n.Style)
					x.add("</w:pPr>")
				}
				x.format(`<w:r><w:rPr><w:rStyle w:val="%sReference"/></w:rPr><w:%sRef/></w:r><w:r><w:t xml:space="preserve"> </w:t></w:r>`, part.style, kind)
				x.runs(n.content())
				x.add("</w:p></w:" + kind + ">")
			}
		}
		x.add("</w:" + role + ">")
		if x.err != nil {
			return x.err
		}
		if links.Len() > len(relsStart) {
			links.add("</Relationships>")
			parts["word/_rels/"+name+".rels"] = []byte(links.String())
		}
		if links.err != nil {
			return links.err
		}
		parts["word/"+name] = []byte(x.String())
		rels.add(relationship(role, role, name))
		types.format(`<Override PartName="/word/%s" ContentType="%s%s+xml"/>`, name, contentType, role)
	}
	return nil
}
