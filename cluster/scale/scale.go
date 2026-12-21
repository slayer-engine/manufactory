// Package scale is how a gauge reads a number: where on its dial or
// its tape a value falls, which ticks and numerals mark it, and which
// colour a value is in, as a tachometer's red line begins at a speed.
//
// Angles are degrees, nought at twelve o'clock and growing clockwise.
// Lengths are millimetres. A scale knows nothing of time or signals;
// it turns one number into a place.
package scale

import (
	"errors"
	"fmt"
	"math"
)

// ErrScale is a scale that cannot be read: its least value not below
// its most, no travel, stops out of order. The error says which.
var ErrScale = errors.New("scale")

// Stop is one place on a scale that does not run evenly: a value, and
// where it falls along the scale's travel, in degrees for a dial or
// millimetres for a tape.
type Stop struct {
	Value float64 `yaml:"value,omitempty"`
	At    float64 `yaml:"at,omitempty"`
}

// Band is a range of values painted in a colour role: a green arc, a
// yellow arc, a red line. It runs from a value up to, and not
// including, another. Width is how wide the paint is across the scale,
// in millimetres.
type Band struct {
	From  float64 `yaml:"from,omitempty"`
	To    float64 `yaml:"to,omitempty"`
	Role  string  `yaml:"role,omitempty"`
	Width float64 `yaml:"width,omitempty"`
}

// Scale is the range a gauge reads and where it puts it.
//
// A scale that runs evenly puts Least at Start and Most at Start plus
// Travel, and values between in proportion. Travel may be below nought
// to run the other way. A scale with Stops runs in straight pieces
// from each stop to the next, and Start and Travel must be nought.
//
// A scale that wraps, for a hand that goes round and round, has Per:
// the value of one full turn. It then has no Least, Most, Stops or
// Bands, and a value falls at Start plus 360 degrees for each Per.
type Scale struct {
	Least float64 `yaml:"least,omitempty"`
	Most  float64 `yaml:"most,omitempty"`
	Start float64 `yaml:"start,omitempty"` // where Least falls
	// how far it is from Least to Most
	Travel float64 `yaml:"travel,omitempty"`
	// an uneven scale's places, by rising value
	Stops []Stop `yaml:"stops,omitempty"`
	// the value of a full turn, for a wrapping hand
	Per float64 `yaml:"per,omitempty"`
	// the value from one numbered tick to the next
	Major float64 `yaml:"major,omitempty"`
	// how many parts minor ticks cut a major step in
	Minor int    `yaml:"minor,omitempty"`
	Units string `yaml:"units,omitempty"`
	// how numerals are written, as fmt writes a float64
	Format string `yaml:"format,omitempty"`
	Bands  []Band `yaml:"bands,omitempty"`
}

// fullTurn is the degrees in a full turn. Defined.
const fullTurn = 360.0

// tickSlop is how far, as a share of a major step, a step may fall
// short of Most through rounding and still count as landing on it.
// Picked: a thousand-millionth of a step is far above the rounding of a
// few additions and far below any step a gauge would print.
const tickSlop = 1e-9

// defaultFormat writes a numeral when a scale has no Format. Picked:
// fmt's own plainest way to write a float64.
const defaultFormat = "%g"

// number is a named number, for saying which one is wrong.
type number struct {
	field string
	value float64
}

// notFinite is the first of the numbers that is not finite, and whether
// there is one.
func notFinite(numbers []number) (number, bool) {
	for _, each := range numbers {
		if math.IsNaN(each.value) || math.IsInf(each.value, 0) {
			return each, true
		}
	}
	return number{}, false
}

// Validate is nil for a scale that can be read. Otherwise it is an
// ErrScale saying what is wrong.
//
// What is wrong is a number that is not finite; Least not below Most;
// no Travel on an even scale; fewer than two stops, stops not strictly
// rising in value, a first stop that is not Least or a last that is not
// Most, or Start or Travel set beside stops.
//
// Also wrong is a wrapping scale with Per not above nought or with a
// range, stops or bands; Major or Minor below nought; a band outside the
// range, from not below to, of no role or of width below nought, or
// overlapping another.
//
// A band may run from Least to Most, and two bands that meet at an end do
// not overlap.
func (scale Scale) Validate() error {
	if err := scale.checkFinite(); err != nil {
		return err
	}
	if scale.Per < 0 {
		return fmt.Errorf("%w: Per is %v, which is below nought",
			ErrScale, scale.Per)
	}
	if scale.Major < 0 {
		return fmt.Errorf("%w: Major is %v, which is below nought",
			ErrScale, scale.Major)
	}
	if scale.Minor < 0 {
		return fmt.Errorf("%w: Minor is %d, which is below nought",
			ErrScale, scale.Minor)
	}
	if scale.Per > 0 {
		return scale.checkWrapping()
	}
	if !(scale.Least < scale.Most) {
		return fmt.Errorf("%w: Least %v is not below Most %v",
			ErrScale, scale.Least, scale.Most)
	}
	if len(scale.Stops) > 0 {
		if err := scale.checkStops(); err != nil {
			return err
		}
	} else if scale.Travel == 0 {
		return fmt.Errorf("%w: Travel is nought on an even scale",
			ErrScale)
	}
	return scale.checkBands()
}

// checkFinite is an ErrScale for the first number of the scale that is
// not finite, and otherwise nil.
func (scale Scale) checkFinite() error {
	numbers := []number{
		{"Least", scale.Least}, {"Most", scale.Most},
		{"Start", scale.Start}, {"Travel", scale.Travel},
		{"Per", scale.Per}, {"Major", scale.Major},
	}
	for i, stop := range scale.Stops {
		numbers = append(numbers,
			number{fmt.Sprintf("Stops[%d].Value", i), stop.Value},
			number{fmt.Sprintf("Stops[%d].At", i), stop.At})
	}
	for i, band := range scale.Bands {
		numbers = append(numbers,
			number{fmt.Sprintf("Bands[%d].From", i), band.From},
			number{fmt.Sprintf("Bands[%d].To", i), band.To},
			number{fmt.Sprintf("Bands[%d].Width", i), band.Width})
	}
	if bad, found := notFinite(numbers); found {
		return fmt.Errorf("%w: %s is %v, which is not finite",
			ErrScale, bad.field, bad.value)
	}
	return nil
}

// checkWrapping is an ErrScale for a wrapping scale that has a range,
// stops or bands, and otherwise nil.
func (scale Scale) checkWrapping() error {
	switch {
	case scale.Least != 0 || scale.Most != 0:
		return fmt.Errorf("%w: a wrapping scale has a range, %v to %v",
			ErrScale, scale.Least, scale.Most)
	case len(scale.Stops) > 0:
		return fmt.Errorf("%w: a wrapping scale has %d stops",
			ErrScale, len(scale.Stops))
	case len(scale.Bands) > 0:
		return fmt.Errorf("%w: a wrapping scale has %d bands",
			ErrScale, len(scale.Bands))
	}
	return nil
}

// checkStops is an ErrScale for stops that are too few, out of order,
// misplaced at the ends or set beside a Start or Travel, and otherwise
// nil. It is called only when there are stops.
func (scale Scale) checkStops() error {
	stops := scale.Stops
	if len(stops) < 2 {
		return fmt.Errorf("%w: %d stop, and at least two are needed",
			ErrScale, len(stops))
	}
	if scale.Start != 0 || scale.Travel != 0 {
		return fmt.Errorf("%w: Start %v and Travel %v are "+
			"set beside stops",
			ErrScale, scale.Start, scale.Travel)
	}
	for i := 1; i < len(stops); i++ {
		if !(stops[i-1].Value < stops[i].Value) {
			return fmt.Errorf("%w: stop %d, at value %v, "+
				"does not rise "+
				"above the stop before it, at %v",
				ErrScale, i, stops[i].Value, stops[i-1].Value)
		}
	}
	if first := stops[0].Value; first != scale.Least {
		return fmt.Errorf("%w: the first stop is at %v, not Least %v",
			ErrScale, first, scale.Least)
	}
	if last := stops[len(stops)-1].Value; last != scale.Most {
		return fmt.Errorf("%w: the last stop is at %v, not Most %v",
			ErrScale, last, scale.Most)
	}
	return nil
}

// checkBands is an ErrScale for a band that is outside the range,
// backwards, of no role, of width below nought or overlapping an earlier
// band, and otherwise nil.
func (scale Scale) checkBands() error {
	for i, band := range scale.Bands {
		switch {
		case band.From < scale.Least || band.To > scale.Most:
			return fmt.Errorf("%w: band %d, %v to %v, "+
				"is outside the "+
				"range %v to %v", ErrScale, i,
				band.From, band.To,
				scale.Least, scale.Most)
		case !(band.From < band.To):
			return fmt.Errorf("%w: band %d begins at %v, "+
				"not below its "+
				"end at %v", ErrScale, i, band.From, band.To)
		case band.Role == "":
			return fmt.Errorf("%w: band %d has no role",
				ErrScale, i)
		case band.Width < 0:
			return fmt.Errorf("%w: band %d has width %v, "+
				"below nought",
				ErrScale, i, band.Width)
		}
		for j, earlier := range scale.Bands[:i] {
			if band.From < earlier.To && earlier.From < band.To {
				return fmt.Errorf("%w: band %d, %v to %v, "+
					"overlaps "+
					"band %d, %v to %v", ErrScale, i,
					band.From, band.To,
					j, earlier.From, earlier.To)
			}
		}
	}
	return nil
}

// At is where a value falls along the scale's travel: degrees for a
// dial, millimetres for a tape. A value below Least falls where Least
// does and one above Most where Most does; a wrapping scale holds
// nothing back. A scale that does not validate puts everything at
// nought.
func (scale Scale) At(value float64) float64 {
	if scale.Validate() != nil {
		return 0
	}
	if scale.Per > 0 {
		return scale.Start + fullTurn*value/scale.Per
	}
	value = math.Min(math.Max(value, scale.Least), scale.Most)
	if len(scale.Stops) > 0 {
		return scale.atStops(value)
	}
	return scale.Start + scale.Travel*(value-scale.Least)/
		(scale.Most-scale.Least)
}

// atStops is where a value, already held between Least and Most, falls
// on the straight piece between the two stops it lies between.
func (scale Scale) atStops(value float64) float64 {
	stops := scale.Stops
	for i := 1; i < len(stops); i++ {
		if value <= stops[i].Value {
			from, to := stops[i-1], stops[i]
			return from.At + (to.At-from.At)*(value-from.Value)/
				(to.Value-from.Value)
		}
	}
	return stops[len(stops)-1].At
}

// Share is how far through the range a value is, from nought at Least
// to one at Most, held between them. A wrapping scale's share is the
// part of a turn the value is through, from nought up to one. A share
// is by value, not by place, so on a scale with stops it is still the
// value's fraction of the range. A scale that does not validate has a
// share of nought.
func (scale Scale) Share(value float64) float64 {
	if scale.Validate() != nil {
		return 0
	}
	if scale.Per > 0 {
		turns := value / scale.Per
		return turns - math.Floor(turns)
	}
	value = math.Min(math.Max(value, scale.Least), scale.Most)
	return (value - scale.Least) / (scale.Most - scale.Least)
}

// Role is the colour role of the band a value is in, and whether it is
// in one.
func (scale Scale) Role(value float64) (role string, banded bool) {
	for _, band := range scale.Bands {
		if band.From <= value && value < band.To {
			return band.Role, true
		}
	}
	return "", false
}

// Tick is one mark of a scale: its value, where it falls, whether it
// is a numbered major tick, and its numeral when it is.
type Tick struct {
	Value   float64
	At      float64
	Major   bool
	Numeral string
}

// Ticks is the scale's ticks, from Least to Most. There is a major
// tick at Least and at every whole step of Major above it, up to and
// including Most when a step lands there, each with its numeral
// written by Format. Between each pair of major ticks, Minor less one
// minor ticks cut the step evenly, and none follow the last major tick.
//
// A scale with no Major has no ticks, and so has a wrapping one or one
// that does not validate. A scale with no Format writes its numerals
// with the verb %g.
func (scale Scale) Ticks() []Tick {
	if scale.Validate() != nil || scale.Per > 0 || scale.Major == 0 {
		return nil
	}
	format := scale.Format
	if format == "" {
		format = defaultFormat
	}
	steps := int(math.Floor((scale.Most-scale.Least)/scale.Major +
		tickSlop))
	var ticks []Tick
	for step := 0; step <= steps; step++ {
		base := scale.Least + float64(step)*scale.Major
		if math.Abs(base-scale.Most) <= tickSlop*scale.Major {
			base = scale.Most
		}
		ticks = append(ticks, Tick{
			Value: base, At: scale.At(base), Major: true,
			Numeral: fmt.Sprintf(format, base),
		})
		if step == steps {
			break
		}
		for part := 1; part < scale.Minor; part++ {
			value := base +
				float64(part)*scale.Major/float64(scale.Minor)
			ticks = append(ticks,
				Tick{Value: value, At: scale.At(value)})
		}
	}
	return ticks
}
