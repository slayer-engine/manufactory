package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A gas tube is best not seen. It lies in a trough with its open side to a pale
// face, and what one sees is the light on that face, brightest along the middle
// and gone at the edges. A surface that glows lights nothing by itself here, so
// that light is worked out: the face is given what a long round lamp throws on it.

// vehicleGasWash is the face a tube throws its light on. The tube lies along the
// middle of it, on the side the face looks to.
type vehicleGasWash struct {
	// Over is from the tube's middle out to the face, and Wide how far the face
	// goes to each side.
	Over float64 `yaml:"over"`
	Wide float64 `yaml:"wide"`
	// Colour is the face's own: a pale one gives more back.
	Colour [3]float64 `yaml:"colour"`
}

// How finely the light on a face is worked out; picked, so that no step in it is
// seen from a metre off.
const (
	washBands  = 18  // to each side, each of one brightness
	washStep   = .05 // metres along the tube
	washSounds = 400 // places the gas's mean is taken over
)

// sound says whether a face can be lit by a tube of a radius.
func (made vehicleGasWash) sound(r float64) bool {
	for _, share := range made.Colour {
		if !(share >= 0 && share <= 1) {
			return false
		}
	}
	return vehicleDims(made.Over, made.Wide) && made.Over > r && made.Wide < 1
}

// mean is the light the gas gives, over the tube's whole length.
func (spec vehiclePartSpec) mean() maths.Light {
	long, r, g := spec.Size[0], spec.Size[1], *spec.Gas
	var sum maths.Light
	for k := range washSounds {
		x := long * ((float64(k)+.5)/washSounds - .5)
		share := g.shines(x, long, r, spec.Seed)
		mix := func(i int) float64 {
			return (g.Edge[i]*(1-share) + g.Heart[i]*share) * share * spec.Glow
		}
		sum = sum.Add(maths.RGB(mix(0), mix(1), mix(2)))
	}
	return sum.Scale(1. / washSounds)
}

// given is how much of the gas's light a place on the face gives back, so far to
// a side of the tube. A long round lamp is seen from a distance as its radius
// over the distance, and falls on the face aslant.
func (made vehicleGasWash) given(aside, r float64) float64 {
	return r * made.Over / (made.Over*made.Over + aside*aside)
}

// wash draws the face, in bands of one brightness each, along the tube's bend.
func (spec vehiclePartSpec) wash(b *showcaseBuild) error {
	made, long, gas := *spec.Gas.Wash, spec.Size[0], spec.Size[1]*gasFill
	pale := maths.RGB(made.Colour[0], made.Colour[1], made.Colour[2])
	light, steps := spec.mean(), max(1, int(math.Ceil(long/washStep)))
	for band := range 2 * washBands {
		from := made.Wide * (float64(band)/washBands - 1)
		to := made.Wide * (float64(band+1)/washBands - 1)
		var pile glassPile
		for k := range steps + 1 {
			x := long * (float64(k)/float64(steps) - .5)
			pile.corners = append(pile.corners,
				spec.bent(maths.V(x, made.Over, from)),
				spec.bent(maths.V(x, made.Over, to)))
		}
		for k := range steps {
			a := 2 * k
			pile.faces = append(pile.faces, [3]int{a, a + 2, a + 1},
				[3]int{a + 2, a + 3, a + 1})
		}
		skin, err := mesh.New(pile.corners, pile.faces, nil, true)
		if err != nil {
			return fmt.Errorf("the light of a gas tube: %w", err)
		}
		glow := light.Times(pale).Scale(made.given((from+to)/2, gas))
		b.object.native = append(b.object.native, thing.Thing{Shape: skin,
			Motion: thing.Still(maths.Local()), Material: &thing.Material{
				Name: fmt.Sprintf("enamel by gas light, %.4f %.4f %.4f",
					glow.R, glow.G, glow.B),
				Colour: pale, Glow: glow, Gloss: .15, Index: 1.5, Satin: .6}})
	}
	return nil
}
