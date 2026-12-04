package manufacture

import (
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

// MosasaurStroke selects the drive for the anatomical rig.
type MosasaurStroke string

const (
	MosasaurTailStroke     MosasaurStroke = "tail"
	MosasaurPectoralStroke MosasaurStroke = "pectoral"
)

type mosasaurPaddleRig struct {
	root, forearm, wrist int
	space                skinFrame
	stalk, span          float64
}

func setMosasaurTurn(pose skeleton.Pose, bone skeleton.Bone, rotation maths.Vec) skeleton.Pose {
	return pose.With(bone.Name(), skeleton.NewTurn(rotation, rotation.Len()))
}

func (rig *mosasaurSkeleton) swimPaddles(joints skeleton.Pose, pose MosasaurSkinPose) skeleton.Pose {
	for pair, limbs := range rig.paddles {
		for side, paddle := range limbs {
			sign := float64(2*side - 1)
			root := rig.bones.Bone(paddle.root)
			strength := pose.Amplitude / .4
			if pose.Stroke != MosasaurPectoralStroke {
				angle := strength * (.07 - .03*float64(pair)) * math.Sin(pose.Phase-.85*float64(pair))
				joints = setMosasaurTurn(joints, root, maths.V(sign*angle, 0, 0))
				continue
			}
			if pair == 0 {
				// The backsweep is broad and goes slightly down. On the
				// forward recovery the elbow folds and the blade feathers.
				phase := pose.Phase + .22*sign*pose.Steer
				sweep, lift := math.Cos(phase), math.Sin(phase)
				recover := maths.Smooth(-.30, .55, -lift)
				steeringBias := 1 + .18*sign*pose.Steer
				joints = setMosasaurTurn(joints, root,
					maths.V(sign*.51*(lift+.10)*strength, sign*.53*sweep*strength*steeringBias, 0))
				elbow := rig.bones.Bone(paddle.forearm)
				joints = setMosasaurTurn(joints, elbow,
					maths.V(sign*.32*recover*strength, -sign*.29*recover*strength, 0))
				wrist := rig.bones.Bone(paddle.wrist)
				joints = setMosasaurTurn(joints, wrist,
					paddle.space.ex.Scale(sign*strength*(.88*recover-.12)))
				continue
			}
			// The rear pair holds a trim angle and changes pitch and
			// incidence on opposite sides during a bank. Its small
			// alternating correction is independent of the power sweep.
			trim := .065 * strength * math.Sin(pose.Phase-.55)
			joints = setMosasaurTurn(joints, root,
				maths.V(sign*trim+.34*pose.Steer, sign*.13*strength+.40*pose.Steer, 0))
			joints = setMosasaurTurn(joints, rig.bones.Bone(paddle.wrist),
				paddle.space.ex.Scale(sign*.25*pose.Steer))
		}
	}
	return joints
}

// bindPaddle uses span along the undeformed paddle to carry proximal skin
// through the humerus/femur, then through the forearm and wrist. The stalk
// and blade overlap in rest space and share these exact weights.
func (paddle mosasaurPaddleRig) bindPaddle(point maths.Vec, frames []skeleton.Frame) maths.Vec {
	span := point.Sub(paddle.space.origin).Dot(paddle.space.ex)
	elbow := maths.Smooth(.34*paddle.stalk, .79*paddle.stalk, span)
	wrist := maths.Smooth(paddle.stalk+.04*paddle.span, paddle.stalk+.26*paddle.span, span)
	if wrist > 0 {
		weights := [...]skeleton.Influence{
			skeleton.NewInfluence(paddle.forearm, 1-wrist), skeleton.NewInfluence(paddle.wrist, wrist),
		}
		return skeleton.Carry(point, frames, weights[:])
	}
	weights := [...]skeleton.Influence{
		skeleton.NewInfluence(paddle.root, 1-elbow), skeleton.NewInfluence(paddle.forearm, elbow),
	}
	return skeleton.Carry(point, frames, weights[:])
}

var mosasaurSocketLoft = skinBodyLoft(skinBodyFront, skinBodyBack, skinBodyStep, 0, [2]float64{.05, .08})

// bindSwimmingBody shares some of the shoulder or hip rotation with nearby
// skin. This carries the tissue at the paddle sockets while preserving most
// of the vertebral motion of the surrounding neck and trunk.
func (rig *mosasaurSkeleton) bindSwimmingBody(point maths.Vec, frames []skeleton.Frame, fusedPaddles bool) maths.Vec {
	posed := rig.carryAxial(point, frames)
	for pair, limb := range skinLimbs {
		side, index := -1., 0
		if point.Z >= 0 {
			side, index = 1, 1
		}
		root := skinMirror(limb.skin, side)
		delta := point.Sub(root)
		profile := maths.V(delta.X/(.55*limb.scale), delta.Y/(.34*limb.scale), delta.Z/(.29*limb.scale))
		weight := .74 * (1 - maths.Smooth(.16, 1, profile.Dot(profile)))
		paddle := rig.paddles[pair][index]
		if fusedPaddles && math.Abs(delta.X) < .95*limb.scale && point.Y < limb.root.Y+.11 {
			span := point.Sub(paddle.space.origin).Dot(paddle.space.ex)
			chord := point.Sub(paddle.space.origin).Dot(paddle.space.ey)
			if span > .03 && math.Abs(chord) < .49*limb.scale {
				distance := mosasaurSocketLoft.sculptDistance(point, sculptShoulder)
				outside := maths.Smooth(-.018, .19*limb.scale, distance)
				across := 1 - maths.Smooth(.36, .49, math.Abs(chord)/limb.scale)
				reach := outside * (across + (1-across)*outside) * maths.Smooth(.045, .28, span)
				weight = weight + (1-weight)*reach
				posed = posed.Scale(1 - weight).Add(paddle.bindPaddle(point, frames).Scale(weight))
				continue
			}
		}
		hinge := paddle.root
		posed = posed.Scale(1 - weight).Add(frames[hinge].Apply(point).Scale(weight))
	}
	return posed
}
