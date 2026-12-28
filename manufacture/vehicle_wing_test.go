// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// wingFile is a file of one wing, made of flow yaml.
func wingFile(wing string) string {
	return "version: 1\nname: example\nwings: [" + wing + "]\n"
}

// TestAWingStandsAloneInAnyFile
//
//	tests: vehicleSpec.winged, vehicleWing.stood
//	behaviour: a wing in a file with no boat is two parts on two joints, the
//	flap's on the other's, and assess finds nothing wrong with them
//	ft:id=manufacture.vehicle_wing.a_wing_stands_alone
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingStandsAloneInAnyFile(t *testing.T) {
	spec := boatSpec(t, massess.WingExample)
	for _, name := range []string{"wing/main", "wing/flap", "post"} {
		if _, count := boatPart(spec, name); count != 1 {
			t.Errorf("%d parts are called %q", count, name)
		}
	}
	wing, flap := spec.Mounts["wing"], spec.Mounts["wing/flap"]
	if wing.Joint == nil || flap.Joint == nil || flap.On != "wing" {
		t.Errorf("the wing's mounts are %+v and %+v", wing, flap)
	}
	row, err := ReadVehicleProfile("example.yaml",
		[]byte(massess.WingExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFaceted) {
		t.Error(one.Message, one.Hint)
	}
}

// TestAWingThatCannotStandIsRefused
//
//	tests: vehicleWing.filled, wingFilled.settle, vehiclePartSpec.checkWing
//	behaviour: a wing that cannot be is refused with the number that is wrong
//	and one that would do
//	anti-test of: TestAWingStandsAloneInAnyFile
//	ft:id=manufacture.vehicle_wing.what_cannot_stand_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingThatCannotStandIsRefused(t *testing.T) {
	for wing, want := range map[string]string{
		"{height: 20}":                            "name",
		"{name: a, height: 900}":                  "75",
		"{name: a, height: 20, sections: [4]}":    "one of them",
		"{name: a, sections: [4, 0]}":             "section",
		"{name: a, height: 10, area: 300}":        "or less would do",
		"{name: a, height: 10, slot: 0.39}":       "slot",
		"{name: a, camber: 14, flap: 0.15}":       "a camber of",
		"{name: a, lee: up}":                      "starboard",
		"{name: a, skin: wool}":                   "clear",
		"{name: a, element: main}":                "both",
		"{name: a}, {name: a}":                    "already",
		"{name: a, height: 20, on: no-such-mast}": "no-such-mast",
	} {
		_, err := ReadVehicleProfile("example.yaml", []byte(wingFile(wing)))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s wants %q in its refusal: %v", wing, want, err)
		}
	}
	part := vehiclePartSpec{Name: "a", Shape: "wing"}
	if _, err := part.checkWing(); err == nil {
		t.Error("a part of shape wing with no wing was taken")
	}
}

// wingMade is a wing with its numbers filled in, which must be.
func wingMade(t *testing.T, wing vehicleWing) *wingFilled {
	t.Helper()
	made, err := wing.filled()
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// wingArea is how big an element is seen from the side, before it is turned.
func wingArea(made *wingFilled, element string) float64 {
	const rows = 400
	made.Element, made.twist = element, 0
	area := 0.0
	for i := range rows {
		up := (float64(i) + .5) / rows
		area += made.at(up, 1, 0).Sub(made.at(up, 0, 0)).Len() *
			made.Height / rows
	}
	return area
}

// TestAWingIsAsBigAsItWasAsked
//
//	tests: wingFilled.settle, wingFilled.edges
//	behaviour: both elements and the slot between come to the area asked, the
//	flap to its share, and sections add up to the height
//	ft:id=manufacture.vehicle_wing.a_wing_is_as_big_as_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWingIsAsBigAsItWasAsked(t *testing.T) {
	const area, share, near = 260., .3, 1e-6
	made := wingMade(t, vehicleWing{Sections: []float64{12, 14, 14},
		Area: area, Flap: share})
	if made.Height != 40 {
		t.Errorf("sections of 12, 14 and 14 are %g high", made.Height)
	}
	first, flap := wingArea(made, wingMain), wingArea(made, wingFlapWord)
	slot := made.Slot * made.Height
	if math.Abs(first+slot+flap-area) > near ||
		math.Abs(flap-share*area) > near {
		t.Errorf("%.3f, %.3f of slot and %.3f are not %g", first, slot, flap,
			area)
	}
}

// TestCamberTurnsTheFlapBackToWindward
//
//	tests: vehicleWing.stood, wingFilled.turned, wingFilled.at
//	behaviour: with the wing let out to port the flap turns to starboard, so
//	the belly is to port; to starboard it is all the other way; and its nose
//	never reaches the element ahead
//	ft:id=manufacture.vehicle_wing.camber_turns_the_flap_to_windward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestCamberTurnsTheFlapBackToWindward(t *testing.T) {
	for lee, hand := range map[string]float64{"port": 1, "starboard": -1} {
		wing := vehicleWing{Name: "a", Height: 20, Area: 60, Lee: lee}
		mounts := map[string]vehicleMount{}
		if _, err := wing.stood(mounts); err != nil {
			t.Fatal(err)
		}
		whole, flap := mounts["a"].Joint.Rest, mounts["a/flap"].Joint.Rest
		if whole*hand >= 0 || flap*hand <= 0 {
			t.Errorf("lee %s: the wing is at %g and its flap at %g", lee,
				whole, flap)
		}
		made := wingMade(t, wing)
		made.Element = wingFlapWord
		_, tail, _, _ := made.edges(0)
		// its nose is on the line through it, so turning only draws it back
		nose := made.at(0, 0, 0).Z*math.Cos(flap*maths.Degree) + made.hinge(0)
		if nose <= tail-made.Slot {
			t.Errorf("lee %s: the flap's nose is at %.3f, inside %.3f", lee,
				nose, tail)
		}
	}
}

// TestAFlatWingTurnsNothing
//
//	tests: wingFilled.turned
//	behaviour: a wing with no camber has its flap straight behind it, and a
//	nought that is said is not taken for one left out
//	anti-test of: TestCamberTurnsTheFlapBackToWindward
//	ft:id=manufacture.vehicle_wing.a_flat_wing_turns_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFlatWingTurnsNothing(t *testing.T) {
	flat := 0.0
	made := wingMade(t, vehicleWing{Camber: &flat, Trim: &flat})
	if made.turned() != 0 || made.trim != 0 {
		t.Errorf("a flat wing turns %g and is let out %g", made.turned(),
			made.trim)
	}
}
