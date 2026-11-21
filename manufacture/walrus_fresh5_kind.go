package manufacture

import "github.com/janearc/slayer/scene/thing"

// walrusFresh5Kind exposes the walrus at rest and phase zero, or, when
// bones is set, its skeleton alone. This kind does not animate.
type walrusFresh5Kind struct{ bones bool }

// made makes the walrus, or its bones, from a sown seed.
func (row walrusFresh5Kind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, err := row.parts()
	if err != nil {
		return good{}, err
	}
	if len(parts) == 0 {
		return good{}, errGood
	}
	extent := transformed(parts[0].Shape.Bounds(), parts[0].At(0))
	for _, part := range parts[1:] {
		extent = enclosing(extent, transformed(part.Shape.Bounds(), part.At(0)))
	}
	return good{native: parts, extent: &extent}, nil
}

// parts is the walrus or its skeleton.
func (row walrusFresh5Kind) parts() ([]thing.Thing, error) {
	if row.bones {
		return WalrusFresh5Skeleton()
	}
	return WalrusFresh5(0, 0)
}
