package word

import (
	"strings"
	"testing"
)

func TestEditingPassword(t *testing.T) {
	var s Settings
	if s.SetEditingPassword("", []byte("short"), 0) == nil {
		t.Fatal("short salt accepted")
	}
	makeXML := func(salt []byte, count uint32) string {
		t.Helper()
		if e := s.SetEditingPassword("synthetic", salt, count); e != nil {
			t.Fatal(e)
		}
		b, e := s.xml("forms")
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	first := makeXML(nil, 0)
	if first == makeXML(nil, 0) || strings.Contains(first, "synthetic") || !strings.Contains(first, `w:cryptSpinCount="100000"`) {
		t.Fatal("salt or default count")
	}
	salt := []byte("0123456789abcdef")
	fixed := makeXML(salt, 3)
	if fixed != makeXML(salt, 3) || fixed == makeXML(salt, 5) {
		t.Fatal("verifier options")
	}
	if e := s.SetEditingPassword("", nil, 0); e != nil {
		t.Fatal(e)
	}
	b, e := s.xml("forms")
	if e != nil || strings.Contains(string(b), "w:hash") {
		t.Fatal("clear")
	}
}
