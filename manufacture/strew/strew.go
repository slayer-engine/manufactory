// Package strew lays stones on the ground: a few stones made once, each a
// shared mesh a metre long, laid at many sizes over the ground about an
// eye, a grid of cells to each class of size, each stone founded on the
// ground under it, sunk a little, and kept as often as the ground asks.
package strew

//go:generate sh mocks/generate.sh

import (
	"errors"
	"math"
	"slices"

	"github.com/janearc/slayer/maths/noise"
)

// the numbers a strew is laid by
const (
	// MostStones is the most stones a strew may lay: every class's square
	// of cells about its reach, and every wall's stones. It bounds the
	// cells walked, the rays cast and the members held. Picked: two
	// thirds of a sward's 600,000 tufts, which may be drawn beside it.
	MostStones = 400000
	// sizeStep is how many times its smallest a class's largest stone is.
	// Defined: the Wentworth grades double, 4, 8, 16 and on to 256 mm.
	sizeStep = 2
	// stray is the most a stone strays from the middle of its cell, either
	// way along each axis, as a share of the cell. Picked: no rows read.
	stray = 0.45
	// fadeFrom is where a class's stones begin to thin, as a share of its
	// reach, so where they end is no line. Picked, as the sward's.
	fadeFrom = 0.6
	// edgeCells is how many cells past its span a reach may take in along
	// an axis: one at each end, as the span falls across the cells.
	edgeCells = 2 // defined
)

// the numbers a wall is stacked by
const (
	// courseShare is how high a course stands, as a share of its stones'
	// length. Picked: a wall stone lies about half as high as it is long.
	courseShare = 0.45
	// stepShare is how far apart a course's stones are, as a share of
	// their length. Picked: a little under a length, so they touch.
	stepShare = 0.9
	// wallStray is how far a wall stone's length strays either side of the
	// wall's, as a share of it, and wallSkew how far, in radians, it turns
	// from the wall's line. Picked: a dry-stone wall's uneven face.
	wallStray = 0.3
	wallSkew  = 0.25
)

// the numbers of the arithmetic
const (
	half     = 0.5         // defined: the middle of a span
	fullTurn = 2 * math.Pi // defined: a whole turn, in radians
)

// which draw of a stone a number is for
const (
	drawAcross = iota // how far it strays across its cell
	drawAlong         // how far it strays along its cell
	drawKeep          // whether it is kept
	drawSize          // how long it is
	drawShape         // which of the shapes it is
	drawColour        // which colour it is
	drawTurn          // how far it turns about its up
)

// the realms a strew's draws are made in, so the draws of its classes and
// of its walls are not one another's
const (
	classRealm = 1       // defined: the first class; each next is one on
	wallRealm  = 1 << 16 // defined: past any count of classes
)

// ErrStrew is the refusal of a strew that cannot be laid.
var ErrStrew = errors.New("strew: a strew needs a density, a smallest " +
	"stone under its largest, a power, a flat share, a steep from under " +
	"its until, an uphill, a reach, sinks that are shares, a colour, a " +
	"shape, walls of two corners or more, and no more than MostStones")

// Strew is stones as a set says them. Lengths are metres, shares nought
// to one, and places x east and z south.
type Strew struct {
	// Density is how many stones of at least Smallest lie on a square
	// metre of the steepest ground.
	Density float64
	// Smallest and Largest bound a stone's longest axis. As many stones
	// are longer than a length as that length to minus Power.
	Smallest, Largest, Power float64
	// Flat is the share of the steepest ground's stones that lie on level
	// ground; across slopes, rise over run, from SteepFrom to SteepUntil
	// the share eases up to whole.
	Flat, SteepFrom, SteepUntil float64
	// Uphill is how far uphill of a place its ground's slope is read too,
	// so stones lie below a face as well as on it.
	Uphill float64
	// Reach is how far from the eye a stone a metre long is laid; a stone
	// of any length is laid as far as its length times Reach.
	Reach float64
	// SinkLeast and SinkMost are the shares of its height the smallest and
	// the largest stone sink into the ground; between, by the log.
	SinkLeast, SinkMost float64
	// Colours is how many colours stones are, each as often as the rest.
	Colours int
	// Clear are outlines no stone lies in, each its corners round it.
	Clear [][][2]float64
	// Walls are stones stacked in courses along lines.
	Walls []Wall
	// Seed is the number every draw is made from.
	Seed uint64
}

// Wall is stones stacked dry along a line, in courses up to a height.
type Wall struct {
	// Line is the wall's foot, its corners each [x, z], in order along it.
	Line [][2]float64
	// Height is how high it stands, and Stone how long its stones are.
	Height, Stone float64
	// Batter is how far the wall leans to the right of its line as it
	// runs, run over rise: each course stands that share of its lift
	// further right, founded on the ground under the line. Nought stands
	// it upright.
	Batter float64
	// Cope is how long the stones of the course that caps it are, its
	// courses under the cope standing as much lower; nought caps it with
	// none.
	Cope float64
	// Heights, where said, is how high the wall stands at each corner of
	// its line, straight between them, Height the most of them: each stone
	// is laid only where its course stands under the wall there.
	Heights []float64
}

// class is the stones of one span of lengths: which class it is, its
// least and most length, how wide its cells are, each holding a stone on
// the steepest ground, and how far from the eye its stones are laid.
type class struct {
	index       int
	least, most float64
	cell, reach float64
}

// sayable is whether the strew can be laid with so many shapes.
func (strew Strew) sayable(shapes int) bool {
	sound := strew.Density > 0 && strew.Smallest > 0 &&
		strew.Largest > strew.Smallest && strew.Power > 0 &&
		share(strew.Flat) && strew.SteepFrom < strew.SteepUntil &&
		strew.Uphill > 0 && strew.Reach > 0 && share(strew.SinkLeast) &&
		share(strew.SinkMost) && strew.Colours > 0 && shapes > 0
	return sound && strew.walled() && strew.Stones() <= MostStones
}

// share is whether a number is a share, nought to one.
func share(number float64) bool { return number >= 0 && number <= 1 }

// walled is whether every wall can be stacked: two corners or more, a
// height and a stone, a batter and a cope of nought or more, and a height
// at each corner, none past its height, where it says them.
func (strew Strew) walled() bool {
	for _, wall := range strew.Walls {
		if len(wall.Line) < 2 || wall.Height <= 0 || wall.Stone <= 0 ||
			wall.Batter < 0 || wall.Cope < 0 {
			return false
		}
		if wall.Heights != nil && (len(wall.Heights) != len(wall.Line) ||
			slices.ContainsFunc(wall.Heights, func(height float64) bool {
				return height < 0 || height > wall.Height
			})) {
			return false
		}
	}
	return true
}

// Stones is the most stones the strew may lay: each class's square of
// cells about its reach, each cell a stone, and each wall's stones. It is
// what MostStones bounds, and no eye lays more.
func (strew Strew) Stones() float64 {
	total := 0.0
	for _, each := range strew.classes() {
		side := 2*each.reach/each.cell + edgeCells
		total += side * side
	}
	for _, wall := range strew.Walls {
		total += float64(wall.stones())
	}
	return total
}

// classes is the strew's spans of length, each twice the last, from the
// smallest stone to the largest: as many cells as hold its stones on the
// steepest ground, laid as far as its longest is seen.
func (strew Strew) classes() []class {
	var made []class
	for least := strew.Smallest; least < strew.Largest; least *= sizeStep {
		most := min(least*sizeStep, strew.Largest)
		dense := strew.Density * (strew.longer(least) - strew.longer(most))
		made = append(made, class{index: len(made), least: least,
			most: most, cell: 1 / math.Sqrt(dense),
			reach: strew.Reach * most})
	}
	return made
}

// longer is the share of the stones of at least the smallest that are at
// least a length long.
func (strew Strew) longer(length float64) float64 {
	return math.Pow(length/strew.Smallest, -strew.Power)
}

// length is a stone's length in the class, drawn as the strew's power
// spreads them: the share drawn of the class's stones are longer.
func (each class) length(power, draw float64) float64 {
	low, high := math.Pow(each.least, -power), math.Pow(each.most, -power)
	return math.Pow(low-draw*(low-high), -1/power)
}

// sink is the share of its height a stone of a length sinks: the least
// for the smallest, the most for the largest, between by the log of its
// length, and held to the two past them.
func (strew Strew) sink(length float64) float64 {
	along := math.Log(length/strew.Smallest) /
		math.Log(strew.Largest/strew.Smallest)
	along = min(max(along, 0), 1)
	return strew.SinkLeast + (strew.SinkMost-strew.SinkLeast)*along
}

// seedOf is the strew's seed for one realm of its draws.
func (strew Strew) seedOf(realm uint64) uint64 {
	return noise.Mix(strew.Seed + realm*noise.Golden)
}

// drawer is the draws of one place in one realm of the strew.
func (strew Strew) drawer(realm uint64, first, second int) func(int) float64 {
	seed := strew.seedOf(realm)
	return func(which int) float64 {
		return noise.Hash3(seed, int64(first), int64(second), int64(which))
	}
}

// courses is how many courses the wall stands in under its cope: its
// height, less its cope's course, over a course's, and one at least.
func (wall Wall) courses() int {
	under := wall.Height - wall.Cope*courseShare
	return max(1, int(math.Round(under/(wall.Stone*courseShare))))
}

// laid is how many courses the wall stands in, its cope's among them.
func (wall Wall) laid() int {
	if wall.Cope > 0 {
		return wall.courses() + 1
	}
	return wall.courses()
}

// length is how long a course's stones are: the cope's for the course
// over the rest, and the wall's for any other.
func (wall Wall) length(course int) float64 {
	if course >= wall.courses() {
		return wall.Cope
	}
	return wall.Stone
}

// lift is how high a course's foot stands over the wall's: on top of the
// courses under it.
func (wall Wall) lift(course int) float64 {
	return float64(course) * wall.Stone * courseShare
}

// step is how far apart a course's stones are along the wall.
func (wall Wall) step(course int) float64 {
	return wall.length(course) * stepShare
}

// along is how many stones a course of the wall lays along its run that
// ends at a corner.
func (wall Wall) along(corner, course int) int {
	from, to := wall.Line[corner-1], wall.Line[corner]
	run := math.Hypot(to[0]-from[0], to[1]-from[1])
	return int(math.Ceil(run / wall.step(course)))
}

// stones is the most stones the wall lays: each run's in every course.
func (wall Wall) stones() int {
	count := 0
	for corner := 1; corner < len(wall.Line); corner++ {
		for course := range wall.laid() {
			count += wall.along(corner, course)
		}
	}
	return count
}
