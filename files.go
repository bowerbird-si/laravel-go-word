package word

import (
	"io"
	"os"
	"path/filepath"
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
