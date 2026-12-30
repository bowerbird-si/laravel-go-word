package word

import (
	"encoding/xml"
	"strconv"
)

const mathNS = "http://schemas.openxmlformats.org/officeDocument/2006/math"

func attr(s xml.StartElement, key string) string {
	for _, a := range s.Attr {
		if a.Name.Space == wordNS && a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}
func number(s xml.StartElement, key string, def uint32) uint32 {
	v, e := strconv.ParseUint(attr(s, key), 10, 32)
	if e != nil {
		return def
	}
	return uint32(v)
}
func readFont(f *Font, s xml.StartElement) {
	v := attr(s, "val")
	on := v != "false" && v != "off" && v != "0"
	n, _ := strconv.ParseInt(v, 10, 16)
	switch s.Name.Local {
	case "lang":
		f.Lang = v
	case "rtl":
		f.RTL = on
	case "vanish":
		f.Hidden = on
	case "noProof":
		f.NoProof = on
	case "position":
		f.Position = int16(n)
	case "w":
		f.Scale = int16(n)
	case "spacing":
		f.Spacing = int16(n)
	case "kern":
		f.Kerning = int16(n / 2)
	case "dstrike":
		f.DoubleStrike = on
	case "smallCaps":
		f.SmallCaps = &on
	case "caps":
		f.AllCaps = &on
	case "vertAlign":
		f.Vertical = v
	case "highlight":
		f.Highlight = v
	case "rStyle":
		f.Style = v
	case "rFonts":
		f.Name = attr(s, "ascii")
	case "b":
		f.Bold = &on
	case "i":
		f.Italic = &on
	case "strike":
		f.Strike = &on
	case "sz":
		f.Size = float64(number(s, "val", 0)) / 2
	case "color":
		f.Colour = v
	case "u":
		if v != "none" {
			f.Underline = v
		}
	}
}

// ReadDOCX reads Word2007 paragraphs and direct formatting from a byte slice.
func ReadDOCX(data []byte) (*Document, error) {
	return PackageLimits{}.ReadDOCX(data)
}

// ReadDOCX reads a Word2007 document with these package budgets.
func (l PackageLimits) ReadDOCX(data []byte) (*Document, error) {
	return ReadOptions{Limits: l}.ReadDOCX(data)
}
