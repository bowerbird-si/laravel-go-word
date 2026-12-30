package word

import (
	"errors"

	"strconv"
	"strings"
	"unicode/utf8"
)

// ReadOptions allows a caller to skip loading embedded images.
type ReadOptions struct {
	SkipImages bool
	Limits     PackageLimits
}

// Clean text decoded from non-XML sources before it enters the model.
func cleanText(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 && r != 9 && r != 10 && r != 13 || r == 0xfffe || r == 0xffff {
			return -1
		}
		return r
	}, s)
}

type docInput struct {
	t        *Template
	skip     bool
	budget   *documentBudget
	comments map[string]*Comment
	notes    map[string]map[string][]Run
}
type fieldState struct{ result, hidden bool }
type wordPart struct {
	fields []fieldState
	*docInput
	refs map[string]partRef
}

func (r *docInput) part(name string) (*xnode, *wordPart, error) {
	b := r.t.parts[name]
	if e := r.budget.charge(1, 0); e != nil {
		return nil, nil, e
	}
	n, e := parseTree(b)
	if e != nil {
		return nil, nil, e
	}
	n.unwrapControls()
	refs, e := r.t.refs(name)
	return n, &wordPart{docInput: r, refs: refs}, e
}
func (r *docInput) auxiliary(refs map[string]partRef) error {
	for _, rel := range refs {
		if rel.external {
			continue
		}
		var kind string
		switch rel.kind {
		case "footnotes":
			kind = "footnote"
		case "endnotes":
			kind = "endnote"
		case "comments":
			kind = "comment"
		default:
			continue
		}
		if _, ok := r.t.parts[rel.target]; !ok {
			continue
		}
		n, part, e := r.part(rel.target)
		if e != nil {
			return e
		}
		group := make(map[string][]Run)
		for _, child := range n.children {
			if child.Name.Local != kind || child.w("type") != "" && child.w("type") != "normal" {
				continue
			}
			if e := r.budget.charge(1, len(child.w("id"))+len(child.w("author"))+len(child.w("date"))+len(child.w("initials"))); e != nil {
				return e
			}
			var runs []Run
			for _, block := range child.children {
				if block.Name.Local == "p" {
					p, e := part.paragraph(block, false)
					if e != nil {
						return e
					}
					runs = append(runs, p.Runs...)
				}
			}
			if kind == "comment" {
				r.comments[child.w("id")] = &Comment{Runs: runs, Author: child.w("author"), Initials: child.w("initials"), Date: child.w("date")}
			} else {
				group[child.w("id")] = runs
			}
		}
		r.notes[kind] = group
	}
	return nil
}

const mcNS = "http://schemas.openxmlformats.org/markup-compatibility/2006"

// Resolve compatibility branches once, including choices inside runs and drawings.
func (n *xnode) unwrapControls() {
	var kids []*xnode
	for _, c := range n.children {
		if c.Name.Space == mcNS && c.Name.Local == "AlternateContent" {
			var branch *xnode
			for _, v := range c.children {
				if v.Name.Space == mcNS {
					if v.Name.Local == "Choice" {
						branch = v
						break
					}
					if v.Name.Local == "Fallback" {
						branch = v
					}
				}
			}
			if branch != nil {
				branch.unwrapControls()
				kids = append(kids, branch.children...)
			}
			continue
		}
		if c.Name.Space == wordNS && c.Name.Local == "sdtPr" {
			continue
		}
		c.unwrapControls()
		if c.Name.Space == wordNS && (c.Name.Local == "sdt" || c.Name.Local == "sdtContent" || c.Name.Local == "customXml") {
			kids = append(kids, c.children...)
		} else {
			kids = append(kids, c)
		}
	}
	n.children = kids
}
func (n *xnode) boxes(out *[]*xnode) {
	if n.Name.Space == wordNS && n.Name.Local == "txbxContent" {
		*out = append(*out, n)
		return
	}
	for _, c := range n.children {
		c.boxes(out)
	}
}
func (r *wordPart) blocks(root *xnode) ([]*Paragraph, error) {
	var ps []*Paragraph
	for _, n := range root.children {
		if n.Name.Space != wordNS {
			continue
		}
		if e := r.budget.charge(1, 0); e != nil {
			return nil, e
		}
		switch n.Name.Local {
		case "p":
			p, e := r.paragraph(n, true)
			if e != nil {
				return nil, e
			}
			if len(p.Runs) == 0 && p.TextBox == nil && p.Picture == nil && n.child("bookmarkStart") != nil {
				continue
			}
			if n.child("pPr").child("sectPr") == nil || len(p.Runs) > 0 || p.TextBox != nil || p.Picture != nil {
				if e := p.appendTo(&ps, r.budget); e != nil {
					return nil, e
				}
			}
		case "tbl":
			t := new(Table)
			for _, row := range n.children {
				if row.Name.Local != "tr" {
					continue
				}
				var cells []Cell
				for _, tc := range row.children {
					if tc.Name.Local != "tc" {
						continue
					}
					pr := tc.child("tcPr")
					width, _ := strconv.ParseUint(pr.child("tcW").w("w"), 10, 32)
					span, _ := strconv.ParseUint(pr.child("gridSpan").w("val"), 10, 16)
					merge := ""
					if v := pr.child("vMerge"); v != nil {
						merge = v.w("val")
						if merge == "" {
							merge = "continue"
						}
					}
					content, e := r.blocks(tc)
					if e != nil {
						return nil, e
					}
					cells = append(cells, Cell{Width: uint32(width), Span: uint16(span), Merge: merge, Content: content})
				}
				t.Rows = append(t.Rows, cells)
			}
			ps = append(ps, &Paragraph{Table: t})
		case "ins", "del":
			children, e := r.blocks(n)
			if e != nil {
				return nil, e
			}
			ps = append(ps, children...)
		}
	}
	return ps, nil
}
func readParagraphFormat(p *Paragraph, pr *xnode) {
	if pr == nil {
		return
	}
	f := &p.Format
	for _, n := range pr.children {
		v := n.w("val")
		on := v != "false" && v != "0" && v != "off"
		intVal := func(k string) int32 { x, _ := strconv.ParseInt(n.w(k), 10, 32); return int32(x) }
		opt := func(k string) *int32 {
			if n.w(k) == "" {
				return nil
			}
			return new(intVal(k))
		}
		switch n.Name.Local {
		case "pStyle":
			p.Style = v
			if v == "Title" {
				p.Heading = new(uint8(0))
			} else if len(v) == 8 && strings.HasPrefix(v, "Heading") && v[7] >= '1' && v[7] <= '9' {
				p.Heading = new(v[7] - '0')
			}
		case "numPr":
			level, _ := strconv.ParseUint(n.child("ilvl").w("val"), 10, 8)
			p.List = &ListItem{Level: uint8(level)}
		case "jc":
			f.Alignment = v
		case "textAlignment":
			f.TextAlignment = v
		case "keepNext":
			f.KeepNext = on
		case "keepLines":
			f.KeepLines = on
		case "pageBreakBefore":
			f.PageBreakBefore = on
		case "widowControl":
			f.WidowControl = &on
		case "contextualSpacing":
			f.ContextualSpacing = on
		case "bidi":
			f.Bidi = on
		case "shd":
			f.Fill = n.w("fill")
		case "spacing":
			f.Before = opt("before")
			f.After = opt("after")
			f.Spacing = opt("line")
			f.LineRule = n.w("lineRule")
		case "ind":
			f.Indentation = &Indentation{Left: intVal("left"), Right: intVal("right"), FirstLine: intVal("firstLine"), Hanging: intVal("hanging"), FirstLineChars: intVal("firstLineChars")}
		}
	}
}
func (r *wordPart) paragraph(n *xnode, allowNotes bool) (*Paragraph, error) {
	p := new(Paragraph)
	readParagraphFormat(p, n.child("pPr"))
	starts := map[string]int{}
	var field strings.Builder
	fieldStart := 0
	flat := len(r.fields) > 0
	simple := false
	finishField := func() {
		code := strings.TrimSpace(field.String())
		if liveField(code) {
			if p.Preserve == "" {
				p.Preserve = "{" + code + "}"
			}
			p.importedFields = append(p.importedFields, importedField{fieldStart, len(p.Runs), code})
		}
		field.Reset()
	}
	var inspect func(*xnode, *Link, *Revision) error
	inspect = func(v *xnode, l *Link, rev *Revision) error {
		if v.Name.Space == mathNS {
			if v.Name.Local == "f" {
				if len(p.Formula) == 0 || p.itemAt != len(p.Runs) {
					p.markItem()
				}
				p.Formula = append(p.Formula, Atom{"fraction", v.find(mathNS, "num").content(mathNS), v.find(mathNS, "den").content(mathNS)})
				return nil
			}
			if v.Name.Local == "t" {
				if len(p.Formula) == 0 || p.itemAt != len(p.Runs) {
					p.markItem()
				}
				p.Formula = append(p.Formula, Atom{Kind: "id", Value: string(v.text)})
				return nil
			}
		} else if v.Name.Space == wordNS {
			switch v.Name.Local {
			case "fldSimple":
				if simple || len(r.fields) > 0 {
					was := simple
					simple = true
					defer func() { simple = was }()
					flat = true
					field.Reset()
					break
				}
				simple = true
				defer func() { simple = false }()
				flat = false
				code := v.w("instr")
				if e := r.budget.charge(0, len(code)); e != nil {
					return e
				}
				fieldStart = len(p.Runs)
				field.WriteString(code)
				defer finishField()
			case "commentRangeStart":
				if !allowNotes {
					return nil
				}
				starts[v.w("id")] = len(p.Runs)
				return nil
			case "commentRangeEnd":
				id := v.w("id")
				start, ok := starts[id]
				c := r.comments[id]
				if ok && c != nil && start < len(p.Runs) {
					c.Span = len(p.Runs) - start
					p.Runs[start].Comment = c
					delete(r.comments, id)
				}
				return nil
			case "pPr", "rPr", "sdtPr":
				return nil
			case "hyperlink":
				if dest := v.w("anchor"); dest != "" {
					l = &Link{Target: dest, Internal: true}
				} else if ref := r.refs[v.get(relNS, "id")]; ref.external && ref.kind == "hyperlink" {
					l = &Link{Target: ref.target}
				}
				if l != nil {
					if _, e := l.destination(); e != nil {
						l = nil
					}
				}
			case "ins", "del":
				rev = &Revision{Author: v.w("author"), Deleted: v.Name.Local == "del", Date: v.w("date")}
			case "r":
				var f Font
				if pr := v.child("rPr"); pr != nil {
					for _, c := range pr.children {
						readFont(&f, c.StartElement)
					}
				}
				cost := 0
				for _, name := range fontStrings(f) {
					cost += len(name)
					if utf8.RuneCountInString(name) > 255 {
						return &LimitError{"format name", 255}
					}
				}
				for _, c := range v.children {
					if c.Name.Space != wordNS {
						continue
					}
					if e := r.budget.charge(1, len(c.text)+cost); e != nil {
						return e
					}
					value := string(c.text)
					switch c.Name.Local {
					case "br", "cr":
						if c.w("type") == "page" {
							p.markItem()
							p.PageBreak = true
						} else {
							p.LineBreak()
						}
						continue
					case "tab":
						value = "\t"
					case "softHyphen":
						value = "\u00ad"
					case "noBreakHyphen":
						value = "\u2011"
					case "fldChar":
						switch c.w("fldCharType") {
						case "begin":
							flat = simple || len(r.fields) > 0
							if flat {
								field.Reset()
							}
							hidden := false
							if len(r.fields) > 0 {
								parent := r.fields[len(r.fields)-1]
								hidden = parent.hidden || !parent.result
							}
							r.fields = append(r.fields, fieldState{hidden: hidden})
						case "separate":
							if len(r.fields) > 0 {
								r.fields[len(r.fields)-1].result = true
							}
						case "end":
							if len(r.fields) > 0 {
								r.fields = r.fields[:len(r.fields)-1]
							}
							if len(r.fields) == 0 {
								finishField()
							}
						}
						continue
					case "instrText":
						if flat && len(r.fields) > 0 {
							continue
						}
						if field.Len() == 0 {
							fieldStart = len(p.Runs)
						}
						field.WriteString(value)
						continue
					case "ruby":
						p.markItem()
						p.Ruby = &Ruby{Base: c.child("rubyBase").content(wordNS), Annotation: c.child("rt").content(wordNS), Alignment: c.child("rubyPr").child("rubyAlign").w("val")}
						continue
					case "footnoteReference", "endnoteReference":
						if !allowNotes {
							continue
						}
						kind := strings.TrimSuffix(c.Name.Local, "Reference")
						id := c.w("id")
						runs, found := r.notes[kind][id]
						if !found {
							continue
						}
						for _, run := range runs {
							cost := len(run.Text)
							for _, v := range fontStrings(run.Font) {
								cost += len(v)
							}
							if rev := run.Revision; rev != nil {
								cost += len(rev.Author) + len(rev.Date)
							}
							if run.Link != nil {
								cost += len(run.Link.Target)
							}
							if e := r.budget.charge(1, cost); e != nil {
								return e
							}
						}
						runs = append([]Run(nil), runs...)
						p.Runs = append(p.Runs, Run{Note: &Note{Endnote: kind == "endnote", Runs: runs}})
						continue
					case "pict", "drawing":
						if !allowNotes {
							continue
						}
						var boxes []*xnode
						c.boxes(&boxes)
						if len(boxes) != 0 {
							p.markItem()
							if p.TextBox == nil {
								p.TextBox = &TextBox{Frame: Frame{Width: 140, Height: 90}}
							}
							for _, box := range boxes {
								ps, e := r.blocks(box)
								if e != nil {
									return e
								}
								p.TextBox.Content = append(p.TextBox.Content, ps...)
							}
							continue
						}
						if r.skip {
							p.SkippedImage = true
							continue
						}
						id := c.find("urn:schemas-microsoft-com:vml", "imagedata").get(relNS, "id")
						if id == "" {
							id = c.find("http://schemas.openxmlformats.org/drawingml/2006/main", "blip").get(relNS, "embed")
						}
						if rel := r.refs[id]; rel.kind == "image" && !rel.external {
							raw := r.t.parts[rel.target]
							pic, e := r.budget.picture(raw, Frame{}, true)
							if e != nil {
								return e
							}
							if pic == nil {
								p.SkippedImage = true
								continue
							}
							pic.Alt = c.find("urn:schemas-microsoft-com:vml", "shape").get("", "alt")
							if pic.Alt == "" {
								pic.Alt = c.find("http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing", "docPr").get("", "descr")
							}
							if e := r.budget.charge(0, len(pic.Alt)); e != nil {
								return e
							}
							p.markItem()
							p.Picture = pic
						}
						continue
					case "t", "delText":
					default:
						continue
					}
					if l != nil {
						if e := r.budget.charge(0, len(l.Target)); e != nil {
							return e
						}
					}
					if len(r.fields) > 0 {
						state := r.fields[len(r.fields)-1]
						if state.hidden || (!state.result && simple) {
							continue
						}
					}
					p.Runs = append(p.Runs, Run{Text: value, Font: f, Link: l, Revision: rev})
				}
				return nil
			}
		}
		for _, c := range v.children {
			if e := inspect(c, l, rev); e != nil {
				return e
			}
		}
		return nil
	}
	if e := inspect(n, nil, nil); e != nil {
		return nil, e
	}
	if len(r.fields) == 0 && field.Len() > 0 {
		finishField()
	}
	if p.Ruby != nil && p.Ruby.Base == "" && p.Ruby.Annotation == "" {
		return nil, errors.New("word: empty ruby")
	}
	return p, nil
}

// ReadDOCX opens a Word document with these package and image settings.
func (o ReadOptions) ReadDOCX(data []byte) (*Document, error) {
	t, e := o.Limits.openPackage(data, false)
	if e != nil {
		return nil, e
	}
	d := new(Document)
	if e = d.Settings.read(t.parts["word/settings.xml"]); e != nil {
		return nil, e
	}
	for _, name := range []string{"docProps/core.xml", "docProps/app.xml"} {
		if e = d.Properties.read(t.parts[name]); e != nil {
			return nil, e
		}
	}
	r := docInput{t: t, skip: o.SkipImages, budget: newBudget(o.Limits), comments: map[string]*Comment{}, notes: make(map[string]map[string][]Run)}
	root, part, e := r.part(t.stories[0])
	if e != nil {
		return nil, e
	}
	body := root.child("body")
	if body == nil {
		return nil, errors.New("word: missing body")
	}
	if e = r.auxiliary(part.refs); e != nil {
		return nil, e
	}
	var s *Section
	for _, body := range root.children {
		if body.Name.Space != wordNS || body.Name.Local != "body" {
			continue
		}
		for _, block := range body.children {
			if s == nil {
				s = d.Section()
			}
			ps, e := part.blocks(&xnode{children: []*xnode{block}})
			if e != nil {
				return nil, e
			}
			s.Paragraphs = append(s.Paragraphs, ps...)
			sect := block
			if block.Name.Local != "sectPr" {
				sect = block.child("pPr").child("sectPr")
			}
			if sect == nil {
				continue
			}
			for _, item := range sect.children {
				v := item.StartElement
				switch v.Name.Local {
				case "headerReference", "footerReference":
					rel := part.refs[item.get(relNS, "id")]
					if rel.external || rel.target == "" {
						continue
					}
					story, source, e := r.part(rel.target)
					if e != nil {
						return nil, e
					}
					content, e := source.blocks(story)
					if e != nil {
						return nil, e
					}
					variant := item.w("type")
					if variant == "odd" {
						variant = "default"
					}
					if e = s.SetStory(v.Name.Local == "footerReference", variant, content); e != nil {
						return nil, e
					}
				case "pgSz":
					if s != nil {
						s.Page.Width = number(v, "w", s.Page.Width)
						s.Page.Height = number(v, "h", s.Page.Height)
					}
				case "type":
					if s != nil {
						s.Page.BreakType = attr(v, "val")
					}
				case "vAlign":
					if s != nil {
						s.Page.Vertical = attr(v, "val")
					}
				case "pgNumType":
					if s != nil && attr(v, "start") != "" {
						s.Page.NumberStart = new(number(v, "start", 1))
					}
				case "pgMar":
					if s != nil {
						s.Page.HeaderHeight = number(v, "header", 720)
						s.Page.FooterHeight = number(v, "footer", 720)
						s.Page.Gutter = number(v, "gutter", 0)
						for i, k := range []string{"top", "right", "bottom", "left"} {
							s.Page.Margins[i] = number(v, k, 1440)
						}
					}
				case "cols":
					if s != nil {
						n := number(v, "num", 1)
						if n <= 65535 {
							s.Page.Columns = uint16(n)
						}
						s.Page.Gap = number(v, "space", 720)
					}
				}
			}
			s = nil
		}
	}
	return d, nil
}

type placedBlock struct {
	at   int
	item *Paragraph
}

func (p *Paragraph) hasItem() bool {
	return p.PageBreak || p.Picture != nil || p.Ruby != nil || p.Field != "" || p.TextBox != nil || len(p.Formula) > 0
}
func (p *Paragraph) markItem() {
	if p.hasItem() {
		item := &Paragraph{PageBreak: p.PageBreak, Picture: p.Picture, Ruby: p.Ruby, Field: p.Field, TextBox: p.TextBox, Formula: p.Formula}
		p.pending = append(p.pending, placedBlock{p.itemAt, item})
		p.PageBreak, p.Picture, p.Ruby, p.Field, p.TextBox, p.Formula = false, nil, nil, "", nil, nil
	}
	p.itemAt = len(p.Runs)
}

// Writers represent these items as blocks. Keep the surrounding runs in source order.
func (p *Paragraph) appendTo(out *[]*Paragraph, b *documentBudget) error {
	if len(p.pending) == 0 && (!p.hasItem() || len(p.Runs) == 0) {
		p.itemAt = 0
		*out = append(*out, p)
		return nil
	}
	p.markItem()
	items, runs := p.pending, p.Runs
	// The source paragraph already accounts for one output block.
	if e := b.charge(len(items)-1, 0); e != nil {
		return e
	}
	fields := p.importedFields
	p.importedFields = nil
	p.Preserve = ""
	setFields := func(p *Paragraph, offset int) {
		for len(fields) > 0 && fields[0].end <= offset+len(p.Runs) {
			f := fields[0]
			fields = fields[1:]
			if f.start >= offset {
				if p.Preserve == "" {
					p.Preserve = "{" + f.code + "}"
				}
				f.start -= offset
				f.end -= offset
				p.importedFields = append(p.importedFields, f)
			}
		}
	}
	p.pending = nil
	p.Runs = nil
	start := 0
	for _, v := range items {
		if v.at > start {
			if e := b.charge(1, 0); e != nil {
				return e
			}
			p.Runs = runs[start:v.at:v.at]
			setFields(p, start)
			*out = append(*out, p)
			p = &Paragraph{Style: p.Style, Format: p.Format}
			p.Format.PageBreakBefore = false
		}
		v.item.Style = p.Style
		v.item.Format = p.Format
		if v.at == 0 && start == 0 {
			v.item.List, p.List = p.List, nil
			v.item.Bookmark, p.Bookmark = p.Bookmark, ""
			p.Format.PageBreakBefore = false
		}
		*out = append(*out, v.item)
		start = v.at
	}
	if start < len(runs) {
		if e := b.charge(1, 0); e != nil {
			return e
		}
		p.Runs = runs[start:]
		setFields(p, start)
		*out = append(*out, p)
	}
	return nil
}
func splitItems(ps *[]*Paragraph, b *documentBudget) error {
	for _, p := range *ps {
		if len(p.pending) != 0 || p.hasItem() && len(p.Runs) != 0 {
			src := *ps
			*ps = nil
			for _, p := range src {
				if e := p.appendTo(ps, b); e != nil {
					return e
				}
			}
			break
		}
	}
	return nil
}

type importedField struct {
	start, end int
	code       string
}

func liveField(code string) bool {
	words := strings.Fields(code)
	if restrictedField(code) || len(words) == 0 || strings.ContainsAny(code, "{}") {
		return false
	}
	switch strings.ToUpper(words[0]) {
	case "PAGE", "NUMPAGES", "SECTIONPAGES", "DATE", "TIME", "SEQ", "TOC", "STYLEREF":
		return true
	case "HYPERLINK":
		if len(words) < 2 {
			return false
		}
		target := words[1]
		if len(target) >= 2 && target[0] == '"' && target[len(target)-1] == '"' {
			target = target[1 : len(target)-1]
		}
		_, e := (Link{Target: target}).destination()
		return e == nil
	}
	return false
}

func fontStrings(f Font) [7]string {
	return [7]string{f.Name, f.Style, f.Lang, f.Vertical, f.Highlight, f.Underline, f.Colour}
}
