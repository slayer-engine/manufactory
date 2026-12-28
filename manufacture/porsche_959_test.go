// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// coupe is the Porsche 959 as built.
func coupe(t *testing.T) vehicleProfile {
	t.Helper()
	row, err := VehicleNamed("porsche-959")
	if err != nil {
		t.Fatal(err)
	}
	made, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestThePorsche959HasItsPublishedSize
//
//	tests: VehicleNamed, vehicleProfileOf, railSheet
//	behaviour: the body is 4.260 by 1.840 by 1.280 metres, and the wheels
//	stand 2.272 apart on tracks of 1.504 and 1.550, to a centimetre
//	ft:id=manufacture.porsche_959.published_size
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestThePorsche959HasItsPublishedSize(t *testing.T) {
	const near = .01
	hubs := map[string]maths.Vec{}
	low := 1.0
	var shell maths.Box
	for _, item := range coupe(t).parts {
		switch {
		case item.spec.Name == "body/shell":
			shell = railBounds(railSheet(item.spec.Rails))
		case item.spec.Shape == "warp-wheel" && item.hand > 0:
			hubs[item.spec.Name] = item.frame.Origin
			low = min(low, item.frame.Origin.Y-item.spec.Size[0])
		}
	}
	front, rear := hubs["wheel/front"], hubs["wheel/rear"]
	for name, one := range map[string][2]float64{
		"length":      {shell.Max.Z - shell.Min.Z, 4.260},
		"width":       {shell.Max.X - shell.Min.X, 1.840},
		"height":      {shell.Max.Y - low, 1.280},
		"wheelbase":   {rear.Z - front.Z, 2.272},
		"front track": {2 * front.X, 1.504},
		"rear track":  {2 * rear.X, 1.550},
	} {
		if math.Abs(one[0]-one[1]) > near {
			t.Errorf("%s is %.3f, published %.3f", name, one[0], one[1])
		}
	}
}

// TestThePorsche959IsNotA911
//
//	tests: VehicleNamed, railSheet, skinSheet.station
//	behaviour: what sets it apart is there: hips the widest part of it, over
//	the rear axle; air between the wing and the lid; five holes in a wheel;
//	three vents a side
//	anti-test of: TestThePorsche959HasItsPublishedSize
//	ft:id=manufacture.porsche_959.what_sets_it_apart
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestThePorsche959IsNotA911(t *testing.T) {
	made := coupe(t)
	parts := map[string]vehiclePartSpec{}
	vents := 0
	for _, item := range made.parts {
		parts[item.spec.Name] = item.spec
		if item.hand > 0 && item.spec.Trace != nil && item.spec.Trace.View == "side" &&
			strings.HasPrefix(item.spec.Name, "vent/") &&
			strings.HasSuffix(item.spec.Name, "-back") {
			vents++
		}
	}
	shell := railSheet(parts["body/shell"].Rails)
	widest, at := 0.0, 0.0
	lid := func(z float64) float64 {
		k, _ := skinSheet{sheet: shell, sides: len(shell.rings[0])}.station(z)
		return shell.rings[int(k)][railQuarter].Y
	}
	for _, ring := range shell.rings {
		for _, p := range ring {
			if p.X > widest {
				widest, at = p.X, p.Z
			}
		}
	}
	if math.Abs(at-1.136) > .25 {
		t.Errorf("widest at z %.2f, not over the rear axle", at)
	}
	wing := railSheet(parts["wing/loop"].Rails)
	middle := wing.rings[len(wing.rings)/2]
	if air := middle[3*railQuarter].Y - lid(middle[0].Z); air < .05 {
		t.Errorf("%.3f of air under the wing, want 0.05", air)
	}
	if holes := len(parts["wheel/front-face"].Openings); holes%5 != 0 || holes == 0 {
		t.Errorf("%d openings in a wheel, want fives", holes)
	}
	if vents != 3 {
		t.Errorf("%d vents a side, want 3", vents)
	}
}

// TestThePorsche959HasNothingLoose
//
//	tests: AssessVehicle, VehicleNamed
//	behaviour: no part is buried in another or stands on nothing
//	ft:id=manufacture.porsche_959.nothing_loose
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestThePorsche959HasNothingLoose(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed("porsche-959")
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried, massess.CodePartFloating) {
		t.Error(one.Message)
	}
}
