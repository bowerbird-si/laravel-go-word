package word

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestValues(t *testing.T) {
	type entry struct {
		ID              string
		Nodes, Template []any
		Out             struct{ Parts map[string][]any }
	}
	load := func(dir string) []entry {
		b, e := os.ReadFile("conformance/" + dir + "/templates.json")
		if e != nil {
			t.Fatal(e)
		}
		var bundle struct{ Cases []entry }
		if e = json.Unmarshal(b, &bundle); e != nil {
			t.Fatal(e)
		}
		return bundle.Cases
	}
	fixtures := map[string]entry{}
	for _, x := range load("fixtures") {
		fixtures[x.ID] = x
	}
	at := func(v any, indices ...int) any {
		for _, i := range indices {
			v = v.([]any)[i]
		}
		return v
	}
	checked := 0
	for _, c := range load("cases") {
		if !strings.HasPrefix(c.ID, "values-replace-") {
			continue
		}
		var d Document
		d.Section().Text(at(c.Nodes, 0, 2, 0, 1, 0).(string))
		b, e := d.DOCX()
		if e != nil {
			t.Fatal(e)
		}
		tmpl, e := OpenTemplate(b)
		if e != nil {
			t.Fatal(e)
		}
		if e = tmpl.SetValue(at(c.Template, 0, 1).(string), at(c.Template, 0, 2).(string), -1); e != nil {
			t.Fatal(e)
		}
		b, e = tmpl.Save()
		if e != nil {
			t.Fatal(e)
		}
		parts, e := unpack(b)
		if e != nil {
			t.Fatal(e)
		}
		var got, want []string
		inText := false
		e = walkXML(parts["word/document.xml"], func(tok xml.Token, _, _ int) error {
			switch v := tok.(type) {
			case xml.StartElement:
				if v.Name.Local == "br" {
					got = append(got, "\n")
				}
				if v.Name.Local == "t" {
					inText = true
					got = append(got, "")
				}
			case xml.CharData:
				if inText {
					got[len(got)-1] += string(v)
				}
			case xml.EndElement:
				inText = false
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
		run := at(fixtures[c.ID].Out.Parts["word/document.xml"], 1, 2, 3).([]any)
		for _, x := range run[3:] {
			n := x.([]any)
			v := ""
			if n[0] == "w:br" {
				v = "\n"
			} else if len(n) > 2 {
				v = n[2].(string)
			}
			want = append(want, v)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s got %q want %q", c.ID, got, want)
		}
		checked++
	}
	if checked != 15 {
		t.Fatal(checked)
	}
}
