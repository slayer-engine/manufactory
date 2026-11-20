package cities

import (
	"fmt"
	"math/rand/v2"

	"github.com/janearc/slayer/scene/thing"
)

// A superblock is a parcel of ground built over, plot by plot, until
// the buildings are one mass. Kowloon Walled City was one: hundreds of
// buildings of stacked flats, none with a setback, each built against
// or over the one before it, with narrow lanes left between them.
//
// It is grown, not placed. The parcel is cut into plots of irregular
// sizes, a few metres to tens of metres a side, where the seed says. A
// cut may leave a gap between the two plots it makes, an alley, and
// where it does not the two plots share a wall.
//
// Every plot is built full, to its edges: stacked flats of storeys
// drawn up to the ceiling, most of them near it, in the order the seed
// gives. A building built later may lean on one built before it, or
// carry its upper storeys out over the air beside it, but it never
// stands where another does.
//
// What fuses the buildings is hung on them: enclosed walkways across
// the alleys between upper floors, cages and boxes on the walls, a few
// signs that glow, and on each roof water tanks, antennas and shacks
// strapped down with bands. Each of the many small windows is lit or
// dark, by a share.
//
// Every number is in the superblock culture, picked. The parcel's size,
// the ceiling in storeys and the seed are the set's. The alleys are
// what is left of the parcel, a minority of it. An alley is reachable
// if it joins the parcel's edge through other alleys; those that do not
// are reported, not hidden.

// superblockCulture is the culture a superblock is drawn from.
const superblockCulture = "superblock"

// superblockStream is the stream of draws a superblock takes its order
// of building from, which no other use of its seed shares.
const superblockStream = 11

// meeting is how far apart two faces may be and still be one face, in
// metres: the slack of the arithmetic, not a choice about buildings.
const meeting = 1e-6

// The four sides of a plot, each named by where its wall faces.
const (
	frontSide = iota
	eastSide
	backSide
	westSide
	sidesAround
)

// Rect is a stretch of the parcel's ground: from X0 to X1 along x and
// from Z0 to Z1 along z, in metres, the parcel's middle at the origin.
type Rect struct{ X0, Z0, X1, Z1 float64 }

// Volume is a box of air a part of the superblock fills, with its kind,
// the plot it belongs to (or minus one), and its low and high corners as
// x, y and z in metres. No two volumes of a superblock meet.
type Volume struct {
	Kind      string
	Plot      int
	Low, High [3]float64
}

// SuperblockAsk is what a set says of a superblock: the width of the
// parcel along x and its depth along z in metres, the ceiling in storeys,
// and whether roofs keep berths for parts of the set's own mix.
type SuperblockAsk struct {
	Width, Depth float64
	Ceiling      int
	Berths       bool
}

// Plot is one plot of the parcel and the building on it: its ground, its
// storeys and their height, and when it was built, nought for the first.
type Plot struct {
	Lot     Rect
	Storeys int
	Height  float64
	Order   int
}

// Superblock is a parcel grown over. Plots are in the order they were
// cut. The alleys are the gaps the cuts left, Sealed are the alleys that
// do not reach the edge of the parcel through other alleys, and Fixtures
// are everything hung or stood on the buildings. Ceiling is the highest
// a building stands, and Allowance the most that anything on a roof
// stands over its building.
type Superblock struct {
	Ask       SuperblockAsk
	Parcel    Rect
	Plots     []Plot
	Alleys    []Rect
	Sealed    []Rect
	Fixtures  []Volume
	Berths    []Volume
	Ceiling   float64
	Allowance float64
	parts     []Placed
}

// accretion is a superblock as it is being grown: the drawer that says
// every number, the stream that says the order, the materials of each
// plot, what is already solid, and the parts drawn so far.
type accretion struct {
	drawing *drawer
	ask     SuperblockAsk
	order   *rand.Rand
	straps  Straps
	lashing *thing.Material
	walls   []*thing.Material
	solids  []Volume
	parts   []Placed
	out     Superblock
}

// DefaultSuperblock is the ask a set gets that says nothing of its
// parcel or its ceiling: the culture's own, a small parcel, and no berths.
func DefaultSuperblock() (SuperblockAsk, error) {
	drawing, err := newDrawer(superblockCulture, 0)
	if err != nil {
		return SuperblockAsk{}, err
	}
	ask := SuperblockAsk{Width: drawing.fixed("default-width"),
		Depth:   drawing.fixed("default-depth"),
		Ceiling: drawing.count("default-ceiling", Place{})}
	return ask, drawing.trouble
}

// NewSuperblock grows a superblock from a seed. It refuses a parcel that
// is not wider and deeper than two of the least plots, a ceiling below one
// storey, and anything the culture or the lashing data cannot say.
func NewSuperblock(ask SuperblockAsk, seed Seed) (Superblock, error) {
	drawing, err := newDrawer(superblockCulture, seed)
	if err != nil {
		return Superblock{}, err
	}
	plan, err := Scavenged()
	if err != nil {
		return Superblock{}, err
	}
	lashing, err := Material(RoleLashing)
	if err != nil {
		return Superblock{}, err
	}
	growing := &accretion{drawing: drawing, ask: ask, straps: plan.Band,
		lashing: lashing, order: rand.New(rand.NewPCG(uint64(seed),
			superblockStream))}
	if err := growing.sound(); err != nil {
		return Superblock{}, err
	}
	growing.grow()
	if drawing.trouble != nil {
		return Superblock{}, drawing.trouble
	}
	return growing.out, nil
}

// sound refuses an ask that cannot make a superblock.
func (growing *accretion) sound() error {
	least := growing.drawing.fixed("plot-least")
	if !(growing.ask.Width >= 2*least && growing.ask.Depth >= 2*least) ||
		growing.ask.Ceiling < 1 {
		return fmt.Errorf("cities: a superblock needs a parcel at least "+
			"%v m each way and a ceiling of a storey, not %v by %v m "+
			"and %d", 2*least, growing.ask.Width, growing.ask.Depth,
			growing.ask.Ceiling)
	}
	return growing.drawing.trouble
}

// grow does the work, in the order a superblock is made: cut the
// parcel, raise each plot's height, build in the seed's order, then
// hang what is hung.
func (growing *accretion) grow() {
	across, along := growing.ask.Width/half, growing.ask.Depth/half
	growing.out.Ask = growing.ask
	growing.out.Parcel = Rect{-across, -along, across, along}
	growing.cut()
	growing.raise()
	growing.build()
	growing.hang()
	growing.out.parts = growing.parts
}

// Design is the superblock as the parts it is drawn from, to render.
func (block Superblock) Design() Design {
	return Design{Name: "superblock", Elements: block.parts}
}

// Volumes are every volume the superblock fills: the buildings, and
// what is hung or stood on them, but not the berths, which are left
// empty for parts a set brings.
func (block Superblock) Volumes() []Volume {
	var volumes []Volume
	for index, plot := range block.Plots {
		volumes = append(volumes, Volume{Kind: "building", Plot: index,
			Low:  [3]float64{plot.Lot.X0, 0, plot.Lot.Z0},
			High: [3]float64{plot.Lot.X1, plot.Height, plot.Lot.Z1}})
	}
	return append(volumes, block.Fixtures...)
}
