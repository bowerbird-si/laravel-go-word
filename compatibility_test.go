package word

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestOfficeVariants(t *testing.T) {
	for _, mime := range []string{"application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml",
		"application/vnd.ms-word.document.macroEnabled.main+xml",
		"application/vnd.ms-word.template.macroEnabledTemplate.main+xml"} {
		data, e := pack(map[string][]byte{
			"[Content_Types].xml": []byte(strings.ReplaceAll(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Override PartName="/word/document.xml" ContentType="MIME"/></Types>`, "MIME", mime)),
			"word/document.xml": []byte("\ufeff" + `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"
 xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"
 xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006"
 xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
<w:body><w:sdt><w:sdtContent><w:tbl><w:sdt><w:sdtContent><w:tr>
<w:sdt><w:sdtContent><w:customXml><w:tc><w:p><w:r><w:t>CellLabel</w:t></w:r></w:p></w:tc></w:customXml></w:sdtContent></w:sdt>
</w:tr></w:sdtContent></w:sdt></w:tbl></w:sdtContent></w:sdt>
<w:p><w:r><w:br w:type="page"/><w:t>BeforeBox</w:t><mc:AlternateContent>
<mc:Choice Requires="a"><w:drawing><a:graphic>
<w:txbxContent><w:p><w:r><w:t>LeftBox</w:t></w:r></w:p></w:txbxContent>
<w:txbxContent><w:p><w:r><w:t>RightBox</w:t></w:r></w:p></w:txbxContent>
</a:graphic></w:drawing></mc:Choice>
<mc:Fallback><w:t>Repeated</w:t></mc:Fallback></mc:AlternateContent></w:r></w:p>
<w:p><w:r><w:instrText>PAGE</w:instrText><w:t>StoredResult</w:t>
<w:footnoteReference w:id="7"/><w:drawing><a:blip r:embed="img"/></w:drawing></w:r>
<w:hyperlink r:id="contact"><w:r><w:t>ContactLink</w:t></w:r></w:hyperlink>
<w:hyperlink r:id="call"><w:r><w:t>PhoneLink</w:t></w:r></w:hyperlink>
<w:hyperlink r:id="other"><w:r><w:t>PlainLabel</w:t></w:r></w:hyperlink></w:p></w:body>
<w:body><mc:AlternateContent><mc:Fallback><w:p><w:r><w:t>LastBody</w:t></w:r></w:p></mc:Fallback></mc:AlternateContent></w:body></w:document>`),
			"word/_rels/document.xml.rels": []byte(`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="img" Target="media/broken.png" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image"/>
<Relationship Id="note" Target="footnotes.xml" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footnotes"/>
<Relationship Id="contact" Target="mailto:contact@example.invalid" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" TargetMode="External"/>
<Relationship Id="call" Target="tel:1234" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" TargetMode="External"/>
<Relationship Id="other" Target="unknown:42" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" TargetMode="External"/>
</Relationships>`),
			"word/media/broken.png": []byte("bad"), "word/vbaProject.bin": []byte("opaque"),
		})
		if e != nil {
			t.Fatal(e)
		}
		for range 2 {
			d, e := ReadDOCX(data)
			if e != nil {
				t.Fatal(e)
			}
			h, e := d.HTML()
			if e != nil {
				t.Fatal(e)
			}
			for _, label := range []string{"CellLabel", "BeforeBox", "LeftBox", "RightBox", "StoredResult", "ContactLink", "PhoneLink", "PlainLabel", "LastBody", "mailto:", "tel:1234"} {
				if strings.Count(h, label) != 1 {
					t.Fatal(label, h)
				}
			}
			if strings.Contains(h, "Repeated") || strings.Contains(h, "unknown:") {
				t.Fatal(h)
			}
			data, e = d.DOCX()
			if e != nil || bytes.Contains(data, []byte("vbaProject.bin")) {
				t.Fatal("conversion", e)
			}
		}
	}
}

// The Unicode Path fields exchange extra.xml and word/document.xml.
// The main part uses a Default content type, without an Override.
func TestUnicodePartName(t *testing.T) {
	b, e := os.ReadFile("testdata/unicode-name.docx")
	if e != nil {
		t.Fatal(e)
	}
	for range 2 {
		d, e := ReadDOCX(b)
		if e != nil {
			t.Fatal(e)
		}
		h, e := d.HTML()
		if e != nil || !strings.Contains(h, "<h2>") || !strings.Contains(h, "font-weight:bold") || strings.Contains(h, "underline") || !strings.Contains(h, "text-align:right") {
			t.Fatal(e, h)
		}
		b, e = d.DOCX()
		if e != nil {
			t.Fatal(e)
		}
	}
}
