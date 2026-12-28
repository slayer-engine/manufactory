package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// A limb is a carved thing that bends and swells at once: a pistol's stock,
// a chair's leg, a tiller. It is given as places along its middle, each with
// how far it reaches across z and how far the other way, and is carried
// through them smoothly and closed round at both ends.
const (
	limbSides  = 40
	limbSteps  = 14  // between two stations
	limbSquare = 2.5 // the superellipse of its section: a little square
)

// checkLimb refuses a limb that cannot be carried through its stations.
func (spec vehiclePartSpec) checkLimb() (maths.Box, error) {
	if len(spec.Limb) < 3 || len(spec.Limb) > 64 {
		return maths.Box{}, fmt.Errorf("a limb needs from 3 to 64 stations")
	}
	var bounds maths.Box
	for i, s := range spec.Limb {
		if !vehicleValues(s[:], 10000) || !vehicleDims(s[3], s[4]) {
			return maths.Box{}, fmt.Errorf("limb station %d is [x, y, z, half "+
				"width across z, half depth], and both halves are over nought", i+1)
		}
		if i > 0 && limbAt(s).Sub(limbAt(spec.Limb[i-1])).Len() < 1e-6 {
			return maths.Box{}, fmt.Errorf("limb stations %d and %d are one place", i, i+1)
		}
		reach := 1.15 * (1 + spec.Slack.proud()) * max(s[3], s[4])
		out := maths.V(reach, reach, reach)
		box := maths.NewBox(limbAt(s).Sub(out), limbAt(s).Add(out))
		if i == 0 {
			bounds = box
		}
		bounds = enclosing(bounds, box)
	}
	return bounds, spec.Slack.check()
}

// limbFine is how many times finer a limb is cut where its cloth is slack.
const limbFine = 3

// limbAt is where a limb's station stands.
func limbAt(s [5]float64) maths.Vec { return maths.V(s[0], s[1], s[2]) }

// limb is the part's limb on its own hand: the port one of a pair goes through
// the same stations seen in a mirror, as a beam's points do.
func (item vehiclePart) limb() bentSkin {
	spec := item.spec
	if item.hand < 0 {
		spec.Limb = slices.Clone(spec.Limb)
		for i := range spec.Limb {
			spec.Limb[i][0] = -spec.Limb[i][0]
		}
	}
	return spec.carved()
}

// carved is the limb's skin.
func (spec vehiclePartSpec) carved() bentSkin {
	stations := spec.Limb
	last := len(stations) - 1
	sides, steps := limbSides, limbSteps
	if spec.Slack != nil {
		sides, steps = limbFine*limbSides, limbFine*limbSteps
	}
	// what the first of a station's two halves lies along: z, or up if it is
	// said. A limb that turns to run along it is wrung there, so one that bends
	// in the plane of y and z says up: [1, 0, 0].
	across := maths.V(0, 0, 1)
	if spec.Up != [3]float64{} {
		across = vehicleVec(spec.Up).Unit()
	}
	// a smooth run through the stations, each number by itself
	run := func(at float64) (made [5]float64) {
		k := min(int(at), last-1)
		t := at - float64(k)
		a, b, c, d := stations[max(k-1, 0)], stations[k], stations[k+1], stations[min(k+2, last)]
		for n := range made {
			made[n] = .5 * (2*b[n] + (c[n]-a[n])*t + (2*a[n]-5*b[n]+4*c[n]-d[n])*t*t +
				(3*b[n]-a[n]-3*c[n]+d[n])*t*t*t)
		}
		made[3], made[4] = max(made[3], 1e-5), max(made[4], 1e-5)
		return made
	}
	type ring struct {
		middle, side, over maths.Vec
		wide, deep         float64
	}
	var rings []ring
	add := func(at, shrink, push float64) {
		s := run(at)
		way := limbAt(run(min(at+.01, float64(last)))).
			Sub(limbAt(run(max(at-.01, 0)))).Unit()
		over := across.Cross(way)
		if over.Len() < 1e-3 {
			over = maths.V(0, 1, 0)
		}
		over = over.Unit()
		rings = append(rings, ring{middle: limbAt(s).Add(way.Scale(push * min(s[3], s[4]))),
			side: way.Cross(over).Unit(), over: over, wide: s[3] * shrink, deep: s[4] * shrink})
	}
	const cap = 6
	for i := range cap {
		turn := math.Pi / 2 * float64(i) / cap
		add(0, max(math.Sin(turn), 1e-3), -.55*math.Cos(turn))
	}
	for i := range last*steps + 1 {
		add(float64(i)/float64(steps), 1, 0)
	}
	for i := cap - 1; i >= 0; i-- {
		turn := math.Pi / 2 * float64(i) / cap
		add(float64(last), max(math.Sin(turn), 1e-3), .55*math.Cos(turn))
	}
	places := make([][]maths.Vec, len(rings))
	along := 0.0
	for k, r := range rings {
		if k > 0 {
			along += r.middle.Sub(rings[k-1].middle).Len()
		}
		places[k] = make([]maths.Vec, sides)
		for i := range sides {
			angle := 2 * math.Pi * float64(i) / float64(sides)
			c, s := math.Cos(angle), math.Sin(angle)
			reach := math.Pow(math.Pow(math.Abs(c), limbSquare)+
				math.Pow(math.Abs(s), limbSquare), -1/limbSquare) *
				spec.Slack.left(angle, along, spec.Seed)
			places[k][i] = r.middle.Add(r.side.Scale(c * reach * r.wide)).
				Add(r.over.Scale(s * reach * r.deep))
		}
	}
	out := func(k, i int) maths.Vec {
		i = (i + sides) % sides
		round := places[k][(i+1)%sides].Sub(places[k][(i+sides-1)%sides])
		along := places[min(k+1, len(places)-1)][i].Sub(places[max(k-1, 0)][i])
		normal := round.Cross(along)
		if normal.Len() < 1e-16 {
			return places[k][i].Sub(rings[k].middle).Unit()
		}
		return normal.Unit()
	}
	var skin shell
	for k := range len(places) - 1 {
		for i := range sides {
			next := (i + 1) % sides
			skin.quad([4]maths.Vec{places[k][i], places[k][next], places[k+1][next], places[k+1][i]},
				[4]maths.Vec{out(k, i), out(k, next), out(k+1, next), out(k+1, i)})
		}
	}
	return skin.form()
}
