package visage

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// shaped is the usual eye made one person's, for the left side: where its
// globe is, where the corners are, and how the lids stand on it.
func (eye eyeSculpt) shaped(all map[string]float64,
	usual map[string]*Control,
) eyeSculpt {
	more := func(name string) float64 { return all[name] - usual[name].Usual }
	made := eye
	made.Globe.At[0] += more("pupils") / 2
	made.Globe.At[2] += more("eye-depth")
	made.Margin = make([][2]float64, len(eye.Margin))
	half := len(eye.Margin) / 2
	outer, inner := eye.Margin[0], eye.Margin[half]
	// the corners are placed on the head, and the globe behind them
	newOuter := outer[0] + more("outer-corners")/2 - more("pupils")/2
	newInner := inner[0] + more("inner-corners")/2 - more("pupils")/2
	rise := math.Tan(all["eye-tilt"]*maths.Degree) * (newOuter - newInner)
	level := (outer[1] + inner[1]) / 2
	up := all["upper-lid"] / usual["upper-lid"].Usual
	down := all["lower-lid"] / usual["lower-lid"].Usual
	for i, at := range eye.Margin {
		along := (at[0] - inner[0]) / (outer[0] - inner[0])
		off := at[1] - mix(inner[1], outer[1], along)
		if off > 0 {
			// a lid that hoods falls most toward the temple
			off *= up * (1 - .30*all["age-brow"]*maths.Smooth(.2, .9, along))
		} else {
			off *= down
		}
		made.Margin[i] = [2]float64{mix(newInner, newOuter, along),
			level + rise*(along-.5) + off}
	}
	// a corner further from the globe lies further back
	made.Corners[0] -= .7 * max(0, newOuter-outer[0])
	made.Corners[1] -= .3 * max(0, inner[0]-newInner)
	return made
}

// lidShares are how much of a lid's own move each ring outside its edge
// takes, from the fold's outside in.
type lidShares [outerRing + 1]float64

// The shares when one person's lids become another's; when an upper lid is
// raised, and goes in under its fold; when it comes down, and draws the skin
// out of the fold after it; and when the lower lid moves.
var (
	lidShare   = lidShares{2: .12, 3: .40, 4: .72, 5: .92, 6: 1}
	raiseShare = lidShares{2: .32, 3: .72, 4: .86, 5: .95, 6: 1}
	fallShare  = lidShares{2: .04, 3: .15, 4: .55, 5: .84, 6: 1}
	lowerShare = lidShares{4: .58, 5: .88, 6: 1}
)

// depthShare is how much of the way ahead or back that its globe stands each
// ring goes: the lid lies on the eye, and the fold hangs from the bone.
var depthShare = lidShares{2: .3, 3: .55, 4: .85, 5: 1, 6: 1}

// carried is how far a ring goes because its globe stands elsewhere.
func (eye eyeSculpt) carried(to eyeSculpt, ring int) maths.Vec {
	shift := to.Globe.At.vec().Sub(eye.Globe.At.vec())
	if ring <= outerRing {
		shift.Z *= depthShare[ring]
	}
	return shift
}

// rimShare is how much of what the brow does each ring of the upper lid takes:
// the fold hangs from the brow, and the lid itself does not.
var rimShare = lidShares{2: .6, 3: .3, 4: .1}

// boneShare is how much of what a person's own brow and socket are each ring
// of the upper lid takes, up and ahead: a low, heavy brow has a heavy fold.
var boneShare = lidShares{2: .7, 3: .45, 4: .15}

// rimMove is how far the rim of the eye's bone has the skin go over a place
// round the opening, from the moves of the handles on it.
func (made *shaper) rimMove(all moves, side, index int) maths.Vec {
	rims := [...]struct {
		at   int
		name string
	}{{0, "rim-side"}, {3, "rim-top-out"}, {5, "rim-top"}, {8, "rim-in"},
		{10, "rim-nose"}}
	for i, one := range rims[1:] {
		if index <= one.at {
			before := rims[i]
			share := float64(index-before.at) / float64(one.at-before.at)
			return mixed(*all.handle(made.number[before.name], side),
				*all.handle(made.number[one.name], side), share)
		}
	}
	return maths.Vec{}
}

// shapeEyes works both eyes' lids out, and what is being done to them, and
// adds them to the moves. Bones are the moves of the person at rest, and brows
// those that a face at rest has not, or none.
func (made *shaper) shapeEyes(all values, gone, bones, brows moves,
	doing [2]lids, looks maths.Vec,
) [2]eyeSculpt {
	usual := made.mould.file.Eye
	controls := theBookControls()
	var eyes, still [2]eyeSculpt
	for side := range eyes {
		still[side] = usual.shaped(all[side], controls)
		eyes[side] = still[side].held(doing[side], looks, side)
	}
	first := 2 * len(made.handles)
	for i, one := range made.driven {
		if one.feature != "eye" {
			continue
		}
		eye := eyes[one.side]
		by := usual.carried(eye, one.ring)
		by = by.Add(usual.lidMove(still[one.side], one.ring, one.index,
			lidShare))
		by = by.Add(foldMove(all[one.side], one.ring, one.index,
			len(usual.Margin), doing[one.side].Pad))
		rest := made.rest[first+i]
		if one.side == right {
			rest = flipped(rest)
		}
		at := rest.Add(by).Sub(eye.Globe.At.vec())
		by = by.Add(still[one.side].lidTurn(eye, one.ring, one.index, at))
		if one.ring < outerRing {
			bone := made.rimMove(bones, one.side, one.index)
			by = by.Add(maths.V(0, bone.Y, bone.Z).Scale(boneShare[one.ring]))
		}
		if one.side == right {
			by = flipped(by)
		}
		if brows != nil && one.ring < outerRing {
			by = by.Add(made.rimMove(brows, one.side, one.index).
				Scale(rimShare[one.ring]))
		}
		gone[first+i] = by
	}
	return eyes
}

// held is an eye whose lids are doing something, and which looks some way.
func (eye eyeSculpt) held(doing lids, looks maths.Vec, side int) eyeSculpt {
	if doing == (lids{}) && looks == (maths.Vec{}) {
		return eye
	}
	made := eye
	made.shut = doing.Shut
	made.Globe.gaze = looks
	if side == right {
		made.Globe.gaze = flipped(looks)
	}
	count, goes := len(eye.Margin), eye.goes()
	made.Margin = slices.Clone(eye.Margin)
	for i := count / 2; i < count; i++ {
		made.Margin[i][1] += doing.Lift * goes[i]
	}
	for i := 1; i < count/2; i++ {
		up := eye.Margin[i][1] + doing.Raise*goes[i]
		low := made.lowerAt(eye.Margin[i][0])
		made.Margin[i][1] = mix(max(up, low), low, doing.Shut)
	}
	return made
}

// goes is the share of a lid's move that each place of the eye's edge takes.
// The corners stay, and any other place goes by how far it stands from the
// straight way between them: so a lid keeps its form, and never ripples.
func (eye eyeSculpt) goes() []float64 {
	count := len(eye.Margin)
	outer, inner := eye.Margin[0], eye.Margin[count/2]
	made := make([]float64, count)
	for i, at := range eye.Margin {
		along := (at[0] - inner[0]) / (outer[0] - inner[0])
		made[i] = math.Abs(at[1] - mix(inner[1], outer[1], along))
	}
	for _, lid := range [...][]float64{made[:count/2], made[count/2:]} {
		most := slices.Max(lid)
		for i := range lid {
			lid[i] /= most
		}
	}
	return made
}

// lowerAt is how high the lower lid's edge is at a place across the eye.
func (eye eyeSculpt) lowerAt(across float64) float64 {
	count := len(eye.Margin)
	for i := count / 2; i < count; i++ {
		from, to := eye.Margin[i], eye.Margin[(i+1)%count]
		if across <= to[0] {
			return mix(from[1], to[1], (across-from[0])/(to[0]-from[0]))
		}
	}
	return eye.Margin[0][1]
}

// lidRooms are how far over the globe each ring of a lid lies at the least:
// the lid is as thick as this when it is drawn out over the eye.
var lidRooms = lidShares{3: 1.5, 4: 1.45, 5: 1.5}

// lidTurn is how far a place of the rings goes when a person's lids do
// something. At is where it is in the globe's own space before that.
func (eye eyeSculpt) lidTurn(to eyeSculpt, ring, index int,
	at maths.Vec,
) maths.Vec {
	shares := lowerShare
	if index > 0 && index < len(eye.Margin)/2 {
		shares = fallShare
		if to.Margin[index][1] > eye.Margin[index][1] {
			shares = raiseShare
		}
	}
	by := eye.lidMove(to, ring, index, shares)
	if ring >= outerRing || lidRooms[ring] == 0 {
		return by
	}
	// the skin rides over the globe and never goes through it
	room := lidRooms[ring]
	under := func(ball globe, at maths.Vec) float64 {
		return max(0, ball.ahead(at.X, at.Y, room)-at.Z)
	}
	by.Z += under(to.Globe, at.Add(by)) - under(eye.Globe, at)
	return by
}

// lidMove is how far a place of the rings goes in the globe's own space when
// one eye's lids become another's.
func (eye eyeSculpt) lidMove(to eyeSculpt, ring, index int,
	shares lidShares,
) maths.Vec {
	switch ring {
	case innerRing:
		return to.inner(index).Sub(eye.inner(index))
	case behindRing:
		return to.behind(index).Sub(eye.behind(index))
	}
	if ring > behindRing {
		step := ring - behindRing - 1
		return to.bag(step, index).Sub(eye.bag(step, index))
	}
	return to.outer(index).Sub(eye.outer(index)).Scale(shares[ring])
}

// foldMove is what the numbers of the fold and of the flesh under the eye do
// to a place of the rings, on the left. Pad is how much fuller it is under
// the eye than the person has it.
func foldMove(all map[string]float64, ring, index, count int,
	pad float64,
) maths.Vec {
	sine, cosine := math.Sincos(2 * math.Pi * float64(index) / float64(count))
	above, below := maths.Smooth(.05, .6, sine), maths.Smooth(.05, .7, -sine)
	outward := maths.Smooth(-.5, .8, cosine)
	shows, deep := all["lid-fold"], all["fold-depth"]
	without, hoods := max(0, -deep), all["age-brow"]
	deeper := max(0, deep)
	var by maths.Vec
	switch ring {
	case 2: // the edge of the fold that hangs over
		by = maths.V(0, shows-1.3*without-2.6*hoods*outward,
			-.1*shows+.2*without+.5*deeper+.5*hoods*outward)
	case 3: // the bottom of the fold
		by = maths.V(0, .9*shows-.8*without-1.6*hoods*outward,
			3*without-1.1*deeper+.4*hoods*outward)
	case 4:
		by = maths.V(0, .45*shows, 1.7*without)
	case 5:
		by = maths.V(0, .1*shows, .5*without)
	}
	by = by.Scale(above)
	full, sags := all["under-eye"]+pad, all["age-eyes"]
	switch ring {
	case 4:
		by = by.Add(maths.V(0, -1.2*sags, .9*full+.7*sags).Scale(below))
	case 5:
		by = by.Add(maths.V(0, -.8*sags, .5*full).Scale(below))
	case 6:
		by = by.Add(maths.V(0, -.5*sags, 0).Scale(below))
	}
	return by.Add(innerFold(all["inner-fold"], ring, index, count))
}

// innerFold is the small fold that comes down from the upper lid over the
// inner corner, where somebody has one.
func innerFold(share float64, ring, index, count int) maths.Vec {
	if share == 0 || ring > outerRing || ring < skinRings-2 {
		return maths.Vec{}
	}
	const middle, wide = .455, .07 // round the opening, and how far each way
	off := (float64(index)/float64(count) - middle) / wide
	near := share * math.Exp(-off*off)
	return maths.V(-.4, -1.5, 1.9).Scale(near)
}

// theBookControls are the controls by name. The book is always read by the
// time an eye is shaped.
func theBookControls() map[string]*Control {
	made, err := theBook()
	if err != nil {
		return nil
	}
	return made.Controls
}
