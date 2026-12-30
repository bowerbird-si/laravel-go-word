package word

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Drawing converts older drawing units. Prefer Convert for new measurements.
func Drawing(method string, value float64) (float64, bool) {
	switch method {
	case "pixelsToPoints":
		return value * 0.67777777, true
	case "pointsToPixels":
		return value * 1.333333333, true
	case "centimetersToTwips":
		return value * 566.928, true
	case "twipsToCentimeters":
		return value / 566.928, true
	case "twipsToPixels":
		return math.Round(value / 15.873984), true
	}
	m := map[string]string{"pixelsToEmu": "pixelToEmu", "emuToPixels": "emuToPixel", "pointsToCentimeters": "pointToCm", "pixelsToCentimeters": "pixelToCm", "centimetersToPixels": "cmToPixel", "degreesToAngle": "degreeToAngle", "angleToDegrees": "angleToDegree", "inchesToTwips": "inchToTwip", "twipsToInches": "twipToInch"}[method]
	return Convert(m, strconv.FormatFloat(value, 'f', -1, 64))
}

// UTF8 keeps valid text and decodes other input as Latin-1.
func UTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	var text strings.Builder
	for _, c := range b {
		text.WriteRune(rune(c))
	}
	return text.String()
}

// ControlEscapes converts legacy OOXML control markers in either direction.
func ControlEscapes(text string, decode bool) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		if decode && len(text)-i >= 7 && text[i:i+2] == "_x" && text[i+6] == '_' {
			n, err := strconv.ParseUint(text[i+2:i+6], 16, 8)
			if err == nil && n < 20 && n != 9 && n != 10 && n != 13 {
				out.WriteByte(byte(n))
				i += 7
				continue
			}
		}
		b := text[i]
		i++
		if !decode && b < 20 && b != 9 && b != 10 && b != 13 {
			fmt.Fprintf(&out, "_x%04X_", b)
		} else {
			out.WriteByte(b)
		}
	}
	return out.String()
}

// UnicodeControls emits the legacy drawing helper's scalar notation for non-ASCII text.
func UnicodeControls(text string) string {
	var out strings.Builder
	for _, c := range text {
		if c < 128 {
			out.WriteRune(c)
		} else {
			fmt.Fprintf(&out, `\uc0{\u%d}`, c)
		}
	}
	return out.String()
}

// Decimal returns fixed-point text with ties rounded away from zero.
func Decimal(value float64, places uint8) (string, bool) {
	if places > 15 || math.IsNaN(value) || math.IsInf(value, 0) {
		return "", false
	}
	scale := math.Pow10(int(places))
	n := math.Round(value*scale) / scale
	if math.IsInf(n, 0) {
		return "", false
	}
	return strconv.FormatFloat(n, 'f', int(places), 64), true
}
