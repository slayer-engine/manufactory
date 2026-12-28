package larder

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Cap is a round of cloth over a jar's lid, tied down with string, as one does
// for what is put up at home.
type Cap struct {
	// Colour is its checks, on white.
	Colour [3]float64 `yaml:"colour"`
	// Skirt is how far it hangs under the string.
	Skirt float64 `yaml:"skirt"`
}

// The cloth, in metres.
const (
	clothCheck = .0062 // one check, across
	clothFolds = 13    // round the skirt
	clothRows  = 46
	clothRound = 260
	clothOff   = .0010 // from the lid
	stringWide = .0009
)

// gingham is a woven check: white where neither thread is dyed, half where one
// is, and full where both are.
type gingham struct{ colour maths.Light }

// At is the cloth at a place on it laid flat.
func (cloth gingham) At(p maths.Vec) maths.Light {
	dyed := func(along float64) float64 {
		share := math.Mod(math.Abs(along)/(2*clothCheck)+.25, 1)
		return maths.Smooth(.23, .27, share) *
			(1 - maths.Smooth(.73, .77, share))
	}
	const white = .78
	colour := mixed(maths.Grey(white), cloth.colour,
		(dyed(p.X)+dyed(p.Z))/2)
	const thread = .00045
	weave := math.Sin(math.Pi*p.X/thread) * math.Sin(math.Pi*p.Z/thread)
	return colour.Scale(1 - .10*weave*weave)
}

// woven is the cap's cloth.
func (one Cap) woven() *thing.Material {
	return &thing.Material{Name: "gingham", Colour: maths.Grey(.5),
		Texture: gingham{light(one.Colour)}, Sheet: maths.Grey(.10)}
}

// Dyed is a cap that has been made already, in this one's colour. The skins
// are the same skins.
func (one Cap) Dyed(made []thing.Thing) []thing.Thing {
	made = slices.Clone(made)
	if len(made) > 0 {
		made[0].Material = one.woven()
	}
	return made
}

// Over is the cap on a lid whose top is at a height and whose edge is at a
// radius, tied where the neck is, under it.
func (one Cap) Over(radius, top, neck, tied float64, seed uint64) (
	[]thing.Thing, error) {
	skin, skirt := &Skin{}, one.Skirt
	if skirt <= 0 {
		skirt = .012
	}
	out := radius + clothOff
	lengths := [3]float64{out, top - tied, skirt}
	whole := lengths[0] + lengths[1] + lengths[2]
	cloth := func(u, v float64) maths.Vec {
		return clothAt(u, whole*(1-v), lengths, top+clothOff, neck, seed)
	}
	skin.Sheet(clothRows, clothRound, func(u, v float64) maths.Vec {
		return cloth(math.Mod(u, 1), v)
	}, func(u, v float64) maths.Vec {
		sine, cosine := math.Sincos(fullTurn * u)
		return maths.V(whole*(1-v)*cosine, 0, -whole*(1-v)*sine)
	})
	on := &bench{}
	on.put(skin, Edged, one.woven())
	twine := &Skin{}
	for turn := range 2 {
		var line []maths.Vec
		const pieces = 72
		for i := range pieces {
			sine, cosine := math.Sincos(fullTurn * float64(i) / (pieces - .4))
			line = append(line, maths.V((neck+2*stringWide)*cosine,
				tied+1.9*stringWide*(float64(turn)-.5),
				(neck+2*stringWide)*sine))
		}
		twine.Cord(line, stringWide, 12, float64(turn), nil)
	}
	on.put(twine, Edged, &thing.Material{Name: "twine",
		Colour: maths.RGB(.46, .34, .19)})
	if len(on.faults) > 0 {
		return nil, on.faults[0]
	}
	return on.made, nil
}

// clothAt is a place on the cloth where it hangs, so far from its middle: over
// the lid, down to the string, and out below it in folds.
func clothAt(u, along float64, lengths [3]float64, top, neck float64,
	seed uint64) maths.Vec {
	sine, cosine := math.Sincos(fullTurn * u)
	fold := math.Sin(fullTurn*clothFolds*u + 2*noise.Fractal(seed,
		cosine*1.7, sine*1.7, 0, 2))
	edge, drop := lengths[0], lengths[1]
	out, up := along, top
	switch {
	case along > edge+drop:
		past := (along - edge - drop) / lengths[2]
		out = neck + lengths[2]*(.62*past+.30*fold*past)
		up = top - drop - lengths[2]*(.80*past-.12*past*past)
	case along > edge:
		past := (along - edge) / drop
		pinched := maths.Smooth(.15, 1, past)
		out = edge + (neck-edge)*pinched + .0011*fold*math.Sin(math.Pi*past)
		up = top - drop*past
	default:
		// it sags a little in the middle and turns over the rim
		share := along / edge
		up = top - .0010*math.Pow(share, 14) -
			.0006*(1-share*share)*(1+.5*noise.Fractal(seed+3,
				cosine*share*3, sine*share*3, 0, 3))
	}
	return maths.V(out*cosine, up, -out*sine)
}
