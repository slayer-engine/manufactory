// Package briar makes a bent briar pipe with two gold bands, at real size.
//
// The pipe's nought is the middle of the button, where the teeth close. The
// bowl stands forward of it along -Z and up is +Y, so it can be put in a
// mouth as it is. Lengths are metres.
package briar

import (
	"errors"
	"fmt"

	"github.com/slayer-engine/scrith/maths/noise"
)

// ErrSpec is a pipe nobody could make.
var ErrSpec = errors.New("manufactory/briar: a pipe nobody could make")

// Spec is what may be chosen about a pipe.
type Spec struct {
	Length     float64 // from the bowl's front to the button's end, m
	BowlHeight float64 // from the heel to the top of the rim band, m
	BowlWidth  float64 // the bowl across its belly, m
	Bend       float64 // how steeply the shank rises, degrees
	Fill       float64 // tobacco left, as a share of the chamber
	Wear       float64 // nought is new, one is a lifetime in a pocket
}

// The pipe in the photograph. Its sizes are picked by eye from it.
const (
	photoLength = .145 // m
	photoHeight = .050 // m
	photoWidth  = .042 // m
	photoBend   = 30.0 // degrees; the photograph's shank is near this
)

// What a seed picks: how far down the pipe is smoked and how worn it is.
const (
	leastFill = .40 // picked: half smoked, give or take
	mostFill  = .60 // picked
	leastWear = .30 // picked: a pipe that is used and looked after
	mostWear  = .75 // picked
)

// Photograph is the pipe in the photograph, smoked and worn as the seed says.
func Photograph(seed uint64) Spec {
	pick := func(use int64, least, most float64) float64 {
		return least + (most-least)*noise.Hash3(seed, use, 0, 0)
	}
	return Spec{Length: photoLength, BowlHeight: photoHeight,
		BowlWidth: photoWidth, Bend: photoBend,
		Fill: pick(1, leastFill, mostFill), Wear: pick(2, leastWear, mostWear)}
}

// The names the values of a pipe go by, as its guide writes them.
const (
	KeyLength = "length"
	KeyHeight = "bowl-height"
	KeyWidth  = "bowl-width"
	KeyBend   = "bend-deg"
	KeyFill   = "fill"
	KeyWear   = "wear"
)

// fields is where each named value is kept in a spec.
func (spec *Spec) fields() map[string]*float64 {
	return map[string]*float64{KeyLength: &spec.Length,
		KeyHeight: &spec.BowlHeight, KeyWidth: &spec.BowlWidth,
		KeyBend: &spec.Bend, KeyFill: &spec.Fill, KeyWear: &spec.Wear}
}

// FromValues is the photograph's pipe with the named values written over it.
// A name no pipe has is refused.
func FromValues(values map[string]float64, seed uint64) (Spec, error) {
	spec := Photograph(seed)
	fields := spec.fields()
	for name, value := range values {
		field, known := fields[name]
		if !known {
			return Spec{}, fmt.Errorf("%w: it has no %q", ErrSpec, name)
		}
		*field = value
	}
	return spec, spec.Check()
}

// limit is the range one value of a spec may take.
type limit struct{ least, most float64 }

// limits is what can be made. Past these the parts run into each other.
var limits = map[string]limit{
	KeyLength: {.095, .25},
	KeyHeight: {.035, .070},
	KeyWidth:  {.030, .056},
	KeyBend:   {0, 45},
	KeyFill:   {0, 1},
	KeyWear:   {0, 1},
}

// Check refuses a spec with any value past its limits.
func (spec Spec) Check() error {
	for name, field := range spec.fields() {
		bound := limits[name]
		if !(*field >= bound.least && *field <= bound.most) {
			return fmt.Errorf("%w: %s %g is not in %g to %g", ErrSpec, name,
				*field, bound.least, bound.most)
		}
	}
	return nil
}
