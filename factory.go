package word

import (
	"bytes"
	"errors"
	"io"
	"os"
	"unicode/utf8"
)

// Format selects a reader or writer. An empty value selects Word2007.
type Format string

const (
	Word2007 Format = "Word2007"
	ODText   Format = "ODText"
	HTML     Format = "HTML"
	RTF      Format = "RTF"
	MsDoc    Format = "MsDoc"
)

// ErrFormat indicates an unsupported reader or writer.
var ErrFormat = errors.New("word: unknown or unavailable format")

// Read loads a document from a bounded stream.
func (f Format) Read(src io.Reader) (*Document, error) {
	return (PackageLimits{}).Read(f, src)
}

// Read applies caller-selected input budgets to a document stream.
func (l PackageLimits) Read(f Format, src io.Reader) (*Document, error) {
	l = l.effective()
	switch f {
	case "", Word2007, ODText, HTML, RTF, MsDoc:
	default:
		return nil, ErrFormat
	}
	if src == nil {
		return nil, errors.New("word: missing input")
	}
	data, err := io.ReadAll(io.LimitReader(src, int64(l.InputBytes)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > l.InputBytes {
		return nil, &LimitError{"input bytes", l.InputBytes}
	}
	switch f {
	case ODText:
		return l.ReadODT(data)
	case RTF:
		return l.ReadRTF(data)
	case HTML:
		if !utf8.Valid(data) {
			return nil, errors.New("word: invalid HTML encoding")
		}
		return (HTMLImport{}).ReadWithLimits(string(data), l)
	case MsDoc:
		return ReadDOC(data)
	default:
		return l.ReadDOCX(data)
	}
}

// Open loads an application-selected file.
func (f Format) Open(path string) (*Document, error) {
	file, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer file.Close()
	return f.Read(file)
}

// Writer serializes the supplied document. Disk caching stages the completed file before delivery.
type Writer struct {
	Limits         PackageLimits
	HTML           HTMLOptions
	Format         Format
	UseDiskCaching bool
	Directory      string
}

// Write serializes d into dst, returning delivery errors.
func (w Writer) Write(dst io.Writer, d *Document) error {
	if d == nil || dst == nil {
		return errors.New("word: missing document or destination")
	}
	if err := d.Validate(); err != nil {
		return err
	}
	var data []byte
	var e error
	switch w.Format {
	case "", Word2007:
		data, e = d.DOCX()
	case ODText:
		data, e = d.ODT()
	case RTF, HTML:
		var text string
		if w.Format == RTF {
			text, e = d.RTF()
		} else {
			text, e = d.HTMLWith(w.HTML)
		}
		data = []byte(text)
	default:
		return ErrFormat
	}
	if e != nil {
		return e
	}
	if n := w.Limits.effective().OutputBytes; len(data) > n {
		return &LimitError{"output bytes", n}
	}
	if !w.UseDiskCaching {
		_, e = io.Copy(dst, bytes.NewReader(data))
		return e
	}
	file, e := os.CreateTemp(w.Directory, "word-*")
	if e != nil {
		return e
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if _, e = file.Write(data); e != nil {
		return e
	}
	data = nil
	if _, e = file.Seek(0, io.SeekStart); e != nil {
		return e
	}
	_, e = io.Copy(dst, file)
	return e
}

// Save writes a complete document to an application-selected file.
func (w Writer) Save(path string, d *Document) error {
	var b bytes.Buffer
	if e := w.Write(&b, d); e != nil {
		return e
	}
	return os.WriteFile(path, b.Bytes(), 0600)
}

// Validate checks field instructions, drawing types and paragraph heights before format selection.
func (d *Document) Validate() error {
	for _, s := range d.Sections {
		if s == nil {
			return errors.New("word: nil section")
		}
		for _, p := range s.Paragraphs {
			if p == nil {
				return errors.New("word: nil paragraph")
			}
			if h := p.Format.LineHeight; h != nil && *h <= 0 {
				return errors.New("word: invalid line height")
			}
			if p.Instruction != nil {
				if _, e := p.Instruction.code(); e != nil {
					return e
				}
			}
			if p.Shape != nil {
				switch p.Shape.Kind {
				case "rect", "oval", "curve", "line", "arc", "polyline":
				default:
					return errors.New("word: invalid shape")
				}
			}
		}
	}
	return nil
}
