package laravelword

import (
	"github.com/bowerbird-si/laravel-go-word"
	"testing"
)

func TestDownload(t *testing.T) {
	var d word.Document
	d.Section().Text("Order")
	var c Config
	if _, e := c.Download(&d, "bad\r\nname"); e == nil {
		t.Fatal("invalid filename")
	}
	if r, e := c.Download(&d, "order"); e != nil || r == nil {
		t.Fatal(e)
	}
}
