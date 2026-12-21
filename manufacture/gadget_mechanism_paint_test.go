// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// cockpitHex is a cockpit's blue grey as a screen shows it: picked, by
// the cockpit work, 2026-12-15, as the paint the work was asked for.
const cockpitHex = "#3d4a55"

// cockpitRedLight is the red of cockpitHex as linear light, worked by
// hand: 0x3d is 61, and 61 / 255 is 0.239216; over the sRGB toe
// (0.04045), so (0.239216 + 0.055) / 1.055 is 0.278878, and
// 0.278878 to the power 2.4 is exp(2.4 * ln 0.278878) =
// exp(2.4 * -1.276981) = exp(-3.064754) = 0.046665.
const cockpitRedLight = 0.046665

// cockpitGreenLight is the green of cockpitHex as linear light: 0x4a is
// 74, 74 / 255 is 0.290196, (0.290196 + 0.055) / 1.055 is 0.327200, and
// 0.327200 to the power 2.4 is 0.068478.
const cockpitGreenLight = 0.068478

// cockpitBlueLight is the blue of cockpitHex as linear light: 0x55 is 85,
// 85 / 255 is 0.333333, (0.333333 + 0.055) / 1.055 is 0.368088, and that
// to the power 2.4 is 0.090842.
const cockpitBlueLight = 0.090842

// lightClose is how near a worked light must be: picked, by the cockpit
// work, 2026-12-15, as the rounding of the sixth decimal and some.
const lightClose = 1e-5

// cockpitGloss is the gloss of the cockpit paint: picked, by the cockpit
// work, 2026-12-15, as the semi-matt of a dashboard, the figure the task
// gave.
const cockpitGloss = 0.2

// paintProfile is a profile of one box wearing finish, with the paints
// block given, and the parts' ids and finishes in wearing.
func paintProfile(paints string, wearing ...string) string {
	var parts strings.Builder
	for at, finish := range wearing {
		fmt.Fprintf(&parts, "  - {id: box%d, at: [%d, 0, 0], solid: "+
			"{kind: box, finish: %s, size: [1, 1, 1]}}\n", at, at, finish)
	}
	return "version: gadget-assembly/v1\nname: paint-study\n" +
		"title: \"A box in paint\"\nfiction: true\n" +
		"geometry-notes: \"A box, picked.\"\n" + paints + "parts:\n" +
		parts.String()
}

// cockpitPaints is a paints block writing the cockpit grey.
const cockpitPaints = "paints: {cockpit-grey: {colour: \"" + cockpitHex +
	"\", gloss: 0.2}}\n"

// madeWorn reads a profile and makes it, and says what each part wears,
// in order.
func madeWorn(t *testing.T, raw string,
	load func(string) ([]byte, error)) []*thing.Material {
	t.Helper()
	row, err := ReadGadgetAssemblyWithLibraries("paint.yaml", []byte(raw), "",
		load)
	if err != nil {
		t.Fatal(err)
	}
	view, _, err := gadgetAssemblyView(row)
	if err != nil {
		t.Fatal(err)
	}
	made, err := view.madeAt(sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	worn := make([]*thing.Material, len(made.native))
	for at, piece := range made.native {
		worn[at] = piece.Material
	}
	return worn
}

// TestAGoodPaintBecomesAMaterialOfItsNameColourAndGloss
//
//	tests: profilePaints
//	behaviour: a paint gives a material named paint and its name, in its colour as light, with its gloss
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_good_paint_becomes_a_material_of_its_name_colour_and_gloss
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGoodPaintBecomesAMaterialOfItsNameColourAndGloss(t *testing.T) {
	made, err := profilePaints(map[string]mechanismPaint{
		"cockpit-grey": {Colour: cockpitHex, Gloss: cockpitGloss}})
	if err != nil {
		t.Fatal(err)
	}
	got := made["cockpit-grey"]
	if len(made) != 1 || got == nil {
		t.Fatalf("one paint gave %v", made)
	}
	if got.Name != "paint cockpit-grey" {
		t.Errorf("named %q, want %q", got.Name, "paint cockpit-grey")
	}
	want := maths.RGB(cockpitRedLight, cockpitGreenLight, cockpitBlueLight)
	for channel, pair := range [][2]float64{{got.Colour.R, want.R},
		{got.Colour.G, want.G}, {got.Colour.B, want.B}} {
		if math.Abs(pair[0]-pair[1]) > lightClose {
			t.Errorf("channel %d is %v, want %v", channel, pair[0], pair[1])
		}
	}
	if got.Gloss != cockpitGloss {
		t.Errorf("gloss %v, want %v", got.Gloss, cockpitGloss)
	}
	if got.Metal != nil {
		t.Error("a paint wears a metal")
	}
}

// TestAColourOfFiveDigitsIsNoPaint
//
//	tests: profilePaints
//	behaviour: the cockpit grey with one digit short is refused, naming the paint
//	anti-test of: TestAGoodPaintBecomesAMaterialOfItsNameColourAndGloss
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_colour_of_five_digits_is_no_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAColourOfFiveDigitsIsNoPaint(t *testing.T) {
	short := cockpitHex[:len(cockpitHex)-1]
	_, err := profilePaints(map[string]mechanismPaint{
		"cockpit-grey": {Colour: short, Gloss: cockpitGloss}})
	if err == nil || !strings.Contains(err.Error(), "cockpit-grey") {
		t.Fatalf("a colour of five digits: want an error naming the paint, "+
			"got %v", err)
	}
}

// TestANameThatIsNotAMechanismNameIsRefused
//
//	tests: profilePaints
//	behaviour: capitals, a leading digit, an underscore and an empty name are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_name_that_is_not_a_mechanism_name_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANameThatIsNotAMechanismNameIsRefused(t *testing.T) {
	for _, name := range []string{"Cockpit", "9-grey", "cockpit_grey", ""} {
		_, err := profilePaints(map[string]mechanismPaint{
			name: {Colour: cockpitHex}})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("name %q: want an error naming it, got %v", name, err)
		}
	}
}

// TestTheNearestNamesThatAreMechanismNamesAreAccepted
//
//	tests: profilePaints
//	behaviour: a lower case name with digits and hyphens, and a single letter, are accepted
//	anti-test of: TestANameThatIsNotAMechanismNameIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.the_nearest_names_that_are_mechanism_names_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheNearestNamesThatAreMechanismNamesAreAccepted(t *testing.T) {
	for _, name := range []string{"cockpit", "g-9", "c", "cockpit-grey-2"} {
		made, err := profilePaints(map[string]mechanismPaint{
			name: {Colour: cockpitHex}})
		if err != nil || made[name] == nil {
			t.Errorf("name %q: refused: %v", name, err)
		}
	}
}

// TestAPaintNamedLikeAKitFinishOrAWoodIsRefused
//
//	tests: profilePaints
//	behaviour: a paint called steel, titanium or oak is refused, saying which
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_paint_named_like_a_kit_finish_or_a_wood_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPaintNamedLikeAKitFinishOrAWoodIsRefused(t *testing.T) {
	for _, name := range []string{"steel", mechanismTitanium, "oak"} {
		_, err := profilePaints(map[string]mechanismPaint{
			name: {Colour: cockpitHex}})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("name %q: want an error naming it, got %v", name, err)
		}
	}
}

// TestAPaintNamedNearAKitFinishIsAccepted
//
//	tests: profilePaints
//	behaviour: steel-blue, titanium-grey and oaken are not finishes and are accepted
//	anti-test of: TestAPaintNamedLikeAKitFinishOrAWoodIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_paint_named_near_a_kit_finish_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPaintNamedNearAKitFinishIsAccepted(t *testing.T) {
	for _, name := range []string{"steel-blue", "titanium-grey", "oaken"} {
		made, err := profilePaints(map[string]mechanismPaint{
			name: {Colour: cockpitHex}})
		if err != nil || made[name] == nil {
			t.Errorf("name %q: refused: %v", name, err)
		}
	}
}

// TestColoursThatDoNotReadAreRefused
//
//	tests: profilePaints
//	behaviour: no hash, a non-digit, eight digits and an unknown swatch name are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.colours_that_do_not_read_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestColoursThatDoNotReadAreRefused(t *testing.T) {
	for _, colour := range []string{"3d4a55", "#3d4a5g", "#3d4a55ff",
		"no-such-swatch", ""} {
		_, err := profilePaints(map[string]mechanismPaint{
			"cockpit-grey": {Colour: colour}})
		if err == nil || !strings.Contains(err.Error(), "cockpit-grey") {
			t.Errorf("colour %q: want an error naming the paint, got %v",
				colour, err)
		}
	}
}

// TestAHashAndSixDigitsReadInEitherCase
//
//	tests: profilePaints
//	behaviour: the grey in capitals and the black and white extremes are accepted
//	anti-test of: TestColoursThatDoNotReadAreRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_hash_and_six_digits_read_in_either_case
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHashAndSixDigitsReadInEitherCase(t *testing.T) {
	for _, colour := range []string{"#3D4A55", "#000000", "#ffffff"} {
		made, err := profilePaints(map[string]mechanismPaint{
			"cockpit-grey": {Colour: colour}})
		if err != nil || made["cockpit-grey"] == nil {
			t.Errorf("colour %q: refused: %v", colour, err)
		}
	}
}

// TestAGlossThatIsNotFiniteOrOutsideNoughtToOneIsRefused
//
//	tests: profilePaints
//	behaviour: not a number, infinity, just under nought and just over one are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_gloss_that_is_not_finite_or_outside_nought_to_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGlossThatIsNotFiniteOrOutsideNoughtToOneIsRefused(t *testing.T) {
	for _, gloss := range []float64{math.NaN(), math.Inf(1), math.Inf(-1),
		-0.01, 1.01} {
		_, err := profilePaints(map[string]mechanismPaint{
			"cockpit-grey": {Colour: cockpitHex, Gloss: gloss}})
		if err == nil || !strings.Contains(err.Error(), "cockpit-grey") {
			t.Errorf("gloss %v: want an error naming the paint, got %v",
				gloss, err)
		}
	}
}

// TestGlossNoughtAndOneAreAccepted
//
//	tests: profilePaints
//	behaviour: the edges of the range, dead flat and one, are accepted as they stand
//	anti-test of: TestAGlossThatIsNotFiniteOrOutsideNoughtToOneIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.gloss_nought_and_one_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestGlossNoughtAndOneAreAccepted(t *testing.T) {
	for _, gloss := range []float64{0, 1} {
		made, err := profilePaints(map[string]mechanismPaint{
			"cockpit-grey": {Colour: cockpitHex, Gloss: gloss}})
		if err != nil || made["cockpit-grey"] == nil ||
			made["cockpit-grey"].Gloss != gloss {
			t.Errorf("gloss %v: refused or changed: %v", gloss, err)
		}
	}
}

// TestNoPaintsGiveNoneAndNoError
//
//	tests: profilePaints
//	behaviour: a profile that writes no paints gets none, from nil and from an empty block
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.no_paints_give_none_and_no_error
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoPaintsGiveNoneAndNoError(t *testing.T) {
	for _, written := range []map[string]mechanismPaint{nil,
		{}} {
		made, err := profilePaints(written)
		if err != nil || len(made) != 0 {
			t.Errorf("no paints gave %v, %v", made, err)
		}
	}
}

// TestTwoPaintsGiveTwoMaterials
//
//	tests: profilePaints
//	behaviour: two paints written give two materials, each its own
//	anti-test of: TestNoPaintsGiveNoneAndNoError
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.two_paints_give_two_materials
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoPaintsGiveTwoMaterials(t *testing.T) {
	made, err := profilePaints(map[string]mechanismPaint{
		"cockpit-grey": {Colour: cockpitHex},
		"white":        {Colour: "#ffffff"}})
	if err != nil || len(made) != 2 ||
		made["cockpit-grey"] == made["white"] {
		t.Fatalf("two paints gave %v, %v", made, err)
	}
}

// TestABoxWearsTheProfilesPaint
//
//	tests: ReadGadgetAssembly
//	behaviour: a profile with paints reads and its box wearing one wears that paint's material
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_box_wears_the_profiles_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxWearsTheProfilesPaint(t *testing.T) {
	worn := madeWorn(t, paintProfile(cockpitPaints, "cockpit-grey"), nil)
	if len(worn) != 1 || worn[0] == nil ||
		worn[0].Name != "paint cockpit-grey" ||
		math.Abs(worn[0].Colour.R-cockpitRedLight) > lightClose ||
		worn[0].Gloss != cockpitGloss {
		t.Fatalf("the box wears %+v", worn)
	}
}

// TestABoxWearsItsOwnPaintAndNotTheOther
//
//	tests: ReadGadgetAssembly
//	behaviour: with two paints written, a box wearing the second wears the second's colour
//	anti-test of: TestABoxWearsTheProfilesPaint
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_box_wears_its_own_paint_and_not_the_other
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxWearsItsOwnPaintAndNotTheOther(t *testing.T) {
	paints := "paints:\n  cockpit-grey: {colour: \"" + cockpitHex + "\"}\n" +
		"  white: {colour: \"#ffffff\"}\n"
	worn := madeWorn(t, paintProfile(paints, "white"), nil)
	// white is 255 / 255 = 1, which the sRGB curve leaves at 1
	const whiteLight = 1.0
	if len(worn) != 1 || worn[0].Name != "paint white" ||
		math.Abs(worn[0].Colour.R-whiteLight) > lightClose {
		t.Fatalf("the box wears %+v, not white", worn[0])
	}
}

// TestTwoSolidsOfOnePaintShareOneMaterial
//
//	tests: ReadGadgetAssembly
//	behaviour: two boxes in one paint wear the same material, not two copies
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.two_solids_of_one_paint_share_one_material
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoSolidsOfOnePaintShareOneMaterial(t *testing.T) {
	worn := madeWorn(t, paintProfile(cockpitPaints, "cockpit-grey",
		"cockpit-grey"), nil)
	if len(worn) != 2 || worn[0] == nil || worn[0] != worn[1] {
		t.Fatalf("two boxes of one paint wear %p and %p", worn[0], worn[1])
	}
}

// TestTwoSolidsOfTwoPaintsWearTwoMaterials
//
//	tests: ReadGadgetAssembly
//	behaviour: two boxes in two paints wear two different materials
//	anti-test of: TestTwoSolidsOfOnePaintShareOneMaterial
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.two_solids_of_two_paints_wear_two_materials
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoSolidsOfTwoPaintsWearTwoMaterials(t *testing.T) {
	paints := "paints:\n  cockpit-grey: {colour: \"" + cockpitHex + "\"}\n" +
		"  white: {colour: \"#ffffff\"}\n"
	worn := madeWorn(t, paintProfile(paints, "cockpit-grey", "white"), nil)
	if len(worn) != 2 || worn[0] == worn[1] {
		t.Fatalf("two paints are worn as %p and %p", worn[0], worn[1])
	}
}

// TestASolidNamingAPaintTheProfileDoesNotWriteIsRefused
//
//	tests: ReadGadgetAssembly
//	behaviour: a box wearing cockpit-gray, which is not written, is an unknown finish
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_solid_naming_a_paint_the_profile_does_not_write_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestASolidNamingAPaintTheProfileDoesNotWriteIsRefused(t *testing.T) {
	_, err := ReadGadgetAssembly("paint.yaml",
		[]byte(paintProfile(cockpitPaints, "cockpit-gray")), "")
	if err == nil || !strings.Contains(err.Error(), "unknown finish") ||
		!strings.Contains(err.Error(), "cockpit-gray") {
		t.Fatalf("want an unknown finish naming cockpit-gray, got %v", err)
	}
}

// TestTheSameBoxSpelledAsTheWrittenPaintIsAccepted
//
//	tests: ReadGadgetAssembly
//	behaviour: a box wearing cockpit-grey, which is written, reads without error
//	anti-test of: TestASolidNamingAPaintTheProfileDoesNotWriteIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.the_same_box_spelled_as_the_written_paint_is_accepted
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameBoxSpelledAsTheWrittenPaintIsAccepted(t *testing.T) {
	_, err := ReadGadgetAssembly("paint.yaml",
		[]byte(paintProfile(cockpitPaints, "cockpit-grey")), "")
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
}

// TestAPaintNamedLikeAKitFinishIsRefusedByTheReader
//
//	tests: ReadGadgetAssembly
//	behaviour: a profile writing a paint called steel does not read
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_paint_named_like_a_kit_finish_is_refused_by_the_reader
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPaintNamedLikeAKitFinishIsRefusedByTheReader(t *testing.T) {
	paints := "paints: {steel: {colour: \"" + cockpitHex + "\"}}\n"
	_, err := ReadGadgetAssembly("paint.yaml",
		[]byte(paintProfile(paints, "steel")), "")
	if err == nil || !strings.Contains(err.Error(), "steel") {
		t.Fatalf("want an error naming steel, got %v", err)
	}
}

// TestAPaintNamedNearAKitFinishIsReadByTheReader
//
//	tests: ReadGadgetAssembly
//	behaviour: a profile writing a paint called steel-blue reads
//	anti-test of: TestAPaintNamedLikeAKitFinishIsRefusedByTheReader
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_paint_named_near_a_kit_finish_is_read_by_the_reader
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPaintNamedNearAKitFinishIsReadByTheReader(t *testing.T) {
	paints := "paints: {steel-blue: {colour: \"" + cockpitHex + "\"}}\n"
	_, err := ReadGadgetAssembly("paint.yaml",
		[]byte(paintProfile(paints, "steel-blue")), "")
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
}

// paintLibrary is a library with one template, a plate in the cockpit
// grey, which names a paint of the profile that uses it.
const paintLibrary = "version: gadget-library/v1\ntemplates:\n" +
	"  panel:\n" +
	"    - {id: plate, solid: {kind: box, finish: cockpit-grey, " +
	"size: [1, 1, 1]}}\n"

// libraryProfile is a profile that uses the panel of paintLibrary, with
// the paints block given.
func libraryProfile(paints string) string {
	return "version: gadget-assembly/v1\nname: paint-study\n" +
		"title: \"A panel in paint\"\nfiction: true\n" +
		"geometry-notes: \"A panel, picked.\"\nlibraries: [panels.yaml]\n" +
		paints + "parts:\n  - {id: front, use: panel}\n"
}

// loadPaintLibrary is the source loader of the profile: panels.yaml is
// paintLibrary.
func loadPaintLibrary(file string) ([]byte, error) {
	if file != "panels.yaml" {
		return nil, fmt.Errorf("no library %q", file)
	}
	return []byte(paintLibrary), nil
}

// TestATemplatesSolidWearsThePaintOfTheProfileThatUsesIt
//
//	tests: ReadGadgetAssemblyWithLibraries
//	behaviour: a library plate naming cockpit-grey wears the using profile's cockpit grey
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_templates_solid_wears_the_paint_of_the_profile_that_uses_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATemplatesSolidWearsThePaintOfTheProfileThatUsesIt(t *testing.T) {
	worn := madeWorn(t, libraryProfile(cockpitPaints), loadPaintLibrary)
	if len(worn) != 1 || worn[0] == nil ||
		worn[0].Name != "paint cockpit-grey" ||
		math.Abs(worn[0].Colour.R-cockpitRedLight) > lightClose {
		t.Fatalf("the plate wears %+v", worn)
	}
}

// TestATemplatesPaintTheProfileDoesNotWriteIsRefused
//
//	tests: ReadGadgetAssemblyWithLibraries
//	behaviour: the same plate in a profile with no paints is an unknown finish
//	anti-test of: TestATemplatesSolidWearsThePaintOfTheProfileThatUsesIt
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_templates_paint_the_profile_does_not_write_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestATemplatesPaintTheProfileDoesNotWriteIsRefused(t *testing.T) {
	_, err := ReadGadgetAssemblyWithLibraries("paint.yaml",
		[]byte(libraryProfile("")), "", loadPaintLibrary)
	if err == nil || !strings.Contains(err.Error(), "unknown finish") {
		t.Fatalf("want an unknown finish, got %v", err)
	}
}

// TestATitaniumSolidWearsScrithsMeasuredMetal
//
//	tests: ReadGadgetAssembly, mechanismView.madeAt
//	behaviour: a solid finished titanium wears a material whose Metal is thing.Titanium, mirroring
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.a_titanium_solid_wears_scriths_measured_metal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATitaniumSolidWearsScrithsMeasuredMetal(t *testing.T) {
	worn := madeWorn(t, paintProfile("", mechanismTitanium), nil)
	if len(worn) != 1 || worn[0] == nil {
		t.Fatalf("the box wears %+v", worn)
	}
	// A paint has a Colour and no Metal; a metal has a Metal, which
	// mirrors by its complex index scaled by Gloss, so a metal of gloss
	// nought would be no mirror at all.
	if worn[0].Metal == nil || *worn[0].Metal != *thing.Titanium() {
		t.Errorf("the box wears metal %+v, not thing.Titanium", worn[0].Metal)
	}
	if !(worn[0].Gloss > 0) {
		t.Errorf("titanium's gloss %v mirrors nothing", worn[0].Gloss)
	}
	if worn[0].Source == "" {
		t.Error("titanium is not cited")
	}
}

// TestTheKitsPaintFinishIsNoMetal
//
//	tests: ReadGadgetAssembly, mechanismView.madeAt
//	behaviour: a solid finished paint wears a coloured material with no Metal
//	anti-test of: TestATitaniumSolidWearsScrithsMeasuredMetal
//	added: 2026-12-15
//
//	ft:id=manufacture.gadget_mechanism_paint.the_kits_paint_finish_is_no_metal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheKitsPaintFinishIsNoMetal(t *testing.T) {
	worn := madeWorn(t, paintProfile("", "paint"), nil)
	if len(worn) != 1 || worn[0] == nil || worn[0].Metal != nil ||
		worn[0].Colour == (maths.Light{}) {
		t.Fatalf("the box wears %+v, not a plain paint", worn)
	}
}
