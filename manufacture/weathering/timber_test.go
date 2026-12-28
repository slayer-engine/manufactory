// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package weathering

import (
	"math"
	"testing"
)

// yearsLooked is how many years of a tree the tests walk through.
const yearsLooked = 60

// yearly walks out from a tree's pith and gives each year's width, in even
// years, and how dark it is.
func yearly(rings func(years float64) (through, dark float64)) (wide,
	dark []float64) {
	const fine = 400
	last, began := 2.0, 0.0
	for i := range yearsLooked * fine {
		at := float64(i) / fine
		through, shade := rings(at)
		if through < last-.5 {
			wide, dark = append(wide, at-began), append(dark, shade)
			began = at
		}
		last = through
	}
	return wide[1:], dark[1:]
}

// swing is how much some numbers differ, as a share of their mean.
func swing(values []float64) float64 {
	mean, square := 0.0, 0.0
	for _, one := range values {
		mean += one / float64(len(values))
	}
	for _, one := range values {
		square += (one - mean) * (one - mean) / float64(len(values))
	}
	return math.Sqrt(square) / mean
}

// TestNoTwoYearsOfATreeAreAlike
//
//	tests: grownYear
//	behaviour: a board's rings differ in width and in darkness
//	ft:id=manufacture.weathering.timber.no_two_years_are_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoTwoYearsOfATreeAreAlike(t *testing.T) {
	wide, dark := yearly(func(years float64) (float64, float64) {
		return grownYear(5, years)
	})
	t.Logf("%d years; width swings %.2f, darkness %.2f", len(wide),
		swing(wide), swing(dark))
	if swing(wide) < .15 || swing(dark) < .2 {
		t.Errorf("width swings %.2f and darkness %.2f: a comb", swing(wide),
			swing(dark))
	}
}

// TestEvenRingsAreAComb
//
//	tests: grownYear
//	behaviour: the measure tells rings of one width and one darkness
//	anti-test of: TestNoTwoYearsOfATreeAreAlike
//	ft:id=manufacture.weathering.timber.even_rings_are_a_comb
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEvenRingsAreAComb(t *testing.T) {
	wide, dark := yearly(func(years float64) (float64, float64) {
		return years - math.Floor(years), 1
	})
	if swing(wide) > .02 || swing(dark) > 1e-9 {
		t.Errorf("even rings swing %.2f and %.2f", swing(wide), swing(dark))
	}
}
