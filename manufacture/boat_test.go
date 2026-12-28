// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// boatNamesAll is every boat kind, under way and at anchor.
func boatNamesAll() []string {
	var names []string
	for _, design := range boatDesigns {
		names = append(names, design, design+anchoredLabel)
	}
	return names
}

// lampNames is the names of the lights a made boat carries.
func lampNames(made good) []string {
	var names []string
	for _, one := range made.lights {
		names = append(names, one.name)
	}
	return names
}

// TestTheBoatsDataIsReadAndSound
//
//	tests: kindNamed
//	behaviour: the boat data reads without error and every boat name is a kind
//	ft:id=manufacture.boat.the_boats_data_is_read_and_sound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheBoatsDataIsReadAndSound(t *testing.T) {
	t.Parallel()
	if boatError != nil {
		t.Fatal(boatError)
	}
	for _, name := range boatNamesAll() {
		if _, err := testKind(name); err != nil {
			t.Errorf("%s is not a kind: %v", name, err)
		}
	}
}

// TestEveryBoatIsMadeAtEveryDetailAndMeshes
//
//	tests: kindNamed, MakeWithComplexity, good.Things
//	behaviour: every boat is made and meshed at every detail from four seeds
//	ft:id=manufacture.boat.every_boat_is_made_at_every_detail_and_meshes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryBoatIsMadeAtEveryDetailAndMeshes(t *testing.T) {
	t.Parallel()
	for _, name := range boatNamesAll() {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, detail := range Complexities() {
			for number := range uint64(4) {
				made, err := MakeWithComplexity(row, sow(number), detail)
				if err != nil {
					t.Fatalf("%s at %s from %d: %v", name, detail, number, err)
				}
				if _, err := made.Things(maths.Local()); err != nil {
					t.Errorf("%s at %s from %d does not mesh: %v", name,
						detail, number, err)
				}
			}
		}
	}
}

// TestMoreDetailIsMoreFaces
//
//	tests: MakeWithComplexity, good.faces
//	behaviour: no boat has fewer faces at a higher detail than at the one before
//	ft:id=manufacture.boat.more_detail_is_more_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMoreDetailIsMoreFaces(t *testing.T) {
	t.Parallel()
	for _, name := range boatNamesAll() {
		row, _ := testKind(name)
		last := 0
		for _, detail := range Complexities() {
			made, err := MakeWithComplexity(row, sow(3), detail)
			if err != nil {
				t.Fatal(err)
			}
			if made.faces() < last {
				t.Errorf("%s at %s has %d faces, fewer than %d at the "+
					"detail before it", name, detail, made.faces(), last)
			}
			last = made.faces()
		}
	}
}

// TestEveryFigureSaysWhereItCameFrom
//
//	tests: based
//	behaviour: every boat figure and lamp names a known basis, some lengths recalled and one picked
//	ft:id=manufacture.boat.every_figure_says_where_it_came_from
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryFigureSaysWhereItCameFrom(t *testing.T) {
	t.Parallel()
	for name, design := range boatRead.Kinds {
		for key, row := range design.Ranges {
			if !based(row.Basis) {
				t.Errorf("%s's %s has the basis %q", name, key, row.Basis)
			}
		}
	}
	for _, name := range []string{boatSampan, boatFishing} {
		if boatRead.Kinds[name].Ranges["length"].Basis != boatRecalled {
			t.Errorf("the %s's length was recalled in the brief", name)
		}
	}
	if boatRead.Kinds[boatFerry].Ranges["length"].Basis != boatPicked {
		t.Errorf("the ferry's length was given no figure; it is picked")
	}
	for name, lamp := range boatRead.Lamps {
		if lamp.Basis != boatPicked || !based(lamp.ArcBasis) {
			t.Errorf("the lamp %s has a basis %q and an arc basis %q", name,
				lamp.Basis, lamp.ArcBasis)
		}
	}
}

// TestTheBoatsFloatOnTheirOrigin
//
//	tests: good.Bounds
//	behaviour: every boat reaches above and below the waterline and spans its origin
//	ft:id=manufacture.boat.the_boats_float_on_their_origin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheBoatsFloatOnTheirOrigin(t *testing.T) {
	t.Parallel()
	for _, name := range boatNamesAll() {
		for number := range uint64(6) {
			box := mustMake(t, name, number).Bounds()
			if !(box.Min.Y < 0 && box.Max.Y > 0) {
				t.Errorf("%s from %d spans %v to %v up, and the waterline "+
					"is at nought", name, number, box.Min.Y, box.Max.Y)
			}
			if !(box.Min.X < 0 && box.Max.X > 0 && box.Min.Z < 0 &&
				box.Max.Z > 0) {
				t.Errorf("%s from %d is not centred on its origin: %v",
					name, number, box)
			}
		}
	}
}

// hullLength is how far along z the lofts of a boat reach: its hull, decks
// and bulwarks, and not the gear, an outboard or a boom, that stands out of
// either end of them.
func hullLength(made good) float64 {
	low, high := math.Inf(1), math.Inf(-1)
	for _, piece := range made.parts {
		if _, lofted := piece.shape.(boatLoft); !lofted {
			continue
		}
		for _, face := range piece.skin() {
			for _, corner := range face {
				low, high = math.Min(low, corner.Z), math.Max(high, corner.Z)
			}
		}
	}
	return high - low
}

// stemReach is the most a design's stem can lean past the length drawn.
// The stem leans by the rake over the height of the bow's top above the keel
// as a share of the freeboard and draught, so the bow's top, which stands
// the freeboard, the spring, the camber and a rail over the waterline, leans
// the rake times that share: most with every figure at its largest over
// the freeboard and draught at their least.
func stemReach(design string) float64 {
	ranges := boatRead.Kinds[design].Ranges
	top := ranges["draught"].Most + ranges["freeboard"].Most +
		ranges["spring"].Most + ranges["camber"].Most + ranges["rail"].Most
	base := ranges["draught"].Least + ranges["freeboard"].Least
	return ranges["rake"].Most * top / base
}

// TestEachSeedMakesItsOwnBoatInsideTheDesignsRange
//
//	tests: makeOf
//	behaviour: 40 seeds give 30 or more hull lengths per design, each inside its range
//	ft:id=manufacture.boat.each_seed_makes_its_own_boat_inside_the_designs_range
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEachSeedMakesItsOwnBoatInsideTheDesignsRange(t *testing.T) {
	t.Parallel()
	for _, design := range boatDesigns {
		row := boatRead.Kinds[design].Ranges["length"]
		reach := stemReach(design)
		seen := map[float64]bool{}
		for number := range uint64(40) {
			long := hullLength(mustMake(t, design, number))
			seen[math.Round(long*1000)] = true
			if long < row.Least || long > row.Most+reach+1e-6 {
				t.Errorf("%s from %d is %v m long, outside %v to %v", design,
					number, long, row.Least, row.Most+reach)
			}
		}
		if len(seen) < 30 {
			t.Errorf("%s: forty seeds made only %d lengths", design, len(seen))
		}
	}
}

// A sampan of seed 5 has a fitting 1.6 m past the end of its hull, measured:
// the box of the whole boat is longer than its hull, and the hull is what
// the design's length is.
//
//	tests: good.Bounds
//	behaviour: gear makes a sampan's box more than 1 mm longer than its hull
//	ft:id=manufacture.boat.the_box_of_a_boat_with_gear_is_longer_than_its_hull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestTheBoxOfABoatWithGearIsLongerThanItsHull(t *testing.T) {
	made := mustMake(t, "sampan", 5)
	box := made.Bounds()
	if hull, whole := hullLength(made), box.Max.Z-box.Min.Z; !(hull <
		whole-1e-3) {
		t.Errorf("the hull is %v m long and the boat %v m", hull, whole)
	}
}

// TestABoatUnderWayShowsTheLightsItsRuleCalls
//
//	tests: makeOf
//	behaviour: under way, boats show side and stern lights, power vessels a masthead, none an anchor
//	ft:id=manufacture.boat.a_boat_under_way_shows_the_lights_its_rule_calls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABoatUnderWayShowsTheLightsItsRuleCalls(t *testing.T) {
	t.Parallel()
	for _, design := range boatDesigns {
		made := mustMake(t, design, 5)
		names := lampNames(made)
		for _, want := range []string{"port light", "starboard light",
			"stern light"} {
			if !slices.Contains(names, want) {
				t.Errorf("%s under way has no %s: %v", design, want, names)
			}
		}
		if slices.Contains(names, "anchor light") {
			t.Errorf("%s under way shows an anchor light", design)
		}
	}
	for _, design := range []string{boatFishing, boatFerry} {
		made := mustMake(t, design, 5)
		if !slices.Contains(lampNames(made),
			"masthead light") {
			t.Errorf("the %s is a power vessel and shows a masthead light",
				design)
		}
	}
}

// TestTheLightsShineWhereTheRulesSay
//
//	tests: light.angles
//	behaviour: side lights span 112.5 degrees red and green, stern 135 aft, masthead 225 ahead
//	ft:id=manufacture.boat.the_lights_shine_where_the_rules_say
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheLightsShineWhereTheRulesSay(t *testing.T) {
	t.Parallel()
	made := mustMake(t, boatFishing, 2)
	arcs := map[string]float64{"port light": 112.5, "starboard light": 112.5,
		"stern light": 135, "masthead light": 225}
	for _, one := range made.lights {
		want, ruled := arcs[one.name]
		if !ruled {
			continue
		}
		half, _ := one.made.angles()
		if got := half.InDegrees() * 2; math.Abs(got-want) > 1e-6 {
			t.Errorf("%s shines across %v degrees, not %v", one.name, got, want)
		}
	}
	for _, one := range made.lights {
		switch one.name {
		case "port light":
			if !(one.toward.X < 0 && one.toward.Z < 0) {
				t.Errorf("the port light looks %v, not to port and ahead",
					one.toward)
			}
			red, green, _ := tintOf(t, one)
			if !(red > 10*green) {
				t.Errorf("the port light is not red: %v, %v", red, green)
			}
		case "starboard light":
			if !(one.toward.X > 0 && one.toward.Z < 0) {
				t.Errorf("the starboard light looks %v, not to starboard "+
					"and ahead", one.toward)
			}
			red, green, _ := tintOf(t, one)
			if !(green > 10*red) {
				t.Errorf("the starboard light is not green: %v, %v", red,
					green)
			}
		case "stern light":
			if one.toward.Z != 1 {
				t.Errorf("the stern light looks %v, not aft", one.toward)
			}
		case "masthead light":
			if one.toward.Z != -1 {
				t.Errorf("the masthead light looks %v, not ahead", one.toward)
			}
		}
	}
}

// tintOf is a lamp's colour, red, green and blue.
func tintOf(t *testing.T, one lit) (red, green, blue float64) {
	t.Helper()
	colour, _, tinted := one.made.Tint()
	if !tinted {
		t.Fatalf("%s has no colour of its own", one.name)
	}
	return colour.R, colour.G, colour.B
}

// TestABoatAtAnchorShowsOneWhiteLightAllRound
//
//	tests: light.angles, light.Tint
//	behaviour: an anchored boat shows an untinted all-round anchor light and no running lights
//	ft:id=manufacture.boat.a_boat_at_anchor_shows_one_white_light_all_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABoatAtAnchorShowsOneWhiteLightAllRound(t *testing.T) {
	t.Parallel()
	for _, design := range boatDesigns {
		made := mustMake(t, design+anchoredLabel, 5)
		names := lampNames(made)
		for _, banned := range []string{"port light", "starboard light",
			"stern light", "masthead light"} {
			if slices.Contains(names, banned) {
				t.Errorf("%s at anchor shows a %s", design, banned)
			}
		}
		found := false
		for _, one := range made.lights {
			if one.name != "anchor light" {
				continue
			}
			found = true
			half, _ := one.made.angles()
			if math.Abs(half.InRadians()-math.Pi) > 1e-9 {
				t.Errorf("the anchor light of the %s does not shine all "+
					"round: %v", design, half.InDegrees())
			}
			if _, _, tinted := one.made.Tint(); tinted {
				t.Errorf("the anchor light of the %s is coloured", design)
			}
		}
		if !found {
			t.Errorf("the %s at anchor shows no anchor light: %v", design,
				names)
		}
	}
}

// TestEachDesignCarriesItsWorkingLights
//
//	tests: makeOf
//	behaviour: sampans carry lantern, fishing boats flood and ferries cabin lights, anchored or not
//	ft:id=manufacture.boat.each_design_carries_its_working_lights
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEachDesignCarriesItsWorkingLights(t *testing.T) {
	t.Parallel()
	want := map[string]string{boatSampan: "lantern", boatFishing: "flood",
		boatFerry: "cabin"}
	for design, lamp := range want {
		for _, name := range []string{design, design + anchoredLabel} {
			found := false
			for _, one := range lampNames(mustMake(t, name, 7)) {
				found = found || strings.HasPrefix(one, lamp+" light")
			}
			if !found {
				t.Errorf("%s has no %s", name, lamp)
			}
		}
	}
}

// TestARepeatedPartIsStoredOnceAndPlacedMany
//
//	tests: kindNamed, MakeWithComplexity
//	behaviour: the ferry's four or more lit windows are one stored mesh placed many times
//	ft:id=manufacture.boat.a_repeated_part_is_stored_once_and_placed_many
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestARepeatedPartIsStoredOnceAndPlacedMany(t *testing.T) {
	t.Parallel()
	row, _ := kindNamed(boatFerry)
	made, err := MakeWithComplexity(row, sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	windows := made.groups[boatWindow]
	if windows == nil || len(windows.Members()) < 4 {
		t.Fatalf("the ferry's lit windows are not shared as one mesh placed "+
			"many times: %v", windows)
	}
	if windows.StoredFaces() >= windows.FaceCount() {
		t.Errorf("the windows are stored %d faces for %d placed",
			windows.StoredFaces(), windows.FaceCount())
	}
}

// TestBuoyantIsTheBoatsAndTheAlfasAndNothingElse
//
//	tests: Buoyant
//	behaviour: boats float at waterline 0 and the alfa above its keel, and other kinds do not float
//	ft:id=manufacture.boat.buoyant_is_the_boats_and_the_alfas_and_nothing_else
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBuoyantIsTheBoatsAndTheAlfasAndNothingElse(t *testing.T) {
	t.Parallel()
	for _, name := range boatDesigns {
		afloat, floats := Buoyant(name)
		if !floats || afloat.Waterline.InMetres() != 0 {
			t.Errorf("%s: floats %v, waterline %v", name, floats,
				afloat.Waterline.InMetres())
		}
	}
	if afloat, floats := Buoyant("alfa"); !floats ||
		afloat.Waterline.InMetres() <= 0 {
		t.Errorf("the alfa floats at a waterline above its keel: %v, %v",
			floats, afloat.Waterline.InMetres())
	}
	for _, name := range []string{"spruce", "yurt", "sampans", ""} {
		if _, floats := Buoyant(name); floats {
			t.Errorf("%q does not float", name)
		}
	}
}

// TestAnUnsownSeedAndAnUnknownDetailMakeNoBoat
//
//	tests: kindNamed, makeOf, MakeWithComplexity, sow
//	behaviour: a sampan cannot be made from an unsown seed or at an unknown detail
//	ft:id=manufacture.boat.an_unsown_seed_and_an_unknown_detail_make_no_boat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAnUnsownSeedAndAnUnknownDetailMakeNoBoat(t *testing.T) {
	t.Parallel()
	row, _ := kindNamed(boatSampan)
	if _, err := makeOf(row, seed{}); err == nil {
		t.Error("an unsown seed made a boat")
	}
	if _, err := MakeWithComplexity(row, sow(1), "grand"); err == nil {
		t.Error("an unknown detail made a boat")
	}
}

// TestADataFileThatCannotMakeABoatIsRefused
//
//	tests: readBoats
//	behaviour: boat data with a bad basis, missing figure or lamp, or empty names is refused
//	ft:id=manufacture.boat.a_data_file_that_cannot_make_a_boat_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestADataFileThatCannotMakeABoatIsRefused(t *testing.T) {
	t.Parallel()
	text := string(boatRaw)
	broken := map[string]string{
		"a basis nobody knows": strings.Replace(text, "basis: picked",
			"basis: guessed", 1),
		"a lamp missing": strings.Replace(text, "  anchor: {",
			"  anchorage: {", 1),
		"a range nobody reads": strings.Replace(text, "      tyres: {",
			"      wheels: {", 1),
		"a hull figure missing": strings.Replace(text, "      bilge: {",
			"      bilgy: {", 1),
		"no figures read": strings.Replace(text, "read: \"", "read: \"\" #\"",
			1),
		"an arc past a turn": strings.Replace(text, "arc: 360", "arc: 400", 1),
		"a Chinese face and no Chinese names": strings.Replace(text,
			"chinese: {face: \"\", names: []}",
			"chinese: {face: \"some-face\", names: []}", 1),
		"lettering with no names": strings.Replace(text, "  names: [LUCKY STAR",
			"  names: [] #[LUCKY STAR", 1),
	}
	for what, raw := range broken {
		if raw == text {
			t.Fatalf("%s: the test's edit changed nothing", what)
		}
		if _, err := readBoats([]byte(raw)); err == nil {
			t.Errorf("a file with %s was read", what)
		}
	}
}

// boatLeastParts is the fewest real parts a boat has at its fullest detail:
// several hundred, the bar for a made thing.
const boatLeastParts = 200

// TestEveryBoatHasHundredsOfRealPartsAtTheFullestDetail
//
//	tests: kindNamed, MakeWithComplexity, good.PartCount
//	behaviour: at demo detail every boat design has at least the set least number of parts
//	ft:id=manufacture.boat.every_boat_has_hundreds_of_real_parts_at_the_fullest_detail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryBoatHasHundredsOfRealPartsAtTheFullestDetail(t *testing.T) {
	t.Parallel()
	for _, name := range boatDesigns {
		row, _ := kindNamed(name)
		made, err := MakeWithComplexity(row, sow(2), "demo")
		if err != nil {
			t.Fatal(err)
		}
		if made.PartCount() < boatLeastParts {
			t.Errorf("%s has %d parts at demo, fewer than %d", name,
				made.PartCount(), boatLeastParts)
		}
	}
}

// TestFewerPartsAtEachLowerDetail
//
//	tests: MakeWithComplexity, good.PartCount
//	behaviour: no boat design has fewer parts at a higher detail than at the one before
//	ft:id=manufacture.boat.fewer_parts_at_each_lower_detail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFewerPartsAtEachLowerDetail(t *testing.T) {
	t.Parallel()
	for _, name := range boatDesigns {
		row, _ := testKind(name)
		last := 0
		for _, detail := range Complexities() {
			made, err := MakeWithComplexity(row, sow(2), detail)
			if err != nil {
				t.Fatal(err)
			}
			if made.PartCount() < last {
				t.Errorf("%s at %s has %d parts, fewer than %d at the "+
					"detail before it", name, detail, made.PartCount(), last)
			}
			last = made.PartCount()
		}
	}
}

// TestNoTwoBoatsOfAKindHaveTheSameClutter
//
//	tests: kindNamed, MakeWithComplexity, good.PartCount
//	behaviour: six seeds of each boat design give at least three different part counts
//	ft:id=manufacture.boat.no_two_boats_of_a_kind_have_the_same_clutter
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestNoTwoBoatsOfAKindHaveTheSameClutter(t *testing.T) {
	t.Parallel()
	for _, name := range boatDesigns {
		row, _ := kindNamed(name)
		counts := map[int]bool{}
		for number := range uint64(6) {
			made, err := MakeWithComplexity(row, sow(number+1), "demo")
			if err != nil {
				t.Fatal(err)
			}
			counts[made.PartCount()] = true
		}
		if len(counts) < 3 {
			t.Errorf("six %s boats have %d different counts of parts", name,
				len(counts))
		}
	}
}

// TestThePaintedLettersAreRealPartsOnTheHull
//
//	tests: kindNamed, MakeWithComplexity
//	behaviour: demo boats carry eight or more letter parts, and their silhouettes none
//	ft:id=manufacture.boat.the_painted_letters_are_real_parts_on_the_hull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestThePaintedLettersAreRealPartsOnTheHull(t *testing.T) {
	t.Parallel()
	for _, name := range boatDesigns {
		row, _ := kindNamed(name)
		made, err := MakeWithComplexity(row, sow(2), "demo")
		if err != nil {
			t.Fatal(err)
		}
		letters := made.groups[boatLetter]
		if letters == nil || len(letters.Members()) < 8 {
			t.Errorf("%s carries no painted letters as parts: %v", name,
				letters)
		}
		silhouette, _ := MakeWithComplexity(row, sow(2), "hull")
		if silhouette.groups[boatLetter] != nil {
			t.Errorf("%s at its silhouette carries letters", name)
		}
	}
}

// TestTheBoatsNumbersAreFourDigitsAndTheNamesComeFromTheData
//
//	tests: boat
//	behaviour: a fishing boat gets a four-digit number and a name and face from the data
//	ft:id=manufacture.boat.the_boats_numbers_are_four_digits_and_the_names_come_from_the_data
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestTheBoatsNumbersAreFourDigitsAndTheNamesComeFromTheData(t *testing.T) {
	t.Parallel()
	craft := boatRow{design: boatFishing}.craft(sow(5), boatDemo)
	number := craft.number()
	if len(number) != 4 || strings.Trim(number, "0123456789") != "" {
		t.Errorf("the number %q is not four digits", number)
	}
	face, words := craft.name()
	if face != boatRead.Lettering.Face ||
		!slices.Contains(boatRead.Lettering.Names, words) {
		t.Errorf("the name %q in %q is not the data's", words, face)
	}
}

// A boat's draught is the most of its design's range, under way or at
// anchor, and it is no more than any hull the design draws.
//
//	tests: BoatDraught, newBoatHull
//	behaviour: no boat hull from 16 seeds draws more than its design's stated draught
//	ft:id=manufacture.boat.a_boat_draught_is_the_most_its_design_draws
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestABoatDraughtIsTheMostItsDesignDraws(t *testing.T) {
	t.Parallel()
	for _, name := range boatDesigns {
		most, boat := BoatDraught(name)
		if !boat || !(most > 0) {
			t.Fatalf("%s: draught %v, boat %v", name, most, boat)
		}
		design := boatRead.Kinds[name]
		for index := range uint64(16) {
			hull := newBoatHull(design, sow(index+1), 0)
			if hull.draught > most {
				t.Errorf("%s from seed %d draws %v, over the most %v", name,
					index+1, hull.draught, most)
			}
		}
	}
}

// Anti-test: a kind that is not a boat has no draught, and the Alfa, which
// floats by its own waterline, is not given one.
//
//	tests: BoatDraught
//	behaviour: a tree, a terrace, the alfa and an empty name have no boat draught
//	ft:id=manufacture.boat.a_kind_that_is_not_a_boat_has_no_draught
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAKindThatIsNotABoatHasNoDraught(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"spruce", "terrace-groningen", alfaKind, ""} {
		if most, boat := BoatDraught(name); boat || most != 0 {
			t.Errorf("%s: draught %v, boat %v", name, most, boat)
		}
	}
}
