package word

// Document owns PhpWord sections and named fonts. Its zero value is empty.
type Document struct {
	Defaults   Defaults
	Normal     *ParagraphFormat
	Styles     []Style
	Settings   Settings
	Properties Properties
	Numbering  []Numbering
	Editing    string // Advisory Word editing mode. No encryption.
	Sections   []*Section
	Fonts      []NamedFont
}

// NamedFont is an addFontStyle registration.
type NamedFont struct {
	Name string
	Font Font
}

// Font registers a style once and returns its one-based index.
func (d *Document) Font(name string, f Font) int {
	for i, x := range d.Fonts {
		if x.Name == name {
			return i + 1
		}
	}
	d.Fonts = append(d.Fonts, NamedFont{name, f})
	return len(d.Fonts)
}

// Page is the section layout in twips. Margins run clockwise from the top.
type Page struct {
	BorderColor                        string
	BorderSize                         *uint16
	LineNumbering                      *LineNumbering
	Gutter, HeaderHeight, FooterHeight uint32
	BreakType, Vertical                string
	NumberStart                        *uint32
	Width, Height                      uint32
	Margins                            [4]uint32
	Columns                            uint16
	Gap                                uint32
}

// Section contains a page layout and the three default stories.
type Section struct {
	NoteNumbering                                    *NoteNumbering
	FirstHeader, EvenHeader, FirstFooter, EvenFooter []*Paragraph
	Page                                             Page
	Paragraphs, Header, Footer                       []*Paragraph
}

// Section appends a portrait A4 section as in addSection. For example, d.Section().Text("Hi").
func (d *Document) Section() *Section {
	s := &Section{Page: Page{Width: 11906, Height: 16838, Margins: [4]uint32{1440, 1440, 1440, 1440}, Columns: 1, Gap: 720, HeaderHeight: 720, FooterHeight: 720}}
	if d.Defaults.Paper != "" {
		if err := s.Page.Paper(d.Defaults.Paper); err != nil {
			s.Page.Width = 0
		}
	}
	d.Sections = append(d.Sections, s)
	return s
}

// Paragraph creates a TextRun for inline content.
func (s *Section) Paragraph() *Paragraph {
	p := new(Paragraph)
	s.Paragraphs = append(s.Paragraphs, p)
	return p
}

// Text adds a standalone paragraph as in addText.
func (s *Section) Text(text string) *Paragraph { return s.Paragraph().Push(text, Font{}) }

// Paragraph groups styled runs under an optional paragraph style.
type Paragraph struct {
	importedFields []importedField
	itemAt         int
	pending        []placedBlock
	PlainText      bool
	SkippedImage   bool
	Shape          *Shape
	Object         *Object
	TOC            *TOC
	KnownPage      uint32
	Form           *FormField
	Control        *Control
	Ruby           *Ruby
	Instruction    *Instruction
	Bookmark       string
	// Preserve embeds braced Word field instructions from trusted application text.
	Preserve             string
	TextBox              *TextBox
	List                 *ListItem
	Picture              *Picture
	Heading              *uint8
	Field                Field
	PageBreak, TextBreak bool
	Format               ParagraphFormat
	Table                *Table
	Formula              []Atom
	Chart                *Chart
	Style                string
	Runs                 []Run
}

// Push appends inline text, for example p.Push("Hi", Font{Bold:new(true)}).
func (p *Paragraph) Push(text string, font Font) *Paragraph {
	p.Runs = append(p.Runs, Run{Text: text, Font: font})
	return p
}

// Run holds literal Unicode text and its formatting.
type Run struct {
	HTMLLink  bool
	Note      *Note
	Comment   *Comment
	Revision  *Revision
	Link      *Link
	LineBreak bool
	Text      string
	Font      Font
}

// Font applies character properties. Nil switches inherit the enclosing style.
type Font struct {
	Lang                              string
	Shading                           *Shading
	LTR                               bool
	RTL, Hidden, NoProof              bool
	Scale, Spacing, Kerning, Position int16
	Vertical, Highlight               string
	DoubleStrike                      bool
	SmallCaps, AllCaps                *bool
	Style, Name, Colour, Underline    string
	Size                              float64
	Bold, Italic, Strike              *bool
}
