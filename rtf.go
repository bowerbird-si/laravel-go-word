package word

import (
	"errors"
	"golang.org/x/text/encoding/charmap"
	"strconv"
	"strings"
	"unicode/utf16"
)

func (m *markup) rtfText(s string) {
	for _, c := range s {
		if m.err != nil {
			return
		}
		switch c {
		case '{', '}', '\\':
			m.add("\\" + string(c))
		case '\n':
			m.add(`\line `)
		case '\t':
			m.add(`\tab `)
		default:
			if c >= 32 && c <= 126 {
				m.add(string(c))
			} else {
				for _, u := range utf16.Encode([]rune{c}) {
					m.format(`\u%d?`, int16(u))
				}
			}
		}
	}
}

// RTF returns an ASCII RTF document with signed UTF-16 escapes.
func (d *Document) RTF() (string, error) {
	var m markup
	m.add(`{\rtf1\ansi\ansicpg1252\uc1{\fonttbl{\f0 Arial;}}{\colortbl;}\deflang1036`)
	for i, s := range d.Sections {
		if s == nil {
			return "", errors.New("word: nil section")
		}
		if i > 0 {
			m.add(`\sect`)
		}
		p := s.Page
		m.format(`\sectd\pgwsxn%d\pghsxn%d\margtsxn%d\margrsxn%d\margbsxn%d\marglsxn%d\headery720\footery720\guttersxn0`, p.Width, p.Height, p.Margins[0], p.Margins[1], p.Margins[2], p.Margins[3])
		for _, para := range s.Paragraphs {
			if para == nil {
				return "", errors.New("word: nil paragraph")
			}
			m.add(`\pard\nowidctlpar`)
			if len(para.Runs) > 1 {
				m.add("{")
			}
			for _, r := range para.Runs {
				m.add(`{\cf0\f0`)
				f := r.Font
				if f.Size > 0 && f.Size <= 819 {
					m.format(`\fs%d`, int(f.Size*2))
				}
				if f.Bold != nil && *f.Bold {
					m.add(`\b`)
				}
				if f.Italic != nil && *f.Italic {
					m.add(`\i`)
				}
				if f.Strike != nil && *f.Strike {
					m.add(`\strike`)
				}
				if f.Underline != "" {
					m.add(`\ul`)
				}
				m.add(" ")
				m.rtfText(r.Text)
				m.add("}")
			}
			if len(para.Runs) > 1 {
				m.add("}")
			}
			m.add(`\par`)
		}
	}
	m.add("}")
	if m.err != nil {
		return "", m.err
	}
	return m.String(), nil
}

type rtfState struct {
	font Font
	skip bool
	uc   int
	page *charmap.Charmap
}

func codepage(n int) *charmap.Charmap {
	switch n {
	case 1250:
		return charmap.Windows1250
	case 1251:
		return charmap.Windows1251
	case 1252:
		return charmap.Windows1252
	case 1253:
		return charmap.Windows1253
	case 1254:
		return charmap.Windows1254
	case 1255:
		return charmap.Windows1255
	case 1256:
		return charmap.Windows1256
	case 1257:
		return charmap.Windows1257
	case 1258:
		return charmap.Windows1258
	}
	return nil
}

// ReadRTF imports scoped RTF text and formatting, including Unicode fallback counts.
func ReadRTF(data []byte) (*Document, error) {
	bad := errors.New("word: invalid RTF")
	if len(data) > 32<<20 || !bytesPrefix(data, `{\rtf1`) {
		return nil, bad
	}
	d := new(Document)
	s := d.Section()
	p := s.Paragraph()
	st := rtfState{uc: 1, page: charmap.Windows1252}
	var stack []rtfState
	var buf strings.Builder
	skip := 0
	var high rune
	budget := 1000000
	flush := func() {
		if high != 0 {
			buf.WriteRune('�')
			high = 0
		}
		if buf.Len() != 0 {
			p.Push(buf.String(), st.font)
			budget--
			buf.Reset()
		}
	}
	emit := func(c rune) {
		if st.skip {
			return
		}
		if skip > 0 {
			skip--
			return
		}
		if high != 0 {
			if c >= 0xdc00 && c <= 0xdfff {
				buf.WriteRune(utf16.DecodeRune(high, c))
				high = 0
				return
			}
			buf.WriteRune('�')
			high = 0
		}
		if c >= 0xd800 && c <= 0xdbff {
			high = c
		} else {
			buf.WriteRune(c)
		}
	}
	for i := 0; i < len(data); {
		if budget <= 0 {
			return nil, ErrLimit
		}
		c := data[i]
		i++
		if i > 1 && len(stack) == 0 {
			if c == '\r' || c == '\n' || c == ' ' {
				continue
			}
			return nil, bad
		}
		switch c {
		case '{':
			if len(stack) >= 128 {
				return nil, bad
			}
			flush()
			skip = 0
			stack = append(stack, st)
		case '}':
			if len(stack) == 0 {
				return nil, bad
			}
			flush()
			skip = 0
			st = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		case '\r', '\n':
		case '\\':
			if i >= len(data) {
				return nil, bad
			}
			c = data[i]
			i++
			switch c {
			case '\\', '{', '}':
				emit(rune(c))
				continue
			case '*':
				st.skip = true
				continue
			case '~':
				emit(160)
				continue
			case '\'':
				if i+2 > len(data) {
					return nil, bad
				}
				v, e := strconv.ParseUint(string(data[i:i+2]), 16, 8)
				if e != nil {
					return nil, bad
				}
				i += 2
				emit(st.page.DecodeByte(byte(v)))
				continue
			}
			if !letter(c) {
				continue
			}
			start := i - 1
			for i < len(data) && letter(data[i]) {
				i++
			}
			if i-start > 32 {
				return nil, bad
			}
			word := string(data[start:i])
			start = i
			if i < len(data) && data[i] == '-' {
				i++
			}
			for i < len(data) && data[i] >= '0' && data[i] <= '9' {
				i++
			}
			if i-start > 11 {
				return nil, bad
			}
			n := 1
			has := start != i
			if has {
				v, e := strconv.ParseInt(string(data[start:i]), 10, 32)
				if e != nil {
					return nil, bad
				}
				n = int(v)
			}
			if i < len(data) && data[i] == ' ' {
				i++
			}
			if word == "bin" {
				if !has || n < 0 || n > len(data)-i {
					return nil, bad
				}
				i += n
				continue
			}
			if st.skip {
				continue
			}
			switch word {
			case "fonttbl", "colortbl", "stylesheet", "info", "pict", "object", "fldinst", "generator", "header", "footer", "listtable", "listoverridetable", "datastore", "xmlnstbl":
				flush()
				st.skip = true
			case "ansicpg":
				st.page = codepage(n)
				if st.page == nil {
					return nil, errors.New("word: unsupported RTF code page")
				}
			case "uc":
				if !has || n < 0 || n > 32767 {
					return nil, bad
				}
				st.uc = n
			case "u":
				if !has || n < -32768 || n > 65535 {
					return nil, bad
				}
				skip = 0
				emit(rune(uint16(n)))
				skip = st.uc
			case "line":
				emit('\n')
			case "tab", "cell":
				emit('\t')
			case "par", "row":
				flush()
				p = s.Paragraph()
				budget--
			case "sect":
				flush()
				s = d.Section()
				p = s.Paragraph()
				budget--
			case "plain", "b", "i", "strike", "ul", "ulnone", "fs":
				flush()
				on := n != 0
				switch word {
				case "plain":
					st.font = Font{}
				case "b":
					st.font.Bold = &on
				case "i":
					st.font.Italic = &on
				case "strike":
					st.font.Strike = &on
				case "fs":
					st.font.Size = float64(n) / 2
				case "ul", "ulnone":
					st.font.Underline = ""
					if on && word == "ul" {
						st.font.Underline = "single"
					}
				}
			}
		default:
			emit(st.page.DecodeByte(c))
		}
	}
	if len(stack) != 0 {
		return nil, bad
	}
	return d, nil
}
func letter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func bytesPrefix(data []byte, s string) bool {
	return len(data) >= len(s) && string(data[:len(s)]) == s
}
