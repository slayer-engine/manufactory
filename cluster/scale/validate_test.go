// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package scale_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/cluster/scale"
)

// The tolerances every test file here uses, each picked by the cluster
// work, 2026-12-14.
const (
	// angleTolerance is how far a place along a scale may be from the
	// worked value. Picked: the sums are a few multiplications, far
	// finer than a thousand-millionth of a degree.
	angleTolerance = 1e-9
	// lengthTolerance is how far a drawn point may be from the worked
	// one, in millimetres. Picked: the worked points are written to
	// nine places, and a millionth of a millimetre is far below sight.
	lengthTolerance = 1e-6
)

// The numbers that are not numbers, defined by IEEE 754 as Go has them.
var (
	notANumber = math.NaN()
	infinity   = math.Inf(1)
)

// The tachometer every file works: nought to eight thousand turns a
// minute, from minus 135 degrees through 270 degrees of travel, so that
// four thousand falls at nought, straight up. Each number is picked by
// the cluster work, 2026-12-14, as the doc comments give the tachometer
// as their example.
const (
	tachoLeast  = 0.0    // picked: an engine at rest
	tachoMost   = 8000.0 // picked: a round top speed
	tachoStart  = -135.0 // picked: so the middle of the range is straight up
	tachoTravel = 270.0  // picked: three quarters of a turn, as a dial has
	tachoMajor  = 2000.0 // picked: four steps, so five numerals
	tachoMinor  = 2      // picked: one minor tick halves each step
	tachoFormat = "%.0f" // picked: whole numbers need no decimals
	tachoUnits  = "rpm"  // picked: what the gauge counts in
)

// The tachometer's bands, each picked by the cluster work, 2026-12-14.
// The green runs into the yellow and the yellow into the red with no
// gap, so a value at a band's To is at the next one's From. The red stops
// short of Most, so a value above it is in no band.
const (
	greenRole   = "green"
	yellowRole  = "yellow"
	redRole     = "red"
	greenFrom   = 1000.0 // picked: below it the engine is idling
	yellowFrom  = 6000.0 // picked: where the green ends
	redFrom     = 7000.0 // picked: where the yellow ends
	redTo       = 7800.0 // picked: short of Most, to leave a gap above
	greenWidth  = 3.0    // picked: three different widths tell the arcs apart
	yellowWidth = 2.0    // picked: as above
	redWidth    = 1.0    // picked: as above
)

// tachometer is the scale the constants above describe.
func tachometer() scale.Scale {
	return scale.Scale{
		Least: tachoLeast, Most: tachoMost, Start: tachoStart,
		Travel: tachoTravel, Major: tachoMajor, Minor: tachoMinor,
		Units: tachoUnits, Format: tachoFormat,
		Bands: []scale.Band{
			{From: greenFrom, To: yellowFrom, Role: greenRole,
				Width: greenWidth},
			{From: yellowFrom, To: redFrom, Role: yellowRole,
				Width: yellowWidth},
			{From: redFrom, To: redTo, Role: redRole, Width: redWidth},
		},
	}
}

// The bare even scale the refusals are worked on, so that one fault is
// the only fault. Each number is picked by the cluster work, 2026-12-14.
const (
	plainLeast  = 0.0   // picked: the usual foot of a scale
	plainMost   = 100.0 // picked: a percentage, easy to cut into bands
	plainStart  = 0.0   // picked: straight up, the simplest start
	plainTravel = 270.0 // picked: as the tachometer's, a dial's usual sweep
)

// plain is an even scale with no ticks and no bands.
func plain() scale.Scale {
	return scale.Scale{
		Least: plainLeast, Most: plainMost,
		Start: plainStart, Travel: plainTravel,
	}
}

// The uneven scale the stops tests work, each number picked by the
// cluster work, 2026-12-14. Its first piece, from nought to 25, runs
// 90 degrees, and its second, from 25 to 100, runs 180, so the pieces
// have different slopes and a value on one cannot be mistaken for a
// value on the other.
const (
	stoppedLeast  = 0.0    // picked: the foot of the scale
	stoppedMost   = 100.0  // picked: the head of the scale
	stoppedKnee   = 25.0   // picked: the value where the slope changes
	stoppedKneeAt = -45.0  // picked: 90 degrees on from the first stop
	stoppedEnd    = 135.0  // picked: the usual dial's right-hand end
	stoppedFormat = "%.0f" // picked: whole numbers need no decimals
)

// stopsSpanning is stops from Least to Most, the first at minus half
// and the last at plus half degrees, with the knee between them at its
// usual place.
func stopsSpanning(half float64) []scale.Stop {
	return []scale.Stop{
		{Value: stoppedLeast, At: -half},
		{Value: stoppedKnee, At: stoppedKneeAt},
		{Value: stoppedMost, At: half},
	}
}

// stopped is an uneven scale from stop to stop.
func stopped() scale.Scale {
	return scale.Scale{
		Least: stoppedLeast, Most: stoppedMost,
		Stops: stopsSpanning(stoppedEnd),
	}
}

// The wrapping scale the tests work, each number picked by the cluster
// work, 2026-12-14: a seconds hand, sixty to the turn, which does not
// start at nought so that Start is seen to be added.
const (
	wrapPer   = 60.0 // picked: sixty seconds to a turn
	wrapStart = 30.0 // picked: not nought, so that it shows in every place
)

// wrapper is a scale whose hand goes round and round.
func wrapper() scale.Scale {
	return scale.Scale{Per: wrapPer, Start: wrapStart}
}

// near is whether a number is within a tolerance of the one wanted. It
// is false for a number that is not a number.
func near(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

// changed is a copy of a scale with one change made to it. The change
// must replace a slice, not write into it.
func changed(base scale.Scale, change func(*scale.Scale)) scale.Scale {
	change(&base)
	return base
}

// settable sets one number of a scale.
type settable func(s *scale.Scale, value float64)

// setLeast sets a scale's Least.
func setLeast(s *scale.Scale, value float64) { s.Least = value }

// setMost sets a scale's Most.
func setMost(s *scale.Scale, value float64) { s.Most = value }

// setStart sets a scale's Start.
func setStart(s *scale.Scale, value float64) { s.Start = value }

// setTravel sets a scale's Travel.
func setTravel(s *scale.Scale, value float64) { s.Travel = value }

// setMajor sets a scale's Major.
func setMajor(s *scale.Scale, value float64) { s.Major = value }

// setPer sets a scale's Per.
func setPer(s *scale.Scale, value float64) { s.Per = value }

// setBandFrom sets the From of one band, on a copy of the bands.
func setBandFrom(index int) settable {
	return func(s *scale.Scale, value float64) {
		bands := append([]scale.Band(nil), s.Bands...)
		bands[index].From = value
		s.Bands = bands
	}
}

// setBandWidth sets the Width of one band, on a copy of the bands.
func setBandWidth(index int) settable {
	return func(s *scale.Scale, value float64) {
		bands := append([]scale.Band(nil), s.Bands...)
		bands[index].Width = value
		s.Bands = bands
	}
}

// setStopValue sets the Value of one stop, on a copy of the stops.
func setStopValue(index int) settable {
	return func(s *scale.Scale, value float64) {
		stops := append([]scale.Stop(nil), s.Stops...)
		stops[index].Value = value
		s.Stops = stops
	}
}

// setStopAt sets the At of one stop, on a copy of the stops.
func setStopAt(index int) settable {
	return func(s *scale.Scale, value float64) {
		stops := append([]scale.Stop(nil), s.Stops...)
		stops[index].At = value
		s.Stops = stops
	}
}

// pair is a scale that is refused and the nearest scale that is not:
// the same but for the one fault.
type pair struct {
	name      string
	good, bad scale.Scale
}

// numberPair is a pair that differs in one number of the base scale.
func numberPair(name string, base scale.Scale, set settable,
	good, bad float64) pair {
	return pair{
		name: name,
		good: changed(base, func(s *scale.Scale) { set(s, good) }),
		bad:  changed(base, func(s *scale.Scale) { set(s, bad) }),
	}
}

// acceptEach fails the test for each pair whose good scale is refused.
func acceptEach(t *testing.T, pairs []pair) {
	t.Helper()
	for _, each := range pairs {
		if err := each.good.Validate(); err != nil {
			t.Errorf("%s: the scale %+v is refused: %v",
				each.name, each.good, err)
		}
	}
}

// refuseEach fails the test for each pair whose bad scale is not
// refused as an ErrScale.
func refuseEach(t *testing.T, pairs []pair) {
	t.Helper()
	for _, each := range pairs {
		err := each.bad.Validate()
		if err == nil {
			t.Errorf("%s: the scale %+v was not refused",
				each.name, each.bad)
			continue
		}
		if !errors.Is(err, scale.ErrScale) {
			t.Errorf("%s: the refusal %q is not an ErrScale",
				each.name, err)
		}
	}
}

// The places in a list that the finite pairs change.
const (
	firstBand = 0 // defined: the first of a list is at nought
	firstStop = 0 // defined: the first of a list is at nought
	lastStop  = 2 // defined: the stopped scale has three stops
)

// finitePairs are the scales whose numbers are all finite, and the same
// with one number that is not. Each bad number is picked by the cluster
// work, 2026-12-14, one of the two kinds Go has, and each good number
// is the one the base scale already has.
var finitePairs = []pair{
	numberPair("Least", tachometer(), setLeast, tachoLeast, -infinity),
	numberPair("Most", tachometer(), setMost, tachoMost, notANumber),
	numberPair("Start", tachometer(), setStart, tachoStart, infinity),
	numberPair("Travel", tachometer(), setTravel, tachoTravel, notANumber),
	numberPair("Major", tachometer(), setMajor, tachoMajor, infinity),
	numberPair("band From", tachometer(), setBandFrom(firstBand),
		greenFrom, notANumber),
	numberPair("band Width", tachometer(), setBandWidth(firstBand),
		greenWidth, infinity),
	numberPair("stop Value", stopped(), setStopValue(firstStop),
		stoppedLeast, notANumber),
	numberPair("stop At", stopped(), setStopAt(lastStop),
		stoppedEnd, infinity),
	numberPair("Per", wrapper(), setPer, wrapPer, notANumber),
}

// TestAScaleOfFiniteNumbersValidates
//
//	tests: Scale.Validate
//	behaviour: scales whose every number is finite validate, however each is set
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_scale_of_finite_numbers_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleOfFiniteNumbersValidates(t *testing.T) {
	acceptEach(t, finitePairs)
}

// TestANumberThatIsNotFiniteIsRefused
//
//	tests: Scale.Validate
//	behaviour: a not-a-number or an infinity in any field of a scale makes it an ErrScale
//	anti-test of: TestAScaleOfFiniteNumbersValidates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_number_that_is_not_finite_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANumberThatIsNotFiniteIsRefused(t *testing.T) {
	refuseEach(t, finitePairs)
}

// rangePairs are scales whose Least is below their Most, and the same
// with Least raised to Most or past it. Picked by the cluster work,
// 2026-12-14: Least is set one below Most for the good scale, at Most
// for the equal one, and one above it for the reversed one, the nearest
// whole numbers on each side of the edge.
var rangePairs = []pair{
	numberPair("Least equal to Most", plain(), setLeast,
		plainMost-1, plainMost),
	numberPair("Least above Most", plain(), setLeast,
		plainMost-1, plainMost+1),
}

// TestAScaleWithLeastBelowMostValidates
//
//	tests: Scale.Validate
//	behaviour: a scale whose least value is below its most validates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_scale_with_least_below_most_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleWithLeastBelowMostValidates(t *testing.T) {
	acceptEach(t, rangePairs)
}

// TestAScaleWithLeastNotBelowMostIsRefused
//
//	tests: Scale.Validate
//	behaviour: a scale whose least value equals or exceeds its most is an ErrScale
//	anti-test of: TestAScaleWithLeastBelowMostValidates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_scale_with_least_not_below_most_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleWithLeastNotBelowMostIsRefused(t *testing.T) {
	refuseEach(t, rangePairs)
}

// The travels the travel pairs work, each picked by the cluster work,
// 2026-12-14, as the nearest to nought on either side.
const (
	forwardTravel = 1.0  // picked: the least whole travel that runs forward
	reverseTravel = -1.0 // picked: the least whole travel that runs back
	noTravel      = 0.0  // defined: no travel is nought
)

// travelPairs are even scales with travel either way, and the same with
// none.
var travelPairs = []pair{
	numberPair("travel forward", plain(), setTravel,
		forwardTravel, noTravel),
	numberPair("travel back", plain(), setTravel,
		reverseTravel, noTravel),
}

// TestAnEvenScaleWithTravelEitherWayValidates
//
//	tests: Scale.Validate
//	behaviour: an even scale validates with travel above or below nought
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.an_even_scale_with_travel_either_way_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEvenScaleWithTravelEitherWayValidates(t *testing.T) {
	acceptEach(t, travelPairs)
}

// TestAnEvenScaleWithNoTravelIsRefused
//
//	tests: Scale.Validate
//	behaviour: an even scale whose travel is nought is an ErrScale
//	anti-test of: TestAnEvenScaleWithTravelEitherWayValidates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.an_even_scale_with_no_travel_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEvenScaleWithNoTravelIsRefused(t *testing.T) {
	refuseEach(t, travelPairs)
}

// stopsPair is a pair that differs in the stops of the stopped scale.
func stopsPair(name string, good, bad []scale.Stop) pair {
	return pair{
		name: name,
		good: changed(stopped(), func(s *scale.Scale) { s.Stops = good }),
		bad:  changed(stopped(), func(s *scale.Scale) { s.Stops = bad }),
	}
}

// The values the stops pairs use, each picked by the cluster work,
// 2026-12-14, a whole number from the edge it tests.
const (
	justAboveKnee     = 26.0   // picked: the whole number after the knee
	farAboveKnee      = 50.0   // picked: between the knee and Most
	justBelowMost     = 99.0   // picked: one short of Most
	justAboveLeast    = 1.0    // picked: one past Least
	startBesideStops  = -135.0 // picked: the tachometer's, a usual Start
	travelBesideStops = 270.0  // picked: the tachometer's, a usual Travel
)

// stopsPairs are stopped scales that can be read, and the same with
// stops too few, out of order or misplaced, or with a Start or Travel
// set beside them.
var stopsPairs = []pair{
	stopsPair("only one stop",
		[]scale.Stop{
			{Value: stoppedLeast, At: -stoppedEnd},
			{Value: stoppedMost, At: stoppedEnd},
		},
		[]scale.Stop{{Value: stoppedLeast, At: -stoppedEnd}}),
	stopsPair("two stops of one value",
		[]scale.Stop{
			{Value: stoppedLeast, At: -stoppedEnd},
			{Value: stoppedKnee, At: stoppedKneeAt},
			{Value: justAboveKnee, At: 0},
			{Value: stoppedMost, At: stoppedEnd},
		},
		[]scale.Stop{
			{Value: stoppedLeast, At: -stoppedEnd},
			{Value: stoppedKnee, At: stoppedKneeAt},
			{Value: stoppedKnee, At: 0},
			{Value: stoppedMost, At: stoppedEnd},
		}),
	stopsPair("stops falling in value",
		[]scale.Stop{
			{Value: stoppedLeast, At: -stoppedEnd},
			{Value: stoppedKnee, At: stoppedKneeAt},
			{Value: farAboveKnee, At: 0},
			{Value: stoppedMost, At: stoppedEnd},
		},
		[]scale.Stop{
			{Value: stoppedLeast, At: -stoppedEnd},
			{Value: farAboveKnee, At: 0},
			{Value: stoppedKnee, At: stoppedKneeAt},
			{Value: stoppedMost, At: stoppedEnd},
		}),
	stopsPair("first stop above Least",
		stopsSpanning(stoppedEnd),
		[]scale.Stop{
			{Value: justAboveLeast, At: -stoppedEnd},
			{Value: stoppedKnee, At: stoppedKneeAt},
			{Value: stoppedMost, At: stoppedEnd},
		}),
	stopsPair("last stop below Most",
		stopsSpanning(stoppedEnd),
		[]scale.Stop{
			{Value: stoppedLeast, At: -stoppedEnd},
			{Value: stoppedKnee, At: stoppedKneeAt},
			{Value: justBelowMost, At: stoppedEnd},
		}),
	numberPair("Start beside stops", stopped(), setStart,
		0, startBesideStops),
	numberPair("Travel beside stops", stopped(), setTravel,
		0, travelBesideStops),
}

// TestStopsFromLeastToMostInRisingOrderValidate
//
//	tests: Scale.Validate
//	behaviour: two or more stops rising strictly from Least to Most validate with no Start or Travel
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.stops_from_least_to_most_in_rising_order_validate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestStopsFromLeastToMostInRisingOrderValidate(t *testing.T) {
	acceptEach(t, stopsPairs)
}

// TestStopsFewOutOfOrderOrMisplacedAreRefused
//
//	tests: Scale.Validate
//	behaviour: one stop, equal or falling stops, ends off Least or Most, or Start or Travel set, are refused
//	anti-test of: TestStopsFromLeastToMostInRisingOrderValidate
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.stops_few_out_of_order_or_misplaced_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestStopsFewOutOfOrderOrMisplacedAreRefused(t *testing.T) {
	refuseEach(t, stopsPairs)
}

// wrapperWith is the wrapping scale with one change made to it.
func wrapperWith(change func(*scale.Scale)) scale.Scale {
	return changed(wrapper(), change)
}

// The values the wrapping pairs use, each picked by the cluster work,
// 2026-12-14, as the plainest thing to put where nothing belongs.
const (
	wrapBelowNought = -60.0 // picked: a turn the wrong way, as long as Per
	wrapRangeMost   = 100.0 // picked: the plain scale's Most
	noPer           = 0.0   // defined: no Per is nought
)

// wrappingPairs are wrapping scales that can be read, and the same
// with a Per that is not above nought, or with a range, stops or bands.
var wrappingPairs = []pair{
	numberPair("Per below nought", wrapper(), setPer,
		wrapPer, wrapBelowNought),
	numberPair("Per nought", wrapper(), setPer, wrapPer, noPer),
	{
		name: "a wrapping scale with a range",
		good: wrapper(),
		bad: wrapperWith(func(s *scale.Scale) {
			s.Most = wrapRangeMost
		}),
	},
	{
		name: "a wrapping scale with stops",
		good: wrapper(),
		bad: wrapperWith(func(s *scale.Scale) {
			s.Stops = stopsSpanning(stoppedEnd)
		}),
	},
	{
		name: "a wrapping scale with bands",
		good: wrapper(),
		bad: wrapperWith(func(s *scale.Scale) {
			s.Bands = []scale.Band{{
				From: 0, To: wrapPer, Role: greenRole, Width: greenWidth,
			}}
		}),
	},
}

// TestAWrappingScaleWithOnlyPerValidates
//
//	tests: Scale.Validate
//	behaviour: a wrapping scale with Per above nought and no range, stops or bands validates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_wrapping_scale_with_only_per_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingScaleWithOnlyPerValidates(t *testing.T) {
	acceptEach(t, wrappingPairs)
}

// TestAWrappingScaleWithoutPerOrWithARangeIsRefused
//
//	tests: Scale.Validate
//	behaviour: Per not above nought, or a range, stops or bands beside Per, is an ErrScale
//	anti-test of: TestAWrappingScaleWithOnlyPerValidates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_wrapping_scale_without_per_or_with_a_range_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrappingScaleWithoutPerOrWithARangeIsRefused(t *testing.T) {
	refuseEach(t, wrappingPairs)
}

// The steps the step pairs use, each picked by the cluster work,
// 2026-12-14: nought is the plain scale's no ticks, and one below it is
// the nearest whole number that is wrong.
const (
	noStep    = 0.0  // defined: no step is nought
	belowStep = -1.0 // picked: the nearest whole number below nought
)

// stepPairs are scales with Major and Minor of nought or more, and the
// same with one below nought.
var stepPairs = []pair{
	numberPair("Major below nought", plain(), setMajor, noStep, belowStep),
	{
		name: "Minor below nought",
		good: changed(plain(), func(s *scale.Scale) { s.Minor = 0 }),
		bad:  changed(plain(), func(s *scale.Scale) { s.Minor = -1 }),
	},
}

// TestMajorAndMinorOfNoughtOrMoreValidate
//
//	tests: Scale.Validate
//	behaviour: a scale whose Major and Minor are nought, meaning no ticks, validates
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.major_and_minor_of_nought_or_more_validate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMajorAndMinorOfNoughtOrMoreValidate(t *testing.T) {
	acceptEach(t, stepPairs)
}

// TestMajorOrMinorBelowNoughtIsRefused
//
//	tests: Scale.Validate
//	behaviour: a scale whose Major or Minor is below nought is an ErrScale
//	anti-test of: TestMajorAndMinorOfNoughtOrMoreValidate
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.major_or_minor_below_nought_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestMajorOrMinorBelowNoughtIsRefused(t *testing.T) {
	refuseEach(t, stepPairs)
}

// The bands the band pairs work, each picked by the cluster work,
// 2026-12-14, inside the plain scale's range of nought to a hundred.
const (
	bandFrom  = 20.0 // picked: well inside the range
	bandTo    = 40.0 // picked: well inside the range, above bandFrom
	laterTo   = 60.0 // picked: a second band's end, above bandTo
	bandWidth = 2.0  // picked: a width above nought
	justShort = 39.0 // picked: one below bandTo
	justOver  = 41.0 // picked: one above bandTo
	overlapAt = 39.0 // picked: one below bandTo, so two bands share a unit
	insideAt  = 30.0 // picked: between bandFrom and bandTo
)

// bandOf is a green band of the given range and the usual width.
func bandOf(from, to float64) scale.Band {
	return scale.Band{From: from, To: to, Role: greenRole, Width: bandWidth}
}

// bandsPair is a pair that differs in the bands of the plain scale.
func bandsPair(name string, good, bad []scale.Band) pair {
	return pair{
		name: name,
		good: changed(plain(), func(s *scale.Scale) { s.Bands = good }),
		bad:  changed(plain(), func(s *scale.Scale) { s.Bands = bad }),
	}
}

// bandPairs are plain scales with bands that can be read, and the same
// with one band outside the range, backwards, unnamed, of width below
// nought, or overlapping another. A band that meets another at an end,
// or that runs the whole range, is the nearest good one.
var bandPairs = []pair{
	bandsPair("a band below Least",
		[]scale.Band{bandOf(plainLeast, bandTo)},
		[]scale.Band{bandOf(plainLeast-1, bandTo)}),
	bandsPair("a band above Most",
		[]scale.Band{bandOf(bandFrom, plainMost)},
		[]scale.Band{bandOf(bandFrom, plainMost+1)}),
	bandsPair("a band that begins where it ends",
		[]scale.Band{bandOf(justShort, bandTo)},
		[]scale.Band{bandOf(bandTo, bandTo)}),
	bandsPair("a band that begins after it ends",
		[]scale.Band{bandOf(justShort, bandTo)},
		[]scale.Band{bandOf(justOver, bandTo)}),
	bandsPair("a band of no role",
		[]scale.Band{bandOf(bandFrom, bandTo)},
		[]scale.Band{{From: bandFrom, To: bandTo, Width: bandWidth}}),
	bandsPair("a band of width below nought",
		[]scale.Band{{From: bandFrom, To: bandTo, Role: greenRole}},
		[]scale.Band{{From: bandFrom, To: bandTo, Role: greenRole,
			Width: -1}}),
	bandsPair("two bands that overlap",
		[]scale.Band{bandOf(bandFrom, bandTo), bandOf(bandTo, laterTo)},
		[]scale.Band{bandOf(bandFrom, bandTo), bandOf(overlapAt, laterTo)}),
	bandsPair("one band inside another",
		[]scale.Band{bandOf(bandFrom, bandTo), bandOf(bandTo, laterTo)},
		[]scale.Band{bandOf(bandFrom, laterTo), bandOf(insideAt, bandTo)}),
}

// TestBandsInsideTheRangeThatDoNotOverlapValidate
//
//	tests: Scale.Validate
//	behaviour: bands inside the range, even meeting at an end or spanning it all, validate
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.bands_inside_the_range_that_do_not_overlap_validate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestBandsInsideTheRangeThatDoNotOverlapValidate(t *testing.T) {
	acceptEach(t, bandPairs)
}

// TestABandOutsideBackwardsUnnamedOrOverlappingIsRefused
//
//	tests: Scale.Validate
//	behaviour: a band off the range, backwards, of no role, of negative width or overlapping is refused
//	anti-test of: TestBandsInsideTheRangeThatDoNotOverlapValidate
//	added: 2026-12-14
//
//	ft:id=cluster.scale.validate.a_band_outside_backwards_unnamed_or_overlapping_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABandOutsideBackwardsUnnamedOrOverlappingIsRefused(t *testing.T) {
	refuseEach(t, bandPairs)
}
