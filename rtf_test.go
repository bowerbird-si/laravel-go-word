package word

import "testing"

func TestRTF(t *testing.T) {
	doc, e := ReadRTF([]byte(`{\rtf1\ansi alpha\par beta}`))
	if e != nil {
		t.Fatal(e)
	}
	if doc.Sections[0].Paragraphs[1].Runs[0].Text != "beta" {
		t.Fatal(doc)
	}
	var d Document
	text := "a{\\} Ω📄é"
	d.Section().Text(text)
	r, e := d.RTF()
	if e != nil {
		t.Fatal(e)
	}
	back, e := ReadRTF([]byte(r))
	if e != nil {
		t.Fatal(e)
	}
	got := ""
	for _, run := range back.Sections[0].Paragraphs[0].Runs {
		got += run.Text
	}
	if got != text {
		t.Errorf("%q want %q", got, text)
	}
	for _, bad := range []string{`{\rtf1`, `{\rtf1\bin20 x}`, `{\rtf1\'xx}`} {
		if _, e = ReadRTF([]byte(bad)); e == nil {
			t.Fatal("expected error")
		}
	}
}
