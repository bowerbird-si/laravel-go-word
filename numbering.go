package word

import (
	"errors"
	"fmt"
	"strings"
)

// ListItem refers to a named scheme or legacy preset at a zero-based level.
type ListItem struct {
	Instance int // Nonzero for independent restarts of the same style.
	Name     string
	Preset   int
	Level    uint8
}

// Numbering defines one named sequence. Give independent sequences distinct names.
type Numbering struct {
	Instances  int // Count of independent HTML sequences using this style.
	Name, Type string
	Levels     []Level
}

// Level sets the marker text, counter and indentation for a numbering level.
type Level struct {
	Format, Text, Suffix, Font string
	Start                      *uint32
	Left, Hanging, TabPos      uint32
}

func numberIndex(defs []Numbering) map[string]int {
	index := make(map[string]int, len(defs))
	for i, d := range defs {
		if d.Name != "" {
			index[d.Name] = i
		}
	}
	return index
}

type numbering struct {
	instances listInstances
	names     map[string]int
	defs      []Numbering
	ids       map[int]int
}

func preset(kind int) Numbering {
	n := Numbering{Type: "hybridMultilevel"}
	if kind >= 8 {
		n.Type = "multilevel"
	}
	for i := 0; i < 9; i++ {
		l := Level{Format: "bullet", Text: "•", Left: uint32(i+1) * 720, Hanging: 360, TabPos: uint32(i+1) * 720}
		switch kind {
		case 1:
			l.Text = "▪"
		case 5:
			l.Text = "○"
		case 7:
			if i == 0 {
				l.Format = "decimal"
				l.Text = "%1."
			}
		case 8:
			l.Format = "decimal"
			var parts []string
			for j := 1; j <= i+1; j++ {
				parts = append(parts, fmt.Sprintf("%%%d", j))
			}
			l.Text = strings.Join(parts, ".")
		case 9:
			l.Format = []string{"decimal", "lowerLetter", "lowerRoman"}[i%3]
			l.Text = fmt.Sprintf("%%%d.", i+1)
		}
		n.Levels = append(n.Levels, l)
	}
	return n
}
func (n *numbering) resolve(item ListItem) (int, error) {
	if item.Level >= 9 {
		return 0, errors.New("word: invalid list depth")
	}
	if item.Name != "" {
		if n.names == nil {
			n.names = numberIndex(n.defs)
		}
		if i, ok := n.names[item.Name]; ok && int(item.Level) < len(n.defs[i].Levels) {
			return n.instances.resolve(item.Instance, i+1), nil
		}
		return 0, errors.New("word: undefined numbering level")
	}
	switch item.Preset {
	case 0, 1, 3, 5, 7, 8, 9:
	default:
		return 0, errors.New("word: unknown numbering preset")
	}
	if n.ids == nil {
		n.defs = append(n.defs, preset(3))
		n.ids = map[int]int{0: len(n.defs)}
	}
	if id := n.ids[item.Preset]; id > 0 {
		return id, nil
	}
	n.defs = append(n.defs, preset(item.Preset))
	n.ids[item.Preset] = len(n.defs)
	return len(n.defs), nil
}
func (n *numbering) xml() ([]byte, error) {
	var x markup
	x.add(`<w:numbering xmlns:w="` + wordNS + `">`)
	for i, d := range n.defs {
		if len(d.Levels) == 0 || len(d.Levels) > 9 {
			return nil, errors.New("word: invalid list levels")
		}
		switch d.Type {
		case "singleLevel", "multilevel", "hybridMultilevel":
		default:
			return nil, errors.New("word: invalid list type")
		}
		x.format(`<w:abstractNum w:abstractNumId="%d">`, i+1)
		x.property("multiLevelType", d.Type)
		for j, l := range d.Levels {
			x.format(`<w:lvl w:ilvl="%d">`, j)
			start := uint32(1)
			if l.Start != nil {
				start = *l.Start
			}
			x.property("start", fmt.Sprint(start))
			x.property("numFmt", l.Format)
			suffix := l.Suffix
			if suffix == "" {
				suffix = "tab"
			}
			x.property("suff", suffix)
			x.property("lvlText", l.Text)
			x.format(`<w:pPr><w:tabs><w:tab w:val="num" w:pos="%d"/></w:tabs><w:ind w:left="%d"`, l.TabPos, l.Left)
			if l.Hanging != 0 {
				x.format(` w:hanging="%d"`, l.Hanging)
			}
			x.add("/></w:pPr><w:rPr><w:rFonts")
			if l.Font != "" {
				x.add(` w:ascii="`)
				x.literal(l.Font)
				x.add(`"`)
			}
			x.add("/></w:rPr></w:lvl>")
		}
		x.add("</w:abstractNum>")
	}
	for i := range n.defs {
		if n.defs[i].Instances > 0 && n.instances.ids[[2]int{0, i + 1}] == 0 {
			continue
		}
		x.format(`<w:num w:numId="%d"><w:abstractNumId w:val="%d"/></w:num>`, i+1, i+1)
	}
	for i, id := range n.instances.defs {
		start := listInitial(n.defs[id-1])
		x.format(`<w:num w:numId="%d"><w:abstractNumId w:val="%d"/><w:lvlOverride w:ilvl="0"><w:startOverride w:val="%d"/></w:lvlOverride></w:num>`, 5000+i, id, start)
	}
	x.add("</w:numbering>")
	return []byte(x.String()), x.err
}

func (d *Document) checkNumbering() error {
	if len(d.Numbering) > 4096 {
		return &LimitError{"numbering", 4096}
	}
	return nil
}

type listInstances struct {
	ids  map[[2]int]int
	defs []int
}

func (l *listInstances) resolve(instance, id int) int {

	if l.ids == nil {
		l.ids = map[[2]int]int{}
	}
	key := [2]int{instance, id}
	if instance == 0 {
		l.ids[key] = id
		return id
	}
	if v, ok := l.ids[key]; ok {
		return v
	}
	// Named styles and presets occupy ids below 5000.
	v := 5000 + len(l.defs)
	l.ids[key] = v
	l.defs = append(l.defs, id)
	return v
}
func listInitial(n Numbering) uint32 {
	if len(n.Levels) > 0 && n.Levels[0].Start != nil {
		return *n.Levels[0].Start
	}
	return 1
}
