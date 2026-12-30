package word

import (
	"encoding/xml"
	"errors"
	"path"
	"strings"
)

// xnode is built only by the bounded XML walker. Character data is kept on its parent.
type xnode struct {
	xml.StartElement
	children []*xnode
	text     []byte
}

func parseTree(b []byte) (*xnode, error) { return mixedTree(b, false) }
func mixedTree(b []byte, ordered bool) (*xnode, error) {
	root := new(xnode)
	stack := []*xnode{root}
	err := walkXML(b, func(tok xml.Token, _, _ int) error {
		p := stack[len(stack)-1]
		switch v := tok.(type) {
		case xml.StartElement:
			n := &xnode{StartElement: v}
			p.children = append(p.children, n)
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			if ordered && len(stack) > 1 {
				p.children = append(p.children, &xnode{text: append([]byte(nil), v...)})
			} else {
				p.text = append(p.text, v...)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(root.children) != 1 {
		return nil, errors.New("word: missing XML root")
	}
	return root.children[0], nil
}
func (n *xnode) get(ns, k string) string {
	if n != nil {
		for _, a := range n.Attr {
			if a.Name.Space == ns && a.Name.Local == k {
				return a.Value
			}
		}
	}
	return ""
}
func (n *xnode) w(k string) string { return n.get(wordNS, k) }
func (n *xnode) child(tag string) *xnode {
	if n != nil {
		for _, v := range n.children {
			if v.Name.Space == wordNS && v.Name.Local == tag {
				return v
			}
		}
	}
	return nil
}
func (n *xnode) find(ns, tag string) *xnode {
	if n != nil {
		if n.Name.Space == ns && n.Name.Local == tag {
			return n
		}
		for _, v := range n.children {
			if c := v.find(ns, tag); c != nil {
				return c
			}
		}
	}
	return nil
}
func (n *xnode) content(ns string) string {
	var b strings.Builder
	var visit func(*xnode)
	visit = func(v *xnode) {
		if v == nil {
			return
		}
		if v.Name.Space == ns && v.Name.Local == "t" {
			b.Write(v.text)
		}
		for _, c := range v.children {
			visit(c)
		}
	}
	visit(n)
	return b.String()
}

type partRef struct {
	target, kind string
	external     bool
}

func (t *Template) refs(name string) (map[string]partRef, error) {
	folder, leaf := path.Split(name)
	refs := map[string]partRef{}
	data, ok := t.parts[folder+"_rels/"+leaf+".rels"]
	if !ok {
		return refs, nil
	}
	root, e := parseTree(data)
	if e != nil {
		return nil, e
	}
	for _, n := range root.children {
		if n.Name.Local != "Relationship" {
			continue
		}
		id := n.get("", "Id")
		if _, ok := refs[id]; ok {
			return nil, errors.New("word: duplicate relationship")
		}
		target := n.get("", "Target")
		external := n.get("", "TargetMode") == "External"
		if !external {
			if strings.HasPrefix(target, "/") {
				target = strings.TrimPrefix(target, "/")
			} else {
				target = path.Join(folder, target)
			}
			if target == ".." || strings.HasPrefix(target, "../") || strings.ContainsAny(target, "\\:\x00") {
				return nil, errors.New("word: invalid part reference")
			}
		}
		refs[id] = partRef{target, path.Base(n.get("", "Type")), external}
	}
	return refs, nil
}
