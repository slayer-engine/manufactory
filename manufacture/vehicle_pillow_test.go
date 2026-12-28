package manufacture

import (
	"math"
	"testing"
)

// middle is how high a pillow's top stands over a place, and how much its cloth
// is stretched.
func middle(p vehiclePillow, x, z float64) (high, stretch float64) {
	nets := p.filled(.92, .50, 7)
	near, n := 1.0, 0.0
	for j := range nets[0].long {
		for i := range nets[0].wide {
			at := nets[0].at[j*nets[0].wide+i]
			if gone := math.Hypot(at.X-x, at.Z-z); gone < near {
				near, high = gone, at.Y
			}
			if i > 0 {
				stretch += math.Abs(at.Sub(nets[0].at[j*nets[0].wide+i-1]).Len()/pillowCell - 1)
				n++
			}
		}
	}
	return high, stretch / n
}

// TestAPillowIsFilled: the filling lifts the middle and the cloth keeps its length.
//
//	tests: vehiclePillow.filled
//	behaviour: a plump pillow stands up in the middle while its cloth stretches by under six in a hundred
//	added: 2026-12-22
func TestAPillowIsFilled(t *testing.T) {
	high, stretch := middle(vehiclePillow{Plump: 1}, .1, 0)
	t.Logf("%.3f m high, stretch %.3f", high, stretch)
	if high < .10 || high > .26 || stretch > .06 {
		t.Errorf("%.3f m high, stretched by %.3f", high, stretch)
	}
}

// TestAHeadLeavesAHollow is the anti-test: where a head lay it is not so high.
//
//	tests: vehiclePillow.filled
//	behaviour: where a head lay the pillow stands at least 3 cm lower
//	added: 2026-12-22
func TestAHeadLeavesAHollow(t *testing.T) {
	full, _ := middle(vehiclePillow{Plump: 1}, .1, 0)
	slept, _ := middle(vehiclePillow{Plump: 1, Hollow: [4]float64{.1, 0, .30, .07}}, .1, 0)
	t.Logf("%.3f m, and %.3f where a head lay", full, slept)
	if slept > full-.03 {
		t.Errorf("%.3f m where a head lay, and %.3f where none did", slept, full)
	}
}

var testRug = vehicleRug{Knot: .02, Pile: .01, Border: .15, Step: .06, Diamonds: 2,
	Colours: [][3]float64{{.1, 0, 0}, {0, .1, 0}, {.4, .4, .3}, {0, 0, .1}, {.3, .2, 0}}}

// TestARugIsTiedTheSameBothWays: the pattern is its own mirror, and has a border.
//
//	tests: vehicleRug.tied
//	behaviour: the knot pattern is the same either side of the middle and uses every colour
//	added: 2026-12-22
func TestARugIsTiedTheSameBothWays(t *testing.T) {
	used := map[int]bool{}
	for i := range 40 {
		for j := range 60 {
			x, z := .01+.02*float64(i), .01+.02*float64(j)
			one := testRug.tied(x, z, 1.6, 2.4)
			used[one] = true
			if other := testRug.tied(-x, z, 1.6, 2.4); one != other {
				t.Fatalf("%d at %.2f, %.2f and %d across from it", one, x, z, other)
			}
		}
	}
	if len(used) != len(testRug.Colours) {
		t.Errorf("%d colours of %d are in it", len(used), len(testRug.Colours))
	}
}

// TestARugOfTooManyKnotsIsRefused is its anti-test.
//
//	tests: vehiclePartSpec.checkRug
//	behaviour: a rug of far too many knots is refused and one of ordinary knots is taken
//	added: 2026-12-22
func TestARugOfTooManyKnotsIsRefused(t *testing.T) {
	fine := testRug
	fine.Knot = .002
	if _, err := (vehiclePartSpec{Size: [3]float64{1.6, 0, 2.4}, Rug: &fine}).checkRug(); err == nil {
		t.Error("a rug of 960000 knots was taken")
	}
	if _, err := (vehiclePartSpec{Size: [3]float64{1.6, 0, 2.4}, Rug: &testRug}).checkRug(); err != nil {
		t.Error(err)
	}
}

// creases is how far a pillow's top stands from the mean of its neighbours.
func creases(rumple float64) float64 {
	top := vehiclePillow{Plump: .5, Rumple: rumple}.filled(.92, .50, 7)[0]
	sum, n := 0.0, 0.0
	for j := 8; j < top.long-8; j++ {
		for i := 8; i < top.wide-8; i++ {
			at := func(i, j int) float64 { return top.at[j*top.wide+i].Y }
			off := at(i, j) - (at(i-3, j)+at(i+3, j)+at(i, j-3)+at(i, j+3))/4
			sum, n = sum+off*off, n+1
		}
	}
	return math.Sqrt(sum / n)
}

// TestARumpledPillowIsCreased: squashed cloth folds. Its anti-test is the same
// pillow with nobody on it, which must be far smoother.
//
//	tests: vehiclePillow.filled
//	behaviour: a rumpled pillow is at least twice as creased as a made one
//	added: 2026-12-22
func TestARumpledPillowIsCreased(t *testing.T) {
	t.Parallel()
	made, slept := creases(0), creases(.10)
	t.Logf("creases: made %.4f m, rumpled %.4f m", made, slept)
	if slept < .0025 || slept < 2*made {
		t.Errorf("rumpled stands %.4f m out of true and made %.4f", slept, made)
	}
}
