package word

import (
	"errors"
	"testing"
)

func TestPackageBudgets(t *testing.T) {
	var d Document
	d.Section().Text("Ink")
	b, e := d.DOCX()
	if e != nil {
		t.Fatal(e)
	}
	for _, opts := range []PackageLimits{{InputBytes: 1}, {EntryBytes: 1}, {ExpandedBytes: 1}, {Entries: 1}} {
		_, e := opts.OpenTemplate(b)
		var limit *LimitError
		if !errors.As(e, &limit) || limit.Threshold != 1 || limit.Resource == "" {
			t.Fatal(e)
		}
	}
	if _, e = (PackageLimits{InputBytes: -1}).ReadDOCX(b); e != nil {
		t.Fatal(e)
	}
}
