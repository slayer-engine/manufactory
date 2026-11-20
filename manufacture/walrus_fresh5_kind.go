package manufacture

// walrusFresh5Kind exposes the approved source at rest and phase zero. It
// retains the original surfaces and materials; this kind does not animate.
type walrusFresh5Kind struct{}

func (walrusFresh5Kind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, err := WalrusFresh5(0, 0)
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
