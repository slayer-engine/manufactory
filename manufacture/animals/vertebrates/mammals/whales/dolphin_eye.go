package whales

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A dolphin's eye is a ball mostly under skin: a heavy lid over it, a thin one
// under it, and between them an opening longer than it is high. Everything
// here is in the ball's own radius, looking in along the way the eye looks:
// u forward, v up and w out. Chosen by eye, but for what is said otherwise.
const (
	lidLong  = .84  // half the opening's length
	lidHigh  = .47  // how far the upper lid stands over the middle
	lidLow   = .27  // and the lower one under it
	lidTilt  = .13  // how far the front corner hangs, as a slope
	lidShut  = -.13 // where the two meet when the eye is shut
	lidOver  = 1.13 // the skin over the ball, from the ball's middle
	lidHeavy = .07  // how far the upper lid's swelling lies above that
	lidSwell = .95  // how gradually it runs into the head
	lidFloor = .93  // how deep the opening is cut, out of sight in the ball
	lidEdge  = .09  // how round a lid's edge is
	lidFar   = 3.2  // from the ball's middle, past which there is no lid
	eyeSunk  = .82  // how far in the ball's middle lies
)

// The folds of the lids: how far off the opening each lies, how wide it is and
// how deep.
const (
	foldAbove = .37
	foldBelow = .30
	foldWide  = .23
	foldDeep  = .065
	foldLess  = .5   // the lower one's depth, of the upper's
	foldEnds  = 1.35 // how far to each side they run
)

// eyeAt is a point of the head in the eye's own places, on whichever side.
func (made *dolphinShape) eyeAt(p maths.Vec) maths.Vec {
	from := maths.V(p.X, p.Y, math.Abs(p.Z)).Sub(made.eye).
		Scale(1 / (made.form.Eye.Radius * made.unit))
	u, v := from.Dot(made.eyeFore), from.Dot(made.eyeUp)
	return maths.V(u-lidTilt*v, v+lidTilt*u, from.Dot(made.eyeOut))
}

// lidLines is where the edges of the upper and lower lid are at a place along
// the opening, and where they meet when it is shut.
func lidLines(u float64) (upper, lower, meet float64) {
	bow := math.Max(0, 1-(u/lidLong)*(u/lidLong))
	return lidHigh * bow, -lidLow * bow, lidShut * bow
}

// lidGap is about how far a place is outside the opening of the eye.
func lidGap(u, v float64) float64 {
	upper, lower, _ := lidLines(u)
	past := math.Abs(u) - lidLong
	if past > 0 {
		return math.Hypot(past, v)
	}
	return math.Max(math.Max(v-upper, lower-v), past)
}

// lids is what the eye does to the skin at a point of the head: how far the
// point is outside the skin that lies over the ball, how far it is inside the
// opening, and how deep in a fold; the first two in metres.
func (made *dolphinShape) lids(p maths.Vec) (over, open, fold float64) {
	radius := made.form.Eye.Radius * made.unit
	at := made.eyeAt(p)
	far := at.Len()
	if far > lidFar {
		return (far - lidOver) * radius, -lidFar * radius, 0
	}
	heavy := maths.V(at.X, at.Y-lidHeavy, at.Z)
	over = (heavy.Len() - lidOver) * radius
	gap := lidGap(at.X, at.Y)
	open = math.Min(-gap, math.Min(far-lidFloor, at.Z)) * radius
	// a fold bows as the lid does, but further out to each side
	bow := math.Max(0, 1-(at.X/foldEnds)*(at.X/foldEnds))
	ends := orcaStep(.15, .6, bow) * orcaStep(0, .3, at.Z)
	fold = ends * math.Max(orcaSlit(at.Y-(lidHigh+foldAbove)*bow, foldWide),
		foldLess*orcaSlit(at.Y+(lidLow+foldBelow)*bow, foldWide))
	return over, open, fold
}

// How a lid goes over the ball: the skin beyond its edge follows it less and
// less over this many radians, and not at all this far from the ball.
const (
	lidFollows = .95
	lidReach   = 2.5
)

// lidPoint is a point of the skin that goes with a lid: how far it turns about
// the line through the eye's corners when the eye shuts, in radians.
type lidPoint struct {
	index int
	angle float64
}

// lidPoints is every point of the skin that moves when an eye shuts.
func (made *dolphinShape) lidPoints(rest []maths.Vec) []lidPoint {
	var moved []lidPoint
	for i, p := range rest {
		if p.X < made.corner.X-dolphinHeadBack*made.unit {
			continue
		}
		at := made.eyeAt(p)
		if at.Len() > lidReach || at.Z < 0 {
			continue
		}
		if angle := lidTurn(at); angle != 0 {
			moved = append(moved, lidPoint{i, angle})
		}
	}
	return moved
}

// lidTurn is how far a place turns when the eye shuts: the edges of both lids
// to where they meet, and the skin beyond them less.
func lidTurn(at maths.Vec) float64 {
	upper, lower, meet := lidLines(at.X)
	lift := func(v float64) float64 {
		return math.Atan2(v, math.Sqrt(math.Max(lidOver*lidOver-
			at.X*at.X-v*v, .01)))
	}
	high, low, shut := lift(upper), lift(lower), lift(meet)
	stands, turns := math.Atan2(at.Y, at.Z), 0.
	switch {
	case stands > high:
		turns = (shut - high) * orcaStep(lidFollows, 0, stands-high)
	case stands < low:
		turns = (shut - low) * orcaStep(lidFollows, 0, low-stands)
	default:
		turns = shut - stands
	}
	return turns * orcaStep(lidReach, .6*lidReach, at.Len())
}

// shutBy is how far a point of the lids has moved, at rest, with its eye shut
// so far.
func (made *dolphinShape) shutBy(p maths.Vec, angle float64) maths.Vec {
	side := math.Copysign(1, p.Z)
	from := maths.V(p.X, p.Y, side*p.Z).Sub(made.eye)
	hinge := made.eyeFore.Sub(made.eyeUp.Scale(lidTilt)).Unit()
	by := maths.Rotation(hinge, -angle).Out(from).Sub(from)
	return maths.V(by.X, by.Y, side*by.Z)
}

// The colours round an eye: dark skin close about it with a firm edge, a
// little paler on the lids themselves so that they are seen, and wet flesh on
// the inside of their edges.
const (
	eyeRingLong = 1.72 // half the length of the dark
	eyeRingHigh = 1.12 // and half its height
	eyeRingUp   = .10  // how far its middle lies above the eye's
	eyeRingSoft = .055 // of its size
	eyeLidPale  = .13  // of the way to grey, on the lids
)

// eyeFlesh is the inside of a lid's edge: dark, and a little pink.
var eyeFlesh = maths.RGB(.095, .062, .056)

// eyed lays the skin round an eye over the colour of the head.
func (paint dolphinPaint) eyed(at spot, colour maths.Light) maths.Light {
	shape, colours := paint.shape, paint.shape.form.Colours
	place := shape.eyeAt(at.p)
	if place.Len() > lidFar {
		return colour
	}
	gap := lidGap(place.X, place.Y)
	dark := orcaMix(paint.dark(colours.Stripe), colours.Rear,
		eyeLidPale*orcaStep(foldAbove, .1, gap))
	ring := math.Hypot(place.X/eyeRingLong, (place.Y-eyeRingUp)/eyeRingHigh) +
		.08*paint.cloud(at.p, 60)
	colour = orcaMix(colour, dark,
		orcaStep(1+eyeRingSoft, 1-eyeRingSoft, ring))
	_, _, fold := shape.lids(at.p)
	colour = colour.Scale(1 - .45*fold)
	return orcaMix(colour, eyeFlesh, orcaStep(.02, -.05, gap))
}

// dolphinIris is the colour of an eyeball. In daylight a flap of the iris
// comes down over the middle of a dolphin's pupil and leaves a crescent with
// its horns up, and in the brightest light only the ends of it: Herman and
// others 1975, and the review of cetacean eyes by Mass and Supin 2007.
type dolphinIris struct {
	iris, pupil maths.Light
	radius      float64
}

// The parts of an eye seen from in front, in the ball's radius. Chosen by eye.
const (
	irisEdge   = .70 // where the iris meets the white, which is brown here
	pupilLong  = .47 // half the pupil's length
	pupilHigh  = .30
	flapLong   = .36 // half the length of the flap over it
	flapHigh   = .34
	flapDrop   = .23 // how far over the pupil's middle the flap's is
	irisFibres = 90  // round the pupil
)

// At is the colour at a point of the ball, looking out along z.
func (eye dolphinIris) At(p maths.Vec) maths.Light {
	x, y := p.X/eye.radius, p.Y/eye.radius
	far := math.Hypot(x, y)
	around := (math.Atan2(y, x) + math.Pi) / (2 * math.Pi) * irisFibres
	fibre := noise.Hash2(irisFibres, int64(around), 0)*(1-math.Mod(around, 1)) +
		noise.Hash2(irisFibres, int64(around+1)%irisFibres, 0)*math.Mod(around, 1)
	pale := (.8 - .3*orcaStep(.3, irisEdge, far)) *
		(1 + .3*(fibre-.5)*orcaStep(.2, .5, far))
	colour := orcaMix(eye.iris.Scale(pale), eye.iris.Scale(.2),
		orcaSlit(far-irisEdge, .10))
	colour = orcaMix(colour, eyeFlesh.Scale(.8),
		orcaStep(irisEdge+.02, irisEdge+.12, far))
	pupil := orcaStep(1.12, .9, math.Hypot(x/pupilLong, (y+.02)/pupilHigh))
	flap := orcaStep(1.1, .9, math.Hypot(x/flapLong, (y-flapDrop)/flapHigh))
	return orcaMix(colour, eye.pupil, pupil*(1-flap))
}
