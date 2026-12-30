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

// PackageLimits lowers package budgets. Nonpositive values keep the defaults.
// Input and individual entries are capped at 32 MiB, total expansion at 128 MiB and entries at 4096.
type PackageLimits struct {
	InputBytes, EntryBytes, ExpandedBytes, Entries int
	// Maximum nesting depth (ceiling 128).
	Depth int
	// Maximum attributes per element (ceiling 256).
	Attributes int
	// Maximum relationships per package (ceiling 100_000).
	Relationships int
	// Maximum nodes (500,000 in XML and 150,000 in the document model).
	Nodes int
	// Maximum bytes per image (ceiling 16 << 20).
	ImageBytes int
	// Maximum pixels per document (ceiling 32_000_000).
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
	return PackageLimits{capAt(l.InputBytes, 32<<20), capAt(l.EntryBytes, 32<<20), capAt(l.ExpandedBytes, 128<<20), capAt(l.Entries, 4096), capAt(l.Depth, 128), capAt(l.Attributes, 256), capAt(l.Relationships, 100_000), capAt(l.Nodes, 500_000), capAt(l.ImageBytes, 16<<20), capAt(l.Pixels, 32_000_000), capAt(l.OutputBytes, 128<<20), capAt(l.TextBytes, 32<<20)}
}

// Count materialized objects separately from the package XML syntax.
type documentBudget struct {
	limits              PackageLimits
	nodes, text, pixels int
	images              map[string]*Picture
}

func newBudget(l PackageLimits) *documentBudget {
	l = l.effective()
	l.Nodes = min(l.Nodes, 150000)
	return &documentBudget{limits: l, images: make(map[string]*Picture)}
}
func (b *documentBudget) charge(nodes, text int) error {
	if nodes > b.limits.Nodes-b.nodes {
		return &LimitError{"nodes", b.limits.Nodes}
	}
	if text > b.limits.TextBytes-b.text {
		return &LimitError{"text bytes", b.limits.TextBytes}
	}
	b.nodes += nodes
	b.text += text
	return nil
}
func (b *documentBudget) picture(raw []byte, frame Frame, optional bool) (*Picture, error) {
	if e := b.charge(1, len(raw)); e != nil {
		return nil, e
	}
	pic, ok := b.images[string(raw)]
	if !ok {
		l := b.limits
		if b.pixels >= l.Pixels {
			return nil, &LimitError{"pixels", l.Pixels}
		}
		l.Pixels -= b.pixels
		var e error
		pic, e = l.NewPicture(raw, Frame{})
		if e != nil {
			if errors.Is(e, ErrLimit) || !optional {
				return nil, e
			}
		}
		b.images[string(raw)] = pic
	}
	if pic == nil {
		return nil, nil
	}
	size := pic.width * pic.height
	if size > b.limits.Pixels-b.pixels {
		return nil, &LimitError{"pixels", b.limits.Pixels}
	}
	b.pixels += size
	copy := *pic
	copy.Frame = frame
	return &copy, nil
}
