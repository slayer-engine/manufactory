package eyewear

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/hung"
)

// acetate is the refractive index of cellulose acetate; recalled.
const acetate = 1.48

// How glitter lies in its lacquer. Picked.
const (
	flakeSlope = .62 // how far the flakes lean from the surface
	flakeSatin = .30
	flakeSeed  = 31
)

// material is a part's own.
func (stuff Stuff) material(name string) (*thing.Material, error) {
	colour := maths.RGB(stuff.Colour[0], stuff.Colour[1], stuff.Colour[2])
	made := &thing.Material{Name: name, Gloss: 1, Index: acetate, Satin: .16, Colour: colour}
	switch {
	case stuff.Metal != "":
		made := &thing.Material{Name: name, Gloss: .92, Satin: .12}
		switch stuff.Metal {
		case "gold":
			made.Metal, made.Colour = thing.Gold(), maths.RGB(.50, .34, .10)
		case "steel":
			made.Metal, made.Colour = thing.Titanium(), maths.RGB(.40, .40, .40)
		default:
			return nil, fmt.Errorf("%w: no metal is %q; there are gold and steel", ErrEyewear, stuff.Metal)
		}
		return made, nil
	case stuff.Clear:
		const centimetre = .01
		each := func(share float64) float64 { return -math.Log(min(max(share, .002), 1)) / centimetre }
		medium, err := thing.NewClearMedium(name, maths.RGB(each(stuff.Colour[0]), each(stuff.Colour[1]), each(stuff.Colour[2])), 1)
		// a pane, or a lamp would shadow a clear frame as if it were wood
		return &thing.Material{Name: name, Gloss: 1, Index: finish.Unlike(acetate, name), Through: 1, Pane: true, ClearMedium: medium}, err
	case stuff.Mirror:
		made.Metal = finish.Mirrored(stuff.Colour)
		made.Colour = maths.RGB(stuff.Back[0], stuff.Back[1], stuff.Back[2])
	case stuff.Glitter > 0:
		made.Metal, made.Satin = finish.Mirrored(stuff.Colour), flakeSatin
		made.Crinkle = &thing.Crinkle{Size: stuff.Glitter * usual, Slope: flakeSlope, Seed: flakeSeed}
	case stuff.Pattern > 0:
		made.Texture = lattice{colour, maths.RGB(stuff.Back[0], stuff.Back[1], stuff.Back[2]), stuff.Pattern * usual}
	case stuff.Mottle > 0:
		made.Texture = tortoise{colour, maths.RGB(stuff.Back[0], stuff.Back[1], stuff.Back[2]), stuff.Mottle * usual}
	}
	return made, nil
}

// lattice is a fine pattern of lozenges along an arm.
type lattice struct {
	ground, mark maths.Light
	pitch        float64
}

// At is its colour at a place.
func (one lattice) At(at maths.Vec) maths.Light { return one.Within(at, 0) }

// Within is its colour under a pixel so wide, which fades to the mean of the
// two where they are too small to see.
func (one lattice) Within(at maths.Vec, footprint float64) maths.Light {
	const wide, share, soft = .30, .36, .05 // of a lozenge, how much of the whole they are, and their edge
	off := func(value float64) float64 { return math.Abs(value - math.Round(value)) }
	far := off(at.Z/one.pitch) + off(at.Y/one.pitch*1.4)
	on := 1 - maths.Smooth(wide-soft, wide+soft, far)
	seen := 1 - maths.Smooth(.4*one.pitch, 1.2*one.pitch, footprint)
	return mixed(one.ground, one.mark, seen*on+(1-seen)*share)
}

// mixed is a share of the way from one colour to another.
func mixed(from, to maths.Light, share float64) maths.Light {
	return from.Scale(1 - share).Add(to.Scale(share))
}

// tortoise is two colours clouded together all through a thing.
type tortoise struct {
	dark, pale maths.Light
	size       float64
}

// At is its colour at a place.
func (one tortoise) At(at maths.Vec) maths.Light {
	const seed, stretch, from, to = 57, .6, -.10, .24
	cloud := noise.Fractal(seed, at.X/one.size, at.Y/one.size, at.Z/one.size*stretch, 3)
	fleck := noise.Fractal(seed+1, at.X/one.size*3.1, at.Y/one.size*3.1, at.Z/one.size*2, 2)
	return mixed(one.dark, one.pale, maths.Smooth(from, to, cloud+.25*fleck))
}

// Ends are where a chain is held on the two arms, the left first, on the head
// at rest: slid a little ahead of each ear, so that it falls beside the cheek
// and not down the back.
func (made *Glasses) Ends() [2]hung.End {
	const ahead = .021 // of the ear
	var ends [2]hung.End
	for k, path := range made.arms {
		behind := min(max(made.Sits.Behind[k]*usual, leastBehind), mostBehind)
		last := len(path) - 1
		at, gone := last, 0.0
		for at > 1 && gone < behind+ahead {
			gone += path[at].Sub(path[at-1]).Len()
			at--
		}
		cut := made.Row.Temple.section(made.front.unit, float64(at)/float64(last))
		ends[k] = hung.End{At: path[at], Way: path[at+1].Sub(path[at-1]).Unit(), Thick: max(cut.Side, cut.Up)}
	}
	return ends
}
