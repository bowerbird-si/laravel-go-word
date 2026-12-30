package word

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

type recipe struct {
	Reader struct {
		ImageLoading *bool
		ReadDataOnly *bool
	}
	Writer         Writer
	MissingPicture bool
	Note           *NoteNumbering
	Base           Defaults
	Named          []Style
	Normal         *ParagraphFormat
	Helper         []any
	Config         Settings
	Editing        string
	Protection     struct {
		Salt      *string
		Password  string
		SpinCount uint32
	}
	StoryVariant string
	Info         Properties
	Custom       [][]any
	Inspect      []string
	Numbering    []Numbering
	Check        bool
	Source       string
	Extract      bool
	Image        string
	Sections     []struct {
		Body, Header, Footer, FirstHeader, FirstFooter, EvenHeader, EvenFooter []recipePara
		Page                                                                   struct {
			BorderColor                                                                                                                               string
			BorderSize                                                                                                                                *uint16
			LineNumbering                                                                                                                             *LineNumbering
			PaperSize, Orientation                                                                                                                    string
			MarginTop, MarginRight, MarginBottom, MarginLeft, HeaderHeight, FooterHeight, Gutter, ColsSpace, PageSizeW, PageSizeH, PageNumberingStart *uint32
			VAlign, BreakType                                                                                                                         string
			ColsNum                                                                                                                                   uint16
		}
	}
	Import, Input             *string
	Binary, Format, Read, Out string
	Template                  [][]any
	Delimiters                []string
}
type recipePara struct {
	Shape                          *Shape
	ObjectPath, Extension, Preview string
	TOC                            *TOC
	KnownPage                      uint32
	Form                           *FormField
	Control                        *Control
	Ruby                           *Ruby
	Style                          string
	Bookmark                       string
	Instruction                    *Instruction
	Preserve                       string
	TableStyle                     *TableFormat
	RowStyles                      []RowFormat
	Box                            *TextBox
	Children                       []recipePara
	List                           *ListItem
	Picture                        *Frame
	Watermark                      bool
	Tile                           string
	Heading                        *uint8
	Field                          Field
	PageBreak, TextBreak           bool
	Format                         ParagraphFormat
	Rows                           [][]struct {
		Style   CellFormat
		Width   uint32
		Span    uint16
		Merge   string
		Content []recipePara
	}
	Border  *uint16
	Runs    [][]any
	Chart   []any
	Series  [][]any
	Formula [][]any
}

func str(v any) string { s, _ := v.(string); return s }
func numberArg(v any, def int) int {
	n, ok := v.(float64)
	if !ok {
		return def
	}
	return int(n)
}
func boolean(v any) *bool {
	b, ok := v.(bool)
	if !ok {
		return nil
	}
	return &b
}
func paragraphsFrom(ps []recipePara) []*Paragraph {
	var out []*Paragraph
	for _, v := range ps {
		p := &Paragraph{Shape: v.Shape, TOC: v.TOC, KnownPage: v.KnownPage, Style: v.Style, Bookmark: v.Bookmark, Instruction: v.Instruction, Preserve: v.Preserve, List: v.List, Format: v.Format, Heading: v.Heading, Field: v.Field, PageBreak: v.PageBreak, TextBreak: v.TextBreak}
		if v.Box != nil {
			p.TextBox = v.Box
			p.TextBox.Content = paragraphsFrom(v.Children)
		}
		if v.Extension != "" {
			raw, e := os.ReadFile(v.ObjectPath)
			if e != nil {
				panic(e)
			}
			data, e := os.ReadFile(v.Preview)
			if e != nil {
				panic(e)
			}
			pic, e := NewPicture(data, Frame{})
			if e != nil {
				panic(e)
			}
			p.Object = &Object{Extension: v.Extension, Data: raw, Preview: pic}
		}
		if v.Picture != nil {
			data, err := os.ReadFile(v.Tile)
			if err != nil {
				panic(err)
			}
			pic, err := NewPicture(data, *v.Picture)
			if err != nil {
				panic(err)
			}
			pic.Watermark = v.Watermark
			p.Picture = pic
		}
		if v.Rows != nil {
			p.Table = &Table{Border: v.Border, Format: v.TableStyle, RowFormats: v.RowStyles}
			for _, row := range v.Rows {
				var cells []Cell
				for _, c := range row {
					cells = append(cells, Cell{Format: c.Style, Width: c.Width, Span: c.Span, Merge: c.Merge, Content: paragraphsFrom(c.Content)})
				}
				p.Table.Rows = append(p.Table.Rows, cells)
			}
		}
		p.Form = v.Form
		p.Control = v.Control
		p.Ruby = v.Ruby
		for _, r := range v.Runs {
			f, _ := r[1].(map[string]any)
			if key := str(f["annotation"]); key != "" {
				data, err := json.Marshal(f["content"])
				if err != nil {
					panic(err)
				}
				var raw []recipePara
				if err = json.Unmarshal(data, &raw); err != nil {
					panic(err)
				}
				var runs []Run
				for _, p := range paragraphsFrom(raw) {
					runs = append(runs, p.Runs...)
				}
				if key == "CommentRange" {
					i := int(numberArg(f["index"], 0))
					p.Runs[i].Comment = &Comment{Author: "Editor", Initials: "E", Span: int(numberArg(f["span"], 1)), Runs: runs}
				} else {
					p.Runs = append(p.Runs, Run{Note: &Note{Endnote: key == "Endnote", Runs: runs}})
				}
				continue
			}
			if target, ok := f["target"].(string); ok {
				p.Link(target, str(r[0]), f["internal"] == true)
				p.Runs[len(p.Runs)-1].Font = Font{Style: str(f["style"]), Bold: boolean(f["bold"]), Italic: boolean(f["italic"]), Colour: str(f["color"]), Name: str(f["name"]), Underline: str(f["underline"])}
				continue
			}
			if f["break"] == true {
				p.LineBreak()
				continue
			}
			if op := str(f["change"]); op != "" {
				p.Push(str(r[0]), Font{})
				p.Runs[len(p.Runs)-1].Revision = &Revision{Author: "Editor", Date: "2000-01-01T00:00:00Z", Deleted: op == "DELETED"}
				continue
			}
			size, _ := f["size"].(float64)
			vertical := ""
			if f["superScript"] == true {
				vertical = "superscript"
			} else if f["subScript"] == true {
				vertical = "subscript"
			}
			small, all := boolean(f["smallCaps"]), boolean(f["allCaps"])
			if small != nil && *small {
				all = new(false)
			} else if all != nil && *all {
				small = new(false)
			}
			var shade *Shading
			if sh, ok := f["shading"].(map[string]any); ok {
				shade = &Shading{Pattern: str(sh["pattern"]), Fill: str(sh["fill"]), Color: str(sh["color"])}
			} else if v, ok := f["bgColor"].(string); ok {
				shade = &Shading{Fill: v}
			}
			text := str(r[0])
			if f["preEscaped"] == true {
				var err error
				text, err = PreEscapedXML.decode(text)
				if err != nil {
					panic(err)
				}
			}
			p.Push(text, Font{Style: str(f["style"]), Shading: shade, Lang: str(f["lang"]), LTR: f["rtl"] == false, RTL: f["rtl"] == true, Hidden: f["hidden"] == true, NoProof: f["noProof"] == true,
				Scale: int16(numberArg(f["scale"], 0)), Spacing: int16(numberArg(f["spacing"], 0)), Position: int16(numberArg(f["position"], 0)), Kerning: int16(numberArg(f["kerning"], 0)),
				Vertical: vertical, SmallCaps: small, AllCaps: all, Highlight: str(f["fgColor"]), DoubleStrike: f["doubleStrikethrough"] == true, Bold: boolean(f["bold"]), Italic: boolean(f["italic"]), Strike: boolean(f["strikethrough"]), Size: size, Name: str(f["name"]), Colour: str(f["color"]), Underline: str(f["underline"])})
		}
		if len(v.Chart) >= 3 {
			args := v.Chart
			c := &Chart{Kind: str(args[0])}
			var s Series
			if len(args) > 3 {
				style, _ := args[3].(map[string]any)
				c.Title = str(style["title"])
				c.GridY = style["showGridY"] == true
				c.ShowAxisLabels = style["showAxisLabels"] == true
				c.CategoryTitle = str(style["categoryAxisTitle"])
				c.ValueTitle = str(style["valueAxisTitle"])
				c.ThreeD = style["3d"] == true
				labels, _ := style["dataLabelOptions"].(map[string]any)
				c.Labels.Percent = labels["showPercent"] == true
				colors, _ := style["colors"].([]any)
				for _, x := range colors {
					c.Colors = append(c.Colors, str(x))
				}
				if style["showLegend"] == true {
					c.Legend = str(style["legendPosition"])
				}
			}
			if len(args) > 4 {
				s.Name = str(args[4])
			}
			xs, _ := args[1].([]any)
			ys, _ := args[2].([]any)
			for _, x := range xs {
				s.Categories = append(s.Categories, fmt.Sprint(x))
			}
			for _, y := range ys {
				if n, ok := y.(float64); ok {
					s.Values = append(s.Values, n)
				}
			}
			c.Series = []Series{s}
			for _, more := range v.Series {
				data := Series{Name: str(more[2])}
				for _, x := range more[0].([]any) {
					data.Categories = append(data.Categories, fmt.Sprint(x))
				}
				for _, y := range more[1].([]any) {
					data.Values = append(data.Values, y.(float64))
				}
				c.Series = append(c.Series, data)
			}
			p.Chart = c
		}
		for _, a := range v.Formula {
			atom := Atom{Kind: str(a[0]), Value: fmt.Sprint(a[1])}
			if len(a) > 2 {
				atom.Second = fmt.Sprint(a[2])
			}
			p.Formula = append(p.Formula, atom)
		}
		out = append(out, p)
	}
	return out
}
func observe(v recipe) (map[string]any, error) {
	if v.MissingPicture {
		if _, e := NewPicture(nil, Frame{}); e != nil {
			return map[string]any{"error": "InvalidImageException"}, nil
		}
	}
	if len(v.Helper) > 0 {
		method := str(v.Helper[1])
		args, _ := v.Helper[2].([]any)
		val := args[0]
		text := str(val)
		num, _ := val.(float64)
		var result any
		switch method {
		case "htmlToRGB":
			result, _ = HTMLRGB(text)
		case "numberFormat":
			result, _ = Decimal(num, uint8(numberArg(args[1], 0)))
		case "controlCharacterPHP2OOXML":
			result = ControlEscapes(text, false)
		case "controlCharacterOOXML2PHP":
			result = ControlEscapes(text, true)
		case "chr":
			result = string(rune(num))
		case "toUnicode":
			result = UnicodeControls(text)
		case "utf8ToUnicode":
			result = []rune(text)
		case "isUTF8":
			result = utf8.ValidString(text)
		case "toUTF8":
			result = UTF8([]byte(text))
		case "removeUnderscorePrefix":
			result = strings.TrimPrefix(text, "_")
		default:
			n, ok := Drawing(method, num)
			if !ok {
				return nil, errors.New("word: unknown conversion")
			}
			result = math.Round(n*1e6) / 1e6
		}
		return map[string]any{"helper": result}, nil
	}
	d := &Document{Defaults: v.Base, Normal: v.Normal, Settings: v.Config, Editing: v.Editing, Numbering: v.Numbering, Properties: v.Info}
	var salt []byte
	if v.Protection.Salt != nil {
		salt = []byte(*v.Protection.Salt)
	}
	if err := d.Settings.SetEditingPassword(v.Protection.Password, salt, v.Protection.SpinCount); err != nil {
		return nil, err
	}
	for _, v := range v.Named {
		d.RegisterStyle(v)
	}
	for _, c := range v.Custom {
		value := c[1]
		if n, ok := value.(float64); ok {
			if len(c) > 2 && c[2] == "d" {
				value = time.Unix(int64(n), 0)
			} else if len(c) > 2 && c[2] == "i" || len(c) == 2 && math.Trunc(n) == n {
				value = int32(n)
			}
		}
		d.Properties.Custom = append(d.Properties.Custom, Property{Name: str(c[0]), Value: value})
	}
	for _, sec := range v.Sections {
		s := d.Section()
		if v.StoryVariant != "" {
			if err := s.SetStory(false, v.StoryVariant, nil); err != nil {
				return nil, err
			}
		}
		s.NoteNumbering = v.Note
		s.Paragraphs = paragraphsFrom(sec.Body)
		s.Header = paragraphsFrom(sec.Header)
		s.Footer = paragraphsFrom(sec.Footer)
		s.FirstHeader = paragraphsFrom(sec.FirstHeader)
		s.FirstFooter = paragraphsFrom(sec.FirstFooter)
		s.EvenHeader = paragraphsFrom(sec.EvenHeader)
		s.EvenFooter = paragraphsFrom(sec.EvenFooter)
		q := sec.Page
		if q.PaperSize != "" {
			if e := s.Page.Paper(q.PaperSize); e != nil {
				return nil, e
			}
		}
		for i, v := range []*uint32{q.MarginTop, q.MarginRight, q.MarginBottom, q.MarginLeft} {
			if v != nil {
				s.Page.Margins[i] = *v
			}
		}
		for k, v := range map[*uint32]*uint32{&s.Page.Gutter: q.Gutter, &s.Page.HeaderHeight: q.HeaderHeight, &s.Page.FooterHeight: q.FooterHeight, &s.Page.Width: q.PageSizeW, &s.Page.Height: q.PageSizeH, &s.Page.Gap: q.ColsSpace} {
			if v != nil {
				*k = *v
			}
		}
		s.Page.BorderColor = q.BorderColor
		s.Page.BorderSize = q.BorderSize
		s.Page.LineNumbering = q.LineNumbering
		s.Page.Vertical = q.VAlign
		s.Page.BreakType = q.BreakType
		s.Page.NumberStart = q.PageNumberingStart
		if q.Orientation != "" {
			if e := s.Page.Orientation(q.Orientation); e != nil {
				return nil, e
			}
		}
		if sec.Page.ColsNum > 0 {
			s.Page.Columns = sec.Page.ColsNum
		}
	}
	var e error
	if v.Import != nil {
		d, e = HTMLImport{Resolve: func(src string) ([]byte, error) {
			if src != "TILE" {
				return nil, errors.New("image unavailable")
			}
			return os.ReadFile(v.Image)
		}}.Read(*v.Import)
		if e != nil {
			return nil, e
		}
	}
	meta := map[string]any{}
	var data []byte
	switch {
	case v.Source != "" && v.Template == nil:
		data, e = os.ReadFile(v.Source)
	case v.Binary != "":
		data, e = os.ReadFile(v.Binary)
	case v.Input != nil:
		data = []byte(*v.Input)
	case v.Template != nil:
		if v.Source != "" {
			data, e = os.ReadFile(v.Source)
		} else {
			data, e = d.DOCX()
		}
		if e != nil {
			return nil, e
		}
		t, e := OpenTemplate(data)
		if e != nil {
			return nil, e
		}
		if v.Check {
			e = t.ReplaceXMLBlock("checkbox", "p", checkboxXML)
			if e != nil {
				return nil, e
			}
		}
		if len(v.Delimiters) == 2 {
			if e = t.Delimiters(v.Delimiters[0], v.Delimiters[1]); e != nil {
				return nil, e
			}
		}
		counts := func() ([]any, error) {
			vars, e := t.Variables()
			pairs := []any{}
			for _, x := range vars {
				pairs = append(pairs, []any{x.Name, x.Count})
			}
			return pairs, e
		}
		if meta["before"], e = counts(); e != nil {
			return nil, e
		}
		for _, op := range v.Template {
			for len(op) < 5 {
				op = append(op, nil)
			}
			key := str(op[1])
			switch op[0] {
			case "setCheckbox":
				e = t.SetCheckbox(key, op[2] == true)
			case "setValue":
				e = t.SetValue(key, str(op[2]), numberArg(op[3], -1))
			case "cloneRowAndSetValues":
				var rows []map[string]string
				for _, raw := range op[2].([]any) {
					row := map[string]string{}
					for k, v := range raw.(map[string]any) {
						row[k] = str(v)
					}
					rows = append(rows, row)
				}
				e = t.FillRows(key, rows)
			case "cloneRow":
				e = t.CloneRow(key, numberArg(op[2], 1))
			case "deleteRow":
				e = t.DeleteRow(key)
			case "setUpdateFields":
				e = t.SetUpdateFields(op[1] == true)
			case "setComplexValue":
				e = t.SetRich(key, str(op[2]), Font{Bold: new(true)})
			case "setComplexBlock":
				e = t.SetTable(key, Table{Rows: [][]Cell{{TextCell(1200, str(op[2]))}}})
			case "setChart":
				e = t.SetChart(key, Chart{Kind: str(op[2]), Series: []Series{{Categories: []string{"A", "B"}, Values: []float64{3, 7}}}})
			case "setImageValue":
				opts, _ := op[2].(map[string]any)
				dim := func(key string) string {
					if x, ok := opts[key]; ok {
						return fmt.Sprint(x)
					}
					return ""
				}
				e = t.SetImage(key, ImageOptions{Width: dim("width"), Height: dim("height"), Ratio: boolean(opts["ratio"])}, func() ([]byte, error) { return os.ReadFile(v.Image) })
			case "cloneBlock":
				if len(op) > 5 && op[3] != false && op[4] != true && op[5] != nil {
					var rows []map[string]string
					for _, raw := range op[5].([]any) {
						row := map[string]string{}
						for k, v := range raw.(map[string]any) {
							row[k] = str(v)
						}
						rows = append(rows, row)
					}
					e = t.FillBlock(key, rows)
				} else if op[3] != false {
					_, e = t.CloneBlock(key, numberArg(op[2], 1), op[4] == true)
				}
			case "replaceXmlBlock":
				e = t.ReplaceXMLBlock(key, str(op[3]), str(op[2]))
			case "replaceBlock":
				e = t.ReplaceBlockXML(key, str(op[2]))
			case "deleteBlock":
				_, e = t.CloneBlock(key, 0, false)
			case "applyXslStyleSheet":
				e = t.TransformStories(func(xml []byte) ([]byte, error) {
					python := os.Getenv("WORD_XSLT_PYTHON")
					if python == "" {
						python = "python3"
					}
					cmd := exec.Command(python, os.Getenv("WORD_XSLT_ADAPTER"), key)
					cmd.Stdin = bytes.NewReader(xml)
					return cmd.Output()
				})
			default:
				return map[string]any{"unsupported": true}, nil
			}
			if e != nil {
				return nil, e
			}
		}
		if meta["after"], e = counts(); e != nil {
			return nil, e
		}
		data, e = t.Save()
		if e != nil {
			return nil, e
		}
	default:
		var b bytes.Buffer
		writer := v.Writer
		writer.Format = Format(v.Format)
		e = writer.Write(&b, d)
		data = b.Bytes()

	}
	if e != nil {
		return nil, e
	}
	if v.Extract {
		names, err := ExtractVariables(data)
		return map[string]any{"extract": names}, err
	}
	if v.Read == "" {
		return meta, os.WriteFile(v.Out, data, 0600)
	}
	if v.Read == "Word2007" {
		d, e = ReadOptions{SkipImages: v.Reader.ImageLoading != nil && !*v.Reader.ImageLoading}.ReadDOCX(data)
	} else {
		d, e = Format(v.Read).Read(bytes.NewReader(data))
	}
	if e != nil {
		return map[string]any{"error": "Exception"}, nil
	}
	var sections []any
	for _, s := range d.Sections {
		var ps []any
		for _, p := range s.Paragraphs {
			var runs []any
			for _, r := range p.Runs {
				var colour, size any
				if r.Font.Colour != "" {
					colour = r.Font.Colour
				}
				if r.Font.Size != 0 {
					size = r.Font.Size
				}
				runs = append(runs, []any{r.Text, r.Font.Bold, r.Font.Italic, size, colour})
			}
			ps = append(ps, runs)
		}
		sections = append(sections, ps)
	}
	if len(v.Inspect) > 0 {
		var zoom any = 100
		if v.Read == "Word2007" {
			zoom = fmt.Sprint(d.Settings.Zoom)
		}
		meta["inspect"] = map[string]any{"Settings.Zoom": zoom, "DocInfo.Title": d.Properties.Title, "DocInfo.Creator": d.Properties.Creator, "DocInfo.Subject": d.Properties.Subject}
	}
	if v.Read == "Word2007" || v.Read == "HTML" || v.Read == "ODText" || v.Read == "RTF" {
		meta["structure"] = observedSections(d)
	} else {
		meta["read"] = sections
	}
	return meta, nil
}
func TestObserve(t *testing.T) {
	path := os.Getenv("WORD_RECIPES")
	if path == "" {
		t.Skip("run via conformance/compare.py")
	}
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var v recipe
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		out, e := observe(v)
		if e != nil {
			kind := "native"
			if errors.Is(e, ErrFormat) {
				kind = "Exception"
			}
			if e.Error() == "word: missing chart data" || e.Error() == "word: invalid shape" {
				kind = "InvalidArgumentException"
			}
			if e.Error() == "word: invalid object" {
				kind = "InvalidObjectException"
			}
			switch e.Error() {
			case "word: invalid line height":
				kind = "InvalidStyleException"
			case "word: invalid language", "word: invalid vertical alignment", "word: invalid orientation", "word: unknown paper size":
				kind = "InvalidArgumentException"
			}
			if e.Error() == "word: invalid control" || e.Error() == "word: invalid instruction" || e.Error() == "word: invalid zoom" || e.Error() == "word: invalid protection options" || e.Error() == "word: invalid editing mode" || e.Error() == "word: invalid shading pattern" {
				kind = "InvalidArgumentException"
			}
			if e.Error() == "word: invalid story type" || e.Error() == "word: no matching table row" {
				kind = "Exception"
			}
			if e.Error() == "word: unsupported Word expression" {
				kind = "NotImplementedException"
			}
			if e.Error() == "word: inline checkbox" {
				kind = "BadMethodCallException"
			}
			out = map[string]any{"error": kind}
		}
		b, e := json.Marshal(out)
		if e != nil {
			t.Fatal(e)
		}
		fmt.Println("OBS " + string(b))
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
}
func observedRuns(runs []Run) []any {
	var out []any
	for _, r := range runs {
		f := r.Font
		var link, edit, note any
		if r.Link != nil {
			link = r.Link.Target
		}
		if r.Revision != nil {
			op := "INSERTED"
			if r.Revision.Deleted {
				op = "DELETED"
			}
			edit = []string{op, r.Revision.Author}
		}
		if r.Note != nil {
			kind := "Footnote"
			if r.Note.Endnote {
				kind = "Endnote"
			}
			note = []any{kind, observedRuns(r.Note.Runs)}
		}
		out = append(out, []any{r.Text, f.Bold, f.Italic, f.Size, f.Colour, r.LineBreak, link, edit, note, f.Strike})
	}
	return out
}
func observedBlocks(ps []*Paragraph) []any {
	var out []any
	for _, p := range ps {
		var rows, atoms []any
		var list, ruby, box any
		if p.Table != nil {
			for _, row := range p.Table.Rows {
				var cells []any
				for _, c := range row {
					cells = append(cells, []any{c.Width, observedBlocks(c.Content)})
				}
				rows = append(rows, cells)
			}
		}
		if p.List != nil {
			list = p.List.Level
		}
		if p.Ruby != nil {
			ruby = []string{p.Ruby.Base, p.Ruby.Annotation}
		}
		if p.TextBox != nil {
			box = observedBlocks(p.TextBox.Content)
		}
		for _, a := range p.Formula {
			atoms = append(atoms, []string{a.Kind, a.Value, a.Second})
		}
		out = append(out, map[string]any{"plain": p.PlainText, "runs": observedRuns(p.Runs), "rows": rows, "page": p.PageBreak, "level": list, "heading": p.Heading, "picture": p.Picture != nil, "skipped": p.SkippedImage, "ruby": ruby, "field": p.Preserve, "odfield": p.Field != "", "math": atoms, "box": box})
	}
	return out
}
func observedSections(d *Document) []any {
	var out []any
	for _, s := range d.Sections {
		out = append(out, map[string]any{"body": observedBlocks(s.Paragraphs), "header": observedBlocks(s.Header), "footer": observedBlocks(s.Footer), "firstHeader": observedBlocks(s.FirstHeader), "firstFooter": observedBlocks(s.FirstFooter), "evenHeader": observedBlocks(s.EvenHeader), "evenFooter": observedBlocks(s.EvenFooter)})
	}
	return out
}
