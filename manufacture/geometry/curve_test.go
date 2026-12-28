// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"math"
	"testing"
)

// TestACurveHitsItsStationsAndNeverPassesThem
//
//	tests: NewCurve, Curve.Samples
//	behaviour: every station is hit and nothing goes past its two ends
//	ft:id=manufacture.geometry.curve.a_curve_hits_its_stations
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACurveHitsItsStationsAndNeverPassesThem(t *testing.T) {
	at := []float64{0, 1, 4, 10, 11}
	rows := [][]float64{{.2}, {3}, {6}, {6}, {1}}
	curve := NewCurve(at, rows, Shaping{Lengths: []int{0}, Dome: true})
	hit := 0
	for _, s := range curve.Samples(2.5, []int{0}) {
		i := min(int(s.Station), len(rows)-2)
		low, high := rows[i][0], rows[i+1][0]
		if s.Values[0] < min(low, high)-1e-9 ||
			s.Values[0] > max(low, high)+1e-9 {
			t.Fatalf("at %v the curve is %v", s.Station, s.Values[0])
		}
		if s.Station == math.Trunc(s.Station) {
			if s.Values[0] != rows[int(s.Station)][0] {
				t.Fatalf("station %v is %v", s.Station, s.Values[0])
			}
			hit++
		}
	}
	if hit != len(rows) {
		t.Fatalf("%d of %d stations", hit, len(rows))
	}
}

// TestALoneSharpTurnIsAnEdge
//
//	tests: Breaks
//	behaviour: a step and a lone crank are edges
//	ft:id=manufacture.geometry.curve.a_lone_sharp_turn_is_an_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALoneSharpTurnIsAnEdge(t *testing.T) {
	broken := Breaks([]float64{0, 1, 2, 3, 4},
		[]float64{0, 0, 0, .7, 1.4})
	if !broken[2] || broken[1] || broken[3] {
		t.Fatal(broken)
	}
}

// TestARunOfTurnsIsNotAnEdge
//
//	tests: Breaks
//	behaviour: the turns of a coarse curve are not edges
//	anti-test of: TestALoneSharpTurnIsAnEdge
//	ft:id=manufacture.geometry.curve.a_run_of_turns_is_not_an_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARunOfTurnsIsNotAnEdge(t *testing.T) {
	broken := Breaks([]float64{0, 1, 2, 3, 4},
		[]float64{0, 1.2, 1.7, 1.85, 1.85})
	for i, is := range broken {
		if is {
			t.Fatalf("station %d: %v", i, broken)
		}
	}
}

// creases is the stations a curve through one column keeps as edges.
func creases(at, values []float64, dome bool) []int {
	rows := make([][]float64, len(values))
	for i, value := range values {
		rows[i] = []float64{value}
	}
	curve := NewCurve(at, rows, Shaping{Lengths: []int{0}, Dome: dome})
	var found []int
	for i, is := range curve.broken {
		if is {
			found = append(found, i)
		}
	}
	return found
}

// TestARoundNoseHasNoEdgeBehindItsTip
//
//	tests: NewCurve, spareNose
//	behaviour: the hard turn behind a bulging nose or tail is not an edge
//	ft:id=manufacture.geometry.curve.a_round_nose_has_no_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARoundNoseHasNoEdgeBehindItsTip(t *testing.T) {
	// The keel of a submarine's bow, and the same turned to be its stern.
	bow := []float64{.8, 4.4, 5.4, 5.6, 5.6}
	stern := []float64{5.6, 5.6, 5.4, 4.4, .8}
	if got := creases([]float64{0, 4, 13.5, 31.5, 103.5}, bow, true); got != nil {
		t.Errorf("bow has edges at %v", got)
	}
	if got := creases([]float64{0, 72, 90, 99.5, 103.5}, stern, true); got != nil {
		t.Errorf("stern has edges at %v", got)
	}
}

// TestAnEdgeNearTheTipIsKeptWhereItWasMeant
//
//	tests: NewCurve, spareNose
//	behaviour: a corner, a chamfered cylinder and an undomed end keep theirs
//	anti-test of: TestARoundNoseHasNoEdgeBehindItsTip
//	ft:id=manufacture.geometry.curve.an_edge_near_the_tip_is_kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnEdgeNearTheTipIsKeptWhereItWasMeant(t *testing.T) {
	bow := []float64{.8, 4.4, 5.4, 5.6, 5.6}
	for name, one := range map[string]struct {
		at, values []float64
		dome       bool
	}{
		"a corner":             {[]float64{0, 1, 5, 9, 13}, []float64{0, 9, 9.4, 9.6, 9.6}, true},
		"a chamfered cylinder": {[]float64{0, 1, 5, 9, 13}, []float64{1, 1.6, 1.6, 1.6, 1.6}, true},
		"an end not domed":     {[]float64{0, 4, 13.5, 31.5, 103.5}, bow, false},
	} {
		got := creases(one.at, one.values, one.dome)
		if len(got) != 1 || got[0] != 1 {
			t.Errorf("%s: edges at %v, want station 1", name, got)
		}
	}
}
