package word

import (
	"errors"
	"strings"
)

// Link holds an external web address or an internal bookmark.
type Link struct {
	Target   string
	Internal bool
}

// Link appends a hyperlink. The display string is preserved, including an explicit empty label.
func (p *Paragraph) Link(target, display string, internal bool) *Paragraph {
	p.Runs = append(p.Runs, Run{Text: display, Link: &Link{target, internal}})
	return p
}
func (l Link) destination() (string, error) {
	if l.Target == "" || strings.ContainsRune(l.Target, '"') || strings.ContainsAny(l.Target, "\r\n\t\\\x00") {
		return "", errors.New("word: invalid link")
	}
	if l.Target == "#" {
		return "#", nil
	}
	if l.Internal {
		return "#" + l.Target, nil
	}
	if scheme, rest, ok := strings.Cut(l.Target, ":"); ok && rest != "" && (strings.EqualFold(scheme, "mailto") || strings.EqualFold(scheme, "tel")) {
		return l.Target, nil
	}
	scheme, rest, ok := strings.Cut(l.Target, "://")
	if !ok || (!strings.EqualFold(scheme, "http") && !strings.EqualFold(scheme, "https")) || rest == "" || strings.HasPrefix(rest, "/") {
		return "", errors.New("word: unsupported link")
	}
	return l.Target, nil
}

func (m *markup) hyperlink(l Link) {
	dest, e := l.destination()
	if e != nil {
		m.err = e
		return
	}
	if l.Internal {
		m.add(`<w:hyperlink w:anchor="`)
		m.literal(l.Target)
		m.add(`" w:history="1">`)
		return
	}
	if m.rels == nil {
		m.err = errors.New("word: link needs a story relationship part")
		return
	}
	m.linkID++
	if m.linkID > 100000 {
		m.err = ErrLimit
		return
	}
	m.rels.format(`<Relationship Id="link%d" Type="%s/hyperlink" TargetMode="External" Target="`, m.linkID, relNS)
	m.rels.literal(dest)
	m.rels.add(`"/>`)
	if m.rels.err != nil {
		m.err = m.rels.err
		return
	}
	m.format(`<w:hyperlink xmlns:r="%s" r:id="link%d" w:history="1">`, relNS, m.linkID)
}
