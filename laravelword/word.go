// Package laravelword provides Word downloads and storage for Laravel for Go.
package laravelword

import (
	"context"
	"errors"
	"github.com/bowerbird-si/laravel-go-word"
	"go.laravel.com/config"
	"go.laravel.com/storage"
	"go.laravel.com/web"
	"io"
	"strings"
)

// Config selects the document writer. The zero value uses Word2007.
type Config struct{ Format string }

// FromEnv reads WORD_FORMAT from Laravel configuration.
func FromEnv(env *config.Env) Config { return Config{Format: env.String("WORD_FORMAT", "Word2007")} }
func (c Config) render(d *word.Document) (b []byte, ext, mime string, err error) {
	if d == nil {
		return nil, "", "", errors.New("word: missing document")
	}
	switch c.Format {
	case "", "Word2007":
		b, err = d.DOCX()
		ext, mime = ".docx", "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case "ODText":
		b, err = d.ODT()
		ext, mime = ".odt", "application/vnd.oasis.opendocument.text"
	case "HTML":
		var s string
		s, err = d.HTML()
		b = []byte(s)
		ext, mime = ".html", "text/html; charset=utf-8"
	case "RTF":
		var s string
		s, err = d.RTF()
		b = []byte(s)
		ext, mime = ".rtf", "application/rtf"
	default:
		err = errors.New("word: unknown writer")
	}
	return
}

// Download builds a Laravel response from a document and a filename stem.
func (c Config) Download(d *word.Document, stem string) (*web.Response, error) {
	if len(stem) == 0 || len(stem) > 150 || strings.IndexFunc(stem, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) >= 0 {
		return nil, errors.New("word: use letters, digits, hyphens or underscores for the filename stem")
	}
	b, ext, mime, e := c.render(d)
	if e != nil {
		return nil, e
	}
	return web.StreamDownload(stem+ext, func(w io.Writer) error {
		n, e := w.Write(b)
		if e == nil && n != len(b) {
			return io.ErrShortWrite
		}
		return e
	}).WithHeader("Content-Type", mime).WithHeader("Cache-Control", "private, must-revalidate").WithHeader("Content-Transfer-Encoding", "binary"), nil
}

// Store renders the document before writing to a Laravel disk at a caller-selected path.
func (c Config) Store(ctx context.Context, disk *storage.Disk, path string, d *word.Document) error {
	if disk == nil {
		return errors.New("word: missing disk")
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	b, _, _, e := c.render(d)
	if e != nil {
		return e
	}
	return disk.Put(ctx, path, b)
}
