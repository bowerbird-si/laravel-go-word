package word

import (
	"encoding/hex"
	"strings"
)

func validColour(s string) bool {
	if len(s) != 6 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func cssFont(f *Font, css string) {
	for decl := range strings.SplitSeq(css, ";") {
		k, v, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "font-weight":
			f.Bold = new(strings.Contains(v, "bold"))
		case "font-style":
			f.Italic = new(v == "italic" || v == "oblique")
		case "font-size":
			if n, ok := Convert("cssToPoint", v); ok && n >= .5 && n <= 819 {
				f.Size = n
			}
		case "color":
			c := strings.TrimPrefix(v, "#")
			if validColour(c) {
				f.Colour = c
			}
		case "text-decoration":
			if strings.Contains(v, "underline") {
				f.Underline = "single"
			}
			if strings.Contains(v, "line-through") {
				f.Strike = new(true)
			}
		}
	}
}
