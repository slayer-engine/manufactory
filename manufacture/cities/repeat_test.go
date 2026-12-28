// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// unitBox is a unit of one box a metre wide, standing a fifth of a
// metre from the start of its space, of a height the test gives, so a
// run of them shows where each one went and which way it faces.
func unitBox(height float64) unit {
	return func(int) ([]placedElement, error) {
		return []placedElement{put("unit", Box{1, height, 1}, plainLook(),
			maths.V(0.2, 0, 0))}, nil
	}
}

// rendered is a placed part drawn, with its place taken out through the
// part's own, so that its corners are where the run put them.
func rendered(t *testing.T, part placedElement) Rendered {
	t.Helper()
	one, err := part.Element.Rendered("quick")
	if err != nil {
		t.Fatal(err)
	}
	one.Place = one.Place.Within(part.Place)
	return one
}

// runOf is the parts of a run, or the test's end.
func runOf(t *testing.T, repeat repeat) []placedElement {
	t.Helper()
	parts, err := repeat.parts()
	if err != nil {
		t.Fatal(err)
	}
	return parts
}

// TestARunPlacesItsUnitCountTimesAtItsSpacing
//
//	tests: repeat.parts
//	behaviour: a run of five at spacing 2 places its units 2 m apart along x
//	ft:id=manufacture.repeat.a_run_places_its_unit_count_times_at_its_spacing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestARunPlacesItsUnitCountTimesAtItsSpacing(t *testing.T) {
	parts := runOf(t, repeat{Count: 5, Spacing: 2, Axis: maths.XAxis,
		Unit: unitBox(1)})
	if len(parts) != 5 {
		t.Fatalf("%d parts, want 5", len(parts))
	}
	for index, part := range parts {
		low, _ := reach(rendered(t, part))
		want := 0.2 + 2*float64(index)
		if math.Abs(low.X-want) > tolerance {
			t.Errorf("unit %d starts at %v, want %v", index, low.X, want)
		}
	}
}

// TestARunAlongTheAxisUpStacksStoreys
//
//	tests: repeat.parts
//	behaviour: three units of height 2 stacked upward at spacing 3 top out at 8
//	ft:id=manufacture.repeat.a_run_along_the_axis_up_stacks_storeys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestARunAlongTheAxisUpStacksStoreys(t *testing.T) {
	parts := runOf(t, repeat{Count: 3, Spacing: 3, Axis: maths.YAxis,
		Unit: unitBox(2)})
	_, high := reach(rendered(t, parts[2]))
	if math.Abs(high.Y-8) > tolerance {
		t.Errorf("the third storey tops out at %v, want 8", high.Y)
	}
}

// TestHandingMirrorsEveryOtherUnit
//
//	tests: repeat.parts
//	behaviour: in a handed run every second unit sits mirrored within its 2 m bay
//	ft:id=manufacture.repeat.handing_mirrors_every_other_unit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestHandingMirrorsEveryOtherUnit(t *testing.T) {
	parts := runOf(t, repeat{Count: 4, Spacing: 2, Axis: maths.XAxis,
		Handed: true, Unit: unitBox(1)})
	for index, part := range parts {
		low, high := reach(rendered(t, part))
		start := 0.2 + 2*float64(index)
		if index%2 == 1 {
			start = 2*float64(index) + 2 - 1.2
		}
		if math.Abs(low.X-start) > tolerance ||
			math.Abs(high.X-low.X-1) > tolerance {
			t.Errorf("unit %d spans %v to %v, want %v wide from %v", index,
				low.X, high.X, 1.0, start)
		}
	}
}

// TestAReflectedUnitStillFacesOutward
//
//	tests: repeat.parts
//	behaviour: a mirrored unit in a handed run still encloses a positive volume of 1
//	ft:id=manufacture.repeat.a_reflected_unit_still_faces_outward
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAReflectedUnitStillFacesOutward(t *testing.T) {
	parts := runOf(t, repeat{Count: 2, Spacing: 2, Axis: maths.XAxis,
		Handed: true, Unit: unitBox(1)})
	for index, part := range parts {
		if got := volume(rendered(t, part).Mesh); math.Abs(got-1) >
			tolerance {
			t.Errorf("unit %d encloses %v, want 1 outward", index, got)
		}
	}
}

// TestARunWithoutHandingMirrorsNothing
//
//	tests: repeat.parts
//	behaviour: without handing, the second unit starts at 2.2, the first moved by one spacing
//	ft:id=manufacture.repeat.a_run_without_handing_mirrors_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestARunWithoutHandingMirrorsNothing(t *testing.T) {
	parts := runOf(t, repeat{Count: 2, Spacing: 2, Axis: maths.XAxis,
		Unit: unitBox(1)})
	low, _ := reach(rendered(t, parts[1]))
	if math.Abs(low.X-2.2) > tolerance {
		t.Errorf("the second unit starts at %v, want 2.2", low.X)
	}
}

// TestTheEndUnitsOfARunMayDiffer
//
//	tests: repeat.parts
//	behaviour: a run of four with its own end units stands 5, 1, 1 and 3 high
//	ft:id=manufacture.repeat.the_end_units_of_a_run_may_differ
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheEndUnitsOfARunMayDiffer(t *testing.T) {
	parts := runOf(t, repeat{Count: 4, Spacing: 2, Axis: maths.XAxis,
		Unit: unitBox(1), First: unitBox(5), Last: unitBox(3)})
	heights := make([]float64, len(parts))
	for index, part := range parts {
		_, high := reach(rendered(t, part))
		heights[index] = high.Y
	}
	want := []float64{5, 1, 1, 3}
	for index := range want {
		if math.Abs(heights[index]-want[index]) > tolerance {
			t.Errorf("heights %v, want %v", heights, want)
			break
		}
	}
}

// TestARunOfOneIsItsFirstUnit
//
//	tests: repeat.parts
//	behaviour: a run of one with different first and last units draws the first
//	ft:id=manufacture.repeat.a_run_of_one_is_its_first_unit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestARunOfOneIsItsFirstUnit(t *testing.T) {
	parts := runOf(t, repeat{Count: 1, Spacing: 2, Axis: maths.XAxis,
		Unit: unitBox(1), First: unitBox(5), Last: unitBox(3)})
	if _, high := reach(rendered(t, parts[0])); high.Y != 5 {
		t.Errorf("a run of one is %v high, want the first unit's 5", high.Y)
	}
}

// TestARunThatCannotBeMadeIsRefused
//
//	tests: repeat
//	behaviour: a run with no count, no spacing or no unit is an error
//	ft:id=manufacture.repeat.a_run_that_cannot_be_made_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestARunThatCannotBeMadeIsRefused(t *testing.T) {
	for name, repeat := range map[string]repeat{
		"no units":   {Count: 0, Spacing: 1, Unit: unitBox(1)},
		"no spacing": {Count: 2, Spacing: 0, Unit: unitBox(1)},
		"no unit":    {Count: 2, Spacing: 1},
	} {
		if _, err := repeat.parts(); err == nil {
			t.Errorf("%s: a run was made", name)
		}
	}
}

// TestAUnitThatFailsFailsTheRun
//
//	tests: repeat
//	behaviour: a run whose unit returns an error is itself an error
//	ft:id=manufacture.repeat.a_unit_that_fails_fails_the_run
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAUnitThatFailsFailsTheRun(t *testing.T) {
	failing := func(int) ([]placedElement, error) { return nil, errUnit }
	repeat := repeat{Count: 2, Spacing: 1, Axis: maths.XAxis, Unit: failing}
	if _, err := repeat.parts(); err == nil {
		t.Error("a run of failing units was made")
	}
}
