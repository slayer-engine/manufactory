// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The fin of the ship, and the room under it, in the ship's metres.
const (
	finName  = "sail/limousine-fin"
	hullLow  = 5.44  // inside the hull's plate
	hullHigh = 5.50  // its outside
	finTop   = 10.0  // under the top of the fin
	roomFore = -19.0 // the opening over the library
	roomAft  = -13.4
)

// finCorners are the corners of a ship's fin, where it stands.
func finCorners(t *testing.T, ship string, letIn bool) []maths.Vec {
	t.Helper()
	profile := roomProfile(t, ship)
	fin := roomParts(profile, finName)[0]
	if !letIn {
		fin.spec.LetIn = nil
	}
	b := &showcaseBuild{gadgetAssembly: gadgetAssembly{instrumentAssembly{
		object: good{dressed: vehicleFinishes(profile.paint, profile.trim)}}}}
	fin.draw(b)
	if b.trouble != nil {
		t.Fatal(b.trouble)
	}
	var all []maths.Vec
	for _, piece := range b.object.parts {
		for _, one := range piece.skin() {
			for _, at := range one {
				all = append(all, fin.frame.Out(at))
			}
		}
	}
	return all
}

// TestTheFinIsOpenOverTheLibrary
//
//	tests: vehicleLetIn.outside, vehiclePart.cutOpen
//	behaviour: on both hulls nothing of the fin is inside the hull, it is cut in
//	the thickness of the plate all along the library, so that there is no gap, and
//	its top is where it was
//	ft:id=manufacture.vehicle_let_in.open_over_the_library
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheFinIsOpenOverTheLibrary(t *testing.T) {
	for _, ship := range []string{"architeuthis-outer-hull",
		"architeuthis-inner-hull"} {
		low, top := math.Inf(1), math.Inf(-1)
		fore, aft := math.Inf(1), math.Inf(-1)
		for _, at := range finCorners(t, ship, true) {
			out := math.Hypot(at.X, at.Y)
			low, top = min(low, out), max(top, at.Y)
			if out < hullHigh {
				fore, aft = min(fore, at.Z), max(aft, at.Z)
			}
		}
		t.Logf("%s: %.3f m from the axis at the least, cut from z %.2f to %.2f",
			ship, low, fore, aft)
		if low < hullLow || low > hullHigh || top < finTop || fore > roomFore ||
			aft < roomAft {
			t.Errorf("%s's fin comes to %.3f m of the axis, from z %.2f to "+
				"%.2f, and up to %.2f", ship, low, fore, aft, top)
		}
	}
}

// TestAFinThatIsNotLetInHangsInTheRoom
//
//	tests: vehicleLetIn.outside, vehicleLetIn.check
//	behaviour: with the key left out the same fin has its flat foot in the room,
//	over a metre inside the hull; and a hull of no radius is refused
//	anti-test of: TestTheFinIsOpenOverTheLibrary
//	ft:id=manufacture.vehicle_let_in.not_let_in
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFinThatIsNotLetInHangsInTheRoom(t *testing.T) {
	low := math.Inf(1)
	for _, at := range finCorners(t, "architeuthis-outer-hull", false) {
		low = min(low, math.Hypot(at.X, at.Y))
	}
	if low > hullLow-1 {
		t.Errorf("it comes only to %.3f m of the axis", low)
	}
	if (&vehicleLetIn{}).check() == nil {
		t.Error("a hull of no radius is let through")
	}
}

// overThePlace is how many faces of a skin lie over or under a place, x and z.
// One that stands upright covers nothing.
func overThePlace(made bentSkin, x, z float64) int {
	over := 0
	for _, one := range made.surface {
		if math.Abs(one[1].Sub(one[0]).Cross(one[2].Sub(one[0])).Y) < 1e-9 {
			continue
		}
		sides := 0
		for i, a := range one {
			b := one[(i+1)%len(one)]
			if (b.X-a.X)*(z-a.Z)-(b.Z-a.Z)*(x-a.X) > 0 {
				sides++
			}
		}
		if sides == 0 || sides == len(one) {
			over++
		}
	}
	return over
}

// TestAWayGoesStraightDownThroughAPart
//
//	tests: vehicleLetIn.besideWay, vehicleLetIn.outside, vehicleLetIn.check
//	behaviour: a flat top with a way in it is open all over the square and whole
//	just outside it, whether the square lies in one face or over two, and has lost
//	the square's area and no more; with no way it is whole; a way of no width is
//	refused
//	ft:id=manufacture.vehicle_let_in.way_goes_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAWayGoesStraightDownThroughAPart(t *testing.T) {
	// a square top, 4 m a side, ten metres up, in two faces
	a, b := maths.V(-2, 10, -2), maths.V(2, 10, -2)
	c, d := maths.V(2, 10, 2), maths.V(-2, 10, 2)
	top := bentSkin{surface: []face{{a, c, b}, {a, d, c}}}
	for range top.surface {
		top.corners = append(top.corners,
			[3]maths.Vec{maths.YAxis, maths.YAxis, maths.YAxis})
	}
	area := func(made bentSkin) (all float64) {
		for _, one := range made.surface {
			all += one[1].Sub(one[0]).Cross(one[2].Sub(one[0])).Len() / 2
		}
		return all
	}
	hull := vehicleLetIn{Radius: 5}
	if whole := area(hull.outside(top, maths.Local())); math.Abs(whole-16) > 1e-9 {
		t.Errorf("with no way it is %.6f square metres, not 16", whole)
	}
	const half = .3
	for _, at := range [][2]float64{{1, -1}, {0, 0}, {.1, -.2}} {
		hull.Way = &[3]float64{at[0], at[1], half}
		if err := hull.check(); err != nil {
			t.Fatal(err)
		}
		made := hull.outside(top, maths.Local())
		if left := area(made); math.Abs(left-(16-4*half*half)) > 1e-9 {
			t.Errorf("at %v there are %.6f square metres left", at, left)
		}
		for _, off := range []float64{-.99, .013, .98} {
			if overThePlace(made, at[0]+off*half, at[1]-.97*off*half) != 0 {
				t.Errorf("the way at %v is not open %.2f across", at, off)
			}
		}
		if overThePlace(made, at[0]+1.01*half, at[1]+.017) != 1 {
			t.Errorf("beside the way at %v the top is gone", at)
		}
	}
	if (&vehicleLetIn{Radius: 5, Way: &[3]float64{1, 1, 0}}).check() == nil {
		t.Error("a way of no width is let through")
	}
}
