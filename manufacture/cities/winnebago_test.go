// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// drawnWinnebago is the winnebago drawn at a level, or the test's end.
func drawnWinnebago(t *testing.T, level Detail) []Rendered {
	t.Helper()
	design, err := winnebago()
	if err != nil {
		t.Fatal(err)
	}
	drawn, err := design.Rendered(level)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// reach is the lowest and the highest corner of a drawn part along each
// axis, after it is placed on the vehicle.
func reach(one Rendered) (low, high maths.Vec) {
	low = maths.V(math.Inf(1), math.Inf(1), math.Inf(1))
	high = maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, triangle := range one.Mesh.Triangles {
		for _, corner := range triangle {
			placed := one.Place.Out(corner)
			low = maths.V(math.Min(low.X, placed.X),
				math.Min(low.Y, placed.Y), math.Min(low.Z, placed.Z))
			high = maths.V(math.Max(high.X, placed.X),
				math.Max(high.Y, placed.Y), math.Max(high.Z, placed.Z))
		}
	}
	return low, high
}

// partsOf is the drawn parts made of a role.
func partsOf(t *testing.T, drawn []Rendered, role partRole) []Rendered {
	t.Helper()
	want, err := material(role)
	if err != nil {
		t.Fatal(err)
	}
	var found []Rendered
	for _, one := range drawn {
		if one.Material == want {
			found = append(found, one)
		}
	}
	return found
}

// TestAWinnebagoIsMadeOfPartsEachOfItsRole
//
//	tests: winnebago, Design.Rendered
//	behaviour: a winnebago is one body, cab and door, its tyres by axle and its glazing, and no more
//	ft:id=manufacture.winnebago.a_winnebago_is_made_of_parts_each_of_its_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagoIsMadeOfPartsEachOfItsRole(t *testing.T) {
	drawn := drawnWinnebago(t, "quick")
	axles := 1 + int(mustChoose(t, "rear-axles"))
	windows := 2 * int(mustChoose(t, "window-count"))
	counts := map[partRole]int{roleBody: 1, roleCab: 1, roleTyre: 2 * axles,
		roleGlazing: windows + 1, roleEntry: 1}
	total := 0
	for role, want := range counts {
		if got := len(partsOf(t, drawn, role)); got != want {
			t.Errorf("%d parts of the %s role, want %d", got, role, want)
		}
		total += want
	}
	if len(drawn) != total {
		t.Errorf("%d parts, want %d", len(drawn), total)
	}
}

// TestAWinnebagoHasSixWheelsOnTheGround
//
//	tests: winnebago, Design.Rendered
//	behaviour: there are six tyres, each from the ground up to twice the tyre radius
//	ft:id=manufacture.winnebago.a_winnebago_has_six_wheels_on_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagoHasSixWheelsOnTheGround(t *testing.T) {
	tyres := partsOf(t, drawnWinnebago(t, "demo"), roleTyre)
	if len(tyres) != 6 {
		t.Fatalf("%d wheels, want six", len(tyres))
	}
	radius := mustChoose(t, "tyre-radius")
	for index, one := range tyres {
		low, high := reach(one)
		if math.Abs(low.Y) > tolerance ||
			math.Abs(high.Y-2*radius) > tolerance {
			t.Errorf("wheel %d spans %v to %v up, want 0 to %v", index,
				low.Y, high.Y, 2*radius)
		}
	}
}

// TestEachWheelStandsOutsideTheTrack
//
//	tests: winnebago, Design.Rendered
//	behaviour: each tyre runs from half the track outward by one tyre width, on one side or the other
//	ft:id=manufacture.winnebago.each_wheel_stands_outside_the_track
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEachWheelStandsOutsideTheTrack(t *testing.T) {
	inner := mustChoose(t, "wheel-track") / 2
	outer := inner + mustChoose(t, "tyre-width")
	for index, one := range partsOf(t, drawnWinnebago(t, "demo"), roleTyre) {
		low, high := reach(one)
		kerb := math.Abs(high.X+inner) < tolerance &&
			math.Abs(low.X+outer) < tolerance
		off := math.Abs(low.X-inner) < tolerance &&
			math.Abs(high.X-outer) < tolerance
		if !kerb && !off {
			t.Errorf("wheel %d spans x %v to %v, want %v to %v out from "+
				"the middle", index, low.X, high.X, inner, outer)
		}
	}
}

// TestAWinnebagosSizesAreTheDatas
//
//	tests: winnebago, Design.Rendered
//	behaviour: body and cab measure what the data says, and the cab is lower than the body
//	ft:id=manufacture.winnebago.a_winnebagos_sizes_are_the_datas
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagosSizesAreTheDatas(t *testing.T) {
	drawn := drawnWinnebago(t, "demo")
	body, cab := drawn[0], drawn[1]
	low, high := reach(body)
	length, width := mustChoose(t, "body-length"), mustChoose(t, "body-width")
	if math.Abs(high.Y-mustChoose(t, "roof-height")) > tolerance ||
		math.Abs(low.Y-mustChoose(t, "ground-clearance")) > tolerance ||
		math.Abs(high.X-width/2) > tolerance ||
		math.Abs(low.X+width/2) > tolerance ||
		math.Abs(high.Z-length/2) > tolerance ||
		math.Abs(low.Z+length/2) > tolerance {
		t.Errorf("the body spans %v to %v", low, high)
	}
	cabLow, cabHigh := reach(cab)
	if math.Abs(cabLow.Z-length/2) > tolerance ||
		math.Abs(cabHigh.Z-length/2-mustChoose(t, "cab-length")) > tolerance {
		t.Errorf("the cab spans %v to %v along, want %v long from the "+
			"body's front", cabLow.Z, cabHigh.Z, mustChoose(t, "cab-length"))
	}
	if cabHigh.Y >= high.Y {
		t.Errorf("the cab is %v high, and not lower than the body's %v",
			cabHigh.Y, high.Y)
	}
}

// TestTheEntryDoorIsOnTheKerbSideOfTheBody
//
//	tests: winnebago, Design.Rendered
//	behaviour: the one door straddles the kerb wall at negative x, at its set place and width
//	ft:id=manufacture.winnebago.the_entry_door_is_on_the_kerb_side_of_the_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheEntryDoorIsOnTheKerbSideOfTheBody(t *testing.T) {
	doors := partsOf(t, drawnWinnebago(t, "quick"), roleEntry)
	if len(doors) != 1 {
		t.Fatalf("%d doors, want one", len(doors))
	}
	low, high := reach(doors[0])
	wall := mustChoose(t, "body-width") / 2
	half := mustChoose(t, "entry-thickness") / 2
	at := mustChoose(t, "entry-place")
	if math.Abs(low.X+wall+half) > tolerance ||
		math.Abs(high.X+wall-half) > tolerance {
		t.Errorf("the door spans x %v to %v, want it half out of the "+
			"kerb wall at %v", low.X, high.X, -wall)
	}
	across := mustChoose(t, "entry-width") / 2
	if math.Abs(low.Z-(at-across)) > tolerance ||
		math.Abs(high.Z-(at+across)) > tolerance {
		t.Errorf("the door spans %v to %v along, want %v to %v", low.Z,
			high.Z, at-across, at+across)
	}
}

// TestTheWindscreenStandsOnTheCabsFrontFace
//
//	tests: winnebago, Design.Rendered
//	behaviour: the foremost glazing straddles the cab's front face, centred from side to side
//	ft:id=manufacture.winnebago.the_windscreen_stands_on_the_cabs_front_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheWindscreenStandsOnTheCabsFrontFace(t *testing.T) {
	front := math.Inf(-1)
	var screen Rendered
	for _, one := range partsOf(t, drawnWinnebago(t, "quick"), roleGlazing) {
		if _, high := reach(one); high.Z > front {
			front, screen = high.Z, one
		}
	}
	low, high := reach(screen)
	face := mustChoose(t, "body-length")/2 + mustChoose(t, "cab-length")
	half := mustChoose(t, "window-thickness") / 2
	if math.Abs(high.Z-face-half) > tolerance ||
		math.Abs(low.Z-face+half) > tolerance ||
		math.Abs(high.X+low.X) > tolerance {
		t.Errorf("the windscreen spans z %v to %v and x %v to %v, want "+
			"it centred on the cab's front face at %v", low.Z, high.Z,
			low.X, high.X, face)
	}
}

// TestWindowsAreTheSameOnEachSide
//
//	tests: winnebago, Design.Rendered
//	behaviour: each side has the set count of windows, at matching places along the body
//	ft:id=manufacture.winnebago.windows_are_the_same_on_each_side
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestWindowsAreTheSameOnEachSide(t *testing.T) {
	var kerb, off []float64
	for _, one := range partsOf(t, drawnWinnebago(t, "quick"), roleGlazing) {
		low, high := reach(one)
		if high.X-low.X > mustChoose(t, "window-thickness")+tolerance {
			continue
		}
		if high.X < 0 {
			kerb = append(kerb, low.Z)
		} else {
			off = append(off, low.Z)
		}
	}
	count := int(mustChoose(t, "window-count"))
	if len(kerb) != count || len(off) != count {
		t.Fatalf("%d windows on the kerb side and %d on the other, want "+
			"%d each", len(kerb), len(off), count)
	}
	for index := range kerb {
		if math.Abs(kerb[index]-off[index]) > tolerance {
			t.Errorf("window %d stands at %v and %v", index, kerb[index],
				off[index])
		}
	}
}

// TestEveryLevelDrawsClosedSolidsWoundOutward
//
//	tests: winnebago, Design.Rendered
//	behaviour: at all four levels every winnebago part is a closed solid of positive volume
//	ft:id=manufacture.winnebago.every_level_draws_closed_solids_wound_outward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryLevelDrawsClosedSolidsWoundOutward(t *testing.T) {
	for _, level := range []Detail{"hull", "clumps", "quick", "demo"} {
		for index, one := range drawnWinnebago(t, level) {
			if !closed(one.Mesh) || volume(one.Mesh) <= 0 {
				t.Errorf("%s: part %d is not a closed solid wound outward",
					level, index)
			}
		}
	}
}

// TestTheGlazingShinesMoreThanThePaintAndTheTyres
//
//	tests: material
//	behaviour: glazing is glossier than the body, cab, tyre and door materials
//	ft:id=manufacture.winnebago.the_glazing_shines_more_than_the_paint_and_the_tyres
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheGlazingShinesMoreThanThePaintAndTheTyres(t *testing.T) {
	glass, _ := material(roleGlazing)
	for _, role := range []partRole{roleBody, roleCab, roleTyre, roleEntry} {
		other, err := material(role)
		if err != nil {
			t.Fatal(err)
		}
		if glass.Gloss <= other.Gloss {
			t.Errorf("the glazing shines %v and the %s %v", glass.Gloss,
				role, other.Gloss)
		}
	}
}

// TestAWinnebagoSleepsFourAndAPitchHoldsIt
//
//	tests: WinnebagoFacts
//	behaviour: it sleeps four, its floor fits its footprint, and a pitch is larger than that footprint
//	ft:id=manufacture.winnebago.a_winnebago_sleeps_four_and_a_pitch_holds_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWinnebagoSleepsFourAndAPitchHoldsIt(t *testing.T) {
	facts, err := WinnebagoFacts()
	if err != nil {
		t.Fatal(err)
	}
	footprint := mustChoose(t, "body-width") * (mustChoose(t, "body-length") +
		mustChoose(t, "cab-length"))
	if facts.Sleeps != 4 {
		t.Errorf("it sleeps %d, want four", facts.Sleeps)
	}
	if facts.FloorArea <= 0 || facts.FloorArea > footprint {
		t.Errorf("the floor is %v square metres, under the footprint's %v",
			facts.FloorArea, footprint)
	}
	if facts.PitchArea <= footprint {
		t.Errorf("a pitch is %v square metres, and the vehicle's footprint "+
			"is %v", facts.PitchArea, footprint)
	}
}

// TestTwoDesignsDoNotNameTheSameChoice
//
//	tests: readBook
//	behaviour: two choice files that give the same name are refused
//	ft:id=manufacture.winnebago.two_designs_do_not_name_the_same_choice
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTwoDesignsDoNotNameTheSameChoice(t *testing.T) {
	const same = "numbers:\n- name: wall-radius\n  value: 3\n  says: a wall\n" +
		"  kind: picked\n  by: test\n"
	_, err := readBook(choiceFile{"one.yaml", []byte(same)},
		choiceFile{"two.yaml", []byte(same)})
	if err == nil {
		t.Error("a name two files give was read")
	}
}

// TestACountThatIsNotWholeIsRefused
//
//	tests: choiceReader.whole, choiceReader.of
//	behaviour: reading a 2.5 width as a count is trouble, and later reads then give 0
//	ft:id=manufacture.winnebago.a_count_that_is_not_whole_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestACountThatIsNotWholeIsRefused(t *testing.T) {
	reader := &choiceReader{}
	if reader.whole("body-width"); reader.trouble == nil {
		t.Error("a width of 2.5 was read as a count")
	}
	if got := reader.of("body-length"); got != 0 {
		t.Errorf("after a refusal the reader gave %v, not nought", got)
	}
}

// TestAChoiceNoDataNamesIsRefused
//
//	tests: choiceReader.of
//	behaviour: asking for a choice no data names leaves the reader in trouble
//	ft:id=manufacture.winnebago.a_choice_no_data_names_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAChoiceNoDataNamesIsRefused(t *testing.T) {
	reader := &choiceReader{}
	if reader.of("no-such-choice"); reader.trouble == nil {
		t.Error("a name nothing gives was read")
	}
}

// TestAPaneOrAWheelWithNoSizeIsNotDrawn
//
//	tests: pane.Rendered, wheel.Rendered
//	behaviour: a pane or wheel of no size, or a pane of role thatch, is an error
//	ft:id=manufacture.winnebago.a_pane_or_a_wheel_with_no_size_is_not_drawn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAPaneOrAWheelWithNoSizeIsNotDrawn(t *testing.T) {
	if _, err := (pane{Role: roleGlazing}).Rendered("quick"); err == nil {
		t.Error("a pane with no size was drawn")
	}
	if _, err := (pane{Width: 1, Height: 1, Thickness: 1,
		Role: "thatch"}).Rendered("quick"); err == nil {
		t.Error("a pane of a role nothing is made of was drawn")
	}
	if _, err := (wheel{}).Rendered("quick"); err == nil {
		t.Error("a wheel with no size was drawn")
	}
}
