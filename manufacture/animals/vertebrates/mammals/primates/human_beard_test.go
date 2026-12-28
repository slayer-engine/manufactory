// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Places on the reference face, in metres. Read off the face chart 2026-12-22.
var (
	onLips     = maths.V(0, 1.5150, .10)
	onChin     = maths.V(0, 1.4950, .10)
	onUnderEye = maths.V(.030, 1.5550, .08)
	onSideburn = maths.V(.066, 1.5500, .02)
)

// drawn is how many roots the walk below tries at one place.
const drawn = 400

// grown counts the dark and the white strands a beard grows at a place, and
// the roots that grew both.
func grown(t *testing.T, beard Beard, at maths.Vec) (dark, white, both int) {
	t.Helper()
	beard.Dark, beard.White = &thing.Material{Name: "dark"}, &thing.Material{Name: "white"}
	layers, err := beard.layers()
	if err != nil {
		t.Fatal(err)
	}
	for face := range drawn {
		site := hair.Site{Point: at, Chart: at, Normal: maths.ZAxis, ChartNormal: maths.ZAxis,
			Face: face, Weights: [3]float64{.4, .3, .3}}
		one, other := layers[0].Profile(site).Coverage > 0, layers[1].Profile(site).Coverage > 0
		if one {
			dark++
		}
		if other {
			white++
		}
		if one && other {
			both++
		}
	}
	return dark, white, both
}

// TestTheLipsAreBare
//
//	tests: beardCover
//	behaviour: nothing grows on the red of the lips
//	ft:id=manufacture.primates.the_lips_are_bare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheLipsAreBare(t *testing.T) {
	if cover := beardCover(onLips); cover != 0 {
		t.Fatalf("the lips are covered %g", cover)
	}
}

// TestTheChinIsCovered
//
//	tests: beardCover
//	behaviour: the beard is at its fullest on the chin
//	anti-test of: TestTheLipsAreBare
//	ft:id=manufacture.primates.the_chin_is_covered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheChinIsCovered(t *testing.T) {
	if cover := beardCover(onChin); cover != 1 {
		t.Fatalf("the chin is covered %g, want 1", cover)
	}
}

// TestTheBeardStopsAtTheCheekLine
//
//	tests: beardCover
//	behaviour: the cheek under the eye is bare
//	ft:id=manufacture.primates.the_beard_stops_at_the_cheek_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheBeardStopsAtTheCheekLine(t *testing.T) {
	if cover := beardCover(onUnderEye); cover != 0 {
		t.Fatalf("the cheek under the eye is covered %g", cover)
	}
}

// TestTheSideburnMeetsTheScalp
//
//	tests: beardCover
//	behaviour: at the same height as the bare cheek, the beard goes on before the ear
//	anti-test of: TestTheBeardStopsAtTheCheekLine
//	ft:id=manufacture.primates.the_sideburn_meets_the_scalp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheSideburnMeetsTheScalp(t *testing.T) {
	if cover := beardCover(onSideburn); cover < .5 {
		t.Fatalf("the sideburn is covered %g, want at least half", cover)
	}
}

// TestAGreyBeardIsWhitestAtTheChin
//
//	tests: Beard.whiteness
//	behaviour: a greying chin has more white strands than the cheek, and no root grows both
//	ft:id=manufacture.primates.a_grey_beard_is_whitest_at_the_chin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAGreyBeardIsWhitestAtTheChin(t *testing.T) {
	cheek := maths.V(.055, 1.52, .05)
	_, chin, two := grown(t, Beard{Seed: 3, Grey: .4}, onChin)
	_, side, _ := grown(t, Beard{Seed: 3, Grey: .4}, cheek)
	if two != 0 || chin <= side || side == 0 {
		t.Fatalf("of %d roots, %d are white at the chin, %d on the cheek and %d grew twice", drawn, chin, side, two)
	}
}

// TestAYoungBeardHasNoWhite
//
//	tests: Beard.whiteness
//	behaviour: with no grey every strand is dark, at the chin too
//	anti-test of: TestAGreyBeardIsWhitestAtTheChin
//	ft:id=manufacture.primates.a_young_beard_has_no_white
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAYoungBeardHasNoWhite(t *testing.T) {
	if dark, white, _ := grown(t, Beard{Seed: 3}, onChin); white != 0 || dark == 0 {
		t.Fatalf("%d dark and %d white strands", dark, white)
	}
}

// TestABeardNeedsBothItsColours
//
//	tests: Beard.layers
//	behaviour: a beard with no white material, or a metre long, is refused
//	ft:id=manufacture.primates.a_beard_needs_both_its_colours
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABeardNeedsBothItsColours(t *testing.T) {
	look := &thing.Material{Name: "hair"}
	for name, beard := range map[string]Beard{"no white": {Dark: look}, "a metre": {Dark: look, White: look, Length: 1}} {
		if _, err := beard.layers(); err == nil {
			t.Errorf("%s was allowed", name)
		}
	}
}

// TestAPlainBeardIsAllowed
//
//	tests: Beard.layers
//	behaviour: the same beard with both colours and its usual length is made
//	anti-test of: TestABeardNeedsBothItsColours
//	ft:id=manufacture.primates.a_plain_beard_is_allowed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlainBeardIsAllowed(t *testing.T) {
	look := &thing.Material{Name: "hair"}
	if layers, err := (Beard{Dark: look, White: look}).layers(); err != nil || len(layers) != 2 {
		t.Fatalf("%d layers, %v", len(layers), err)
	}
}

// TestSurfaceSkinAsksNothingMetalCannotDraw
//
//	tests: Frame
//	behaviour: skin and eyes made for Metal have no finish and spread no light
//	ft:id=manufacture.primates.surface_skin_asks_nothing_metal_cannot_draw
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestSurfaceSkinAsksNothingMetalCannotDraw(t *testing.T) {
	made, err := (Study{BareScalp: true, SurfaceSkin: true}).Make(1, Gaze{})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range made.Things {
		if part.Material.Finish != nil || part.Material.Subsurface.Enabled() {
			t.Errorf("%s asks for what Metal refuses", part.Material.Name)
		}
	}
}

// TestOrdinarySkinSpreadsLight
//
//	tests: Frame
//	behaviour: skin not made for Metal keeps its pores and the light under it
//	anti-test of: TestSurfaceSkinAsksNothingMetalCannotDraw
//	ft:id=manufacture.primates.ordinary_skin_spreads_light
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestOrdinarySkinSpreadsLight(t *testing.T) {
	made, err := (Study{BareScalp: true}).Make(1, Gaze{})
	if err != nil {
		t.Fatal(err)
	}
	if skin := made.Things[0].Material; skin.Finish == nil || !skin.Subsurface.Enabled() {
		t.Fatal("ordinary skin lost its pores or the light under it")
	}
}
