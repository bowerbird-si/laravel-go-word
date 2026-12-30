package word

import "errors"

type rtfRow struct {
	start  int
	widths []uint32
	right  uint32
	cells  []Cell
}

func (row *rtfRow) cell(s *Section) (*Paragraph, error) {
	if row.start < 0 || row.start > len(s.Paragraphs) || len(row.cells) > 65535 {
		return nil, ErrLimit
	}
	content := append([]*Paragraph(nil), s.Paragraphs[row.start:]...)
	if n := len(content); n > 1 && len(content[n-1].Runs) == 0 {
		content = content[:n-1]
	}
	s.Paragraphs = s.Paragraphs[:row.start]
	c := Cell{Content: content}
	if i := len(row.cells); i < len(row.widths) {
		c.Width = row.widths[i]
	}
	row.cells = append(row.cells, c)
	return s.Paragraph(), nil
}
func (row *rtfRow) finish(s *Section) (*Paragraph, error) {
	if row.start < 0 || row.start >= len(s.Paragraphs) {
		return nil, errors.New("word: missing RTF table")
	}
	if len(s.Paragraphs) > row.start+1 || len(s.Paragraphs[row.start].Runs) > 0 {
		if _, e := row.cell(s); e != nil {
			return nil, e
		}
	}
	s.Paragraphs = s.Paragraphs[:row.start]
	var t *Table
	if row.start > 0 {
		t = s.Paragraphs[row.start-1].Table
	}
	if t == nil {
		t = new(Table)
		s.Paragraph().Table = t
	}
	t.Rows = append(t.Rows, row.cells)
	return s.Paragraph(), nil
}

type rtfStory struct {
	kind         string
	depth, start int
}

func (story rtfStory) end(s *Section) (*Paragraph, error) {
	if story.start < 1 || story.start > len(s.Paragraphs) {
		return nil, errors.New("word: invalid RTF story")
	}
	content := append([]*Paragraph(nil), s.Paragraphs[story.start:]...)
	if n := len(content); n > 1 && len(content[n-1].Runs) == 0 {
		content = content[:n-1]
	}
	s.Paragraphs = s.Paragraphs[:story.start]
	p := s.Paragraphs[story.start-1]
	switch story.kind {
	case "header":
		s.Header = append(s.Header, content...)
	case "footer":
		s.Footer = append(s.Footer, content...)
	case "headerf":
		s.FirstHeader = append(s.FirstHeader, content...)
	case "footerf":
		s.FirstFooter = append(s.FirstFooter, content...)
	case "headerl":
		s.EvenHeader = append(s.EvenHeader, content...)
	case "footerl":
		s.EvenFooter = append(s.EvenFooter, content...)
	case "footnote":
		note := new(Note)
		for i, q := range content {
			if i > 0 {
				note.Runs = append(note.Runs, Run{LineBreak: true, Text: "\n"})
			}
			note.Runs = append(note.Runs, q.Runs...)
		}
		p.Runs = append(p.Runs, Run{Note: note})
	}
	return p, nil
}
