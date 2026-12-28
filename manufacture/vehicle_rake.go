package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A body made of rails ends in a flat square across it. A transom leans: its
// foot is ahead of its head, or the other way. The last of the body is leant with
// it, more and more toward the end, so that nothing kinks.

// vehicleRake is how far the after end of a body leans.
type vehicleRake struct {
	// Stern is the lean in degrees: over nought the top is the further aft.
	Stern float64 `yaml:"stern"`
	// Over is how much of the body the lean comes on over, in metres.
	Over float64 `yaml:"over"`
}

// rakeMost is the most an end may lean, in degrees.
const rakeMost = 70

// checkRake refuses a lean on what is not made of rails, and one too steep or
// spread over more than there is.
func (spec vehiclePartSpec) checkRake() error {
	if spec.Rake == nil {
		return nil
	}
	if len(spec.Rails) == 0 {
		return fmt.Errorf("rake leans the end of a body made of rails")
	}
	points := spec.Rails[0].Points
	long := points[len(points)-1][0] - points[0][0]
	if !(math.Abs(spec.Rake.Stern) <= rakeMost) ||
		!(spec.Rake.Over > 0 && spec.Rake.Over < long) {
		return fmt.Errorf("rake is stern, up to %d degrees either way, and "+
			"over, how many of the body's %.2f m it comes on over", rakeMost,
			long)
	}
	return nil
}

// skin is a body's skin through its rails, with its after end leant.
func (spec vehiclePartSpec) skin() sheet {
	made := railSheet(spec.Rails)
	if spec.Rake == nil {
		return made
	}
	last := made.rings[len(made.rings)-1][0].Z
	from := last - spec.Rake.Over
	lean := math.Tan(spec.Rake.Stern * maths.Degree)
	rings := make([][]maths.Vec, len(made.rings))
	for k, ring := range made.rings {
		rings[k] = ring
		share := (ring[0].Z - from) / spec.Rake.Over
		if share <= 0 {
			continue
		}
		head := math.Inf(-1)
		for _, p := range ring {
			head = max(head, p.Y)
		}
		rings[k] = make([]maths.Vec, len(ring))
		for i, p := range ring {
			p.Z -= lean * (head - p.Y) * share * share * share
			rings[k][i] = p
		}
	}
	return newSheet(rings, made.at, made.crease)
}
