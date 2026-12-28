// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// box is a cube's net and where its corners stand.
func box() (Net, []maths.Vec) {
	net := Net{Count: 8, Faces: [][]int{{0, 3, 2, 1}, {4, 5, 6, 7},
		{0, 1, 5, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}, {3, 0, 4, 7}}}
	return net, []maths.Vec{maths.V(-1, -1, -1), maths.V(1, -1, -1),
		maths.V(1, 1, -1), maths.V(-1, 1, -1), maths.V(-1, -1, 1),
		maths.V(1, -1, 1), maths.V(1, 1, 1), maths.V(-1, 1, 1)}
}

// TestADividedNetIsClosed
//
//	tests: Net.Divide, Skin.Triangles
//	behaviour: every edge of the finished skin has two faces, wound opposite
//	  ways, and what they enclose is more than nothing
//	ft:id=manufacture.geometry.cage.a_divided_net_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADividedNetIsClosed(t *testing.T) {
	net, at := box()
	skin, err := net.Divide(3)
	if err != nil {
		t.Fatal(err)
	}
	points := skin.Points(at)
	faces, _ := skin.Triangles()
	seen, volume := map[[2]int]int{}, 0.0
	for _, face := range faces {
		volume += points[face[0]].Dot(points[face[1]].Cross(points[face[2]]))
		for corner := range face {
			seen[[2]int{face[corner], face[(corner+1)%3]}]++
		}
	}
	for ends, times := range seen {
		if times != 1 || seen[[2]int{ends[1], ends[0]}] != 1 {
			t.Fatalf("edge %v is not between two faces", ends)
		}
	}
	if volume <= 0 {
		t.Errorf("the skin encloses %g", volume/6)
	}
}

// TestAnOpenNetIsRefused
//
//	tests: Net.Divide
//	behaviour: a net with a face missing, or with a point it has not got, is
//	  refused and not patched
//	anti-test of: TestADividedNetIsClosed
//	ft:id=manufacture.geometry.cage.an_open_net_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnOpenNetIsRefused(t *testing.T) {
	net, _ := box()
	open := Net{Count: net.Count, Faces: net.Faces[1:]}
	if _, err := open.Divide(1); err == nil {
		t.Error("a box without a side was taken")
	}
	if _, err := (Net{Count: 7, Faces: net.Faces}).Divide(1); err == nil {
		t.Error("a point that is not there was taken")
	}
}

// TestASkinGoesWhereItIsHeld
//
//	tests: NewFair, Fair.Solve, Net.Probe
//	behaviour: a skin held hard at some places passes through them, and what
//	  is moved the same everywhere keeps its shape
//	ft:id=manufacture.geometry.cage.a_skin_goes_where_it_is_held
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASkinGoesWhereItIsHeld(t *testing.T) {
	net, at := box()
	points := []int{0, 2, 5, 7}
	holds := make([]Hold, len(points))
	places := make([]maths.Vec, len(points))
	for i, point := range points {
		holds[i] = Hold{Point: point, Firm: 200}
		places[i] = maths.V(.1, .2, -.3)
	}
	fair, err := NewFair(net, at, holds)
	if err != nil {
		t.Fatal(err)
	}
	gone, err := fair.Solve(places)
	if err != nil {
		t.Fatal(err)
	}
	probe, err := net.Probe(points)
	if err != nil {
		t.Fatal(err)
	}
	for i, went := range probe.At(gone) {
		if went.Sub(places[i]).Len() > 1e-3 {
			t.Errorf("place %d went %v and not %v", i, went, places[i])
		}
	}
	for i, went := range gone {
		if went.Sub(gone[0]).Len() > 1e-3 {
			t.Errorf("point %d went %v, and the first %v", i, went, gone[0])
		}
	}
}

// TestAPlaceTooFewIsRefused
//
//	tests: Fair.Solve
//	behaviour: as many places are given as there are holds, or none is taken
//	anti-test of: TestASkinGoesWhereItIsHeld
//	ft:id=manufacture.geometry.cage.a_place_too_few_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPlaceTooFewIsRefused(t *testing.T) {
	net, at := box()
	fair, err := NewFair(net, at, []Hold{{0, 1}, {3, 1}, {6, 1}, {5, 1}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fair.Solve([]maths.Vec{{}, {}}); err == nil {
		t.Error("two places for four holds were taken")
	}
}

// TestASmoothFieldStaysAsItWas
//
//	tests: Skin.Points
//	behaviour: a value that is the same all over a net is the same all over
//	  the skin, so that a mean of the net's points is a mean
//	ft:id=manufacture.geometry.cage.a_smooth_field_stays_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASmoothFieldStaysAsItWas(t *testing.T) {
	net, at := box()
	skin, err := net.Divide(4)
	if err != nil {
		t.Fatal(err)
	}
	for i := range at {
		at[i] = maths.V(7, -2, .5)
	}
	const least = 1e-6 // the shares are kept in single precision
	for _, point := range skin.Points(at) {
		if point.Sub(at[0]).Len() > least*math.Abs(at[0].X) {
			t.Fatalf("%v became %v", at[0], point)
		}
	}
}
