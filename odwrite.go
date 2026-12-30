package word

import (
	"bytes"
	"strconv"
	"strings"
)

type odWriter struct {
	names                           map[string]int
	numbers                         []Numbering
	used                            map[string]bool
	styles, body, manifest, changes markup
	index, para, note, table, edits int
	pictures                        []*Picture
	objects                         []string
	size                            int
}

const odExtra = ` xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0" xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" xmlns:dc="http://purl.org/dc/elements/1.1/"`

func (w *odWriter) begin() {
	w.styles.add("<office:document-content " + odNS + odExtra + "><office:automatic-styles>")
	w.styles.add(`<style:style style:name="PB" style:family="paragraph"><style:paragraph-properties fo:break-before="page"/></style:style>`)
	w.manifest.add(strings.TrimSuffix(odManifest, "</manifest:manifest>"))
}
func odLiteral(x *markup, text string) {
	for len(text) > 0 {
		i := strings.IndexAny(text, " \t\n")
		if i < 0 {
			x.literal(text)
			return
		}
		x.literal(text[:i])
		text = text[i:]
		switch text[0] {
		case '\t':
			x.add("<text:tab/>")
			text = text[1:]
		case '\n':
			x.add("<text:line-break/>")
			text = text[1:]
		default:
			count := len(text) - len(strings.TrimLeft(text, " "))
			if count > 1 {
				x.format(`<text:s text:c="%d"/>`, count)
			} else if i == 0 || count == len(text) {
				x.add("<text:s/>")
			} else {
				x.add(" ")
			}
			text = text[count:]
		}
	}
}
func (w *odWriter) picture(p *Picture) {
	if len(p.data) == 0 {
		w.body.err = ErrLimit
		return
	}
	id := 0
	for i, prev := range w.pictures {
		if bytes.Equal(prev.data, p.data) {
			id = i + 1
			break
		}
	}
	if id == 0 {
		w.size += len(p.data)
		if w.size > maxOutput || len(w.pictures)+len(w.objects) > 4080 {
			w.body.err = ErrLimit
			return
		}
		w.pictures = append(w.pictures, p)
		id = len(w.pictures)
		w.manifest.format(`<manifest:file-entry manifest:full-path="Pictures/section_image%d.%s" manifest:media-type="image/%s"/>`, id, p.kind, p.kind)
		w.styles.format(`<style:style style:name="IM%d" style:family="paragraph"/><style:style style:name="fr%d" style:family="graphic"/>`, id, id)
	}
	width, height := p.Dimensions()
	w.body.format(`<text:p text:style-name="IM%d"><draw:frame draw:style-name="fr%d" draw:z-index="%d" svg:height="%.14gcm" svg:width="%.14gcm" text:anchor-type="as-char"><draw:image xlink:href="Pictures/section_image%d.%s" xlink:actuate="onLoad" xlink:show="embed" xlink:type="simple"/>`, id, id, id, height*2.54/96, width*2.54/96, id, p.kind)
	if p.Alt != "" {
		w.body.add("<svg:desc>")
		w.body.literal(p.Alt)
		w.body.add("</svg:desc>")
	}
	w.body.add("</draw:frame></text:p>")
}
func (w *odWriter) runs(runs []Run, cell bool, depth int) {
	x := &w.body
	if depth > 30 {
		x.err = ErrLimit
		return
	}
	for _, r := range runs {
		if x.err != nil {
			return
		}
		if r.LineBreak {
			x.add("<text:line-break/>")
			continue
		}
		if n := r.Note; n != nil {
			w.note++
			kind := "footnote"
			if n.Endnote {
				kind = "endnote"
			}
			x.format(`<text:note text:id="n%d" text:note-class="%s"><text:note-citation>%d</text:note-citation><text:note-body><text:p>`, w.note, kind, w.note)
			w.runs(n.Runs, true, depth+1)
			x.add("</text:p></text:note-body></text:note>")
			continue
		}
		if r.Link != nil {
			href, e := r.Link.destination()
			if e != nil {
				x.err = e
				return
			}
			x.add(`<text:a xlink:type="simple" xlink:href="`)
			x.literal(href)
			x.add(`">`)
			odLiteral(x, r.Text)
			x.add("</text:a>")
			continue
		}
		if cell {
			x.add("<text:span>")
		} else {
			w.index++
			w.styles.format(`<style:style style:name="T%d" style:family="text"><style:text-properties`, w.index)
			f := r.Font
			if f.Bold != nil && *f.Bold {
				w.styles.add(` fo:font-weight="bold"`)
			}
			if f.Italic != nil && *f.Italic {
				w.styles.add(` fo:font-style="italic"`)
			}
			if f.Size >= 0.5 && f.Size <= 819 {
				w.styles.format(` fo:font-size="%gpt"`, f.Size)
			}
			if validColour(f.Colour) {
				w.styles.add(` fo:color="#` + f.Colour + `"`)
			}
			w.styles.add("/></style:style>")
			x.format(`<text:span text:style-name="T%d">`, w.index)
		}
		if rev := r.Revision; rev != nil {
			w.edits++
			op := "insertion"
			if rev.Deleted {
				op = "deletion"
			}
			w.changes.format(`<text:changed-region text:id="c%d" xml:id="c%d"><text:%s><office:change-info><dc:creator>`, w.edits, w.edits, op)
			w.changes.literal(rev.Author)
			w.changes.add("</dc:creator></office:change-info></text:" + op + "></text:changed-region>")
			x.format(`<text:change-start text:change-id="c%d"/>`, w.edits)
		}
		odLiteral(x, r.Text)
		if r.Revision != nil {
			x.format(`<text:change-end text:change-id="c%d"/>`, w.edits)
		}
		x.add("</text:span>")
	}
}
func (w *odWriter) blocks(ps []*Paragraph, cell bool, depth int) {
	x := &w.body
	if depth > 30 {
		x.err = ErrLimit
		return
	}
	for i, p := range ps {
		if x.err != nil {
			return
		}
		if p == nil {
			x.err = ErrLimit
			return
		}
		if p.Picture != nil {
			w.picture(p.Picture)
			continue
		}
		if p.TextBox != nil {
			x.add("<text:section")
			w.table++
			x.format(` text:name="Frame%d">`, w.table)
			w.blocks(p.TextBox.Content, true, depth+1)
			x.add("</text:section>")
			continue
		}
		if t := p.Table; t != nil {
			w.table++
			id := w.table
			var widest []Cell
			for _, row := range t.Rows {
				if len(row) > len(widest) {
					widest = row
				}
			}
			x.format(`<table:table table:name="Table%d">`, id)
			for col, c := range widest {
				w.styles.format(`<style:style style:name="Col%d_%d" style:family="table-column"><style:table-column-properties style:column-width="%gpt"/></style:style>`, id, col, float64(c.Width)/20)
				x.format(`<table:table-column table:style-name="Col%d_%d"/>`, id, col)
			}
			for _, row := range t.Rows {
				x.add("<table:table-row>")
				for _, c := range row {
					x.add(`<table:table-cell office:value-type="string">`)
					w.blocks(c.Content, true, depth+1)
					if n := len(c.Content); n > 0 && c.Content[n-1] != nil && c.Content[n-1].Table != nil {
						x.add(`<text:p text:style-name="Standard"/>`)
					}
					x.add("</table:table-cell>")
				}
				x.add("</table:table-row>")
			}
			x.add("</table:table>")
			continue
		}
		if p.List != nil {
			level := int(p.List.Level) + 1
			if level > 9 {
				x.err = ErrLimit
				return
			}
			same := func(j int) bool {
				return level == 1 && j >= 0 && j < len(ps) && ps[j].List != nil && *ps[j].List == *p.List
			}
			if same(i - 1) {
				x.add("<text:list-item>")
			} else {
				name := w.listStyle(p.List)
				for range level {
					x.format(`<text:list text:style-name="%s"><text:list-item>`, name)
				}
			}
			x.add("<text:p>")
			w.runs(p.Runs, true, depth+1)
			x.add("</text:p>")
			if same(i + 1) {
				x.add("</text:list-item>")
				continue
			}
			for range level {
				x.add("</text:list-item></text:list>")
			}
			continue
		}
		if len(p.Formula) > 0 {
			id := len(w.objects)
			xml, e := mathML(p.Formula)
			if e != nil {
				x.err = e
				return
			}
			w.size += len(xml)
			if w.size > maxOutput || id+len(w.pictures) > 4080 {
				x.err = ErrLimit
				return
			}
			w.objects = append(w.objects, xml)
			w.manifest.format(`<manifest:file-entry manifest:full-path="Formula%d/" manifest:media-type="application/vnd.oasis.opendocument.formula"/><manifest:file-entry manifest:full-path="Formula%d/content.xml" manifest:media-type="text/xml"/>`, id, id)
			w.styles.format(`<style:style style:name="OB%d" style:family="paragraph"/>`, id)
			x.format(`<text:p text:style-name="OB%d"><draw:frame text:anchor-type="as-char"><draw:object xlink:href="Formula%d" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/></draw:frame></text:p>`, id, id)
			continue
		}
		if p.Heading != nil {
			n := *p.Heading
			style := "HD"
			if i == 0 && !cell {
				style = "HE"
			}
			name := "Heading_" + strconv.Itoa(int(n))
			if n == 0 {
				name = "Title"
			}
			x.format(`<text:h text:outline-level="%d" text:style-name="%s%d"><text:span text:style-name="%s">`, n, style, n, name)
			if p.hasNote() {
				w.runs(p.Runs, cell, depth)
			} else {
				for _, r := range p.Runs {
					odLiteral(x, r.Text)
				}
			}
			x.add("</text:span></text:h>")
			continue
		}
		if p.Bookmark != "" {
			continue
		}
		if p.PageBreak {
			x.add(`<text:p text:style-name="PB"/>`)
			continue
		}
		if p.TextBreak {
			x.add(`<text:p text:style-name="Standard"/>`)
			continue
		}
		if p.Ruby != nil {
			x.add("<text:p>")
			x.literal(p.Ruby.Base + " (" + p.Ruby.Annotation + ")")
			x.add("</text:p>")
			continue
		}
		if p.Field != "" {
			name := map[Field]string{PageField: "page-number", PagesField: "page-count", DateField: "date", FilenameField: "file-name"}[p.Field]
			if name == "" {
				x.err = ErrLimit
				return
			}
			x.add("<text:p><text:span><text:" + name)
			if p.Field != PagesField {
				x.add(` text:fixed="false"`)
			}
			if p.Field == FilenameField {
				x.add(` text:display="name"`)
			}
			x.add("/></text:span></text:p>")
			continue
		}
		x.add("<text:p")
		rich := p.Format.Alignment != ""
		if cell {
			if rich {
				x.add(` text:style-name="Normal"`)
			}
		} else if len(p.Runs) == 0 || p.Runs[0].Link == nil {
			w.para++
			x.format(` text:style-name="P%d"`, w.para)
			w.styles.format(`<style:style style:name="P%d" style:family="paragraph"/>`, w.para)
		}
		x.add(">")
		w.runs(p.Runs, cell, depth)
		x.add("</text:p>")
		if rich {
			for _, r := range p.Runs {
				if !r.LineBreak {
					if !cell {
						w.para++
					}
				}
			}
		}
	}
}
func (d *Document) odContent() (*odWriter, error) {
	w := &odWriter{names: numberIndex(d.Numbering), numbers: d.Numbering, used: map[string]bool{}}
	w.begin()
	for i, s := range d.Sections {
		n := i + 1
		w.body.format(`<text:section text:name="Section%d" text:style-name="Section%d"><text:p text:style-name="SB%d"/>`, n, n, n)
		w.styles.format(`<style:style style:name="Section%d" style:family="section"/><style:style style:name="SB%d" style:family="paragraph"/>`, n, n)
		w.blocks(s.Paragraphs, false, 0)
		w.body.add("</text:section>")
	}
	for _, part := range []*markup{&w.styles, &w.changes, &w.body, &w.manifest} {
		if part.err != nil {
			return nil, part.err
		}
		w.size += part.Len()
	}
	if w.size > maxOutput {
		return nil, ErrLimit
	}
	w.styles.add("</office:automatic-styles><office:body><office:text><text:tracked-changes>" + w.changes.String() + "</text:tracked-changes>")
	w.body.add("</office:text></office:body></office:document-content>")
	return w, nil
}
func (w *odWriter) listStyle(l *ListItem) string {
	name := "List" + strconv.Itoa(l.Preset)
	if l.Preset == 0 {
		name = "List"
	}
	var levels []Level
	if l.Name != "" {
		if i, ok := w.names[l.Name]; ok {
			name = "NamedList" + strconv.Itoa(i+1)
			levels = w.numbers[i].Levels
		}
	}
	if w.used[name] {
		return name
	}
	w.used[name] = true
	if len(levels) == 0 {
		levels = preset(l.Preset).Levels
	}
	w.styles.format(`<text:list-style style:name="%s">`, name)
	for index, level := range levels {
		if index >= 9 {
			break
		}
		i := index + 1
		if level.Format == "bullet" {
			w.styles.format(`<text:list-level-style-bullet text:level="%d" text:bullet-char="`, i)
			w.styles.literal(level.Text)
			w.styles.add(`"/>`)
		} else {
			format := map[string]string{"upperLetter": "A", "lowerLetter": "a", "upperRoman": "I", "lowerRoman": "i"}[level.Format]
			if format == "" {
				format = "1"
			}
			start := uint32(1)
			if level.Start != nil {
				start = *level.Start
			}
			w.styles.format(`<text:list-level-style-number text:level="%d" style:num-format="%s" style:num-suffix="." text:start-value="%d"/>`, i, format, start)
		}
	}
	w.styles.add("</text:list-style>")
	return name
}
