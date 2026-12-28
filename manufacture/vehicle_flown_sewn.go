package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths/noise"
)

// How a spinnaker's cloths are laid out in faces, in metres unless it says
// otherwise.
const (
	flownFace  = .24 // the longest side of a face
	flownRows  = 4   // faces up one cross-cut cloth
	flownGore  = 5   // faces across a gore
	flownWall  = 4   // faces from a hole to the edge of its square
	flownRound = 64  // faces round a hole
	flownFirst = .12 // the first and the last hole, as shares down
	flownLast  = .93
	flownRim   = .045 // the doubled cloth round a hole
	flownThin  = .012 // a seam begins so far along, where many meet
	flownNear  = .002 // the share a seam's way is measured over
	flownSeam  = .05  // the lap of one cloth on the next
	flownTone  = .018 // how much darker each tone of cloth is than the last
	// flownThrough is the light two cloths let through, of what one does.
	flownThrough = .5
	// flownGloss is a cloth that is nearly matt. Cotton has .12; at .28 a
	// spinnaker mirrored the sky at its edges, and read as plastic.
	flownGloss = .04
)

// flownPiles are the cloths by colour and tone, and what is sewn over them:
// on the body, and on the crown.
type flownPiles struct {
	body, crown []sailPile
	over        [2]sailPile
}

// sewnOver is where a seam, tape or patch goes. It is of the cloth that it
// lies on, for a red seam on a black crown glows like a wire.
func (piles *flownPiles) sewnOver(crown bool) *sailPile {
	if crown {
		return &piles.over[1]
	}
	return &piles.over[0]
}

// both lays the same thing on both sides.
func (made flownShape) both(pile *sailPile, rows, columns int,
	where func(row, column float64) (sailSpot, float64)) {
	for _, side := range []float64{1, -1} {
		pile.laid(made, side, rows, columns, where)
	}
}

// faces is how many faces go to a length.
func (made flownShape) faces(long float64) int {
	return max(2, int(math.Ceil(long/flownFace)))
}

// cloth is where a cloth goes: with the crown or the body, in one of a few
// tones picked by its number and side.
func (piles *flownPiles) cloth(crown bool, seed uint64, number,
	side int) *sailPile {
	tone := int(noise.Hash2(seed, int64(number), int64(side+3)) * sailTones)
	if crown {
		return &piles.crown[tone]
	}
	return &piles.body[tone]
}

// sewn lays every cloth, seam, tape and patch of it.
func (made flownShape) sewn(seed uint64) flownPiles {
	piles := flownPiles{body: make([]sailPile, sailTones),
		crown: make([]sailPile, sailTones)}
	if made.Cut == "cross" {
		made.crossed(&piles, seed)
	} else {
		made.gores(&piles, seed)
	}
	if made.Flown.Holes != nil {
		made.holed(&piles)
	}
	made.taped(&piles)
	if made.Patch > 0 {
		made.patched(&piles)
	}
	return piles
}

// crownEnds is how far up the crown ends, at the edges and at the middle.
func (made flownShape) crownEnds() (edge, middle float64) {
	if made.Cut != "cross" {
		return 1 - made.crownDown(), 1 - made.crownDown()
	}
	last := func(s float64) float64 {
		return 1 - risen(made.crowned(), func(down float64) float64 {
			return made.seamed(s, 1-down)
		})
	}
	return last(0), last(.5)
}

// crowned is the number of the seam that a cross-cut crown ends at.
func (made flownShape) crowned() float64 {
	return math.Ceil(made.crownDown() * made.long() / made.Panel)
}

// crownDown is how far down the crown goes, as a share of the middle.
func (made flownShape) crownDown() float64 {
	if made.Flown.CrownDown != 0 {
		return made.Flown.CrownDown
	}
	return flownCrown
}

// band is half the width of the strip the holes are in at a height, as a
// share of the girth. At the head it narrows with the sail.
func (made flownShape) band(v float64) float64 {
	const narrowest = .25
	if made.Flown.Holes == nil {
		return 0
	}
	return min(made.strip()/max(made.girth(v), sailStep), narrowest)
}

// strip is half the width of the strip the holes are in, in metres.
func (made flownShape) strip() float64 {
	return made.Flown.Holes.Across/2 + flownHoleWalls
}

// halves are the two halves of a cross-cut spinnaker, luff first, either
// side of its middle seam or of its strip.
func (made flownShape) halves() [2]sailField {
	var fields [2]sailField
	for i := range fields {
		side := float64(2*i - 1)
		one := &fields[i]
		one.over = func(along, across float64) sailSpot {
			v := 1 - across
			band := made.band(v)
			return sailSpot{(1 + side*(band+(1-band)*along)) / 2, v}
		}
		one.least, one.most = math.Inf(1), math.Inf(-1)
		for step := range flownSquares + 1 {
			along := float64(step) / flownSquares
			low, high := one.over(along, 0), one.over(along, 1)
			one.least = min(one.least, made.seamed(low.s, low.v))
			one.most = max(one.most, made.seamed(high.s, high.v))
		}
	}
	return fields
}

// crossed lays the cloths of a cross-cut spinnaker, and their seams.
func (made flownShape) crossed(piles *flownPiles, seed uint64) {
	wide, _ := made.widest()
	columns := made.faces(wide.half * made.turn() / math.Sin(made.turn()))
	lap := flownSeam / made.Panel
	for side, field := range made.halves() {
		seam := func(number, along float64) sailSpot {
			return field.over(along, risen(number, func(across float64) float64 {
				spot := field.over(along, across)
				return made.seamed(spot.s, spot.v)
			}))
		}
		first := int(math.Floor(field.least))
		for number := first; float64(number) < field.most; number++ {
			crown := float64(number) < made.crowned()
			made.both(piles.cloth(crown, seed, number, side), flownRows, columns,
				func(row, column float64) (sailSpot, float64) {
					return seam(float64(number)+row, column), sailThick / 2
				})
			made.both(piles.sewnOver(crown), 1, columns,
				func(row, column float64) (sailSpot, float64) {
					return seam(float64(number)+(row-.5)*lap, column),
						sailThick/2 + sailLap
				})
		}
	}
}

// gores lays a radial spinnaker: gores that open down from the head as far
// as its crown, and under them gores that open from each clew to the middle.
func (made flownShape) gores(piles *flownPiles, seed uint64) {
	waist := 1 - made.crownDown()
	half := int(math.Ceil(made.girth(waist) / made.Panel))
	rows := made.faces((1 - waist) * made.long())
	line := func(gore, down float64) sailSpot {
		return sailSpot{gore / float64(2*half), 1 - (1-waist)*down}
	}
	for gore := range 2 * half {
		made.both(piles.cloth(true, seed, gore, 0), rows, flownGore,
			func(row, column float64) (sailSpot, float64) {
				return line(float64(gore)+column, row), sailThick / 2
			})
		made.stitched(piles.sewnOver(true), func(along float64) sailSpot {
			return line(float64(gore), along)
		})
	}
	made.stitched(piles.sewnOver(false), func(along float64) sailSpot {
		return line(float64(2*half)*along, 1)
	})
	made.stitched(piles.sewnOver(false), func(along float64) sailSpot {
		return sailSpot{.5, waist * along}
	})
	for side := range 2 {
		made.quartered(piles, seed, side, waist)
	}
}

// quartered lays the gores out of one clew: up to the waist, and then down
// the middle to the foot.
func (made flownShape) quartered(piles *flownPiles, seed uint64, side int,
	waist float64) {
	hand := float64(2*side - 1)
	over := math.Ceil(made.girth(waist) / made.Panel / 1.6)
	below := math.Ceil(waist * made.long() / made.Panel / 1.6)
	line := func(gore, out float64) sailSpot {
		x, v := hand*(1-gore/over), waist
		if gore > over {
			x, v = 0, waist*(1-(gore-over)/below)
		}
		return sailSpot{(1 + hand + (x-hand)*out) / 2, v * out}
	}
	rows := made.faces(math.Hypot(made.girth(waist), waist*made.long()))
	for gore := range int(over + below) {
		made.both(piles.cloth(false, seed, gore, side+1), rows, flownGore,
			func(row, column float64) (sailSpot, float64) {
				return line(float64(gore)+column, row), sailThick / 2
			})
		if gore > 0 {
			made.stitched(piles.sewnOver(false), func(along float64) sailSpot {
				return line(float64(gore), along)
			})
		}
	}
}

// stitched lays a seam's lap along a line on the cloth, as wide all along.
func (made flownShape) stitched(pile *sailPile,
	line func(along float64) sailSpot) {
	from, fromDown := made.metric(line(flownThin))
	to, toDown := made.metric(line(1))
	steps := made.faces(math.Hypot(to-from, toDown-fromDown))
	made.both(pile, steps, 1, func(row, column float64) (sailSpot, float64) {
		along := flownThin + (1-flownThin)*row
		before, beforeDown := made.metric(line(max(along-flownNear, 0)))
		after, afterDown := made.metric(line(min(along+flownNear, 1)))
		x, y := after-before, afterDown-beforeDown
		half := (column - .5) * flownSeam / math.Hypot(x, y)
		at, down := made.metric(line(along))
		return made.spotted(at-y*half, down+x*half), sailThick/2 + sailLap
	})
}

// taped lays the doubled cloth along the two edges and the foot, and down
// the middle of a cross-cut one, or either side of its holes.
func (made flownShape) taped(piles *flownPiles) {
	const off = sailThick/2 + 1.6*sailLap
	edge, middle := made.crownEnds()
	for i, ends := range [][2]float64{{0, edge}, {edge, 1}} {
		many := made.faces((ends[1] - ends[0]) * made.long())
		for _, side := range []float64{0, 1} {
			made.both(piles.sewnOver(i == 1), many, 1,
				func(row, column float64) (sailSpot, float64) {
					v := ends[0] + (ends[1]-ends[0])*row
					in := column * min(sailTape/2/max(made.girth(v), sailStep),
						.25)
					return sailSpot{math.Abs(side - in), v}, off
				})
		}
	}
	made.both(piles.sewnOver(false), 1, 2*made.faces(made.girths[flownSteps]),
		func(row, column float64) (sailSpot, float64) {
			return sailSpot{column, row * sailTape / made.long()}, off
		})
	if made.Cut != "cross" {
		return
	}
	sides := []float64{-1, 1}
	if made.Flown.Holes == nil {
		sides = sides[1:] // with no strip the two are one
	}
	for _, side := range sides {
		made.stitched(piles.sewnOver(true), func(along float64) sailSpot {
			v := 1 - (1-middle)*along
			return sailSpot{(1 + side*made.band(v)) / 2, v}
		})
		made.stitched(piles.sewnOver(false), func(along float64) sailSpot {
			// a seam begins a little along, and this one is to reach the foot
			v := middle * max(along-flownThin, 0) / (1 - flownThin)
			return sailSpot{(1 + side*made.band(v)) / 2, v}
		})
	}
}

// patched lays the doubled cloths in the three corners, the largest
// undermost.
func (made flownShape) patched(piles *flownPiles) {
	wide, long := made.girths[flownSteps], made.long()
	rows := max(6, int(math.Ceil(made.Patch/sailPatchStep)))
	for layer := range sailLayers {
		reach := made.Patch * float64(sailLayers-layer) / sailLayers
		off := sailThick/2 + sailLap*(2.8+.6*float64(layer))
		for _, hand := range []float64{-1, 1} {
			made.both(piles.sewnOver(false), rows, sailTurns,
				func(row, column float64) (sailSpot, float64) {
					sine, cosine := math.Sincos(math.Pi / 2 * column)
					v := reach * row * sine / long
					over := 1 - reach*row*cosine/wide
					return sailSpot{(1 + hand*over) / 2, v}, off
				})
		}
		made.both(piles.sewnOver(true), rows, 2*sailTurns,
			func(row, column float64) (sailSpot, float64) {
				return sailSpot{column, 1 - row*reach/long}, off
			})
	}
}

// hole is how far down the middle a hole is, in metres.
func (made flownShape) hole(number int) float64 {
	share := .5
	if made.Flown.Holes.Count > 1 {
		share = float64(number) / float64(made.Flown.Holes.Count-1)
	}
	return made.long() * (flownFirst + (flownLast-flownFirst)*share)
}

// roomy is whether the holes go down the middle, each in a square of its
// own, where the sail is wide enough for the strip.
func (made flownShape) roomy() bool {
	count := made.Flown.Holes.Count
	return made.band(1-flownFirst)*made.girth(1-flownFirst) >=
		made.strip()*(1-sailStep) &&
		float64(count)*2*made.strip() < made.hole(count-1)-made.hole(0)
}

// holed lays the strip down the middle: plain cloth, and round each hole a
// square with the hole cut out of it and its rim doubled.
func (made flownShape) holed(piles *flownPiles) {
	const off = sailThick / 2
	half := made.strip()
	_, middle := made.crownEnds()
	crown := (1 - middle) * made.long()
	strip := func(from, to float64, crowned bool) {
		if to <= from {
			return
		}
		made.both(piles.sewnOver(crowned), made.faces(to-from), flownWall,
			func(row, column float64) (sailSpot, float64) {
				v := 1 - (from+(to-from)*row)/made.long()
				return sailSpot{(1 + (2*column-1)*made.band(v)) / 2, v}, off
			})
	}
	plain := func(from, to float64) {
		strip(from, min(to, crown), true)
		strip(max(from, crown), to, false)
	}
	round := func(at, off float64, rows int, far func(way, row float64) float64) {
		made.both(piles.sewnOver(at < crown), rows, flownRound,
			func(row, column float64) (sailSpot, float64) {
				// the last is the first again, to the bit
				turn := 2 * math.Pi * math.Mod(column, 1)
				sine, cosine := math.Sincos(turn)
				out := far(1/max(math.Abs(sine), math.Abs(cosine)), row)
				return made.spotted(out*cosine, at+out*sine), off
			})
	}
	inner, from := made.Flown.Holes.Across/2, 0.0
	for number := range made.Flown.Holes.Count {
		at := made.hole(number)
		plain(from, at-half)
		round(at, off, flownWall, func(way, row float64) float64 {
			return inner + (half*way-inner)*row
		})
		round(at, off+sailLap, 1, func(_, row float64) float64 {
			return inner + flownRim*row
		})
		from = at + half
	}
	plain(from, made.long())
}

// flown builds a spinnaker: its cloths, and what is sewn over them.
func (spec vehiclePartSpec) flown(b *showcaseBuild) error {
	made, err := spec.Sail.flies()
	if err != nil {
		return err
	}
	piles := made.sewn(spec.Seed)
	to := sailSewer{build: b}
	crown := made.vehicleSail
	if made.Flown.Crown != nil {
		crown.Cloth = *made.Flown.Crown
	}
	for _, one := range []struct {
		name   string
		sail   vehicleSail
		cloths []sailPile
		over   sailPile
	}{{"spinnaker", made.vehicleSail, piles.body, piles.over[0]},
		{"spinnaker crown", crown, piles.crown, piles.over[1]}} {
		for i, cloth := range one.cloths {
			to.put(cloth, one.sail.sailLook(one.name, 1-flownTone*float64(i),
				flownGloss, spec.Seed))
		}
		// two cloths let through half of what one does, so against the light
		// every seam and patch is a dark line
		one.sail.Lit *= flownThrough
		to.put(one.over, one.sail.sailLook("doubled "+one.name, sailDoubled,
			flownGloss, spec.Seed))
	}
	return to.trouble
}
