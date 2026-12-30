package word

import (
	"encoding/hex"
	"errors"
	"golang.org/x/net/html"
	"strings"
)

func validColour(s string) bool {
	if len(s) != 6 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func cssFont(f *Font, css string) {
	for decl := range strings.SplitSeq(css, ";") {
		k, v, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "font-weight":
			f.Bold = new(strings.Contains(v, "bold"))
		case "font-style":
			f.Italic = new(v == "italic" || v == "oblique")
		case "font-size":
			if n, ok := Convert("cssToPoint", v); ok && n >= .5 && n <= 819 {
				f.Size = n
			}
		case "color":
			c := strings.TrimPrefix(v, "#")
			if validColour(c) {
				f.Colour = c
			}
		case "text-decoration":
			if strings.Contains(v, "underline") {
				f.Underline = "single"
			}
			if strings.Contains(v, "line-through") {
				f.Strike = new(true)
			}
		}
	}
}

// ReadHTML imports HTML5 without fetching remote assets or loading stylesheets.
func ReadHTML(source string) (*Document, error) {
	if len(source) > 32<<20 || strings.Count(source, "<") > 500000 {
		return nil, errors.New("word: HTML input limit")
	}
	root, e := html.Parse(strings.NewReader(source))
	if e != nil {
		return nil, e
	}
	d := new(Document)
	s := d.Section()
	var p *Paragraph
	budget := 1000000
	var visit func(*html.Node, Font, int) error
	visit = func(n *html.Node, f Font, depth int) error {
		budget--
		if depth > 128 || budget < 0 || len(n.Attr) > 256 {
			return errors.New("word: HTML complexity limit")
		}
		block := false
		value := ""
		switch n.Type {
		case html.TextNode:
			value = n.Data
		case html.ElementNode:
			switch n.Data {
			case "script", "style", "head", "template", "iframe", "object":
				return nil
			case "strong", "b":
				f.Bold = new(true)
			case "i", "em":
				f.Italic = new(true)
			case "u":
				f.Underline = "single"
			case "s", "strike", "del":
				f.Strike = new(true)
			case "br":
				value = "\n"
			case "div", "section":
				block = true
				p = nil
			case "p", "li", "h1", "h2", "h3", "h4", "h5", "h6", "td", "th":
				block = true
				p = s.Paragraph()
				if n.Data[0] == 'h' {
					p.Style = "Heading" + n.Data[1:]
				}
			}
			for _, a := range n.Attr {
				if a.Key == "style" {
					cssFont(&f, a.Val)
				}
			}
		}
		if value != "" {
			if p == nil {
				if strings.TrimSpace(value) == "" {
					return nil
				}
				p = s.Paragraph()
			}
			p.Push(value, f)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if e := visit(c, f, depth+1); e != nil {
				return e
			}
		}
		if block {
			p = nil
		}
		return nil
	}
	if e = visit(root, Font{}, 0); e != nil {
		return nil, e
	}
	return d, nil
}
