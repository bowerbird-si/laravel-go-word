package word

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"path"
	"sort"
	"strings"
	"unicode/utf8"
)

// Template edits a private copy of a Word2007 package. Unchanged parts may contain active content.
// Do not copy a Template or use it from several goroutines.
type Template struct {
	parts       map[string][]byte
	stories     []string
	left, right string
	limits      PackageLimits
}

// Variable is an exact macro name and its occurrence count across stories.
type Variable struct {
	Name  string
	Count int
}

// Info-ZIP Unicode Path (0x7075) is authoritative only for a matching
// original name. Validate the resolved path before looking up any part.
func partName(f *zip.File) string {
	for b := f.Extra; len(b) >= 4; {
		kind, size := binary.LittleEndian.Uint16(b), int(binary.LittleEndian.Uint16(b[2:]))
		b = b[4:]
		if size > len(b) {
			break
		}
		if kind == 0x7075 && size >= 5 && b[0] == 1 && binary.LittleEndian.Uint32(b[1:]) == crc32.ChecksumIEEE([]byte(f.Name)) {
			return string(b[5:size])
		}
		b = b[size:]
	}
	return f.Name
}
func unpack(data []byte) (map[string][]byte, error) {
	return PackageLimits{}.unpack(data)
}
func (l PackageLimits) unpack(data []byte) (map[string][]byte, error) {
	l = l.effective()
	if len(data) > l.InputBytes {
		return nil, &LimitError{"input bytes", l.InputBytes}
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		return nil, e
	}
	if len(z.File) > l.Entries {
		return nil, &LimitError{"entries", l.Entries}
	}
	parts := map[string][]byte{}
	seen := map[string]bool{}
	left := uint64(l.ExpandedBytes)
	var nodes, rels int
	for _, f := range z.File {
		n := strings.TrimSuffix(partName(f), "/")
		key := strings.ToLower(n)
		if n == "" || n == "." || n == ".." || strings.HasPrefix(n, "../") || strings.HasPrefix(n, "/") || path.Clean(n) != n || strings.ContainsAny(n, "\\:\x00%") || !utf8.ValidString(n) || seen[key] || f.Flags&1 != 0 || (!f.Mode().IsRegular() && !f.Mode().IsDir()) {
			return nil, errors.New("word: invalid ZIP entry")
		}
		seen[key] = true
		if f.Mode().IsDir() {
			continue
		}
		if f.UncompressedSize64 > uint64(l.EntryBytes) {
			return nil, &LimitError{"entry bytes", l.EntryBytes}
		}
		if f.UncompressedSize64 > left {
			return nil, &LimitError{"expanded bytes", l.ExpandedBytes}
		}
		left -= f.UncompressedSize64
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		b, e := io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
		closeErr := r.Close()
		if e != nil {
			return nil, e
		}
		if closeErr != nil {
			return nil, closeErr
		}
		if uint64(len(b)) != f.UncompressedSize64 {
			return nil, errors.New("word: ZIP size mismatch")
		}
		if (strings.HasSuffix(key, ".xml") || strings.HasSuffix(key, ".rels")) && !strings.HasPrefix(key, "customxml/") {
			depth := 0
			e = walkXML(b, func(tok xml.Token, _, _ int) error {
				switch v := tok.(type) {
				case xml.StartElement:
					depth++
					nodes++
					if depth > l.Depth {
						return &LimitError{"depth", l.Depth}
					}
					if len(v.Attr) > l.Attributes {
						return &LimitError{"attributes", l.Attributes}
					}
					if v.Name.Local == "Relationship" && strings.HasSuffix(key, ".rels") {
						rels++
						if rels > l.Relationships {
							return &LimitError{"relationships", l.Relationships}
						}
					}
				case xml.CharData:
					if depth > 0 {
						nodes++
					}
				case xml.EndElement:
					depth--
				}
				if nodes > l.Nodes {
					return &LimitError{"nodes", l.Nodes}
				}
				return nil
			})
			if e != nil {
				return nil, e
			}
		}
		parts[n] = b
	}
	if e := l.checkMedia(parts); e != nil {
		return nil, e
	}
	return parts, nil
}
func (l PackageLimits) checkMedia(parts map[string][]byte) error {
	pixels := 0
	media := map[string]bool{}
	for name, b := range parts {
		key := strings.ToLower(name)
		if strings.HasPrefix(key, "word/media/") || strings.HasPrefix(key, "pictures/") {
			if !media[string(b)] {
				media[string(b)] = true
				if e := l.checkImage(b, &pixels); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
func walkXML(b []byte, visit func(xml.Token, int, int) error) error {
	bom := 0
	if bytes.HasPrefix(b, []byte{0xef, 0xbb, 0xbf}) {
		bom = 3
	}
	dec := xml.NewDecoder(bytes.NewReader(b[bom:]))
	depth, nodes, roots := 0, 0, 0
	for {
		start := int(dec.InputOffset())
		tok, e := dec.Token()
		if e == io.EOF {
			if roots != 1 || depth != 0 {
				return errors.New("word: invalid XML root")
			}
			return nil
		}
		if e != nil {
			return e
		}
		switch v := tok.(type) {
		case xml.ProcInst:
			if v.Target != "xml" || start != 0 {
				return errors.New("word: XML processing instruction")
			}
		case xml.Directive:
			return errors.New("word: XML directives disabled")
		case xml.StartElement:
			if depth == 0 {
				roots++
			}
			depth++
			nodes++
			if depth > 128 {
				return &LimitError{"depth", 128}
			}
			if len(v.Attr) > 256 {
				return &LimitError{"attributes", 256}
			}
			if nodes > 4000000 {
				return &LimitError{"nodes", 4000000}
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(v)) != 0 {
				return errors.New("word: text outside XML root")
			}
		}
		if e = visit(tok, start+bom, int(dec.InputOffset())+bom); e != nil {
			return e
		}
	}
}

// OpenTemplate loads DOCX bytes without extracting files or following links.
func OpenTemplate(data []byte) (*Template, error) {
	return PackageLimits{}.OpenTemplate(data)
}

// OpenTemplate loads an editable package with these budgets.
func (l PackageLimits) OpenTemplate(data []byte) (*Template, error) {
	return l.openPackage(data, true)
}
func (l PackageLimits) openPackage(data []byte, repair bool) (*Template, error) {
	parts, e := l.unpack(data)
	if e != nil {
		return nil, e
	}
	t := &Template{limits: l.effective(), parts: parts, left: "${", right: "}"}
	var main string
	var defaultMain bool
	var headers, footers []string
	seen := map[string]bool{}
	e = walkXML(parts["[Content_Types].xml"], func(tok xml.Token, _, _ int) error {
		v, ok := tok.(xml.StartElement)
		if !ok || (v.Name.Local != "Override" && v.Name.Local != "Default") || v.Name.Space != "http://schemas.openxmlformats.org/package/2006/content-types" {
			return nil
		}
		var name, kind string
		for _, a := range v.Attr {
			switch a.Name.Local {
			case "PartName":
				name = strings.TrimPrefix(a.Value, "/")
			case "ContentType":
				kind = a.Value
			}
		}
		if v.Name.Local == "Default" {
			if kind == contentType+"document.main+xml" {
				for _, a := range v.Attr {
					if a.Name.Local == "Extension" && a.Value == "xml" {
						defaultMain = true
					}
				}
			}
			return nil
		}
		if seen[name] {
			return errors.New("word: duplicate override")
		}
		seen[name] = true
		switch kind {
		case contentType + "document.main+xml", contentType + "template.main+xml", "application/vnd.ms-word.document.macroEnabled.main+xml", "application/vnd.ms-word.template.macroEnabledTemplate.main+xml":
			if main != "" {
				return errors.New("word: ambiguous document")
			}
			main = name
		case contentType + "header+xml":
			headers = append(headers, name)
		case contentType + "footer+xml":
			footers = append(footers, name)
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if main == "" && defaultMain && !seen["word/document.xml"] && parts["word/document.xml"] != nil {
		main = "word/document.xml"
	}
	if main == "" {
		return nil, errors.New("word: missing main part")
	}
	sort.Strings(headers)
	sort.Strings(footers)
	t.stories = append(append([]string{main}, headers...), footers...)
	for _, n := range t.stories {
		if repair {
			parts[n], e = repairMacros(parts[n])
			if e != nil {
				return nil, e
			}
		}
		if _, e = spans(parts[n]); e != nil {
			return nil, e
		}
	}
	return t, nil
}

// Delimiters changes the literal macro boundaries, e.g. t.Delimiters("[[", "]]").
func (t *Template) Delimiters(left, right string) error {
	if left == "" || right == "" || !utf8.ValidString(left+right) {
		return errors.New("word: invalid delimiters")
	}
	t.left, t.right = left, right
	return nil
}

type span struct {
	start, end, group int
	text, prefix      string
}

func spans(data []byte) ([]span, error) {
	var result []span
	group := 0
	inside := false
	prefix := ""
	e := walkXML(data, func(tok xml.Token, start, end int) error {
		switch v := tok.(type) {
		case xml.StartElement:
			if inside {
				return errors.New("word: nested text element")
			}
			if v.Name.Space == wordNS {
				switch v.Name.Local {
				case "p", "br", "tab", "cr":
					group++
				case "t":
					inside = true
					prefix = ""
					raw := data[start:end]
					if len(raw) > 2 && raw[2] != ' ' && raw[2] != '>' && raw[2] != '/' && raw[2] != '\n' && raw[2] != '\t' && raw[2] != '\r' {
						if i := bytes.IndexByte(raw, ':'); i > 0 {
							prefix = string(raw[1 : i+1])
						}
					}
				}
			}
		case xml.EndElement:
			if v.Name.Space == wordNS && v.Name.Local == "t" {
				inside = false
			}
		case xml.CharData:
			if inside {
				result = append(result, span{start, end, group, string(v), prefix})
			}
		}
		return nil
	})
	return result, e
}

type patch struct {
	start, end int
	value      string
}

func apply(data []byte, edits []patch) ([]byte, error) {
	return applyLimit(data, edits, max(32<<20, len(data)))
}
func applyLimit(data []byte, edits []patch, limit int) ([]byte, error) {
	if len(edits) == 0 {
		return data, nil
	}
	var b bytes.Buffer
	pos := 0
	for _, p := range edits {
		if p.start < pos || p.end < p.start || p.end > len(data) {
			return nil, errors.New("word: overlapping edits")
		}
		if p.start-pos > limit-b.Len() || len(p.value) > limit-b.Len()-(p.start-pos) {
			return nil, ErrLimit
		}
		b.Write(data[pos:p.start])
		b.WriteString(p.value)
		pos = p.end
	}
	if len(data)-pos > limit-b.Len() {
		return nil, ErrLimit
	}
	b.Write(data[pos:])
	return b.Bytes(), nil
}
func (t *Template) scan(data []byte, picture bool, visit func(string) (string, bool)) ([]byte, error) {
	nodes, e := spans(data)
	if e != nil {
		return nil, e
	}
	return t.scanNodes(data, nodes, picture, visit)
}
func (t *Template) scanNodes(data []byte, nodes []span, picture bool, visit func(string) (string, bool)) ([]byte, error) {
	var edits []patch
	total := 0
	for len(nodes) > 0 {
		n := 1
		if t.left == "${" && t.right == "}" {
			for n < len(nodes) && nodes[n].group == nodes[0].group {
				n++
			}
		}
		group := nodes[:n]
		nodes = nodes[n:]
		var joined strings.Builder
		for _, s := range group {
			joined.WriteString(s.text)
		}
		text := joined.String()
		at, k, base := 0, 0, 0
		var m markup
		changed := false
		flush := func(end int) error {
			if changed {
				m.literal(group[k].text[end:])
				if m.err != nil {
					return m.err
				}
				total += m.Len()
				if total > t.limits.EntryBytes {
					return ErrLimit
				}
				edits = append(edits, patch{group[k].start, group[k].end, m.String()})
				m = markup{}
				changed = false
			}
			return nil
		}
		cursor := 0
		for at < len(text) {
			a := strings.Index(text[at:], t.left)
			if a < 0 {
				break
			}
			a += at
			inner := a + len(t.left)
			b := strings.Index(text[inner:], t.right)
			if b < 0 {
				break
			}
			b += inner
			at = b + len(t.right)
			name := text[inner:b]
			if strings.ContainsAny(name, "\r\n") || strings.ContainsAny(t.left+t.right, "<>") {
				continue
			}
			val, ok := visit(name)
			if !ok {
				continue
			}
			for base+len(group[k].text) <= a {
				if e := flush(cursor); e != nil {
					return nil, e
				}
				base += len(group[k].text)
				k++
				cursor = 0
			}
			changed = true
			m.literal(group[k].text[cursor : a-base])
			prefix := group[k].prefix
			if len(val) > t.limits.EntryBytes {
				return nil, ErrLimit
			}
			if picture {
				m.format(`</%st>%s<%st xml:space="preserve">`, prefix, val, prefix)
				if m.err != nil || m.Len() > t.limits.EntryBytes {
					return nil, ErrLimit
				}
			} else {
				first := true
				for line := range strings.SplitSeq(strings.ReplaceAll(strings.ReplaceAll(val, "\r\n", "\n"), "\r", "\n"), "\n") {
					if !first {
						m.format(`</%st><%sbr/><%st xml:space="preserve">`, prefix, prefix, prefix)
					}
					first = false
					m.literal(line)
					if m.err != nil {
						return nil, m.err
					}
					if m.Len() > t.limits.EntryBytes {
						return nil, ErrLimit
					}
				}
			}
			for base+len(group[k].text) < at {
				if e := flush(len(group[k].text)); e != nil {
					return nil, e
				}
				base += len(group[k].text)
				k++
				changed = true
			}
			cursor = at - base
		}
		if e := flush(cursor); e != nil {
			return nil, e
		}
	}
	return applyLimit(data, edits, t.limits.EntryBytes)
}

// Variables returns TemplateProcessor counts in first-use order.
func (t *Template) Variables() ([]Variable, error) {
	var out []Variable
	index := map[string]int{}
	for _, n := range t.stories {
		record := func(name string) (string, bool) {
			i, ok := index[name]
			if !ok {
				i = len(out)
				index[name] = i
				out = append(out, Variable{Name: name})
			}
			out[i].Count++
			return "", false
		}
		if t.left != "${" || t.right != "}" {
			if strings.ContainsAny(t.left+t.right, "<>") {
				continue
			}
			text := string(t.parts[n])
			for len(text) > 0 {
				_, rest, ok := strings.Cut(text, t.left)
				if !ok {
					break
				}
				key, tail, ok := strings.Cut(rest, t.right)
				if !ok {
					break
				}
				text = tail
				if !strings.ContainsAny(key, "\n\r") {
					record(key)
				}
				if len(out) > 1000000 {
					return nil, ErrLimit
				}
			}
			continue
		}
		_, e := t.scan(t.parts[n], false, record)
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}

// SetValue replaces literal names per story. A limit of -1 replaces all matches.
func (t *Template) SetValue(name, value string, limit int) error {
	if strings.HasPrefix(name, t.left) && strings.HasSuffix(name, t.right) && len(name) >= len(t.left)+len(t.right) {
		name = name[len(t.left) : len(name)-len(t.right)]
	}
	if limit < -1 {
		return fmt.Errorf("word: invalid limit %d", limit)
	}
	if limit > 0 {
		var err error
		value, err = finiteValue(t.limits.EntryBytes, value, t.left+name+t.right)
		if err != nil {
			return err
		}
	}
	next := map[string][]byte{}
	left := maxOutput
	for n, b := range t.parts {
		left -= len(b)
		next[n] = b
	}
	for _, n := range t.stories {
		count := 0
		b, e := t.scan(t.parts[n], false, func(key string) (string, bool) {
			if key != name || limit >= 0 && count >= limit {
				return "", false
			}
			count++
			return value, true
		})
		if e != nil {
			return e
		}
		left += len(t.parts[n]) - len(b)
		if left < 0 {
			return ErrLimit
		}
		next[n] = b
	}
	t.parts = next
	return nil
}

// Save returns the edited ZIP as a new byte slice.
func (t *Template) Save() ([]byte, error) {
	data, e := pack(t.parts)
	if e == nil && len(data) > t.limits.OutputBytes {
		return nil, &LimitError{"output bytes", t.limits.OutputBytes}
	}
	return data, e
}

// SetValues applies replacements atomically in one pass. The last duplicate name wins.
func (t *Template) SetValues(values [][2]string) error {
	pairs := make(map[string]string, len(values))
	for _, pair := range values {
		name := pair[0]
		if strings.HasPrefix(name, t.left) && strings.HasSuffix(name, t.right) && len(name) >= len(t.left)+len(t.right) {
			name = name[len(t.left) : len(name)-len(t.right)]
		}
		pairs[name] = pair[1]
	}
	next := map[string][]byte{}
	left := maxOutput
	for n, b := range t.parts {
		left -= len(b)
		next[n] = b
	}
	for _, n := range t.stories {
		b, e := t.scan(t.parts[n], false, func(key string) (string, bool) { v, ok := pairs[key]; return v, ok })
		if e != nil {
			return e
		}
		left += len(t.parts[n]) - len(b)
		if left < 0 {
			return ErrLimit
		}
		next[n] = b
	}
	t.parts = next
	return nil
}

// SetParallel substitutes names in one pass. Missing values become empty strings.
func (t *Template) SetParallel(names, values []string) error {
	if len(names) > 1000000 {
		return ErrLimit
	}
	pairs := make([][2]string, len(names))
	for i, k := range names {
		pairs[i][0] = k
		if i < len(values) {
			pairs[i][1] = values[i]
		}
	}
	return t.SetValues(pairs)
}

// SetCommon applies the same literal value to every name.
func (t *Template) SetCommon(names []string, value string) error {
	if len(names) > 1000000 {
		return ErrLimit
	}
	pairs := make([][2]string, len(names))
	for i, k := range names {
		pairs[i] = [2]string{k, value}
	}
	return t.SetValues(pairs)
}
