// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

func mustMake(t *testing.T, name string, number uint64) good {
	t.Helper()
	row, err := testKind(name)
	if err != nil {
		t.Fatal(err)
	}
	made, err := makeOf(row, sow(number))
	if err != nil {
		t.Fatalf("%s from seed %d: %v", name, number, err)
	}
	return made
}

// the solid kinds: everything asked for that is not a light.
var solids = []string{"spruce", "norway", "fern", "pebble", "cobble",
	"boulder", "slab", "chip", "log", "can", "bonfire", "home", "coast-redwood",
	"giant-sequoia", "optical-observatory", "coast-redwood-shoot",
	"giant-sequoia-shoot", "spitzer", "hubble", "webb", "prima",
	"space-observatory", "palomar", "keck-i", "keck-ii", "subaru", "rubin", "elt", "griffith", "dobsonian-36", "apo-refractor-5", "sct-24", "mobile-crane", "mirror-gantry", "scaffold-tower", "service-truck", "utility-pickup", "equipment-trailer", "shipping-crate", "equipment-cabinet", "generator", "cooling-unit", "access-stairs", "work-platform", "handrail", "cable-tray", "weather-mast", "cfht", "gemini-north", "irtf", "uh-88", "ukirt", "jcmt", "sma-antenna", "sma-array", "vlba-maunakea", "panstarrs-1", "panstarrs-2", "faulkes-north", "dkist", "atlas-haleakala", "tlrs-4", "solarc", "mees-solar", "aeos", "mssc-1-6m", "mssc-twin-1-2m", "geodss", "geodss-site", "guide-star-launcher", "mcrn-larson", "mcrn-larson-landed", "apollo-csm", "soyuz-ms", "mercury-capsule", "gemini", "saturn-v", "sls-block-1", "saturn-v-apollo", "apollo-lunar-module", "saturn-ib", "venera-lander",
	"j58", "j58-test-stand", "alfa", "alfa-hero", "voyager-1", "voyager-2",
	"sampan", "sampan-at-anchor", "fishing-boat", "fishing-boat-at-anchor",
	"ferry", "ferry-at-anchor"}

// a surface gives back no more light than reaches it: every colour a kind is
// dressed in is a share of each colour of light, from zero to one, and so is
// how much of a mirror it is. a colour is picked by eye; that it is a colour at
// all is physics.
//
//	tests: kindNames
//	behaviour: every colour channel and gloss of the lighter kinds' looks is from 0 to 1
//	ft:id=manufacture.kinds.every_look_is_a_share_of_the_light
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestEveryLookIsAShareOfTheLight(t *testing.T) {
	t.Parallel()
	for _, name := range kindNames() {
		if heavyLook(name) {
			continue
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			looksAreSharesOfTheLight(t, name)
		})
	}
}

// heavyLookFamilies are the opening words of the kinds that take seconds
// each to make: the humans, the cities, the bridge and a few more. Together
// they were 430 of this package's seconds on 2026-12-20, so their looks are
// checked under the slow tag, in kinds_slow_test.go.
var heavyLookFamilies = []string{"adult-human", "adult-chest", "city-",
	"scavenged-cluster", "bridge", "porcupine-array",
	"architeuthis-sensor-bay", "yoshino-cherry"}

// heavyLook says whether a kind's looks are checked under the slow tag.
func heavyLook(name string) bool {
	for _, family := range heavyLookFamilies {
		if strings.HasPrefix(name, family) {
			return true
		}
	}
	return false
}

// looksAreSharesOfTheLight makes one kind and checks each colour and gloss
// it is dressed in.
func looksAreSharesOfTheLight(t *testing.T, name string) {
	t.Helper()
	for _, look := range mustMake(t, name, 1).dressed {
		colour := look.Colour
		for _, share := range []float64{colour.R, colour.G, colour.B,
			look.Gloss} {
			if share < 0 || share > 1 || math.IsNaN(share) {
				t.Errorf("%s's %s gives back %v of the light, "+
					"glossed %v", name, look.Name, colour, look.Gloss)
			}
		}
	}
}

// TestEveryHeavyLookFamilyNamesAKind
//
//	tests: heavyLook
//	behaviour: each heavy family names at least one kind, so none is left behind by a rename
//	ft:id=manufacture.kinds.every_heavy_look_family_names_a_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-21
func TestEveryHeavyLookFamilyNamesAKind(t *testing.T) {
	names := kindNames()
	for _, family := range heavyLookFamilies {
		found := false
		for _, name := range names {
			if strings.HasPrefix(name, family) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no kind opens with %q", family)
		}
	}
	if heavyLook("pebble") {
		t.Error("pebble is counted heavy")
	}
}

// TestTheSameSeedIsTheSameThingAndAnotherIsNot
//
//	tests: good.skins
//	behaviour: a seed repeats its surface, and another changes it except for fixed designs and cans
//	ft:id=manufacture.kinds.the_same_seed_is_the_same_thing_and_another_is_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestTheSameSeedIsTheSameThingAndAnotherIsNot(t *testing.T) {
	t.Parallel()
	for _, name := range solids {
		one, same := mustMake(t, name, 3), mustMake(t, name, 3)
		other := mustMake(t, name, 4)
		if !reflect.DeepEqual(one.skins(), same.skins()) || !reflect.DeepEqual(one.groups, same.groups) {
			t.Fatalf("%s: the same seed changed its surface", name)
		}
		// Cans keep their dimensions but may change their constructed pose.
		if name == "can" {
			continue
		}
		// Telescope templates have fixed components at a declared aperture.
		switch name {
		case "optical-observatory", "spitzer", "hubble", "webb", "prima", "voyager-1", "voyager-2",
			"space-observatory", "palomar", "keck-i", "keck-ii", "subaru", "rubin", "elt", "griffith", "dobsonian-36", "apo-refractor-5", "sct-24", "mobile-crane", "mirror-gantry", "scaffold-tower", "service-truck", "utility-pickup", "equipment-trailer", "shipping-crate", "equipment-cabinet", "generator", "cooling-unit", "access-stairs", "work-platform", "handrail", "cable-tray", "weather-mast", "cfht", "gemini-north", "irtf", "uh-88", "ukirt", "jcmt", "sma-antenna", "sma-array", "vlba-maunakea", "panstarrs-1", "panstarrs-2", "faulkes-north", "dkist", "atlas-haleakala", "tlrs-4", "solarc", "mees-solar", "aeos", "mssc-1-6m", "mssc-twin-1-2m", "geodss", "geodss-site",
			"guide-star-launcher", "mcrn-larson", "mcrn-larson-landed",
			"apollo-csm", "soyuz-ms", "mercury-capsule", "gemini",
			"saturn-v", "sls-block-1", "saturn-v-apollo",
			"apollo-lunar-module", "saturn-ib", "venera-lander", "j58",
			"j58-test-stand", "alfa", "alfa-hero":
			if !reflect.DeepEqual(other.skins(), one.skins()) {
				t.Errorf("%s: a seed changed fixed geometry", name)
			}
			continue
		}
		if reflect.DeepEqual(other.skins(), one.skins()) && reflect.DeepEqual(other.groups, one.groups) {
			t.Errorf("%s: another seed made the same thing", name)
		}
	}
}

// reach is how far a made thing reaches along x, y and z.
func reach(t *testing.T, made good) (float64, float64, float64) {
	t.Helper()
	var all surface
	for _, skin := range made.skins() {
		all = append(all, skin...)
	}
	wide, tall, deep, _ := extent(all)
	return wide, tall, deep
}

// a seed picks a thing's size from the range its kind allows, and
// over forty seeds the picks spread across that range.
//
//	tests: stoneRows, inScene
//	behaviour: 40 trees and stones stay in their size ranges and cover half of each at least
//	ft:id=manufacture.kinds.a_seed_picks_inside_its_kinds_range
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestASeedPicksInsideItsKindsRange(t *testing.T) {
	sizes := map[string]span{
		"spruce":  span{spruceRow().Tall[0], spruceRow().Tall[1]},
		"norway":  span{norwayRow().Tall[0], norwayRow().Tall[1]},
		"pebble":  stoneRows()["pebble"].long,
		"cobble":  stoneRows()["cobble"].long,
		"boulder": stoneRows()["boulder"].long,
	}
	for name, allowed := range sizes {
		low, high := math.Inf(1), math.Inf(-1)
		for number := range uint64(40) {
			made := mustMake(t, name, number)
			size, _, _ := reach(t, made)
			if name == "spruce" || name == "norway" {
				// its height is its trunk's; a top branch may
				// reach a little above the trunk's own tip
				trunk := made.parts[0].shape.(tube)
				size = inScene(trunk.length)
			}
			if !allowed.holds(size) {
				t.Fatalf("%s from seed %d is %v, outside %v",
					name, number, size, allowed)
			}
			low, high = math.Min(low, size), math.Max(high, size)
		}
		if high-low < (allowed.most-allowed.least)/2 {
			t.Errorf("%s: forty seeds only pick from %v to %v of "+
				"%v to %v", name, low, high, allowed.least,
				allowed.most)
		}
	}
}

// a pebble is smaller than a cobble and a cobble than a boulder, with
// no size that is two of them.
//
//	tests: stoneRows
//	behaviour: pebble, cobble and boulder size ranges rise in that order without overlapping
//	ft:id=manufacture.kinds.stones_are_named_by_size
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestStonesAreNamedBySize(t *testing.T) {
	rows := stoneRows()
	pebble, cobble, boulder := rows["pebble"].long, rows["cobble"].long,
		rows["boulder"].long
	if pebble.most > cobble.least || cobble.most > boulder.least {
		t.Errorf("the stones' sizes overlap: %v, %v, %v", pebble,
			cobble, boulder)
	}
}

// a can is the can makers' can whatever its seed, and the seed says
// only whether it stands or lies. the makers' 211 by 413 is 2 11/16
// inches across and 4 13/16 tall: 68.2625 and 122.2375 mm, written
// here in millimetres and not read back from the row, so a row that
// swapped the two would not agree with itself and pass.
//
//	tests: makeOf
//	behaviour: over 40 seeds cans keep one size, some standing and some lying
//	ft:id=manufacture.kinds.a_can_is_a_can_standing_or_lying
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestACanIsACanStandingOrLying(t *testing.T) {
	const tall, across = 0.1222375, 0.0682625
	standing, lying := 0, 0
	for number := range uint64(40) {
		wide, high, deep := reach(t, mustMake(t, "can", number))
		sizes := []float64{wide, high, deep}
		sort.Float64s(sizes)
		if !(math.Abs(sizes[2]-tall) <= 1e-9) {
			t.Fatalf("seed %d: a can %v long, not %v", number,
				sizes, tall)
		}
		// across, a can of sixteen flat sides is its width from corner
		// to corner one way and a little less from flat to flat
		for _, width := range sizes[:2] {
			if width > across+1e-9 || width < 0.98*across {
				t.Fatalf("seed %d: a can %v across, not %v",
					number, width, across)
			}
		}
		if high == sizes[2] {
			standing++
		} else {
			lying++
		}
	}
	if standing == 0 || lying == 0 {
		t.Errorf("%d cans stand and %d lie", standing, lying)
	}
}

// a log lies on the ground: far longer than it is high, and its
// trunk resting on the ground, not sunk in it and not above it. a
// trunk of flat sides rests on a corner or on a flat as it is rolled,
// so its lowest point is within a twentieth of its height of the
// ground, and never under it.
//
//	tests: part.skin
//	behaviour: each log is over four times as long as high, rests near ground and has stubs
//	ft:id=manufacture.kinds.a_log_lies_on_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestALogLiesOnTheGround(t *testing.T) {
	for number := range uint64(20) {
		made := mustMake(t, "log", number)
		trunk := made.parts[0].skin()
		wide, tall, _, lowest := extent(trunk)
		if wide < 4*tall {
			t.Errorf("seed %d: a log %v long and %v high", number,
				wide, tall)
		}
		if lowest < -1e-9 || lowest > tall/20 {
			t.Errorf("seed %d: its trunk's lowest point is at %v",
				number, lowest)
		}
		if len(made.parts) < 2 {
			t.Errorf("seed %d: a log with no stubs", number)
		}
	}
}

// TestAKindIsFoundByItsName
//
//	tests: kindNames, kindNamed
//	behaviour: each solid is found by name, and an unknown one is refused with a list of kinds
//	ft:id=manufacture.kinds.a_kind_is_found_by_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestAKindIsFoundByItsName(t *testing.T) {
	names := kindNames()
	for _, name := range solids {
		if isTestPlant(name) {
			continue // Plant specimens are checked through their books.
		}
		if _, folded := foldedLabels[name]; folded {
			continue // Poses and variants are not names.
		}
		row, err := kindNamed(name)
		if err != nil || row.name != name {
			t.Errorf("%s: %v, %v", name, row.name, err)
		}
		if !strings.Contains(strings.Join(names, " "), name) {
			t.Errorf("%s is not among the kinds: %v", name, names)
		}
	}
	_, err := kindNamed("ottoman")
	if !errors.Is(err, errKind) {
		t.Fatalf("an ottoman: %v, not %v", err, errKind)
	}
	// the refusal says what there is, so nobody has to go and read
	if !strings.Contains(err.Error(), "boulder") {
		t.Errorf("the refusal does not list the kinds: %v", err)
	}
}

// TestMakingFromNoKindOrNoSeedIsRefused
//
//	tests: makeOf, sow
//	behaviour: a zero kind gives errKind and an unsown seed gives errGood
//	ft:id=manufacture.kinds.making_from_no_kind_or_no_seed_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestMakingFromNoKindOrNoSeedIsRefused(t *testing.T) {
	row, err := testKind("fern")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := makeOf(kind{}, sow(1)); !errors.Is(err, errKind) {
		t.Errorf("a kind never made: %v, not %v", err, errKind)
	}
	if _, err := makeOf(row, seed{}); !errors.Is(err, errGood) {
		t.Errorf("a seed never sown: %v, not %v", err, errGood)
	}
}

// holds is whether a number is in a span, give or take rounding.
func (of span) holds(number float64) bool {
	return number >= of.least-close && number <= of.most+close
}

// TestASpanPicksFromItsLeastToItsMost
//
//	tests: span.pick, span.count
//	behaviour: a span of 2 to 6 picks 2, 4 and 6 by share, and counts whole numbers evenly
//	ft:id=manufacture.kinds.a_span_picks_from_its_least_to_its_most
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestASpanPicksFromItsLeastToItsMost(t *testing.T) {
	of := span{least: 2, most: 6}
	picks := map[float64]float64{0: 2, 0.5: 4, 1: 6}
	for share, want := range picks {
		if got := of.pick(share); got != want {
			t.Errorf("a share of %v picks %v, not %v", share, got,
				want)
		}
	}
	whole := map[float64]int{0: 2, 0.19: 2, 0.21: 3, 0.99: 6, 1: 6}
	for share, want := range whole {
		if got := of.count(share); got != want {
			t.Errorf("a share of %v counts %d, not %d", share, got,
				want)
		}
	}
}

// a thing is grown from its own seed, not only sized by it: beyond the
// few numbers a row picks, which way a spruce's first branch points,
// a fern's first frond and a log's first stub are the seed's too, and
// forty seeds point them forty ways. a stone's lump holds a sprout of
// the seed it was made from.
//
//	tests: seed.sprout, sow
//	behaviour: plants point their first part many ways, and each stone grows from a sprout of its seed
//	ft:id=manufacture.kinds.a_thing_grows_from_its_own_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-01
func TestAThingGrowsFromItsOwnSeed(t *testing.T) {
	for _, name := range []string{"spruce", "fern", "log"} {
		ways := map[maths.Vec]bool{}
		for number := range uint64(40) {
			first := mustMake(t, name, number).parts[1]
			ways[first.space.Orientation.Y] = true
		}
		if len(ways) < 30 {
			t.Errorf("%s: forty seeds point its first part "+
				"only %d ways", name, len(ways))
		}
	}
	for _, name := range []string{"pebble", "cobble", "boulder"} {
		stone := mustMake(t, name, 6).parts[0].shape.(lump)
		if want := sow(6).sprout(growing, 0); stone.from != want {
			t.Errorf("%s: its lump grows from %v, not a sprout of "+
				"its seed", name, stone.from)
		}
	}
}
