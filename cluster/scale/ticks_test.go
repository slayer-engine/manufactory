// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package scale_test

import (
	"testing"

	"github.com/slayer-engine/manufactory/cluster/scale"
)

// checkTicks fails the test unless the ticks are those worked by hand,
// in order, each to the angle tolerance.
func checkTicks(t *testing.T, name string, got, want []scale.Tick) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s: %d ticks, want %d: %+v", name, len(got), len(want), got)
		return
	}
	for i := range want {
		if !near(got[i].Value, want[i].Value, angleTolerance) ||
			!near(got[i].At, want[i].At, angleTolerance) ||
			got[i].Major != want[i].Major ||
			got[i].Numeral != want[i].Numeral {
			t.Errorf("%s: tick %d is %+v, want %+v", name, i, got[i], want[i])
		}
	}
}

// tachoTicks are the tachometer's ticks, with a major step of 2000 cut
// in two by one minor tick. Worked by hand, each place as
// -135 + 0.03375 v, and each numeral by "%.0f":
//
//	0 major -135; 1000 minor -101.25; 2000 major -67.5;
//	3000 minor -33.75; 4000 major 0; 5000 minor 33.75;
//	6000 major 67.5; 7000 minor 101.25; 8000 major 135.
//
// Only the majors have a numeral.
var tachoTicks = []scale.Tick{
	{Value: 0, At: -135, Major: true, Numeral: "0"},
	{Value: 1000, At: -101.25},
	{Value: 2000, At: -67.5, Major: true, Numeral: "2000"},
	{Value: 3000, At: -33.75},
	{Value: 4000, At: 0, Major: true, Numeral: "4000"},
	{Value: 5000, At: 33.75},
	{Value: 6000, At: 67.5, Major: true, Numeral: "6000"},
	{Value: 7000, At: 101.25},
	{Value: 8000, At: 135, Major: true, Numeral: "8000"},
}

// TestTicksMarkEveryMajorStepWithMinorTicksBetween
//
//	tests: Scale.Ticks
//	behaviour: major ticks fall at Least and each step to Most, with Minor less one minor between
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.ticks_mark_every_major_step_with_minor_ticks_between
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTicksMarkEveryMajorStepWithMinorTicksBetween(t *testing.T) {
	checkTicks(t, "tachometer", tachometer().Ticks(), tachoTicks)
}

// ticklessScales are scales that have no ticks, each the tachometer
// with one change. Picked by the cluster work, 2026-12-14: no Major, a
// wrapping scale given a Major, and a scale that does not validate for
// want of travel but keeps its Major.
var ticklessScales = map[string]scale.Scale{
	"no Major": changed(tachometer(), func(s *scale.Scale) {
		s.Major = 0
	}),
	"wrapping": changed(wrapper(), func(s *scale.Scale) {
		s.Major = wrapPer / 6
		s.Minor = tachoMinor
	}),
	"invalid": changed(tachometer(), func(s *scale.Scale) {
		s.Travel = 0
	}),
}

// TestNoTicksWithoutMajorOrForAWrappingOrInvalidScale
//
//	tests: Scale.Ticks
//	behaviour: a scale with no Major, a wrapping one or one that does not validate has no ticks
//	anti-test of: TestTicksMarkEveryMajorStepWithMinorTicksBetween
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.no_ticks_without_major_or_for_a_wrapping_or_invalid_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoTicksWithoutMajorOrForAWrappingOrInvalidScale(t *testing.T) {
	for name, s := range ticklessScales {
		if got := s.Ticks(); len(got) != 0 {
			t.Errorf("%s: %d ticks, want none: %+v", name, len(got), got)
		}
	}
}

// unit is the scale the rounding tests work on, each number picked by
// the cluster work, 2026-12-14: from nought to one over 100 degrees, so
// that a value falls at a hundred times itself, with a step of a tenth
// that is not exact in binary.
func unit(step float64) scale.Scale {
	const (
		unitMost   = 1.0   // picked: so values are their own shares
		unitTravel = 100.0 // picked: so a value is a hundredth of its place
		unitFormat = "%.1f"
	)
	return scale.Scale{
		Most: unitMost, Travel: unitTravel, Major: step, Minor: 1,
		Format: unitFormat,
	}
}

// tenthsTicks are the unit scale's ticks with a step of a tenth. Worked
// by hand: eleven majors, at k / 10 and 10 k degrees for k from nought
// to ten, each with its numeral by "%.1f". A tenth added ten times does
// not make exactly one, but a tick at Most is wanted all the same.
var tenthsTicks = []scale.Tick{
	{Value: 0.0, At: 0, Major: true, Numeral: "0.0"},
	{Value: 0.1, At: 10, Major: true, Numeral: "0.1"},
	{Value: 0.2, At: 20, Major: true, Numeral: "0.2"},
	{Value: 0.3, At: 30, Major: true, Numeral: "0.3"},
	{Value: 0.4, At: 40, Major: true, Numeral: "0.4"},
	{Value: 0.5, At: 50, Major: true, Numeral: "0.5"},
	{Value: 0.6, At: 60, Major: true, Numeral: "0.6"},
	{Value: 0.7, At: 70, Major: true, Numeral: "0.7"},
	{Value: 0.8, At: 80, Major: true, Numeral: "0.8"},
	{Value: 0.9, At: 90, Major: true, Numeral: "0.9"},
	{Value: 1.0, At: 100, Major: true, Numeral: "1.0"},
}

// tenthStep is the step of the unit scale that lands on Most. Picked by
// the cluster work, 2026-12-14: ten steps of it make the whole range.
const tenthStep = 0.1

// TestAStepThatLandsOnMostGivesAMajorTickAtMost
//
//	tests: Scale.Ticks
//	behaviour: a step that lands on Most, even through rounding, ends the ticks with a major at Most
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.a_step_that_lands_on_most_gives_a_major_tick_at_most
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStepThatLandsOnMostGivesAMajorTickAtMost(t *testing.T) {
	checkTicks(t, "tenths", unit(tenthStep).Ticks(), tenthsTicks)
}

// thirdsTicks are the unit scale's ticks with a step of three tenths.
// Worked by hand: 0, 0.3, 0.6 and 0.9, and no more, as the next, 1.2,
// is past Most. There is none at Most, which no step lands on.
var thirdsTicks = []scale.Tick{
	{Value: 0.0, At: 0, Major: true, Numeral: "0.0"},
	{Value: 0.3, At: 30, Major: true, Numeral: "0.3"},
	{Value: 0.6, At: 60, Major: true, Numeral: "0.6"},
	{Value: 0.9, At: 90, Major: true, Numeral: "0.9"},
}

// shortStep is the step of the unit scale that does not land on Most.
// Picked by the cluster work, 2026-12-14: three tenths, which three
// steps leave one tenth short of one and four carry past it.
const shortStep = 0.3

// TestAStepThatFallsShortOfMostGivesNoTickAtMost
//
//	tests: Scale.Ticks
//	behaviour: a step that does not land on Most gives no tick at Most and none beyond it
//	anti-test of: TestAStepThatLandsOnMostGivesAMajorTickAtMost
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.a_step_that_falls_short_of_most_gives_no_tick_at_most
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStepThatFallsShortOfMostGivesNoTickAtMost(t *testing.T) {
	checkTicks(t, "thirds", unit(shortStep).Ticks(), thirdsTicks)
}

// quartersTicks are the tachometer's ticks with a major step of 4000
// cut in four by Minor of four: three minor ticks between majors, at
// each thousand. Worked by hand as -135 + 0.03375 v:
//
//	major 0 -135; minor 1000 -101.25, 2000 -67.5, 3000 -33.75;
//	major 4000 0; minor 5000 33.75, 6000 67.5, 7000 101.25;
//	major 8000 135.
var quartersTicks = []scale.Tick{
	{Value: 0, At: -135, Major: true, Numeral: "0"},
	{Value: 1000, At: -101.25},
	{Value: 2000, At: -67.5},
	{Value: 3000, At: -33.75},
	{Value: 4000, At: 0, Major: true, Numeral: "4000"},
	{Value: 5000, At: 33.75},
	{Value: 6000, At: 67.5},
	{Value: 7000, At: 101.25},
	{Value: 8000, At: 135, Major: true, Numeral: "8000"},
}

// The step and the cut of the quarters tests, picked by the cluster
// work, 2026-12-14: two steps fill the tachometer, and four parts make
// each minor tick a thousand.
const (
	halfRange = 4000.0 // picked: half of the tachometer's range
	fourParts = 4      // picked: four parts leave three minor ticks
)

// TestMinorTicksCutEachStepEvenly
//
//	tests: Scale.Ticks
//	behaviour: Minor less one minor ticks cut each major step into Minor equal parts
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.minor_ticks_cut_each_step_evenly
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMinorTicksCutEachStepEvenly(t *testing.T) {
	s := changed(tachometer(), func(s *scale.Scale) {
		s.Major = halfRange
		s.Minor = fourParts
	})
	checkTicks(t, "quarters", s.Ticks(), quartersTicks)
}

// halvesTicks are the tachometer's ticks with a major step of 4000 and
// no minor ticks: majors at 0, 4000 and 8000 and nothing between. Worked
// by hand as -135 + 0.03375 v.
var halvesTicks = []scale.Tick{
	{Value: 0, At: -135, Major: true, Numeral: "0"},
	{Value: 4000, At: 0, Major: true, Numeral: "4000"},
	{Value: 8000, At: 135, Major: true, Numeral: "8000"},
}

// TestAMinorOfNoughtOrOneCutsNoStep
//
//	tests: Scale.Ticks
//	behaviour: a Minor of nought or one, which is no cut, leaves only the major ticks
//	anti-test of: TestMinorTicksCutEachStepEvenly
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.a_minor_of_nought_or_one_cuts_no_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMinorOfNoughtOrOneCutsNoStep(t *testing.T) {
	for _, minor := range []int{0, 1} {
		s := changed(tachometer(), func(s *scale.Scale) {
			s.Major = halfRange
			s.Minor = minor
		})
		checkTicks(t, "Minor "+string(rune('0'+minor)), s.Ticks(),
			halvesTicks)
	}
}

// formatted is the tachometer with a major step of 4000, no minor ticks
// and the given numeral format.
func formatted(format string) scale.Scale {
	return changed(tachometer(), func(s *scale.Scale) {
		s.Major = halfRange
		s.Minor = 1
		s.Format = format
	})
}

// numeralsBy is the format picked and the numerals of the majors at 0,
// 4000 and 8000 that it writes, as fmt writes a float64. Picked by the
// cluster work, 2026-12-14: a decimal place, and that zero-padded to
// five wide with none.
var numeralsBy = []struct {
	format   string
	numerals [3]string
}{
	{"%.1f", [3]string{"0.0", "4000.0", "8000.0"}},
	{"%05.0f", [3]string{"00000", "04000", "08000"}},
}

// TestNumeralsAreWrittenByFormat
//
//	tests: Scale.Ticks
//	behaviour: each major tick's numeral is its value written by Format
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.numerals_are_written_by_format
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNumeralsAreWrittenByFormat(t *testing.T) {
	for _, each := range numeralsBy {
		got := formatted(each.format).Ticks()
		if len(got) != len(each.numerals) {
			t.Errorf("%s: %d ticks, want %d", each.format, len(got),
				len(each.numerals))
			continue
		}
		for i, want := range each.numerals {
			if got[i].Numeral != want {
				t.Errorf("%s: numeral %d is %q, want %q",
					each.format, i, got[i].Numeral, want)
			}
		}
	}
}

// TestADifferentFormatWritesDifferentNumeralsAndMinorsHaveNone
//
//	tests: Scale.Ticks
//	behaviour: other formats write other numerals, and a minor tick has no numeral whatever the format
//	anti-test of: TestNumeralsAreWrittenByFormat
//	added: 2026-12-14
//
//	ft:id=cluster.scale.ticks.a_different_format_writes_different_numerals_and_minors_have_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADifferentFormatWritesDifferentNumeralsAndMinorsHaveNone(
	t *testing.T) {
	plainFormat := formatted("%.0f").Ticks()
	if len(plainFormat) != len(halvesTicks) {
		t.Fatalf("%d ticks, want %d", len(plainFormat), len(halvesTicks))
	}
	for i, want := range []string{"0", "4000", "8000"} {
		if plainFormat[i].Numeral != want {
			t.Errorf("%%.0f: numeral %d is %q, want %q",
				i, plainFormat[i].Numeral, want)
		}
	}
	for _, tick := range tachometer().Ticks() {
		if !tick.Major && tick.Numeral != "" {
			t.Errorf("the minor tick at %v has numeral %q",
				tick.Value, tick.Numeral)
		}
	}
}
