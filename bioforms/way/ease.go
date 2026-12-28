package way

import "math"

// How a course is kept: a row a small step of time apart, worked out once from
// the author's numbers alone, and read at any moment after. Chosen: ten rows a
// frame of film, and enough either side to read what trails behind in.
const (
	TableStep = 1. / 240 // seconds between rows
	LeadIn    = 1.5      // seconds of rows before nought
	LeadOut   = 2.5      // seconds of rows past the last thing said
)

// Rows is how many rows a course of so many seconds is kept in.
func Rows(seconds float64) int {
	return int((LeadIn+seconds+LeadOut)/TableStep) + 1
}

// Second is the moment of a row.
func Second(row int) float64 { return float64(row)*TableStep - LeadIn }

// eager is how quickly a number follows its leg, per second. Chosen: a leg's
// numbers are reached in about a second, as an animal takes them up, never at
// a stroke.
const eager = 4.0

// Follower is a number that goes to what it is asked for without a jump in
// itself or in how fast it changes.
type Follower struct{ Value, Rate float64 }

// Follow takes the number one step nearer what is asked.
func (now *Follower) Follow(asked, step float64) {
	pull := eager*eager*(asked-now.Value) - 2*eager*now.Rate
	now.Rate += pull * step
	now.Value += now.Rate * step
}

// Ease runs from nought at from to one at to, with no jump in its speed or
// in its quickening at either end.
func Ease(from, to, at float64) float64 {
	t := math.Min(math.Max((at-from)/(to-from), 0), 1)
	return t * t * t * (t*(6*t-15) + 10)
}

// Swell is one at its middle and nought a reach either side, smooth.
func Swell(middle, reach, at float64) float64 {
	u := (at - middle) / reach
	left := math.Max(1-u*u, 0)
	return left * left * left
}

// Span is a stretch between two seconds.
type Span struct{ From, To float64 }

// During is one inside the span and nought outside, eased over edge before
// each end is reached from outside.
func (one Span) During(at, edge float64) float64 {
	return Ease(one.From-edge, one.From, at) * (1 - Ease(one.To, one.To+edge, at))
}

// NearTurn is the angle, with as many whole turns as bring it nearest beside.
func NearTurn(angle, beside float64) float64 {
	return angle + 2*math.Pi*math.Round((beside-angle)/(2*math.Pi))
}
