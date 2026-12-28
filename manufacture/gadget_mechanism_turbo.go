package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The solids a recipe builds a turbocharger or a blower from. The shapes
// are turbo.go's, the same the Go engines draw.
const (
	solidVolute          = "volute"
	solidCompressorWheel = "compressor-wheel"
	solidTurbineWheel    = "turbine-wheel"
	solidLobedRotor      = "lobe-rotor"
)

// A lobed rotor's widest twist from end to end, degrees, and what it takes.
const (
	mostTwist = 180
	lobeWants = "a lobe-rotor takes radius (its tip), length, and " +
		"sweep-deg, its twist either way"
	sizeLeast     = .00001 // metres, as the other solids
	sizeMost      = 1000   // metres
	voluteBoreMax = .5     // the inlet's share of the reach
)

// boostRefusal is why a turbocharger's or blower's solid cannot be made.
func (solid mechanismSolid) boostRefusal() error {
	sized := func(v float64) bool { return v >= sizeLeast && v <= sizeMost }
	plain := sized(solid.Radius) && sized(solid.Length) &&
		solid.Size == [3]float64{} && solid.Taper == 0
	want, ok := wheelWants, plain && solid.Bore == 0 && solid.SweepDeg == 0
	switch solid.Kind {
	case solidVolute:
		want = voluteWants
		ok = plain && solid.SweepDeg == 0 && sized(solid.Bore) &&
			solid.Bore < voluteBoreMax*solid.Radius
	case solidLobedRotor:
		want = lobeWants
		ok = plain && solid.Bore == 0 &&
			math.Abs(solid.SweepDeg) <= mostTwist
	}
	if ok {
		return nil
	}
	return fmt.Errorf("invalid %q dimensions: %s", solid.Kind, want)
}

// boosted is the skin of a turbocharger's or blower's solid.
func (solid mechanismSolid) boosted(fine cut) surface {
	r, l := solid.Radius, solid.Length
	switch solid.Kind {
	case solidVolute:
		return newVolute(r, solid.Bore, l).skin(fine)
	case solidCompressorWheel:
		return newCompressorWheel(r, l).skin(fine)
	case solidTurbineWheel:
		return newTurbineWheel(r, l).skin(fine)
	default:
		twist := solid.SweepDeg * maths.Degree
		return lobedRotor{radius: r, length: l, twist: twist}.skin(fine)
	}
}
