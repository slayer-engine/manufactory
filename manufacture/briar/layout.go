package briar

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// layout is where a pipe's parts stand, in the bowl's own frame: nought at
// the heel on the bowl's axis, +Z toward the mouth, +Y up.
type layout struct {
	spec    Spec
	rise    maths.Vec // the way the shank goes
	root    maths.Vec // where the shank's axis starts, inside the bowl
	joint   maths.Vec // the middle of the band between shank and stem
	button  maths.Vec // the middle of the button, the pipe's nought
	leaving maths.Vec // the way the stem goes as it reaches the button
}

// How the parts are placed; picked by eye against the photograph.
const (
	rootAlong  = .32  // of the bowl's width, mouthward of its axis
	rootUp     = .23  // of the bowl's height
	shankShare = .295 // of the length, from the root to the joint
	biteInset  = .002 // m from the button's middle to its end
	lift       = .23  // how much of the shank's slope the stem keeps
	dip        = -.50 // of the bend, the stem's slope at the button
	throw      = 1.10 // how hard the stem leaves the joint
	degree     = .0174532925199433
)

// lay places the parts of a pipe.
func lay(spec Spec) layout {
	slope := spec.Bend * degree
	rise := maths.V(0, math.Sin(slope), math.Cos(slope))
	root := maths.V(0, rootUp*spec.BowlHeight, rootAlong*spec.BowlWidth)
	joint := root.Add(rise.Scale(shankShare * spec.Length))
	back := spec.Length - spec.BowlWidth/2 - biteInset
	up := joint.Y + lift*(back-joint.Z)*math.Tan(slope)
	end := dip * slope
	return layout{spec: spec, rise: rise, root: root, joint: joint,
		button:  maths.V(0, up, back),
		leaving: maths.V(0, math.Sin(end), math.Cos(end))}
}

// stem is the place on the stem's middle line a share of the way from the
// joint to the button, and the way it goes there. It is a Hermite curve.
func (at layout) stem(share float64) (place, along maths.Vec) {
	far := at.button.Sub(at.joint).Len()
	out, in := at.rise.Scale(far*throw), at.leaving.Scale(far)
	t, t2, t3 := share, share*share, share*share*share
	place = at.joint.Scale(2*t3 - 3*t2 + 1).Add(out.Scale(t3 - 2*t2 + t)).
		Add(at.button.Scale(-2*t3 + 3*t2)).Add(in.Scale(t3 - t2))
	along = at.joint.Scale(6*t2 - 6*t).Add(out.Scale(3*t2 - 4*t + 1)).
		Add(at.button.Scale(-6*t2 + 6*t)).Add(in.Scale(3*t2 - 2*t))
	return place, along.Unit()
}

// Room to spare around the pipe in its box, m.
const (
	sideRoom = .004 // past the bowl's and the bands' half width
	endRoom  = .006 // past each end and above and below
)

// Bounds is a box the pipe made from spec stays inside, told without making
// it.
func Bounds(spec Spec) maths.Box {
	at := lay(spec)
	half := spec.BowlWidth/2 + sideRoom
	low := maths.V(-half, -at.button.Y-endRoom,
		-at.button.Z-spec.BowlWidth/2-endRoom)
	top := math.Max(spec.BowlHeight, at.button.Y+endRoom)
	high := maths.V(half, top-at.button.Y+endRoom, biteInset+endRoom)
	return maths.NewBox(low, high)
}
