// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/mesh"
)

// smallHull is a boat ten metres long and three in the beam, with other
// keys put on its hull and other parts after it.
func smallHull(t *testing.T, hull, parts string) (vehicleProfile, error) {
	t.Helper()
	row, err := ReadVehicleProfile("hull.yaml", []byte(`version: 1
name: hull
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: hull
    shape: body
    rails:
      - {name: middle, points: [[-5,0,1.0],[0,0,0.9],[5,0,1.0]]}
      - {name: edge, edge: true, points: [[-5,0.1,1.0],[0,1.5,0.9],[5,0.6,1.0]]}
      - {name: side, points: [[-5,0.08,0.8],[0,1.5,0.2],[5,0.5,0.8]]}
      - {name: keel, points: [[-5,0,0.7],[0,0,-0.8],[5,0,0.7]]}
`+hull+parts))
	if err != nil {
		return vehicleProfile{}, err
	}
	return vehicleProfileOf(row)
}

// TestACoatIsCutOnItsLine
//
//	tests: vehiclePart.coated, bentSkin.parted
//	behaviour: the skin over the line is paint, the skin under it is the
//	coat, neither crosses, and together they are the whole skin
//	ft:id=manufacture.vehicle_yacht.a_coat_is_cut_on_its_line
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACoatIsCutOnItsLine(t *testing.T) {
	made, err := smallHull(t,
		"    coats: [{below: [[0,0.25]], colour: [0.4,0.1,0.1]}]\n", "")
	if err != nil {
		t.Fatal(err)
	}
	pieces, err := made.drawn(made.parts[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(pieces) != 2 {
		t.Fatalf("%d pieces, want the paint and the coat", len(pieces))
	}
	area := func(shape *mesh.Mesh) float64 {
		sum := 0.0
		for i := range shape.Faces() {
			p, q, r := shape.Corners(i)
			sum += q.Sub(p).Cross(r.Sub(p)).Len() / 2
		}
		return sum
	}
	paint, coat := pieces[0].Shape.(*mesh.Mesh), pieces[1].Shape.(*mesh.Mesh)
	if low := paint.Bounds().Min.Y; math.Abs(low-.25) > 1e-6 {
		t.Errorf("the paint comes down to %g, want .25", low)
	}
	if high := coat.Bounds().Max.Y; math.Abs(high-.25) > 1e-6 {
		t.Errorf("the coat goes up to %g, want .25", high)
	}
	bare, err := smallHull(t, "", "")
	if err != nil {
		t.Fatal(err)
	}
	whole, err := bare.drawn(bare.parts[0])
	if err != nil {
		t.Fatal(err)
	}
	want := area(whole[0].Shape.(*mesh.Mesh))
	if got := area(paint) + area(coat); math.Abs(got-want) > 1e-4*want {
		t.Errorf("%.4f square metres in two, and %.4f whole", got, want)
	}
}

// laidOn is a deck on the small hull, with more keys.
const laidOn = `
  - name: deck
    shape: laid-deck
    laid: {part: hull, rail: edge, ends: [-4.9,4.9], plank: 0.06, seam: 0.005, covering: 0.12, king: 0.15, camber: 0.05, lift: 0.01, wood: [0.4,0.3,0.2], trim: [0.2,0.1,0.05]`

// TestADeckLiesOnItsHull
//
//	tests: vehicleProfile.addLaid, laidPlan.draw
//	behaviour: every plank is within the hull's edge and over its rail, the
//	caulking is under the wood, and nothing is laid in the well
//	ft:id=manufacture.vehicle_yacht.a_deck_lies_on_its_hull
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADeckLiesOnItsHull(t *testing.T) {
	made, err := smallHull(t, "", laidOn+", wells: [[1,2,0.4]]}\n")
	if err != nil {
		t.Fatal(err)
	}
	deck := made.parts[1].deck
	pieces, err := made.drawn(made.parts[1])
	if err != nil {
		t.Fatal(err)
	}
	if want := laidTones + 2; len(pieces) != want {
		t.Fatalf("%d pieces, want %d", len(pieces), want)
	}
	for _, piece := range pieces {
		shape := piece.Shape.(*mesh.Mesh)
		tar := strings.HasPrefix(piece.Material.Name, "deck caulking")
		for i := range shape.Faces() {
			p, q, r := shape.Corners(i)
			at := p.Add(q).Add(r).Scale(1.0 / 3)
			if math.Abs(at.X) > deck.out(at.Z)+.002 {
				t.Fatalf("%s: over the side at %v", piece.Material.Name, at)
			}
			if at.Z > 1.001 && at.Z < 1.999 && math.Abs(at.X) < .399 {
				t.Fatalf("%s: in the well at %v", piece.Material.Name, at)
			}
			off := at.Y - deck.at(at.X, at.Z, 0).Y
			if tar && off > -laidDeep/2 {
				t.Fatalf("the caulking is %.4f m off the wood at %v", off, at)
			}
		}
	}
}

// TestTheYachtGuidesExampleStandsUp
//
//	tests: assess.YachtExample, ReadVehicleProfile, ExtentOf
//	behaviour: what the guide teaches builds, heeled and upright, and assess
//	finds nothing buried, floating or humped in it
//	ft:id=manufacture.vehicle_yacht.the_guides_example_stands_up
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheYachtGuidesExampleStandsUp(t *testing.T) {
	row, err := ReadVehicleProfile("example.yaml", []byte(massess.YachtExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found(t, row, massess.CodePartBuried,
		massess.CodePartFloating, massess.CodeHump) {
		t.Error(one.Message)
	}
	upright := strings.Replace(massess.YachtExample, "turns: {ship: 12}",
		"turns: {ship: 0}", 1)
	stood, err := ReadVehicleProfile("example.yaml", []byte(upright))
	if err != nil {
		t.Fatal(err)
	}
	heeled, err := ExtentOf(row, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	level, err := ExtentOf(stood, Sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if heeled.Min.X >= level.Min.X || level.Min.X != -level.Max.X {
		t.Errorf("heeled %v, upright %v", heeled, level)
	}
}

// TestADeckWithNoHullIsRefused
//
//	tests: vehicleProfile.addLaid, laidPlan.check
//	behaviour: a deck on a rail or a part there is not, past its hull's end,
//	or too narrow for a plank is refused, and says why
//	anti-test of: TestADeckLiesOnItsHull
//	ft:id=manufacture.vehicle_yacht.a_deck_with_no_hull_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADeckWithNoHullIsRefused(t *testing.T) {
	for want, change := range map[string][2]string{
		"one of its rails but": {"rail: edge", "rail: gunwale"},
		"above this part":      {"part: hull", "part: boat"},
		"ends are on its hull": {"ends: [-4.9,", "ends: [-9,"},
		"no room for its":      {"covering: 0.12", "covering: 1.45"},
	} {
		_, err := smallHull(t, "",
			strings.Replace(laidOn, change[0], change[1], 1)+"}\n")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal saying %q, got %v", want, err)
		}
	}
}
