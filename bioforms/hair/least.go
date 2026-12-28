package hair

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	// stoutest is how wide a hair may be made, as a share of its length: any
	// wider and it is a scale.
	stoutest = 1. / 3
	// fading is how far to either side of the share that is kept a hair is on
	// its way out, as a part of that share. It narrows to nothing over this.
	fading = .15
	// gone is the part of its width a hair keeps when it has none left to show:
	// too little to see, and enough that its triangles are still triangles.
	gone = .01
	// chosen is the seed of the number each hair is kept or left out by.
	chosen = 0x6c65617374
	// fine is how many steps a root's place on its triangle is told apart in.
	fine = 1 << 40
)

// errLeast is a width that no hair can be drawn at.
var errLeast = errors.New("hair: the least width of a hair is nought or more metres")

// At builds native shaft meshes from skin points in the original vertex
// order. It reads each root at the original barycentric weights and carries
// the rest heading along the posed edges of the same triangle. The shaft
// follows this local frame. Pins also read their own posed faces when
// present. Distances are in metres, and texture coordinates retain the
// root's chart point at every shaft vertex.
func (made *Groom) At(points []maths.Vec) ([]thing.Thing, error) {
	return made.AtLeast(points, 0)
}

// AtLeast is At with no hair thinner than a width, for a picture in which a
// thinner one would slip between the rays and sparkle as it moves. Fewer are
// wide and the rest next to nothing, so that they cover as much of the skin.
//
// It has the same hairs whatever the width: only how wide they are changes, and
// that little by little, each by a number of its own. So none appears at once.
func (made *Groom) AtLeast(points []maths.Vec, width float64) ([]thing.Thing, error) {
	if !(width >= 0) || math.IsInf(width, 1) {
		return nil, errLeast
	}
	return made.posed(points, nil, width)
}

// Thinned is the groom without the hairs that are next to nothing at a width,
// and at every greater one. Thin it once, by the least width it will be asked
// for; after that it is one groom, the same hairs in every pose.
func (made *Groom) Thinned(width float64) (*Groom, error) {
	if !(width >= 0) || math.IsInf(width, 1) {
		return nil, errLeast
	}
	thinned := *made
	thinned.layers = nil
	for _, group := range made.layers {
		var kept []follicle
		for _, root := range group.roots {
			if _, there := root.wider(width); there > 0 {
				kept = append(kept, root)
			}
		}
		if group.roots = kept; len(kept) > 0 {
			thinned.layers = append(thinned.layers, group)
		}
	}
	return &thinned, nil
}

// wider is how many times as wide a root's hair is to be drawn for none to be
// thinner than a width, and how much of that, from nought to one, it has.
func (root follicle) wider(width float64) (times, there float64) {
	strand := root.strand
	times = math.Min(width, strand.Length*stoutest) / (2 * strand.Radius)
	if !(times > 1) {
		return 1, 1
	}
	return times, left(1/times, noise.Hash3(chosen, int64(root.face),
		int64(root.weights[1]*fine), int64(root.weights[2]*fine)))
}

// atLeast is a root's hair in a groom where none is thinner than a width.
func (root follicle) atLeast(width float64) Strand {
	times, there := root.wider(width)
	strand := root.strand
	strand.Radius *= times * math.Max(gone, there)
	return strand
}

// left is how much of its width a hair has, from nought to one, when a share of
// all the hairs is kept. Its own number, from nought to one, says when it goes.
// Over all hairs it comes to the share, so that they cover as much as before.
func left(share, own float64) float64 {
	last := share * (1 + fading) // the first number that is gone
	if last <= 1 {
		return math.Max(0, math.Min(1, (last-own)/(2*share*fading)))
	}
	// nearly all are kept: those that go first have only begun to narrow
	const going = 2 * fading / (1 + fading)
	return 1 - 2*(1-share)/going*math.Max(0, 1-(1-own)/going)
}
