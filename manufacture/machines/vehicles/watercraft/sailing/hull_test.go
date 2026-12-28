// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package sailing

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

// value is a number an author wrote.
func value(number float64) *float64 { return &number }

// drawn is a hull that must be.
func drawn(t *testing.T, boat Boat) *Hull {
	t.Helper()
	hull, err := Draw(boat)
	if err != nil {
		t.Fatal(err)
	}
	return hull
}

// TestAHullIsTheSizeItWasAsked
//
//	tests: Draw, Hull.Volume, Hull.Keel
//	behaviour: a hull is as wide and as deep as it was asked, is in the water
//	between the ends of its waterline and nowhere else, and pushes aside what it
//	weighs
//	ft:id=sailing.hull.a_hull_is_the_size_it_was_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHullIsTheSizeItWasAsked(t *testing.T) {
	const beam, draft, weight = 6.4, 4.7, 150.
	hull := drawn(t, Boat{Class: "j", Beam: value(beam), Draft: value(draft),
		Displacement: value(weight)})
	bow, fore, aft, stern := hull.Ends()
	wide, deep := 0.0, 0.0
	const looks = 400
	for i := range looks + 1 {
		along := mixed(bow, stern, float64(i)/looks)
		for _, p := range hull.Section(along) {
			wide, deep = max(wide, 2*p.Out), max(deep, -p.Up)
		}
		wet := along > fore && along < aft
		if low := hull.Bottom(along); (low < 0) != wet && math.Abs(low) > .001 {
			t.Errorf("at %.2f her bottom is %.3f up, and the waterline runs "+
				"%.2f to %.2f", along, low, fore, aft)
		}
	}
	for what, pair := range map[string][2]float64{"beam": {wide, beam},
		"draft": {deep, draft}} {
		if math.Abs(pair[0]-pair[1]) > .015 {
			t.Errorf("%s %.3f, and %.3f was asked", what, pair[0], pair[1])
		}
	}
	if floats := hull.Volume() * SeaWater; math.Abs(floats-weight) > .1 {
		t.Errorf("she floats %.2f tonnes, and weighs %.2f", floats, weight)
	}
}

// anyBoat is a boat with every number it can have thrown at random in its range.
func anyBoat(dice *rand.Rand, class Class, bow, stern string) Boat {
	pick := func(name string) *float64 {
		number := class.Numbers[name]
		return value(mixed(number.Least, number.Most, dice.Float64()))
	}
	return Boat{Class: "j", Length: pick(Length), Waterline: pick(Waterline),
		Beam: pick(Beam), Draft: pick(Draft), Freeboard: pick(Freeboard),
		Sheer: pick(Sheer), Bilge: pick(Bilge), Bow: bow, Stern: stern}
}

// TestAnyHullIsFair
//
//	tests: Hull.Fair, Draw
//	behaviour: of boats thrown at random across the whole of every range, each
//	one that can be drawn has no hollow in her deck, profile, waterlines or
//	sections
//	ft:id=sailing.hull.any_hull_is_fair
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnyHullIsFair(t *testing.T) {
	class, err := ClassNamed("j")
	if err != nil {
		t.Fatal(err)
	}
	dice := rand.New(rand.NewPCG(3, 9))
	const tries, enough = 60, 20
	made := 0
	for try := range tries {
		bow, stern := "spoon", "counter"
		if try%3 == 1 {
			bow = "plumb"
		}
		if try%4 == 3 {
			stern = "plumb"
		}
		boat := anyBoat(dice, class, bow, stern)
		hull, err := Draw(boat)
		if err != nil {
			continue
		}
		made++
		for _, one := range hull.Fair() {
			t.Errorf("try %d, %s and %s: %s", try, bow, stern, one)
		}
	}
	if made < enough {
		t.Errorf("only %d of %d boats could be drawn at all", made, tries)
	}
}

// TestABumpIsSeen
//
//	tests: hollow
//	behaviour: a line with a dent in it is said to have a hollow, as deep as the
//	dent and where it is, and the same line without it has none
//	anti-test of: TestAnyHullIsFair
//	ft:id=sailing.hull.a_bump_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABumpIsSeen(t *testing.T) {
	const places, dented, dent = 100, 40, .05
	line := make([]Point, places+1)
	for i := range line {
		x := float64(i) / places
		line[i] = Point{x * places, 4 * x * (1 - x)}
	}
	if at, deep := hollow(line); deep > 1e-9 {
		t.Errorf("a hill is %g hollow at %v", deep, at)
	}
	line[dented].Up -= dent
	at, deep := hollow(line)
	if at.Out != dented || math.Abs(deep-dent) > .01*dent {
		t.Errorf("a dent of %g at %d was seen as %g at %v", dent, dented, deep, at)
	}
}

// TestNumbersThatCannotBeAreRefused
//
//	tests: Boat.designed, design.overhangs, Hull.float, Hull.ended
//	behaviour: a number out of its range, an end there is not, and numbers that
//	fight each other are refused, and the refusal names them and what would do
//	anti-test of: TestAHullIsTheSizeItWasAsked
//	ft:id=sailing.hull.numbers_that_cannot_be_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNumbersThatCannotBeAreRefused(t *testing.T) {
	for want, boat := range map[string]Boat{
		"the nearest that would do is 8.2": {Class: "j", Beam: value(12)},
		"one of plumb, spoon":              {Class: "j", Bow: "square"},
		"write class: and one of j":        {Class: "k"},
		"a waterline of": {Class: "j", Length: value(28),
			Waterline: value(26)},
		"may have": {Class: "j", BowOverhang: value(9.9),
			Length: value(36), Waterline: value(25)},
		"tonnes and still float": {Class: "j", Displacement: value(215),
			Beam: value(5.4), Waterline: value(23)},
		"or less would do": {Class: "j", Length: value(43),
			Waterline: value(26), Freeboard: value(.85), Sheer: value(.1)},
	} {
		_, err := Draw(boat)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal saying %q, got %v", want, err)
		}
	}
}

// TestEndeavoursNumbersRateHerClass
//
//	tests: Hull.Rating
//	behaviour: the published numbers of the 1934 challenger rate within half a
//	foot of the 76 her class allows
//	ft:id=sailing.hull.endeavours_numbers_rate_her_class
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEndeavoursNumbersRateHerClass(t *testing.T) {
	const sail, near = 702.4, .5 // 7,561 square feet
	if rates := drawn(t, Boat{Class: "j"}).Rating(sail); math.Abs(
		rates-RatingJ) > near {
		t.Errorf("she rates %.2f, and her class is %d", rates, RatingJ)
	}
}

// TestMoreSailRatesHigher
//
//	tests: Hull.Rating
//	behaviour: four times the sail rates twice as high, and a heavier boat rates
//	lower
//	anti-test of: TestEndeavoursNumbersRateHerClass
//	ft:id=sailing.hull.more_sail_rates_higher
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestMoreSailRatesHigher(t *testing.T) {
	light := drawn(t, Boat{Class: "j", Displacement: value(130)})
	heavy := drawn(t, Boat{Class: "j", Displacement: value(165)})
	if four := light.Rating(400) / light.Rating(100); math.Abs(four-2) > 1e-9 {
		t.Errorf("four times the sail rates %g times as high", four)
	}
	if heavy.Rating(700) >= light.Rating(700) {
		t.Error("a heavier boat does not rate lower")
	}
}

// TestALeaningBoatFloatsHerWeight
//
//	tests: Hull.Lift, Hull.Under
//	behaviour: upright she needs no lift, and leant, lifted as she says, she has
//	her own weight of water under her still
//	ft:id=sailing.hull.a_leaning_boat_floats_her_weight
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALeaningBoatFloatsHerWeight(t *testing.T) {
	hull := drawn(t, Boat{Class: "j"})
	if lift := hull.Lift(0); math.Abs(lift) > .001 {
		t.Errorf("upright on her marks she wants lifting %.4f m", lift)
	}
	const lean = .35
	lift := hull.Lift(lean)
	want := hull.Of(Displacement) / SeaWater
	if holds := hull.Under(lift, lean); math.Abs(holds-want) > .01 {
		t.Errorf("leant she holds %.2f cubic metres, and needs %.2f", holds, want)
	}
	if stays := hull.Under(0, lean); math.Abs(stays-want) < .5 {
		t.Errorf("leaning changes nothing, %.2f: this proves nothing", stays)
	}
}
