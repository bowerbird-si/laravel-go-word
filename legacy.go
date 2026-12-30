package word

import (
	"bytes"
	"encoding/binary"
	"errors"
	"github.com/richardlehane/mscfb"
	"golang.org/x/text/encoding/charmap"
	"io"
	"sort"
	"strings"
	"unicode/utf16"
)

var errBadDoc = errors.New("word: invalid Word 97 document")

type stream []byte

func (b stream) u16(i int) int { return int(binary.LittleEndian.Uint16(b[i:])) }
func (b stream) u32(i int) int { return int(binary.LittleEndian.Uint32(b[i:])) }
func (b stream) part(i, n int) (stream, error) {
	if i < 0 || n < 0 || i > len(b) || n > len(b)-i {
		return nil, errBadDoc
	}
	return b[i : i+n], nil
}

type emphasis struct{ start, end int }

func boldRanges(word, table stream) ([]emphasis, error) {
	bte, e := table.part(word.u32(250), word.u32(254))
	if e != nil || len(bte) == 0 {
		return nil, e
	}
	count := len(bte) / 8
	if len(bte)%8 != 4 || count > len(word)/512 {
		return nil, errBadDoc
	}
	var ranges []emphasis
	seen := map[int]bool{}
	for i := 0; i < count; i++ {
		page := bte.u32(4*(count+1+i)) & 0x3fffff
		if seen[page] {
			return nil, errBadDoc
		}
		seen[page] = true
		f, e := word.part(page*512, 512)
		if e != nil {
			return nil, e
		}
		n := int(f[511])
		if 5*n+4 > 511 {
			return nil, errBadDoc
		}
		for j := 0; j < n; j++ {
			pos := int(f[4*(n+1)+j]) * 2
			if pos == 0 {
				continue
			}
			props, e := f.part(pos+1, int(f[pos]))
			if e != nil {
				return nil, e
			}
			for len(props) > 0 {
				if len(props) < 3 {
					return nil, errBadDoc
				}
				op := props.u16(0)
				size := [8]int{1, 1, 2, 4, 2, 2, 1 + int(props[2]), 3}[op>>13]
				if size > len(props)-2 {
					return nil, errBadDoc
				}
				if op == 0x0835 && props[2] == 1 {
					a, b := f.u32(4*j), f.u32(4*j+4)
					if a < 0 || a > b || b > len(word) || len(ranges) >= 1000000 {
						return nil, errBadDoc
					}
					ranges = append(ranges, emphasis{a, b})
				}
				props = props[2+size:]
			}
		}
	}
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
	for i := 1; i < len(ranges); i++ {
		if ranges[i].start < ranges[i-1].end {
			return nil, errBadDoc
		}
	}
	return ranges, nil
}

// ReadDOC imports the main text story of a Word 97 compound document.
func ReadDOC(data []byte) (*Document, error) {
	return (PackageLimits{}).ReadDOC(data)
}

// ReadDOC imports the binary main story with the caller's limits.
func (l PackageLimits) ReadDOC(data []byte) (*Document, error) {
	budget := newBudget(l)
	if len(data) > budget.limits.InputBytes {
		return nil, &LimitError{"input bytes", budget.limits.InputBytes}
	}
	// Bound the sector counts in the MS-CFB header before opening any stream.
	if len(data) < 512 {
		return nil, errBadDoc
	}
	h := stream(data)
	if h.u16(28) != 0xfffe || h.u16(32) != 6 || !(h.u16(26) == 3 && h.u16(30) == 9 || h.u16(26) == 4 && h.u16(30) == 12) {
		return nil, errBadDoc
	}
	size := 1 << h.u16(30)
	data = data[:len(data)/size*size]
	if len(data) < size {
		return nil, errBadDoc
	}
	sectors := len(data)/size - 1
	for _, offset := range []int{40, 44, 64, 72} {
		if n := h.u32(offset); n < 0 || n > sectors {
			return nil, errBadDoc
		}
	}
	file, e := mscfb.New(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	parts := map[string]stream{}
	for i := 0; ; i++ {
		if i >= 4096 {
			return nil, errBadDoc
		}
		entry, e := file.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		name := strings.ToLower(entry.Name)
		if len(entry.Path) != 0 || name != "worddocument" && name != "0table" && name != "1table" {
			continue
		}
		if _, ok := parts[name]; ok || entry.Size < 0 || entry.Size > int64(len(data)) {
			return nil, errBadDoc
		}
		buf, e := io.ReadAll(io.LimitReader(entry, entry.Size+1))
		if e != nil {
			return nil, e
		}
		if int64(len(buf)) != entry.Size {
			return nil, errBadDoc
		}
		parts[name] = buf
	}
	word := parts["worddocument"]
	if len(word) >= 4 && (word.u16(0) == 0xa5dc || word.u16(2) < 0xc1) {
		return nil, errors.New("word: Word 6/95 is unsupported")
	}
	if len(word) < 426 || word.u16(0) != 0xa5ec {
		return nil, errBadDoc
	}
	flags := word.u16(10)
	if flags&0x8100 != 0 {
		return nil, errors.New("word: encrypted document")
	}
	table := parts["0table"]
	if flags&0x200 != 0 {
		table = parts["1table"]
	}
	end := word.u32(76)
	if end < 0 || end > len(word) {
		return nil, errBadDoc
	}
	bold, e := boldRanges(word, table)
	if e != nil {
		return nil, e
	}
	clx, e := table.part(word.u32(418), word.u32(422))
	if e != nil {
		return nil, e
	}
	for len(clx) >= 3 && clx[0] == 1 {
		size := clx.u16(1)
		if size > len(clx)-3 {
			return nil, errBadDoc
		}
		clx = clx[3+size:]
	}
	if len(clx) < 5 || clx[0] != 2 {
		return nil, errBadDoc
	}
	pieces, e := clx.part(5, clx.u32(1))
	if e != nil {
		return nil, e
	}
	n := len(pieces) / 12
	if len(pieces)%12 != 4 || n > 1000000 || pieces.u32(0) != 0 || pieces.u32(n*4) < end {
		return nil, errBadDoc
	}
	d := new(Document)
	s := d.Section()
	var p *Paragraph
	var line []uint16
	weight := false
	var fields []bool
	hidden := 0

	flush := func() error {
		if len(line) == 0 {
			return nil
		}
		text := cleanText(string(utf16.Decode(line)))
		if e := budget.charge(1, len(text)); e != nil {
			return e
		}
		f := Font{}
		if weight {
			f.Bold = new(true)
		}
		p.Push(text, f)
		line = line[:0]
		return nil

	}
	for i := 0; i < n; i++ {
		a, b := pieces.u32(i*4), min(pieces.u32(i*4+4), end)
		if a >= end {
			break
		}
		if a < 0 || b <= a {
			return nil, errBadDoc
		}
		fc := pieces.u32(4*(n+1) + 8*i + 2)
		width := 2
		if fc&0x40000000 != 0 {
			width = 1
			fc = (fc & 0x3fffffff) / 2
		}
		raw, e := word.part(fc, (b-a)*width)
		if e != nil {
			return nil, e
		}
		for j := 0; j < b-a; j++ {
			if p == nil {
				if e := budget.charge(1, 0); e != nil {
					return nil, e
				}
				p = s.Paragraph()

			}
			pos := fc + j*width
			var u uint16
			if width == 1 {
				u = uint16(charmap.Windows1252.DecodeByte(raw[j]))
			} else {
				u = uint16(raw.u16(j * 2))
			}
			// MS-DOC 2.4.1. Field instructions may cross pieces or contain fields.
			switch u {
			case 19:
				fields = append(fields, true)
				hidden++
				continue
			case 20, 21:
				if i := len(fields) - 1; i >= 0 {
					if fields[i] {
						hidden--
						fields[i] = false
					}
					if u == 21 {
						fields = fields[:i]
					}
				}
				continue
			case 7, 14:
				u = 13
			case 30:
				u = 0x2011
			case 31:
				u = 0xad
			}
			if hidden > 0 {
				continue
			}
			k := sort.Search(len(bold), func(k int) bool { return bold[k].end > pos })
			on := k < len(bold) && bold[k].start <= pos
			if u >= 11 && u <= 13 || on != weight {
				if e := flush(); e != nil {
					return nil, e
				}
				weight = on
				if u == 11 || u == 12 {
					if e := budget.charge(1, 0); e != nil {
						return nil, e
					}
				}
				if u == 11 {
					p.LineBreak()

					continue
				}
				if u == 12 {
					s.PageBreak()

				}
				if u == 13 || u == 12 {
					p = nil
					continue
				}
			}

			line = append(line, u)
		}
	}
	if e := flush(); e != nil {
		return nil, e
	}
	return d, nil
}
