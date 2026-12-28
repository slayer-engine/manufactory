// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package branching

import (
	"math"
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

type ringDraws struct{ calls []int }

func (s *ringDraws) Draw(row, index, which int) float64 {
	s.calls = append(s.calls, which+10)
	return .25
}
func (s *ringDraws) Swing(row, index, which int) float64 {
	s.calls = append(s.calls, which)
	return .5
}

// TestRingPlacesAnUntwistedPartAndKeepsDrawOrder
//
//	tests: NewRing, Ring.Place
//	behaviour: an untwisted ring puts its first part at (2, 0, 0) and draws 0, 11 then 2
//	ft:id=manufacture.ring.ring_places_an_untwisted_part_and_keeps_draw_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestRingPlacesAnUntwistedPartAndKeepsDrawOrder(t *testing.T) {
	ring, err := NewRing(4, 2, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	draws := &ringDraws{}
	got := ring.Place(0, 0, draws)
	if got.Origin != maths.V(2, 0, 0) || got.Scale != 1 || got.Orientation.Y != maths.YAxis {
		t.Fatalf("placement: %+v", got)
	}
	if !reflect.DeepEqual(draws.calls, []int{0, 11, 2}) {
		t.Fatalf("draws were reordered: %v", draws.calls)
	}
}

// TestRingRefusesInvalidGeometry
//
//	tests: NewRing
//	behaviour: a ring with no parts or out-of-range values is refused, one part at the centre is not
//	ft:id=manufacture.ring.ring_refuses_invalid_geometry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestRingRefusesInvalidGeometry(t *testing.T) {
	for _, values := range []struct {
		count                              int
		radius, lean, stray, uneven, twist float64
	}{
		{0, 1, 0, 0, 0, 0}, {1, -1, 0, 0, 0, 0},
		{1, math.NaN(), 0, 0, 0, 0}, {1, 1, math.Inf(1), 0, 0, 0},
		{1, 1, 0, 1, 0, 0}, {1, 1, 0, 0, 1, 0},
		{1, 1, 0, 0, 0, 1.1},
	} {
		if _, err := NewRing(values.count, values.radius, values.lean, values.stray, values.uneven, values.twist); err == nil {
			t.Fatalf("accepted invalid ring: %+v", values)
		}
	}
	if _, err := NewRing(1, 0, 0, 0, 0, 0); err != nil {
		t.Fatalf("refused a part at the centre: %v", err)
	}
}
