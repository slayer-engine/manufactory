package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The spine is a chain of rigid bones. Bone nought is the head and neck
// and does not move; each joint further back turns the rest of the spine
// by an equal share of the yaw, so a bend runs along the whole barrel.
const (
	// walrusJointCount is the number of joints in the spine.
	walrusJointCount = 4
	// walrusJointBlend is half the length over which two neighbouring bones
	// share the skin between them, in metres.
	walrusJointBlend = .30
	// walrusFlipperSwing is the angle a flipper swings through, in radians
	// at the top of the stroke.
	walrusFlipperSwing = .30
	// walrusLimbNear and walrusLimbFar are the distances from a flipper's
	// root, along it, over which the skin passes from the body's to the
	// flipper's.
	walrusLimbNear = .08
	walrusLimbFar  = .32
	// walrusLimbIn and walrusLimbOut are the distances from a flipper's
	// axis, across it, over which the flipper's hold on the skin fades.
	walrusLimbIn  = .20
	walrusLimbOut = .34
)

// walrusJoints are the x positions of the spine joints, from the neck to
// the tail. Chosen to fall between the shoulder, the ribs and the hips.
var walrusJoints = [walrusJointCount]float64{.60, -.05, -.70, -1.30}

// walrusJointRoot is the point a spine joint turns about.
func walrusJointRoot(joint int) maths.Vec {
	return maths.V(walrusJoints[joint], 0, 0)
}

// walrusBones is the transform of each of the walrusJointCount+1 spine
// bones, from the head back. The bones are chained: each bone's transform
// first turns by its own joint, then by every joint nearer the head.
func walrusBones(yaw float64) []func(maths.Vec) maths.Vec {
	bones := make([]func(maths.Vec) maths.Vec, walrusJointCount+1)
	bones[0] = func(p maths.Vec) maths.Vec { return p }
	share := yaw / walrusJointCount
	for joint := 0; joint < walrusJointCount; joint++ {
		parent, pivot := bones[joint], walrusJointRoot(joint)
		bones[joint+1] = func(p maths.Vec) maths.Vec {
			return parent(walrusRotateY(p, pivot, share))
		}
	}
	return bones
}

// walrusBoneWeights is the share of each spine bone in the skin at x. The
// shares are smooth in x, add to one and change only near a joint.
func walrusBoneWeights(x float64) [walrusJointCount + 1]float64 {
	// past[joint] is one once x is well ahead of the joint, nought well
	// behind it.
	var past [walrusJointCount]float64
	for joint := 0; joint < walrusJointCount; joint++ {
		at := walrusJoints[joint]
		past[joint] = maths.Smooth(at-walrusJointBlend, at+walrusJointBlend, x)
	}
	var weights [walrusJointCount + 1]float64
	// Bone nought holds everything forward of the first joint, and the
	// last bone everything behind the last.
	weights[0] = past[0]
	for bone := 1; bone < walrusJointCount; bone++ {
		weights[bone] = past[bone] - past[bone-1]
	}
	weights[walrusJointCount] = 1 - past[walrusJointCount-1]
	return weights
}

// walrusLimbWeight is how firmly a flipper holds the skin at p: nought on
// the body away from the flipper, one on the flipper beyond its root.
func walrusLimbWeight(p maths.Vec, limb walrusLimb) float64 {
	axis := limb.direction.Unit()
	offset := p.Sub(limb.root)
	along := offset.Dot(axis)
	across := offset.Sub(axis.Scale(along)).Len()
	reach := maths.Smooth(walrusLimbNear, walrusLimbFar, along)
	return reach * (1 - maths.Smooth(walrusLimbIn, walrusLimbOut, across))
}

// walrusLimbShare is the greatest hold any flipper has on the skin at p.
// The hide's colour uses it to darken the flippers.
func walrusLimbShare(p maths.Vec) float64 {
	const (
		nearAlong, farAlong    = .16, .30
		innerAcross, outAcross = .09, .17
	)
	best := 0.
	for _, limb := range walrusLimbSet {
		offset := p.Sub(limb.root)
		axis := limb.direction.Unit()
		along := offset.Dot(axis)
		across := offset.Sub(axis.Scale(along)).Len()
		share := maths.Smooth(nearAlong, farAlong, along) *
			(1 - maths.Smooth(innerAcross, outAcross, across))
		best = math.Max(best, share)
	}
	return best
}

// walrusSkin binds the hide to the skeleton. It returns the function that
// carries a point of the rest pose to its place in the pose: the spine
// bends by yaw and the flippers swing with the phase of the stroke. Skin
// is a blend of the bones that hold it, so there is no seam at a joint.
// The head, which holds every tusk, bristle and eye, is rigid.
func walrusSkin(yaw, phase float64) func(maths.Vec) maths.Vec {
	bones := walrusBones(yaw)
	swing := walrusFlipperSwing * math.Sin(phase)
	limbs := walrusLimbSet
	return func(p maths.Vec) maths.Vec {
		weights := walrusBoneWeights(p.X)
		spine := maths.Vec{}
		for bone, weight := range weights {
			if weight != 0 {
				spine = spine.Add(bones[bone](p).Scale(weight))
			}
		}
		held, moved := 0., maths.Vec{}
		for _, limb := range limbs {
			weight := walrusLimbWeight(p, limb)
			if weight == 0 {
				continue
			}
			held += weight
			moved = moved.Add(walrusLimbPlace(p, limb, bones, swing).Scale(weight))
		}
		if held == 0 {
			return spine
		}
		if held > 1 {
			return moved.Scale(1 / held)
		}
		return spine.Scale(1 - held).Add(moved)
	}
}

// walrusLimbPlace is where a flipper, swung by swing at its root and
// carried by the spine bone it grows from, puts the point p.
func walrusLimbPlace(p maths.Vec, limb walrusLimb, bones []func(maths.Vec) maths.Vec,
	swing float64) maths.Vec {
	side := 1.
	if limb.root.Z < 0 {
		side = -1
	}
	if limb.hind {
		return bones[walrusJointCount](walrusRotateZ(p, limb.root, side*swing))
	}
	chest := 1
	return bones[chest](walrusRotateY(p, limb.root, side*swing))
}
