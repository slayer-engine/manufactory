// Package signal is numbers that change with time: an engine's speed,
// a tank's level, a craft's heading. A gauge shows a signal. A signal
// is asked what it is at a time, and answers from that time alone, so
// any frame of a film can be drawn without drawing the ones before it.
//
// Time is the scene's own, counted from its start. A signal has a
// value at every time, before the start included.
package signal

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/slayer-engine/scrith/maths/noise"
)

// ErrSignal is a signal that cannot be read: a table with no points, a
// lag with no time to settle in, a number that is not finite. The
// error says which.
var ErrSignal = errors.New("signal")

// Signal is a number that may change with time.
type Signal interface {
	At(t time.Duration) float64
}

// Const is a signal that is the same at every time.
type Const float64

// At is the constant, whatever the time.
func (value Const) At(time.Duration) float64 {
	return float64(value)
}

// Ramp runs evenly from one value to another: From until Start, To
// from Start and Over on, and the straight line between. With no Over
// it steps from From to To at Start.
type Ramp struct {
	From, To    float64
	Start, Over time.Duration
}

// Validate is nil when both values are finite and Over is not below
// nought.
func (ramp Ramp) Validate() error {
	if err := needFinite("Ramp From", ramp.From); err != nil {
		return err
	}
	if err := needFinite("Ramp To", ramp.To); err != nil {
		return err
	}
	if ramp.Over < 0 {
		return fmt.Errorf("%w: Ramp Over is %v, "+
			"below nought", ErrSignal,
			ramp.Over)
	}
	return nil
}

// At is the ramp's value at a time.
func (ramp Ramp) At(t time.Duration) float64 {
	if t < ramp.Start {
		return ramp.From
	}
	gone := t - ramp.Start
	if gone >= ramp.Over {
		return ramp.To
	}
	return ramp.From +
		(ramp.To-ramp.From)*(float64(gone)/float64(ramp.Over))
}

// Table is a signal through recorded points, as a log of a run is:
// straight lines from each point to the next, the first value before
// the first time and the last value after the last.
type Table struct {
	Times  []time.Duration
	Values []float64
}

// Validate is nil when there is at least one point, as many times as
// values, the times strictly rising and every value finite.
func (table Table) Validate() error {
	if len(table.Times) == 0 {
		return fmt.Errorf("%w: Table has no points", ErrSignal)
	}
	if len(table.Times) != len(table.Values) {
		return fmt.Errorf("%w: Table has %d Times "+
			"but %d Values", ErrSignal,
			len(table.Times), len(table.Values))
	}
	for i, at := range table.Times {
		if i > 0 && at <= table.Times[i-1] {
			return fmt.Errorf("%w: Table Times[%d] is %v, "+
				"not after %v",
				ErrSignal, i, at, table.Times[i-1])
		}
	}
	for i, value := range table.Values {
		field := fmt.Sprintf("Table Values[%d]", i)
		if err := needFinite(field, value); err != nil {
			return err
		}
	}
	return nil
}

// At is the table's value at a time. A table that does not validate
// is nought at every time.
func (table Table) At(t time.Duration) float64 {
	if table.Validate() != nil {
		return 0
	}
	last := len(table.Times) - 1
	if t <= table.Times[0] {
		return table.Values[0]
	}
	if t >= table.Times[last] {
		return table.Values[last]
	}
	// Times[after-1] <= t < Times[after], and after is at least 1 here.
	after := sort.Search(len(table.Times), func(i int) bool {
		return table.Times[i] > t
	})
	from, to := table.Times[after-1], table.Times[after]
	along := float64(t-from) / float64(to-from)
	return table.Values[after-1] +
		(table.Values[after]-table.Values[after-1])*along
}

// Map is another signal scaled, then moved, then, when Clamp is set,
// held between Least and Most.
type Map struct {
	Of            Signal
	Scale, Offset float64
	Least, Most   float64
	Clamp         bool
}

// Validate is nil when there is a signal to map, the scale and offset
// are finite, and, when clamping, the bounds are finite with Least not
// above Most.
func (mapped Map) Validate() error {
	if mapped.Of == nil {
		return fmt.Errorf("%w: Map has no signal to map (Of is nil)",
			ErrSignal)
	}
	if err := needFinite("Map Scale", mapped.Scale); err != nil {
		return err
	}
	if err := needFinite("Map Offset", mapped.Offset); err != nil {
		return err
	}
	if !mapped.Clamp {
		return nil
	}
	if err := needFinite("Map Least", mapped.Least); err != nil {
		return err
	}
	if err := needFinite("Map Most", mapped.Most); err != nil {
		return err
	}
	if mapped.Least > mapped.Most {
		return fmt.Errorf("%w: Map Least %v is above "+
			"Most %v", ErrSignal,
			mapped.Least, mapped.Most)
	}
	return nil
}

// At is the mapped signal's value at a time: the other's value times
// the scale, plus the offset, then clamped when asked. A map with no
// signal is nought.
func (mapped Map) At(t time.Duration) float64 {
	if mapped.Of == nil {
		return 0
	}
	value := mapped.Of.At(t)*mapped.Scale + mapped.Offset
	if mapped.Clamp {
		value = math.Max(mapped.Least, math.Min(mapped.Most, value))
	}
	return value
}

// Sum is signals added together: a reading and the flutter on it.
type Sum []Signal

// Validate is nil when there is at least one signal and none is nil.
func (sum Sum) Validate() error {
	if len(sum) == 0 {
		return fmt.Errorf("%w: Sum has no signals", ErrSignal)
	}
	for i, member := range sum {
		if member == nil {
			return fmt.Errorf("%w: Sum member %d is nil",
				ErrSignal, i)
		}
	}
	return nil
}

// At is the signals' values at a time, added. A nil signal adds
// nought.
func (sum Sum) At(t time.Duration) float64 {
	total := 0.0
	for _, member := range sum {
		total += read(member, t)
	}
	return total
}

// Wobble is a small seeded unsteadiness about nought: a needle's
// flutter, a lamp's flicker. It is smooth, never further from nought
// than its amplitude, changes about Hz times a second, and is the same
// every time for the same seed and time. Two seeds give two wobbles.
//
// It takes a fresh seeded number at each whole multiple of the period,
// one over Hz, each between the amplitude below nought and the
// amplitude above, and eases from each to the next by smoothstep.
// The seeded number for a period is scrith's hash of the seed and the
// period's number, counted down through the periods before the start.
type Wobble struct {
	Amplitude float64
	Hz        float64
	Seed      uint64
}

// Validate is nil when the amplitude is finite and not below nought
// and Hz is finite and above nought.
func (wobble Wobble) Validate() error {
	if err := needFinite("Wobble Amplitude", wobble.Amplitude); err != nil {
		return err
	}
	if wobble.Amplitude < 0 {
		return fmt.Errorf("%w: Wobble Amplitude is %v, below nought",
			ErrSignal, wobble.Amplitude)
	}
	if err := needFinite("Wobble Hz", wobble.Hz); err != nil {
		return err
	}
	if wobble.Hz <= 0 {
		return fmt.Errorf("%w: Wobble Hz is %v, "+
			"not above nought", ErrSignal,
			wobble.Hz)
	}
	return nil
}

// At is the wobble at a time. A wobble that does not validate is
// nought at every time.
func (wobble Wobble) At(t time.Duration) float64 {
	if wobble.Validate() != nil {
		return 0
	}
	period, along := wobble.place(t)
	from := wobble.seeded(period)
	to := wobble.seeded(period + 1)
	eased := along * along * (easeCubic - easeSquare*along)
	value := from + (to-from)*eased
	return math.Max(-wobble.Amplitude, math.Min(wobble.Amplitude, value))
}

// Lag is another signal seen through a first-order lag, as a damped
// needle follows what it reads: it closes on the other signal at a
// rate set by Tau, the time in which it covers all but 1/e of a step.
//
// It is worked out afresh at every asking, by stepping from Start,
// where it equals the other signal, to the time asked, in steps of
// Step. At each step it moves toward the other signal's value at the
// step's end by the exact share for a step that long, one less e to
// the power of minus the step over Tau. Before Start it equals the
// other signal.
//
// When the time asked is not a whole number of steps past Start, the
// last step is shorter, with the exact share for its own length. A step
// is never shorter than a nanosecond. A stretch that would take more
// than a million steps is taken in a million equal steps instead, each
// with the exact share for its own length.
type Lag struct {
	Of    Signal
	Tau   time.Duration
	Start time.Duration
	Step  time.Duration // nought is a tenth of Tau
}

// Validate is nil when there is a signal to follow, Tau is above
// nought and Step is not below nought.
func (lag Lag) Validate() error {
	if lag.Of == nil {
		return fmt.Errorf("%w: Lag has no signal to follow (Of is nil)",
			ErrSignal)
	}
	if lag.Tau <= 0 {
		return fmt.Errorf("%w: Lag Tau is %v, "+
			"not above nought", ErrSignal,
			lag.Tau)
	}
	if lag.Step < 0 {
		return fmt.Errorf("%w: Lag Step is %v, below nought", ErrSignal,
			lag.Step)
	}
	return nil
}

// At is the lagged value at a time. A lag that does not validate is
// nought at every time.
func (lag Lag) At(t time.Duration) float64 {
	if lag.Validate() != nil {
		return 0
	}
	if t <= lag.Start {
		return lag.Of.At(t)
	}
	span := t - lag.Start
	step := lag.stepLength()
	count := int64(span / step)
	if span%step != 0 {
		count++
	}
	capped := count > maxSteps
	if capped {
		count = maxSteps
	}
	value := lag.Of.At(lag.Start)
	before := lag.Start
	for k := int64(1); k <= count; k++ {
		end := t
		switch {
		case k == count:
		case capped:
			end = lag.Start +
				time.Duration(float64(span)*float64(k)/
					float64(count))
		default:
			end = lag.Start + time.Duration(k)*step
		}
		share := -math.Expm1(-float64(end-before) / float64(lag.Tau))
		value += (lag.Of.At(end) - value) * share
		before = end
	}
	return value
}

// Attitude is which way a craft points, in degrees: Pitch with the
// nose up above nought, Roll with the right side down above nought,
// Heading from nought at north clockwise to 360, the angle of attack
// AoA and the sideslip Slip.
type Attitude struct {
	Pitch, Roll, Heading, AoA, Slip float64
}

// AttitudeSignal is an attitude that may change with time.
type AttitudeSignal interface {
	At(t time.Duration) Attitude
}

// Posed is an attitude made of five signals, one for each part. A
// part with no signal is nought.
type Posed struct {
	Pitch, Roll, Heading, AoA, Slip Signal
}

// At is the attitude at a time, each part from its own signal.
func (posed Posed) At(t time.Duration) Attitude {
	return Attitude{
		Pitch:   read(posed.Pitch, t),
		Roll:    read(posed.Roll, t),
		Heading: read(posed.Heading, t),
		AoA:     read(posed.AoA, t),
		Slip:    read(posed.Slip, t),
	}
}

// The numbers the bodies above count in.
const (
	// maxSteps is the most steps a lag takes to reach a time. Picked by
	// the cluster work, 2026-12-14: a million steps is under a second of
	// work, and a longer stretch loses nothing worth having by being
	// taken in a million equal parts instead.
	maxSteps = 1_000_000

	// stepsInTau is how many default steps a Tau holds. Defined by the
	// Lag doc: nought is a tenth of Tau.
	stepsInTau = 10

	// leastStep is the shortest step a lag takes. Picked by the cluster
	// work, 2026-12-14: a nanosecond is the finest time a Duration
	// holds, and a step of nought would never reach the time asked.
	leastStep = time.Nanosecond

	// easeCubic and easeSquare are the 3 and the 2 of smoothstep,
	// 3x^2 - 2x^3 = x^2 * (3 - 2x). Defined by smoothstep.
	easeCubic  = 3.0
	easeSquare = 2.0

	// jump is the width of the seeded numbers' range as a multiple of
	// the amplitude: from minus one amplitude to plus one. Defined by the
	// Wobble doc.
	jump = 2.0

	// farPeriod is the greatest period number a wobble counts to. Picked
	// by the cluster work, 2026-12-14: 2^62 is far past any film, past
	// the point where a float64 has a fraction, and leaves room in an
	// int64 to add one.
	farPeriod = float64(1 << 62)
)

// needFinite is nil when the value is finite, and otherwise an error
// that wraps ErrSignal and says which field it is and what it holds.
func needFinite(field string, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("%w: %s is %v, not finite", ErrSignal, field,
			value)
	}
	return nil
}

// read is a signal's value at a time, or nought for no signal.
func read(sig Signal, t time.Duration) float64 {
	if sig == nil {
		return 0
	}
	return sig.At(t)
}

// place is the number of the period a time falls in, counted from the
// scene's start and taken toward minus infinity, and how far along that
// period the time is, from nought up to one. A time so far out that the
// number would not fit is put at the edge, along nought.
func (wobble Wobble) place(t time.Duration) (period int64, along float64) {
	phase := t.Seconds() * wobble.Hz
	whole := math.Floor(phase)
	if math.IsNaN(whole) || math.Abs(whole) >= farPeriod {
		return int64(math.Copysign(farPeriod, phase)), 0
	}
	return int64(whole), phase - whole
}

// seeded is the wobble's number for a period, between minus the
// amplitude and plus it. The hash is from nought up to one.
func (wobble Wobble) seeded(period int64) float64 {
	return wobble.Amplitude * (jump*noise.Hash(wobble.Seed, period) - 1)
}

// stepLength is the lag's step: its Step, or a tenth of Tau when that is
// nought, and never shorter than leastStep.
func (lag Lag) stepLength() time.Duration {
	step := lag.Step
	if step == 0 {
		step = lag.Tau / stepsInTau
	}
	return max(step, leastStep)
}
