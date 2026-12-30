package word

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustPart(t *testing.T, b []byte, e error, key string) string {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	return string(parts[key])
}
func TestInlineItems(t *testing.T) {
	files, e := os.ReadDir("testdata/inline")
	if e != nil || len(files) < 19 {
		t.Fatal(e, len(files))
	}
	for _, file := range files {
		t.Run(file.Name(), func(t *testing.T) {
			b, e := os.ReadFile("testdata/inline/" + file.Name())
			if e != nil {
				t.Fatal(e)
			}
			f := map[string]Format{".odt": ODText, ".docx": Word2007, ".html": HTML, ".rtf": RTF}[filepath.Ext(file.Name())]
			d, e := f.Read(bytes.NewReader(b))
			if e != nil {
				t.Fatal(e)
			}
			h, e := d.HTML()
			if e != nil {
				t.Fatal(e)
			}
			rt, e := d.RTF()
			if e != nil {
				t.Fatal(e)
			}
			b, e = d.DOCX()
			doc := mustPart(t, b, e, "word/document.xml")
			b, e = d.ODT()
			od := mustPart(t, b, e, "content.xml")
			for name, out := range map[string]string{"html": h, "rtf": rt, "docx": doc, "odt": od} {
				if strings.Count(out, "BEFORE") != 1 || strings.Count(out, "AFTER") != 1 || strings.Index(out, "BEFORE") >= strings.Index(out, "AFTER") {
					t.Errorf("%s lost surrounding text", name)
				}
				if strings.HasPrefix(file.Name(), "box.") && !strings.Contains(out, "BOXED") {
					t.Errorf("%s lost box", name)
				}
				if file.Name() == "picture.docx" && !strings.Contains(out, "MIDDLE") {
					t.Errorf("%s lost middle", name)
				}
				if file.Name() == "notes.docx" && name != "docx" && strings.Count(out, "NOTETEXT") != 2 {
					t.Errorf("%s lost notes", name)
				}
			}
			if file.Name() == "notes.docx" {
				if !strings.Contains(rt, `\listtable`) || strings.Count(rt, "{") != strings.Count(rt, "}") {
					t.Error("list note grouping")
				}
				b, e = d.DOCX()
				if strings.Count(mustPart(t, b, e, "word/footnotes.xml"), "NOTETEXT") != 2 {
					t.Fatal("notes")
				}
			}
			if file.Name() == "field.docx" || file.Name() == "simple.docx" {
				if !strings.Contains(doc, "instrText") || strings.Count(doc, "STORED") != 1 {
					t.Fatal("field")
				}
			}
		})
	}
}
func TestImportText(t *testing.T) {
	b, e := os.ReadFile("testdata/wrappers.odt")
	if e != nil {
		t.Fatal(e)
	}
	d, e := ReadODT(b)
	if e != nil {
		t.Fatal(e)
	}
	h, e := d.HTML()
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"HEADER", "GROUP", "ROWS", "NUMBERED", "CONTENTS"} {
		if !strings.Contains(h, s) {
			t.Error(s)
		}
	}
	d, e = ReadHTML("<table><caption>TITLE</caption><tr><td>Cell</td></tr></table>")
	if e != nil {
		t.Fatal(e)
	}
	h, e = d.HTML()
	if e != nil || !strings.Contains(h, "TITLE") {
		t.Fatal(e, h)
	}
	d, e = ReadRTF([]byte(`{\rtf1\rquote\lquote\ldblquote\rdblquote\emdash\endash\bullet\_}`))
	if e != nil {
		t.Fatal(e)
	}
	if d.Sections[0].Paragraphs[0].Runs[0].Text != "’‘“”—–•‑" {
		t.Error("punctuation")
	}
}
func TestDocumentLimits(t *testing.T) {
	for file, f := range map[string]Format{"conformance/cases/lines.doc": MsDoc, "testdata/inline/field.docx": Word2007, "testdata/writer.odt": ODText, "testdata/inline/field.rtf": RTF, "testdata/inline/ruby.html": HTML} {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = (PackageLimits{TextBytes: 2}).Read(f, bytes.NewReader(b)); !errors.Is(e, ErrLimit) {
			t.Error(file, e)
		}
	}
	b, e := os.ReadFile("testdata/inline/picture.docx")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = (PackageLimits{Pixels: 63}).ReadDOCX(b); !errors.Is(e, ErrLimit) {
		t.Error(e)
	}
}
func TestSavePrivate(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	dest := filepath.Join(dir, "output")
	if e := os.WriteFile(target, []byte("original"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(target, dest); e != nil {
		t.Skip(e)
	}
	var d Document
	d.Section().Text("text")
	if e := (Writer{}).Save(dest, &d); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(target)
	if e != nil || string(b) != "original" {
		t.Fatal(e)
	}
	st, e := os.Lstat(dest)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm() != 0600 {
		t.Fatal(e)
	}
}

func TestImportedFields(t *testing.T) {
	b, e := os.ReadFile("testdata/inline/field.docx")
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	key := "word/document.xml"
	orig := string(parts[key])
	for _, code := range []string{"PAGE", "NUMPAGES", "SECTIONPAGES", "DATE", "TIME", "REF x", "PAGEREF x", "SEQ n", "TOC", "STYLEREF x", "HYPERLINK https://example.org", "HYPERLINK file:example", "FILENAME", "CUSTOM", "DDE", "INCLUDETEXT", "INCLUDEPICTURE"} {
		parts[key] = []byte(strings.Replace(orig, "PAGE", code, 1))
		data, e := pack(parts)
		if e != nil {
			t.Fatal(e)
		}
		d, e := ReadDOCX(data)
		if e != nil {
			t.Fatal(e)
		}
		data2, e := d.DOCX()
		out := mustPart(t, data2, e, key)
		active := code == "DDE" || strings.HasPrefix(code, "INCLUDE")
		keep := code != "REF x" && code != "PAGEREF x" && !active && code != "CUSTOM" && code != "FILENAME" && code != "HYPERLINK file:example"
		if strings.Contains(out, "instrText") != keep || strings.Count(out, "STORED") != 1 {
			t.Error(code)
		}
		tpl, e := OpenTemplate(data)
		if e != nil {
			t.Fatal(e)
		}
		if (tpl.RejectActiveContent() != nil) != active {
			t.Error(code)
		}
	}
	for _, part := range []string{"<w:altChunk/>", "<w:instrText>IMPORT path</w:instrText>", "<w:instrText>DATABASE</w:instrText>", "<w:instrText>LINK</w:instrText>", "<w:instrText>\"DDEAUTO\"</w:instrText>", "<w:instrText>DDEAUTO\\* MERGEFORMAT</w:instrText>", "<s:fldSimple xmlns:s=\"http://purl.oclc.org/ooxml/wordprocessingml/main\" s:instr=\"LINK\"/>", `<w:fldSimple w:instr="DDEAUTO"/>`, "<w:instrText>INCLUDE</w:instrText><w:instrText>TEXT</w:instrText>"} {
		parts[key] = []byte(strings.Replace(orig, "<w:p>", "<w:p>"+part, 1))
		data, e := pack(parts)
		if e != nil {
			t.Fatal(e)
		}
		tpl, e := OpenTemplate(data)
		if e != nil || tpl.RejectActiveContent() == nil {
			t.Error(part, e)
		}
	}
}
func TestOpaqueParts(t *testing.T) {
	b, e := os.ReadFile("testdata/inline/field.docx")
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	key := "customXml/item1.xml"
	for _, raw := range [][]byte{[]byte("<?item value?><root/>"), {255, 254, 60, 0, 97, 0, 47, 0, 62, 0}} {
		parts[key] = raw
		data, e := pack(parts)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = ReadDOCX(data); e != nil {
			t.Fatal(e)
		}
		tpl, e := OpenTemplate(data)
		if e != nil {
			t.Fatal(e)
		}
		data, e = tpl.Save()
		if mustPart(t, data, e, key) != string(raw) {
			t.Fatal("part changed")
		}
	}
}

func TestRepeatedParts(t *testing.T) {
	d, e := ReadHTML(strings.Repeat("<ol><li>ink</li></ol>", 100))
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Numbering) != 1 {
		t.Error("numbering")
	}
	if out, e := d.RTF(); e != nil || len(out) >= 40000 || strings.Count(out, `\listoverridecount1`) != 100 {
		t.Error("list output", e, len(out))
	}
	b, e := os.ReadFile("testdata/inline/field.docx")
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	key := "word/document.xml"
	orig := string(parts[key])
	for _, n := range []int{255, 256} {
		run := `<w:r><w:rPr><w:rStyle w:val="` + strings.Repeat("文", n) + `"/></w:rPr>`
		parts[key] = []byte(strings.Replace(orig, "<w:r>", run, 1))
		data, e := pack(parts)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = ReadDOCX(data); (e == nil) != (n == 255) {
			t.Error(n, e)
		}
	}
	doc, e := os.ReadFile("conformance/cases/lines.doc")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = (PackageLimits{Nodes: 2}).ReadDOC(doc); !errors.Is(e, ErrLimit) {
		t.Error(e)
	}
}

func TestFieldAfterBreak(t *testing.T) {
	b, e := os.ReadFile("testdata/inline/field.docx")
	if e != nil {
		t.Fatal(e)
	}
	parts, e := unpack(b)
	if e != nil {
		t.Fatal(e)
	}
	key := "word/document.xml"
	parts[key] = bytes.Replace(parts[key], []byte("<w:fldChar "), []byte(`<w:br w:type="page"/><w:fldChar `), 1)
	data, e := pack(parts)
	if e != nil {
		t.Fatal(e)
	}
	d, e := ReadDOCX(data)
	if e != nil {
		t.Fatal(e)
	}
	data, e = d.DOCX()
	out := mustPart(t, data, e, key)
	if strings.Index(out, "instrText") < strings.Index(out, "<w:br") || strings.Count(out, "STORED") != 1 {
		t.Error("field order")
	}
}
