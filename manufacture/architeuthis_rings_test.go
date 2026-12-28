// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// nearestTheMiddle is how near a part's faces come to the line down the middle
// of it. A disc across it is a triangle that may have every corner at its rim.
func nearestTheMiddle(t *testing.T, row vehicleProfile,
	item vehiclePart) float64 {
	t.Helper()
	made, err := row.solidPart(item, nil)
	if err != nil {
		t.Fatalf("%s: %v", item.spec.Name, err)
	}
	near, middle := math.Inf(1), item.frame.Origin
	for _, face := range made.Faces {
		for k, a := range face {
			b := face[(k+1)%3]
			a.Z, b.Z = middle.Z, middle.Z
			near = min(near, fromLine(middle, a, b))
		}
	}
	return near
}

// fromLine is how far a place is from the piece of a line between two others.
func fromLine(p, a, b maths.Vec) float64 {
	along := b.Sub(a)
	share := 0.0
	if long := along.Dot(along); long > 0 {
		share = min(max(p.Sub(a).Dot(along)/long, 0), 1)
	}
	return p.Sub(a.Add(along.Scale(share))).Len()
}

// TestHerRingsAreOpen
//
//	tests: vehicleProfileOf, vehicleProfile.solidPart
//	behaviour: the rings round both hulls and round the sensor bay are rings, with
//	  the whole of the inside clear, and the duct one of them was made of, which
//	  ends in a disc, is not
//	ft:id=manufacture.architeuthis_rings.her_rings_are_open
//	ft:role=correctness
//	ft:inputs=file;inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHerRingsAreOpen(t *testing.T) {
	const clear = .92 // of a ring's own size
	size := map[string]float64{"hull/rib-": 5.62, "porcupine/ring-": 2.74}
	for _, hull := range []string{"architeuthis-inner-hull",
		"architeuthis-outer-hull"} {
		row := roomProfile(t, hull)
		for name, wide := range size {
			rings := roomParts(row, name)
			if len(rings) < 3 {
				t.Fatalf("%s has %d of %s", hull, len(rings), name)
			}
			for _, item := range rings {
				if near := nearestTheMiddle(t, row, item); near < clear*wide {
					t.Errorf("%s of %s comes to %.2f m of the middle",
						item.spec.Name, hull, near)
				}
			}
		}
	}
	was, err := ReadVehicleProfile("ring.yaml", []byte("version: 1\n"+
		"name: ring\npaint: [0.1,0.1,0.1]\ntrim: [0.1,0.1,0.1]\nparts:\n"+
		"  - {name: ring, shape: duct, finish: gunmetal, at: [0,0,2.5], "+
		"size: [5.62,5.46,0.42], count: 0}\n"))
	if err != nil {
		t.Fatal(err)
	}
	row, err := vehicleProfileOf(was)
	if err != nil {
		t.Fatal(err)
	}
	if near := nearestTheMiddle(t, row, row.parts[0]); near > 1 {
		t.Errorf("a duct was said to be open to %.2f m", near)
	}
}
