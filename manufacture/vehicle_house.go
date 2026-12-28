package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// A deckhouse stands on a round hull. It is one plated skin over a frame, with
// upright sides, a rounded shoulder and a flat top, and its foot is cut to the
// hull all the way along, so that nothing hangs in the air under it. A casing, a
// fairing and a house are each one of these. Two that end at the same place with
// the same section are flush, since both are the same curve there.

// vehicleHouse is how a deckhouse is drawn, in the space of its hull: z along
// it, and y up from the hull's middle.
type vehicleHouse struct {
	// Sections are where along it, half its width, how high its top is and the
	// radius of its shoulder.
	Sections [][4]float64 `yaml:"sections"`
	// Round is the hull it stands on: places along it and its radius there.
	Round [][2]float64 `yaml:"round"`
	// Flare is how its sides run down into the hull: places along it, and how
	// wide a curve they turn out on there. They leave the upright and come to the
	// plate nearly along it, as if the two were one skin. Left out, a side goes
	// straight down to the plate and meets it at a corner.
	Flare [][2]float64 `yaml:"flare,omitempty"`
	// Thick is its plate, and Lap how far its foot goes into the hull's.
	Thick float64 `yaml:"thick"`
	Lap   float64 `yaml:"lap"`
	// Roof is an opening in its top: from, to, and half its width.
	Roof *[3]float64 `yaml:"roof,omitempty"`
	// Fore and Aft close its ends. Left out, an end is open.
	Fore *vehicleHouseEnd `yaml:"fore,omitempty"`
	Aft  *vehicleHouseEnd `yaml:"aft,omitempty"`
}

// vehicleHouseEnd is a flat wall across an end.
type vehicleHouseEnd struct {
	// Door is an opening in it: half its width, its foot and its head.
	Door *[3]float64 `yaml:"door,omitempty"`
}

// How finely a deckhouse is cut; picked, so that no step in its shoulder turns
// by more than seven degrees, and its skin is smooth over them.
const (
	houseFlare = 12 // up from the hull to the upright, in one with a flare
	houseSide  = 6
	houseArc   = 13
	houseLedge = 2 // from the shoulder to the roof opening's edge
	houseTop   = 6 // and from there to the middle
	houseEdge  = houseSide + houseArc + houseLedge
	houseLast  = houseEdge + houseTop
	houseStep  = .25 // m along it
	houseWalls = 48  // strips across an end wall
	houseNudge = 1e-3
	// houseUpright is the most of the height under its shoulder that a flare may
	// take: the rest of the side stands.
	houseUpright = .9
	// houseLeast is the least a flare is, metres, where there is one at all.
	houseLeast = .01
)

// houseCut is a deckhouse's section at one place along it.
// Out is how far its foot is from the middle, and flare the curve it stands on
// there; foot is where the upright of its side begins.
type houseCut struct{ wide, top, shoulder, foot, out, down, flare float64 }

// span is where a deckhouse starts and stops.
func (made vehicleHouse) span() (from, to float64) {
	return made.Sections[0][0], made.Sections[len(made.Sections)-1][0]
}

// at is the section at a place along it. It runs through the sections in a
// curve that never goes past them.
func (made vehicleHouse) at(z float64) houseCut {
	rows := made.Sections
	from, to := made.span()
	z = min(max(z, from), to)
	i := 1
	for i < len(rows)-1 && rows[i][0] < z {
		i++
	}
	rise := func(k, column int) float64 {
		return (rows[k+1][column] - rows[k][column]) / (rows[k+1][0] - rows[k][0])
	}
	slope := func(k, column int) float64 {
		if k == 0 {
			return rise(0, column)
		}
		if k == len(rows)-1 {
			return rise(k-1, column)
		}
		before, after := rise(k-1, column), rise(k, column)
		if before*after <= 0 {
			return 0
		}
		return 2 * before * after / (before + after)
	}
	long := rows[i][0] - rows[i-1][0]
	share := (z - rows[i-1][0]) / long
	value := func(column int) float64 {
		return skinHermite(rows[i-1][column], rows[i][column],
			long*slope(i-1, column), long*slope(i, column), share)
	}
	cut := houseCut{wide: value(1), top: value(2), shoulder: value(3)}
	cut.foot = min(made.hull(cut.wide, z), cut.top-cut.shoulder-houseNudge)
	cut.out, cut.down = cut.wide, cut.foot
	if flare := made.flare(z, cut); flare > 0 {
		r := made.radius(z) - made.Lap
		cut.flare = flare
		cut.foot = math.Sqrt((r+flare)*(r+flare) - (cut.wide+flare)*(cut.wide+flare))
		cut.out = (cut.wide + flare) * r / (r + flare)
		cut.down = cut.foot * r / (r + flare)
	}
	return cut
}

// flare is how wide a curve a side turns out on at a place along it, where it
// has the section it would have with none. One as wide as asked would begin
// over the shoulder where the deckhouse is low or thin, and is made less.
func (made vehicleHouse) flare(z float64, cut houseCut) float64 {
	if len(made.Flare) == 0 {
		return 0
	}
	r := made.radius(z) - made.Lap
	// the upright begins where a circle that touches the hull and the side has
	// its middle: (r+flare)^2 = (wide+flare)^2 + y^2
	straight := made.hull(cut.wide, z)
	y := straight + houseUpright*(cut.top-cut.shoulder-straight)
	most := (y*y + cut.wide*cut.wide - r*r) / (2 * (r - cut.wide))
	return max(min(along(made.Flare, z), most), houseLeast)
}

// along is a value given at places along a deckhouse, at one of them or between.
func along(rows [][2]float64, z float64) float64 {
	i := 1
	for i < len(rows)-1 && rows[i][0] < z {
		i++
	}
	low, high := rows[i-1], rows[i]
	share := min(max((z-low[0])/(high[0]-low[0]), 0), 1)
	return low[1] + (high[1]-low[1])*share
}

// radius is the hull's at a place along it.
func (made vehicleHouse) radius(z float64) float64 {
	return along(made.Round, z)
}

// hull is how high a foot is so far out from the middle, sunk in its lap.
func (made vehicleHouse) hull(x, z float64) float64 {
	r := made.radius(z)
	return math.Sqrt(max(r*r-x*x, 0)) - made.Lap
}

// opened says whether a place along it is beside the opening in its roof.
func (made vehicleHouse) opened(z float64) bool {
	return made.Roof != nil && z > made.Roof[0] && z < made.Roof[1]
}

// place is a place on the starboard skin from its foot, nought, up the side,
// round the shoulder, in to where the roof's opening has its edge, and on to the
// middle, with the way out of it in its section.
func (made vehicleHouse) place(z float64, j int) (at, out maths.Vec) {
	cut := made.at(z)
	r := cut.shoulder
	if j < made.skirt() {
		// the middle of the curve is outboard of the side, level with its foot
		last := math.Atan2(cut.foot, cut.wide+cut.flare)
		sin, cos := math.Sincos(last * (1 - float64(j)/houseFlare))
		return maths.V(cut.wide+cut.flare-cut.flare*cos, cut.foot-cut.flare*sin, z),
			maths.V(cos, sin, 0)
	}
	j -= made.skirt()
	switch {
	case j <= houseSide:
		share := float64(j) / houseSide
		return maths.V(cut.wide, cut.foot+(cut.top-r-cut.foot)*share, z),
			maths.XAxis
	case j <= houseSide+houseArc:
		sin, cos := math.Sincos(math.Pi / 2 * float64(j-houseSide) / houseArc)
		return maths.V(cut.wide-r+r*cos, cut.top-r+r*sin, z),
			maths.V(cos, sin, 0)
	}
	flat := cut.wide - r
	edge := flat
	if made.Roof != nil {
		edge = min(flat, made.Roof[2])
	}
	if j <= houseEdge {
		share := float64(j-houseSide-houseArc) / houseLedge
		return maths.V(flat+(edge-flat)*share, cut.top, z), maths.YAxis
	}
	share := float64(j-houseEdge) / houseTop
	return maths.V(edge*(1-share), cut.top, z), maths.YAxis
}

// facing is the way out of the skin at a place, its slope along it with it.
func (made vehicleHouse) facing(z float64, j int) maths.Vec {
	from, to := made.span()
	before, after := max(z-houseNudge, from), min(z+houseNudge, to)
	a, _ := made.place(before, j)
	b, _ := made.place(after, j)
	_, out := made.place(z, j)
	return out.Sub(maths.ZAxis.Scale(b.Sub(a).Dot(out) / (after - before))).Unit()
}

// checkHouse refuses a deckhouse that does not stand on its hull.
func (spec vehiclePartSpec) checkHouse() (maths.Box, error) {
	made := spec.House
	if made == nil || !made.sound() {
		return maths.Box{}, fmt.Errorf("deckhouse requires house: two or more " +
			"sections of [z, half its width, top, shoulder] in order, the hull's " +
			"round as [z, radius], and a plate thinner than its shoulder")
	}
	from, to := made.span()
	if roof := made.Roof; roof != nil && !(roof[0] > from && roof[1] < to &&
		roof[1] > roof[0] && roof[2] > 0 && roof[2] < made.flat(*roof)+houseNudge) {
		return maths.Box{}, fmt.Errorf("the opening in the roof is [from, to, half " +
			"its width], inside the deckhouse's ends and on the flat of its top")
	}
	for z, end := range map[float64]*vehicleHouseEnd{from: made.Fore, to: made.Aft} {
		if end == nil || end.Door == nil {
			continue
		}
		door, cut := *end.Door, made.at(z)
		if !(door[0] > 0 && door[0] < cut.wide-cut.shoulder) || !(door[2] > door[1]) ||
			door[1] <= made.hull(0, z) || door[2] >= cut.top-made.Thick {
			return maths.Box{}, fmt.Errorf("the door in an end is [half its width, " +
				"foot, head], over the hull and under the roof")
		}
	}
	low, high := maths.V(0, math.Inf(1), from), maths.V(0, math.Inf(-1), to)
	for _, z := range made.stations(from, to) {
		cut := made.at(z)
		high.X, high.Y = max(high.X, cut.out), max(high.Y, cut.top)
		low.Y = min(low.Y, cut.down)
	}
	low.X = -high.X
	return maths.NewBox(low, high), nil
}

// sound says whether the sections are in order and stand on the hull.
func (made vehicleHouse) sound() bool {
	if len(made.Sections) < 2 || len(made.Sections) > 48 || len(made.Round) < 2 ||
		!vehicleDims(made.Thick) || !(made.Lap >= 0 && made.Lap < 1) {
		return false
	}
	for i, row := range made.Round {
		if !vehicleValues(row[:], 10000) || row[1] <= 0 ||
			i > 0 && row[0] <= made.Round[i-1][0] {
			return false
		}
	}
	if len(made.Flare) == 1 {
		return false
	}
	for i, row := range made.Flare {
		if !vehicleValues(row[:], 10000) || row[1] < 0 ||
			i > 0 && row[0] <= made.Flare[i-1][0] {
			return false
		}
	}
	for i, row := range made.Sections {
		if !vehicleValues(row[:], 10000) || row[3] <= made.Thick ||
			row[1] < row[3] || row[1] >= made.radius(row[0]) ||
			i > 0 && row[0] <= made.Sections[i-1][0] {
			return false
		}
	}
	return true
}

// flat is half the flat of the top over a stretch of it.
func (made vehicleHouse) flat(roof [3]float64) float64 {
	least := math.Inf(1)
	for _, z := range made.stations(roof[0], roof[1]) {
		cut := made.at(z)
		least = min(least, cut.wide-cut.shoulder)
	}
	return least
}

// stations are places along a stretch of it, none far from the next, with every
// section's own among them.
func (made vehicleHouse) stations(from, to float64) []float64 {
	stops := []float64{from}
	for _, row := range made.Sections {
		if row[0] > from+houseNudge && row[0] < to-houseNudge {
			stops = append(stops, row[0])
		}
	}
	stops = append(stops, to)
	var places []float64
	for i, start := range stops[:len(stops)-1] {
		long := stops[i+1] - start
		count := max(1, int(math.Ceil(long/houseStep)))
		for k := range count {
			places = append(places, start+long*float64(k)/float64(count))
		}
	}
	return append(places, to)
}

// house is the deckhouse as closed plates: its skin, all of a piece round the
// opening in its roof, and the walls across its ends.
func (spec vehiclePartSpec) house() bentSkin {
	made := *spec.House
	from, to := made.span()
	whole := made.skin().form()
	if made.Fore != nil {
		whole = whole.with(made.wall(*made.Fore, from, from+made.Thick))
	}
	if made.Aft != nil {
		whole = whole.with(made.wall(*made.Aft, to, to-made.Thick))
	}
	return whole
}

// with is one skin and another.
func (skin bentSkin) with(other shell) bentSkin {
	more := other.form()
	skin.surface = append(skin.surface, more.surface...)
	skin.corners = append(skin.corners, more.corners...)
	return skin
}

// skirt is how many cells the skin has below its upright sides.
func (made vehicleHouse) skirt() int {
	if len(made.Flare) == 0 {
		return 0
	}
	return houseFlare
}

// skin is both sides of the plate from end to end, and its top, as one closed
// solid with the roof's opening through it.
func (made vehicleHouse) skin() shell {
	from, to := made.span()
	ledge, last := made.skirt()+houseEdge, made.skirt()+houseLast
	places := made.stations(from, to)
	if roof := made.Roof; roof != nil {
		places = append(append(made.stations(from, roof[0]),
			made.stations(roof[0], roof[1])[1:]...),
			made.stations(roof[1], to)[1:]...)
	}
	type corner struct{ out, in, way maths.Vec }
	grid := make([][]corner, len(places))
	for i, z := range places {
		grid[i] = make([]corner, last+1)
		for j := range grid[i] {
			at, out := made.place(z, j)
			grid[i][j] = corner{at, at.Sub(out.Scale(made.Thick)), made.facing(z, j)}
		}
	}
	// solid says whether there is plate in a cell of the grid
	solid := func(i, j int) bool {
		return i >= 0 && i < len(places)-1 && (j < ledge ||
			!made.opened((places[i]+places[i+1])/2))
	}
	var piece shell
	both := func(p, n [4]maths.Vec) {
		piece.quad(p, n)
		for k := range p {
			p[k].X, n[k].X = -p[k].X, -n[k].X
		}
		slices.Reverse(p[:])
		slices.Reverse(n[:])
		piece.quad(p, n)
	}
	edge := func(a, b corner) { // a cut edge of the plate
		both([4]maths.Vec{a.out, b.out, b.in, a.in}, [4]maths.Vec{})
	}
	for i := range len(places) - 1 {
		for j := range last {
			if !solid(i, j) {
				continue
			}
			a, b, c, d := grid[i][j], grid[i+1][j], grid[i+1][j+1], grid[i][j+1]
			both([4]maths.Vec{a.out, b.out, c.out, d.out},
				[4]maths.Vec{a.way, b.way, c.way, d.way})
			both([4]maths.Vec{d.in, c.in, b.in, a.in},
				[4]maths.Vec{d.way.Neg(), c.way.Neg(), b.way.Neg(), a.way.Neg()})
			if j == 0 {
				edge(b, a)
			}
			if j == ledge-1 && !solid(i, ledge) {
				edge(d, c)
			}
			if !solid(i-1, j) {
				edge(a, d)
			}
			if !solid(i+1, j) {
				edge(c, b)
			}
		}
	}
	return piece
}

// wall is a flat wall inside the skin, from one place along it to another, with
// its door cut in it if it has one.
func (made vehicleHouse) wall(end vehicleHouseEnd, face, back float64) shell {
	cut := made.at(face)
	wide, r := cut.wide-made.Thick, cut.shoulder-made.Thick
	roof := func(x float64) float64 {
		past := max(math.Abs(x)-(wide-r), 0)
		return cut.top - made.Thick - r + math.Sqrt(max(r*r-past*past, 0))
	}
	stops, levels := []float64{-wide, wide}, []float64{}
	var door [3]float64
	if end.Door != nil {
		door = *end.Door
		stops, levels = []float64{-wide, -door[0], door[0], wide}, door[1:]
	}
	across := []float64{-wide}
	for i, stop := range stops[1:] {
		long := stop - stops[i]
		count := max(1, int(math.Ceil(houseWalls*long/(2*wide))))
		for k := range count {
			across = append(across, stops[i]+long*float64(k+1)/float64(count))
		}
	}
	// at is a place on the wall: its foot, each level of the door, its head
	at := func(i, k int, z float64) maths.Vec {
		x := across[i]
		low, high := made.hull(x, face), roof(x)
		switch {
		case k == 0:
			return maths.V(x, low, z)
		case k > len(levels):
			return maths.V(x, high, z)
		}
		return maths.V(x, min(max(levels[k-1], low+houseNudge*float64(k)),
			high-houseNudge*float64(len(levels)+1-k)), z)
	}
	solid := func(i, k int) bool {
		if i < 0 || i > len(across)-2 || k < 0 || k > len(levels) {
			return false
		}
		return k != 1 || math.Abs(across[i]+across[i+1])/2 > door[0]
	}
	var piece shell
	for i := range len(across) - 1 {
		for k := range len(levels) + 1 {
			if !solid(i, k) {
				continue
			}
			a, b, c, d := at(i, k, face), at(i+1, k, face), at(i+1, k+1, face), at(i, k+1, face)
			e, f, g, h := at(i, k, back), at(i+1, k, back), at(i+1, k+1, back), at(i, k+1, back)
			piece.flat(a, b, c, d)
			piece.flat(h, g, f, e)
			if !solid(i-1, k) {
				piece.flat(a, d, h, e)
			}
			if !solid(i+1, k) {
				piece.flat(b, f, g, c)
			}
			if !solid(i, k-1) {
				piece.flat(a, e, f, b)
			}
			if !solid(i, k+1) {
				piece.flat(d, c, g, h)
			}
		}
	}
	return piece
}
