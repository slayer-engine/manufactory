package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// A flown sail is held at three corners and nowhere else: a spinnaker. No
// spar and no stay gives it its shape. The wind does, so it is full, round,
// and wide in the shoulders. It is written by its corners, the way the wind
// blows, and how much cloth is in it, and the rest is worked out.
//
// Across, each level of it is an arc. Its two edges leave the head, stand
// out from the straight lines to the corners, and come in again to them. How
// far they stand out is what the area settles.

// vehicleFlown is what makes a sail a spinnaker.
type vehicleFlown struct {
	// Sort is symmetric, set on a pole, or asymmetric, tacked to a sprit.
	Sort string `yaml:"sort"`
	// Area is how much cloth is in it, in square metres.
	Area float64 `yaml:"area"`
	// Full is how deep each level is, as a share of its width, and Skirt how
	// far the foot hangs under its corners, as a share of its own.
	Full  float64 `yaml:"full,omitempty"`
	Skirt float64 `yaml:"skirt,omitempty"`
	// Crown is the colour of its top, and CrownDown how far down that goes,
	// as a share of its height.
	Crown     *[3]float64 `yaml:"crown,omitempty"`
	CrownDown float64     `yaml:"crown-down,omitempty"`
	// Holes are a line of them down its middle, to let the wind through.
	Holes *flownHoles `yaml:"holes,omitempty"`
}

// flownHoles is how many holes there are, and how wide each is, in metres.
type flownHoles struct {
	Count  int     `yaml:"count"`
	Across float64 `yaml:"across"`
}

// flownSort is how one sort of spinnaker flies. Each pair is the luff, then
// the leech.
type flownSort struct {
	full float64
	// out is how far the edges stand out to the sides, as shares of what the
	// area asks, and fore how far they blow ahead, as shares of the height.
	out, fore [2]float64
	// head is how the shoulders spread: a half is round as a parachute, and
	// one a point. skew carries the depth toward the luff.
	head, skew float64
	// curl is how far an edge folds in, as a share of half the width.
	curl [2]float64
}

// flownSorts are the sorts there are. By eye, from photographs.
var flownSorts = map[string]flownSort{
	"symmetric": {full: .30, out: [2]float64{1, 1}, fore: [2]float64{.05, .05},
		head: .5, curl: [2]float64{.14, .05}},
	"asymmetric": {full: .25, out: [2]float64{.32, 1},
		fore: [2]float64{.07, .03}, head: .66, skew: .16,
		curl: [2]float64{.12, .05}},
}

// How a spinnaker is worked out.
const (
	flownFlattest  = .1  // the least and the most it may be told to be full
	flownFullest   = .5  //
	flownSkirt     = .06 // how far the foot hangs when it is not said
	flownSkirted   = .6  // how far down the hang begins
	flownCrown     = .42 // how far down the crown goes when it is not said
	flownWildest   = .75 // the furthest an edge stands out, of the height
	flownSquares   = 40  // places each way that its area is summed over
	flownSteps     = 400 // places down its middle that its length is kept at
	flownTop       = .002
	flownCurled    = .16  // how much of each half curls at its edge
	flownPuff      = .011 // how full a cloth is between its seams, of a panel
	flownCrease    = .010 // metres: the creases out of its corners
	flownCreased   = 6.0  // metres: how far they reach
	flownSlope     = .01  // the share its spread is measured over
	flownMargin    = .1   // metres round it, for what is sewn on
	flownHoleWalls = .14  // metres of cloth either side of a hole
)

// flownShape is a spinnaker, filled.
type flownShape struct {
	vehicleSail
	sort             flownSort
	tack, clew, head maths.Vec
	// across goes from tack to clew, up from between them to the head, and
	// lee is the way it blows.
	across, up, lee maths.Vec
	tall            float64
	// spread is how far the edges stand out, in metres.
	spread float64
	// runs is how far it is down the middle to each of flownSteps places,
	// and girths half the way round there.
	runs, girths []float64
	// hand turns the way out of the cloth to leeward.
	hand float64
}

// flownLevel is one level of it: the middle of the straight line from edge
// to edge, that line's way, the way it blows, and half the line's length.
type flownLevel struct {
	middle, way, out maths.Vec
	half             float64
}

// checkFlown refuses a spinnaker by its numbers alone.
func (sail vehicleSail) checkFlown() error {
	flown := sail.Flown
	_, known := flownSorts[flown.Sort]
	switch {
	case !known:
		return fmt.Errorf("a flown sail is symmetric or asymmetric: %q",
			flown.Sort)
	case sail.Cut != "cross" && sail.Cut != "radial":
		return fmt.Errorf("a flown sail's cut is cross or radial: %q", sail.Cut)
	case !vehicleDims(flown.Area):
		return fmt.Errorf("a flown sail needs its area, in square metres")
	case flown.Full != 0 &&
		!(flown.Full >= flownFlattest && flown.Full <= flownFullest):
		return fmt.Errorf("full is a share of the width, %g to %g: %g",
			flownFlattest, flownFullest, flown.Full)
	case !(flown.Skirt >= 0 && flown.Skirt <= sailWild):
		return fmt.Errorf("skirt is a share of the foot, 0 to %g", sailWild)
	case !(flown.CrownDown >= 0 && flown.CrownDown < 1):
		return fmt.Errorf("crown-down is a share of the height, under 1")
	case !(sail.Lit >= 0 && sail.Lit <= 1):
		return fmt.Errorf("lit is a share, 0 to 1")
	case sail.Peak != nil || len(sail.Battens) > 0 || len(sail.Marks) > 0 ||
		max(sail.Slides, sail.Rope, sail.Board, sail.Sag) != 0:
		return fmt.Errorf("a flown sail is set on nothing: take out its " +
			"peak, battens, marks, slides, rope, board and sag")
	}
	if holes := flown.Holes; holes != nil && (sail.Cut != "cross" ||
		holes.Count < 1 || holes.Count > 64 || !vehicleDims(holes.Across)) {
		return fmt.Errorf("holes are for a cross-cut spinnaker: a count to " +
			"64, and how far across each is in metres")
	}
	return sail.checkSewn()
}

// flies works a spinnaker out: its flat from its corners, then how far its
// edges stand out from the cloth there is, then how long it is.
func (sail vehicleSail) flies() (flownShape, error) {
	if err := sail.checkFlown(); err != nil {
		return flownShape{}, err
	}
	made := flownShape{vehicleSail: sail, sort: flownSorts[sail.Flown.Sort],
		tack: vehicleVec(sail.Tack), clew: vehicleVec(sail.Clew),
		head: vehicleVec(sail.Head), hand: 1}
	if sail.Flown.Full != 0 {
		made.sort.full = sail.Flown.Full
	}
	if made.Panel == 0 {
		made.Panel = sailCloth
	}
	foot := made.clew.Sub(made.tack)
	rise := made.head.Sub(made.tack.Add(foot.Scale(.5)))
	made.tall = rise.Len()
	if made.tall < sailLeast || foot.Len() < sailLeast ||
		foot.Unit().Cross(rise.Unit()).Len() < sailLeast {
		return flownShape{}, fmt.Errorf("a sail's tack, clew and head stand " +
			"in one line, or on each other")
	}
	made.across, made.up = foot.Unit(), rise.Unit()
	made.lee = made.across.Cross(made.up).Unit()
	toward := made.lee.Dot(sailWays[made.Lee])
	if math.Abs(toward) < sailSquare {
		return flownShape{}, fmt.Errorf("a sail set edge on to its lee side, "+
			"%q: lee is port, starboard or ahead", made.Lee)
	}
	if toward < 0 {
		made.lee = made.lee.Neg()
	}
	return made, made.fill()
}

// fill lets the edges out until the cloth is what was asked for, and then
// measures it.
func (made *flownShape) fill() error {
	low, high := 0.0, flownWildest*made.tall
	least := made.area()
	made.spread = high
	most := made.area()
	if made.Flown.Area < least || made.Flown.Area > most {
		return fmt.Errorf("a spinnaker on these corners holds from %.0f to "+
			"%.0f square metres, and not %.0f: move its corners, or change "+
			"its area", math.Ceil(least), math.Floor(most), made.Flown.Area)
	}
	for range sailHalvings {
		made.spread = (low + high) / 2
		if made.area() < made.Flown.Area {
			low = made.spread
		} else {
			high = made.spread
		}
	}
	made.measure()
	aft := made.at(.5+sailStep, .5).Sub(made.at(.5-sailStep, .5))
	rise := made.at(.5, .5+sailStep).Sub(made.at(.5, .5-sailStep))
	if aft.Cross(rise).Dot(made.lee) < 0 {
		made.hand = -1
	}
	if made.Flown.Holes != nil && !made.roomy() {
		return fmt.Errorf("%d holes %g m across do not go down the middle "+
			"of it: fewer, or smaller", made.Flown.Holes.Count,
			made.Flown.Holes.Across)
	}
	return nil
}

// area is how much cloth is in it, summed over small squares. They are
// closer together at the head, where it spreads fastest.
func (made flownShape) area() float64 {
	total := 0.0
	var before [flownSquares + 1]maths.Vec
	for j := range flownSquares + 1 {
		down := float64(j) / flownSquares
		level := made.level(down * down)
		var row [flownSquares + 1]maths.Vec
		for i := range flownSquares + 1 {
			row[i] = made.place(level, down*down, 2*float64(i)/flownSquares-1)
		}
		for i := 1; i <= flownSquares && j > 0; i++ {
			one, other := row[i].Sub(before[i-1]), row[i-1].Sub(before[i])
			total += one.Cross(other).Len() / 2
		}
		before = row
	}
	return total
}

// measure keeps how far it is down the middle, and how far round, so that a
// place can be found by its distance along the cloth.
func (made *flownShape) measure() {
	turn := made.turn()
	last := made.head
	for i := range flownSteps + 1 {
		down := float64(i) / flownSteps
		level := made.level(down * down)
		here := made.place(level, down*down, 0)
		run := 0.0
		if i > 0 {
			run = made.runs[i-1] + here.Sub(last).Len()
		}
		made.runs = append(made.runs, run)
		made.girths = append(made.girths, level.half*turn/math.Sin(turn))
		last = here
	}
}

// turn is how far the arc of a level turns from its middle to its edge.
func (made flownShape) turn() float64 {
	return 2 * math.Atan(2*made.sort.full)
}

// shoulder is how far an edge stands out, so far down: nought at the head
// and at the corner, and one where it is widest.
func (made flownShape) shoulder(down float64) float64 {
	peak := made.sort.head / (1 + made.sort.head)
	curve := func(at float64) float64 {
		return math.Pow(at, made.sort.head) * (1 - at)
	}
	return curve(down) / curve(peak)
}

// edge is where the luff, nought, or the leech, one, is so far down.
func (made flownShape) edge(which int, down float64) maths.Vec {
	corner := [2]maths.Vec{made.tack, made.clew}[which]
	out := made.sort.out[which] * made.spread * made.shoulder(down)
	fore := made.sort.fore[which] * made.tall * math.Sin(math.Pi*down)
	return made.head.Add(corner.Sub(made.head).Scale(down)).
		Add(made.across.Scale(out * float64(2*which-1))).
		Add(made.lee.Scale(fore))
}

// level is the level so far down.
func (made flownShape) level(down float64) flownLevel {
	luff, leech := made.edge(0, down), made.edge(1, down)
	line := leech.Sub(luff)
	one := flownLevel{middle: luff.Add(line.Scale(.5)), way: made.across,
		half: line.Len() / 2}
	if one.half > sailStep {
		one.way = line.Unit()
	}
	one.out = one.way.Cross(made.up).Unit()
	if one.out.Dot(made.lee) < 0 {
		one.out = one.out.Neg()
	}
	return one
}

// place is a place on a level: minus one at the luff, one at the leech. The
// cloth is an arc between them, whose last part folds in.
func (made flownShape) place(level flownLevel, down, over float64) maths.Vec {
	turn := made.turn()
	radius := level.half / math.Sin(turn)
	sine, cosine := math.Sincos(turn * over)
	x, y := radius*sine, radius*(cosine-math.Cos(turn))
	if level.half > 0 {
		x -= made.sort.skew * (level.half - x*x/level.half)
	}
	side := 0
	if over > 0 {
		side = 1
	}
	fold := max(0, math.Abs(over)-1+flownCurled) / flownCurled
	in := made.sort.curl[side] * level.half * fold * fold *
		math.Sin(math.Pi*down)
	x -= math.Copysign(in, over)
	y -= in / 2
	hang := max(0, down-flownSkirted) / (1 - flownSkirted)
	low := made.skirt() * 2 * level.half * (1 - over*over) * hang * hang
	return level.middle.Add(level.way.Scale(x)).Add(level.out.Scale(y)).
		Sub(made.up.Scale(low))
}

// skirt is how far the foot hangs, as a share of its width.
func (made flownShape) skirt() float64 {
	if made.Flown.Skirt != 0 {
		return made.Flown.Skirt
	}
	return flownSkirt
}

// long is how long the cloth is down its middle.
func (made flownShape) long() float64 { return made.runs[flownSteps] }

// step is where a height falls among the places kept: the one before it, and
// how far on to the next.
func (made flownShape) step(v float64) (int, float64) {
	run := (1 - v) * made.long()
	at, _ := slices.BinarySearch(made.runs, run)
	at = min(max(at, 1), flownSteps)
	before, after := made.runs[at-1], made.runs[at]
	return at - 1, min(max((run-before)/(after-before), 0), 1)
}

// down is how far down from the head a height is, along the straight lines
// to the corners.
func (made flownShape) down(v float64) float64 {
	at, on := made.step(v)
	share := (float64(at) + on) / flownSteps
	return share * share
}

// girth is half the way round it at a height.
func (made flownShape) girth(v float64) float64 {
	at, on := made.step(v)
	return made.girths[at] + (made.girths[at+1]-made.girths[at])*on
}

// metric is a place's distance from the middle of the cloth, and down from
// its head, in metres along the cloth.
func (made flownShape) metric(spot sailSpot) (x, y float64) {
	return (2*spot.s - 1) * made.girth(spot.v), (1 - spot.v) * made.long()
}

// spotted is the place at so many metres from the middle and down.
func (made flownShape) spotted(x, y float64) sailSpot {
	v := min(max(1-y/made.long(), 0), 1)
	over := min(max(x/max(made.girth(v), sailStep), -1), 1)
	return sailSpot{(1 + over) / 2, v}
}

// at is where the cloth is: how far from the luff, and how far up the middle
// from the foot, as shares.
func (made flownShape) at(s, v float64) maths.Vec {
	down := made.down(v)
	level := made.level(down)
	return made.place(level, down, 2*s-1).
		Add(level.out.Scale(made.puffed(s, v)))
}

// puffed is the small unevenness of it: each cloth full between its seams,
// and creases out of the corners, which carry the load.
func (made flownShape) puffed(s, v float64) float64 {
	off := 0.0
	if made.Cut == "cross" {
		off = made.Panel * flownPuff *
			math.Abs(math.Sin(math.Pi*made.seamed(s, v)))
	}
	x, y := made.metric(sailSpot{s, v})
	wide, long := made.girths[flownSteps], made.long()
	for _, corner := range [][2]float64{{0, 0}, {-wide, long}, {wide, long}} {
		off += rucked(x-corner[0], y-corner[1], flownCrease, flownCreased)
	}
	return off
}

// seamed is a place's number among cross-cut cloths, a whole one at each
// seam. The cloths run square to the edges and meet down the middle, so a
// seam falls toward the middle where the sail widens, and rises where it
// narrows.
func (made flownShape) seamed(s, v float64) float64 {
	low, high := max(v-flownSlope, 0), min(v+flownSlope, 1)
	under, over := made.girth(low), made.girth(high)
	// half the slope of the girth squared, which is even up to the head,
	// where the girth itself starts straight out
	lean := (under*under - over*over) / (2 * (high - low) * made.long())
	from := 2*s - 1
	return ((1-v)*made.long() - lean*(1-from*from)/2) / made.Panel
}

// facing is the way out of the lee side at a place.
func (made flownShape) facing(s, v float64) maths.Vec {
	s = min(max(s, sailStep), 1-sailStep)
	v = min(max(v, sailStep), 1-flownTop)
	aft := made.at(s+sailStep, v).Sub(made.at(s-sailStep, v))
	up := made.at(s, v+sailStep).Sub(made.at(s, v-sailStep))
	return aft.Unit().Cross(up.Unit()).Unit().Scale(made.hand)
}

// box is the box it flies in.
func (made flownShape) box() maths.Box {
	first := made.at(0, 0)
	box := maths.NewBox(first, first)
	for i := range flownSquares + 1 {
		for j := range flownSquares + 1 {
			p := made.at(float64(i)/flownSquares, float64(j)/flownSquares)
			box = enclosing(box, maths.NewBox(p, p))
		}
	}
	margin := maths.V(flownMargin, flownMargin, flownMargin)
	return maths.NewBox(box.Min.Sub(margin), box.Max.Add(margin))
}

// widest is its widest level, and how far up that is.
func (made flownShape) widest() (flownLevel, float64) {
	var wide flownLevel
	up := 0.0
	for i := range flownSteps + 1 {
		v := float64(i) / flownSteps
		if level := made.level(made.down(v)); level.half > wide.half {
			wide, up = level, v
		}
	}
	return wide, up
}

// edgeLong is how long the luff, nought, or the leech, one, is.
func (made flownShape) edgeLong(which int) float64 {
	last, long := made.at(float64(which), 0), 0.0
	for i := range flownSteps {
		here := made.at(float64(which), float64(i+1)/flownSteps)
		long += here.Sub(last).Len()
		last = here
	}
	return long
}

// chosen says what was worked out from the corners and the area, for an
// author who has only words to go by.
func (made flownShape) chosen() string {
	wide, up := made.widest()
	low, box := made.at(.5, 0), made.box()
	return fmt.Sprintf("%s spinnaker of %.0f square metres. it chose: luff "+
		"%.1f m, leech %.1f, down the middle %.1f; widest %.1f m from edge to "+
		"edge, %.2f of the way up, and %.1f deep there; the middle of the "+
		"foot is at [%.2f, %.2f, %.2f]; it fills [%.1f, %.1f, %.1f] to "+
		"[%.1f, %.1f, %.1f]", made.Flown.Sort, made.Flown.Area,
		made.edgeLong(0), made.edgeLong(1), made.long(), 2*wide.half, up,
		2*wide.half*made.sort.full, low.X, low.Y, low.Z, box.Min.X, box.Min.Y,
		box.Min.Z, box.Max.X, box.Max.Y, box.Max.Z)
}
