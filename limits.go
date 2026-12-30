package word

import (
	"errors"
	"fmt"
)

// LimitError identifies the resource and effective threshold that stopped a package read.
type LimitError struct {
	Resource  string
	Threshold int
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("word: %s limit (%d)", e.Resource, e.Threshold)
}
func (e *LimitError) Unwrap() error { return ErrLimit }

// PackageLimits configures package budgets. Nonpositive values keep the defaults.
// Input and individual entries are capped at 128 MiB, total expansion at 512 MiB and entries at 16384.
type PackageLimits struct {
	InputBytes, EntryBytes, ExpandedBytes, Entries int
	// Maximum nesting depth (ceiling 128).
	Depth int
	// Maximum attributes per element (ceiling 256).
	Attributes int
	// Maximum relationships per package (ceiling 400_000).
	Relationships int
	// Maximum nodes (one million XML nodes by default).
	Nodes                      int
	ModelNodes, DocumentPixels int
	// Maximum bytes per image (ceiling 64 << 20).
	ImageBytes int
	// Maximum pixels per image.
	Pixels int
	// Maximum serialized output bytes (ceiling 128 << 20).
	OutputBytes int
	// TextBytes caps imported text and copied metadata.
	TextBytes int
}

func (l PackageLimits) effective() PackageLimits {
	capAt := func(n, ceiling int) int {
		if n <= 0 {
			return ceiling
		}
		return min(n, ceiling)
	}
	choose := func(v, d, m int) int {
		if v <= 0 {
			return d
		}
		return min(v, m)
	}
	l.InputBytes = choose(l.InputBytes, 32<<20, 128<<20)
	l.EntryBytes = choose(l.EntryBytes, 32<<20, 128<<20)
	l.ExpandedBytes = choose(l.ExpandedBytes, 128<<20, 512<<20)
	l.Entries = choose(l.Entries, 4096, 16384)
	l.Depth = capAt(l.Depth, 128)
	l.Attributes = capAt(l.Attributes, 256)
	l.Relationships = choose(l.Relationships, 100000, 400000)
	l.Nodes = choose(l.Nodes, 1000000, 4000000)
	l.ModelNodes = min(l.Nodes, choose(l.ModelNodes, 300000, 1000000))
	l.ImageBytes = choose(l.ImageBytes, 16<<20, 64<<20)
	l.Pixels = choose(l.Pixels, 50000000, 100000000)
	l.DocumentPixels = choose(l.DocumentPixels, 250000000, 500000000)
	l.OutputBytes = capAt(l.OutputBytes, 128<<20)
	l.TextBytes = choose(l.TextBytes, 32<<20, 128<<20)
	return l
}

// Count materialized objects separately from the package XML syntax.
type documentBudget struct {
	limits              PackageLimits
	nodes, text, pixels int
	images              map[string]*Picture
}

func newBudget(l PackageLimits) *documentBudget {
	l = l.effective()

	return &documentBudget{limits: l, images: make(map[string]*Picture)}
}
func (b *documentBudget) charge(nodes, text int) error {
	if nodes > b.limits.ModelNodes-b.nodes {
		return &LimitError{"model nodes", b.limits.ModelNodes}
	}
	if text > b.limits.TextBytes-b.text {
		return &LimitError{"text bytes", b.limits.TextBytes}
	}
	b.nodes += nodes
	b.text += text
	return nil
}
func (b *documentBudget) picture(raw []byte, frame Frame, optional bool) (*Picture, error) {
	if e := b.charge(1, 0); e != nil {
		return nil, e
	}
	pic, ok := b.images[string(raw)]
	if !ok {
		l := b.limits
		var e error
		pic, e = l.NewPicture(raw, Frame{})
		if e != nil {
			if errors.Is(e, ErrLimit) || !optional {
				return nil, e
			}
		}
		if pic != nil {
			size := pic.width * pic.height
			if size > l.DocumentPixels-b.pixels {
				return nil, &LimitError{"document pixels", l.DocumentPixels}
			}
			b.pixels += size
		}
		b.images[string(raw)] = pic
	}
	if pic == nil {
		return nil, nil
	}
	copy := *pic
	copy.Frame = frame
	return &copy, nil
}
