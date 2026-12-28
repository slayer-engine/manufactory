package pinnipeds

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// peltShade is how light a pelt's coat is, on average, along its length at a
// share of the way from the spine to an edge.
func peltShade(seed uint64, across float64) float64 {
	hide := sealHide{pelt: harborSealPelt, outline: harborSealOutline, seed: seed}
	sum := 0.
	const steps = 400
	for i := range steps {
		at := peltPlace(harborSealOutline, seed, .2+.6*float64(i)/steps, across)
		sum += hide.At(at.rest).Luminance()
	}
	return sum / steps
}

// peltStretch is how far two places a hundredth of a pelt apart lie from one
// another when laid, over how far apart they were on the seal.
func peltStretch(across float64) float64 {
	ring := measuredRing(harborSealOutline.at(.1))
	from, to := across*ring.length, (across+.01)*ring.length
	return (to - from) / ring.place(to).Sub(ring.place(from)).Len()
}

// TestARingIsMeasuredRoundItsCurve
//
//	tests: measuredRing
//	behaviour: a round ring is half its girth from spine to belly
//	ft:id=manufacture.pinnipeds.a_ring_is_measured_round_its_curve
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARingIsMeasuredRoundItsCurve(t *testing.T) {
	ring := measuredRing(sealSection{width: .3, height: .3})
	if math.Abs(ring.length-.3*math.Pi) > 1e-3 {
		t.Fatalf("it measures %g m, want %g", ring.length, .3*math.Pi)
	}
}

// TestAFlatterRingIsShorter
//
//	tests: measuredRing
//	behaviour: a ring half as high measures less round
//	anti-test of: TestARingIsMeasuredRoundItsCurve
//	ft:id=manufacture.pinnipeds.a_flatter_ring_is_shorter
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFlatterRingIsShorter(t *testing.T) {
	ring := measuredRing(sealSection{width: .3, height: .15})
	if ring.length > .8*.3*math.Pi || ring.length < .6 {
		t.Fatalf("it measures %g m", ring.length)
	}
}

// TestAPeltIsNotStretched
//
//	tests: peltRing.place
//	behaviour: skin lies as far apart on the floor as it did on the seal, from spine to edge
//	ft:id=manufacture.pinnipeds.a_pelt_is_not_stretched
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPeltIsNotStretched(t *testing.T) {
	for _, across := range []float64{-.95, -.5, 0, .5, .95} {
		if stretch := peltStretch(across); math.Abs(stretch-1) > .01 {
			t.Errorf("at %g it is stretched %g times", across, stretch)
		}
	}
}

// TestASkinPressedFlatWouldBeStretched
//
//	tests: peltRing.place
//	behaviour: laid by its shadow on the floor, and not by its curve, the same skin would be squeezed
//	anti-test of: TestAPeltIsNotStretched
//	ft:id=manufacture.pinnipeds.a_skin_pressed_flat_would_be_stretched
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASkinPressedFlatWouldBeStretched(t *testing.T) {
	ring := measuredRing(harborSealOutline.at(.1))
	from, to := ring.place(.5*ring.length), ring.place(.51*ring.length)
	if shadow := math.Abs(to.Z-from.Z) / to.Sub(from).Len(); shadow > .5 {
		t.Fatalf("its shadow is %g as long, so the test above proves nothing", shadow)
	}
}

// TestAPeltIsDarkDownItsMiddle
//
//	tests: peltPlace
//	behaviour: the back of the seal is the middle of its pelt, and darker than either edge
//	ft:id=manufacture.pinnipeds.a_pelt_is_dark_down_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPeltIsDarkDownItsMiddle(t *testing.T) {
	for _, seed := range []uint64{11, 23, 37} {
		middle := peltShade(seed, 0)
		for _, edge := range []float64{-.9, .9} {
			if shade := peltShade(seed, edge); shade < 1.3*middle {
				t.Errorf("seed %d: edge %g is %g and the middle %g", seed, edge, shade, middle)
			}
		}
	}
}

// TestAPeltsEdgesMatch
//
//	tests: peltPlace
//	behaviour: the two edges were one belly, so neither is much darker than the other
//	anti-test of: TestAPeltIsDarkDownItsMiddle
//	ft:id=manufacture.pinnipeds.a_pelts_edges_match
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPeltsEdgesMatch(t *testing.T) {
	for _, seed := range []uint64{11, 23, 37} {
		port, star := peltShade(seed, -.9), peltShade(seed, .9)
		if math.Abs(port-star) > .15*(port+star) {
			t.Errorf("seed %d: %g one side and %g the other", seed, port, star)
		}
	}
}

// TestAPeltIsTheSameForItsSeed
//
//	tests: peltPlace
//	behaviour: a seed gives one pelt
//	ft:id=manufacture.pinnipeds.a_pelt_is_the_same_for_its_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPeltIsTheSameForItsSeed(t *testing.T) {
	if a, b := peltPlace(harborSealOutline, 7, .4, .8), peltPlace(harborSealOutline, 7, .4, .8); a != b {
		t.Fatalf("%v and then %v", a, b)
	}
}

// TestAnotherSeedIsAnotherPelt
//
//	tests: peltPlace
//	behaviour: two seeds are cut and lie differently
//	anti-test of: TestAPeltIsTheSameForItsSeed
//	ft:id=manufacture.pinnipeds.another_seed_is_another_pelt
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnotherSeedIsAnotherPelt(t *testing.T) {
	a, b := peltPlace(harborSealOutline, 7, .4, .8), peltPlace(harborSealOutline, 8, .4, .8)
	if a.here.Sub(b.here).Len() < 1e-5 {
		t.Fatalf("both lie at %v", a.here)
	}
}

// TestAPeltsHairStandsOnItsHide
//
//	tests: HarborSealPelt
//	behaviour: the hair keeps where on the seal it grew, and rises above the hide but not past its own length
//	ft:id=manufacture.pinnipeds.a_pelts_hair_stands_on_its_hide
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPeltsHairStandsOnItsHide(t *testing.T) {
	made, err := HarborSealPelt(11)
	if err != nil {
		t.Fatal(err)
	}
	hide, hair := made[0].Shape.Bounds(), made[1].Shape.Bounds()
	if hair.Max.Y <= hide.Max.Y || hair.Max.Y > hide.Max.Y+2*sealFurFor(0).length {
		t.Fatalf("the hair rises to %g over a hide at %g", hair.Max.Y, hide.Max.Y)
	}
	within := maths.NewBox(maths.V(-.72, 0, -.82), maths.V(.62, .06, .82))
	for _, box := range []maths.Box{hide, hair} {
		if box.Min.X < within.Min.X || box.Min.Y < within.Min.Y || box.Min.Z < within.Min.Z ||
			box.Max.X > within.Max.X || box.Max.Y > within.Max.Y || box.Max.Z > within.Max.Z {
			t.Errorf("it lies in %v, outside the room a vehicle leaves it, %v", box, within)
		}
	}
}
