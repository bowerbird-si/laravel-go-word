package word

import (
	"encoding/hex"
	"errors"
	"math"
	"strconv"
	"strings"
)

type richWriter struct {
	names     map[string]int
	numbers   []Numbering
	instances listInstances
	depths    map[int]uint8
	used      map[int]bool
	markup
	colors []string
	fonts  []string
	reset  bool
}

func (w *richWriter) index(table *[]string, v string) int {
	for i, c := range *table {
		if v == c {
			return i
		}
	}
	if len(*table) >= 4096 {
		w.err = ErrLimit
		return 0
	}
	*table = append(*table, v)
	return len(*table) - 1
}

// RTF serializes the document as ASCII with signed UTF-16 escapes.
func (d *Document) RTF() (string, error) {
	if e := d.checkNumbering(); e != nil {
		return "", e
	}
	w := richWriter{names: numberIndex(d.Numbering), numbers: d.Numbering, used: map[int]bool{}, fonts: []string{"Arial"}, colors: []string{""}, reset: true}
	// The document colour table is populated by standalone body text.
	for _, s := range d.Sections {
		if s == nil {
			continue
		}
		for _, p := range s.Paragraphs {
			if p != nil && len(p.Runs) == 1 && p.List == nil && p.Heading == nil && validColour(p.Runs[0].Font.Colour) {
				w.index(&w.colors, p.Runs[0].Font.Colour)
			}
		}
	}
	for i, s := range d.Sections {
		if s == nil {
			return "", errors.New("word: nil section")
		}
		if i > 0 {
			w.add(`\sect`)
		}
		p := s.Page
		w.format(`\sectd\pgwsxn%d\pghsxn%d\margtsxn%d\margrsxn%d\margbsxn%d\marglsxn%d\headery%d\footery%d\guttersxn%d`, p.Width, p.Height, p.Margins[0], p.Margins[1], p.Margins[2], p.Margins[3], p.HeaderHeight, p.FooterHeight, p.Gutter)
		for _, story := range []struct {
			name string
			ps   []*Paragraph
		}{{"header", s.Header}, {"footer", s.Footer}, {"headerf", s.FirstHeader}, {"footerf", s.FirstFooter}, {"headerl", s.EvenHeader}, {"footerl", s.EvenFooter}} {
			if len(story.ps) > 0 {
				w.add("{\\" + story.name)
				w.blocks(story.ps, false, 0)
				w.add("}")
			}
		}

		w.blocks(s.Paragraphs, false, 0)
	}
	if w.err != nil {
		return "", w.err
	}
	var out markup
	out.add(`{\rtf1\ansi\ansicpg1252\uc1{\fonttbl`)
	for i, f := range w.fonts {
		out.format(`{\f%d `, i)
		out.rtfText(f)
		out.add(";}")
	}
	out.add(`}{\colortbl;`)
	for _, color := range w.colors[1:] {
		n, _ := strconv.ParseUint(color, 16, 24)
		out.format(`\red%d\green%d\blue%d;`, n>>16, n>>8&255, n&255)
	}
	out.add(`}\deflang1036\fs20{\info{\title `)
	out.rtfText(d.Properties.Title)
	out.add("}}")
	w.listTable(&out)
	out.add(w.String())
	out.add("}")
	return out.String(), out.err
}
func (w *richWriter) picture(p *Picture) {
	width, height := p.Dimensions()
	if !finiteRTF(width) || !finiteRTF(height) || len(p.data) > (maxOutput-w.Len())/2 {
		w.err = ErrLimit
		return
	}
	kind := "pngblip"
	if p.kind == "jpeg" {
		kind = "jpegblip"
	}
	w.format(`{\*\shppict{\pict\%s\picscalex100\picscaley100\picwgoal%d\pichgoal%d `, kind, int(math.Round(width*15)), int(math.Round(height*15)))
	w.add(hex.EncodeToString(p.data))
	w.add("}}")
	if p.Alt != "" {
		w.add("{")
		w.rtfText(p.Alt)
		w.add("}")
	}
}
func finiteRTF(v float64) bool { return v >= 0 && v < 1e6 }
func (w *richWriter) runs(runs []Run, depth int) {
	if depth > 30 {
		w.err = ErrLimit
		return
	}
	for _, r := range runs {
		if w.err != nil {
			return
		}
		if r.LineBreak {
			w.add(`\pard\par`)
			continue
		}
		if r.Note != nil {
			w.add(`{\footnote `)
			w.runs(r.Note.Runs, depth+1)
			w.add("}")
			continue
		}
		if r.Link != nil {
			href, e := r.Link.destination()
			if e != nil || strings.Contains(href, "\"") {
				w.err = errors.New("word: invalid RTF link")
				return
			}
			w.add(`{\field{\*\fldinst{HYPERLINK "`)
			w.rtfText(href)
			w.add(`"}}{\fldrslt{`)
			w.rtfText(r.Text)
			w.add("}}}")
			continue
		}
		f := r.Font
		w.add("{")
		if f.RTL {
			w.add(`\rtlch`)
		}
		color, font := 0, 0
		if validColour(f.Colour) {
			for i, c := range w.colors {
				if c == f.Colour {
					color = i
					break
				}
			}
		}
		if f.Name != "" && !strings.Contains(f.Name, ";") {
			font = w.index(&w.fonts, f.Name)
		}
		w.format(`\cf%d\f%d`, color, font)
		if f.Size > 0 && f.Size <= 819 {
			w.format(`\fs%d`, int(f.Size*2))
		}
		if f.Bold != nil && *f.Bold {
			w.add(`\b`)
		}
		if f.Italic != nil && *f.Italic {
			w.add(`\i`)
		}
		if f.Strike != nil && *f.Strike {
			w.add(`\strike`)
		}
		if f.Underline != "" {
			w.add(`\ul`)
		}
		w.add(" ")
		w.rtfText(r.Text)
		w.add("}")
	}
}
func (w *richWriter) blocks(ps []*Paragraph, cell bool, depth int) {
	if depth > 30 {
		w.err = ErrLimit
		return
	}
	for _, p := range ps {
		if w.err != nil {
			return
		}
		if p == nil {
			w.err = errors.New("word: nil paragraph")
			return
		}
		switch {
		case p.Table != nil:
			t := p.Table
			if cell {
				w.add(`{\plain `)
				for i, row := range t.Rows {
					if i > 0 {
						w.add(`\line `)
					}
					for j, c := range row {
						if j > 0 {
							w.add(`\tab `)
						}
						w.blocks(c.Content, true, depth+1)
					}
				}
				w.add("}")
				continue
			}
			w.add(`\pard`)
			for _, row := range t.Rows {
				w.add(`\trowd`)
				right := uint64(0)
				for _, c := range row {
					if t.Border != nil && *t.Border > 0 {
						for _, side := range []string{"t", "l", "b", "r"} {
							w.format(`\clbrdr%s\brdrs\brdrw%d\brdrcf0`, side, uint32(*t.Border)*2/5)
						}
					}
					right += uint64(c.Width)
					w.format(`\cellx%d`, right)
				}
				for _, c := range row {
					w.add(`\intbl`)
					w.blocks(c.Content, true, depth+1)
					w.add(`\cell`)
				}
				w.add(`\row`)
			}

			w.add(`\pard`)
			continue
		case p.TextBox != nil:
			w.add(`{\plain `)
			old := w.reset
			w.blocks(p.TextBox.Content, true, depth+1)
			w.reset = old
			w.add("}")
			continue
		case p.Bookmark != "":
			continue
		case p.PageBreak:
			w.add(`\page`)
			continue
		case p.TextBreak:
			w.reset = true
			w.add(`\pard`)
		case p.Picture != nil:
			w.picture(p.Picture)
		case p.Heading != nil || p.List != nil:
			if p.List != nil {
				w.listStart(p.List)
			}
			w.add("{")
			if p.hasNote() {
				w.runs(p.Runs, depth)
			} else {
				for _, r := range p.Runs {
					w.rtfText(r.Text)
				}
			}
			w.add("}")
		case p.Ruby != nil:
			w.add("{")
			w.rtfText(p.Ruby.Base + " (" + p.Ruby.Annotation + ")")
			w.add("}")
		case len(p.Formula) > 0:
			w.add("{")
			w.rtfText(linear(p.Formula))
			w.add("}")
		case p.Field != "":
			switch p.Field {
			case PageField, PagesField, DateField, FilenameField:
			default:
				w.err = errors.New("word: invalid RTF field")
				return
			}
			w.add(`{\field{\*\fldinst ` + string(p.Field) + `}{\fldrslt}}`)
		case p.Instruction != nil:
			w.add("{")
			w.rtfText(p.Instruction.Text)
			w.add("}")
		case len(p.Runs) == 1 && p.Runs[0].Link != nil:
			if depth <= 1 {
				w.reset = true
			}
			w.runs(p.Runs, depth)
		default:
			align := map[string]string{"start": "ql", "left": "ql", "end": "qr", "right": "qr", "center": "qc", "both": "qj"}[p.Format.Alignment]
			if !cell && (w.reset || align != "") {
				w.add(`\pard\nowidctlpar`)

			}
			if depth <= 1 {
				w.reset = align != "" || len(p.Runs) > 1 || !w.reset
			}
			if align != "" {
				w.add("\\" + align)
			}
			group := len(p.Runs) > 1
			if group {
				w.add("{")
			}
			w.runs(p.Runs, depth)
			if group {
				w.add("}")
			}
		}
		w.add(`\par`)
		if p.List != nil {
			w.add("}")
		}
	}
}

func (w *richWriter) listStart(item *ListItem) {
	if item.Level > 8 || item.Preset < 0 || item.Preset > 9 {
		w.err = errors.New("word: invalid list options")
		return
	}
	id := item.Preset + 1
	if item.Name != "" {
		id = 0
		if i, ok := w.names[item.Name]; ok {
			id = 11 + i
		}
		if id == 0 {
			w.err = errors.New("word: missing numbering style")
			return
		}
	}
	if item.Name != "" && item.Instance != 0 {
		id = w.instances.resolve(item.Instance, id)
		if w.depths == nil {
			w.depths = map[int]uint8{}
		}
		w.depths[id] = max(w.depths[id], item.Level)
	}
	w.used[id] = true
	w.format(`{\ls%d\ilvl%d `, id, item.Level)
}
func (w *richWriter) listTable(out *markup) {
	if len(w.used) == 0 {
		return
	}
	out.add(`{\*\listtable`)
	var overrides markup
	overrides.add(`{\*\listoverridetable`)
	// Writer continues a sequence when overrides share a listid.
	// Keep the template id and serialize only the levels each instance uses.
	for sequence := 1; sequence < 5000+len(w.instances.defs); sequence++ {
		if !w.used[sequence] {
			continue
		}
		id, count := sequence, 9
		if sequence >= 5000 {
			id = w.instances.defs[sequence-5000]
			count = 1 + int(w.depths[sequence])
		}
		var levels []Level
		if id <= 10 {
			levels = preset(id - 1).Levels
		} else {
			levels = w.numbers[id-11].Levels
		}
		out.format(`{\list\listtemplateid%d\listhybrid`, id)
		for i := range count {
			level := Level{Format: "bullet"}
			if i < len(levels) {
				level = levels[i]
			}
			code := map[string]int{"bullet": 23, "upperRoman": 1, "lowerRoman": 2, "upperLetter": 3, "lowerLetter": 4}[level.Format]
			start := uint32(1)
			if level.Start != nil {
				start = *level.Start
			}
			out.format(`{\listlevel\levelnfc%d\leveljc0\levelfollow0\levelstartat%d`, code, start)
			if code == 23 {
				out.add(`{\leveltext\'01\u8226?;}{\levelnumbers;}`)
			} else {
				out.format(`{\leveltext\'02\'%02x.;}{\levelnumbers\'01;}`, i)
			}
			out.format(`\fi-360\li%d}`, 720*(i+1))
		}
		out.format(`\listid%d}`, sequence)
		if sequence == id {
			overrides.format(`{\listoverride\listid%d\listoverridecount0\ls%d}`, id, id)
		} else {
			overrides.format(`{\listoverride\listid%d\listoverridecount1{\lfolevel\listoverridestartat\levelstartat%d}\ls%d}`, sequence, listInitial(w.numbers[id-11]), sequence)
		}
	}
	out.add("}")
	out.add(overrides.String())
	out.add("}")
}
