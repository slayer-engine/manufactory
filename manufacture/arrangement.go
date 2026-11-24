package manufacture

import (
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/branching"
)

// Growth geometry is shared with the branching engine.
type size = branching.Size
type place = branching.Place

const (
	// fullTurn is once round, in radians.
	fullTurn = 2 * math.Pi
	// midway is the middle of a whorl's own share of its stem.
	midway = 0.5
)

// habit is the shared branching arrangement data used by this maker.
type habit = branching.Habit

// spruceHabit is how a spruce sets its branches.
//
// the numbers are ninja's, from BranchOf, set by eye from ninja-gaiden's lesson
// of 2026-10-06; none is measured. they move to the kinds table, where
// published ones can replace them. the turn is the golden angle, which is
// worked out: the turn that never lines two whorls up.
func spruceHabit() habit {
	return habit{
		Turn:  measure.Radians(math.Pi * (3 - math.Sqrt(5))),
		Start: 0.10, Top: 0.97,
		Thinning: 0.55, Fewest: 3,
		Stray: 0.35,
		Low:   measure.Degrees(100), Lift: measure.Degrees(38),
		Sway:  measure.Degrees(6),
		Reach: 0.30, Shortening: 0.88, Uneven: 0.15,
		Girth: 0.35, Least: 0.012,
	}
}

var errHabit = branching.ErrHabit

// finite is a number that is finite.
func finite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, 0)
}

// share is a number from zero to one.
func share(number float64) bool { return number >= 0 && number <= 1 }

// Ring and whorl arrangements share the branching engine's representation.
type whorls = branching.Whorls
type ring = branching.Ring

var errWhorls = branching.ErrWhorls
var errStem = branching.ErrStem
var errRing = branching.ErrRing
var newWhorls = branching.NewWhorls

// newRing checks a ring while keeping the manufactory units at its boundary.
func newRing(count int, radius measure.Length, lean measure.Angle, stray, uneven, twist float64) (ring, error) {
	return branching.NewRing(count, inScene(radius), lean.InRadians(), stray, uneven, twist)
}
