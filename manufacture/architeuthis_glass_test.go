// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// The outside of the ship by the library, in the ship's own metres.
const (
	shipRound = 5.50  // her hull's
	sailFoot  = 4.25  // how high her sail's part is put
	glassAft  = -13.4 // where the library's glass stops
	awayFrom  = 1.0   // further than this from the glass nothing may change
)

// shipSail is her sail as a lining with no inset, which says how wide it is.
func shipSail(t *testing.T) vehicleLining {
	t.Helper()
	var sail vehicleLining
	for _, item := range roomParts(roomProfile(t, "architeuthis-outer-hull"),
		"sail/limousine-fin") {
		for _, row := range item.spec.Sections {
			sail.Sections = append(sail.Sections, [4]float64{sailFoot + row[0],
				row[2], row[3], row[4]})
		}
	}
	return sail
}

// showing is how far, at the worst, a hull's hole stands out past the sail over
// it, and its glass in under the sail. Under nought is clear.
func showing(sail vehicleLining, hull vehiclePartSpec) (hole, glass float64) {
	hole, glass = math.Inf(-1), math.Inf(-1)
	for _, pane := range hull.Panes {
		for z := pane.From; z <= pane.To; z += .05 {
			sin, cos := math.Sincos(pane.top(z) * maths.Degree)
			out := shipRound*cos - sail.half(shipRound*sin, z)
			if pane.Open {
				hole = max(hole, out)
			} else {
				glass = max(glass, -out)
			}
		}
	}
	return hole, glass
}

// TestTheHoleIsUnderTheSail
//
//	tests: vehicleGlazed.top, VehicleNamed, vehicleProfileOf
//	behaviour: on both hulls the opening over the library is inside the sail's
//	  own foot the whole way, and the glass stops before the sail begins
//	ft:id=manufacture.architeuthis_glass.the_hole_is_under_the_sail
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheHoleIsUnderTheSail(t *testing.T) {
	sail := shipSail(t)
	for _, name := range []string{"architeuthis-outer-hull",
		"architeuthis-inner-hull"} {
		hull := platedPart(t, name)
		// abaft amidships there is another, under the garage and not the sail
		hull.Panes = slices.DeleteFunc(slices.Clone(hull.Panes),
			func(pane vehicleGlazed) bool { return pane.From > 0 })
		if len(hull.Panes) != 2 {
			t.Fatalf("%s has %d panes over the library, want 2", name,
				len(hull.Panes))
		}
		hole, glass := showing(sail, hull)
		t.Logf("%s: the hole is %.3f m inside the sail, the glass %.3f outside",
			name, -hole, -glass)
		if hole > 0 || glass > 0 {
			t.Errorf("%s: the hole shows by %.3f m, the glass is under by %.3f",
				name, hole, glass)
		}
	}
}

// TestAHolePastTheSailIsSeen
//
//	tests: showing
//	behaviour: a hole four degrees wider each side comes out past the sail
//	anti-test of: TestTheHoleIsUnderTheSail
//	ft:id=manufacture.architeuthis_glass.a_hole_past_the_sail
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAHolePastTheSailIsSeen(t *testing.T) {
	hull := platedPart(t, "architeuthis-outer-hull")
	hull.Panes = append([]vehicleGlazed(nil), hull.Panes...)
	var wide [][2]float64
	for _, at := range hull.Panes[1].Crown {
		wide = append(wide, [2]float64{at[0], at[1] - 4})
	}
	hull.Panes[1].Crown = wide
	if hole, _ := showing(shipSail(t), hull); hole <= 0 {
		t.Errorf("a wider hole is still %.3f m inside", -hole)
	}
}

// libraryIn is where the library's nought is in the ship.
func libraryIn(t *testing.T) maths.Vec {
	t.Helper()
	rooms, err := architeuthis.Rooms()
	if err != nil {
		t.Fatal(err)
	}
	for _, room := range rooms {
		if room.Kind == "architeuthis-library" {
			return vehicleVec(room.At)
		}
	}
	t.Fatal("the ship has no library")
	return maths.Vec{}
}

// astern is how far, at the worst, a room's panes are from the ship's, in
// metres along her and degrees round her together.
func astern(room, ship []vehicleGlazed, along float64) float64 {
	if len(room) != len(ship) {
		return math.Inf(1)
	}
	worst := 0.0
	for i, one := range room {
		other := ship[i]
		worst = max(worst, math.Abs(one.From+along-other.From),
			math.Abs(one.To+along-other.To), math.Abs(one.Sill-other.Sill))
		for z := one.From; z <= one.To; z += .05 {
			worst = max(worst, math.Abs(one.top(z)-other.top(z+along)))
		}
	}
	return worst
}

// TestTheLibrarysGlassIsTheShips
//
//	tests: architeuthis.Rooms, VehicleNamed, vehicleLining.half
//	behaviour: the room's glass and its opening are where both hulls have them,
//	  and the walls that line the sail are the lining's inset in from its skin
//	ft:id=manufacture.architeuthis_glass.the_librarys_glass_is_the_ships
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheLibrarysGlassIsTheShips(t *testing.T) {
	room, at := platedPart(t, "architeuthis-library"), libraryIn(t)
	for _, name := range []string{"architeuthis-outer-hull",
		"architeuthis-inner-hull"} {
		var over []vehicleGlazed // the outer hull has a hole in the garage too
		for _, one := range platedPart(t, name).Panes {
			if one.From < glassAft {
				over = append(over, one)
			}
		}
		if far := astern(room.Panes, over, at.Z); far > 1e-6 {
			t.Errorf("the library's glass is out by %.3f on %s", far, name)
		}
	}
	sail := shipSail(t)
	parts := roomParts(roomProfile(t, "architeuthis-library"), "sail/")
	if len(parts) != 4 {
		t.Fatalf("the sail is lined with %d parts, want 4", len(parts))
	}
	for _, item := range parts {
		made := *item.spec.Lining
		for z := made.From; z <= made.To; z += .1 {
			for y := made.Foot; y <= made.Top; y += .1 {
				skin := sail.half(y+at.Y, z+at.Z)
				if off := skin - made.half(y, z) - made.Inset; math.Abs(off) > .01 {
					t.Fatalf("%s is out by %.3f m at %.1f, %.1f",
						item.spec.Name, off, y, z)
				}
			}
		}
	}
}

// TestGlassAHandAlongIsNoticed
//
//	tests: astern
//	behaviour: a room's pane a hand's breadth along from the ship's is found
//	anti-test of: TestTheLibrarysGlassIsTheShips
//	ft:id=manufacture.architeuthis_glass.glass_a_hand_along
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestGlassAHandAlongIsNoticed(t *testing.T) {
	room := []vehicleGlazed{{From: -2, To: 3, Sill: 35}}
	ship := []vehicleGlazed{{From: -18.7, To: -13.8, Sill: 35}}
	if far := astern(room, ship, -16.8); math.Abs(far-.1) > 1e-9 {
		t.Errorf("a pane a hand along is out by %g", far)
	}
	if !math.IsInf(astern(room, nil, 0), 1) {
		t.Error("a ship with no glass agrees with a room that has it")
	}
}

// cornersOf are the corners of the first pieces drawn, however they are kept.
func cornersOf(t *testing.T, b *showcaseBuild) [][]maths.Vec {
	t.Helper()
	if b.trouble != nil {
		t.Fatal(b.trouble)
	}
	var all [][]maths.Vec
	for _, piece := range b.object.native {
		switch made := piece.Shape.(type) {
		case *shape.Mesh:
			all = append(all, made.Vertices)
		case *mesh.Mesh:
			all = append(all, made.Points())
		}
	}
	return all
}

// platingOf are the corners of a hull's plate.
func platingOf(t *testing.T, hull vehiclePartSpec) []maths.Vec {
	t.Helper()
	b := &showcaseBuild{}
	b.platedHull(showcaseMetal, hull)
	return cornersOf(t, b)[0]
}

// TestThePlateAwayFromTheGlassIsAsItWas
//
//	tests: showcaseBuild.platedHull, vehicleGlazed.whole, vehicleGlazed.drawn
//	behaviour: a metre and more from the library's glass every corner of the
//	  hull's plate, with its dents and its scar, is where it is with no such glass
//	ft:id=manufacture.architeuthis_glass.the_plate_is_as_it_was
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestThePlateAwayFromTheGlassIsAsItWas(t *testing.T) {
	hull := platedPart(t, "architeuthis-outer-hull")
	now, sill := platingOf(t, hull), hull.Panes[0].Sill
	// the hole for the garage's stair is a place of its own
	hole := hull.Panes[len(hull.Panes)-1]
	hull.Panes = nil
	was := platingOf(t, hull)
	if len(was) != len(now) {
		t.Fatalf("the plate had %d corners and has %d", len(was), len(now))
	}
	from, to := -19.75-awayFrom, glassAft+awayFrom
	low := sill - awayFrom/shipRound/maths.Degree
	same, moved := 0, 0
	for i, at := range was {
		level := math.Atan2(at.Y, math.Abs(at.X)) / maths.Degree
		near := at.Z > from && at.Z < to && level > low ||
			at.Z > hole.From-awayFrom && at.Z < hole.To+awayFrom &&
				level > hole.top(hole.From)-awayFrom/shipRound/maths.Degree
		switch {
		case at == now[i]:
			same++
		case !near:
			t.Fatalf("plate at %v is now at %v", at, now[i])
		default:
			moved++
		}
	}
	t.Logf("%d corners as they were, %d by the glass moved", same, moved)
	if moved == 0 {
		t.Error("nothing by the glass moved, so nothing was looked at")
	}
}
