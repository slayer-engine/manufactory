// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package clock_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/clock"
	"github.com/slayer-engine/manufactory/cluster/signal"
)

// tolerance is how far a reading may be from the value worked by hand. It
// was picked by the cluster work, 2026-12-14: every value here is a sum of
// simple fractions, which float64 holds to about 1e-15, so 1e-9 is loose
// enough to be safe and far tighter than any mistake in the arithmetic.
const tolerance = 1e-9

// utc is a moment in UTC from its parts. The tests never read the wall
// clock, so every moment is made with it.
func utc(year int, month time.Month, day, hour, minute, second,
	nano int) time.Time {
	return time.Date(year, month, day, hour, minute, second, nano, time.UTC)
}

// onTheDay is a moment on Monday the 14th of December 2026, in UTC. The
// day was picked by the cluster work, 2026-12-14, because it is the day
// of writing and its weekday is worked out below.
func onTheDay(hour, minute, second int) time.Time {
	return utc(2026, time.December, 14, hour, minute, second, 0)
}

// readsAs stops the test when a signal does not read as wanted.
func readsAs(t *testing.T, label string, sig signal.Signal,
	at time.Duration, want float64) {
	t.Helper()
	got := sig.At(at)
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s at %v reads %v, want %v", label, at, got, want)
	}
}

// showsAs stops the test when a clock does not show the moment wanted.
func showsAs(t *testing.T, label string, clk clock.Clock,
	at time.Duration, want time.Time) {
	t.Helper()
	if got := clk.Shows(at); !got.Equal(want) {
		t.Errorf("%s shows %v at %v, want %v", label, got, at, want)
	}
}

// TestARateThatIsFiniteAndNotBelowNoughtIsAccepted
//
//	tests: Clock.Validate
//	behaviour: a finite rate of nought or more validates
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_rate_that_is_finite_and_not_below_nought_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARateThatIsFiniteAndNotBelowNoughtIsAccepted(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: nought, which is the rate
	// when none is given, a half, one, sixty, and negative nought, which
	// is equal to nought and so is not below it.
	rates := []float64{0, 0.5, 1, 60, math.Copysign(0, -1)}
	for _, rate := range rates {
		clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: rate}
		if err := clk.Validate(); err != nil {
			t.Errorf("rate %v was refused: %v", rate, err)
		}
	}
	// Picked by the cluster work, 2026-12-14: a stopped clock is still a
	// clock that can be read, so it validates too.
	stopped := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 1, Stopped: true}
	if err := stopped.Validate(); err != nil {
		t.Errorf("a stopped clock was refused: %v", err)
	}
}

// TestARateThatIsNotFiniteOrBelowNoughtIsRefused
//
//	tests: Clock.Validate
//	behaviour: each rate that is below nought or not finite is refused
//	anti-test of: TestARateThatIsFiniteAndNotBelowNoughtIsAccepted
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_rate_that_is_not_finite_or_below_nought_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARateThatIsNotFiniteOrBelowNoughtIsRefused(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: minus one, a rate a hair
	// below nought (the nearest bad rate to the good ones), not a number,
	// and both infinities.
	rates := []float64{-1, -1e-9, math.NaN(), math.Inf(1), math.Inf(-1)}
	for _, rate := range rates {
		clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: rate}
		err := clk.Validate()
		if err == nil {
			t.Errorf("rate %v was not refused", rate)
			continue
		}
		if !errors.Is(err, clock.ErrClock) {
			t.Errorf("rate %v: error %v is not ErrClock", rate, err)
		}
	}
}

// TestARateOfNoughtKeepsTimeLikeARateOfOne
//
//	tests: Clock.Shows
//	behaviour: a rate of nought gains one second for each scene second
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_rate_of_nought_keeps_time_like_a_rate_of_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARateOfNoughtKeepsTimeLikeARateOfOne(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: half past three, and ten
	// seconds of scene, which is a whole number of seconds so the sum
	// is exact. Rate nought is read as one, so 03:30:00 + 10 s = 03:30:10.
	clk := clock.Clock{Base: onTheDay(3, 30, 0)}
	scene := 10 * time.Second
	showsAs(t, "rate nought", clk, 0, onTheDay(3, 30, 0))
	showsAs(t, "rate nought", clk, scene, onTheDay(3, 30, 10))
}

// TestARateOfTwoDoesNotKeepTimeLikeARateOfNought
//
//	tests: Clock.Shows
//	behaviour: a rate other than nought is not read as one
//	anti-test of: TestARateOfNoughtKeepsTimeLikeARateOfOne
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_rate_of_two_does_not_keep_time_like_a_rate_of_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARateOfTwoDoesNotKeepTimeLikeARateOfNought(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: two and a half, the
	// nearest rates that are not one, with the same base and ten
	// seconds. 10 s by 2 = 20 s: 03:30:20. 10 s by 0.5 = 5 s: 03:30:05.
	scene := 10 * time.Second
	twice := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 2}
	half := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 0.5}
	showsAs(t, "rate two", twice, scene, onTheDay(3, 30, 20))
	showsAs(t, "rate half", half, scene, onTheDay(3, 30, 5))
}

// TestARateOfSixtyShowsAMinuteForEachSecond
//
//	tests: Clock.Shows
//	behaviour: at a rate of sixty a scene second shows a minute
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_rate_of_sixty_shows_a_minute_for_each_second
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARateOfSixtyShowsAMinuteForEachSecond(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: half past three, one
	// second and one minute of scene. 1 s by 60 = 60 s: 03:31:00.
	// 60 s by 60 = 3600 s, an hour: 04:30:00.
	clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 60}
	showsAs(t, "rate sixty", clk, time.Second, onTheDay(3, 31, 0))
	showsAs(t, "rate sixty", clk, time.Minute, onTheDay(4, 30, 0))
}

// TestARateOfFiftyNineShowsOneSecondLessThanSixty
//
//	tests: Clock.Shows
//	behaviour: a rate next to sixty does not show what sixty shows
//	anti-test of: TestARateOfSixtyShowsAMinuteForEachSecond
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_rate_of_fifty_nine_shows_one_second_less_than_sixty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARateOfFiftyNineShowsOneSecondLessThanSixty(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: fifty-nine, the rate next
	// to sixty. 1 s by 59 = 59 s: 03:30:59. 60 s by 59 = 3540 s, which
	// is 59 minutes: 04:29:00.
	clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 59}
	showsAs(t, "rate fifty-nine", clk, time.Second, onTheDay(3, 30, 59))
	showsAs(t, "rate fifty-nine", clk, time.Minute, onTheDay(4, 29, 0))
}

// TestAStoppedClockShowsItsBase
//
//	tests: Clock.Shows
//	behaviour: a stopped clock shows its base at any scene time
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_stopped_clock_shows_its_base
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStoppedClockShowsItsBase(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: a stopped clock at a rate
	// of sixty, and one with no rate, each read after a minute and an
	// hour of scene. Stopped means no running, so both show the base.
	base := onTheDay(3, 30, 0)
	fast := clock.Clock{Base: base, Rate: 60, Stopped: true}
	plain := clock.Clock{Base: base, Stopped: true}
	showsAs(t, "stopped at sixty", fast, time.Minute, base)
	showsAs(t, "stopped at nought", plain, time.Hour, base)
}

// TestTheSameClockNotStoppedRuns
//
//	tests: Clock.Shows
//	behaviour: the clock that is not stopped runs on from its base
//	anti-test of: TestAStoppedClockShowsItsBase
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_same_clock_not_stopped_runs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameClockNotStoppedRuns(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the clocks of the test
	// above with Stopped false. 1 min by 60 = 1 h: 04:30:00. With rate
	// nought read as one, 1 h of scene is 1 h: 04:30:00.
	base := onTheDay(3, 30, 0)
	fast := clock.Clock{Base: base, Rate: 60}
	plain := clock.Clock{Base: base}
	showsAs(t, "running at sixty", fast, time.Minute, onTheDay(4, 30, 0))
	showsAs(t, "running at nought", plain, time.Hour, onTheDay(4, 30, 0))
}

// TestAClockThatDoesNotValidateShowsItsBase
//
//	tests: Clock.Shows
//	behaviour: a clock with a rate that cannot be read shows its base
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_clock_that_does_not_validate_shows_its_base
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockThatDoesNotValidateShowsItsBase(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: minus one, not a number
	// and infinity, the three kinds of rate Validate refuses, with ten
	// seconds of scene. None of them runs, so each shows the base.
	base := onTheDay(3, 30, 0)
	for _, rate := range []float64{-1, math.NaN(), math.Inf(1)} {
		clk := clock.Clock{Base: base, Rate: rate}
		showsAs(t, "a bad rate", clk, 10*time.Second, base)
	}
}

// TestAClockThatValidatesIsNotHeldAtItsBase
//
//	tests: Clock.Shows
//	behaviour: the nearest rates that validate do move the clock
//	anti-test of: TestAClockThatDoesNotValidateShowsItsBase
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_clock_that_validates_is_not_held_at_its_base
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockThatValidatesIsNotHeldAtItsBase(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: one, and nought, the good
	// rates next to the bad one. 10 s by 1 = 10 s: 03:30:10, and nought
	// is read as one, so it is 03:30:10 too.
	for _, rate := range []float64{1, 0} {
		clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: rate}
		showsAs(t, "a good rate", clk, 10*time.Second,
			onTheDay(3, 30, 10))
	}
}

// TestTheHourHandMovesEvenlyThroughTheHour
//
//	tests: Clock.Hours
//	behaviour: half past three reads three and a half, evenly
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_hour_hand_moves_evenly_through_the_hour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheHourHandMovesEvenlyThroughTheHour(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: three o'clock and the
	// moments after it. 03:00:00 is 3. After 30 min: 3 + 30/60 = 3.5.
	// After 45 min: 3 + 45/60 = 3.75. A base of 03:30:36 is
	// 3 + 30/60 + 36/3600 = 3 + 0.5 + 0.01 = 3.51.
	hours := clock.Clock{Base: onTheDay(3, 0, 0)}.Hours()
	readsAs(t, "hours", hours, 0, 3)
	readsAs(t, "hours", hours, 30*time.Minute, 3.5)
	readsAs(t, "hours", hours, 45*time.Minute, 3.75)
	seconds := clock.Clock{Base: onTheDay(3, 30, 36)}.Hours()
	readsAs(t, "hours with seconds", seconds, 0, 3.51)
}

// TestTheHourHandReadsFromNoughtUpToTwelve
//
//	tests: Clock.Hours
//	behaviour: three in the afternoon is three and noon is nought
//	anti-test of: TestTheHourHandMovesEvenlyThroughTheHour
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_hour_hand_reads_from_nought_up_to_twelve
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheHourHandReadsFromNoughtUpToTwelve(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: 15:00 is three hours past
	// noon, so 15 - 12 = 3, not 15. Noon and midnight are twelve and
	// twenty-four hours, which are whole turns, so 0. 23:30 is 11.5.
	cases := []struct {
		hour, minute int
		want         float64
	}{{15, 0, 3}, {12, 0, 0}, {0, 0, 0}, {23, 30, 11.5}}
	for _, c := range cases {
		base := onTheDay(c.hour, c.minute, 0)
		hours := clock.Clock{Base: base}.Hours()
		readsAs(t, "hours", hours, 0, c.want)
	}
}

// TestTheMinuteHandMovesEvenlyWithTheSeconds
//
//	tests: Clock.Minutes
//	behaviour: ten minutes thirty seconds reads ten and a half
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_minute_hand_moves_evenly_with_the_seconds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMinuteHandMovesEvenlyWithTheSeconds(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: ten past ten and the
	// moments after it. 10:10:00 is 10. After 30 s: 10 + 30/60 = 10.5.
	// After 15 s: 10 + 15/60 = 10.25. Base 10:10:30 reads 10.5 at once.
	minutes := clock.Clock{Base: onTheDay(10, 10, 0)}.Minutes()
	readsAs(t, "minutes", minutes, 0, 10)
	readsAs(t, "minutes", minutes, 15*time.Second, 10.25)
	readsAs(t, "minutes", minutes, 30*time.Second, 10.5)
	late := clock.Clock{Base: onTheDay(10, 10, 30)}.Minutes()
	readsAs(t, "minutes at half", late, 0, 10.5)
}

// TestTheMinuteHandReadsFromNoughtUpToSixty
//
//	tests: Clock.Minutes
//	behaviour: the minute hand is nought on the hour, not sixty
//	anti-test of: TestTheMinuteHandMovesEvenlyWithTheSeconds
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_minute_hand_reads_from_nought_up_to_sixty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMinuteHandReadsFromNoughtUpToSixty(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: half a minute to eleven.
	// 10:59:30 is 59 + 30/60 = 59.5. 30 s on, it is 11:00:00, which is
	// nought minutes past. 15:00:00 is also nought, not fifteen.
	minutes := clock.Clock{Base: onTheDay(10, 59, 30)}.Minutes()
	readsAs(t, "minutes", minutes, 0, 59.5)
	readsAs(t, "minutes", minutes, 30*time.Second, 0)
	afternoon := clock.Clock{Base: onTheDay(15, 0, 0)}.Minutes()
	readsAs(t, "minutes at three", afternoon, 0, 0)
}

// TestASweepingSecondHandMovesEvenly
//
//	tests: Clock.Seconds
//	behaviour: a sweeping second hand reads fractions of a second
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_sweeping_second_hand_moves_evenly
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASweepingSecondHandMovesEvenly(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: ten past ten and ten
	// seconds. After 250 ms: 10 + 250/1000 = 10.25. After 500 ms:
	// 10 + 500/1000 = 10.5.
	seconds := clock.Clock{Base: onTheDay(10, 10, 10)}.Seconds(true)
	readsAs(t, "sweep", seconds, 0, 10)
	readsAs(t, "sweep", seconds, 250*time.Millisecond, 10.25)
	readsAs(t, "sweep", seconds, 500*time.Millisecond, 10.5)
}

// TestASweepingSecondHandReadsFromNoughtUpToSixty
//
//	tests: Clock.Seconds
//	behaviour: a sweeping hand goes round to nought, not on to sixty
//	anti-test of: TestASweepingSecondHandMovesEvenly
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_sweeping_second_hand_reads_from_nought_up_to_sixty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASweepingSecondHandReadsFromNoughtUpToSixty(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: half a second before the
	// minute, at 10:10:59.5. That reads 59 + 500/1000 = 59.5. 500 ms
	// later it is 10:11:00.0, which is nought.
	base := utc(2026, time.December, 14, 10, 10, 59, 500_000_000)
	seconds := clock.Clock{Base: base}.Seconds(true)
	readsAs(t, "sweep", seconds, 0, 59.5)
	readsAs(t, "sweep", seconds, 500*time.Millisecond, 0)
}

// TestAHandThatDoesNotSweepStandsOnTheWholeSecond
//
//	tests: Clock.Seconds
//	behaviour: a hand that does not sweep reads whole seconds only
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_hand_that_does_not_sweep_stands_on_the_whole_second
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHandThatDoesNotSweepStandsOnTheWholeSecond(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: ten past ten and ten
	// seconds. At 0 and 500 ms it stands on 10. At 1 s it is 10:10:11
	// and stands on 11.
	seconds := clock.Clock{Base: onTheDay(10, 10, 10)}.Seconds(false)
	readsAs(t, "steps", seconds, 0, 10)
	readsAs(t, "steps", seconds, 500*time.Millisecond, 10)
	readsAs(t, "steps", seconds, time.Second, 11)
}

// TestAHandThatDoesNotSweepHoldsUntilTheNextSecond
//
//	tests: Clock.Seconds
//	behaviour: a hand that does not sweep drops the fraction, not rounds
//	anti-test of: TestAHandThatDoesNotSweepStandsOnTheWholeSecond
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_hand_that_does_not_sweep_holds_until_the_next_second
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHandThatDoesNotSweepHoldsUntilTheNextSecond(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: 999 ms, one thousandth
	// short of the next second, is still 10, not 11. At 10:10:59.5 the
	// hand stands on 59, and 500 ms later, at 11:00.0, it is 0.
	seconds := clock.Clock{Base: onTheDay(10, 10, 10)}.Seconds(false)
	readsAs(t, "steps", seconds, 999*time.Millisecond, 10)
	base := utc(2026, time.December, 14, 10, 10, 59, 500_000_000)
	late := clock.Clock{Base: base}.Seconds(false)
	readsAs(t, "steps", late, 0, 59)
	readsAs(t, "steps", late, 500*time.Millisecond, 0)
}

// TestDigitalWithoutSecondsIsHourAndMinute
//
//	tests: Clock.Digital
//	behaviour: 13:30:05 is 1330 without seconds
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.digital_without_seconds_is_hour_and_minute
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDigitalWithoutSecondsIsHourAndMinute(
	t *testing.T) {
	// Picked by the cluster work, 2026-12-14: 13:30:05, the example in
	// the task. 13 * 100 + 30 = 1330. Seven past midnight, 00:07:00, is
	// 0 * 100 + 7 = 7. Five past nine, 09:05:00, is 9 * 100 + 5 = 905.
	cases := []struct {
		hour, minute, second int
		want                 float64
	}{{13, 30, 5, 1330}, {0, 7, 0, 7}, {9, 5, 0, 905}}
	for _, c := range cases {
		clk := clock.Clock{Base: onTheDay(c.hour, c.minute, c.second)}
		readsAs(t, "digital", clk.Digital(false), 0, c.want)
	}
}

// TestDigitalWithoutSecondsIgnoresTheSecondsUntilTheMinute
//
//	tests: Clock.Digital
//	behaviour: the digits hold until the minute turns
//	anti-test of: TestDigitalWithoutSecondsIsHourAndMinute
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.digital_without_seconds_ignores_the_seconds_until_the_minute
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDigitalWithoutSecondsIgnoresTheSecondsUntilTheMinute(
	t *testing.T) {
	// Picked by the cluster work, 2026-12-14: 13:30:59, a second before
	// the minute turns. It is 1330, not 1331 and not 133059. One second
	// on it is 13:31:00: 13 * 100 + 31 = 1331.
	digits := clock.Clock{Base: onTheDay(13, 30, 59)}.Digital(false)
	readsAs(t, "digital", digits, 0, 1330)
	readsAs(t, "digital", digits, time.Second, 1331)
}

// TestDigitalWithSecondsAddsTheSecondsAfterAHundredTimes
//
//	tests: Clock.Digital
//	behaviour: 13:30:05 is 133005 with seconds
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.digital_with_seconds_adds_the_seconds_after_a_hundred_times
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDigitalWithSecondsAddsTheSecondsAfterAHundredTimes(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: 13:30:05. The digits
	// without seconds are 1330, so 1330 * 100 + 5 = 133005. Seven
	// seconds past midnight, 00:00:07, is 0 * 100 + 7 = 7.
	with := clock.Clock{Base: onTheDay(13, 30, 5)}.Digital(true)
	readsAs(t, "digital", with, 0, 133005)
	early := clock.Clock{Base: onTheDay(0, 0, 7)}.Digital(true)
	readsAs(t, "digital", early, 0, 7)
}

// TestDigitalWithSecondsCarriesFromTheSecondsIntoTheMinute
//
//	tests: Clock.Digital
//	behaviour: with seconds the digits carry at sixty seconds
//	anti-test of: TestDigitalWithSecondsAddsTheSecondsAfterAHundredTimes
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.digital_with_seconds_carries_from_the_seconds_into_the_minute
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDigitalWithSecondsCarriesFromTheSecondsIntoTheMinute(
	t *testing.T) {
	// Picked by the cluster work, 2026-12-14: 13:30:59, then a second
	// on. 13:30:59 is 1330 * 100 + 59 = 133059. 13:31:00 is
	// 1331 * 100 + 0 = 133100, not 133060.
	digits := clock.Clock{Base: onTheDay(13, 30, 59)}.Digital(true)
	readsAs(t, "digital", digits, 0, 133059)
	readsAs(t, "digital", digits, time.Second, 133100)
}

// TestTheDayIsTheDayOfTheMonthFromOne
//
//	tests: Clock.Day
//	behaviour: the day reads as the day of the month, counted from one
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_day_is_the_day_of_the_month_from_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDayIsTheDayOfTheMonthFromOne(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the 14th of December,
	// which is day 14, and the 1st, which is day 1 and not nought.
	cases := []struct {
		date time.Time
		want float64
	}{{onTheDay(9, 0, 0), 14}, {utc(2026, time.December, 1, 9, 0, 0, 0), 1}}
	for _, c := range cases {
		readsAs(t, "day", clock.Clock{Base: c.date}.Day(), 0, c.want)
	}
}

// TestTheDayDoesNotCountPastTheMonthsEnd
//
//	tests: Clock.Day
//	behaviour: the day after the 31st is the 1st, not the 32nd
//	anti-test of: TestTheDayIsTheDayOfTheMonthFromOne
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_day_does_not_count_past_the_months_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheDayDoesNotCountPastTheMonthsEnd(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the last second of
	// December, 23:59:59 on the 31st, and the second after it, which is
	// the 1st of January: day 1.
	base := utc(2026, time.December, 31, 23, 59, 59, 0)
	day := clock.Clock{Base: base}.Day()
	readsAs(t, "day", day, 0, 31)
	readsAs(t, "day", day, time.Second, 1)
}

// TestTheWeekdayIsWorkedFromTheCalendar
//
//	tests: Clock.Weekday
//	behaviour: a known date reads its weekday, Sunday being nought
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_weekday_is_worked_from_the_calendar
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWeekdayIsWorkedFromTheCalendar(t *testing.T) {
	// Picked by the cluster work, 2026-12-14. The 1st of January 2026
	// was a Thursday: the 1st of January 2025 was a Wednesday, and 2025
	// has 365 days, which is 52 weeks and a day. The 14th of December
	// is day 348 of 2026, so 347 days on: 347 = 49 * 7 + 4, which is
	// Thursday + 4 = Monday, weekday 1. The 19th is Saturday, 6. The
	// 1st of January 2000 was a Saturday, 6, as the year 2000 began.
	cases := []struct {
		date time.Time
		want float64
	}{
		{onTheDay(9, 0, 0), 1},
		{utc(2026, time.December, 19, 9, 0, 0, 0), 6},
		{utc(2000, time.January, 1, 9, 0, 0, 0), 6},
	}
	for _, c := range cases {
		weekday := clock.Clock{Base: c.date}.Weekday()
		readsAs(t, "weekday", weekday, 0, c.want)
	}
}

// TestSundayIsNoughtAndTheWeekRollsOverAtMidnight
//
//	tests: Clock.Weekday
//	behaviour: Sunday reads nought, and Saturday midnight turns to it
//	anti-test of: TestTheWeekdayIsWorkedFromTheCalendar
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.sunday_is_nought_and_the_week_rolls_over_at_midnight
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSundayIsNoughtAndTheWeekRollsOverAtMidnight(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the 20th of December 2026
	// is six days after Monday the 14th, 1 + 6 = 7, which is a whole
	// week and so Sunday: 0, not 7. The 13th is the day before Monday,
	// Sunday too. Saturday the 19th at 23:59:59 reads 6, and a second
	// on it is Sunday, 0.
	sunday := utc(2026, time.December, 20, 9, 0, 0, 0)
	before := utc(2026, time.December, 13, 9, 0, 0, 0)
	readsAs(t, "weekday", clock.Clock{Base: sunday}.Weekday(), 0, 0)
	readsAs(t, "weekday", clock.Clock{Base: before}.Weekday(), 0, 0)
	edge := utc(2026, time.December, 19, 23, 59, 59, 0)
	weekday := clock.Clock{Base: edge}.Weekday()
	readsAs(t, "weekday", weekday, 0, 6)
	readsAs(t, "weekday", weekday, time.Second, 0)
}

// TestTheMonthIsTheMonthOfTheYearFromOne
//
//	tests: Clock.Month
//	behaviour: the month reads as the month of the year, from one
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_month_is_the_month_of_the_year_from_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMonthIsTheMonthOfTheYearFromOne(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: December is the twelfth
	// month, January the first (not nought), and June the sixth.
	cases := []struct {
		date time.Time
		want float64
	}{
		{onTheDay(9, 0, 0), 12},
		{utc(2026, time.January, 5, 9, 0, 0, 0), 1},
		{utc(2026, time.June, 30, 9, 0, 0, 0), 6},
	}
	for _, c := range cases {
		month := clock.Clock{Base: c.date}.Month()
		readsAs(t, "month", month, 0, c.want)
	}
}

// TestTheMonthDoesNotCountPastTheYearsEnd
//
//	tests: Clock.Month
//	behaviour: the month after December is January, not the thirteenth
//	anti-test of: TestTheMonthIsTheMonthOfTheYearFromOne
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.the_month_does_not_count_past_the_years_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMonthDoesNotCountPastTheYearsEnd(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the last second of 2026,
	// 23:59:59 on the 31st of December, which is month 12, and the
	// second after it, in January 2027, which is month 1.
	base := utc(2026, time.December, 31, 23, 59, 59, 0)
	month := clock.Clock{Base: base}.Month()
	readsAs(t, "month", month, 0, 12)
	readsAs(t, "month", month, time.Second, 1)
}

// TestAClockCrossesMidnightIntoTheNextDay
//
//	tests: Clock.Day, Clock.Weekday, Clock.Hours, Clock.Digital
//	behaviour: one second after 23:59:59 the date and the hands turn over
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_clock_crosses_midnight_into_the_next_day
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockCrossesMidnightIntoTheNextDay(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: Monday the 14th at
	// 23:59:59, read one second on, which is Tuesday the 15th at
	// 00:00:00. Day 15, weekday 2 (Monday is 1), hours 0 (24 is two
	// whole turns of twelve), minutes 0, digits 0 and 0.
	clk := clock.Clock{Base: onTheDay(23, 59, 59)}
	later := time.Second
	readsAs(t, "day", clk.Day(), later, 15)
	readsAs(t, "weekday", clk.Weekday(), later, 2)
	readsAs(t, "hours", clk.Hours(), later, 0)
	readsAs(t, "digital", clk.Digital(false), later, 0)
	readsAs(t, "digital with seconds", clk.Digital(true), later, 0)
}

// TestAClockHasNotCrossedMidnightASecondBefore
//
//	tests: Clock.Day, Clock.Weekday, Clock.Hours, Clock.Digital
//	behaviour: at 23:59:59 the date is still the day before
//	anti-test of: TestAClockCrossesMidnightIntoTheNextDay
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_clock_has_not_crossed_midnight_a_second_before
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockHasNotCrossedMidnightASecondBefore(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: Monday the 14th at
	// 23:59:59, read at the start. Day 14, weekday 1. Hours: 23:59:59 is
	// 11 hours after noon and 3599 s of the hour, so 11 + 3599/3600 =
	// 11.99972222. Digits: 23 * 100 + 59 = 2359, then 2359 * 100 + 59 =
	// 235959.
	clk := clock.Clock{Base: onTheDay(23, 59, 59)}
	const hours = 11 + 3599.0/3600.0
	readsAs(t, "day", clk.Day(), 0, 14)
	readsAs(t, "weekday", clk.Weekday(), 0, 1)
	readsAs(t, "hours", clk.Hours(), 0, hours)
	readsAs(t, "digital", clk.Digital(false), 0, 2359)
	readsAs(t, "digital with seconds", clk.Digital(true), 0, 235959)
}

// TestAClockCrossesAMonthsEndIntoTheNextMonth
//
//	tests: Clock.Day, Clock.Month
//	behaviour: past the last day of a short month the clock reads the 1st
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_clock_crosses_a_months_end_into_the_next_month
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockCrossesAMonthsEndIntoTheNextMonth(t *testing.T) {
	// Picked by the cluster work, 2026-12-14. February 2026 has 28 days
	// (2026 is not a leap year), so one second after 23:59:59 on the
	// 28th is the 1st of March: day 1, month 3. April has 30 days: at a
	// rate of sixty one scene second is 60 s, so 23:59:00 on the 30th
	// of April becomes 00:00:00 on the 1st of May: day 1, month 5.
	last := utc(2026, time.February, 28, 23, 59, 59, 0)
	february := clock.Clock{Base: last}
	readsAs(t, "day", february.Day(), time.Second, 1)
	readsAs(t, "month", february.Month(), time.Second, 3)
	april := clock.Clock{
		Base: utc(2026, time.April, 30, 23, 59, 0, 0), Rate: 60}
	readsAs(t, "day", april.Day(), time.Second, 1)
	readsAs(t, "month", april.Month(), time.Second, 5)
}

// TestAClockStaysInFebruaryOnTheTwentyNinthOfALeapYear
//
//	tests: Clock.Day, Clock.Month
//	behaviour: in a leap year the 28th of February is followed by the 29th
//	anti-test of: TestAClockCrossesAMonthsEndIntoTheNextMonth
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_clock_stays_in_february_on_the_twenty_ninth_of_a_leap_year
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClockStaysInFebruaryOnTheTwentyNinthOfALeapYear(t *testing.T) {
	// Picked by the cluster work, 2026-12-14. 2028 divides by 4 and is
	// not a century, so it is a leap year and February has 29 days. One
	// second after 23:59:59 on the 28th is the 29th: day 29, month 2.
	// One second after the 29th is the 1st of March: day 1, month 3.
	twentyEighth := utc(2028, time.February, 28, 23, 59, 59, 0)
	twentyNinth := utc(2028, time.February, 29, 23, 59, 59, 0)
	before := clock.Clock{Base: twentyEighth}
	after := clock.Clock{Base: twentyNinth}
	readsAs(t, "day", before.Day(), time.Second, 29)
	readsAs(t, "month", before.Month(), time.Second, 2)
	readsAs(t, "day", after.Day(), time.Second, 1)
	readsAs(t, "month", after.Month(), time.Second, 3)
}

// TestATimerReadsNoughtBeforeItIsStarted
//
//	tests: Clock.Timer
//	behaviour: a timer reads nought until its start, and at its start
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_timer_reads_nought_before_it_is_started
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimerReadsNoughtBeforeItIsStarted(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: a timer started at 10 s
	// of scene and stopped at 20 s, on a clock of rate one. Before the
	// start, at the scene's start, and at 10 s exactly, it has counted
	// (t - 10 s) at most, which is nought or below, so it reads 0.
	timer := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 1}.Timer(
		10*time.Second, 20*time.Second)
	readsAs(t, "timer", timer, -5*time.Second, 0)
	readsAs(t, "timer", timer, 0, 0)
	readsAs(t, "timer", timer, 10*time.Second, 0)
}

// TestATimerReadsAboveNoughtJustAfterItIsStarted
//
//	tests: Clock.Timer
//	behaviour: a timer has counted once it is past its start
//	anti-test of: TestATimerReadsNoughtBeforeItIsStarted
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_timer_reads_above_nought_just_after_it_is_started
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimerReadsAboveNoughtJustAfterItIsStarted(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the same timer, read just
	// past its start. At 10.5 s: (10.5 - 10) * 1 = 0.5. At 11 s:
	// (11 - 10) * 1 = 1.
	timer := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 1}.Timer(
		10*time.Second, 20*time.Second)
	readsAs(t, "timer", timer, 10*time.Second+500*time.Millisecond, 0.5)
	readsAs(t, "timer", timer, 11*time.Second, 1)
}

// TestATimerCountsAtTheClocksRate
//
//	tests: Clock.Timer
//	behaviour: a timer counts the clock's own seconds, not the scene's
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_timer_counts_at_the_clocks_rate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimerCountsAtTheClocksRate(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: a timer started at 10 s
	// and never stopped (a stop of 0 is before the start). At a rate of
	// sixty, at 12 s: (12 - 10) * 60 = 120. With no rate, which is one,
	// at 15 s: (15 - 10) * 1 = 5.
	fast := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 60}
	plain := clock.Clock{Base: onTheDay(3, 30, 0)}
	start := 10 * time.Second
	readsAs(t, "fast timer", fast.Timer(start, 0), 12*time.Second, 120)
	readsAs(t, "plain timer", plain.Timer(start, 0), 15*time.Second, 5)
}

// TestATimerOnAStoppedClockDoesNotCount
//
//	tests: Clock.Timer
//	behaviour: a stopped clock's timer stays at nought
//	anti-test of: TestATimerCountsAtTheClocksRate
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_timer_on_a_stopped_clock_does_not_count
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimerOnAStoppedClockDoesNotCount(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the fast clock of the test
	// above, with Stopped true. A stopped clock gains no seconds at all,
	// so the timer, which counts the clock's own seconds, reads 0 even
	// at 12 s, where the running clock reads 120.
	stopped := clock.Clock{
		Base: onTheDay(3, 30, 0), Rate: 60, Stopped: true}
	timer := stopped.Timer(10*time.Second, 0)
	readsAs(t, "stopped timer", timer, 12*time.Second, 0)
}

// TestATimerHoldsItsReadingAfterItIsStopped
//
//	tests: Clock.Timer
//	behaviour: from its stop a timer holds the reading it reached
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_timer_holds_its_reading_after_it_is_stopped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimerHoldsItsReadingAfterItIsStopped(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: a timer started at 10 s
	// and stopped at 20 s, on a clock of rate two. It reaches
	// (20 - 10) * 2 = 20 at the stop, and holds it at 25 s and at an
	// hour.
	timer := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 2}.Timer(
		10*time.Second, 20*time.Second)
	readsAs(t, "timer", timer, 20*time.Second, 20)
	readsAs(t, "timer", timer, 25*time.Second, 20)
	readsAs(t, "timer", timer, time.Hour, 20)
}

// TestATimerIsStillCountingJustBeforeItIsStopped
//
//	tests: Clock.Timer
//	behaviour: before its stop a timer is below the reading it holds
//	anti-test of: TestATimerHoldsItsReadingAfterItIsStopped
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_timer_is_still_counting_just_before_it_is_stopped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimerIsStillCountingJustBeforeItIsStopped(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: the same timer a second
	// before its stop, at 19 s: (19 - 10) * 2 = 18, and at 15 s:
	// (15 - 10) * 2 = 10. Both are below the 20 it holds.
	timer := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 2}.Timer(
		10*time.Second, 20*time.Second)
	readsAs(t, "timer", timer, 19*time.Second, 18)
	readsAs(t, "timer", timer, 15*time.Second, 10)
}

// TestAStopAtOrBeforeTheStartNeverStopsTheTimer
//
//	tests: Clock.Timer
//	behaviour: a stop at or before the start leaves the timer running
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_stop_at_or_before_the_start_never_stops_the_timer
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStopAtOrBeforeTheStartNeverStopsTheTimer(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: a rate of one and a start
	// at 10 s, with a stop at the start (10 s), before it (5 s) and at
	// nought. At 1000 s: (1000 - 10) = 990 for the first. At 100 s:
	// (100 - 10) = 90 for the other two.
	clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 1}
	start := 10 * time.Second
	readsAs(t, "stop at start", clk.Timer(start, start),
		1000*time.Second, 990)
	readsAs(t, "stop before start", clk.Timer(start, 5*time.Second),
		100*time.Second, 90)
	readsAs(t, "stop at nought", clk.Timer(start, 0), 100*time.Second, 90)
}

// TestAStopJustAfterTheStartDoesStopTheTimer
//
//	tests: Clock.Timer
//	behaviour: a stop one second after the start holds the timer
//	anti-test of: TestAStopAtOrBeforeTheStartNeverStopsTheTimer
//	added: 2026-12-14
//
//	ft:id=cluster.clock.clock.a_stop_just_after_the_start_does_stop_the_timer
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStopJustAfterTheStartDoesStopTheTimer(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: a start at 10 s and a stop
	// at 11 s, the nearest stop that is after the start. The timer
	// reaches (11 - 10) * 1 = 1 and holds it, at 100 s too.
	clk := clock.Clock{Base: onTheDay(3, 30, 0), Rate: 1}
	timer := clk.Timer(10*time.Second, 11*time.Second)
	readsAs(t, "timer", timer, 11*time.Second, 1)
	readsAs(t, "timer", timer, 100*time.Second, 1)
}
