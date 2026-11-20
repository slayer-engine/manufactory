package manufacture

import (
	"math"

	"github.com/janearc/celestial/bands"
	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/manufacture/cities"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/observer"
)

// tinted is a colour a light has that is no black body's, as amounts of
// light from the three srgb lamps, and the spectrum made of it.
type tinted struct {
	colour   maths.Light
	spectrum bands.Light
}

// newTintedLight is a bare light of a colour, its strength given in the
// kit's relative light as a set's lamp is: its luminance at a metre. It
// shines every way. A neon sign is such a light: the colour of its glass,
// which no heat of a black body gives. It refuses a colour that is no light
// or that the observer's three lines cannot make, and a luminance that is
// not above nought.
func newTintedLight(colour maths.Light, luminance float64) (light, error) {
	spectrum, err := observer.Tinted(colour.R, colour.G, colour.B)
	if err != nil {
		return light{}, err
	}
	if !positive(luminance) {
		return light{}, errLight
	}
	return light{power: measure.Watts(luminance),
		half: measure.Radians(math.Pi), luminance: luminance,
		tint: &tinted{colour: colour, spectrum: spectrum}}, nil
}

// Tint is the colour of the light and its luminance at a metre, if it is a
// light of a colour of its own and strength in the kit's relative light.
func (made light) Tint() (colour maths.Light, luminance float64,
	tint bool) {
	if made.tint == nil {
		return maths.Light{}, 0, false
	}
	return made.tint.colour, made.luminance, made.luminance > 0
}

// lampLight is the light a drawn lamp is: of its colour, if it has one of
// its own, and otherwise of the black body of its heat.
func lampLight(lamp *cities.Lamp) (light, error) {
	if lamp.Tint != (maths.Light{}) {
		return newTintedLight(lamp.Tint, lamp.Luminance)
	}
	return newRelativeLight(measure.Kelvin(lamp.Heat), lamp.Luminance)
}
