// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// named is the paths of a vehicle's findings of one code, numbers cut off.
func named(t *testing.T, row Kind, code string) []string {
	t.Helper()
	var paths []string
	for _, one := range found(t, row, code) {
		path, _, _ := strings.Cut(one.PartPath, "#")
		paths = append(paths, path)
	}
	return paths
}

// station is one row of a vehicle's table.
func station(t *testing.T, row Kind, name string) massess.Station {
	t.Helper()
	table, err := VehicleStations(row)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(table)
	for _, one := range table.Rows {
		if one.Name == name {
			return one
		}
	}
	t.Fatalf("no %s in\n%s", name, table)
	return massess.Station{}
}

// strake is a body with a fin under it, its root at a height.
func strake(t *testing.T, root string) Kind {
	t.Helper()
	row, err := ReadVehicleProfile("strake.yaml", []byte(`version: 1
name: strake
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: hull
    shape: body
    sections: [[-5,1,-1,1],[5,1,-1,1]]
  - name: strake
    shape: foil
    at: [0,`+root+`,0]
    turn-deg: [0,0,-90]
    sections: [[0,0,1,2,0.1],[0.6,0,2,1,0.08]]
`))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// TestAStrakeBroughtOutIsSeen
//
//	tests: AssessVehicle
//	behaviour: a strake under the keel passes, and one inside does not
//	anti-test of: TestAFloatingScrewIsFound
//	ft:id=manufacture.vehicle_showing.a_strake_brought_out_is_seen
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAStrakeBroughtOutIsSeen(t *testing.T) {
	out := strake(t, "-0.9")
	if paths := named(t, out, massess.CodePartBuried); len(paths) != 0 {
		t.Fatal(paths)
	}
	in := strake(t, "0.5")
	if paths := named(t, in, massess.CodePartBuried); len(paths) != 1 {
		t.Fatal(paths)
	}
}

// TestTheGuidesExampleKeepsItsFacts
//
//	tests: assess.FactsExample, VehicleStations, AssessVehicle
//	behaviour: the example builds, shows every part, and its sail is where
//	its comments say, front the steeper
//	anti-test of: TestASailOnBackwardsReadsSo
//	ft:id=manufacture.vehicle_showing.the_guides_example_keeps_its_facts
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheGuidesExampleKeepsItsFacts(t *testing.T) {
	row, err := ReadVehicleProfile("example.yaml",
		[]byte(massess.FactsExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFloating, massess.CodePartFaceted) {
		t.Error(one.Message)
	}
	sail := station(t, row, "hull/sail")
	near := func(got, want float64) bool {
		return got-want < .02 && want-got < .02
	}
	if !near(sail.From, .30) || !near(sail.To, .55) ||
		!near(sail.Above, 1.0/3) || sail.Foil.Steeper != "front" {
		t.Fatalf("%+v %+v", sail, sail.Foil)
	}
}

// tailed is a hull with a ducted screw each side of its tail, set at a
// place out from the middle.
func tailed(t *testing.T, out string) Kind {
	t.Helper()
	row, err := ReadVehicleProfile("tailed.yaml", []byte(`version: 1
name: tailed
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: hull
    shape: body
    sections: [[-50,1,-1,1],[-30,8,-6,6],[20,8,-6,6],[50,2,-2,2]]
  - name: screw
    shape: duct
    at: [`+out+`,0,48]
    size: [1.5,1.2,2]
    count: 7
    mirror: true
`))
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// TestAFloatingScrewIsFound
//
//	tests: AssessVehicle
//	behaviour: a screw sunk in the tail is held, and one off it floats
//	ft:id=manufacture.vehicle_showing.a_floating_screw_is_found
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFloatingScrewIsFound(t *testing.T) {
	held := named(t, tailed(t, "2.6"), massess.CodePartFloating)
	if len(held) != 0 {
		t.Errorf("a screw sunk in the tail floats: %v", held)
	}
	loose := named(t, tailed(t, "6"), massess.CodePartFloating)
	if !slices.Contains(loose, "screw") {
		t.Errorf("a screw metres off the tail is held: %v", loose)
	}
}

// TestASailOnBackwardsReadsSo
//
//	tests: VehicleStations
//	behaviour: a sail that slopes in front reads as steeper at the back,
//	whether it is a foil or a body
//	ft:id=manufacture.vehicle_showing.a_sail_on_backwards_reads_so
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASailOnBackwardsReadsSo(t *testing.T) {
	foil := strings.NewReplacer("[2,0,-19.5,18,2.5]", "[2,0,-12.5,18,2.5]",
		"[4.5,0,-19,10,1.6]", "[4.5,0,-5,10,1.6]").Replace(
		massess.FactsExample)
	row, err := ReadVehicleProfile("example.yaml", []byte(foil))
	if err != nil {
		t.Fatal(err)
	}
	if got := station(t, row, "hull/sail").Foil.Steeper; got != "back" {
		t.Errorf("the foil is steeper at the %s", got)
	}
	for want, sections := range map[string]string{
		"front": "[[-20,.5,4,6.5],[-18,2,4,10],[-10,2,4,10],[5,.5,4,6.5]]",
		"back":  "[[-20,.5,4,6.5],[-5,2,4,10],[3,2,4,10],[5,.5,4,6.5]]",
	} {
		row, err := ReadVehicleProfile("sailed.yaml", []byte(`version: 1
name: sailed
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: hull
    shape: body
    sections: [[-50,1,-1,1],[-40,6,-6,6],[40,6,-6,6],[50,1,-1,1]]
  - name: sail
    shape: body
    sections: `+sections+"\n"))
		if err != nil {
			t.Fatal(err)
		}
		if rise := station(t, row, "sail").Rise; rise == nil ||
			rise.Steeper != want {
			t.Errorf("the body is %+v, want steeper at the %s", rise, want)
		}
	}
}
