// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pinnipeds

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// testWalrusOutline is the walrus's outline, failing the test on a fault.
func testWalrusOutline(t *testing.T) *walrusOutline {
	t.Helper()
	outline, err := walrusTheOutline()
	if err != nil {
		t.Fatal(err)
	}
	return outline
}

// TestWalrusOutlineIsABullsLength
//
//	tests: walrusTheOutline
//	behaviour: the walrus outline is within a tenth of 3.15 m long, with its stations spanning it
//	ft:id=manufacture.walrus_outline.walrus_outline_is_a_bulls_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineIsABullsLength(t *testing.T) {
	// "about 315 cm", read; the outline is held to within a tenth of it.
	const read = 3.15
	outline := testWalrusOutline(t)
	length := outline.last - outline.first
	if !(math.Abs(length-read) <= .1*read) {
		t.Fatalf("the outline is %.3f m long, not within a tenth of %.2f",
			length, read)
	}
	rows := walrusStations
	if rows[0].behind != 0 ||
		!(math.Abs(rows[len(rows)-1].behind-length) <= 1e-9) {
		t.Fatalf("stations run %.3f to %.3f, the outline %.3f",
			rows[0].behind, rows[len(rows)-1].behind, length)
	}
}

// TestWalrusOutlineEnclosesABullsMass
//
//	tests: walrusOutline.volume
//	behaviour: the walrus outline above the floor holds 1200 to 1500 kg at the picked density
//	ft:id=manufacture.walrus_outline.walrus_outline_encloses_a_bulls_mass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineEnclosesABullsMass(t *testing.T) {
	// "weighing up to 1200 to 1500 kg", read; the density is picked.
	const density, least, most = 1030., 1200., 1500.
	mass := density * testWalrusOutline(t).volume(walrusFloor)
	if !(mass >= least && mass <= most) {
		t.Fatalf("the outline holds %.0f kg, outside %.0f to %.0f",
			mass, least, most)
	}
}

// TestWalrusOutlinePassesThroughItsStations
//
//	tests: walrusOutline.at
//	behaviour: the outline's width, top and bottom are within 2 mm of each station's
//	ft:id=manufacture.walrus_outline.walrus_outline_passes_through_its_stations
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlinePassesThroughItsStations(t *testing.T) {
	const near = .002
	outline := testWalrusOutline(t)
	for _, row := range walrusStations {
		section := outline.at(outline.last - row.behind)
		top := section.centre + section.high - walrusFloor
		bottom := section.centre - section.high - walrusFloor
		if !(math.Abs(section.wide-row.wide) <= near) ||
			!(math.Abs(top-row.top) <= near) ||
			!(math.Abs(bottom-row.bottom) <= near) {
			t.Fatalf("%.2f m behind the nose: wide %.3f, top %.3f, bottom %.3f; "+
				"the table has %.3f, %.3f, %.3f", row.behind, section.wide, top,
				bottom, row.wide, row.top, row.bottom)
		}
	}
}

// TestWalrusOutlineHasNoRingBeadOrWaist
//
//	tests: walrusTheOutline
//	behaviour: the walrus widens to one greatest girth, 0.3 to 0.5 of the way back, then narrows
//	ft:id=manufacture.walrus_outline.walrus_outline_has_no_ring_bead_or_waist
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineHasNoRingBeadOrWaist(t *testing.T) {
	// From the nose the width only grows to the greatest girth and only
	// falls from there to the tail: one swelling, in the front half.
	const slack = .002
	outline := testWalrusOutline(t)
	widest, at := 0., 0
	for i, section := range outline.sections {
		if section.wide > widest {
			widest, at = section.wide, i
		}
	}
	for i := 1; i < len(outline.sections); i++ {
		grew := outline.sections[i].wide - outline.sections[i-1].wide
		if i <= at && grew < -slack || i > at && grew > slack {
			t.Fatalf("section %d of %d changes width by %.4f on the wrong "+
				"side of the widest, %d", i, len(outline.sections), grew, at)
		}
	}
	behind := (outline.last - outline.sections[at].x) /
		(outline.last - outline.first)
	if !(behind > .3 && behind < .5) {
		t.Fatalf("the greatest width lies %.2f of the way back", behind)
	}
}

// TestWalrusHeadIsSmallOnItsNeck
//
//	tests: walrusOutline.at, walrusRig.walrusEyeSocket, defaultWalrusRig
//	behaviour: the head at the eyes is under half as wide as the shoulders, the muzzle wider than tall
//	ft:id=manufacture.walrus_outline.walrus_head_is_small_on_its_neck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusHeadIsSmallOnItsNeck(t *testing.T) {
	outline := testWalrusOutline(t)
	eyes := outline.at(defaultWalrusRig().walrusEyeSocket(1).X).wide
	shoulders := outline.at(outline.last - .95).wide
	if !(eyes < .5*shoulders) {
		t.Fatalf("the head is %.3f wide at the eyes, the shoulders %.3f",
			2*eyes, 2*shoulders)
	}
	face := walrusStations[0]
	if !(2*face.wide > face.top-face.bottom) {
		t.Fatalf("the pads' face is %.3f wide and %.3f tall", 2*face.wide,
			face.top-face.bottom)
	}
}

// testWalrusInsideBones is the bones that lie wholly inside the body wall.
var testWalrusInsideBones = []string{"cervical", "thoracic", "lumbar",
	"sacral", "caudal", "skull", "mandible", "sternebra", "scapula", "humerus",
	"innominate", "femur"}

// TestWalrusOutlineHoldsTheBones
//
//	tests: walrusOutline.distance
//	behaviour: the walrus bones meant to be inside lie inside its outline
//	ft:id=manufacture.walrus_outline.walrus_outline_holds_the_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineHoldsTheBones(t *testing.T) {
	outline := testWalrusOutline(t)
	for name, form := range walrusRest.forms {
		inside := false
		for _, prefix := range testWalrusInsideBones {
			inside = inside || strings.HasPrefix(name, prefix)
		}
		if !inside {
			continue
		}
		for _, p := range form.Middle() {
			if gap := outline.distance(p); !(gap < 0) {
				t.Errorf("%s at %v lies %.3f m outside the outline", name, p, gap)
			}
		}
	}
}

// TestWalrusOutlineDistanceIsSigned
//
//	tests: walrusOutline.at, walrusOutline.distance
//	behaviour: distance to the walrus outline is negative inside it and not negative outside
//	ft:id=manufacture.walrus_outline.walrus_outline_distance_is_signed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineDistanceIsSigned(t *testing.T) {
	outline := testWalrusOutline(t)
	middle := outline.at(0)
	for _, row := range []struct {
		p      maths.Vec
		inside bool
	}{
		{maths.V(0, middle.centre, 0), true},
		{maths.V(0, middle.centre, middle.wide-.02), true},
		{maths.V(0, middle.centre, middle.wide+.02), false},
		{maths.V(0, middle.centre+middle.high+.02, 0), false},
		{maths.V(outline.last+.05, outline.at(outline.last).centre, 0), false},
		{maths.V(outline.first-.05, outline.at(outline.first).centre, 0), false},
	} {
		if gap := outline.distance(row.p); (gap < 0) != row.inside {
			t.Fatalf("%v: distance %.4f, inside wanted %v", row.p, gap, row.inside)
		}
	}
}

// TestWalrusOutlineFlankAndCrownLieOnIt
//
//	tests: walrusOutline.at, walrusOutline.flank, walrusOutline.distance, walrusOutline.crown
//	behaviour: points given as the walrus's flank and crown lie within 3 mm of its outline
//	ft:id=manufacture.walrus_outline.walrus_outline_flank_and_crown_lie_on_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineFlankAndCrownLieOnIt(t *testing.T) {
	const near = .003
	outline := testWalrusOutline(t)
	for _, x := range []float64{-.9, 0, .8, 1.5} {
		section := outline.at(x)
		y := section.centre + .4*section.high
		z, ok := outline.flank(x, y)
		onFlank := maths.V(x, y, z)
		if !ok || !(math.Abs(outline.distance(onFlank)) <= near) {
			t.Fatalf("flank at %.1f: %.3f, found %v", x, z, ok)
		}
		top, ok := outline.crown(x, .4*section.wide)
		at := maths.V(x, top, .4*section.wide)
		if !ok || !(math.Abs(outline.distance(at)) <= near) {
			t.Fatalf("crown at %.1f: %.3f, found %v", x, top, ok)
		}
	}
}

// TestWalrusOutlineHasNoFlankAboveItsBack
//
//	tests: walrusOutline.at, walrusOutline.flank, walrusOutline.crown
//	behaviour: no flank is found above the back or past the nose, and no crown wide of or behind the body
//	ft:id=manufacture.walrus_outline.walrus_outline_has_no_flank_above_its_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineHasNoFlankAboveItsBack(t *testing.T) {
	outline := testWalrusOutline(t)
	section := outline.at(0)
	if _, ok := outline.flank(0, section.centre+section.high+.01); ok {
		t.Fatal("a flank above the back")
	}
	if _, ok := outline.flank(outline.last+.01, section.centre); ok {
		t.Fatal("a flank in front of the nose")
	}
	if _, ok := outline.crown(0, section.wide+.01); ok {
		t.Fatal("a back wider than the body")
	}
	if _, ok := outline.crown(outline.first-.01, 0); ok {
		t.Fatal("a back behind the tail")
	}
}

// TestWalrusOutlineBackLiesOnTheRoundedEnd
//
//	tests: walrusOutline.crown, walrusOutline.back, walrusOutline.distance, walrusOutline.at
//	behaviour: the walrus's back lies on its outline and drops far more at the nose's rim than mid-body
//	ft:id=manufacture.walrus_outline.walrus_outline_back_lies_on_the_rounded_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestWalrusOutlineBackLiesOnTheRoundedEnd(t *testing.T) {
	const exact, across, tenfold = 1e-9, .04, 10
	outline := testWalrusOutline(t)
	drops := map[string]float64{}
	for name, x := range map[string]float64{"mid-body": 0,
		"a rim from the nose": outline.last - walrusOutlineRim} {
		top, found := outline.crown(x, across)
		back, ok := outline.back(x, across)
		if !found || !ok || back > top {
			t.Fatalf("%s: back %.5f under crown %.5f, found %v", name,
				back, top, ok)
		}
		if on := outline.distance(maths.V(x, back, across)); math.Abs(on) > exact {
			t.Errorf("%s: the back reads %g from the outline", name, on)
		}
		drops[name] = top - back
	}
	if !(drops["a rim from the nose"] > tenfold*drops["mid-body"]) {
		t.Errorf("the rim lowers the back by %v at the nose, %v mid-body",
			drops["a rim from the nose"], drops["mid-body"])
	}
	if _, ok := outline.back(0, outline.at(0).wide+.01); ok {
		t.Error("a back wider than the body")
	}
}

// TestWalrusOutlineRefusesABadTable
//
//	tests: walrusSections, walrusOutlineOf
//	behaviour: sections out of order, flat, pinched, too few or with no width are refused
//	ft:id=manufacture.walrus_outline.walrus_outline_refuses_a_bad_table
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusOutlineRefusesABadTable(t *testing.T) {
	good := walrusSections(walrusStations, 1)
	swapped := append([]walrusSection{}, good...)
	swapped[3], swapped[4] = swapped[4], swapped[3]
	flat := append([]walrusSection{}, good...)
	flat[5].high = 0
	thin := append([]walrusSection{}, good...)
	thin[5].wide = math.NaN()
	pinched := append([]walrusSection{}, good...)
	pinched[5].square = .5
	for name, sections := range map[string][]walrusSection{
		"out of order": swapped, "no height": flat, "no width": thin,
		"an exponent under one": pinched, "one section": good[:1],
		"none": nil,
	} {
		if _, err := walrusOutlineOf(sections); !errors.Is(err, errWalrusOutline) {
			t.Errorf("%s gave %v", name, err)
		}
	}
	if _, err := walrusOutlineOf(good); err != nil {
		t.Fatalf("the walrus's own table gave %v", err)
	}
}

// TestWalrusSectionAreaIsItsShapes
//
//	tests: walrusSection.area, walrusOutline.girth
//	behaviour: a walrus section's area matches its ellipse or near square, halved or nil by the ground
//	ft:id=manufacture.walrus_outline.walrus_section_area_is_its_shapes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusSectionAreaIsItsShapes(t *testing.T) {
	none := math.Inf(-1)
	round := walrusSection{wide: .5, high: .25, square: 2}
	if area := round.area(none); !(math.Abs(area-math.Pi*.5*.25) <= .002) {
		t.Fatalf("an ellipse's area came to %.4f", area)
	}
	if area := round.area(0); !(math.Abs(area-math.Pi*.5*.25/2) <= .002) {
		t.Fatalf("the half of an ellipse over its middle came to %.4f", area)
	}
	if area := round.area(round.high + .01); area != 0 {
		t.Fatalf("an ellipse wholly under the ground has the area %.4f", area)
	}
	square := walrusSection{wide: .5, high: .25, square: 40}
	if area := square.area(none); !(math.Abs(area-4*.5*.25) <= .02) {
		t.Fatalf("a nearly square section's area came to %.4f", area)
	}
	disc := walrusSection{wide: .5, high: .5, square: 2}
	circle := walrusOutline{first: 0, last: 1, step: 1,
		sections: []walrusSection{disc, disc}}
	if girth := circle.girth(.5); !(math.Abs(girth-math.Pi) <= .001) {
		t.Fatalf("a circle a metre across is %.4f round", girth)
	}
}

// TestWalrusForeDigitsShortenAfterTheFirst
//
//	tests: walrusForeLimb, walrusFlipperRays
//	behaviour: each walrus fore digit is shorter than the one before it
//	ft:id=manufacture.walrus_outline.walrus_fore_digits_shorten_after_the_first
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestWalrusForeDigitsShortenAfterTheFirst(t *testing.T) {
	rays := walrusFlipperRays(walrusSkeleton())
	for _, fore := range []int{0, 2} {
		previous := math.Inf(1)
		for ray, line := range rays[fore] {
			length := 0.0
			for i := 1; i < len(line); i++ {
				length += line[i].Sub(line[i-1]).Len()
			}
			if length <= 0 || length >= previous {
				t.Fatalf("flipper %d digit %d length %g after %g", fore, ray, length, previous)
			}
			previous = length
		}
	}
	previous := math.Inf(1)
	for ray, bones := range walrusForeDigits {
		length := walrusForePalm[ray]
		for _, bone := range bones {
			length += bone
		}
		if length >= previous {
			t.Fatalf("fore digit %d is %.3f, not shorter than the one before",
				ray+1, length)
		}
		previous = length
	}
}
