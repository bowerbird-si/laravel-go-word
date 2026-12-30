package word

import "fmt"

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
	// Maximum nodes (ceiling 1_000_000).
	Nodes int
	// Maximum bytes per image (ceiling 16 << 20).
	ImageBytes int
	// Maximum pixels per image (ceiling 32_000_000).
	Pixels int
	// Maximum serialized output bytes (ceiling 128 << 20).
	OutputBytes int
}

func (l PackageLimits) effective() PackageLimits {
	capAt := func(n, ceiling int) int {
		if n <= 0 {
			return ceiling
		}
		return min(n, ceiling)
	}
	return PackageLimits{capAt(l.InputBytes, 32<<20), capAt(l.EntryBytes, 32<<20), capAt(l.ExpandedBytes, 128<<20), capAt(l.Entries, 4096), capAt(l.Depth, 128), capAt(l.Attributes, 256), capAt(l.Relationships, 100_000), capAt(l.Nodes, 1_000_000), capAt(l.ImageBytes, 16<<20), capAt(l.Pixels, 32_000_000), capAt(l.OutputBytes, 128<<20)}
}
