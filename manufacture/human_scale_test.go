// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// TestScaleHumanStandsExactlyTwoMetresTall
//
//	tests: manufacture.KindNamed, manufacture.MakeWithComplexity, good.Things, good.Bounds
//	behaviour: at every level the metal figure's points run from 0 to exactly 2 metres
//	ft:id=manufacture.human_scale.scale_human_stands_exactly_two_metres_tall
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestScaleHumanStandsExactlyTwoMetresTall(t *testing.T) {
	row, err := manufacture.KindNamed("human-scale-2m")
	if err != nil {
		t.Fatal(err)
	}
	for _, detail := range manufacture.Complexities() {
		made, err := manufacture.MakeWithComplexity(row, manufacture.Sow(1), detail)
		if err != nil {
			t.Fatal(detail, err)
		}
		parts, err := made.Things(maths.Local())
		if err != nil {
			t.Fatal(detail, err)
		}
		low, high := math.Inf(1), math.Inf(-1)
		for _, part := range parts {
			for _, point := range part.Shape.(*mesh.Mesh).Points() {
				low, high = min(low, point.Y), max(high, point.Y)
			}
			if part.Material.Metal == nil {
				t.Fatal("scale mannequin has no material optics")
			}
		}
		if math.Abs(low) > 1e-12 || math.Abs(high-2) > 1e-12 {
			t.Fatalf("%s: actual geometry spans %g to %g metres", detail, low, high)
		}
		bounds := made.Bounds()
		if bounds.Min.Y != 0 || bounds.Max.Y != 2 {
			t.Fatalf("incorrect scale bounds: %v", bounds)
		}
	}
}

// anti-test of TestScaleHumanStandsExactlyTwoMetresTall
//
//	tests: KindNamed, Sow, MakeWithComplexity, good.PartCount
//	behaviour: an unsown seed gives an error and no parts of a figure
//	ft:id=manufacture.human_scale.scale_human_refuses_an_unsown_seed
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestScaleHumanRefusesAnUnsownSeed(t *testing.T) {
	row, err := manufacture.KindNamed("human-scale-2m")
	if err != nil {
		t.Fatal(err)
	}
	seed := unsown(manufacture.Sow(1))
	made, err := manufacture.MakeWithComplexity(row,
		seed, "quick")
	if err == nil || made.PartCount() != 0 {
		t.Fatal("unsown construction returned a scale human")
	}
}
