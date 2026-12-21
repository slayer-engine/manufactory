// Package clock is a clock as signals. A clock in a scene keeps the
// scene's time, not the world's: it starts at a moment it is given and
// runs at a rate against the scene's own time. What it gives are
// signals, which hands and digits read as they read any other.
package clock

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// ErrClock is a clock that cannot be read: a rate that is not finite
// or is below nought. The error says so.
var ErrClock = errors.New("clock")

// Clock is the time a clock shows. Base is what it shows at the
// scene's start, and Rate is how many seconds it gains for each second
// of the scene: one keeps time, sixty shows an hour in a minute, and
// nought, the rate when none is given, is read as one. Stopped is a
// clock that does not run at all.
type Clock struct {
	Base    time.Time
	Rate    float64
	Stopped bool
}

// Validate is nil when the rate is finite and not below nought.
func (clock Clock) Validate() error {
	if math.IsNaN(clock.Rate) || math.IsInf(clock.Rate, 0) {
		return fmt.Errorf("%w: rate %v is not a finite number",
			ErrClock, clock.Rate)
	}
	if clock.Rate < 0 {
		return fmt.Errorf("%w: rate %v is below nought",
			ErrClock, clock.Rate)
	}
	return nil
}

// Shows is the moment the clock shows at a scene time: Base plus the
// scene time by the rate. A stopped clock, or one that does not
// validate, shows Base.
func (clock Clock) Shows(t time.Duration) time.Time {
	if !clock.runs() {
		return clock.Base
	}
	gained := time.Duration(float64(t) * clock.rate())
	return clock.Base.Add(gained)
}

// Hours is the hour hand's reading, from nought up to twelve, moving
// evenly: half past three is three and a half. Noon and midnight read
// nought, so three in the afternoon is three.
func (clock Clock) Hours() signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		whole := float64(moment.Hour() % hoursOnFace)
		return whole + secondsIntoHour(moment)/secondsInHour
	}}
}

// Minutes is the minute hand's reading, from nought up to sixty,
// moving evenly with the seconds. It reads nought on the hour, not
// sixty.
func (clock Clock) Minutes() signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		minutes := secondsIntoMinute(moment) / secondsInMinute
		return float64(moment.Minute()) + minutes
	}}
}

// Seconds is the second hand's reading, from nought up to sixty. A
// sweeping hand moves evenly; one that does not sweep stands on each
// whole second until the next. Either reads nought, not sixty, as the
// minute turns.
func (clock Clock) Seconds(sweep bool) signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		if sweep {
			return secondsIntoMinute(moment)
		}
		return float64(moment.Second())
	}}
}

// Digital is the time as a number a row of digits can write: the hour
// of a day of twenty-four times a hundred, plus the minute, so half
// past one in the afternoon is 1330. With seconds it is that times a
// hundred, plus the second: 133000.
func (clock Clock) Digital(seconds bool) signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		digits := moment.Hour()*digitsPerPlace + moment.Minute()
		if seconds {
			digits = digits*digitsPerPlace + moment.Second()
		}
		return float64(digits)
	}}
}

// Day is the day of the month, from one.
func (clock Clock) Day() signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		return float64(moment.Day())
	}}
}

// Weekday is the day of the week, from nought for Sunday to six.
func (clock Clock) Weekday() signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		return float64(moment.Weekday())
	}}
}

// Month is the month of the year, from one.
func (clock Clock) Month() signal.Signal {
	return reading{clock, func(moment time.Time) float64 {
		return float64(moment.Month())
	}}
}

// Timer is a stopwatch's reading in seconds of the clock's own time:
// nought until the scene time it is started at, then counting up at
// the clock's rate, and holding from the scene time it is stopped at.
// A stop at or before the start is a timer that never stops. A stopped
// clock, or one that does not validate, has a timer that reads nought.
func (clock Clock) Timer(start, stop time.Duration) signal.Signal {
	return timer{clock, start, stop}
}

// The numbers the readings are made of.
const (
	hoursOnFace     = 12     // defined: hours on a clock face
	digitsPerPlace  = 100    // defined: two decimal digits to a place
	secondsInMinute = 60.0   // defined: seconds in a minute
	secondsInHour   = 3600.0 // defined: seconds in an hour
)

// rate is the clock's rate, with nought read as one.
func (clock Clock) rate() float64 {
	if clock.Rate == 0 {
		return 1
	}
	return clock.Rate
}

// runs is whether the clock moves at all: not stopped, and a rate that
// validates.
func (clock Clock) runs() bool {
	return !clock.Stopped && clock.Validate() == nil
}

// secondsIntoMinute is the seconds of a moment past its minute, with
// the fraction of a second.
func secondsIntoMinute(moment time.Time) float64 {
	return float64(moment.Second()) +
		float64(moment.Nanosecond())/float64(time.Second)
}

// secondsIntoHour is the seconds of a moment past its hour.
func secondsIntoHour(moment time.Time) float64 {
	minutes := float64(moment.Minute()) * secondsInMinute
	return minutes + secondsIntoMinute(moment)
}

// reading is a signal that is a number made of the moment a clock
// shows at a scene time.
type reading struct {
	clock Clock
	of    func(moment time.Time) float64
}

// At is the reading of the moment the clock shows at t.
func (r reading) At(t time.Duration) float64 {
	return r.of(r.clock.Shows(t))
}

// timer is a stopwatch on a clock, started and stopped at scene times.
type timer struct {
	clock       Clock
	start, stop time.Duration
}

// At is the seconds of the clock's own time counted from the start,
// held from the stop.
func (w timer) At(t time.Duration) float64 {
	if !w.clock.runs() || t <= w.start {
		return 0
	}
	if w.stop > w.start && t > w.stop {
		t = w.stop
	}
	return (t - w.start).Seconds() * w.clock.rate()
}
