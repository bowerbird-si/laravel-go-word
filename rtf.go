package word

import (
	"errors"
	"golang.org/x/text/encoding/charmap"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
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
			m.add(`{\line}`)
		case '\t':
			m.add(`{\tab}`)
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
	return (PackageLimits{}).ReadRTF(data)
}

// ReadRTF applies input and group-depth limits.
func (l PackageLimits) ReadRTF(data []byte) (*Document, error) {
	l = l.effective()
	bad := errors.New("word: invalid RTF")
	if len(data) > l.InputBytes {
		return nil, &LimitError{"input bytes", l.InputBytes}
	}
	if !bytesPrefix(data, `{\rtf1`) {
		if utf8.Valid(data) && !strings.ContainsAny(string(data), "{}\\\x00") {
			d := new(Document)
			if e := newBudget(l).charge(2, len(data)); e != nil {
				return nil, e
			}
			d.Section().Text(string(data))
			return d, nil
		}
		return nil, bad
	}
	d := new(Document)
	s := d.Section()
	p := s.Paragraph()
	st := rtfState{uc: 1, page: charmap.Windows1252}
	var stack []rtfState
	var row *rtfRow
	var story *rtfStory
	var buf strings.Builder
	skip := 0
	var high rune
	budget := newBudget(l)
	if e := budget.charge(1, 0); e != nil {
		return nil, e
	}
	var limitErr error
	flush := func() {
		if high != 0 {
			buf.WriteRune('�')
			high = 0
		}
		if buf.Len() != 0 {
			if limitErr == nil {
				limitErr = budget.charge(1, buf.Len())
			}
			if limitErr != nil {
				return
			}
			p.Push(cleanText(buf.String()), st.font)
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
		if limitErr != nil {
			return nil, limitErr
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
			if len(stack) >= l.Depth {
				return nil, &LimitError{"depth", l.Depth}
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
			if story != nil && story.depth == len(stack) {
				if row != nil {
					return nil, bad
				}
				var e error
				p, e = story.end(s)
				if e != nil {
					return nil, e
				}
				story = nil
			}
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
			case '_':
				emit(0x2011)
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
			if word == "shptxt" {
				st.skip = false
			}
			if st.skip {
				continue
			}
			switch word {
			case "rquote", "lquote", "ldblquote", "rdblquote", "emdash", "endash", "bullet":
				emit(map[string]rune{"rquote": '’', "lquote": '‘', "ldblquote": '“', "rdblquote": '”', "emdash": '—', "endash": '–', "bullet": '•'}[word])
			case "fonttbl", "colortbl", "stylesheet", "info", "pict", "object", "fldinst", "generator", "listtable", "listoverridetable", "datastore", "xmlnstbl":
				flush()
				st.skip = true
			case "header", "footer", "headerf", "footerf", "headerl", "footerl", "footnote":
				if story != nil || row != nil {
					return nil, bad
				}
				flush()
				story = &rtfStory{word, len(stack), len(s.Paragraphs)}
				p = s.Paragraph()
				if e := budget.charge(1, 0); e != nil {
					return nil, e
				}
			case "trowd":
				flush()
				if row != nil {
					return nil, bad
				}
				if len(p.Runs) > 0 {
					p = s.Paragraph()
				}
				row = &rtfRow{start: len(s.Paragraphs) - 1}
				if e := budget.charge(1, 0); e != nil {
					return nil, e
				}
			case "cellx":
				if row != nil {
					if n < 0 || len(row.widths) > 65535 {
						return nil, bad
					}
					right := uint32(n)
					row.widths = append(row.widths, max(right, row.right)-row.right)
					row.right = right
					if e := budget.charge(1, 0); e != nil {
						return nil, e
					}
				}
			case "cell":
				flush()
				if row == nil {
					emit('\t')
				} else {
					var e error
					p, e = row.cell(s)
					if e != nil {
						return nil, e
					}
					if e := budget.charge(1, 0); e != nil {
						return nil, e
					}
				}
			case "row":
				flush()
				if row == nil {
					p = s.Paragraph()
				} else {
					var e error
					p, e = row.finish(s)
					if e != nil {
						return nil, e
					}
					row = nil
				}
				if e := budget.charge(1, 0); e != nil {
					return nil, e
				}
			case "qc":
				p.Format.Alignment = "center"
			case "sa":
				p.Format.After = new(int32(n))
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
			case "tab":
				emit('\t')
			case "par":
				flush()
				p = s.Paragraph()
				if e := budget.charge(1, 0); e != nil {
					return nil, e
				}
			case "sect":
				if row != nil || story != nil {
					return nil, bad
				}
				flush()
				s = d.Section()
				p = s.Paragraph()
				if e := budget.charge(1, 0); e != nil {
					return nil, e
				}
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
	if limitErr != nil {
		return nil, limitErr
	}
	if len(stack) != 0 || row != nil || story != nil {
		return nil, bad
	}
	return d, nil
}
func letter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func bytesPrefix(data []byte, s string) bool {
	return len(data) >= len(s) && string(data[:len(s)]) == s
}
