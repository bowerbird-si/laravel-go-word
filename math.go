package word

import "errors"

// Atom represents a Formula item, e.g. Atom{"fraction","2","7"}.
type Atom struct{ Kind, Value, Second string }

func (m *markup) formula(atoms []Atom) {
	if len(atoms) == 0 {
		return
	}
	m.add(`<m:oMathPara xmlns:m="` + mathNS + `"><m:oMath>`)
	run := func(s string) { m.add("<m:r><m:t>"); m.literal(s); m.add("</m:t></m:r>") }
	for _, a := range atoms {
		switch a.Kind {
		case "id", "num", "op":
			run(a.Value)
		case "fraction":
			m.add("<m:f><m:num>")
			run(a.Value)
			m.add("</m:num><m:den>")
			run(a.Second)
			m.add("</m:den></m:f>")
		default:
			m.err = errors.New("word: unsupported Word expression")
			return
		}
	}
	m.add("</m:oMath></m:oMathPara>")
}
