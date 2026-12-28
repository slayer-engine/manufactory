// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// cube is the closed skin of a box from one corner to another.
func cube(low, high maths.Vec) [][3]maths.Vec {
	at := func(i int) maths.Vec {
		p := low
		if i&1 != 0 {
			p.X = high.X
		}
		if i&2 != 0 {
			p.Y = high.Y
		}
		if i&4 != 0 {
			p.Z = high.Z
		}
		return p
	}
	var faces [][3]maths.Vec
	for _, q := range [6][4]int{{0, 4, 6, 2}, {1, 3, 7, 5}, {0, 1, 5, 4},
		{2, 6, 7, 3}, {0, 2, 3, 1}, {4, 5, 7, 6}} {
		faces = append(faces,
			[3]maths.Vec{at(q[0]), at(q[1]), at(q[2])},
			[3]maths.Vec{at(q[0]), at(q[2]), at(q[3])})
	}
	return faces
}

// block is a solid box about a middle, so wide, high and long.
func block(x, y, z, wide, high, long float64) assess.SolidPart {
	half := maths.V(wide/2, high/2, long/2)
	middle := maths.V(x, y, z)
	return assess.SolidPart{Faces: cube(middle.Sub(half), middle.Add(half))}
}

// hull is the body the small parts are put about: 4 by 4 by 20.
func hull() assess.SolidPart { return block(0, 0, 0, 4, 4, 20) }

// boxed is a part under a path, with the box of its faces.
func boxed(path string, part assess.SolidPart) sassess.PartRef {
	box := maths.NewBox(part.Faces[0][0], part.Faces[0][0])
	for _, face := range part.Faces {
		for _, p := range face {
			box = maths.NewBox(
				maths.V(math.Min(box.Min.X, p.X),
					math.Min(box.Min.Y, p.Y), math.Min(box.Min.Z, p.Z)),
				maths.V(math.Max(box.Max.X, p.X),
					math.Max(box.Max.Y, p.Y), math.Max(box.Max.Z, p.Z)))
		}
	}
	return sassess.PartRef{Path: path, Bounds: box, Value: part}
}

// model is a subject of parts, named p0, p1 and so on.
func model(test *testing.T, parts ...assess.SolidPart) sassess.Subject {
	test.Helper()
	var refs []sassess.PartRef
	for i, part := range parts {
		refs = append(refs, boxed(fmt.Sprintf("p%d", i), part))
	}
	subject, err := assess.SubjectFromParts("a thing", refs)
	if err != nil {
		test.Fatal(err)
	}
	return subject
}

// looked is what one check says of some parts.
func looked(test *testing.T, build func() (sassess.Criterion, error),
	parts ...assess.SolidPart) []sassess.Finding {
	test.Helper()
	criterion, err := build()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), model(test, parts...))
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// TestAPartInsideAnotherIsBuried
//
//	tests: BuriedCriterion
//	behaviour: a part inside the hull is named, with its hider and a move
//	ft:id=assess.showing.a_part_inside_another_is_buried
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartInsideAnotherIsBuried(test *testing.T) {
	found := only(test, assess.CodePartBuried, looked(test,
		assess.BuriedCriterion, hull(), block(0, -1, 0, 1, 1, 2)))
	if found.PartPath != "p1" || !strings.Contains(found.Hint, "p0 hides") ||
		!strings.Contains(found.Hint, "down (-y)") {
		test.Fatalf("%s: %s", found.PartPath, found.Hint)
	}
}

// TestAPartHalfOutIsSeen
//
//	tests: BuriedCriterion
//	behaviour: a part half out of the hull is not asked about
//	anti-test of: TestAPartInsideAnotherIsBuried
//	ft:id=assess.showing.a_part_half_out_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartHalfOutIsSeen(test *testing.T) {
	found := looked(test, assess.BuriedCriterion, hull(),
		block(0, -2, 0, 1, 1, 2))
	if len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestWhatIsMeantToBeInsideIsNotAskedAbout
//
//	tests: BuriedCriterion
//	behaviour: behind glass, a power unit, a tub and an opening all pass
//	anti-test of: TestAPartInsideAnotherIsBuried
//	ft:id=assess.showing.what_is_meant_to_be_inside_passes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestWhatIsMeantToBeInsideIsNotAskedAbout(test *testing.T) {
	inner := block(0, 1, 0, 1, 1, 2)
	glass := hull()
	glass.Glass = true
	meant, tub, open := inner, inner, hull()
	meant.Meant, tub.Cockpit = true, true
	open.Open = []maths.Box{maths.NewBox(maths.V(-2, 0, -2),
		maths.V(2, 6, 2))}
	for name, parts := range map[string][]assess.SolidPart{
		"in glass":        {glass, inner},
		"a power unit":    {hull(), meant},
		"a tub":           {hull(), tub},
		"a cockpit":       {open, inner},
		"under a canopy":  {hull(), inner, canopy()},
		"one solid alone": {hull()},
	} {
		if found := looked(test, assess.BuriedCriterion,
			parts...); len(found) != 0 {
			test.Errorf("%s: %+v", name, found)
		}
	}
}

// canopy is a pane of glass standing on the hull's deck and sunk into it.
func canopy() assess.SolidPart {
	made := block(0, 2, 0, 2, 2, 4)
	made.Glass = true
	return made
}

// ring is a duct along Z: a square tube one thick in a hollow of four,
// with its hollow filled.
func ring() assess.SolidPart {
	var made assess.SolidPart
	for _, wall := range [][4]float64{{0, 2.5, 6, 1}, {0, -2.5, 6, 1},
		{2.5, 0, 1, 4}, {-2.5, 0, 1, 4}} {
		made.Faces = append(made.Faces,
			block(wall[0], wall[1], 0, wall[2], wall[3], 8).Faces...)
	}
	made.Filled = block(0, 0, 0, 6, 6, 8).Faces
	return made
}

// TestARingCarriesWhatIsClearInItsHollow
//
//	tests: BuriedCriterion, FloatingCriterion
//	behaviour: a fan in a duct is neither buried nor floating
//	ft:id=assess.showing.a_ring_carries_its_fan
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestARingCarriesWhatIsClearInItsHollow(test *testing.T) {
	fan := block(0, 0, 0, 3, 1, 1)
	for _, build := range []func() (sassess.Criterion, error){
		assess.BuriedCriterion, assess.FloatingCriterion,
	} {
		if found := looked(test, build, ring(), fan); len(found) != 0 {
			test.Errorf("%+v", found)
		}
	}
}

// TestADiscOnADuctsAxisIsLookedAt
//
//	tests: BuriedCriterion
//	behaviour: a disc across a duct, its rim in the wall, is seen down it
//	ft:id=assess.showing.a_disc_on_a_ducts_axis_is_looked_at
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-fin-through-a-rings-wall
//	added: 2026-12-22
func TestADiscOnADuctsAxisIsLookedAt(test *testing.T) {
	if found := looked(test, assess.BuriedCriterion, ring(),
		block(0, 0, 0, 5, 5, .1)); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestCopiesAreToldOnce
//
//	tests: BuriedCriterion
//	behaviour: two parts of one name hidden by one part are one finding
//	ft:id=assess.showing.copies_are_told_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-part-inside-another
//	added: 2026-12-22
func TestCopiesAreToldOnce(test *testing.T) {
	subject, err := assess.SubjectFromParts("a thing", []sassess.PartRef{
		boxed("hull#0", hull()),
		boxed("rib#1", block(0, 0, -3, 1, 1, 1)),
		boxed("rib#2", block(0, 0, 3, 1, 1, 1)),
	})
	if err != nil {
		test.Fatal(err)
	}
	criterion, err := assess.BuriedCriterion()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	one := only(test, assess.CodePartBuried, found)
	if !strings.Contains(one.Message, "and 1 more of this name") {
		test.Fatal(one.Message)
	}
}

// TestATubHoldsItsSeat
//
//	tests: FloatingCriterion
//	behaviour: a part in an open tub's box stands on mounts not drawn; the
//	same part in a ring that is no tub floats
//	ft:id=assess.showing.a_tub_holds_its_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestATubHoldsItsSeat(test *testing.T) {
	tub, seat := ring(), block(0, 0, 0, 1, 1, 1)
	tub.Filled = nil
	tub.Cockpit = true
	if found := looked(test, assess.FloatingCriterion, tub,
		seat); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
	walls := block(-2.5, 0, 0, 1, 4, 8)
	walls.Faces = append(walls.Faces, block(2.5, 0, 0, 1, 4, 8).Faces...)
	walls.Faces = append(walls.Faces, block(0, -2.5, 0, 6, 1, 8).Faces...)
	only(test, assess.CodePartFloating, looked(test,
		assess.FloatingCriterion, walls, seat))
}

// pedalled is a hull with an open tub let into it, and a small thing on the
// centreline so high.
func pedalled(high float64) []assess.SolidPart {
	tub := block(-1.05, 0, 0, .1, 2, 8)
	tub.Faces = append(tub.Faces, block(1.05, 0, 0, .1, 2, 8).Faces...)
	tub.Faces = append(tub.Faces, block(0, -.95, 0, 2, .1, 8).Faces...)
	tub.Cockpit = true
	return []assess.SolidPart{hull(), tub, block(0, high, -3.5, .2, .2, .2)}
}

// TestAPedalInATubIsSeen
//
//	tests: BuriedCriterion
//	behaviour: a pedal far forward in an open tub, under the skin of the
//	scuttle, is seen through the tub's mouth and is not called buried
//	ft:id=assess.showing.a_pedal_in_a_tub_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPedalInATubIsSeen(test *testing.T) {
	if found := looked(test, assess.BuriedCriterion,
		pedalled(-.7)...); len(found) != 0 {
		test.Fatalf("%+v", found)
	}
}

// TestAPedalUnderATubIsBuried
//
//	tests: BuriedCriterion
//	behaviour: the same pedal under the tub's floor is in the hull and out
//	of sight
//	anti-test of: TestAPedalInATubIsSeen
//	ft:id=assess.showing.a_pedal_under_a_tub_is_buried
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPedalUnderATubIsBuried(test *testing.T) {
	only(test, assess.CodePartBuried, looked(test, assess.BuriedCriterion,
		pedalled(-1.5)...))
}

// TestAFinThroughARingsWallIsBuried
//
//	tests: BuriedCriterion
//	behaviour: a part that starts in a duct's wall and ends in its hollow
//	is out of sight
//	anti-test of: TestARingCarriesWhatIsClearInItsHollow
//	ft:id=assess.showing.a_fin_through_a_rings_wall_is_buried
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFinThroughARingsWallIsBuried(test *testing.T) {
	only(test, assess.CodePartBuried, looked(test, assess.BuriedCriterion,
		ring(), block(0, -1.8, 0, .2, 2, 3)))
}

// TestAPartStandingOffFloats
//
//	tests: FloatingCriterion
//	behaviour: a part a metre off the hull is found, with the gap and hull
//	ft:id=assess.showing.a_part_standing_off_floats
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartStandingOffFloats(test *testing.T) {
	found := only(test, assess.CodePartFloating, looked(test,
		assess.FloatingCriterion, hull(), block(3.5, 0, 0, 1, 1, 1)))
	if math.Abs(found.Measurement.Measured-1) > 1e-6 ||
		!strings.Contains(found.Message, "1.00 m from p0") {
		test.Fatalf("%v: %s", found.Measurement.Measured, found.Message)
	}
}

// TestWhatTouchesOrIsHeldDoesNotFloat
//
//	tests: FloatingCriterion
//	behaviour: within the limit, sunk in, crossing and enclosed all pass
//	anti-test of: TestAPartStandingOffFloats
//	ft:id=assess.showing.what_touches_does_not_float
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestWhatTouchesOrIsHeldDoesNotFloat(test *testing.T) {
	for name, one := range map[string]assess.SolidPart{
		"within a share": block(2.504, 0, 0, 1, 1, 1),
		"sunk in":        block(2.3, 0, 0, 1, 1, 1),
		"crossing":       block(0, 0, 0, 8, .2, .2),
		"enclosed":       block(0, 0, 0, 1, 1, 1),
	} {
		if found := looked(test, assess.FloatingCriterion, hull(),
			one); len(found) != 0 {
			test.Errorf("%s: %+v", name, found)
		}
	}
}

// TestAGroupAdriftIsOneFinding
//
//	tests: FloatingCriterion
//	behaviour: two parts that touch each other and nothing else are one
//	finding
//	ft:id=assess.showing.a_group_adrift_is_one_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a-part-standing-off-floats
//	added: 2026-12-22
func TestAGroupAdriftIsOneFinding(test *testing.T) {
	found := only(test, assess.CodePartFloating, looked(test,
		assess.FloatingCriterion, hull(), block(4, 0, 0, 1, 1, 1),
		block(5, 0, 0, 1, 1, 1)))
	if !strings.Contains(found.Message, "and 1 touching it") {
		test.Fatal(found.Message)
	}
}

// fin is a foil standing up from y 2, its edges as given at root and tip.
func fin(rootFront, rootBack, tipFront, tipBack float64) assess.SolidPart {
	made := block(0, 4, (rootFront+rootBack)/2, .5, 4, rootBack-rootFront)
	made.Foil = &assess.FoilEdges{
		Root: [2]maths.Vec{maths.V(0, 2, rootFront), maths.V(0, 2, rootBack)},
		Tip:  [2]maths.Vec{maths.V(0, 6, tipFront), maths.V(0, 6, tipBack)},
	}
	return made
}

// TestTheTableSaysWhereEachPartIs
//
//	tests: Stations, StationTable.String
//	behaviour: lengths, shares, height over the body and both sweeps
//	ft:id=assess.stations.the_table_says_where_each_part_is
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheTableSaysWhereEachPartIs(test *testing.T) {
	table := assess.Stations(model(test, hull(), fin(-6, 0, -5, -3)))
	if table.Length != 20 || table.Width != 4 || table.Height != 8 ||
		len(table.Rows) != 2 {
		test.Fatalf("%s", table)
	}
	row := table.Rows[1]
	if math.Abs(row.From-.2) > 1e-9 || math.Abs(row.To-.5) > 1e-9 ||
		row.Above != 1 || row.On != 1.5 {
		test.Fatalf("%+v", row)
	}
	// front: 1 aft in 4 up is 14 degrees; back: 3 forward in 4 up is -37
	if foil := row.Foil; math.Round(foil.Front) != 14 ||
		math.Round(foil.Back) != -37 || foil.Taper != 1.0/3 ||
		foil.Steeper != "front" {
		test.Fatalf("%+v", foil)
	}
	for _, want := range []string{"length 20.00 m", "body is p0",
		"p1 x1: from 0.20 to 0.50, above 1.00, on 1.50", "steeper front"} {
		if !strings.Contains(table.String(), want) {
			test.Errorf("no %q in\n%s", want, table)
		}
	}
}

// TestAFinOnBackwardsSaysSo
//
//	tests: Stations
//	behaviour: the same fin turned round has its back edge the steeper
//	anti-test of: TestTheTableSaysWhereEachPartIs
//	ft:id=assess.stations.a_fin_on_backwards_says_so
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFinOnBackwardsSaysSo(test *testing.T) {
	table := assess.Stations(model(test, hull(), fin(-6, 0, -3, -1)))
	if foil := table.Rows[1].Foil; foil.Steeper != "back" {
		test.Fatalf("%+v", foil)
	}
}

// TestTheHintOfAFloatingPartCuresIt
//
//	tests: assess.FloatingCriterion
//	behaviour: two parts that float beside each other are each sent to the
//	body and not to one another, and once each is moved as far as it is
//	told, neither floats
//	anti-test of: TestAPartStandingOffFloats
//	ft:id=assess.showing.the_hint_of_a_floating_part_cures_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheHintOfAFloatingPartCuresIt(test *testing.T) {
	const near = .3 // from one lamp to the other, less than to the hull
	pair := func(drop [2]float64) []assess.SolidPart {
		return []assess.SolidPart{hull(),
			block(-.5-near/2, 3.5-drop[0], 0, 1, 1, 1),
			block(.5+near/2, 3.5-drop[1], 0, 1, 1, 1)}
	}
	found := looked(test, assess.FloatingCriterion, pair([2]float64{})...)
	if len(found) != 2 {
		test.Fatalf("%d findings, want one a lamp", len(found))
	}
	var drop [2]float64
	for i, one := range found {
		if one.Measurement.Measured < 2*near {
			test.Errorf("%s: it was sent to its neighbour", one.Hint)
		}
		drop[i] = one.Measurement.Measured
	}
	if left := looked(test, assess.FloatingCriterion, pair(drop)...); len(left) != 0 {
		test.Errorf("moved as told, still: %s", left[0].Message)
	}
}

// warpCar is a Warp body with a pipe standing so far off its tail.
func warpCar(test *testing.T, off float64) *warp.SolidGroup {
	test.Helper()
	bar := func(from, to maths.Vec, wide float64) warp.Solid {
		made, err := warp.NewTube(warp.TubeSpec{Start: from, End: to,
			Up: maths.Up, StartRadius: wide, EndRadius: wide, Ends: warp.ClosedEnds})
		if err != nil {
			test.Fatal(err)
		}
		return made
	}
	mate, err := warp.IdentityMate("root")
	if err != nil {
		test.Fatal(err)
	}
	car, err := warp.NewSolidGroup(warp.SolidGroupSpec{Name: "car",
		Parts: []warp.PartSpec{
			{Name: "body", Mate: mate, Solid: bar(maths.V(0, 0, -2),
				maths.V(0, 0, 2), .5)},
			{Name: "exhaust", Mate: mate, Solid: bar(maths.V(0, 0, 2+off),
				maths.V(0, 0, 2.3+off), .05)}}})
	if err != nil {
		test.Fatal(err)
	}
	return car
}

// TestAPipeAdriftOfAWarpCarIsFound
//
//	tests: VehicleCoachworkSuite, solidOf
//	behaviour: the vehicle suite, given a Warp assembly, finds a pipe that
//	hangs behind the car, and lets one that is joined be
//	ft:id=assess.showing.a_pipe_adrift_of_a_warp_car_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPipeAdriftOfAWarpCarIsFound(test *testing.T) {
	loose := func(off float64, opts assess.VehicleOptions) int {
		suite, err := assess.VehicleCoachworkSuite(opts)
		if err != nil {
			test.Fatal(err)
		}
		report, err := warpCar(test, off).Assess(context.Background(), suite)
		if err != nil {
			test.Fatal(err)
		}
		count := 0
		for _, one := range report.Findings() {
			if one.Code == assess.CodePartFloating {
				count++
			}
		}
		return count
	}
	if n := loose(.06, assess.VehicleOptions{}); n != 1 {
		test.Errorf("a pipe 6 cm behind the car gave %d findings", n)
	}
	if n := loose(-.1, assess.VehicleOptions{}); n != 0 {
		test.Errorf("a pipe sunk in the car gave %d findings", n)
	}
	if n := loose(.06, assess.VehicleOptions{WarpOnly: true}); n != 0 {
		test.Errorf("the Warp half of a vehicle was asked what floats: %d", n)
	}
}

// TestACheckThatReadsNothingSaysSo
//
//	tests: ShowingCriterion, unread
//	behaviour: parts of a kind the check does not know are a finding, not
//	silence, and one part it knows is enough to quiet that
//	anti-test of: TestAPipeAdriftOfAWarpCarIsFound
//	ft:id=assess.showing.a_check_that_reads_nothing_says_so
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACheckThatReadsNothingSaysSo(test *testing.T) {
	said := func(refs ...sassess.PartRef) []sassess.Finding {
		subject, err := assess.SubjectFromParts("a thing", refs)
		if err != nil {
			test.Fatal(err)
		}
		criterion, err := assess.ShowingCriterion()
		if err != nil {
			test.Fatal(err)
		}
		found, err := criterion.Assess(context.Background(), subject)
		if err != nil {
			test.Fatal(err)
		}
		return found
	}
	known, strange := boxed("hull", hull()), boxed("lamp", hull())
	strange.Value = "a lamp"
	if found := said(strange); len(found) != 1 ||
		found[0].Code != assess.CodePartsUnread {
		test.Errorf("a part it cannot read gave %v", found)
	}
	if found := said(strange, known); len(found) != 0 {
		test.Errorf("with one it can read: %v", found)
	}
}

// TestAHandsBreadthOffALongHullFloats
//
//	tests: FloatingCriterion
//	behaviour: on a hull a hundred metres long a part nine centimetres off
//	is still off
//	anti-test of: TestWhatTouchesOrIsHeldDoesNotFloat
//	ft:id=assess.showing.a_hands_breadth_off_a_long_hull_floats
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAHandsBreadthOffALongHullFloats(test *testing.T) {
	long := block(0, 0, 0, 10, 10, 100)
	for off, want := range map[float64]int{.09: 1, .01: 0} {
		if found := looked(test, assess.FloatingCriterion, long,
			block(5.5+off, 0, 0, 1, 1, 1)); len(found) != want {
			test.Errorf("%v m off: %d findings, want %d", off, len(found), want)
		}
	}
}
