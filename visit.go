package word

import (
	"encoding/base64"
	"errors"
	"golang.org/x/net/html"
	"strconv"
	"strings"
)

// HTMLImport accepts an explicit image resolver. Ordinary file names and URLs remain inert.
type HTMLImport struct {
	Resolve         func(string) ([]byte, error)
	TrimBlankNodes  bool
	Search, Replace string
}

// ReadHTML imports HTML5 without fetching remote assets or loading stylesheets.
func ReadHTML(src string) (*Document, error) { return (HTMLImport{}).Read(src) }

type htmlInput struct {
	lists   map[string]int
	options HTMLImport
	limits  PackageLimits
	doc     *Document
	rules   map[string]string
	checks  int
	budget  *documentBudget
}

func ha(n *html.Node, k string) string {
	for _, a := range n.Attr {
		if a.Key == k {
			return a.Val
		}
	}
	return ""
}
func htmlContent(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node, int)
	walk = func(v *html.Node, d int) {
		if d > 128 {
			return
		}
		if v.Type == html.TextNode {
			b.WriteString(v.Data)
		}
		for c := v.FirstChild; c != nil; c = c.NextSibling {
			walk(c, d+1)
		}
	}
	walk(n, 0)
	return b.String()
}

// Read parses one document using application-supplied resources only.
func (o HTMLImport) Read(source string) (*Document, error) {
	return o.ReadWithLimits(source, PackageLimits{})
}

// ReadWithLimits checks HTML input, traversal and image budgets.
func (o HTMLImport) ReadWithLimits(source string, l PackageLimits) (*Document, error) {
	return o.fragment(source, l, nil)
}
func htmlListKey(l Level) string {
	key := l.Format
	if l.Start != nil {
		key += strconv.Itoa(int(*l.Start))
	}
	return key
}
func (o HTMLImport) fragment(source string, l PackageLimits, numbers []Numbering) (*Document, error) {
	l = l.effective()
	if len(source) > l.InputBytes {
		return nil, &LimitError{"input bytes", l.InputBytes}
	}
	tokens := html.NewTokenizer(strings.NewReader(source))
	for n := 0; ; n++ {
		if n > 2*l.Nodes {
			return nil, &LimitError{"nodes", l.Nodes}
		}
		k := tokens.Next()
		if k == html.ErrorToken {
			break
		}
		if k != html.StartTagToken && k != html.SelfClosingTagToken && k != html.EndTagToken {
			continue
		}
		_, more := tokens.TagName()
		for i := 0; more; i++ {
			if i >= l.Attributes {
				return nil, &LimitError{"attributes", l.Attributes}
			}
			_, _, more = tokens.TagAttr()
		}

	}
	root, e := html.Parse(strings.NewReader(source))
	if e != nil {
		return nil, e
	}
	h := &htmlInput{options: o, lists: map[string]int{}, doc: &Document{Numbering: numbers}, rules: make(map[string]string), budget: newBudget(l), limits: l}
	for i, n := range numbers {
		if n.Instances > 0 && len(n.Levels) > 0 {
			h.lists[htmlListKey(n.Levels[0])] = i + 1
		}
	}
	nodes := 0
	for n := range root.Descendants() {
		nodes++
		if nodes > l.Nodes {
			return nil, &LimitError{"nodes", l.Nodes}
		}
		if n.Type == html.ElementNode {
			depth := 0
			for a := n; a != root; a = a.Parent {
				depth++
				if depth > l.Depth {
					return nil, &LimitError{"depth", l.Depth}
				}
			}
			if len(n.Attr) > l.Attributes {
				return nil, &LimitError{"attributes", l.Attributes}
			}
		}

		if n.Type == html.ElementNode && n.Data == "style" {
			for rule := range strings.SplitSeq(htmlContent(n), "}") {
				key, css, ok := strings.Cut(rule, "{")
				if ok {
					h.rules[strings.TrimSpace(key)] = css
				}
			}
		}
	}
	s := h.doc.Section()
	var p *Paragraph
	if e = h.visit(root, s, &p, Font{}, 0, "", 0, 0); e != nil {
		return nil, e
	}
	if e := splitItems(&s.Paragraphs, h.budget); e != nil {
		return nil, e
	}
	return h.doc, nil
}

// Append imports a fragment into an existing section.
func (o HTMLImport) Append(d *Document, section *Section, source string) error {
	if d == nil || section == nil {
		return errors.New("word: missing import target")
	}
	doc, e := o.fragment(source, PackageLimits{}, append([]Numbering(nil), d.Numbering...))
	if e != nil {
		return e
	}
	d.Numbering = doc.Numbering
	section.Paragraphs = append(section.Paragraphs, doc.Sections[0].Paragraphs...)
	return nil
}
func (h *htmlInput) image(n *html.Node, css string, p *Paragraph) error {
	src := ha(n, "src")
	if h.options.Search != "" {
		if strings.Count(src, h.options.Search) > maxOutput/max(1, len(h.options.Replace)) {
			return ErrLimit
		}
		src = strings.ReplaceAll(src, h.options.Search, h.options.Replace)
	}
	var data []byte
	var e error
	if strings.HasPrefix(src, "data:image/") {
		prefix, payload, ok := strings.Cut(src, ",")
		if !ok || !strings.HasSuffix(prefix, ";base64") || len(payload) > 24<<20 {
			return errors.New("word: invalid image data")
		}
		data, e = base64.StdEncoding.DecodeString(payload)
	} else if h.options.Resolve != nil {
		data, e = h.options.Resolve(src)
	} else {
		if alt := ha(n, "alt"); alt != "" {
			if e := h.budget.charge(0, len(alt)); e != nil {
				return e
			}
			p.Push(alt, Font{})
		}
		return nil
	}
	if e != nil {
		return e
	}
	size := func(v string) float64 {
		if x, ok := strings.CutSuffix(v, "pt"); ok {
			n, _ := strconv.ParseFloat(x, 64)
			return n * 4 / 3
		}
		n, _ := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
		return n
	}
	f := Frame{Width: size(ha(n, "width")), Height: size(ha(n, "height"))}
	f.Pixels = f.Width > 0 || f.Height > 0
	for decl := range strings.SplitSeq(css, ";") {
		k, v, _ := strings.Cut(decl, ":")
		v = strings.TrimSpace(v)
		if strings.TrimSpace(k) == "float" && (v == "left" || v == "right") {
			f.Positioning = "relative"
			f.WrappingStyle = "tight"
			f.Float = v
		}
	}
	pic, e := h.budget.picture(data, f, false)
	if e != nil {
		return e
	}
	pic.Alt = ha(n, "alt")
	if e := h.budget.charge(0, len(pic.Alt)); e != nil {
		return e
	}
	p.markItem()
	p.Picture = pic
	return nil
}
func (h *htmlInput) visit(n *html.Node, s *Section, current **Paragraph, f Font, depth int, list string, level uint8, instance int) error {
	if depth > h.limits.Depth {
		return &LimitError{"depth", h.limits.Depth}
	}
	if e := h.budget.charge(1, 0); e != nil {
		return e
	}
	if len(n.Attr) > h.limits.Attributes {
		return &LimitError{"attributes", h.limits.Attributes}
	}

	ensure := func() *Paragraph {
		if *current == nil {
			*current = s.Paragraph()
		}
		return *current
	}
	if n.Type == html.TextNode {
		if (*current == nil && (n.Parent == nil || n.Parent.Data != "h0") || h.options.TrimBlankNodes) && strings.TrimSpace(n.Data) == "" {
			return nil
		}
		if e := h.budget.charge(0, len(n.Data)+len(f.Name)+len(f.Lang)); e != nil {
			return e
		}
		if n.Data == "\n" && n.PrevSibling != nil && n.PrevSibling.Data == "br" {
			return nil
		}
		if *current == nil {
			ensure().PlainText = true
		}
		ensure().Push(cleanText(n.Data), f)
		return nil
	}
	block := false
	pageAfter := false
	if n.Type == html.ElementNode {
		tag := n.Data
		var parts []string
		parts = append(parts, h.rules[tag])
		for _, class := range strings.Fields(ha(n, "class")) {
			parts = append(parts, h.rules["."+class])
		}
		parts = append(parts, h.rules["#"+ha(n, "id")], ha(n, "style"))
		for _, v := range parts {
			if e := h.budget.charge(0, len(v)); e != nil {
				return e
			}
		}
		css := strings.Join(parts, ";")
		if lang := ha(n, "lang"); lang != "" {
			f.Lang = lang
		}
		switch tag {
		case "head", "script", "style", "template", "iframe", "object":
			return nil
		case "p", "li", "h1", "h2", "h3", "h4", "h5", "h6":
			if strings.Contains(strings.ReplaceAll(css, " ", ""), "page-break-after:always") {
				pageAfter = true
			}
			block = true
			if tag == "li" && n.FirstChild != nil && n.FirstChild.NextSibling == nil && (n.FirstChild.Data == "ol" || n.FirstChild.Data == "ul") && n.FirstChild.Type == html.ElementNode {
				*current = nil
				break
			}
			if !(tag == "p" && n.Parent != nil && n.Parent.Data == "li" && n.PrevSibling == nil && *current != nil) {
				*current = s.Paragraph()
			}
			if tag[0] == 'h' {
				(*current).Style = "Heading" + tag[1:]
			}
			if tag == "li" && list != "" {
				(*current).List = &ListItem{Instance: instance, Name: list, Level: level}
			}
		case "div", "section", "blockquote", "header", "footer":
			block = true
			*current = nil
		case "ol", "ul":
			block = true
			*current = nil
			if list != "" {
				if level >= 8 {
					return ErrLimit
				}
				level++
			} else {

				list = "HTML" + strconv.Itoa(len(h.doc.Numbering)+1)
				a := preset(3)
				if tag == "ol" {
					a = preset(9)
					kind := map[string]string{"a": "lowerLetter", "A": "upperLetter", "i": "lowerRoman", "I": "upperRoman"}[ha(n, "type")]
					if kind == "" {
						kind = "decimal"
					}
					a.Levels[0].Format = kind
					if start, e := strconv.ParseUint(ha(n, "start"), 10, 32); e == nil && start > 0 {
						a.Levels[0].Start = new(uint32(start))
					}
				}
				key := htmlListKey(a.Levels[0])
				id := h.lists[key]
				if id == 0 {
					if len(h.doc.Numbering) >= 4096 {
						return &LimitError{"numbering", 4096}
					}
					for _, n := range h.doc.Numbering {
						if n.Name == list {
							list += "_"
						}
					}
					a.Name = list
					h.doc.Numbering = append(h.doc.Numbering, a)
					id = len(h.doc.Numbering)
					h.lists[key] = id
				}
				def := &h.doc.Numbering[id-1]
				def.Instances++
				list, instance = def.Name, def.Instances
			}
		case "table":
			*current = nil
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Data == "caption" {
					text := cleanText(htmlContent(c))
					if e := h.budget.charge(2, len(text)); e != nil {
						return e
					}
					s.Text(text)
				}
			}
			return h.table(n, s, f, depth)
		case "img":
			return h.image(n, css, ensure())
		case "input":
			if ha(n, "type") == "checkbox" {
				if *current != nil {
					return errors.New("word: inline checkbox")
				}
				v := ""
				if ha(n, "checked") == "true" {
					v = "1"
				}
				s.Paragraph().Form = &FormField{Kind: "checkbox", Name: "checkbox" + strconv.Itoa(h.checks), Value: v}
				h.checks++
			}
			return nil
		case "br":
			ensure().LineBreak()
			return nil
		case "hr":
			*current = nil
			p := s.Paragraph()
			p.Format = ParagraphFormat{Before: new(int32(120)), After: new(int32(120)), LineHeight: new(1.0), BorderBottomSize: 1, BorderBottomColor: "000000"}
			p.Push("", Font{Size: 3})
			return nil
		case "b", "strong":
			f.Bold = new(true)
		case "i", "em":
			f.Italic = new(true)
		case "sup":
			f.Vertical = "superscript"
		case "sub":
			f.Vertical = "subscript"
		case "u":
			f.Underline = "single"
		case "ruby":
			r := new(Ruby)
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Data == "rt" {
					r.Annotation = htmlContent(c)
				} else if c.Data != "rp" {
					r.Base += htmlContent(c)
				}
			}
			if e := h.budget.charge(0, len(r.Base)+len(r.Annotation)); e != nil {
				return e
			}
			ensure().markItem()
			ensure().Ruby = r
			return nil
		case "a":
			href := ha(n, "href")
			if href == "" {
				href = "#"
			}
			p := ensure()
			internal := strings.HasPrefix(href, "#") && len(href) > 1
			if internal {
				href = href[1:]
			}
			text := cleanText(htmlContent(n))
			if e := h.budget.charge(0, len(text)+len(href)+len(f.Lang)+len(f.Name)); e != nil {
				return e
			}
			l := Link{Target: href, Internal: internal}
			if _, e := l.destination(); e != nil {
				p.Push(text, f)
				return nil
			}
			htmlStyle(nil, &f, css)
			p.Runs = append(p.Runs, Run{Text: text, Font: f, Link: &l, HTMLLink: true})
			return nil
		}
		htmlStyle(*current, &f, css)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if e := h.visit(c, s, current, f, depth+1, list, level, instance); e != nil {
			return e
		}
	}
	if pageAfter {
		s.PageBreak()
	}
	if block {
		*current = nil
	}
	return nil
}
func (h *htmlInput) table(n *html.Node, s *Section, f Font, depth int) error {
	width := func(v string, def uint32) uint32 {
		if v == "" {
			return def
		}
		if num, ok := strings.CutSuffix(v, "%"); ok {
			p, _ := strconv.ParseUint(num, 10, 16)
			return uint32(p) * 50
		}
		a, _ := strconv.ParseUint(v, 10, 24)
		return uint32(a) * 15
	}
	fmt := &TableFormat{Width: width(ha(n, "width"), 0), Unit: "dxa", Layout: "autofit"}
	if strings.HasSuffix(ha(n, "width"), "%") {
		fmt.Unit = "pct"
	}
	if v := ha(n, "cellspacing"); v != "" {
		fmt.CellSpacing = new(width(v, 0))
	}
	t := &Table{Format: fmt}
	s.Paragraph().Table = t
	for row := range n.Descendants() {
		if row.Type != html.ElementNode || row.Data != "tr" {
			continue
		}
		owner := row.Parent
		for owner != nil && owner.Data != "table" {
			owner = owner.Parent
		}
		if owner != n {
			continue
		}
		var cells []Cell
		for c := row.FirstChild; c != nil; c = c.NextSibling {
			if c.Data != "td" && c.Data != "th" {
				continue
			}
			span, _ := strconv.ParseUint(ha(c, "colspan"), 10, 16)
			cell := Cell{Width: width(ha(c, "width"), fmt.Width), Span: uint16(span), Percent: fmt.Unit == "pct"}
			cell.Format.VAlign = ha(c, "valign")
			if bg := strings.TrimPrefix(ha(c, "bgcolor"), "#"); validColour(bg) {
				cell.Format.Shading = &Shading{Fill: bg}
			}
			for decl := range strings.SplitSeq(ha(c, "style"), ";") {
				k, v, _ := strings.Cut(decl, ":")
				if strings.TrimSpace(k) == "padding" {
					pad := uint32(max(twips(strings.TrimSpace(v)), 0))
					cell.Format.PaddingTop = &pad
					cell.Format.PaddingBottom = &pad
					cell.Format.PaddingLeft = &pad
					cell.Format.PaddingRight = &pad
				}
			}
			cellFont := f
			if cell.Format.Shading != nil {
				cellFont.Shading = cell.Format.Shading
			}
			tmp := new(Section)
			var p *Paragraph
			for child := c.FirstChild; child != nil; child = child.NextSibling {
				if e := h.visit(child, tmp, &p, cellFont, depth+1, "", 0, 0); e != nil {
					return e
				}
			}
			if e := splitItems(&tmp.Paragraphs, h.budget); e != nil {
				return e
			}
			cell.Content = tmp.Paragraphs
			cells = append(cells, cell)
		}
		t.Rows = append(t.Rows, cells)
		t.RowFormats = append(t.RowFormats, RowFormat{TblHeader: row.Parent.Data == "thead"})
	}
	return nil
}
