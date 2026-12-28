// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"math"
	"testing"
)

// jump is the most a curve's second slope changes across its inner stations.
func jump(curve Curve) float64 {
	const near = 1e-4
	most := 0.0
	for i := 1; i+1 < len(curve.at); i++ {
		before := (curve.slope(0, i-1, 1) - curve.slope(0, i-1, 1-near)) /
			(near * (curve.at[i] - curve.at[i-1]))
		after := (curve.slope(0, i, near) - curve.slope(0, i, 0)) /
			(near * (curve.at[i+1] - curve.at[i]))
		most = max(most, math.Abs(after-before))
	}
	return most
}

// TestAnEvenCurveDoesNotKinkAHighlight
//
//	tests: evenly, EvenBends
//	behaviour: through an arch, an even curve's curvature does not jump at a
//	station, and the plain curve's does
//	ft:id=manufacture.geometry.even.curvature_does_not_jump
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnEvenCurveDoesNotKinkAHighlight(t *testing.T) {
	at := []float64{0, .5, 1.2, 1.6, 2.5, 3}
	rows := make([][]float64, len(at))
	for i, x := range at {
		rows[i] = []float64{.3 * math.Sin(.45*x)}
	}
	even := jump(NewCurve(at, rows, Shaping{Even: true}))
	plain := jump(NewCurve(at, rows, Shaping{}))
	if even > 1e-3 || plain < .01 {
		t.Fatalf("curvature jumps by %v when even and %v when not", even, plain)
	}
}

// TestAnEvenCurveDoesNotRunPast
//
//	tests: evenly
//	behaviour: beside a steep step the curve stays between its stations
//	anti-test of: TestAnEvenCurveDoesNotKinkAHighlight
//	ft:id=manufacture.geometry.even.it_does_not_run_past
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnEvenCurveDoesNotRunPast(t *testing.T) {
	rows := [][]float64{{0}, {.01}, {.02}, {1}, {1.01}, {1.02}}
	curve := NewCurve([]float64{0, 1, 2, 3, 4, 5}, rows, Shaping{Even: true})
	for i := 0; i <= 500; i++ {
		x := float64(i) / 100
		low := rows[min(int(x), 4)][0]
		high := rows[min(int(x), 4)+1][0]
		if v := curve.At(x).Values[0]; v < low-1e-12 || v > high+1e-12 {
			t.Fatalf("at %v the curve is %v, outside %v to %v", x, v, low, high)
		}
	}
}
