package manufacture

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// How a body's ends are closed.
const (
	endRound = "round"
	endFlat  = "flat"
	// endSmall is the greatest size of an end, as a share of the body's
	// largest section, that is a tip and rounds over unasked. Over 212
	// bodies' ends, tips lie under it and cut ends lie over it.
	endSmall = .4
	// endLeast is what is left of the section at the very tip, so that no
	// ring closes to a point.
	endLeast = .02
	endStep  = 2  // degrees from one ring of a rounded end to the next
	endRoom  = .9 // the most of its span a rounded end may take
)

// vehicleCross is a body's cross-section at one of its sections. What is
// left out is as an oval has it.
type vehicleCross struct {
	At     int      `yaml:"at"`
	Top    *float64 `yaml:"top"`
	Bottom *float64 `yaml:"bottom"`
	Side   *float64 `yaml:"side"`
	Waist  *float64 `yaml:"waist"`
}

// section is the cross-section said, over an oval.
func (one vehicleCross) section() geometry.Section {
	made := geometry.Oval
	for _, set := range []struct {
		from *float64
		to   *float64
	}{{one.Top, &made.Top}, {one.Bottom, &made.Bottom},
		{one.Side, &made.Side}, {one.Waist, &made.Waist}} {
		if set.from != nil {
			*set.to = *set.from
		}
	}
	return made
}

// checkSection refuses a cross-section or an end that cannot be built.
func (spec vehiclePartSpec) checkSection(straight bool) error {
	if len(spec.CrossSection) == 0 && len(spec.Ends) == 0 {
		return nil
	}
	if spec.Shape != "body" || straight {
		return errors.New("cross-section and ends are for a body that is " +
			"curved, not one that is faceted")
	}
	last := -1
	for _, one := range spec.CrossSection {
		if one.At <= last || one.At >= len(spec.Sections) {
			return fmt.Errorf("cross-section at: %d: name the body's "+
				"sections in order, counted from nought", one.At)
		}
		last = one.At
		made := one.section()
		for _, value := range []float64{made.Top, made.Bottom, made.Side} {
			if !(value >= 1 && value <= 12) {
				return fmt.Errorf("cross-section at: %d: top, bottom and "+
					"side go from 1, an edge, through 2, round, to 12, flat",
					one.At)
			}
		}
		if !(made.Waist >= .05 && made.Waist <= .95) {
			return fmt.Errorf("cross-section at: %d: waist goes from 0.05, "+
				"by the keel, to 0.95, by the deck", one.At)
		}
	}
	if len(spec.Ends) != 0 && (len(spec.Ends) != 2 ||
		slices.ContainsFunc(spec.Ends, func(end string) bool {
			return end != endRound && end != endFlat
		})) {
		return errors.New("ends says how the first and last section are " +
			"closed: two of round and flat")
	}
	return nil
}

// crossAt is the cross-section at a place along the body: as said at the
// sections named, and in proportion between them.
func (spec vehiclePartSpec) crossAt(along float64) geometry.Section {
	rows := spec.CrossSection
	place := func(i int) float64 { return spec.Sections[rows[i].At][0] }
	if along <= place(0) {
		return rows[0].section()
	}
	for i := 1; i < len(rows); i++ {
		if along <= place(i) {
			share := (along - place(i-1)) / (place(i) - place(i-1))
			return rows[i-1].section().Between(rows[i].section(), share)
		}
	}
	return rows[len(rows)-1].section()
}

// roundEnds says which ends of a body round over: those asked to, and
// where nothing is asked, those small enough to be a tip.
func (spec vehiclePartSpec) roundEnds() [2]bool {
	if len(spec.Ends) == 2 {
		return [2]bool{spec.Ends[0] == endRound, spec.Ends[1] == endRound}
	}
	most := 0.0
	for _, s := range spec.Sections {
		most = max(most, sectionSize(s))
	}
	last := len(spec.Sections) - 1
	return [2]bool{sectionSize(spec.Sections[0]) <= endSmall*most,
		sectionSize(spec.Sections[last]) <= endSmall*most}
}

// sectionSize is a body section's half size, a mean of its two ways.
func sectionSize(s []float64) float64 {
	return math.Sqrt(s[1] * (s[3] - s[2]) / 2)
}

// bodyEnd is a rounded end: where it is, which way the body lies from it,
// and how far in the rounding goes.
type bodyEnd struct{ at, way, deep float64 }

// ends are the body's rounded ends.
func (spec vehiclePartSpec) ends() []bodyEnd {
	var made []bodyEnd
	last := len(spec.Sections) - 1
	round := spec.roundEnds()
	for n, one := range [2][2]int{{0, 1}, {last, last - 1}} {
		if !round[n] {
			continue
		}
		end, next := spec.Sections[one[0]], spec.Sections[one[1]]
		span := next[0] - end[0]
		made = append(made, bodyEnd{at: end[0], way: math.Copysign(1, span),
			deep: min(sectionSize(end), endRoom*math.Abs(span))})
	}
	return made
}

// share is how much of its size a section keeps at a place: all of it
// past the rounding, and at the tip almost none.
func (one bodyEnd) share(along float64) float64 {
	in := (along - one.at) * one.way / one.deep
	if in >= 1 {
		return 1
	}
	return max(endLeast, math.Sqrt(max(0, 1-(1-in)*(1-in))))
}

// bodySamples are the places a body's rings go: the curve's own, and
// those that round its ends.
func (spec vehiclePartSpec) bodySamples(curve geometry.Curve,
	lengths []int) []geometry.Sample {
	samples := curve.Samples(smoothStep, lengths)
	for _, end := range spec.ends() {
		for turn := endStep; turn <= 90; turn += endStep {
			in := 1 - math.Cos(float64(turn)*math.Pi/180)
			samples = append(samples, curve.At(end.at+end.way*in*end.deep))
		}
	}
	slices.SortStableFunc(samples, func(a, b geometry.Sample) int {
		return int(math.Copysign(1, a.Param-b.Param))
	})
	near := 1e-7 * (samples[len(samples)-1].Param - samples[0].Param)
	kept := samples[:1]
	for _, one := range samples[1:] {
		before := kept[len(kept)-1]
		switch {
		case one.Param-before.Param > near:
			kept = append(kept, one)
		case one.Station == math.Trunc(one.Station):
			kept[len(kept)-1] = one // a section is always a ring
		}
	}
	return kept
}

// bodyRing is a body's ring at a sample: an oval, or the section said.
func (spec vehiclePartSpec) bodyRing(s geometry.Sample, ends []bodyEnd,
	sides int) []maths.Vec {
	wide, keel, deck := s.Values[0], s.Values[1], s.Values[2]
	share := 1.0
	for _, end := range ends {
		share = min(share, end.share(s.Param))
	}
	middle, high := (keel+deck)/2, (deck-keel)/2
	if len(spec.CrossSection) == 0 {
		return ellipseRing(share*wide, share*high, middle, s.Param, sides)
	}
	cross := spec.crossAt(s.Param)
	waist := keel + cross.Waist*(deck-keel)
	ring := make([]maths.Vec, 0, sides)
	for _, p := range cross.Ring(sides) {
		up := keel + p[1]*(deck-keel)
		ring = append(ring, maths.V(share*wide*p[0],
			waist+share*(up-waist), s.Param))
	}
	return ring
}
