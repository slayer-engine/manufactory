package manufacture

import (
	"github.com/janearc/slayer/maths"
)

// orcaClean05Kind exposes the approved study at its phase-zero pose.
// It is deliberately static: a kind's seed is not a clock.
type orcaClean05Kind struct{}

func (orcaClean05Kind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, err := OrcaClean05(0, maths.Local())
	if err != nil {
		return good{}, err
	}
	box := parts[0].Shape.Bounds()
	return good{native: parts, extent: &box}, nil
}
