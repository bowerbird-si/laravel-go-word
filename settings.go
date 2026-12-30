package word

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strconv"
)

// Settings holds document-local editing and display preferences.
type Settings struct {
	verifier                                                                                                                                            string
	Zoom                                                                                                                                                uint16
	ZoomMode                                                                                                                                            string
	MirrorMargins, AutoHyphenation, DoNotHyphenateCaps                                                                                                  *bool
	HideSpellingErrors, HideGrammaticalErrors, TrackRevisions, DoNotTrackMoves, DoNotTrackFormatting, EvenAndOddHeaders, BookFoldPrinting, UpdateFields bool
	Compatibility                                                                                                                                       uint16
	ConsecutiveHyphenLimit, HyphenationZone                                                                                                             *uint32
	DecimalSymbol, ListSeparator                                                                                                                        string
	Language                                                                                                                                            [3]string
	Spelling, Grammar                                                                                                                                   string
	View                                                                                                                                                *RevisionView
}

// RevisionView selects which changes to display.
type RevisionView struct{ Markup, Comments, InsDel, Formatting, InkAnnotations bool }

func (s Settings) xml(editing string) ([]byte, error) {
	var x markup
	x.add(`<w:settings xmlns:w="` + wordNS + `">`)
	if s.Zoom == 0 {
		s.Zoom = 100
	}
	x.format(`<w:zoom w:percent="%d"`, s.Zoom)
	switch s.ZoomMode {
	case "":
	case "none", "fullPage", "bestFit", "textFit":
		x.add(` w:val="` + s.ZoomMode + `"`)
	default:
		return nil, errors.New("word: invalid zoom")
	}
	x.add("/>")
	flag := func(k string, b bool) { x.property(k, strconv.FormatBool(b)) }
	if s.MirrorMargins != nil {
		flag("mirrorMargins", *s.MirrorMargins)
	}
	flag("hideSpellingErrors", s.HideSpellingErrors)
	flag("hideGrammaticalErrors", s.HideGrammaticalErrors)
	if s.Spelling != "" || s.Grammar != "" {
		x.add(`<w:proofState w:spelling="`)
		x.literal(s.Spelling)
		x.add(`" w:grammar="`)
		x.literal(s.Grammar)
		x.add(`"/>`)
	}
	if v := s.View; v != nil {
		x.format(`<w:revisionView w:markup="%t" w:comments="%t" w:insDel="%t" w:formatting="%t" w:inkAnnotations="%t"/>`, v.Markup, v.Comments, v.InsDel, v.Formatting, v.InkAnnotations)
	}
	flag("trackRevisions", s.TrackRevisions)
	flag("doNotTrackMoves", s.DoNotTrackMoves)
	flag("doNotTrackFormatting", s.DoNotTrackFormatting)
	switch editing {
	case "":
	case "none", "comments", "readOnly", "forms", "trackedChanges":
		x.format(`<w:documentProtection w:edit="%s" w:enforcement="1"%s/>`, editing, s.verifier)
	default:
		return nil, errors.New("word: invalid editing mode")
	}
	x.property("defaultTabStop", "708")
	if s.AutoHyphenation != nil {
		flag("autoHyphenation", *s.AutoHyphenation)
	}
	if s.ConsecutiveHyphenLimit != nil {
		x.property("consecutiveHyphenLimit", fmt.Sprint(*s.ConsecutiveHyphenLimit))
	}
	zone := uint32(425)
	if s.HyphenationZone != nil {
		zone = *s.HyphenationZone
	}
	x.property("hyphenationZone", fmt.Sprint(zone))
	if s.DoNotHyphenateCaps != nil {
		flag("doNotHyphenateCaps", *s.DoNotHyphenateCaps)
	}
	flag("evenAndOddHeaders", s.EvenAndOddHeaders)
	flag("bookFoldPrinting", s.BookFoldPrinting)
	x.property("characterSpacingControl", "doNotCompress")
	flag("updateFields", s.UpdateFields)
	if s.Compatibility == 0 {
		s.Compatibility = 12
	}
	x.format(`<w:compat><w:compatSetting w:name="compatibilityMode" w:uri="http://schemas.microsoft.com/office/word" w:val="%d"/></w:compat>`, s.Compatibility)
	if s.Language[0] == "" {
		s.Language[0] = "en-US"
	}
	x.add("<w:themeFontLang")
	for i, v := range s.Language {
		if v != "" {
			x.add(" w:" + []string{"val", "eastAsia", "bidi"}[i] + `="`)
			x.literal(v)
			x.add(`"`)
		}
	}
	x.add("/>")
	if s.DecimalSymbol == "" {
		s.DecimalSymbol = "."
	}
	if s.ListSeparator == "" {
		s.ListSeparator = ";"
	}
	x.property("decimalSymbol", s.DecimalSymbol)
	x.property("listSeparator", s.ListSeparator)
	x.add("</w:settings>")
	return []byte(x.String()), x.err
}
func (s *Settings) read(data []byte) error {
	if data == nil {
		return nil
	}
	return walkXML(data, func(tok xml.Token, _, _ int) error {
		el, ok := tok.(xml.StartElement)
		if !ok || el.Name.Space != wordNS {
			return nil
		}
		v := attr(el, "val")
		b := v != "false" && v != "0" && v != "off"
		switch el.Name.Local {
		case "zoom":
			s.Zoom = uint16(number(el, "percent", 100))
			s.ZoomMode = v
		case "mirrorMargins":
			s.MirrorMargins = &b
		case "autoHyphenation":
			s.AutoHyphenation = &b
		case "doNotHyphenateCaps":
			s.DoNotHyphenateCaps = &b
		case "hideSpellingErrors":
			s.HideSpellingErrors = b
		case "hideGrammaticalErrors":
			s.HideGrammaticalErrors = b
		case "trackRevisions":
			s.TrackRevisions = b
		case "doNotTrackMoves":
			s.DoNotTrackMoves = b
		case "doNotTrackFormatting":
			s.DoNotTrackFormatting = b
		case "evenAndOddHeaders":
			s.EvenAndOddHeaders = b
		case "bookFoldPrinting":
			s.BookFoldPrinting = b
		case "updateFields":
			s.UpdateFields = b
		case "themeFontLang":
			s.Language = [3]string{v, attr(el, "eastAsia"), attr(el, "bidi")}
		case "decimalSymbol":
			s.DecimalSymbol = v
		case "listSeparator":
			s.ListSeparator = v
		}
		return nil
	})
}
