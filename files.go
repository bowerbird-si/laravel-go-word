package word

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// OpenTemplateFile reads a DOCX from an application-selected path.
func OpenTemplateFile(path string) (*Template, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, (32<<20)+1))
	if e != nil {
		return nil, e
	}
	return OpenTemplate(b)
}

// SaveAs writes a private file alongside the destination, then renames it into place.
func (t *Template) SaveAs(path string) error {
	data, e := t.Save()
	if e != nil {
		return e
	}
	return savePrivate(path, data)
}
func savePrivate(path string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".word-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(name, path)
}

// Parts returns package member names in lexical order.
func (t *Template) Parts() []string {
	names := make([]string, 0, len(t.parts))
	for n := range t.parts {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Part returns a private copy. No paths or links are followed.
func (t *Template) Part(name string) ([]byte, bool) {
	v, ok := t.parts[name]
	return bytes.Clone(v), ok
}

// ReplacePart replaces a trusted package member and reloads the package before committing.
func (t *Template) ReplacePart(name string, data []byte) error {
	if _, ok := t.parts[name]; !ok {
		return errors.New("word: missing part")
	}
	if len(data) > t.limits.EntryBytes {
		return &LimitError{"entry bytes", t.limits.EntryBytes}
	}
	parts := make(map[string][]byte, len(t.parts))
	for n, b := range t.parts {
		parts[n] = b
	}
	parts[name] = data
	b, e := pack(parts)
	if e != nil {
		return e
	}
	updated, e := t.limits.openPackage(b, false)
	if e != nil {
		return e
	}
	t.parts, t.stories = updated.parts, updated.stories
	return nil
}

// WithTemporaryFile supplies a private DOCX path for the callback's lifetime.
func (t *Template) WithTemporaryFile(dir string, use func(string) error) error {
	if use == nil {
		return errors.New("word: missing file callback")
	}
	data, e := t.Save()
	if e != nil {
		return e
	}
	file, e := os.CreateTemp(dir, "word-*.docx")
	if e != nil {
		return e
	}
	name := file.Name()
	defer os.Remove(name)
	_, e = file.Write(data)
	closed := file.Close()
	if e != nil {
		return e
	}
	if closed != nil {
		return closed
	}
	return use(name)
}

// RejectActiveContent rejects declared external relationships, macros, controls
// and embedded packages. This check is not a general document sanitizer.
func (t *Template) RejectActiveContent() error {
	reject := errors.New("word: disallowed template content")
	for n, b := range t.parts {
		key := strings.ToLower(n)
		if strings.Contains(key, "vbaproject") || strings.Contains(key, "/activex/") || strings.Contains(key, "/embeddings/") {
			return reject
		}
		if slices.Contains(t.stories, n) || strings.HasPrefix(key, "word/") && strings.HasSuffix(key, ".xml") {
			var instruction strings.Builder
			inCode := false
			e := walkXML(b, func(tok xml.Token, _, _ int) error {
				switch v := tok.(type) {
				case xml.StartElement:
					if v.Name.Space == wordNS || v.Name.Space == "http://purl.oclc.org/ooxml/wordprocessingml/main" {
						switch v.Name.Local {
						case "altChunk":
							return reject
						case "fldSimple":
							for _, a := range v.Attr {
								if a.Name.Local == "instr" && restrictedField(a.Value) {
									return reject
								}
							}
						case "instrText":
							inCode = true
						case "fldChar", "p":
							if restrictedField(instruction.String()) {
								return reject
							}
							instruction.Reset()
						}
					}
				case xml.EndElement:
					inCode = false
				case xml.CharData:
					if inCode {
						instruction.Write(v)
					}
				}
				return nil
			})
			if e != nil {
				return e
			}
			if restrictedField(instruction.String()) {
				return reject
			}
		}
		if key != "[content_types].xml" && !strings.HasSuffix(key, ".rels") {
			continue
		}
		e := walkXML(b, func(tok xml.Token, _, _ int) error {
			if v, ok := tok.(xml.StartElement); ok {
				for _, a := range v.Attr {
					value := strings.ToLower(a.Value)
					switch a.Name.Local {
					case "TargetMode":
						if value != "internal" {
							return reject
						}
					case "Type", "ContentType":
						for _, marker := range []string{"vbaproject", "macroenabled", "activex", "oleobject", "/relationships/package", "/relationships/control"} {
							if strings.Contains(value, marker) {
								return reject
							}
						}
					}
				}
			}
			return nil
		})
		if e != nil {
			return e
		}
	}
	return nil
}

func restrictedField(code string) bool {
	words := strings.FieldsFunc(code, func(c rune) bool { return c == 34 || c == 92 || unicode.IsSpace(c) })
	if len(words) > 0 {
		switch strings.ToUpper(words[0]) {
		case "LINK", "IMPORT", "DATABASE", "DDE", "DDEAUTO", "INCLUDE", "INCLUDETEXT", "INCLUDEPICTURE":
			return true
		}
	}
	return false
}
