package assess

import (
	"context"
	"fmt"
	"math"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeRodGaping is a curve made of straight rods whose joints gape. It was
// first an exhaust that looked like a grub, 2026-12-23.
const CodeRodGaping = "rod-gaping"

// The limits of the check.
const (
	// gapeSeen is how wide a notch may open on the outside of a joint, in
	// metres, before it is seen from beside a car.
	gapeSeen = .002
	// gapeTurn is the least turn, in degrees, that is a corner and meant:
	// a frame's, or a bracket's.
	gapeTurn = 50.0
	// gapeLeast is how many joints must gape. One alone is a kink in a
	// stay; two or more are a curve.
	gapeLeast = 2
)

// RodPart is the Value of a subject's part for the check: a bar made of
// straight rods laid end to end through its points.
type RodPart struct {
	Points []maths.Vec
	Radius float64
}

// RodCriterion asks of every bar that bends whether its joints gape. Two
// rods that meet at a turn leave a notch on the outside of it, as wide as
// the bar is thick times the sine of the turn.
func RodCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.rods",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				if rod, ok := ref.Value.(RodPart); ok {
					found = append(found, rod.gaping(ref)...)
				}
			}
			return found, nil
		})
}

// notch is how wide the joint at a point opens on its outside, or nought
// where there is a corner, a doubled point or no joint.
func (rod RodPart) notch(at int) float64 {
	in := rod.Points[at].Sub(rod.Points[at-1])
	out := rod.Points[at+1].Sub(rod.Points[at])
	if in.Len() == 0 || out.Len() == 0 {
		return 0
	}
	turn := math.Acos(min(1, max(-1, in.Unit().Dot(out.Unit()))))
	if turn*180/math.Pi > gapeTurn {
		return 0
	}
	return 2 * rod.Radius * math.Sin(turn/2)
}

// gaping is the one finding on a bar, at its widest joint, or none.
func (rod RodPart) gaping(ref sassess.PartRef) []sassess.Finding {
	worst, at, count := 0.0, 0, 0
	for i := 1; i+1 < len(rod.Points); i++ {
		wide := rod.notch(i)
		if wide > gapeSeen {
			count++
		}
		if wide > worst {
			worst, at = wide, i
		}
	}
	if count < gapeLeast {
		return nil
	}
	p := rod.Points[at]
	const milli = 1000
	return []sassess.Finding{{Code: CodeRodGaping,
		Severity: sassess.SeverityWarning, PartPath: ref.Path,
		Region: regionOf(ref.Bounds),
		Measurement: sassess.Measurement{Quantity: "notch", Unit: "m",
			Measured: worst, Limit: gapeSeen},
		Message: fmt.Sprintf("%s is a curve made of straight rods, and %d "+
			"of its joints gape: the widest by %.1f mm, at [%.2f, %.2f, %.2f]",
			ref.Path, count, milli*worst, p.X, p.Y, p.Z),
		Hint: fmt.Sprintf("make it shape: warp-sweep, with the same radius "+
			"and knots along the same line, all about as far apart as those "+
			"in the bend, in its straights too; a knot's tangent is half the "+
			"way from the knot before it to the knot after. Or keep shape: "+
			"beam and give the curve %.0f times the points.",
			math.Ceil(worst/gapeSeen))}}
}
