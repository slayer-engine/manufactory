package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/manufactory/bioforms/mosasaurus"
	"github.com/janearc/slayer/manufactory/bioforms/skeleton"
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

// setMosasaurTurn records an axis-angle joint rotation on bone in pose.
func setMosasaurTurn(pose skeleton.Pose, bone skeleton.Bone, rotation maths.Vec) skeleton.Pose {
	return pose.With(bone.Name(), skeleton.NewTurn(rotation, rotation.Len()))
}

// pectoralDrive returns the blend weight between tail-led and pectoral-led swimming.
func (pose MosasaurSkinPose) pectoralDrive() float64 {
	if pose.Stroke == MosasaurPectoralStroke {
		return 1
	}
	return pose.PectoralBlend
}

// swimPaddles applies pectoral stroke, recovery fold and rear steering trim to the limb joints.
func (rig *mosasaurSkeleton) swimPaddles(joints skeleton.Pose, pose MosasaurSkinPose) skeleton.Pose {
	drive := pose.pectoralDrive()
	strength := pose.Amplitude / .4
	power := strength * drive
	for pair, limbs := range rig.paddles {
		for side, paddle := range limbs {
			sign := float64(2*side - 1)
			root := rig.bones.Bone(paddle.root)
			var idle float64
			if drive < 1 {
				idle = strength * (.07 - .03*float64(pair)) * math.Sin(pose.Phase-.85*float64(pair))
			}
			if drive == 0 && (pair == 0 || !pose.TailRearTrim) {
				joints = setMosasaurTurn(joints, root, maths.V(sign*idle, 0, 0))
				continue
			}
			if pair == 0 {
				// The backsweep is broad and goes slightly down. On the
				// forward recovery the elbow folds and the blade feathers.
				phase := pose.Phase + .22*sign*pose.Steer
				sweep, lift := math.Cos(phase), math.Sin(phase)
				recover := maths.Smooth(-.52, .84, -lift)
				steeringBias := 1 + .18*sign*pose.Steer
				roll := .51*(lift+.10)*power + (1-drive)*idle
				joints = setMosasaurTurn(joints, root,
					maths.V(sign*roll, sign*.53*sweep*power*steeringBias, 0))
				elbow := rig.bones.Bone(paddle.forearm)
				joints = setMosasaurTurn(joints, elbow,
					maths.V(sign*.24*recover*power, -sign*.24*recover*power, 0).
						Add(paddle.space.ex.Scale(sign*.17*recover*power)))
				wrist := rig.bones.Bone(paddle.wrist)
				joints = setMosasaurTurn(joints, wrist,
					paddle.space.ex.Scale(sign*power*(.62*recover-.12)))
				continue
			}
			// The inside paddle digs and cups; the outside paddle lifts
			// and feathers. Squared weights ease through a straight heading.
			trim := .065*power*math.Sin(pose.Phase-.55) + (1-drive)*idle
			turn := sign * pose.Steer
			inside, outside := max(0, turn), max(0, -turn)
			inside, outside = inside*inside, outside*outside
			joints = setMosasaurTurn(joints, root, maths.V(
				sign*trim+.38*pose.Steer+sign*(.20*inside+.06*outside),
				sign*.13*power+.40*pose.Steer+sign*(.18*inside+.04*outside), 0))
			joints = setMosasaurTurn(joints, rig.bones.Bone(paddle.wrist),
				paddle.space.ex.Scale(.22*pose.Steer+sign*(.48*inside-.12*outside)))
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
	// Start the feather across the broad blade, so the trailing edge
	// changes incidence over distance instead of hinging at the wrist.
	wrist := maths.Smooth(paddle.stalk-.04*paddle.span, paddle.stalk+.72*paddle.span, span)
	weights := [...]skeleton.Influence{
		skeleton.NewInfluence(paddle.root, (1-elbow)*(1-wrist)),
		skeleton.NewInfluence(paddle.forearm, elbow*(1-wrist)),
		skeleton.NewInfluence(paddle.wrist, wrist),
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
		if weight > 0 {
			posed = posed.Scale(1 - weight).Add(frames[paddle.root].Apply(point).Scale(weight))
		}
		if fusedPaddles {
			if reach := paddle.socketReach(point); reach > 0 {
				posed = posed.Scale(1 - reach).Add(paddle.bindPaddle(point, frames).Scale(reach))
			}
		}
	}
	return posed
}

// socketReach returns the blend weight for fusing a sculpted paddle vertex into the paddle rig.
func (paddle mosasaurPaddleRig) socketReach(point maths.Vec) float64 {
	fromRoot := point.Sub(paddle.space.origin)
	span := fromRoot.Dot(paddle.space.ex)
	chord := math.Abs(fromRoot.Dot(paddle.space.ey))
	thickness := math.Abs(fromRoot.Dot(paddle.space.ez))
	scale := paddle.span
	along := maths.Smooth(.045, .28, span) * (1 - maths.Smooth(1.88*scale, 2.05*scale, span))
	across := (1 - maths.Smooth(.45*scale, .55*scale, chord)) *
		(1 - maths.Smooth(.16*scale, .26*scale, thickness))
	if along == 0 || across == 0 {
		return 0
	}
	distance := mosasaurSocketLoft.sculptDistance(point, sculptShoulder)
	return along * across * maths.Smooth(-.018, .19*scale, distance)
}

// mosasaurAxialSwimAngle returns the vertebral swim bend angle at rest coordinate x.
func mosasaurAxialSwimAngle(x float64, pose MosasaurSkinPose) float64 {
	drive := pose.pectoralDrive()
	axial := mosasaurus.SwimAngle(x, pose.Phase, pose.Amplitude)
	if pose.BodyWave > 0 && drive < 1 {
		// Move the bend down the vertebral chain with a smooth onset at the
		// first dorsal station. These are absolute headings, so successive
		// bones share the turn rather than accumulating it at the fluke.
		const caudalEnd = -6.58
		station := max(0., min(1., (skinNeckEdge2-x)/(skinNeckEdge2-caudalEnd)))
		envelope := station * station * (3 - 2*station)
		wave := pose.Amplitude * envelope * math.Sin(pose.Phase-5.6*station)
		if pose.CaudalKick != 0 {
			weight := math.Abs(pose.CaudalKick) * maths.Smooth(.56, .92, station)
			target := math.Copysign(pose.Amplitude*envelope, pose.CaudalKick)
			wave += weight * (target - wave)
		}
		axial += pose.BodyWave * (wave - axial)
	}
	if drive == 0 {
		return axial
	}
	// The chest keeps its line through the power stroke. A smaller
	// delayed wave builds behind the hips and follows through the fluke.
	tail := maths.Smooth(1.8, 6.4, -x)
	angle := mosasaurus.SwimAngle(x, pose.Phase-.48*tail, pose.Amplitude)
	pectoral := (.20+.30*tail)*angle + .06*pose.Steer*tail
	if drive == 1 {
		return pectoral
	}
	return (1-drive)*axial + drive*pectoral
}
