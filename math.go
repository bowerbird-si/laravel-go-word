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

func mathML(atoms []Atom) (string, error) {
	var x markup
	x.add(`<math xmlns="http://www.w3.org/1998/Math/MathML">`)
	leaf := func(tag, value string) { x.add("<" + tag + ">"); x.literal(value); x.add("</" + tag + ">") }
	for _, a := range atoms {
		switch a.Kind {
		case "id":
			leaf("mi", a.Value)
		case "op":
			leaf("mo", a.Value)
		case "num":
			leaf("mn", a.Value)
		case "fraction":
			x.add("<mfrac>")
			leaf("mn", a.Value)
			leaf("mn", a.Second)
			x.add("</mfrac>")
		case "power":
			x.add("<msup>")
			leaf("mi", a.Value)
			leaf("mn", a.Second)
			x.add("</msup>")
		default:
			return "", errors.New("word: unknown formula atom")
		}
		if x.err != nil {
			return "", x.err
		}
		if x.Len() > 32<<20 {
			return "", ErrLimit
		}
	}
	x.add("</math>")
	return x.String(), x.err
}
