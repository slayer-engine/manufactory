// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// pairOf is a floor four metres wide, and a round hull four metres in radius
// with its top at nought, each a vehicle.
func pairOf(test *testing.T) (floor, hull Kind) {
	test.Helper()
	read := func(name, part string) Kind {
		row, err := ReadVehicleProfile(name+".yaml", []byte("version: 1\nname: "+
			name+"\npaint: [0.1,0.1,0.1]\ntrim: [0.1,0.1,0.1]\nparts:\n  - "+
			part+"\n"))
		if err != nil {
			test.Fatal(err)
		}
		return row
	}
	return read("floor", "{name: floor, shape: box, finish: metal, at: [0,0,0], "+
			"size: [4,0.2,4]}"),
		read("hull", "{name: hull, shape: body, finish: metal, count: 64, "+
			"sections: [[-12,4,-8,0],[-4,4,-8,0],[4,4,-8,0],[12,4,-8,0]]}")
}

// TestAPairIsAskedWhereItStands
//
//	tests: AssessPair
//	behaviour: a floor on a round hull is reported, but not with the hull far below it or off to one side
//	ft:id=manufacture.vehicle_pair.a_pair_is_asked_where_it_stands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPairIsAskedWhereItStands(test *testing.T) {
	floor, hull := pairOf(test)
	for _, one := range []struct {
		name  string
		at    maths.Vec
		found int
	}{{"laid on it", maths.V(0, 0, 3), 1}, {"far down", maths.V(0, -5, 3), 0},
		{"to one side", maths.V(10, 0, 3), 0}} {
		found, err := AssessPair(floor, hull,
			maths.NewSubspace(one.at, maths.Identity, 1))
		if err != nil {
			test.Fatal(err)
		}
		if len(found) != one.found ||
			len(found) == 1 && found[0].Code != massess.CodeFitmentGap {
			test.Errorf("%s: %+v", one.name, found)
		}
	}
}
