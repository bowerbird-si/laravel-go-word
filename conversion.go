package word

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

var length = regexp.MustCompile(`^[+-]?([0-9]+(?:\.[0-9]+)?)(px|pt|pc|mm|cm|in)$`)

func scale(unit string) float64 {
	switch unit {
	case "cm":
		return 2.54
	case "mm":
		return 25.4
	case "inch", "in":
		return 1
	case "pixel", "px":
		return 96
	case "point", "pt":
		return 72
	case "pica", "pc":
		return 6
	case "twip":
		return 1440
	case "emu":
		return 914400
	}
	return 0
}

// Convert applies a Converter method, for example Convert("cssToPoint","16px").
func Convert(method, value string) (float64, bool) {
	from, to, ok := strings.Cut(method, "To")
	if !ok {
		return 0, false
	}
	to = strings.ToLower(to)
	if from == "css" {
		m := length.FindStringSubmatch(value)
		if m == nil {
			return 0, scale(to) > 0 && (value == "0" || to != "point")
		}
		value, from = m[1], m[2]
	}
	n, e := strconv.ParseFloat(value, 64)
	if e != nil {
		return 0, false
	}
	switch method {
	case "degreeToAngle":
		n = math.Round(n * 60000)
	case "angleToDegree":
		n = math.Round(n / 60000)
	default:
		if scale(from) == 0 || scale(to) == 0 {
			return 0, false
		}
		n = n / scale(from) * scale(to)
		if to == "emu" || from == "emu" && to == "pixel" {
			n = math.Round(n)
		}
	}
	return n, !math.IsInf(n, 0) && !math.IsNaN(n)
}

// Colour resolves Word highlights as in Converter.stringToRgb, e.g. Colour("green").
func Colour(name string) string {
	switch name {
	case "black":
		return "000000"
	case "blue":
		return "0000FF"
	case "cyan":
		return "00FFFF"
	case "green":
		return "90EE90"
	case "magenta":
		return "FF00FF"
	case "red":
		return "FF0000"
	case "yellow":
		return "FFFF00"
	case "white":
		return "FFFFFF"
	case "darkBlue":
		return "00008B"
	case "darkCyan":
		return "008B8B"
	case "darkGreen":
		return "006400"
	case "darkMagenta":
		return "8B008B"
	case "darkRed":
		return "8B0000"
	case "darkYellow":
		return "8B8B00"
	case "darkGray":
		return "A9A9A9"
	case "lightGray":
		return "D3D3D3"
	}
	return name
}

// HTMLRGB parses Converter HTML colours, e.g. HTMLRGB("#abc").
func HTMLRGB(input string) (rgb [3]byte, ok bool) {
	s, has := strings.CutPrefix(input, "#")
	if !has {
		s = Colour(input)
	}
	if len(s) != 3 && len(s) != 6 {
		return rgb, false
	}
	width := len(s) / 3
	for i := range rgb {
		v, _ := strconv.ParseUint(s[i*width:(i+1)*width], 16, 8)
		if width == 1 {
			v *= 17
		}
		rgb[i] = byte(v)
	}
	return rgb, true
}
