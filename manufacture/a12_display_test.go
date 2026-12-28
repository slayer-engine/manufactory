// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestOxcartBuildsInOneCall
//
//	tests: Oxcart, JetDisplayAfterburn, Make
//	behaviour: Oxcart builds the same bounds and parts as kind then Make, and refuses an exploded view
//	ft:id=manufacture.a12_display.oxcart_builds_in_one_call
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestOxcartBuildsInOneCall(t *testing.T) {
	one, err := Oxcart(5, "", Afterburn{Throttle: 1})
	if err != nil {
		t.Fatal(err)
	}
	row, err := JetDisplayAfterburn(A12DisplayKind, "", Afterburn{Throttle: 1})
	if err != nil {
		t.Fatal(err)
	}
	many, err := Make(row, Sow(5))
	if err != nil {
		t.Fatal(err)
	}
	if one.Bounds() != many.Bounds() || one.PartCount() != many.PartCount() ||
		len(one.LocalVolumes()) != len(many.LocalVolumes()) {
		t.Fatal("the one-call build differs from the kind-then-make build")
	}
	if _, err := Oxcart(5, "exploded", Afterburn{}); err == nil {
		t.Fatal("the wrapper let a view the display does not have through")
	}
}

// TestA12DisplaySharesJ58OutletFrames
//
//	tests: JetDisplayEffect, MakeWithComplexity, a12Outlet
//	behaviour: lighting the A-12 adds two fields at each aft outlet without changing its parts or bounds
//	ft:id=manufacture.a12_display.a12_display_shares_j58_outlet_frames
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestA12DisplaySharesJ58OutletFrames(t *testing.T) {
	makeStudy := func(view string, lit bool) good {
		t.Helper()
		row, err := JetDisplayEffect(A12DisplayKind, view, lit)
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeWithComplexity(row, Sow(5), "quick")
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	cold, burning, exposed := makeStudy("", false), makeStudy("", true), makeStudy("cutaway", false)
	if cold.Bounds() != burning.Bounds() || cold.PartCount() != burning.PartCount() ||
		len(cold.LocalVolumes()) != 0 || exposed.PartCount() <= cold.PartCount() {
		t.Fatal("the optic effect changed the airframe or the cutaway lost the engine")
	}
	volumes := burning.LocalVolumes()
	if len(volumes) != 4 {
		t.Fatalf("two outlets should each carry core and halo, got %d fields", len(volumes))
	}
	for i, side := range []float64{-1, 1} {
		outlet := a12Outlet(side, j58Display)
		if outlet.Orientation.Y.Dot(maths.ZAxis) < .999 {
			t.Fatal("outlet does not point aft")
		}
		for _, volume := range volumes[2*i : 2*i+2] {
			if volume.Motion.At(0) != outlet {
				t.Fatalf("plume moved from the J58 outlet %v", outlet.Origin)
			}
		}
	}
}
