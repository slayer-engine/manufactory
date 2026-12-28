package primates

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The bones only a living face has, each a child of the head. Turn an eye and
// its lids go with it. Turn the eyelids about X to shut them: twenty degrees
// is nearly shut.
const (
	eyeBone  = "eye" // with a side before it, as left-eye
	lidsBone = "eyelids"
)

// How much of an eye's lift each lid follows, and how much of a blink the
// lower lid does. The upper lid goes with the eye nearly all the way.
const (
	upperFollows = .82
	lowerFollows = .30
	lowerBlinks  = .10
)

// livingBones are the bones of a living face, after all the others so that no
// other bone's number changes. Orbits are where the eyes stand.
func livingBones(orbits eyeOrbits) []humanBone {
	var bones []humanBone
	for i, side := range humanSides {
		centre := headPosition(orbits[i].centre)
		bones = append(bones, humanBone{side.name(eyeBone), "head", centre,
			centre.Add(maths.V(0, 0, globeRadius)), .006, proportionSite{}})
	}
	middle := headPosition(maths.V(0, eyeHeight, eyeDepth))
	return append(bones, humanBone{lidsBone, "head", middle,
		middle.Add(maths.V(0, 0, globeRadius)), .003, proportionSite{}})
}

// eyeRest is where an eye's centre is at rest, by its side's number.
func (human *Human) eyeRest(side int) maths.Vec {
	return human.spec.point(headPosition(human.orbits[side].centre))
}

// eyeCentre is where an eye's centre is in this pose, by its side's number.
func (pose *HumanPose) eyeCentre(side int) maths.Vec {
	head, _ := pose.Frame("head")
	return head.Apply(pose.human.eyeRest(side))
}

// facing is the way a face bone points, as the head sees it: straight ahead
// is +Z.
func facing(bones *skeleton.SkinPose, name string) maths.Vec {
	head, _ := bones.Frame("head")
	bone, found := bones.Frame(name)
	if !found {
		return maths.ZAxis
	}
	way := bone.Direction(maths.ZAxis)
	return maths.V(way.Dot(head.Direction(maths.XAxis)),
		way.Dot(head.Direction(maths.YAxis)), way.Dot(head.Direction(maths.ZAxis)))
}

// lifted is how far up a way ahead points, in radians.
func lifted(way maths.Vec) float64 { return math.Atan2(way.Y, way.Z) }

// aimTurn is the turn from straight ahead to a way in the head's space. It has
// no roll in it, as an eye's has none.
func aimTurn(way maths.Vec) (axis maths.Vec, angle float64) {
	axis = maths.ZAxis.Cross(way)
	if axis.Len() < 1e-9 {
		return maths.XAxis, 0
	}
	return axis.Unit(), math.Atan2(axis.Len(), way.Z)
}

// LookAt turns both eyes to a point in the figure's own space, in metres, on
// top of a pose. Each eye turns by itself, so they draw together on a thing
// that is near. An eye turns so far and no farther: to look higher than that,
// lift the head in the pose first.
func (human *Human) LookAt(pose skeleton.Pose, point maths.Vec) (skeleton.Pose, error) {
	if human.spec.living == nil {
		return pose, fmt.Errorf("adult human: only living eyes look at a point")
	}
	if !point.Finite() {
		return pose, fmt.Errorf("adult human: the point looked at is not finite")
	}
	bones, err := human.binding.Pose(pose)
	if err != nil {
		return pose, err
	}
	head, _ := bones.Frame("head")
	for i, side := range humanSides {
		to := point.Sub(head.Apply(human.eyeRest(i)))
		way := maths.V(to.Dot(head.Direction(maths.XAxis)),
			to.Dot(head.Direction(maths.YAxis)), to.Dot(head.Direction(maths.ZAxis)))
		yaw := max(-eyeYawLimit, min(eyeYawLimit, math.Atan2(way.X, way.Z)))
		pitch := math.Atan2(way.Y, math.Hypot(way.X, way.Z))
		pitch = max(-eyePitchLimit, min(eyePitchLimit, pitch))
		axis, angle := aimTurn(maths.V(math.Sin(yaw)*math.Cos(pitch),
			math.Sin(pitch), math.Cos(yaw)*math.Cos(pitch)))
		pose = pose.With(side.name(eyeBone), skeleton.NewTurn(axis, angle))
	}
	return pose, nil
}

// moveLids carries the lids round the eyes: with the gaze, and shut.
func (human *Human) moveLids(bones *skeleton.SkinPose, points []maths.Vec) {
	if human.spec.living == nil {
		return
	}
	head, _ := bones.Frame("head")
	turns := human.lidTurnsOf(bones)
	for i, hold := range human.lids {
		if hold.upper != 0 || hold.lower != 0 {
			points[i] = points[i].Add(head.Direction(turns.carry(human.points[i], hold)))
		}
	}
}

// lidTurns is how far each side's lids have turned about its eye, upward, in
// radians, and where the eyes are at rest.
type lidTurns struct {
	upper, lower [len(humanSides)]float64
	centre, gaze [len(humanSides)]maths.Vec
	scale        float64 // of the adult to the reference
}

// lidTurnsOf reads the lids' turns from posed bones.
func (human *Human) lidTurnsOf(bones *skeleton.SkinPose) lidTurns {
	turns := lidTurns{scale: human.spec.Stature / humanHeight}
	shut := -lifted(facing(bones, lidsBone))
	for i, side := range humanSides {
		turns.gaze[i] = facing(bones, side.name(eyeBone))
		up := lifted(turns.gaze[i])
		turns.upper[i] = upperFollows*up - shut
		turns.lower[i] = lowerFollows*up + lowerBlinks*shut
		turns.centre[i] = human.eyeRest(i)
	}
	return turns
}

// carry is how far the lids move a skin point at rest, in the head's space.
func (turns lidTurns) carry(rest maths.Vec, hold lidHold) maths.Vec {
	side := 0
	if hold.side < 0 {
		side = 1
	}
	from := rest.Sub(turns.centre[side])
	// up is a turn backward about +X
	turn := maths.Rotation(maths.XAxis,
		-(turns.upper[side]*hold.upper + turns.lower[side]*hold.lower))
	to := turn.Out(from)
	// the cornea pushes out whatever lid it is under, and lets go of the rest
	before := radialGlobe(max(0, roundWay(from).Z))
	after := radialGlobe(max(0, roundWay(to).Dot(turns.gaze[side])))
	push := (after - before) * turns.scale * max(hold.upper, hold.lower)
	return to.Sub(from).Add(to.Unit().Scale(push))
}

// roundWay is the way out from an eye's centre as it is on a round globe: the
// eye itself is a little flat.
func roundWay(from maths.Vec) maths.Vec {
	from.Y /= globeHeight
	return from.Unit()
}

// livingEyes are both eyes as they are looking: for each its white, its iris,
// its cornea, its tears and the flesh of its inner corner.
func (pose *HumanPose) livingEyes(gaze Gaze) ([]thing.Thing, error) {
	if gaze != (Gaze{}) {
		return nil, fmt.Errorf("adult human: aim living eyes with LookAt, " +
			"or turn left-eye and right-eye in the pose")
	}
	eyes := *pose.human.spec.living
	var made []thing.Thing
	for index, side := range humanSides {
		paint, err := eyes.texture(side)
		if err != nil {
			return nil, err
		}
		axis, angle := aimTurn(facing(pose.bones, side.name(eyeBone)))
		place := eyePlace{orbit: pose.human.orbits[index], pose: pose,
			turn: maths.Rotation(axis, angle)}
		white, err := place.white(eyes, paint)
		if err != nil {
			return nil, err
		}
		iris, err := place.iris(eyes, paint)
		if err != nil {
			return nil, err
		}
		cornea, err := place.cornea()
		if err != nil {
			return nil, err
		}
		flesh, err := pose.flesh(index)
		if err != nil {
			return nil, err
		}
		made = append(append(made, white, iris, cornea), flesh...)
		if eyes.Wet > 0 {
			tears, err := pose.tears(index, eyes.Wet)
			if err != nil {
				return nil, err
			}
			made = append(made, tears)
		}
	}
	return made, nil
}
