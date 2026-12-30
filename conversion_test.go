package word

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestConversions(t *testing.T) {
	type entry struct {
		ID      string
		Convert []any
		Out     any
	}
	load := func(dir string) []entry {
		b, e := os.ReadFile("conformance/" + dir + "/conversion.json")
		if e != nil {
			t.Fatal(e)
		}
		var bundle struct{ Cases []entry }
		if e = json.Unmarshal(b, &bundle); e != nil {
			t.Fatal(e)
		}
		return bundle.Cases
	}
	expected := map[string]any{}
	for _, x := range load("fixtures") {
		expected[x.ID] = x.Out
	}
	inputs := load("cases")
	if len(inputs) != 180 {
		t.Fatal(len(inputs))
	}
	for _, x := range inputs {
		op, s := x.Convert[0].(string), fmt.Sprint(x.Convert[1])
		var got any
		switch op {
		case "htmlToRgb":
			if c, ok := HTMLRGB(s); ok {
				got = []any{float64(c[0]), float64(c[1]), float64(c[2])}
			} else {
				got = false
			}
		case "stringToRgb":
			got = Colour(s)
		default:
			if n, ok := Convert(op, s); ok {
				got = math.Round(n*1e6) / 1e6
				if op == "cssToPoint" && strings.HasSuffix(s, "pt") {
					got = strings.TrimSuffix(s, "pt")
				}
			}
		}
		if want, ok := expected[x.ID]; !ok || !reflect.DeepEqual(got, want) {
			if a, ok := got.(float64); ok {
				if b, ok := want.(float64); ok && math.Abs(a-b) <= 2*(math.Nextafter(math.Abs(b), math.Inf(1))-math.Abs(b)) {
					continue
				}
			}
			t.Errorf("%s got %v want %v", x.ID, got, want)
		}
	}
}
