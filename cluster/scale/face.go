package scale

import (
	"fmt"
	"math"

	"github.com/slayer-engine/ninjafilm/display/artwork"
)

// Dial is how a round scale is drawn: the radius its ticks stand on,
// how long major and minor ticks are, measured inward from that
// radius, how wide their strokes are, the radius numerals are centred
// on and how tall they are, and the radius bands are centred on. All
// are millimetres.
type Dial struct {
	Radius       float64 `yaml:"radius,omitempty"`
	MajorLength  float64 `yaml:"major-length,omitempty"`
	MinorLength  float64 `yaml:"minor-length,omitempty"`
	Stroke       float64 `yaml:"stroke,omitempty"`
	NumeralAt    float64 `yaml:"numeral-at,omitempty"`
	NumeralTall  float64 `yaml:"numeral-tall,omitempty"`
	BandAt       float64 `yaml:"band-at,omitempty"`
	Font         string  `yaml:"font,omitempty"`
	WithNumerals bool    `yaml:"with-numerals,omitempty"`
}

// Printed is a scale's artwork for one colour role, as marks.
type Printed struct {
	Role  string
	Marks []artwork.Mark
}

// Face is a round scale drawn as marks about the origin: each tick a
// line along its own direction, from the dial radius inward, outer end
// first; each band an arc as wide as the band; and, when the dial asks
// for numerals, each numeral lettered upright and centred, across and
// up, at its place by the outliner, as one outline mark.
//
// Ticks and numerals are in the role given for ink, and each band is in its
// own role, so that two bands of one role stay two groups; the printed
// artwork comes back grouped by role, ink first and then the bands in
// their order.
//
// It is an ErrScale when the scale does not validate, wraps, or has stops
// whose places span more than a turn, or an even scale whose Travel is
// more than a turn either way, when a dial length is not finite or the
// radius is not above nought, or when numerals are asked for with no
// outliner. The outliner's own error comes back wrapped with ErrScale as
// well.
func (scale Scale) Face(dial Dial, ink string,
	by artwork.Outliner) ([]Printed, error) {
	if err := scale.checkDrawable(dial, by); err != nil {
		return nil, err
	}
	inkMarks, err := scale.inkMarks(dial, by)
	if err != nil {
		return nil, err
	}
	printed := []Printed{{Role: ink, Marks: inkMarks}}
	for _, band := range scale.Bands {
		from, to := scale.At(band.From), scale.At(band.To)
		printed = append(printed, Printed{
			Role: band.Role,
			Marks: []artwork.Mark{{
				Kind: artwork.Arc, Radius: dial.BandAt,
				StartDeg: from, SweepDeg: to - from,
				Width: band.Width,
			}},
		})
	}
	return printed, nil
}

// checkDrawable is an ErrScale for a scale or dial that Face cannot
// draw, and otherwise nil.
func (scale Scale) checkDrawable(dial Dial, by artwork.Outliner) error {
	if err := scale.Validate(); err != nil {
		return err
	}
	if scale.Per > 0 {
		return fmt.Errorf("%w: a wrapping scale cannot be drawn on a"+
			" dial",
			ErrScale)
	}
	if span := scale.angleSpan(); span > fullTurn {
		return fmt.Errorf("%w: the scale spans %v degrees, "+
			"more than a "+
			"turn", ErrScale, span)
	}
	bad, found := notFinite([]number{
		{"Radius", dial.Radius}, {"MajorLength", dial.MajorLength},
		{"MinorLength", dial.MinorLength}, {"Stroke", dial.Stroke},
		{"NumeralAt", dial.NumeralAt},
		{"NumeralTall", dial.NumeralTall},
		{"BandAt", dial.BandAt},
	})
	if found {
		return fmt.Errorf("%w: the dial's %s is %v, which is "+
			"not finite",
			ErrScale, bad.field, bad.value)
	}
	if !(dial.Radius > 0) {
		return fmt.Errorf("%w: the dial's Radius is %v, "+
			"not above nought",
			ErrScale, dial.Radius)
	}
	if dial.WithNumerals && by == nil {
		return fmt.Errorf("%w: numerals are asked for with no outliner",
			ErrScale)
	}
	return nil
}

// angleSpan is how many degrees the scale's places cover: the distance
// between its lowest and highest stop place, or its Travel either way.
// It is called only for a scale that validates and does not wrap.
func (scale Scale) angleSpan() float64 {
	if len(scale.Stops) == 0 {
		return math.Abs(scale.Travel)
	}
	low, high := scale.Stops[0].At, scale.Stops[0].At
	for _, stop := range scale.Stops {
		low, high = math.Min(low, stop.At), math.Max(high, stop.At)
	}
	return high - low
}

// inkMarks is the marks of the ticks, a line for each, and, when the
// dial asks for them, of the numerals, each major tick's numeral after
// its line.
func (scale Scale) inkMarks(dial Dial,
	by artwork.Outliner) ([]artwork.Mark, error) {
	var marks []artwork.Mark
	for _, tick := range scale.Ticks() {
		length := dial.MinorLength
		if tick.Major {
			length = dial.MajorLength
		}
		marks = append(marks, artwork.Mark{
			Kind: artwork.Line,
			Points: []artwork.Point{
				artwork.Polar(artwork.Point{},
					dial.Radius, tick.At),
				artwork.Polar(artwork.Point{},
					dial.Radius-length, tick.At),
			},
			Width: dial.Stroke,
		})
		if !tick.Major || !dial.WithNumerals {
			continue
		}
		numeral, err := numeralMarks(tick, dial, by)
		if err != nil {
			return nil, err
		}
		marks = append(marks, numeral...)
	}
	return marks, nil
}

// halfAsTall is the share of a numeral's height its baseline is moved
// down by to centre it up and down. Defined: half is the middle.
const halfAsTall = 0.5

// numeralMarks is a major tick's numeral as marks, lettered with the
// middle of its baseline at its place on the numeral radius and then
// moved down by half its height, so that its middle is at the place.
// Every point of every loop of an outline is moved, and a new set of
// loops is made, so that nothing the outliner gave is written to.
func numeralMarks(tick Tick, dial Dial,
	by artwork.Outliner) ([]artwork.Mark, error) {
	place := artwork.Polar(artwork.Point{}, dial.NumeralAt, tick.At)
	marks, err := artwork.Lettered(tick.Numeral, dial.Font,
		dial.NumeralTall,
		place, artwork.Middle, by)
	if err != nil {
		return nil, fmt.Errorf("%w: lettering the numeral %q: %w",
			ErrScale, tick.Numeral, err)
	}
	drop := dial.NumeralTall * halfAsTall
	lowered := make([]artwork.Mark, len(marks))
	for i, mark := range marks {
		mark.Points = lowerAll(mark.Points, drop)
		mark.Loops = nil
		if len(marks[i].Loops) > 0 {
			mark.Loops = make([][]artwork.Point,
				len(marks[i].Loops))
			for j, loop := range marks[i].Loops {
				mark.Loops[j] = lowerAll(loop, drop)
			}
		}
		lowered[i] = mark
	}
	return lowered, nil
}

// lowerAll is a copy of the points, each moved down by a distance. No
// points give none.
func lowerAll(points []artwork.Point, drop float64) []artwork.Point {
	if len(points) == 0 {
		return nil
	}
	lowered := make([]artwork.Point, len(points))
	for i, point := range points {
		lowered[i] = artwork.Point{X: point.X, Y: point.Y - drop}
	}
	return lowered
}
