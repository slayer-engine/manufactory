// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package birds

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// A bird drawn feather by feather: the turkey vulture, the first row that
// gave a contour figure.

const birdVulture = "turkey-vulture"

// birdDressedSkin is the vulture's body, its skin standing, and the feathers
// laid on that skin.
func birdDressedSkin(t *testing.T) (*birdBody, birdHide, *birdDresser) {
	t.Helper()
	body := birdTestBody(t, birdVulture)
	hide := body.dressedSkin(body.bones.Frames(body.standing()))
	dress := &birdDresser{body: body, paint: birdVanePaint{seed: 7}}
	dress.bodyCoat(hide)
	return body, hide, dress
}

// birdOffSkin is how far point is from the nearest point of the hide.
func birdOffSkin(hide birdHide, point maths.Vec) float64 {
	near := math.Inf(1)
	for _, ring := range hide.rings {
		for _, p := range ring {
			near = math.Min(near, p.Sub(point).Len())
		}
	}
	return near
}

// birdLight is a colour's sum, for saying one is darker than another.
func birdLight(light maths.Light) float64 { return light.Luminance() }

// TestAContourFeatherIsRootedOnTheSkin is the test of the laying: every
// feather's root is within a centimetre of the skin it grows from.
//
//	tests: birdBody.dressedSkin, birdDresser.bodyCoat
//	behaviour: every contour feather is rooted within 1 cm of the skin
//	ft:id=manufacture.bird_dress.a_contour_feather_is_rooted_on_the_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAContourFeatherIsRootedOnTheSkin(t *testing.T) {
	_, hide, dress := birdDressedSkin(t)
	for i, place := range dress.sheet.places {
		if place.X != 0 || place.Y != 0 {
			continue
		}
		if off := birdOffSkin(hide, dress.sheet.points[i]); off > .01 {
			t.Fatalf("feather %v is rooted %.4f m off the skin", place.Z, off)
		}
	}
}

// TestAContourFeatherDoesNotSinkIntoTheBody is an anti-test: no feather's
// shaft dips under the skin it was laid on, where it would not be seen.
//
//	tests: birdSheet.lay, birdHide.back, birdHide.at
//	behaviour: a feather laid on the hide never dips under the skin along its shaft
//	ft:id=manufacture.bird_dress.a_contour_feather_does_not_sink_into_the_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAContourFeatherDoesNotSinkIntoTheBody(t *testing.T) {
	_, hide, _ := birdDressedSkin(t)
	sheet := birdSheet{}
	quill := birdQuill{ring: 40, side: 3, long: .05, half: .012, stand: .07}
	sheet.lay(hide, quill)
	for i, place := range sheet.places {
		if place.Y != 0 {
			continue
		}
		ring, _ := hide.back(quill.ring, quill.side, place.X*quill.long)
		skin, out := hide.at(ring, quill.side)
		if over := sheet.points[i].Sub(skin).Dot(out); over < 0 {
			t.Fatalf("%.2f down its shaft a feather is %.5f m under the skin",
				place.X, -over)
		}
	}
}

// TestAWalkBackOverTheHideIsAsLongAsItWasAsked is the test of back: the
// skin between a root and where a walk from it ends is the walk's length.
//
//	tests: birdHide.back, birdHide.at
//	behaviour: a walk of 4 cm back over the hide covers 4 cm to within 1 mm
//	ft:id=manufacture.bird_dress.a_walk_back_over_the_hide_is_as_long_as_it_was_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAWalkBackOverTheHideIsAsLongAsItWasAsked(t *testing.T) {
	_, hide, _ := birdDressedSkin(t)
	const way = .04
	ring, past := hide.back(50, 7, way)
	if past != 0 {
		t.Fatalf("a short walk went %.4f m past the tail", past)
	}
	walked := 0.0
	const steps = 400
	last, _ := hide.at(50, 7)
	for i := 1; i <= steps; i++ {
		next, _ := hide.at(50+(ring-50)*float64(i)/steps, 7)
		walked += next.Sub(last).Len()
		last = next
	}
	if math.Abs(walked-way) > .001 {
		t.Errorf("a walk of %.3f m covered %.4f m", way, walked)
	}
}

// TestAWalkPastTheTailDoesNotComeRoundAgain is an anti-test: a walk longer
// than the skin ends at the first ring and says how much of it was left.
//
//	tests: birdHide.back
//	behaviour: a walk past the tail stops at ring 0 and returns the distance left over
//	ft:id=manufacture.bird_dress.a_walk_past_the_tail_does_not_come_round_again
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAWalkPastTheTailDoesNotComeRoundAgain(t *testing.T) {
	_, hide, _ := birdDressedSkin(t)
	const over = .02
	ring, past := hide.back(3, 0, hide.runs[0][3]+over)
	if ring != 0 || math.Abs(past-over) > 1e-9 {
		t.Errorf("a walk %.3f m past the tail ended at ring %v with %.4f m "+
			"left", over, ring, past)
	}
}

// TestABareBillsHookHangsOverTheLowerBill is the test of the bill: its upper
// half's tip is lower than the lower half's, which is what a hook is.
//
//	tests: birdHornSkin
//	behaviour: the upper bill's hook hangs lower than the tip of the lower bill
//	ft:id=manufacture.bird_dress.a_bare_bills_hook_hangs_over_the_lower_bill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestABareBillsHookHangsOverTheLowerBill(t *testing.T) {
	upper, _ := birdHornSkin(birdHookUpper)
	lower, _ := birdHornSkin(birdHookLower)
	lowest := func(points []maths.Vec) float64 {
		low := math.Inf(1)
		for _, p := range points {
			if p.X > birdHookLower[len(birdHookLower)-1].topX-.02 {
				low = math.Min(low, p.Y)
			}
		}
		return low
	}
	if hook, jaw := lowest(upper), lowest(lower); hook >= jaw {
		t.Errorf("the hook ends at %.3f, no lower than the jaw at %.3f",
			hook, jaw)
	}
}

// TestALowerBillDoesNotReachPastTheHook is an anti-test: an underbite would
// be another bird.
//
//	tests: birdHornSkin
//	behaviour: the lower bill ends short of the upper bill's hook
//	ft:id=manufacture.bird_dress.a_lower_bill_does_not_reach_past_the_hook
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestALowerBillDoesNotReachPastTheHook(t *testing.T) {
	upper, _ := birdHornSkin(birdHookUpper)
	lower, _ := birdHornSkin(birdHookLower)
	furthest := func(points []maths.Vec) float64 {
		far := math.Inf(-1)
		for _, p := range points {
			far = math.Max(far, p.X)
		}
		return far
	}
	if jaw, hook := furthest(lower), furthest(upper); jaw >= hook {
		t.Errorf("the jaw reaches %.3f, past the hook at %.3f", jaw, hook)
	}
}

// TestAFlightFeathersUndersideIsSilver is the test of the two faces: the
// underside of a primary is paler than its top, and its shaft than its vane.
//
//	tests: birdDresser.wingCoat, birdBody.gliding, birdVanePaint.At
//	behaviour: a primary is over twice as light beneath as on top, and its shaft lighter than its vane
//	ft:id=manufacture.bird_dress.a_flight_feathers_underside_is_silver
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAFlightFeathersUndersideIsSilver(t *testing.T) {
	body := birdTestBody(t, birdVulture)
	dress := &birdDresser{body: body, paint: birdVanePaint{seed: 7}}
	dress.wingCoat(body.bones.Frames(body.gliding()), false)
	number := 0
	for _, feather := range body.feathers {
		if feather.group == birdPrimary {
			break
		}
		number++
	}
	top, under, shaft := 0.0, 0.0, 0.0
	for i := 0; i < 50; i++ {
		t := .3 + .01*float64(i)
		top += birdLight(dress.paint.At(maths.V(t, .5, float64(number))))
		under += birdLight(dress.paint.At(maths.V(t+birdUnderside, .5,
			float64(number))))
		shaft += birdLight(dress.paint.At(maths.V(t, 0, float64(number))))
	}
	if under < 2*top {
		t.Errorf("under a primary is %.3f and its top %.3f", under, top)
	}
	if shaft <= top {
		t.Errorf("a primary's shaft is %.3f and its vane %.3f", shaft, top)
	}
}

// TestAPlaceOnNoFeatherIsNotPainted is an anti-test: a number no feather has
// takes no other feather's colour.
//
//	tests: birdVanePaint.At
//	behaviour: painting a feather number that is not there gives no colour
//	ft:id=manufacture.bird_dress.a_place_on_no_feather_is_not_painted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAPlaceOnNoFeatherIsNotPainted(t *testing.T) {
	paint := birdVanePaint{vanes: []birdVaneColour{{
		vane: maths.RGB(1, 1, 1), long: .1, half: .02}}}
	for _, number := range []float64{-1, 1, 99} {
		if got := paint.At(maths.V(.5, .5, number)); got != (maths.Light{}) {
			t.Errorf("feather %v of one is painted %v", number, got)
		}
	}
}

// TestABareHeadIsPaintedByItsParts is the test of the head's paints: the
// nostril is darker than the brow, the pupil than the iris, the bill's root
// than its middle, and the down than the naked neck.
//
//	tests: birdSkinPaint.At, birdEyePaint.At, birdHornPaint.At, birdNeckPaint.At
//	behaviour: on a vulture the nostril, pupil, eye rim, bill root and neck down are darker than nearby
//	ft:id=manufacture.bird_dress.a_bare_head_is_painted_by_its_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestABareHeadIsPaintedByItsParts(t *testing.T) {
	body := birdTestBody(t, birdVulture)
	red, black := body.colour("crown"), body.colour("neck")
	skin := birdSkinPaint{seed: 7, skin: red, warts: birdWarts(7)}
	horn := birdHornPaint{seed: 7, horn: body.colour("bill")}
	eye := birdEyePaint{iris: body.colour("eye")}
	neck := birdNeckPaint{seed: 7, down: black, skin: red}
	nostril := birdNostrilSpot
	nostril.Z = .13
	for _, pair := range []struct {
		name       string
		dark, pale maths.Light
	}{
		{"nostril", skin.At(nostril), skin.At(maths.V(.7, .33, .05))},
		{"pupil", eye.At(maths.V(0, 0, 1)), eye.At(maths.V(.8, 0, .7))},
		{"rim", eye.At(maths.V(1, 0, .1)), eye.At(maths.V(.8, 0, .7))},
		{"bill's root", horn.At(maths.V(1.36, .1, .1)),
			horn.At(maths.V(1.6, .1, .05))},
		{"down", neck.At(maths.V(0, 0, 0)),
			neck.At(maths.V(birdTrunkRings+birdJoinRings+birdNeckRings, 0, 0))},
	} {
		if birdLight(pair.dark) >= birdLight(pair.pale) {
			t.Errorf("the %s is %v, no darker than %v", pair.name, pair.dark,
				pair.pale)
		}
	}
}

// TestAWartDoesNotLieOnTheEye is an anti-test: a seed never puts one of the
// skin's swellings over the eye.
//
//	tests: birdWarts
//	behaviour: over 200 seeds no wart overlaps the bare ring of the eye
//	ft:id=manufacture.bird_dress.a_wart_does_not_lie_on_the_eye
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAWartDoesNotLieOnTheEye(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		for _, wart := range birdWarts(seed) {
			away := math.Hypot(wart.at.X-birdEyeSpot.X,
				wart.at.Y-birdEyeSpot.Y)
			if away < birdBareEye+wart.size {
				t.Fatalf("seed %d puts a wart %.3f from the eye", seed, away)
			}
		}
	}
}

// TestATubeIsClosedWhicheverWayItsRingsRun is the test of birdTube: rings
// given in either order make a closed mesh, which mesh.New refuses inside
// out.
//
//	tests: birdTube
//	behaviour: a tube makes a mesh whether its rings run forward or back
//	ft:id=manufacture.bird_dress.a_tube_is_closed_whichever_way_its_rings_run
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestATubeIsClosedWhicheverWayItsRingsRun(t *testing.T) {
	ring := func(x float64) []maths.Vec {
		return []maths.Vec{maths.V(x, 1, 0), maths.V(x, 0, 1),
			maths.V(x, -1, 0), maths.V(x, 0, -1)}
	}
	for _, rings := range [][][]maths.Vec{{ring(0), ring(1)},
		{ring(1), ring(0)}} {
		points, faces := birdTube(rings)
		if _, err := mesh.New(points, faces, nil, false); err != nil {
			t.Errorf("rings from %v: %v", rings[0][0].X, err)
		}
	}
}

// TestABirdWithNoContourIsNotDressed is an anti-test: only the vulture's row,
// the shoebill's and the two keas' ask for feathers one by one, and every
// other bird is drawn as it was.
//
//	tests: Read, Embedded, Book.Species, birdBody.dressedOf
//	behaviour: of all the birds, only the vulture and the shoebill are dressed in contour feathers
//	ft:id=manufacture.bird_dress.a_bird_with_no_contour_is_not_dressed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestABirdWithNoContourIsNotDressed(t *testing.T) {
	book, err := Read("birds.yaml", Embedded())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range book.Species() {
		if got, want := birdTestBody(t, key).dressedOf(),
			key == birdVulture || key == birdShoebill ||
				key == birdKea || key == birdYoungKea; got != want {
			t.Errorf("%s dressed: %v, want %v", key, got, want)
		}
	}
}
