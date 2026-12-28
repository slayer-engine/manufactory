package manufacture

import (
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/scrith/maths"
)

// furSwatch is a coat on a bolster, to be looked at before it is worn.
type furSwatch struct {
	coat  pelage.Coat
	paint pelage.TwoTone
}

// owner is the package that grows the coat.
func (furSwatch) owner() string { return packagePath[pelage.Coat]() }

// made is the swatch with the checked seed.
func (row furSwatch) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	row.paint.Seed = from.number
	parts, box, err := pelage.Swatch(row.coat.Combed(), row.paint, from.number)
	if err != nil {
		return good{}, err
	}
	return good{native: parts, extent: &box}, nil
}

// shortCoat is the coat of a smooth-haired dog. Its numbers are picked by
// eye on the swatch.
var shortCoat = pelage.Coat{Length: .0085, Radius: .00005, Density: 3e6,
	Lift: 16, Settle: 2, Stray: 14, Drift: 14, Tuft: .012, Ragged: .45,
	Bends: 2, Gloss: .8, Satin: .36}

// furRows are the coats that can be looked at by themselves.
func furRows() map[string]maker {
	black := pelage.TwoTone{Dark: maths.RGB(.0085, .0075, .0072),
		Light: maths.RGB(.30, .125, .042)}
	long := shortCoat
	long.Length, long.Radius, long.Density = .045, .00005, 2e6
	long.Lift, long.Settle, long.Drift, long.Bends = 32, -18, 30, 6
	return map[string]maker{
		"fur-swatch-short":       furSwatch{coat: shortCoat, paint: black},
		"fur-swatch-short-light": furSwatch{coat: shortCoat.Coarser(3), paint: black},
		"fur-swatch-long":        furSwatch{coat: long, paint: black},
	}
}
