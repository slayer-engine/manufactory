package sailing

import (
	"errors"
	"fmt"
	"maps"
	"math"
)

// Hull is a boat's hull, found from her numbers and ready to be asked where it
// is. The water she floats in is at nought up. Along her, nought is halfway from
// end to end and more is aft; out is to starboard.
type Hull struct {
	design
	// Depth is how deep the hull is under the water, without its keel. Nobody
	// asks for it: it is what floats her weight on her waterline.
	Depth float64
	// bow and stern are where she ends, and fore and aft where the waterline
	// does.
	bow, stern, fore, aft float64
	// widest is where the deck is, and wide its half breadth there.
	widest, wide float64
	lowest       float64 // where the sheer is, a share of her length
	plan         [2]arm  // the deck's edge, forward and aft of its widest
	deepest      float64
	bottom       [2]arm  // the profile, forward and aft of its deepest
	tip          float64 // how high the rounding of the bow's tip is
	keel         keelLines
}

// Point is a place on a section of a hull: out from the middle, and up from the
// water.
type Point struct{ Out, Up float64 }

// SeaWater is what a cubic metre of the sea weighs, in tonnes.
const SeaWater = 1.025

// How a hull is found.
const (
	depthSteps  = 26 // halvings: a tenth of a millimetre
	narrowSteps = 6  // tries at the breadth that makes the beam what was asked
	heelTries   = 4  // tries at the keel that makes the draft what was asked
	armPower    = 4  // the least power laid on an arm, past its parabola
	middling    = .2 // of the waterline: the deepest place is not in either end
)

// Draw is the hull of a boat. It refuses numbers that cannot be together, and
// says which, and what would do.
func Draw(boat Boat) (*Hull, error) {
	numbers, err := boat.designed()
	if err != nil {
		return nil, err
	}
	var refused error
	for range yieldTries {
		hull := &Hull{design: numbers}
		hull.numbers = maps.Clone(numbers.numbers)
		hull.lengths()
		err := hull.float()
		if err == nil {
			return hull, nil
		}
		refused = errors.Join(refused, err)
		var short *endShort
		if !errors.As(err, &short) || !numbers.yields(short) {
			break
		}
	}
	// the first refusal is of the numbers as they were written
	var all interface{ Unwrap() []error }
	for errors.As(refused, &all) {
		refused = all.Unwrap()[0]
	}
	return nil, refused
}

// yieldTries is how often numbers that nobody said are moved out of the way.
const yieldTries = 24

// yields moves a number that nobody said, so that an end which came up through
// the deck may not: first the other end is given some of its overhang, and when
// there is no more to give, the whole of her side is made a little higher.
func (made *design) yields(short *endShort) bool {
	const step, higher = .5, .05 // metres
	// what one end gave the other cannot be asked back
	if made.gave == "" {
		made.gave = short.name
	}
	if !made.said[BowOverhang] && made.gave == short.name {
		way := step
		if short.name == "bow" {
			way = -step
		}
		was := made.numbers[BowOverhang]
		made.numbers[BowOverhang] = was + way
		if made.overhangs() == nil {
			return true
		}
		made.numbers[BowOverhang] = was
	}
	if made.said[Freeboard] ||
		made.numbers[Freeboard]+higher > made.class.Numbers[Freeboard].Most {
		return false
	}
	made.numbers[Freeboard] += higher
	return true
}

// lengths sets out what does not hang on the hull's depth.
func (hull *Hull) lengths() {
	length, shape := hull.Of(Length), hull.class.Shape
	hull.bow, hull.stern = -length/2, length/2
	hull.fore = hull.bow + hull.Of(BowOverhang)
	hull.aft = hull.fore + hull.Of(Waterline)
	hull.widest = hull.bow + shape.Widest*length
	hull.wide = hull.Of(Beam) / 2
	hull.lowest = shape.Lowest[1]
	hull.keel = keelOf(hull)
	// the side falls in above its widest, so the deck is narrower than she is
	for range narrowSteps {
		hull.plans()
		most := 0.0
		for _, p := range hull.canoe(hull.widest, -hull.wide/2) {
			most = max(most, p.Out)
		}
		hull.wide += hull.Of(Beam)/2 - most
	}
	hull.plans()
}

// Of is one of the hull's numbers.
func (hull *Hull) Of(name string) float64 { return hull.numbers[name] }

// Class is what she was built to.
func (hull *Hull) Class() Class { return hull.class }

// Ends are where she begins and ends, and where her waterline does.
func (hull *Hull) Ends() (bow, fore, aft, stern float64) {
	return hull.bow, hull.fore, hull.aft, hull.stern
}

// Transom is how far her stern leans, in degrees, its head the further aft.
func (hull *Hull) Transom() float64 { return hull.design.stern.Rake }

// plans finds the deck's edge: two arms with one bend, from her widest to the
// stem and to the transom's corner.
func (hull *Hull) plans() {
	shape := hull.class.Shape
	fore, aft := hull.widest-hull.bow, hull.stern-hull.widest
	narrow := hull.wide * (1 - shape.Stem)
	bend := 2 * shape.BowFull * narrow / (fore * fore)
	hull.plan = [2]arm{armBent(bend, fore, narrow, armPower),
		armBent(bend, aft, hull.wide*(1-hull.design.stern.Wide), armPower)}
}

// Sheer is how high the deck's edge is: one parabola from end to end.
func (hull *Hull) Sheer(along float64) float64 {
	lowest := hull.bow + hull.lowest*(hull.stern-hull.bow)
	share := (along - lowest) / (lowest - hull.bow)
	return hull.Of(Freeboard) + hull.Of(Sheer)*share*share
}

// Deck is how far out the deck's edge is.
func (hull *Hull) Deck(along float64) float64 {
	if along > hull.widest {
		return hull.wide - hull.plan[1].at(along-hull.widest)
	}
	stem := hull.wide * hull.class.Shape.Stem
	return hull.wide - hull.plan[0].at(hull.widest-along) -
		stem*tipped(along-hull.bow, hull.nose()[1])
}

// nose is how high and how long the rounding of the bow's tip is, in metres.
func (hull *Hull) nose() [2]float64 {
	of := hull.design.bow.Nose
	return [2]float64{of[0] * hull.Of(Freeboard),
		of[1] * hull.Of(BowOverhang)}
}

// Bottom is the hull's own profile, without a keel: from the tip of the bow
// under her to the foot of the transom.
func (hull *Hull) Bottom(along float64) float64 {
	if along > hull.deepest {
		return hull.bottom[1].at(along-hull.deepest) - hull.Depth
	}
	return hull.bottom[0].at(hull.deepest-along) - hull.Depth +
		hull.tip*tipped(along-hull.bow, hull.nose()[1])
}

// Keel is the lowest she goes: the keel's foot, its fore edge and its post, and
// the hull's own profile where there is no keel.
func (hull *Hull) Keel(along float64) float64 {
	return hull.Bottom(along) - hull.keel.under(hull, along)
}

// profile finds the hull's profile at a depth. Its two arms must be level and
// have one bend where they meet, and there is one place where they do: further
// aft than that the fore arm is the straighter, and further forward the after one.
//
// A long stern wants a higher deck at its end, or its bottom comes through it.
// The sheer is raised there by moving its lowest place forward, as far as her
// class lets it go; the bow and the lowest of her side stay as they were.
func (hull *Hull) profile(depth float64) {
	hull.lowest = hull.class.Shape.Lowest[1]
	hull.arms(depth)
	short := hull.Bottom(hull.stern) + hull.transomDeep() -
		hull.Of(Freeboard)
	if short > 0 && hull.Of(Sheer) > 0 {
		aft := math.Sqrt(short / hull.Of(Sheer))
		if lowest := 1 / (1 + aft); lowest < hull.lowest {
			hull.lowest = max(lowest, hull.class.Shape.Lowest[0])
			hull.arms(depth)
		}
	}
	hull.keel.settle(hull)
}

// transomDeep is how much of a transom there should be, from its foot to the
// deck.
func (hull *Hull) transomDeep() float64 {
	return hull.design.stern.Deep * hull.Of(Freeboard)
}

// arms finds the two arms of the profile at a depth.
func (hull *Hull) arms(depth float64) {
	hull.Depth = depth
	head := hull.Sheer(hull.bow) - hull.nose()[0] + depth
	foot := hull.Sheer(hull.stern) + depth - hull.transomDeep()
	water := hull.aft - hull.fore
	low, high := hull.fore+middling*water, hull.aft-middling*water
	for range armSteps {
		place := (low + high) / 2
		near, far := place-hull.fore, place-hull.bow
		power := max(armPower, hull.design.bow.Round*far/(far-near))
		fore := armThrough(near, depth, far, head, power)
		aft := armThrough(hull.aft-place, depth, hull.stern-place, foot,
			armPower)
		if fore.bend > aft.bend {
			low = place
		} else {
			high = place
		}
		hull.deepest, hull.bottom = place, [2]arm{fore, aft}
	}
	hull.tip = hull.Sheer(hull.bow) + depth -
		hull.bottom[0].at(hull.deepest-hull.bow)
}

// float finds the depth that floats her weight, or says what weight would do.
func (hull *Hull) float() error {
	want := hull.Of(Displacement) / SeaWater
	tried := hull.class.Shape.Depth
	low, high := tried[0]*hull.Of(Beam), tried[1]*hull.Of(Beam)
	high = min(high, hull.Of(Draft)*deepShare)
	hull.profile(low)
	least := hull.Volume()
	hull.profile(high)
	most := hull.Volume()
	if !hull.said[Displacement] {
		// a weight nobody said gives way to the numbers somebody did
		want = min(max(want, least*(1+spare)), most*(1-spare))
		hull.numbers[Displacement] = want * SeaWater
	}
	if want < least || want > most {
		return fmt.Errorf("displacement %s: with waterline %s, beam %s, draft "+
			"%s and bilge %s she can weigh %s to %s tonnes and still float on "+
			"her marks", figure(hull.Of(Displacement)),
			figure(hull.Of(Waterline)), figure(hull.Of(Beam)),
			figure(hull.Of(Draft)), figure(hull.Of(Bilge)),
			whole(math.Ceil(least*SeaWater)), whole(math.Floor(most*SeaWater)))
	}
	for range depthSteps {
		middle := (low + high) / 2
		hull.profile(middle)
		if hull.Volume() < want {
			low = middle
		} else {
			high = middle
		}
	}
	if err := hull.ended("bow", 0, hull.bow, hull.fore,
		hull.nose()[0]); err != nil {
		return err
	}
	return hull.ended("stern", 1, hull.stern, hull.aft, hull.transomDeep())
}

// ended refuses an end that comes up through its own deck, which it does when it
// is long, and the hull deep and her side low. Water is where the waterline
// ends, and want how much there should be between bottom and deck.
func (hull *Hull) ended(name string, side int, end, water,
	want float64) error {
	top := hull.Sheer(end)
	rises := func(along float64) float64 {
		return hull.bottom[side].at(math.Abs(along-hull.deepest)) - hull.Depth
	}
	deep := top - rises(end)
	if deep >= endLeast*want {
		return nil
	}
	low, high := water, end
	for range depthSteps {
		if middle := (low + high) / 2; rises(middle) < top-want {
			low = middle
		} else {
			high = middle
		}
	}
	return &endShort{name: name, says: fmt.Sprintf("%s: her deck is %s m up "+
		"there, and her bottom, running straight on from the water, would come "+
		"up to %s. That end has %s m of overhang: %s or less would do, by a "+
		"longer waterline or by giving the other end more, and so would %s more "+
		"freeboard", name, figure(top), figure(rises(end)),
		figure(math.Abs(end-water)), figure(math.Abs(low-water)),
		figure(want-deep))}
}

// endShort is the refusal of an end that has no room between bottom and deck.
type endShort struct{ name, says string }

// Error says which end, and what would do.
func (short *endShort) Error() string { return short.says }

const (
	// deepShare is the most of the draft that the hull itself may take, so that
	// there is a keel under it.
	deepShare = .62
	// spare is how far inside the lightest and the heaviest she can be a weight
	// that nobody said is kept.
	spare = .03
	// endLeast is the least that must be left, of what was meant to be between
	// her bottom and her deck at either end.
	endLeast = .45
)

// whole is a number with nothing after the point.
func whole(value float64) string { return fmt.Sprintf("%.0f", value) }

// volumeSteps is how many slices her volume is added up from.
const volumeSteps = 90

// Volume is how much of her is under the water, in cubic metres, sitting upright
// on her marks.
func (hull *Hull) Volume() float64 { return hull.Under(0, 0) }

// Under is how much of her is under the water when she is lifted so far and
// leans so many radians to port.
func (hull *Hull) Under(lift, lean float64) float64 {
	step := (hull.stern - hull.bow) / volumeSteps
	sum := 0.0
	for i := range volumeSteps {
		along := hull.bow + (float64(i)+.5)*step
		sum += wetted(hull.section(along, coarse), lift, lean) * step
	}
	return sum
}

// wetted is the area of a section, both sides of it, under the water.
func wetted(half []Point, lift, lean float64) float64 {
	sine, cosine := math.Sincos(lean)
	ring := make([]Point, 0, 2*len(half))
	put := func(out, up float64) {
		ring = append(ring, Point{out*cosine - up*sine,
			out*sine + up*cosine + lift})
	}
	for _, p := range half {
		put(p.Out, p.Up)
	}
	for i := len(half) - 1; i >= 0; i-- {
		put(-half[i].Out, half[i].Up)
	}
	area := 0.0
	for i, a := range ring {
		b := ring[(i+1)%len(ring)]
		if a.Up >= 0 && b.Up >= 0 {
			continue
		}
		// the part of this side under the water, down from the water to it
		if a.Up > 0 {
			a = Point{a.Out + (b.Out-a.Out)*a.Up/(a.Up-b.Up), 0}
		} else if b.Up > 0 {
			b = Point{b.Out + (a.Out-b.Out)*b.Up/(b.Up-a.Up), 0}
		}
		area += (a.Out - b.Out) * (a.Up + b.Up) / 2
	}
	return math.Abs(area)
}

// Lift is how far she must rise or sink to float her weight when she leans so
// many radians.
func (hull *Hull) Lift(lean float64) float64 {
	const reach = 2.0 // metres either way
	want := hull.Of(Displacement) / SeaWater
	low, high := -reach, reach
	for range depthSteps {
		middle := (low + high) / 2
		if hull.Under(middle, lean) > want {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}
