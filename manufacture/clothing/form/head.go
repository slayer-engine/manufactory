package form

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// HeadBuild is the size of a plain head to stand hats and glasses on, in
// metres. It is nobody's: a skull, a brow, a nose and two ears.
type HeadBuild struct {
	// Wide is across the temples, and Pupils from one pupil to the other.
	Wide, Pupils float64
	// Nose is how wide its bridge is, and Out how far it stands from the
	// eyes at its tip.
	Nose, Out float64
}

// HeadBuilds are the plain heads there are; picked.
var HeadBuilds = map[string]HeadBuild{
	"middling": {Wide: .148, Pupils: .063, Nose: .014, Out: .027},
	"narrow":   {Wide: .136, Pupils: .058, Nose: .011, Out: .024},
	"broad":    {Wide: .160, Pupils: .067, Nose: .020, Out: .025},
}

// headGrain is the side of a cell a plain head's skin is found in.
const headGrain = .003

// egg is about how far a place is outside an oval ball.
func egg(at, middle, half maths.Vec) float64 {
	away := at.Sub(middle)
	near := maths.V(away.X/half.X, away.Y/half.Y, away.Z/half.Z)
	steep := maths.V(near.X/half.X, near.Y/half.Y, near.Z/half.Z)
	if steep.Len() == 0 {
		return -min(half.X, half.Y, half.Z)
	}
	return near.Len() * (near.Len() - 1) / steep.Len()
}

// field is how far any place is outside the head. Nought is midway between
// the pupils, at the fronts of the eyes.
func (build HeadBuild) field(at maths.Vec) float64 {
	there := maths.V(math.Abs(at.X), at.Y, at.Z)
	half := build.Wide / 2
	skull := egg(there, maths.V(0, .020, -.086), maths.V(half, .115, .098))
	jaw := egg(there, maths.V(0, -.052, -.042), maths.V(.75*half, .066, .054))
	neck := limb([]stage{{maths.V(0, -.060, -.085), .052}, {maths.V(0, -.190, -.105), .056}}, there)
	head := blend(blend(skull, jaw, .040), neck, .030)
	brow := limb([]stage{{maths.V(0, .015, .003), .008}, {maths.V(.040, .017, -.006), .008}}, there)
	head = blend(head, brow, .014)
	// the eyes lie back under the brow, their fronts at nought
	socket := there.Sub(maths.V(build.Pupils/2, -.003, .018)).Len() - .018
	head = -blend(-head, socket, .006)
	nose := limb([]stage{{maths.V(0, .006, .010-build.Nose/2), build.Nose / 2},
		{maths.V(0, -.042, build.Out-.010), .010}}, there)
	wing := limb([]stage{{maths.V(.010, -.044, .010), .007}, {maths.V(.014, -.044, -.002), .007}}, there)
	head = blend(head, blend(nose, wing, .008), .010)
	// an ear is a thin oval, its back edge standing away from the head
	const splay = -.45
	hinge := maths.V(half-.004, -.012, -.080)
	turned := maths.About(maths.V(0, 1, 0), splay).In(there.Sub(hinge))
	ear := egg(turned, maths.V(.004, 0, -.014), maths.V(.0035, .031, .018))
	return blend(head, ear, .004)
}

// Head is a plain head, and where its pupils are, the left first.
func (build HeadBuild) Head() (skin []maths.Vec, faces [][3]int, pupils [2]maths.Vec) {
	half := build.Wide/2 + .035
	skin, faces = solid.Contour(func(x, y float64) solid.Column {
		return func(z float64) float64 { return build.field(maths.V(x, y, z)) }
	}, maths.NewBox(maths.V(-half, -.170, -.200), maths.V(half, .150, .050)), headGrain)
	for k, sign := range [2]float64{1, -1} {
		pupils[k] = maths.V(sign*build.Pupils/2, 0, 0)
	}
	return skin, faces, pupils
}
