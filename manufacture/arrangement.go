package manufacture

import (
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/branching"
	"github.com/janearc/slayer/maths"
)

// size is how big a part is: how long, and its radius at its foot.
type size struct{ length, girth measure.Length }

// place is where a part goes on what carries it, and how big it is
// there. the space is the part's own in its carrier's: its foot at the
// space's start, its length up the space's y. an arrangement that does
// not size its parts leaves the size empty and scales the space.
type place struct {
	space maths.Subspace
	size  size
}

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

// whorls adapts the shared arrangement to manufactory units.
type whorls struct{ branching.Whorls }

var errWhorls = branching.ErrWhorls
var errStem = branching.ErrStem

func newWhorls(count, lowest int, set habit) (whorls, error) {
	pattern, err := branching.NewWhorls(count, lowest, set)
	return whorls{pattern}, err
}

func (up whorls) rows() int          { return up.Count }
func (up whorls) across(row int) int { return up.Across(row) }
func (up whorls) at(stem size, row, index int, from seed) (place, error) {
	located, err := up.Whorls.At(inScene(stem.length), inScene(stem.girth), row, index, from)
	if err != nil {
		return place{}, err
	}
	return place{space: located.Space, size: size{length: measure.Metres(located.Length), girth: measure.Metres(located.Girth)}}, nil
}

// ring is the shared radial arrangement used by plant and scenery makers.
type ring struct{ branching.Ring }

var errRing = branching.ErrRing

// newRing checks a ring while keeping the manufactory units at its boundary.
func newRing(count int, radius measure.Length, lean measure.Angle, stray, uneven, twist float64) (ring, error) {
	pattern, err := branching.NewRing(count, inScene(radius), lean.InRadians(), stray, uneven, twist)
	return ring{pattern}, err
}

func (round ring) rows() int      { return 1 }
func (round ring) across(int) int { return round.Count }
func (round ring) at(_ size, row, index int, from seed) (place, error) {
	return round.place(row, index, from), nil
}
func (round ring) place(row, index int, from seed) place {
	return place{space: round.Ring.Place(row, index, from)}
}
