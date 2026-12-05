package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/bioforms/mosasaurus"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// MosasaurSkin is a new skin for the older mosasaur's skeleton and rig.
//
// Kept unchanged: the older model's axis and pose law, called through
// mosasaurus.FifthLandmark, and so the stroke Jane approved: a joint
// angle of amplitude * q^2 * sin(phase - 2.6 q) down the body, 0.4 rad
// at the tail, a two second cycle. The older model's files are not
// touched. Replaced: the skin. Its parts are made here, from new code,
// and posed through that rig.
//
// How the skin is bound. Every vertex of the body, the tail and the
// fluke goes through the rig, so each ring stays a planar ring with its
// spacing along the axis kept, and the inside of a bend compresses by
// the curvature times the ring's half-width only. A paddle is a rigid
// piece, moved by the rig's frame at its root, so the rig's different
// angles along its length do not shear it. The head is rigid; the rig
// does not move anything forward of x = 2.12.

// Part names a part of the animal that can be drawn alone.
const (
	// MosasaurSkinAll is every part, joined.
	MosasaurSkinAll = "all"
	// MosasaurSkinBones shows the anatomical rig in the same pose as the skin.
	MosasaurSkinBones = "bones"
	// MosasaurSkinBody is the neck, trunk and tail as one skin.
	MosasaurSkinBody = "body"
	// MosasaurSkinHead is the skull, jaw, teeth, tongue, eyes and nostrils.
	MosasaurSkinHead = "head"
	// MosasaurSkinSkull is the skull and upper jaw with its sockets.
	MosasaurSkinSkull = "skull"
	// MosasaurSkinJaw is the mandible.
	MosasaurSkinJaw = "jaw"
	// MosasaurSkinTeeth is the teeth of both jaws.
	MosasaurSkinTeeth = "teeth"
	// MosasaurSkinEyes is the eyeballs.
	MosasaurSkinEyes = "eyes"
	// MosasaurSkinNeck is the neck alone.
	MosasaurSkinNeck = "neck"
	// MosasaurSkinTrunk is the trunk alone.
	MosasaurSkinTrunk = "trunk"
	// MosasaurSkinTail is the tail alone.
	MosasaurSkinTail = "tail"
	// MosasaurSkinFluke is the tail fin alone.
	MosasaurSkinFluke = "fluke"
	// MosasaurSkinForePaddles is the two forelimbs alone.
	MosasaurSkinForePaddles = "foreflippers"
	// MosasaurSkinHindPaddles is the two hind limbs alone.
	MosasaurSkinHindPaddles = "hindflippers"
)

// Detail names a close view that builds skin at the true size of its
// scales.
const (
	// MosasaurSkinNoDetail is the whole-animal skin, scales left out.
	MosasaurSkinNoDetail = "none"
	// MosasaurSkinPaddleRoot is the skin at the right hind limb's root.
	MosasaurSkinPaddleRoot = "paddle-root"
	// MosasaurSkinTailBase is the skin on the right flank of the tail base.
	MosasaurSkinTailBase = "tail-base"
)

// MosasaurSkinPose is how the skin stands.
type MosasaurSkinPose struct {
	// Phase is the stroke phase of the older rig, pi per second in the
	// older scene.
	Phase float64
	// Amplitude is the older rig's amplitude, 0.4 in the stroke Jane
	// approved.
	Amplitude float64
	// Gape is the jaw's opening, in radians; zero is shut.
	Gape float64
	// FixedLipMargins carries the seated lip shapes rigidly with each
	// jaw. Speech can still move the tongue.
	FixedLipMargins bool
	// Speech is the soft-tissue pose. Zero retains the normal swim pose.
	Speech MosasaurSpeechPose
	// Stroke uses the tail-led reference when empty.
	Stroke MosasaurStroke
	// TailRearTrim enables rear-paddle steering and weighted paddle sockets
	// for a tail-led anatomical rig. Keep it set throughout a blended take.
	TailRearTrim bool
	// PectoralBlend shifts an opted-in tail stroke toward pectoral drive
	// in [0, 1], using the same phase and socket binding throughout.
	PectoralBlend float64
	// BodyWave blends the tail-led pose into a traveling dorsal and caudal
	// bend. It runs from zero to one and uses the articulated tail rig.
	BodyWave float64
	// CaudalKick draws the posterior wave toward one side at its current
	// amplitude. A signed weight in [-1, 1], zero follows the swim cycle.
	CaudalKick float64
	// Steer is the signed rear-paddle trim request in [-1, 1].
	Steer float64
	// HeadPitch and HeadYaw turn the skull at the neck, in radians.
	HeadPitch, HeadYaw float64
	// GazeForward and GazeLift turn the eyes in their sockets, in radians.
	GazeForward, GazeLift float64
	// EyeBlink seats the lids and EyeSquint narrows the open aperture, in [0, 1].
	EyeBlink, EyeSquint float64
}

// MosasaurSkinOptions says what to make.
type MosasaurSkinOptions struct {
	// Part is one of the Part names; empty is all.
	Part string
	// Detail is one of the Detail names; empty is none.
	Detail string
	// Skeleton binds the skin to the anatomical joint hierarchy.
	Skeleton bool
	// PaintSeed identifies an individual. Zero uses the reference coat.
	PaintSeed uint64
	// SkinFinish adds footprint-filtered rest-space scale and grain relief.
	SkinFinish bool
	// BattleSkin adds healed marks, a cheek wound and coarser portrait scales.
	BattleSkin bool
	// ExposedDentition fits a fixed, thin oral margin around the existing
	// staggered tooth rows. The Salt portrait uses this at every gape.
	ExposedDentition bool
	// GularAttachment connects the posterior mandibular floor and cheeks
	// to the neck through the hinge's full opening.
	GularAttachment bool
	// HeadScale enlarges the posed skull about the jaw hinge. Zero preserves
	// the authored size; the portrait uses 1.15.
	HeadScale float64
	// EyeScale enlarges the seated globe, socket and lids about the corneal apex.
	// Zero or one preserves the authored eye.
	EyeScale float64
	// VoxelSculpt selects the continuous sculpted exterior for a full animal.
	VoxelSculpt bool
}

// skinDetailLimb is the limb the paddle-root close view is of: the hind
// limb, which the rig moves, where the forelimb's root hardly moves.
const skinDetailLimb = 1

// The windows of the two close views, in the rest frame.
var (
	skinPaddleRootWindow = skinWindow{from: -3.0, to: -2.5,
		turns: [2]float64{-1.1, -.25}}
	skinTailBaseWindow = skinWindow{from: -3.85, to: -3.35,
		turns: [2]float64{-.6, .6}}
)

// skinPiece is one surface to be traced, with how it is posed.
type skinPiece struct {
	solid    skinSolid
	bind     func(maths.Vec) maths.Vec
	closed   bool
	faceted  bool
	material *thing.Material
}

// skinMaker holds what the pieces share.
type skinMaker struct {
	options         MosasaurSkinOptions
	gape            float64
	fixedLipMargins bool
	speech          MosasaurSpeechPose
	fusedPaddles    bool
	gazeForward     float64
	gazeLift        float64
	eyeBlink        float64
	eyeSquint       float64
	rig             func(maths.Vec) maths.Vec
	head            func(maths.Vec) maths.Vec
	jaw             func(maths.Vec) maths.Vec
	paddle          [2][2]func(maths.Vec) maths.Vec
}

// skinRigid is a rigid binding at a root: the rig's frame at the root
// point carries the whole piece, turned about the vertical by the rig's
// angle there, and every height kept.
func skinRigid(pose MosasaurSkinPose, root maths.Vec) func(maths.Vec) maths.Vec {
	const probe = .05
	moved := mosasaurus.FifthLandmark(root, pose.Phase, pose.Amplitude)
	ahead := mosasaurus.FifthLandmark(root.Add(maths.V(probe, 0, 0)),
		pose.Phase, pose.Amplitude)
	behind := mosasaurus.FifthLandmark(root.Sub(maths.V(probe, 0, 0)),
		pose.Phase, pose.Amplitude)
	forward := ahead.Sub(behind).Unit()
	across := maths.V(-forward.Z, 0, forward.X)
	return func(point maths.Vec) maths.Vec {
		offset := point.Sub(root)
		return moved.Add(forward.Scale(offset.X)).
			Add(maths.V(0, offset.Y, 0)).Add(across.Scale(offset.Z))
	}
}

// newSkinMaker sets up the bindings for a pose.
func newSkinMaker(pose MosasaurSkinPose, options MosasaurSkinOptions) (skinMaker, error) {
	articulated := pose.Stroke == MosasaurPectoralStroke || pose.TailRearTrim
	maker := skinMaker{
		options: options, gape: pose.Gape, fixedLipMargins: pose.FixedLipMargins, speech: pose.Speech.withOpening(pose.Gape),
		gazeForward: pose.GazeForward, gazeLift: pose.GazeLift, eyeBlink: pose.EyeBlink, eyeSquint: pose.EyeSquint,
		fusedPaddles: options.Skeleton && options.VoxelSculpt && articulated,
	}
	if options.Skeleton {
		rig, err := mosasaurRestRig()
		if err != nil {
			return skinMaker{}, err
		}
		frames := rig.posed(pose)
		maker.head = frames[rig.skull].Apply
		maker.jaw = frames[rig.jaw].Apply
		maker.rig = func(point maths.Vec) maths.Vec { return rig.carryAxial(point, frames) }
		if articulated {
			maker.rig = func(point maths.Vec) maths.Vec { return rig.bindSwimmingBody(point, frames, maker.fusedPaddles) }
		}
		if pose.HeadPitch != 0 || pose.HeadYaw != 0 {
			axial, head := maker.rig, maker.head
			maker.rig = func(point maths.Vec) maths.Vec {
				weight := maths.Smooth(skinOcciputStart-.36, skinOcciputEnd, point.X)
				return axial(point).Scale(1 - weight).Add(head(point).Scale(weight))
			}
		}
		for pair, paddles := range rig.paddles {
			for side, paddle := range paddles {
				if articulated {
					maker.paddle[pair][side] = func(point maths.Vec) maths.Vec {
						return paddle.bindPaddle(point, frames)
					}
				} else {
					maker.paddle[pair][side] = frames[paddle.root].Apply
				}
			}
		}
		return maker, nil
	}
	hinge := maths.V(skinHingeX, skinHingeY, 0)
	maker.head = skinRigid(pose, hinge)
	sine, cosine := math.Sin(pose.Gape), math.Cos(pose.Gape)
	maker.rig = func(point maths.Vec) maths.Vec {
		return mosasaurus.FifthLandmark(point, pose.Phase, pose.Amplitude)
	}
	maker.jaw = func(point maths.Vec) maths.Vec {
		offset := point.Sub(hinge)
		opened := maths.V(offset.X*cosine+offset.Y*sine,
			-offset.X*sine+offset.Y*cosine, offset.Z)
		return maker.head(hinge.Add(opened))
	}
	for pair, limb := range skinLimbs {
		for index, side := range []float64{-1, 1} {
			maker.paddle[pair][index] = skinRigid(pose, skinMirror(limb.root, side))
		}
	}
	return maker, nil
}

// wants is whether a part is to be made: it is the chosen part, or the
// part is a member of a chosen group, or everything is chosen.
func (maker skinMaker) wants(name string, groups ...string) bool {
	chosen := maker.options.Part
	if chosen == "" || chosen == MosasaurSkinAll || chosen == name {
		return true
	}
	for _, group := range groups {
		if chosen == group {
			return true
		}
	}
	return false
}

// detailing is whether a close view is on.
func (maker skinMaker) detailing() bool {
	return maker.options.Detail != "" &&
		maker.options.Detail != MosasaurSkinNoDetail
}

// bodyPieces are the neck, trunk and tail, as one skin or cut apart,
// and the detail patch of a close view.
func (maker skinMaker) bodyPieces() []skinPiece {
	inset := 0.
	if maker.detailing() {
		inset = skinDetailInset
	}
	coat := skinBodyMaterial
	var cuts [][2]float64
	switch maker.options.Part {
	case MosasaurSkinNeck:
		cuts = [][2]float64{{skinBodyFront, skinNeckEdge2}}
	case MosasaurSkinTrunk:
		cuts = [][2]float64{{skinNeckEdge2, skinHipEdge}}
	case MosasaurSkinTail:
		cuts = [][2]float64{{skinHipEdge, skinBodyBack}}
	default:
		cuts = [][2]float64{{skinBodyFront, skinBodyBack}}
	}
	var pieces []skinPiece
	for _, cut := range cuts {
		round := [2]float64{}
		if cut == [2]float64{skinBodyFront, skinBodyBack} {
			round = [2]float64{.05, .08}
		}
		loft := skinBodyLoft(cut[0], cut[1], skinBodyStep, inset, round)
		pieces = append(pieces, skinPiece{solid: loft.build(),
			bind: maker.rig, closed: true, material: coat})
	}
	return append(pieces, maker.patchPieces(coat)...)
}

// patchPieces are the detailed skin of a close view: the sheet over the
// window, and for the paddle root the stalk at its true scale.
func (maker skinMaker) patchPieces(coat *thing.Material) []skinPiece {
	switch maker.options.Detail {
	case MosasaurSkinPaddleRoot:
		return []skinPiece{{solid: skinBodyPatch(skinPaddleRootWindow),
			bind: maker.rig, faceted: true, material: coat}}
	case MosasaurSkinTailBase:
		return []skinPiece{{solid: skinBodyPatch(skinTailBaseWindow),
			bind: maker.rig, faceted: true, material: coat}}
	}
	return nil
}

// limbPieces are the stalks and blades of the limbs at one index.
func (maker skinMaker) limbPieces(index int) []skinPiece {
	limb := skinLimbs[index]
	var pieces []skinPiece
	for sideIndex, side := range []float64{-1, 1} {
		bind := maker.paddle[index][sideIndex]
		scales := maker.options.Detail == MosasaurSkinPaddleRoot &&
			index == skinDetailLimb && side > 0
		pieces = append(pieces, skinPiece{solid: skinPaddle(limb, side), bind: bind,
			closed: true, material: skinPaddleMaterial})
		if scales {
			pieces = append(pieces, skinPiece{solid: skinStalk(limb, side, true), bind: bind,
				closed: true, faceted: true, material: skinPaddleMaterial})
		}
	}
	return pieces
}

// headPieces are the skull, the jaw, the teeth, the tongue and the
// nostril pits.
func (maker skinMaker) headPieces() []skinPiece {
	var pieces []skinPiece
	if !maker.options.VoxelSculpt && maker.wants(MosasaurSkinSkull, MosasaurSkinHead) {
		pieces = append(pieces, skinPiece{solid: skinSkullLoft().build(),
			bind: maker.orbitalBind(maker.headWithLip), closed: true, material: skinSkullMaterial})
	}
	if maker.wants(MosasaurSkinJaw, MosasaurSkinHead) {
		if maker.options.GularAttachment {
			pieces = append(pieces, skinPiece{solid: skinGularSling(), bind: maker.gularBind,
				closed: true, material: skinGularMaterial})
		}
		pieces = append(pieces,
			skinPiece{solid: skinJawLoft().build(), bind: maker.jawWithLip,
				closed: true, material: skinJawMaterial},
			skinPiece{solid: skinTongue(), bind: maker.tongueWithSpeech, closed: true,
				material: skinTongueMaterial})
	}
	if maker.wants(MosasaurSkinTeeth, MosasaurSkinHead) {
		pieces = append(pieces,
			skinPiece{solid: skinTeethWithWear(true, maker.options.BattleSkin, maker.options.PaintSeed), bind: maker.head, closed: true,
				material: skinToothMaterial},
			skinPiece{solid: skinTeethWithWear(false, maker.options.BattleSkin, maker.options.PaintSeed), bind: maker.jaw, closed: true,
				material: skinLowerToothMaterial})
	}
	if maker.wants(MosasaurSkinSkull, MosasaurSkinHead) {
		for _, side := range []float64{-1, 1} {
			pieces = append(pieces, skinPiece{solid: skinNostril(side),
				bind: maker.head, closed: true, material: skinPitMaterial})
		}
	}
	return append(pieces, maker.eyelids()...)
}

// pieces are every surface wanted.
func (maker skinMaker) pieces() []skinPiece {
	var pieces []skinPiece
	if !maker.options.VoxelSculpt && maker.wants(MosasaurSkinBody, MosasaurSkinNeck, MosasaurSkinTrunk,
		MosasaurSkinTail) {
		pieces = append(pieces, maker.bodyPieces()...)
	}
	if maker.wants(MosasaurSkinFluke) {
		pieces = append(pieces, skinPiece{solid: skinFluke(), bind: maker.rig,
			closed: true, material: skinFlukeMaterial})
	}
	if !maker.fusedPaddles && maker.wants(MosasaurSkinForePaddles) {
		pieces = append(pieces, maker.limbPieces(0)...)
	}
	if !maker.fusedPaddles && maker.wants(MosasaurSkinHindPaddles) {
		pieces = append(pieces, maker.limbPieces(1)...)
	}
	return append(pieces, maker.headPieces()...)
}

// eyes seats one textured corneal surface in each orbit.
func (maker skinMaker) eyes(at maths.Subspace) []thing.Thing {
	if !maker.wants(MosasaurSkinEyes, MosasaurSkinHead) {
		return nil
	}
	var eyes []thing.Thing
	for _, side := range []float64{-1, 1} {
		rest := skinEyeCentre(side)
		radius := skinEyeRadius
		if scale := maker.options.EyeScale; scale > 1 {
			rest = rest.Sub(skinEyeOut(side).Scale(skinEyeSink * (scale - 1)))
			radius *= scale
		}
		centre := maker.head(rest)
		if scale := maker.options.HeadScale; scale != 0 && scale != 1 {
			hinge := maker.head(maths.V(skinHingeX, skinHingeY, 0))
			centre = hinge.Add(centre.Sub(hinge).Scale(scale))
			radius *= scale
		}
		gaze := skinEyeOut(side)
		if maker.gazeForward != 0 || maker.gazeLift != 0 {
			gaze = maths.Rotation(maths.Up, side*maker.gazeForward).Out(gaze)
			gaze = maths.Rotation(gaze.Cross(maths.Up), maker.gazeLift).Out(gaze)
		}
		sight := maker.head(rest.Add(gaze))
		bearing := maths.LookAt(maker.head(rest), sight)
		place := maths.NewSubspace(at.Out(centre), at.Orientation.Then(bearing), at.Scale)
		eyes = append(eyes, thing.Thing{Shape: shape.Sphere{Radius: radius},
			Material: skinEyeMaterial, Motion: thing.Still(place)})
	}
	return eyes
}

// check refuses a pose that is not finite or is beyond the rig's range.
func (pose MosasaurSkinPose) check() error {
	for _, value := range []float64{pose.Phase, pose.Amplitude, pose.Gape, pose.Steer, pose.HeadPitch, pose.HeadYaw, pose.GazeForward, pose.GazeLift} {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("mosasaur skin: nonfinite pose")
		}
	}
	if math.Abs(pose.Amplitude) > skinAmplitudeLimit {
		return fmt.Errorf("mosasaur skin: amplitude %g beyond the rig's %g",
			pose.Amplitude, skinAmplitudeLimit)
	}
	if pose.Gape < 0 || pose.Gape > skinGapeLimit {
		return fmt.Errorf("mosasaur skin: gape %g outside 0 to %g",
			pose.Gape, skinGapeLimit)
	}
	if pose.Stroke != "" && pose.Stroke != MosasaurTailStroke && pose.Stroke != MosasaurPectoralStroke {
		return fmt.Errorf("mosasaur skin: unknown stroke %q", pose.Stroke)
	}
	if !(pose.PectoralBlend >= 0 && pose.PectoralBlend <= 1) {
		return fmt.Errorf("mosasaur skin: pectoral blend %g outside 0 to 1", pose.PectoralBlend)
	}
	if !(pose.BodyWave >= 0 && pose.BodyWave <= 1) || (pose.BodyWave != 0 && !pose.TailRearTrim) {
		return fmt.Errorf("mosasaur skin: body wave requires a weight in [0,1] and tail rear trim when active")
	}
	if !(pose.CaudalKick >= -1 && pose.CaudalKick <= 1) {
		return fmt.Errorf("mosasaur skin: caudal kick %g outside -1 to 1", pose.CaudalKick)
	}
	if pose.CaudalKick != 0 && (pose.BodyWave == 0 || pose.pectoralDrive() == 1) {
		return fmt.Errorf("mosasaur skin: caudal kick requires an active tail-driven body wave")
	}
	if pose.PectoralBlend != 0 && !pose.TailRearTrim {
		return fmt.Errorf("mosasaur skin: pectoral blend requires tail rear trim")
	}
	if math.Abs(pose.HeadPitch) > .24 || math.Abs(pose.HeadYaw) > .30 {
		return fmt.Errorf("mosasaur skin: head turn exceeds the neck range")
	}
	if math.Abs(pose.GazeForward) > .36 || math.Abs(pose.GazeLift) > .18 {
		return fmt.Errorf("mosasaur skin: gaze exceeds the visible orbit")
	}
	if math.Abs(pose.Steer) > 1 {
		return fmt.Errorf("mosasaur skin: steering %g outside -1 to 1", pose.Steer)
	}
	if !(pose.EyeBlink >= 0 && pose.EyeBlink <= 1 && pose.EyeSquint >= 0 && pose.EyeSquint <= 1) {
		return fmt.Errorf("mosasaur skin: blink and squint must be in 0 to 1")
	}
	return pose.Speech.check()
}

// The limits on a pose.
const (
	// skinAmplitudeLimit is the older rig's own limit on amplitude.
	skinAmplitudeLimit = .7
	// skinGapeLimit is the widest jaw opening: about 52 degrees,
	// authored.
	skinGapeLimit = .9
)

// MosasaurSkin makes the skin's things for a pose, placed by at. Every
// piece is a closed mesh with rest points, so surface paint follows the
// pose, except a detail sheet, which is open.
func MosasaurSkin(pose MosasaurSkinPose, options MosasaurSkinOptions,
	at maths.Subspace) ([]thing.Thing, error) {
	if err := pose.check(); err != nil {
		return nil, err
	}
	if options.EyeScale != 0 && !(options.EyeScale >= 1 && options.EyeScale <= 1.15) {
		return nil, fmt.Errorf("mosasaur skin: eye scale %g outside 1 to 1.15", options.EyeScale)
	}
	if options.HeadScale != 0 && !(options.HeadScale >= 1 && options.HeadScale <= 1.15) {
		return nil, fmt.Errorf("mosasaur skin: head scale %g outside 1 to 1.15", options.HeadScale)
	}
	if (pose.HeadPitch != 0 || pose.HeadYaw != 0) && !options.Skeleton && options.Part != MosasaurSkinBones {
		return nil, fmt.Errorf("mosasaur skin: turning the head requires the anatomical skeleton")
	}
	if pose.TailRearTrim && !options.Skeleton && options.Part != MosasaurSkinBones {
		return nil, fmt.Errorf("mosasaur skin: tail rear trim requires the anatomical skeleton")
	}
	if options.Part == MosasaurSkinBones {
		return mosasaurBones(pose, at)
	}
	maker, err := newSkinMaker(pose, options)
	if err != nil {
		return nil, err
	}
	pieces, err := maker.exteriorPieces()
	if err != nil {
		return nil, err
	}
	pieces = append(pieces, maker.pieces()...)
	var things []thing.Thing
	for _, piece := range pieces {
		bind := piece.bind
		if scale := options.HeadScale; scale != 0 && scale != 1 {
			hinge := maker.head(maths.V(skinHingeX, skinHingeY, 0))
			bind = func(rest maths.Vec) maths.Vec {
				p := piece.bind(rest)
				w := maths.Smooth(skinNeckEdge2, skinOcciputStart, rest.X)
				return p.Add(p.Sub(hinge).Scale((scale - 1) * w))
			}
		}
		skin, err := piece.solid.mesh(bind, piece.closed, !piece.faceted)
		if err != nil {
			return nil, fmt.Errorf("mosasaur skin: %w", err)
		}
		things = append(things, thing.Thing{Shape: skin,
			Material: mosasaurSurfaceMaterial(piece.material, options), Motion: thing.Still(at)})
	}
	things = append(things, maker.eyes(at)...)
	if len(things) == 0 {
		return nil, fmt.Errorf("mosasaur skin: no part %q", options.Part)
	}
	return things, nil
}
