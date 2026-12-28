// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// bentleySpecial is the name of the Old Number One special's file.
const bentleySpecial = "bentley-old-number-one-special"

// bentleyParts are the special's parts by name, as placed: of a pair, the
// starboard one, and of a row, the first.
func bentleyParts(t *testing.T) map[string]vehiclePart {
	t.Helper()
	row, err := VehicleNamed(bentleySpecial)
	if err != nil {
		t.Fatal(err)
	}
	made, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	parts := map[string]vehiclePart{}
	for _, item := range made.parts {
		if _, kept := parts[item.spec.Name]; !kept {
			parts[item.spec.Name] = item
		}
	}
	return parts
}

// TestTheBentleyHasItsPublishedSize
//
//	tests: VehicleNamed, vehicleProfileOf
//	behaviour: the wheels stand 3.048 metres apart on tracks of 1.422 and
//	1.486, to a centimetre, on tyres 0.90 across and 0.176 wide, to 5 mm,
//	round 21 inch rims
//	ft:id=manufacture.bentley_special.published_size
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBentleyHasItsPublishedSize(t *testing.T) {
	parts := bentleyParts(t)
	front, rear := parts["wheel/front-tyre"], parts["wheel/rear-tyre"]
	high, wide := 0.0, 0.0
	for _, s := range front.spec.Sections {
		high, wide = max(high, 2*s[1]), max(wide, 2*s[0])
	}
	seat := 2 * front.spec.Openings[0].Oval[2]
	base := rear.frame.Origin.Z - front.frame.Origin.Z
	const flanges = .04 // metres, both sides of a 21 inch rim
	for name, one := range map[string][3]float64{
		"wheelbase":   {base, 3.048, .01},
		"front track": {2 * front.frame.Origin.X, 1.422, .01},
		"rear track":  {2 * rear.frame.Origin.X, 1.486, .01},
		"tyre":        {high, .899, .005},
		"tread":       {wide, .176, .005},
		"rim":         {seat, .5334 + flanges, .01},
	} {
		if math.Abs(one[0]-one[1]) > one[2] {
			t.Errorf("%s is %.3f, wanted %.3f", name, one[0], one[1])
		}
	}
}

// TestTheBentleyIsKnownForWhatItIs
//
//	tests: vehicleProfileOf, railSheet, railBounds
//	behaviour: what makes it this car is there: a flat radiator behind the
//	front axle and taller than it is wide, a bonnet a quarter of the car
//	long with straps over it, wings that turn with no wheel arch in the
//	body, a tank across the tail behind the rear axle, levers outside the
//	body, and 72 spokes a wheel
//	anti-test of: TestTheBentleyHasItsPublishedSize
//	ft:id=manufacture.bentley_special.known_for
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBentleyIsKnownForWhatItIs(t *testing.T) {
	parts := bentleyParts(t)
	box := func(name string) maths.Box {
		item, is := parts[name]
		if !is {
			t.Fatalf("no part %s", name)
		}
		return railBounds(railSheet(item.spec.Rails))
	}
	shell, bonnet, body := box("radiator/shell"), box("bonnet/skin"),
		box("body/shell")
	size := shell.Max.Sub(shell.Min)
	spokes := 0
	for name, item := range parts {
		if strings.HasPrefix(name, "wheel/front-spokes") {
			spokes += len(item.spec.Points) - 1
		}
	}
	for what, is := range map[string]bool{
		"radiator behind the axle": shell.Min.Z > parts["wheel/front-tyre"].
			frame.Origin.Z,
		"radiator taller than wide":  size.Y > size.X,
		"long bonnet":                bonnet.Max.Z-bonnet.Min.Z > 1.05,
		"straps":                     parts["bonnet/strap-2"].spec.On != nil,
		"one opening, for the seats": len(parts["body/shell"].spec.Openings) == 1,
		"tank behind the axle": parts["tank/slab"].frame.Origin.Z >
			parts["wheel/rear-tyre"].frame.Origin.Z,
		"lever outside": parts["lever/brake"].spec.Points[2][0] > body.Max.X,
		"spokes":        spokes == 72,
	} {
		if !is {
			t.Errorf("not so: %s", what)
		}
	}
}

// TestTheBentleyHasNothingLoose
//
//	tests: AssessVehicle, VehicleNamed
//	behaviour: no part is buried or stands on nothing, no bar gapes and no
//	lining shows through
//	ft:id=manufacture.bentley_special.nothing_loose
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBentleyHasNothingLoose(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed(bentleySpecial)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFloating, massess.CodeRodGaping,
		massess.CodeLiningThrough) {
		t.Error(one.Message)
	}
}

// TestTheBentleyIsNotTooHeavy
//
//	tests: VehicleNamed, roundRefs
//	behaviour: the special is under two million triangles
//	ft:id=manufacture.bentley_special.not_too_heavy
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-ceiling
//	added: 2026-12-23
func TestTheBentleyIsNotTooHeavy(t *testing.T) {
	t.Parallel()
	row, err := VehicleNamed(bentleySpecial)
	if err != nil {
		t.Fatal(err)
	}
	faces, all := partFaces(t, row)
	const told = 40_000
	for name, count := range faces {
		if count > told {
			t.Logf("%8d %s", count, name)
		}
	}
	if t.Logf("%8d in all", all); all > vehicleMostFaces {
		t.Errorf("%d triangles, over %d", all, vehicleMostFaces)
	}
}
