package word

import "errors"

// Paper resets both dimensions to the specified portrait paper size.
func (p *Page) Paper(name string) error {
	switch name {
	case "A3":
		p.Width, p.Height = 16838, 23811
	case "A4":
		p.Width, p.Height = 11906, 16838
	case "A5":
		p.Width, p.Height = 8391, 11906
	case "B5":
		p.Width, p.Height = 9978, 14173
	case "Letter":
		p.Width, p.Height = 12240, 15840
	case "Legal":
		p.Width, p.Height = 12240, 20160
	case "Folio":
		p.Width, p.Height = 12240, 18720
	default:
		return errors.New("word: unknown paper size")
	}
	return nil
}

// Landscape orients the current dimensions. Pass false for portrait.
func (p *Page) Landscape(enabled bool) {
	if (p.Width > p.Height) != enabled {
		p.Width, p.Height = p.Height, p.Width
	}
}
