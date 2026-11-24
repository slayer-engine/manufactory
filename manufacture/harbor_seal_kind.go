package manufacture

import (
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/texture"
	"github.com/janearc/slayer/scene/thing"
)

// sealStudyExtent conservatively includes the two drawn-rig studies' whiskers and flippers.
var sealStudyExtent = maths.Box{Min: maths.V(-1.3, -.8, -.8), Max: maths.V(1.3, .8, .8)}

// harborSealKind is a harbor seal with its anatomy and coat: the rigged
// skin, hair as blades along the coat's flow, five-digit flippers with
// claws, a short tail, ear openings, shut or open nostrils, vibrissae in
// rows, and a spotted pelage that reads wet or dry. It is a static
// specimen in a pose, not a clock.
type harborSealKind struct {
	look SealLook
	pose SealRigPose
}

// harborSealRelaxed is a seal at rest with the head a little tucked, so
// the neck shows its rolls, and the foreflippers swept back.
var harborSealRelaxed = SealRigPose{
	Yaw: .10, Pitch: .05, HeadPitch: -.50,
	Fore: [2]float64{-.30, -.22}, Hind: [2]float64{.10, -.10},
}

// made is the harbor seal in the kind's look, seeded from the seed. It
// refuses a seed that was not made.
func (kind harborSealKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	look := kind.look
	look.Seed = from.number
	rig := NewHarborSealRig()
	skin, err := rig.Skin(kind.pose)
	if err != nil {
		return good{}, err
	}
	fur, err := rig.Fur(kind.pose, look)
	if err != nil {
		return good{}, err
	}
	anatomy, err := rig.Parts(kind.pose, look)
	if err != nil {
		return good{}, err
	}
	skinLook, hairLook := rig.Materials(look)
	parts := []thing.Thing{
		{Shape: skin, Material: skinLook, Motion: thing.Still(maths.Local())},
		{Shape: fur, Material: hairLook, Motion: thing.Still(maths.Local())},
	}
	parts = append(parts, anatomy...)
	// Conservative static extent includes the whiskers and the flippers.
	box := sealStudyExtent
	return good{native: parts, extent: &box}, nil
}

// harborSealBonesKind is the harbor seal's skeleton alone, at rest, in
// the rig's space: the study each step of the animal is built over.
type harborSealBonesKind struct{ profile pinnipedProfile }

// sealBone is the colour of dry bone, chosen.
var sealBone = maths.RGB(.62, .57, .48)

// made is the harbor seal's skeleton alone, bones without skin. It refuses
// a seed that was not made.
func (kind harborSealBonesKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	made, err := newSealBones(kind.profile)
	if err != nil {
		return good{}, err
	}
	points, faces := made.bones.Draw(made.bones.Frames(skeleton.Pose{}),
		made.forms)
	solid, err := mesh.NewWithRestPoints(points, points, faces, nil, false)
	if err != nil {
		return good{}, err
	}
	look := &thing.Material{Name: "harbor seal bone", Colour: sealBone,
		Gloss: .08, Satin: .5}
	parts := []thing.Thing{{Shape: solid, Material: look,
		Motion: thing.Still(maths.Local())}}
	box := solid.Bounds()
	return good{native: parts, extent: &box}, nil
}

// baySealKind preserves the original bay scene's phase-zero bottling pose,
// materials, corneas and whiskers. It is a static specimen, not a clock.
type baySealKind struct{}

// made is the bay scene's seal as one posed specimen: skin, eyes and
// whiskers. It refuses a seed that was not made.
func (baySealKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	rig := NewSealRig()
	pose := SealRigPose{Yaw: .18, Pitch: -.20, HeadPitch: -.86, Fore: [2]float64{-.26, -.20}}
	skin, err := rig.Skin(pose)
	if err != nil {
		return good{}, err
	}
	cornea, err := SealCornea()
	if err != nil {
		return good{}, err
	}
	coat := &thing.Material{Name: "wet dark harbor seal", Colour: maths.RGB(.068, .063, .055), Texture: baySealWetPaint{spots: HarborSealCoat(407)}, Gloss: .42, Satin: .33, Index: 1.43}
	eyeLook := &thing.Material{Name: "harbor seal eye", Colour: maths.RGB(.010, .008, .007), Gloss: .41, Satin: .28}
	whiskerLook := &thing.Material{Name: "wet muzzle whiskers", Colour: maths.RGB(.44, .37, .28), Gloss: .21, Satin: .4}
	parts := []thing.Thing{{Shape: skin, Material: coat, Motion: thing.Still(maths.Local())}}
	for _, side := range [...]float64{-1, 1} {
		rest := maths.V(.730, .110, side*.064)
		point := rig.HeadPoint(pose, rest)
		look := rig.HeadPoint(pose, rest.Add(maths.V(.018, 0, side*.006)))
		up := rig.HeadPoint(pose, rest.Add(maths.V(0, .010, 0))).Sub(point)
		eye := maths.NewSubspace(point, maths.LookAtUp(point, look, up), 1)
		parts = append(parts, thing.Thing{Shape: cornea, Material: eyeLook, Motion: thing.Still(eye)})
		for whisker := range 5 {
			fan := float64(whisker)
			root := maths.V(.775-.006*fan, .037+.007*fan, side*(.072+.002*fan))
			previous := rig.HeadPoint(pose, root)
			for segment := 1; segment <= 3; segment++ {
				share := float64(segment) / 3
				tip := root.Add(maths.V((.022-.011*fan)*share, (.025-.011*fan)*share-.030*share*share, side*(.080+.008*fan)*share))
				at := rig.HeadPoint(pose, tip)
				middle := previous.Add(at).Scale(.5)
				turn := maths.Upright(at.Sub(previous))
				rod := maths.NewSubspace(middle, turn, 1)
				parts = append(parts, thing.Thing{Shape: shape.Tube{Radius: .00032, Thick: .00064, Height: at.Sub(previous).Len()}, Material: whiskerLook, Motion: thing.Still(rod)})
				previous = at
			}
		}
	}
	// Conservative static extent includes the whiskers and rotated corneas.
	box := sealStudyExtent
	return good{native: parts, extent: &box}, nil
}

type baySealWetPaint struct{ spots texture.Texture }

// At is the wet coat's colour at a point, with no footprint.
func (coat baySealWetPaint) At(point maths.Vec) maths.Light { return coat.Within(point, 0) }

// Within is the wet coat's colour at a point, over a footprint in metres:
// spots on a dark wet base, and the nose.
func (coat baySealWetPaint) Within(point maths.Vec, footprint float64) maths.Light {
	spots := texture.Sample(coat.spots, point, footprint)
	base := maths.RGB(.021, .019, .016)
	wet := base.Add(spots.Scale(.23))
	noseWidth := .028 + .024*maths.Smooth(.023, .077, point.Y)
	nose := 1 - maths.Smooth(.76, 1.02, math.Hypot((point.Y-.059)/.038, point.Z/noseWidth))
	nose *= maths.Smooth(.779, .804, point.X)
	nostril := 1 - maths.Smooth(.52, 1.02, math.Hypot((point.Y-.067+.33*(math.Abs(point.Z)-.022))/.007, (math.Abs(point.Z)-.022)/.013))
	noseColour := maths.RGB(.014, .012, .011).Scale(1 - .67*nostril)
	return wet.Scale(1 - nose).Add(noseColour.Scale(nose))
}
