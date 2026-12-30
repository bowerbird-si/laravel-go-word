package word

import "testing"

func TestRTFStructure(t *testing.T) {
	doc, e := ReadRTF([]byte(`{\rtf1\ansi\ansicpg1252{\header Above\par}{\footer Below\par}\trowd\cellx800\cellx2000\intbl A\cell\intbl B\cell\row\pard Caf\'e9{\footnote Help}}`))
	if e != nil {
		t.Fatal(e)
	}
	s := doc.Sections[0]
	ps := s.Paragraphs
	if s.Header[0].Runs[0].Text != "Above" || s.Footer[0].Runs[0].Text != "Below" || ps[0].Table.Rows[0][1].Width != 1200 || ps[0].Table.Rows[0][0].Content[0].Runs[0].Text != "A" || ps[1].Runs[0].Text != "Café" || ps[1].Runs[1].Note.Runs[0].Text != "Help" {
		t.Fatal("missing story")
	}
}
