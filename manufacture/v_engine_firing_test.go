// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// TestWideV12MercedesOrderReachesTopDeadCentre
//
//	tests: NewVEngineAssembly, throwAngle, VEngineAssembly.sample, vEngineLayout.bank
//	behaviour: the V12's pistons reach top dead centre in the Mercedes M120 order, 60 degrees apart
//	ft:id=manufacture.v_engine_firing.wide_v12_mercedes_order_reaches_top_dead_centre
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestWideV12MercedesOrderReachesTopDeadCentre(t *testing.T) {
	want := []int{1, 12, 5, 8, 3, 10, 6, 7, 2, 11, 4, 9}
	if !slices.Equal(wideV12Spec.RotatingThrow.FiringOrder, want) {
		t.Fatal("Wide V12 recipe needs the Mercedes M120 sequence")
	}
	row, err := NewVEngineAssembly(wideV12Spec, assembledEngine)
	if err != nil {
		t.Fatal(err)
	}
	const perBank = 6
	// Cylinder 1 has a zero journal phase on the right-hand, -60° axis.
	// Sample the same motion used by the renderer at 60° crank intervals.
	first := float64(time.Second) * ((-60*maths.Degree - throwAngle(0)) / fullTurn)
	for event, cylinder := range want {
		at := time.Duration(math.Round(first + float64(event)*float64(time.Second)/perBank))
		station := (cylinder - 1) % perBank
		bank, side := 1, 1.0
		if cylinder > perBank {
			bank, side = 0, -1
		}
		piston := row.sample(at).throws[station][throwLeftPiston+bank]
		wrist := row.layout.bank(side).In(piston.Origin)
		peak := row.throw.length + row.throw.radius - assembledBankDatum*row.layout.bore
		if math.Abs(wrist.Y-peak) > 1e-10 {
			t.Fatalf("cylinder %d at %d° reached %g m, want TDC at %g m", cylinder, 60*event, wrist.Y, peak)
		}
	}
}

// TestWideV12MercedesOrderRefusesSharedPinsAndWrongSequence
//
//	tests: VEngineDisplaySpec.check
//	behaviour: shared crankpins or two swapped cylinders in the firing order miss TDC and are refused
//	ft:id=manufacture.v_engine_firing.wide_v12_mercedes_order_refuses_shared_pins_and_wrong_sequence
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestWideV12MercedesOrderRefusesSharedPinsAndWrongSequence(t *testing.T) {
	spec := wideV12Spec
	layout := *spec.RotatingThrow
	spec.RotatingThrow = &layout
	layout.LeftCrankpinLeadDeg = 0
	if err := spec.check(); err == nil || !strings.Contains(err.Error(), "misses TDC by 60°") {
		t.Fatalf("shared pins for the 120° M120 order returned %v", err)
	}
	layout.LeftCrankpinLeadDeg = wideV12Spec.RotatingThrow.LeftCrankpinLeadDeg
	layout.FiringOrder = slices.Clone(layout.FiringOrder)
	layout.FiringOrder[1], layout.FiringOrder[3] = layout.FiringOrder[3], layout.FiringOrder[1]
	if err := spec.check(); err == nil || !strings.Contains(err.Error(), "misses TDC") {
		t.Fatalf("misordered firing cylinders returned %v", err)
	}
}
