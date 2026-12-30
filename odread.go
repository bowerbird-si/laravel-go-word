package word

import (
	"errors"
	"strconv"
	"strings"
)

const (
	odOffice = "urn:oasis:names:tc:opendocument:xmlns:office:1.0"
	odTable  = "urn:oasis:names:tc:opendocument:xmlns:table:1.0"
	odDraw   = "urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"
	odLink   = "http://www.w3.org/1999/xlink"
)

type odReader struct {
	parts  map[string][]byte
	styles map[string]Font
	budget *documentBudget
}

func (r *odReader) stylesFrom(n *xnode) {
	if n.Name.Space == styleNS && n.Name.Local == "style" {
		if f := n.find(styleNS, "text-properties"); f != nil {
			var font Font
			for _, a := range f.Attr {
				if a.Name.Space == foNS {
					cssFont(&font, a.Name.Local+":"+a.Value)
				}
			}
			r.styles[n.get(styleNS, "name")] = font
		}
	}
	for _, c := range n.children {
		r.stylesFrom(c)
	}
}
func readOD(parts map[string][]byte, d *Document, l PackageLimits) error {
	r := odReader{parts: parts, budget: newBudget(l), styles: map[string]Font{}}
	if b, ok := parts["styles.xml"]; ok {
		n, e := parseTree(b)
		if e != nil {
			return e
		}
		r.stylesFrom(n)
	}
	root, e := mixedTree(parts["content.xml"], true)
	if e != nil {
		return e
	}
	r.stylesFrom(root)
	body := root.find(odOffice, "text")
	if body == nil {
		return errors.New("word: missing office:text")
	}
	var s *Section
	for _, c := range body.children {
		if c.Name.Space == textNS && c.Name.Local == "section" {
			s = d.Section()
			if e := r.blocks(c, s, -1); e != nil {
				return e
			}
			continue
		}
		if c.Name.Space == "" || c.Name.Local == "tracked-changes" {
			continue
		}
		if s == nil {
			s = d.Section()
		}
		if e := r.block(c, s, -1); e != nil {
			return e
		}
	}
	if s == nil {
		d.Section()
	}
	return nil
}
func (r *odReader) blocks(n *xnode, s *Section, level int) error {
	for _, c := range n.children {
		if e := r.block(c, s, level); e != nil {
			return e
		}
	}
	return nil
}
func (r *odReader) block(n *xnode, s *Section, level int) error {
	if e := r.budget.charge(1, 0); e != nil {
		return e
	}
	if n.Name.Space == odTable && n.Name.Local == "table" {
		t := new(Table)
		s.Paragraph().Table = t
		var rows []*xnode
		var collect func(*xnode)
		collect = func(parent *xnode) {
			for _, c := range parent.children {
				if c.Name.Space == odTable {
					switch c.Name.Local {
					case "table-row":
						rows = append(rows, c)
					case "table-header-rows", "table-row-group", "table-rows":
						collect(c)
					}
				}
			}
		}
		collect(n)
		for _, row := range rows {
			if row.Name.Space != odTable || row.Name.Local != "table-row" {
				continue
			}
			var cells []Cell
			for _, c := range row.children {
				if c.Name.Space != odTable || c.Name.Local != "table-cell" {
					continue
				}
				var tmp Section
				if e := r.blocks(c, &tmp, -1); e != nil {
					return e
				}
				span, _ := strconv.ParseUint(c.get(odTable, "number-columns-spanned"), 10, 16)
				cells = append(cells, Cell{Span: uint16(span), Content: tmp.Paragraphs})
			}
			t.Rows = append(t.Rows, cells)
		}
		return nil
	}
	if n.Name.Space != textNS {
		return nil
	}
	switch n.Name.Local {
	case "section", "table-of-content", "index-body", "index-title", "numbered-paragraph", "list-item", "list-header":
		return r.blocks(n, s, level)
	case "list":
		if level >= 8 {
			return ErrLimit
		}
		return r.blocks(n, s, level+1)
	case "p", "h":
		name := n.get(textNS, "style-name")
		if strings.HasPrefix(name, "SB") && len(n.children) == 0 {
			return nil
		}
		p := s.Paragraph()
		p.PlainText = len(n.children) == 0 || len(n.children) == 1 && n.children[0].Name.Local == ""
		if n.Name.Local == "h" {
			h, e := strconv.ParseUint(n.get(textNS, "outline-level"), 10, 8)
			if e != nil {
				h = 1
			}
			p.Heading = new(uint8(h))
		}
		if name == "PB" {
			p.PageBreak = true
		}
		if level >= 0 {
			p.List = &ListItem{Level: uint8(level)}
		}
		if e := r.inline(n, p, Font{}, nil); e != nil {
			return e
		}
		s.Paragraphs = s.Paragraphs[:len(s.Paragraphs)-1]
		return p.appendTo(&s.Paragraphs, r.budget)
	}
	return nil
}
func (r *odReader) inline(n *xnode, p *Paragraph, f Font, l *Link) error {
	push := func(v string) error {
		target := 0
		if l != nil {
			target = len(l.Target)
		}
		if e := r.budget.charge(1, len(v)+len(f.Name)+len(f.Lang)+target); e != nil {
			return e
		}
		p.Runs = append(p.Runs, Run{Text: v, Font: f, Link: l})
		return nil
	}
	if n.Name.Local == "" {
		return push(string(n.text))
	}
	if n.Name.Space == textNS {
		switch n.Name.Local {
		case "s":
			count := 1
			if v := n.get(textNS, "c"); v != "" {
				var e error
				count, e = strconv.Atoi(v)
				if e != nil || count <= 0 || count > r.budget.limits.TextBytes-r.budget.text || count > 1<<20 {
					return ErrLimit
				}
			}
			return push(strings.Repeat(" ", count))
		case "tab":
			return push("\t")
		case "line-break":
			if e := r.budget.charge(1, 0); e != nil {
				return e
			}
			p.LineBreak()
			return nil
		case "span":
			if v, ok := r.styles[n.get(textNS, "style-name")]; ok {
				f = v
			}
			if len(n.children) == 0 {
				return push("")
			}
		case "a":
			dest := n.get(odLink, "href")
			l = &Link{Internal: strings.HasPrefix(dest, "#"), Target: strings.TrimPrefix(dest, "#")}
			if _, e := l.destination(); e != nil {
				l = nil
			}
			if len(n.children) == 0 {
				return push("")
			}
		case "note":
			if b := n.find(textNS, "note-body"); b != nil {
				var tmp Paragraph
				if e := r.inline(b, &tmp, Font{}, nil); e != nil {
					return e
				}
				if e := r.budget.charge(1, 0); e != nil {
					return e
				}
				p.Runs = append(p.Runs, Run{Note: &Note{Endnote: n.get(textNS, "note-class") == "endnote", Runs: tmp.Runs}})
			}
			return nil
		case "page-number":
			p.markItem()
			p.Field = PageField
		case "page-count":
			p.markItem()
			p.Field = PagesField

		case "date":
			p.markItem()
			p.Field = DateField
		}
	} else if n.Name.Space == odDraw {
		ref := strings.TrimPrefix(n.get(odLink, "href"), "./")
		switch n.Name.Local {
		case "image":
			if b, ok := r.parts[ref]; ok {
				pic, e := r.budget.picture(b, Frame{}, true)
				if e != nil {
					return e
				}
				p.markItem()
				p.Picture = pic
			}
		case "object":
			if b, ok := r.parts[ref+"/content.xml"]; ok {
				if e := r.budget.charge(1, len(b)); e != nil {
					return e
				}
				root, e := parseTree(b)
				if e != nil {
					return e
				}
				p.markItem()
				odMath(root, p)
			}
		}
	}
	var alt strings.Builder
	for _, c := range n.children {
		if n.Name.Space == odDraw && n.Name.Local == "frame" && c.Name.Space == "urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0" && c.Name.Local == "desc" {
			for _, v := range c.children {
				alt.Write(v.text)
			}
			continue
		}
		if e := r.inline(c, p, f, l); e != nil {
			return e
		}
	}
	if alt.Len() != 0 {
		if p.Picture != nil {
			if e := r.budget.charge(0, alt.Len()); e != nil {
				return e
			}
			p.Picture.Alt = alt.String()
		} else {
			return push(alt.String())
		}
	}
	return nil
}
func odMath(n *xnode, p *Paragraph) {
	if n.Name.Space == "http://www.w3.org/1998/Math/MathML" {
		switch n.Name.Local {
		case "mfrac", "msup":
			if len(n.children) == 2 {
				kind := "fraction"
				if n.Name.Local == "msup" {
					kind = "power"
				}
				p.Formula = append(p.Formula, Atom{kind, string(n.children[0].text), string(n.children[1].text)})
				return
			}
		case "mi", "mn", "mo":
			p.Formula = append(p.Formula, Atom{Kind: map[string]string{"mi": "id", "mn": "num", "mo": "op"}[n.Name.Local], Value: string(n.text)})
			return
		}
	}
	for _, c := range n.children {
		odMath(c, p)
	}
}
