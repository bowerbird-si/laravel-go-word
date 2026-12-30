package word

import (
	"testing"
)

func TestInsertXMLRootBoundary(t *testing.T) {
	for input, want := range map[string]string{
		"<Types><Default/></Types>": "<Types><Default/><Override/></Types>",
		"<Types/>":                  "<Types><Override/></Types>",
		"<Types></Types>":           "<Types><Override/></Types>",
	} {
		got, err := insertXML([]byte(input), "<Override/>")
		if err != nil || string(got) != want {
			t.Errorf("%s: got %s, %v", input, got, err)
		}
	}
}
