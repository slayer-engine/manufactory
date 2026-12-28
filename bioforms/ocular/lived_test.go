// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package ocular

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// testGlobe is a globe's radius in metres, about an adult's.
const testGlobe = .0121

// livedEye is a brown eye with some age on it.
func livedEye(t *testing.T, spec LivedSpec) *Lived {
	t.Helper()
	plain, err := NewSurface(Human(HumanIris{Seed: 3}))
	if err != nil {
		t.Fatal(err)
	}
	spec.Globe = testGlobe
	lived, err := NewLived(plain, spec)
	if err != nil {
		t.Fatal(err)
	}
	return lived
}

// redness is how much redder than blue the eye is, over places at one angle
// from the gaze, on the side toward the corners.
func redness(eye *Lived, polar float64) float64 {
	total := 0.0
	const places = 200
	for i := range places {
		level := .5 * (float64(i)/places - .5)
		sine, cosine := math.Sincos(polar)
		at := maths.V(sine*math.Cos(level), sine*math.Sin(level), cosine)
		colour := eye.At(at.Scale(testGlobe))
		total += colour.R / colour.B
	}
	return total / places
}

// TestTheCornerOfARedEyeIsRedder
//
//	tests: Lived.Within
//	behaviour: blood shows more toward the corner than beside the iris
//	ft:id=bioforms.ocular.lived.the_corner_of_a_red_eye_is_redder
//	ft:role=correctness
//	ft:inputs=seeded-rng:3
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheCornerOfARedEyeIsRedder(t *testing.T) {
	eye := livedEye(t, LivedSpec{Red: 1, Seed: 3})
	beside, corner := redness(eye, .62), redness(eye, 1.2)
	if corner < 1.05*beside {
		t.Fatalf("corner %.3f, beside the iris %.3f", corner, beside)
	}
}

// TestAnEyeWithNoAgeIsThePlainEye
//
//	tests: NewLived, Lived.Within
//	behaviour: with every share at nought the texture is the one it was given
//	anti-test of: TestTheCornerOfARedEyeIsRedder
//	ft:id=bioforms.ocular.lived.an_eye_with_no_age_is_the_plain_eye
//	ft:role=correctness
//	ft:inputs=seeded-rng:3
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnEyeWithNoAgeIsThePlainEye(t *testing.T) {
	eye := livedEye(t, LivedSpec{Seed: 3})
	for i := range 200 {
		sine, cosine := math.Sincos(float64(i) * .0065)
		at := maths.V(sine*.8, sine*.6, cosine).Scale(testGlobe)
		plain, lived := eye.eye.At(at), eye.At(at)
		if math.Abs(plain.Luminance()-lived.Luminance()) > 1e-12 {
			t.Fatalf("at %v the plain eye is %v and this one %v", at, plain, lived)
		}
	}
}
