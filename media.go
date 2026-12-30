package word

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// ImageOptions overrides the dimensions in a template image macro.
type ImageOptions struct {
	Width, Height string
	Ratio         *bool
	Limit         *int // Maximum replacements per story. Nil replaces all.
}

var dimension = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)(cm|mm|in|pt|pc|px|%|em|ex)?$`)

func size(raw string, def float64) (float64, string) {
	if raw == "auto" {
		return 0, "auto"
	}
	m := dimension.FindStringSubmatch(raw)
	if m == nil {
		return def, "px"
	}
	n, e := strconv.ParseFloat(m[1], 64)
	if e != nil || n > 1000000 || n <= 0 {
		return def, "px"
	}
	unit := m[2]
	if unit == "" {
		unit = "px"
	}
	return n, unit
}
func dimensionText(n float64, u string) string {
	if u == "auto" {
		return u
	}
	return strconv.FormatFloat(n, 'f', -1, 64) + u
}
func (o ImageOptions) dimensions(args string, nativeWidth, nativeHeight int) string {
	ratio := float64(nativeWidth) / float64(nativeHeight)
	width, height := "", ""
	fit := true
	for i, item := range strings.Split(args, ":") {
		k, v, named := strings.Cut(item, "=")
		if !named {
			k = ""
			v = item
		}
		switch {
		case k == "ratio" || k == "" && i == 2:
			fit = !(v == "-" || v == "f" || v == "false" || v == "")
		case k == "size" || i == 0 && k == "" && strings.Contains(v, "x") && !strings.HasSuffix(v, "px"):
			width, height, _ = strings.Cut(v, "x")
		case k == "width" || k == "" && i == 0:
			width = v
		case k == "height" || k == "" && i == 1:
			if height == "" {
				height = v
			}
		}
	}
	if o.Width != "" {
		width = o.Width
	}
	if o.Height != "" {
		height = o.Height
	}
	if o.Ratio != nil {
		fit = *o.Ratio
	}
	w, u := size(width, 115)
	h, v := size(height, 70)
	if strings.Contains(args, ":") && (width == "" || height == "") {
		switch {
		case width == "" && height == "":
			w, h = float64(nativeWidth), float64(nativeHeight)
		case width == "" && v != "auto":
			w, u = h*ratio, v
		case height == "" && u != "auto":
			h, v = w/ratio, u
		}
	} else if fit && u == v && u != "auto" {
		if h*ratio > w {
			h = w / ratio
		} else {
			w = h * ratio
		}
	}
	return "width:" + dimensionText(w, u) + ";height:" + dimensionText(h, v)
}
func addRel(parts map[string][]byte, source, kind, target string) (string, error) {
	dir, leaf := path.Split(source)
	key := dir + "_rels/" + leaf + ".rels"
	b, ok := parts[key]
	if !ok {
		b = []byte(relsStart + "</Relationships>")
	}
	ids := map[string]bool{}
	e := walkXML(b, func(tok xml.Token, _, _ int) error {
		if el, ok := tok.(xml.StartElement); ok {
			for _, a := range el.Attr {
				if a.Name.Local == "Id" {
					ids[a.Value] = true
				}
			}
		}
		return nil
	})
	if e != nil {
		return "", e
	}
	for i := 1; i <= 100000; i++ {
		id := fmt.Sprintf("rId%d", i)
		if ids[id] {
			continue
		}
		var m markup
		m.literal(target)
		if m.err != nil {
			return "", m.err
		}
		parts[key], e = insertXML(b, relationship(id, kind, m.String()))
		return id, e
	}
	return "", ErrLimit
}

// SetImage replaces matching template macros with a caller-provided PNG, JPEG or GIF. The supplier runs at most once.
func (t *Template) SetImage(name string, options ImageOptions, load func() ([]byte, error)) error {
	if options.Limit != nil && *options.Limit == 0 {
		return nil
	}
	vars, e := t.Variables()
	if e != nil {
		return e
	}
	match := func(key string) bool { return key == name || strings.HasPrefix(key, name+":") }
	found := false
	for _, v := range vars {
		if match(v.Name) {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	if load == nil {
		return errors.New("word: missing image supplier")
	}
	b, e := load()
	if e != nil {
		return e
	}
	pic, e := t.limits.NewPicture(b, Frame{})
	if e != nil {
		return e
	}
	next := make(map[string][]byte, len(t.parts))
	for k, v := range t.parts {
		next[k] = v
	}
	media := map[string]string{}
	total := 0
	for _, story := range t.stories {
		has := false
		_, e = t.scan(t.parts[story], false, func(k string) (string, bool) { has = has || match(k); return "", false })
		if e != nil {
			return e
		}
		if !has {
			continue
		}
		dir, _ := path.Split(story)
		target := media[dir]
		if target == "" {
			for i := 1; ; i++ {
				target = fmt.Sprintf("media/image%d.%s", i, pic.kind)
				if _, exists := next[dir+target]; !exists {
					break
				}
			}
			media[dir] = target
			total += len(b)
			if total > t.limits.ExpandedBytes {
				return ErrLimit
			}
			next[dir+target] = bytes.Clone(b)
			var m markup
			m.add(`<Override PartName="/`)
			m.literal(dir + target)
			m.add(`" ContentType="image/` + pic.kind + `"/>`)
			if m.err != nil {
				return m.err
			}
			next["[Content_Types].xml"], e = insertXML(next["[Content_Types].xml"], m.String())
			if e != nil {
				return e
			}
		}
		id, e := addRel(next, story, "image", target)
		if e != nil {
			return e
		}
		count := 0
		next[story], e = t.scan(t.parts[story], true, func(k string) (string, bool) {
			if !match(k) || options.Limit != nil && *options.Limit >= 0 && count >= *options.Limit {
				return "", false
			}
			count++
			style := options.dimensions(strings.TrimPrefix(strings.TrimPrefix(k, name), ":"), pic.width, pic.height)
			return fmt.Sprintf(`<w:pict xmlns:w="%s" xmlns:v="urn:schemas-microsoft-com:vml" xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:r="%s"><v:shape type="#_x0000_t75" filled="f" stroked="f" style="%s"><v:imagedata r:id="%s" o:title=""/></v:shape></w:pict>`, wordNS, relNS, style, id), true
		})
		if e != nil {
			return e
		}
	}
	if e := t.limits.checkMedia(next); e != nil {
		return e
	}
	if len(next) > t.limits.Entries {
		return ErrLimit
	}
	left := t.limits.ExpandedBytes
	for _, part := range next {
		if len(part) > t.limits.EntryBytes {
			return &LimitError{"entry bytes", t.limits.EntryBytes}
		}
		left -= len(part)
		if left < 0 {
			return ErrLimit
		}
	}
	t.parts = next
	return nil
}

// SetChart replaces the first matching paragraph with a fresh chart part and relationship.
func (t *Template) SetChart(name string, chart Chart) error {
	main := t.stories[0]
	list, e := elements(t.parts[main])
	if e != nil {
		return e
	}
	var selected *element
	marker := t.left + name + t.right
	for _, el := range list {
		if el.kind == "p" && strings.Contains(el.text.String(), marker) {
			selected = el
			break
		}
	}
	if selected == nil {
		return nil
	}
	used := map[int]bool{}
	e = walkXML(t.parts[main], func(tok xml.Token, _, _ int) error {
		if el, ok := tok.(xml.StartElement); ok && el.Name.Local == "docPr" {
			for _, a := range el.Attr {
				if a.Name.Local == "id" {
					n, _ := strconv.Atoi(a.Value)
					used[n] = true
				}
			}
		}
		return nil
	})
	if e != nil {
		return e
	}
	dir, _ := path.Split(main)
	id := 1
	var target string
	for {
		target = fmt.Sprintf("charts/chart%d.xml", id)
		if _, exists := t.parts[dir+target]; !exists && !used[id] {
			break
		}
		id++
	}
	next := *t
	next.parts = make(map[string][]byte, len(t.parts))
	for k, v := range t.parts {
		next.parts[k] = v
	}
	rel, e := addRel(next.parts, main, "chart", target)
	if e != nil {
		return e
	}
	var m markup
	m.add(`<Override PartName="/`)
	m.literal(dir + target)
	m.add(`" ContentType="` + chartType + `"/>`)
	if m.err != nil {
		return m.err
	}
	next.parts["[Content_Types].xml"], e = insertXML(next.parts["[Content_Types].xml"], m.String())
	if e != nil {
		return e
	}
	next.parts[dir+target], e = chart.xml()
	if e != nil {
		return e
	}
	if len(next.parts) > 4096 {
		return ErrLimit
	}
	var x markup
	x.format(`<w:p xmlns:w="%s" xmlns:r="%s">`, wordNS, relNS)
	chart.inline(&x, id)
	x.add("</w:p>")
	if x.err != nil {
		return x.err
	}
	replacement := strings.Replace(x.String(), fmt.Sprintf(`r:id="chart%d"`, id), `r:id="`+rel+`"`, 1)
	if e = next.patchMain(patch{selected.start, selected.end, replacement}); e != nil {
		return e
	}
	t.parts = next.parts
	return nil
}

// SetImages replaces names atomically. Source zero is the fallback when
// fewer option records than names are supplied. Only matching sources load.
func (t *Template) SetImages(names []string, options []ImageOptions, load func(int) ([]byte, error)) error {
	if len(names) == 0 {
		return nil
	}
	if len(options) == 0 || load == nil {
		return errors.New("word: missing image options or supplier")
	}
	next := *t
	var fallback []byte
	work := 512 << 20
	for i, name := range names {
		if i >= len(options) {
			i = 0
		}
		for _, part := range next.parts {
			work -= len(part)
			if work < 0 {
				return ErrLimit
			}
		}
		err := next.SetImage(name, options[i], func() ([]byte, error) {
			if i != 0 {
				return load(i)
			}
			if fallback == nil {
				data, e := load(0)
				if e != nil {
					return nil, e
				}
				fallback = bytes.Clone(data)
			}
			return fallback, nil
		})
		if err != nil {
			return err
		}
	}
	t.parts = next.parts
	return nil
}
