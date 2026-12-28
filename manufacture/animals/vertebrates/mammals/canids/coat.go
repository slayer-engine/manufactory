package canids

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// patch is a marking of the coat, ready to be asked.
type patch struct {
	at, size maths.Vec
	soft     float64
	colour   maths.Light
	leather  bool
}

// over is how much of the patch is at p, its edge moved out by ragged.
func (one patch) over(p maths.Vec, ragged float64) float64 {
	q := maths.V((p.X-one.at.X)/one.size.X, (p.Y-one.at.Y)/one.size.Y,
		(math.Abs(p.Z)-one.at.Z)/one.size.Z)
	if one.at.Z == 0 {
		q.Z = p.Z / one.size.Z
	}
	return maths.Smooth(0, 1, (1+ragged-q.Len())/one.soft)
}

// mottle is how uneven a colour is, each a share of the light it gives back: in
// clouds a hand wide, in tufts a finger wide, and from one hair to the next. A
// woolly coat has tufts. On a tight black one they are dirt, and the hairs are
// what is uneven.
type mottle struct{ Clouds, Tufts, Hairs float64 }

// checked is whether each of them is a share.
func (how mottle) checked() bool {
	return min(how.Clouds, how.Tufts, how.Hairs) >= 0 &&
		max(how.Clouds, how.Tufts, how.Hairs) <= 1
}

// coat colours a dog's hair by where the root of each is at rest.
type coat struct {
	base, skin maths.Light
	mottle     mottle
	patches    []patch
	fur        pelage.Coat
	seed       uint64
}

// coatOf is a dog's colours ready to be asked.
func coatOf(dog Dog, fur pelage.Coat, seed uint64) coat {
	made := coat{base: light(dog.Base), skin: light(dog.Skin), mottle: dog.Mottle,
		fur: fur, seed: seed}
	for _, one := range dog.Patches {
		made.patches = append(made.patches, patch{at: vec(one.At), size: vec(one.Size),
			soft: one.Soft, colour: light(one.Colour), leather: one.Leather})
	}
	return made
}

// At is the colour of the hair rooted at p. An edge between two colours wanders
// a little as it goes; the hairs that lie across it do the rest.
func (worn coat) At(p maths.Vec) maths.Light {
	// more wander than this and the top of a stocking is a row of teeth
	const wander, step, mixed = .07, .035, 1.4
	ragged := wander * noise.Fractal(worn.seed, p.X/step, p.Y/step, p.Z/step, 2)
	each := noise.Hash3(worn.seed+3, int64(p.X*1.7e3), int64(p.Y*1.7e3), int64(p.Z*1.7e3)) - .5
	out := worn.base
	for _, one := range worn.patches {
		much := one.over(p, ragged)
		// where two colours meet, one hair is of one and the next of the other
		much = maths.Smooth(0, 1, much+mixed*each*much*(1-much))
		out = out.Scale(1 - much).Add(one.colour.Scale(much))
	}
	cloud := noise.Fractal(worn.seed+2, p.X*5, p.Y*5, p.Z*5, 2)
	tufts := noise.Fractal(worn.seed+4, p.X*26, p.Y*26, p.Z*26, 2)
	how := worn.mottle
	return out.Scale(math.Max(.3,
		1+how.Clouds*cloud+how.Tufts*tufts+how.Hairs*each))
}

// hide is the skin under a coat: the hair's own colour where that is thick, and
// bare skin where it is not, black where that is leather.
type hide struct{ worn coat }

// At is the skin's colour at p.
func (under hide) At(p maths.Vec) maths.Light {
	_, thick := under.worn.fur.Here(p)
	thick = maths.Smooth(0, .8, thick)
	skin := under.worn.skin
	for _, one := range under.worn.patches {
		if one.leather {
			much := one.over(p, 0)
			skin = skin.Scale(1 - much).Add(one.colour.Scale(much))
		}
	}
	return skin.Scale(1 - thick).
		Add(under.worn.At(p).Scale(pelage.UnderShare * thick))
}
