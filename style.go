package word

import (
	"math"
	"strconv"
	"strings"
)

func twips(s string) int32 {
	n, ok := Convert("cssToPoint", s)
	if !ok || math.IsNaN(n) || math.Abs(n) > 100000 {
		return 0
	}
	return int32(math.Round(n * 20))
}
func htmlStyle(p *Paragraph, f *Font, css string) {
	cssFont(f, css)
	for decl := range strings.SplitSeq(css, ";") {
		key, val, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.ToLower(key))
		v := strings.TrimSpace(val)
		switch key {
		case "font-family":
			f.Name = strings.Trim(strings.SplitN(v, ",", 2)[0], " '\"")
		case "font-variant":
			if v == "small-caps" {
				f.SmallCaps = new(true)
				f.AllCaps = new(false)
			}
		case "background-color":
			if col := strings.TrimPrefix(v, "#"); validColour(col) {
				f.Shading = &Shading{Fill: col}
			}
		case "letter-spacing":
			n := twips(v)
			if n >= -32768 && n <= 32767 {
				f.Spacing = int16(n)
			}
		case "direction":
			f.RTL = v == "rtl"
		case "display":
			f.Hidden = v == "none"
		}
		if p == nil {
			continue
		}
		a := &p.Format
		switch key {
		case "direction":
			a.Bidi = v == "rtl"
		case "text-indent":
			a.Indentation = &Indentation{FirstLine: twips(v)}
		case "text-align":
			if v == "justify" {
				v = "both"
			}
			a.Alignment = v
		case "line-height":
			n, e := strconv.ParseFloat(strings.TrimSuffix(v, "%"), 64)
			if strings.HasSuffix(v, "%") {
				n /= 100
			}
			if e == nil && n > 0 && n <= 100 {
				a.LineHeight = &n
			}
		case "margin":
			a.Before = new(twips(v))
			a.After = new(twips(v))
		case "margin-top":
			a.Before = new(twips(v))
		case "margin-bottom":
			a.After = new(twips(v))
		}
	}
}
