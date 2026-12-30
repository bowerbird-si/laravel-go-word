package word

import (
	"os"
	"testing"
)

func TestImportFragment(t *testing.T) {
	d, e := ReadHTML(`<style>.lead {font-weight:bold}</style><p class="lead">One<p>Two<img src="local" alt="drawing"><ol><li>Three<li>Four</ol><table><tr><td>A</td></tr></table>`)
	if e != nil {
		t.Fatal(e)
	}
	ps := d.Sections[0].Paragraphs
	if len(ps) != 5 || ps[0].Runs[0].Font.Bold == nil || !*ps[0].Runs[0].Font.Bold || ps[1].Runs[1].Text != "drawing" || ps[2].List == nil || ps[3].List == nil || ps[4].Table.Rows[0][0].Content[0].Runs[0].Text != "A" {
		t.Fatal("incomplete HTML import")
	}
	count := 0
	options := HTMLImport{Resolve: func(src string) ([]byte, error) {
		count++
		if src != "tile" {
			t.Fatal(src)
		}
		return os.ReadFile("conformance/assets/tile.png")
	}}
	img, e := options.Read(`<p><img src="tile" alt="Blue"></p>`)
	if e != nil || count != 1 || img.Sections[0].Paragraphs[0].Picture.Alt != "Blue" {
		t.Fatal("image resolver", e)
	}
}
