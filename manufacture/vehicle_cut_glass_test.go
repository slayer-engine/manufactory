// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// tumbler is a small cut glass with a drink in it.
func tumbler() vehicleCut {
	return vehicleCut{Count: 20, Star: .004,
		Outside: [][2]float64{{.036, 0}, {.0395, .003}, {.0407, .010}, {.0425, .092}},
		Inside:  [][2]float64{{.040, .0925}, {.0383, .060}, {.0355, .024}, {.022, .015}, {0, .015}},
		Bands:   []vehicleCutBand{{From: .006, To: .054, Rows: 3, Deep: .0024}},
		Pour:    &vehiclePour{To: .034, Takes: [3]float64{2, 9.5, 38}}}
}

// unpairedEdges is how many edges of a skin do not have one face on each side.
func unpairedEdges(skin surface) (count int) {
	type edge [2]maths.Vec
	key := func(v maths.Vec) maths.Vec {
		round := func(x float64) float64 { return math.Round(x*1e7) / 1e7 }
		return maths.V(round(v.X), round(v.Y), round(v.Z))
	}
	seen := map[edge]int{}
	for _, one := range skin {
		for k := range one {
			a, b := key(one[k]), key(one[(k+1)%3])
			seen[edge{a, b}]++
			seen[edge{b, a}]--
		}
	}
	for _, left := range seen {
		if left != 0 {
			count++
		}
	}
	return count
}

// TestCutGlassIsClosedAndItsDrinkRunsIntoItsWall
//
//	tests: vehicleCut.ground, vehicleCut.drink
//	behaviour: a tumbler and its drink are closed skins, so that a tracer knows
//	inside from out. The glass is of the weight a cut tumbler is, and the drink
//	is a little more than the hollow holds, for it runs into the wall
//	ft:id=manufacture.vehicle_cut_glass.closed
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestCutGlassIsClosedAndItsDrinkRunsIntoItsWall(t *testing.T) {
	const crystal = 3100.0 // kilogrammes to a cubic metre, about
	cut := tumbler()
	glass, drink := cut.ground().form().surface, cut.drink().form().surface
	for name, skin := range map[string]surface{"glass": glass, "drink": drink} {
		if open := unpairedEdges(skin); open != 0 {
			t.Errorf("the %s has %d open edges", name, open)
		}
	}
	if weight := geometry.Volume(glass) * crystal; weight < .15 || weight > .60 {
		t.Errorf("it weighs %.3f kg", weight)
	}
	dry := cut
	dry.Inside = append([][2]float64(nil), cut.Inside...)
	for i := range dry.Inside {
		if dry.Inside[i][0] > 0 {
			dry.Inside[i][0] -= cutOver
		}
	}
	if wet, held := geometry.Volume(drink), geometry.Volume(dry.drink().form().surface); wet <= held {
		t.Errorf("the drink is %.3g and the hollow %.3g", wet, held)
	}
}

// TestACutDiamondIsFourFlats
//
//	tests: vehicleCut.ground
//	behaviour: in a cut band every face has one way out for all its corners, and
//	there are many of them. Anti-test: the round part above it does not
//	ft:id=manufacture.vehicle_cut_glass.facets
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACutDiamondIsFourFlats(t *testing.T) {
	made := tumbler().ground().form()
	cut, bent := 0, 0
	for i, one := range made.surface {
		n := made.corners[i]
		flat := n[0].Near(n[1], 1e-9) && n[1].Near(n[2], 1e-9)
		y := (one[0].Y + one[1].Y + one[2].Y) / 3
		out := math.Hypot(one[0].X, one[0].Z)
		switch {
		case y > .008 && y < .045 && out > .037 && n[0].Dot(maths.V(one[0].X, 0, one[0].Z)) > 0:
			cut++
			if !flat {
				t.Fatalf("a facet at %.3f up is not flat", y)
			}
		case y > .062 && y < .090 && !flat:
			bent++
		}
	}
	if cut < 200 {
		t.Errorf("only %d facets", cut)
	}
	if bent == 0 {
		t.Error("the part that is not cut is not round")
	}
}

// TestIceIsHeapedInItsBucket
//
//	tests: vehicleIce.heap, vehicleIce.cube, vehicleIce.crack
//	behaviour: every cube lies within the bucket and none is in another's middle,
//	a cube and its crack are closed, and the crack is wholly inside. Anti-test: a
//	cube that has melted holds less than one that has not
//	ft:id=manufacture.vehicle_cut_glass.ice
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestIceIsHeapedInItsBucket(t *testing.T) {
	ice := vehicleIce{Count: 18, Radius: .058, Edge: .027, Melt: .2, Cracks: 2}
	laid := ice.heap(5)
	if len(laid) != ice.Count {
		t.Fatalf("%d cubes of %d", len(laid), ice.Count)
	}
	for i, one := range laid {
		if far := math.Hypot(one.Origin.X, one.Origin.Z); far > ice.Radius-ice.Edge/2+1e-9 {
			t.Errorf("cube %d is %.3f out", i, far)
		}
		for _, other := range laid[:i] {
			if one.Origin.Sub(other.Origin).Len() < .8*ice.Edge {
				t.Errorf("cube %d is in another", i)
			}
		}
	}
	cube, crack := ice.cube(3).form().surface, ice.crack(3).form().surface
	if unpairedEdges(cube) != 0 || unpairedEdges(crack) != 0 {
		t.Error("a cube or a crack is open")
	}
	for _, one := range crack {
		if one[0].Len() > .5*ice.Edge {
			t.Errorf("a crack comes out of its cube, %.4f from the middle", one[0].Len())
		}
	}
	whole := geometry.Volume(cube)
	ice.Melt = 1
	if left := geometry.Volume(ice.cube(3).form().surface); left >= whole {
		t.Errorf("melted, it holds %.3g, and before that %.3g", left, whole)
	}
}

// TestWhatTheGlassGuideShowsIsBuilt
//
//	tests: assess.CutGlassExample, vehiclePartSpec.checkCut, vehiclePartSpec.checkIce
//	behaviour: the lines an author is given are made as they stand. Anti-test: a
//	drink over the lip, and a band that starts under the last, are refused
//	ft:id=manufacture.vehicle_cut_glass.guide_builds
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatTheGlassGuideShowsIsBuilt(t *testing.T) {
	if err := exampleMade(t, massess.CutGlassExample); err != nil {
		t.Error(err)
	}
	for _, change := range [][2]string{{"pour: {to: 0.034", "pour: {to: 0.099"},
		{"from: 0.060", "from: 0.030"}, {"melt: 0.3", "melt: 3"}} {
		if err := exampleMade(t, massess.CutGlassExample, change[0], change[1]); err == nil {
			t.Errorf("%q was built", change[1])
		}
	}
}

// TestTheBackPairHaveRoomForTheirLegs
//
//	tests: VehicleNamed, vehicleProfileOf, vehiclePart.localBounds
//	behaviour: from the front of a back seat to whatever of the chair before it is
//	nearest is over 0.6 metres, where the knee of a sitter 1.93 tall comes 0.1
//	past the seat; and over 0.9 of roof is over the seat. Anti-test: the two rows
//	are not so far apart that the back pair are in the bulkhead
//	ft:id=manufacture.vehicle_cut_glass.leg_room
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheBackPairHaveRoomForTheirLegs(t *testing.T) {
	row, err := VehicleNamed("architeuthis-ornithopter")
	if err != nil {
		t.Fatal(err)
	}
	made, err := vehicleProfileOf(row)
	if err != nil {
		t.Fatal(err)
	}
	before, seat, wall, back := math.Inf(-1), maths.Box{}, 0.0, math.Inf(-1)
	for _, item := range made.parts {
		// the rest are not measured, and some have no bounds of their own
		if !strings.Contains(item.spec.Name, "chair/") && item.spec.Name != "cabin/bulkhead" {
			continue
		}
		own, err := item.localBounds()
		if err != nil {
			t.Fatal(err)
		}
		box := transformed(own, item.frame)
		switch name := item.spec.Name; {
		case name == "chair/pan", name == "chair/shell", name == "chair/pad":
			before = max(before, box.Max.Z)
		case name == "armchair/seat":
			seat = box
		case name == "cabin/bulkhead":
			wall = box.Min.Z
		case strings.HasPrefix(name, "armchair/") && name != "armchair/leaf-pad":
			back = max(back, box.Max.Z)
		}
	}
	if room := seat.Min.Z - before; room < .6 {
		t.Errorf("there is %.2f before the seat", room)
	}
	if back > wall {
		t.Errorf("a chair goes %.3f into the bulkhead", back-wall)
	}
}
