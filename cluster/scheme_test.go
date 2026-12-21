// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cluster_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/swatches"
)

// The tolerances these tests allow, each picked by the cluster work,
// 2026-12-14.
const (
	// exact is for values that are whole by definition: the curve maps
	// nought to nought and one to one. 1e-9 is far above float64's error
	// of about 1e-16 and far below any slip in the working.
	exact = 1e-9
	// handWorked is for values worked by hand to six places. 1e-5 is ten
	// times the half unit of the last place kept, so rounding in the
	// working cannot fail a right answer, and it is far smaller than the
	// gap to any wrong curve (a pure power law gives 0.2 for mid grey).
	handWorked = 1e-5
)

// A scheme to work with, picked by the cluster work, 2026-12-14: a day
// scheme with two roles in digits and one as a swatch of the paint box.
var day = cluster.Scheme{
	Name: "day",
	Roles: map[string]string{
		cluster.RoleFace: "#ffffff",
		cluster.RoleInk:  "#000000",
		cluster.RoleGlow: "sea",
	},
}

// lightOf is a scheme's colour for a role, or the test stops.
func lightOf(t *testing.T, scheme cluster.Scheme, role string) maths.Light {
	t.Helper()
	got, err := scheme.Light(role)
	if err != nil {
		t.Fatalf("role %q: %v", role, err)
	}
	return got
}

// isNear is whether a light is within a tolerance of what is wanted, part
// by part.
func isNear(got, want maths.Light, tolerance float64) bool {
	return math.Abs(got.R-want.R) <= tolerance &&
		math.Abs(got.G-want.G) <= tolerance &&
		math.Abs(got.B-want.B) <= tolerance
}

// oneColour is a scheme with one role, "x", written as given.
func oneColour(colour string) cluster.Scheme {
	return cluster.Scheme{
		Name: "one", Roles: map[string]string{"x": colour}}
}

// refused stops the test unless the colour is refused by Light with an
// error that wraps ErrCluster.
func refused(t *testing.T, colour string) {
	t.Helper()
	_, err := oneColour(colour).Light("x")
	if err == nil {
		t.Errorf("colour %q was not refused", colour)
		return
	}
	if !errors.Is(err, cluster.ErrCluster) {
		t.Errorf("colour %q: error %v is not ErrCluster", colour, err)
	}
}

// TestASchemeGivesTheColourOfTheRoleAsked
//
//	tests: Scheme.Light
//	behaviour: each role gives its own colour, not another's
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_scheme_gives_the_colour_of_the_role_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASchemeGivesTheColourOfTheRoleAsked(t *testing.T) {
	// Defined: #ffffff is full white, 1,1,1, and #000000 is 0,0,0 (see
	// the hex test). Face is white and ink is black, so asking for each
	// by name gives the two different lights.
	white := maths.RGB(1, 1, 1)
	black := maths.RGB(0, 0, 0)
	got := lightOf(t, day, cluster.RoleFace)
	if !isNear(got, white, exact) {
		t.Errorf("face is %v, want %v", got, white)
	}
	got = lightOf(t, day, cluster.RoleInk)
	if !isNear(got, black, exact) {
		t.Errorf("ink is %v, want %v", got, black)
	}
}

// TestARoleTheSchemeLacksIsRefused
//
//	tests: Scheme.Light
//	behaviour: a role the scheme does not give is an ErrCluster
//	anti-test of: TestASchemeGivesTheColourOfTheRoleAsked
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_role_the_scheme_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoleTheSchemeLacksIsRefused(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: "needle", which is a
	// standard role that day does not give, an empty role, and a
	// capitalised "Face" next to the "face" it does have.
	for _, role := range []string{cluster.RoleNeedle, "", "Face"} {
		_, err := day.Light(role)
		if err == nil {
			t.Errorf("role %q was not refused", role)
			continue
		}
		if !errors.Is(err, cluster.ErrCluster) {
			t.Errorf("role %q: %v is not ErrCluster", role, err)
		}
	}
}

// TestAHexColourIsMadeLinearByTheSRGBCurve
//
//	tests: Scheme.Light
//	behaviour: hex digits are screen values made linear by the sRGB curve
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_hex_colour_is_made_linear_by_the_srgb_curve
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHexColourIsMadeLinearByTheSRGBCurve(t *testing.T) {
	// The sRGB curve takes a screen value v in 0..1 to linear light
	// ((v + 0.055) / 1.055) ^ 2.4 when v is above 0.04045. Working:
	//   #ffffff: v = 255/255 = 1. (1.055 / 1.055) ^ 2.4 = 1. Each is 1.
	//   #000000: v = 0, in the straight part, 0 / 12.92 = 0.
	//   #808080: v = 128/255 = 0.50196. (0.50196 + 0.055) / 1.055 =
	//   0.55696 / 1.055 = 0.52793. ln 0.52793 = -0.63880, times 2.4 is
	//   -1.53313, and e ^ -1.53313 = 0.21586, the same for each part.
	// The colours were picked by the cluster work, 2026-12-14: the three
	// above, and the pure lamps, to show red, green and blue are read in
	// that order.
	const midGrey = 0.21586 // worked above for #808080
	cases := []struct {
		colour string
		want   maths.Light
		within float64
	}{
		{"#ffffff", maths.RGB(1, 1, 1), exact},
		{"#000000", maths.RGB(0, 0, 0), exact},
		{"#808080", maths.RGB(midGrey, midGrey, midGrey), handWorked},
		{"#ff0000", maths.RGB(1, 0, 0), exact},
		{"#00ff00", maths.RGB(0, 1, 0), exact},
		{"#0000ff", maths.RGB(0, 0, 1), exact},
	}
	for _, c := range cases {
		got := lightOf(t, oneColour(c.colour), "x")
		if !isNear(got, c.want, c.within) {
			t.Errorf("%s reads %v, want %v", c.colour, got, c.want)
		}
	}
}

// TestABadWritingOfAHexColourIsRefused
//
//	tests: Scheme.Light
//	behaviour: no hash, wrong digit count or a non-hex digit is refused
//	anti-test of: TestAHexColourIsMadeLinearByTheSRGBCurve
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_bad_writing_of_a_hex_colour_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABadWritingOfAHexColourIsRefused(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: each is "#ffffff" with one
	// thing wrong, so each is the nearest bad writing to a good one: no
	// hash, five digits, seven digits, three digits, and a g, the letter
	// after f, for a digit.
	for _, colour := range []string{
		"ffffff", "#fffff", "#fffffff", "#fff", "#fffffg"} {
		refused(t, colour)
	}
}

// TestAHexColourMayBeWrittenInCapitals
//
//	tests: Scheme.Light
//	behaviour: upper-case hex digits read as the lower-case ones do
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_hex_colour_may_be_written_in_capitals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHexColourMayBeWrittenInCapitals(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: #FFFFFF, which is #ffffff,
	// so 1,1,1, and #FF00FF, which is red and blue at full: 1,0,1. Each
	// digit F is 15, and FF is 255, so v = 1 and the curve gives 1.
	white := lightOf(t, oneColour("#FFFFFF"), "x")
	if !isNear(white, maths.RGB(1, 1, 1), exact) {
		t.Errorf("#FFFFFF reads %v, want 1,1,1", white)
	}
	magenta := lightOf(t, oneColour("#FF00FF"), "x")
	if !isNear(magenta, maths.RGB(1, 0, 1), exact) {
		t.Errorf("#FF00FF reads %v, want 1,0,1", magenta)
	}
}

// TestACapitalLetterPastFIsNotAHexDigit
//
//	tests: Scheme.Light
//	behaviour: the capital after F is refused like the lower-case g
//	anti-test of: TestAHexColourMayBeWrittenInCapitals
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_capital_letter_past_f_is_not_a_hex_digit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACapitalLetterPastFIsNotAHexDigit(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: G is the letter after F,
	// so "#FFFFFG" and "#GG00FF" are the nearest bad writings to the
	// good capitals above.
	refused(t, "#FFFFFG")
	refused(t, "#GG00FF")
}

// TestASwatchNameReadsAsThePaintBoxGivesIt
//
//	tests: Scheme.Light
//	behaviour: a swatch name reads as the same swatch in scrith's paint box
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_swatch_name_reads_as_the_paint_box_gives_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASwatchNameReadsAsThePaintBoxGivesIt(t *testing.T) {
	// The expected light is the paint box's own answer, swatches.Light of
	// the swatch swatches.Named finds, which is not the code under test.
	// The names were picked by the cluster work, 2026-12-14, from the
	// paint box's named.go: sea is a paint, red a lamp at full, daylight
	// libtheme's white, and tungsten a lamp that may be brighter than one.
	for _, name := range []string{"sea", "red", "daylight", "tungsten"} {
		found, ok := swatches.Named(name)
		if !ok {
			t.Fatalf("the paint box has no %q", name)
		}
		want := swatches.Light(found)
		got := lightOf(t, oneColour(name), "x")
		if !isNear(got, want, exact) {
			t.Errorf("%q reads %v, paint box %v", name, got, want)
		}
	}
}

// TestAnUnknownSwatchNameIsRefused
//
//	tests: Scheme.Light
//	behaviour: a name the paint box lacks, and that is not hex, is refused
//	anti-test of: TestASwatchNameReadsAsThePaintBoxGivesIt
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.an_unknown_swatch_name_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnknownSwatchNameIsRefused(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: "seaweed", which begins
	// with the name of a swatch, "sea", but is not one; "sea " with a
	// space, and the empty name. Each is checked to be missing from the
	// paint box first, so the test is about the name and not the box.
	for _, name := range []string{"seaweed", "sea ", ""} {
		if _, ok := swatches.Named(name); ok {
			t.Fatalf("the paint box has %q after all", name)
		}
		refused(t, name)
	}
}

// TestASchemeWithANameAndReadableColoursValidates
//
//	tests: Scheme.Validate
//	behaviour: a named scheme whose colours all read is accepted
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_scheme_with_a_name_and_readable_colours_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASchemeWithANameAndReadableColoursValidates(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: day, which has hex and a
	// swatch name, and a named scheme with no roles at all, which has no
	// colour that cannot be read.
	if err := day.Validate(); err != nil {
		t.Errorf("day was refused: %v", err)
	}
	empty := cluster.Scheme{Name: "empty"}
	if err := empty.Validate(); err != nil {
		t.Errorf("a scheme with no roles was refused: %v", err)
	}
}

// TestASchemeWithNoNameOrAColourThatCannotBeReadIsRefused
//
//	tests: Scheme.Validate
//	behaviour: no name, a bad hex or an unknown swatch is refused
//	anti-test of: TestASchemeWithANameAndReadableColoursValidates
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.a_scheme_with_no_name_or_a_colour_that_cannot_be_read_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASchemeWithNoNameOrAColourThatCannotBeReadIsRefused(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: day with its name taken
	// away, day with its face one digit short ("#fffff"), and day with
	// its glow a swatch the paint box lacks ("seaweed"). Each is one
	// fault away from the good scheme.
	bad := map[string]cluster.Scheme{
		"no name": {Name: "", Roles: day.Roles},
		"short hex": day.With("day", map[string]string{
			cluster.RoleFace: "#fffff"}),
		"unknown swatch": day.With("day", map[string]string{
			cluster.RoleGlow: "seaweed"}),
	}
	for label, scheme := range bad {
		err := scheme.Validate()
		if err == nil {
			t.Errorf("%s: was not refused", label)
			continue
		}
		if !errors.Is(err, cluster.ErrCluster) {
			t.Errorf("%s: error %v is not ErrCluster", label, err)
		}
	}
}

// TestHasIsTrueWhenEveryRoleAskedIsGiven
//
//	tests: Scheme.Has
//	behaviour: with every role present Has says so and names none missing
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.has_is_true_when_every_role_asked_is_given
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHasIsTrueWhenEveryRoleAskedIsGiven(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: two roles of day, the
	// three it has, in a different order, and none at all, for which
	// nothing can be lacking.
	asked := [][]string{
		{cluster.RoleFace, cluster.RoleInk},
		{cluster.RoleGlow, cluster.RoleInk, cluster.RoleFace},
		nil,
	}
	for _, roles := range asked {
		missing, ok := day.Has(roles...)
		if !ok || missing != "" {
			t.Errorf("Has(%v) = %q, %v", roles, missing, ok)
		}
	}
}

// TestHasNamesTheFirstRoleMissingInTheOrderAsked
//
//	tests: Scheme.Has
//	behaviour: with a role missing Has is false and names the first one
//	anti-test of: TestHasIsTrueWhenEveryRoleAskedIsGiven
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.has_names_the_first_role_missing_in_the_order_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHasNamesTheFirstRoleMissingInTheOrderAsked(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: day lacks needle and lit.
	// Asked face, needle, lit: needle comes first. Asked lit, needle: lit
	// does, so the order asked and not the order of the roles decides.
	// Asked face, ink and lit: the last alone is missing. A scheme with
	// no roles at all lacks the first asked.
	cases := []struct {
		scheme  cluster.Scheme
		asked   []string
		missing string
	}{
		{day, []string{cluster.RoleFace, cluster.RoleNeedle,
			cluster.RoleLit}, cluster.RoleNeedle},
		{day, []string{cluster.RoleLit, cluster.RoleNeedle},
			cluster.RoleLit},
		{day, []string{cluster.RoleFace, cluster.RoleInk,
			cluster.RoleLit}, cluster.RoleLit},
		{cluster.Scheme{}, []string{cluster.RoleFace},
			cluster.RoleFace},
	}
	for _, c := range cases {
		missing, ok := c.scheme.Has(c.asked...)
		if ok || missing != c.missing {
			t.Errorf("Has(%v) = %q, %v; want %q, false",
				c.asked, missing, ok, c.missing)
		}
	}
}

// TestWithChangesOneRoleAndNamesTheNewScheme
//
//	tests: Scheme.With
//	behaviour: the new scheme has the new name and the changed role
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.with_changes_one_role_and_names_the_new_scheme
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithChangesOneRoleAndNamesTheNewScheme(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: night, with the face of
	// day changed from white to black and nothing else. The ink and the
	// glow are not mentioned, so they are what day has: #000000 and sea.
	night := day.With("night", map[string]string{
		cluster.RoleFace: "#000000"})
	if night.Name != "night" {
		t.Errorf("the name is %q, want night", night.Name)
	}
	want := map[string]string{
		cluster.RoleFace: "#000000",
		cluster.RoleInk:  "#000000",
		cluster.RoleGlow: "sea",
	}
	if len(night.Roles) != len(want) {
		t.Errorf("night has %d roles, want %d",
			len(night.Roles), len(want))
	}
	for role, colour := range want {
		if night.Roles[role] != colour {
			t.Errorf("night %s is %q, want %q",
				role, night.Roles[role], colour)
		}
	}
}

// TestWithLeavesTheSchemeItCameFromAsItWas
//
//	tests: Scheme.With
//	behaviour: the original keeps its name and its role as they were
//	anti-test of: TestWithChangesOneRoleAndNamesTheNewScheme
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.with_leaves_the_scheme_it_came_from_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithLeavesTheSchemeItCameFromAsItWas(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the same change as the
	// test above. Day must still be day, with its face #ffffff and its
	// three roles, and the map it was given must not have been written.
	original := cluster.Scheme{
		Name: "day",
		Roles: map[string]string{
			cluster.RoleFace: "#ffffff",
			cluster.RoleInk:  "#000000",
			cluster.RoleGlow: "sea",
		},
	}
	changes := map[string]string{cluster.RoleFace: "#000000"}
	_ = original.With("night", changes)
	if original.Name != "day" {
		t.Errorf("the name is now %q, want day", original.Name)
	}
	if original.Roles[cluster.RoleFace] != "#ffffff" {
		t.Errorf("face is now %q", original.Roles[cluster.RoleFace])
	}
	if len(original.Roles) != 3 {
		t.Errorf("day has %d roles now, want 3", len(original.Roles))
	}
	if len(changes) != 1 || changes[cluster.RoleFace] != "#000000" {
		t.Errorf("the changes given were altered: %v", changes)
	}
}

// TestWithAddsARoleTheSchemeDidNotHave
//
//	tests: Scheme.With
//	behaviour: a role not in the scheme is added and the others stay
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.with_adds_a_role_the_scheme_did_not_have
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithAddsARoleTheSchemeDidNotHave(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: day plus a needle in red,
	// which day lacked. The new scheme has the four roles: face, ink,
	// glow and needle, and its needle is "red".
	dawn := day.With("dawn", map[string]string{cluster.RoleNeedle: "red"})
	if len(dawn.Roles) != 4 {
		t.Errorf("dawn has %d roles, want 4", len(dawn.Roles))
	}
	if dawn.Roles[cluster.RoleNeedle] != "red" {
		t.Errorf("needle is %q", dawn.Roles[cluster.RoleNeedle])
	}
	if dawn.Roles[cluster.RoleFace] != "#ffffff" {
		t.Errorf("face is %q", dawn.Roles[cluster.RoleFace])
	}
	if missing, ok := dawn.Has(cluster.RoleNeedle); !ok {
		t.Errorf("dawn lacks %q", missing)
	}
}

// TestTheSchemeWithoutTheAddedRoleStillLacksIt
//
//	tests: Scheme.With
//	behaviour: the original lacks the added role, and shares no map
//	anti-test of: TestWithAddsARoleTheSchemeDidNotHave
//	added: 2026-12-14
//
//	ft:id=cluster.scheme.the_scheme_without_the_added_role_still_lacks_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSchemeWithoutTheAddedRoleStillLacksIt(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: with a needle added, day
	// still lacks needle, and has its three roles. A role written into
	// the new scheme's map afterwards ("bezel") must not appear in day,
	// which shows the two do not share a map.
	original := cluster.Scheme{
		Name: "day",
		Roles: map[string]string{
			cluster.RoleFace: "#ffffff",
			cluster.RoleInk:  "#000000",
			cluster.RoleGlow: "sea",
		},
	}
	dawn := original.With("dawn", map[string]string{
		cluster.RoleNeedle: "red"})
	missing, ok := original.Has(cluster.RoleNeedle)
	if ok || missing == "" {
		t.Errorf("day has needle after With: %q, %v", missing, ok)
	}
	if len(original.Roles) != 3 {
		t.Errorf("day has %d roles now, want 3", len(original.Roles))
	}
	dawn.Roles[cluster.RoleBezel] = "#123456"
	if _, found := original.Roles[cluster.RoleBezel]; found {
		t.Errorf("day's roles share a map with the new scheme")
	}
}
