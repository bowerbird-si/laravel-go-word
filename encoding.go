package word

import (
	"encoding/xml"
	"errors"
	"strings"
)

// TextEncoding controls interpretation at the point of insertion.
type TextEncoding uint8

const (
	// LiteralText escapes ordinary text at serialization time.
	LiteralText TextEncoding = iota
	// PreEscapedXML accepts XML character references from trusted application text.
	PreEscapedXML
)

func (mode TextEncoding) decode(text string) (string, error) {
	if mode == LiteralText {
		return text, nil
	}
	if mode != PreEscapedXML || strings.Contains(text, "<") {
		return "", errors.New("word: expected escaped XML text")
	}
	if len(text) > 32<<20 {
		return "", ErrLimit
	}
	var out strings.Builder
	e := walkXML([]byte("<text>"+text+"</text>"), func(tok xml.Token, _, _ int) error {
		if b, ok := tok.(xml.CharData); ok {
			out.Write(b)
		}
		return nil
	})
	return out.String(), e
}

// PushEncoded appends literal or pre-escaped text. It never accepts XML elements.
func (p *Paragraph) PushEncoded(value string, font Font, mode TextEncoding) error {
	text, e := mode.decode(value)
	if e != nil {
		return e
	}
	p.Push(text, font)
	return nil
}

// SetEncodedValue controls escaping per substitution. Use LiteralText for user input.
func (t *Template) SetEncodedValue(name, value string, limit int, mode TextEncoding) error {
	text, e := mode.decode(value)
	if e != nil {
		return e
	}
	return t.SetValue(name, text, limit)
}
