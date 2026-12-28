package primates

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/materials/tissue"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Study is one authored studio study of the reference adult: the pose, the
// skin, the ears and the hair its fields choose. A scene seed selects hair
// and pigment on the rest skin.
type Study struct {
	Male, Reaching, BareScalp bool
	WiderStance               bool
	FibreScalp, BodyHair      bool
	FacialHair, VellusHair    bool
	MediumScalp, SkinMarks    bool
	ScarRake                  bool
	ThinSkin, Auricles        bool
	CrownLift                 float64
	ScalpField                bool
	FieldWisps                bool
	// Grizzled is an old sailor: a full beard, and grey in all his hair.
	Grizzled bool
	// SurfaceSkin leaves out the light that spreads under the skin and the
	// relief of its pores, neither of which the Metal tracer draws yet.
	SurfaceSkin bool
	// Spec, when set, is the anatomy the study stands on in place of the
	// reference adult.
	Spec *HumanSpec
	// Eyes, when set, are living eyes in place of the plain globes.
	Eyes *LivingEyes
	// Weather, when set, is what years outdoors have done to the face. It
	// needs Eyes.
	Weather *Weathering
	// Freckles, when set, are in the skin of the face and the arms.
	Freckles *Freckling
	// Hair, when set, is how the person wears their hair and beard.
	Hair *Grooming
	// Visage, when set, is whose head the study has in place of the
	// reference's. It needs Eyes.
	Visage *visage.Person
	// Stance is how the study stands and what it looks at, over the poses
	// above. The zero stance is theirs.
	Stance Stance
}

// Stance is a pose of the joints, and a point in the figure's own space that
// living eyes look at. A nil LookAt leaves the eyes as the pose has them.
type Stance struct {
	Pose   skeleton.Pose
	LookAt *maths.Vec
	// Posed says that Pose is given; without it the study's own is used.
	Posed bool
}

// Made is what a study makes: its things, and the pose they stand in.
type Made struct {
	Things []thing.Thing
	Pose   *HumanPose
}

// Rig is a study's rest skeleton and a way to pose it: from a pose of the
// bones it makes the things, and the frames the bones stand in.
type Rig struct {
	Bones *skeleton.Skeleton
	Pose  func(skeleton.Pose) (Made, skeleton.BoneFrames, error)
	// Holding is Pose with the lips closed round something: see PoseHolding.
	Holding func(skeleton.Pose, *visage.Held) (Made, skeleton.BoneFrames, error)
	// Comb lays the hair past what is held, for the held thing to note how each
	// strand lies, and makes nothing else. It is nil where there is no hair.
	Comb func(skeleton.Pose, *visage.Held) error
}

// posedStudy is a body and the pose a study puts it in.
type posedStudy struct {
	body *Human
	pose *HumanPose
}

// Constants of the studio studies.
const (
	// longestStudyStrand is the longest strand of the short scalp groom, in metres.
	longestStudyStrand = .058
	// strandClearance is the allowance for a shaft's radius and the
	// sampled clearance of the scalp, in metres.
	strandClearance = .0005
	// mediumScalpReach is the allowance for the medium parted groom, in metres.
	mediumScalpReach = .32
	// stanceAbduction is how far a wider stance turns each thigh out, in radians.
	stanceAbduction = math.Pi / 36
)

// maleSkinTone is the skin tone of the male study.
var maleSkinTone = SkinTone{
	Melanin:   .57,
	Vascular:  .49,
	Undertone: Chroma{Gold: .16, Olive: .10},
}

// Reference is the editable anatomy of the study: the adult it begins with,
// or the anatomy that replaced it.
func (study Study) Reference() HumanSpec {
	if study.Spec != nil {
		return *study.Spec
	}
	spec := AdultHuman()
	if study.Male {
		spec = AdultMaleHuman().WithSkinTone(maleSkinTone)
	}
	if study.Auricles {
		spec = spec.WithAuricles(AuricleForm{Asymmetry: .025})
	}
	if study.Eyes != nil {
		spec = spec.WithLivingEyes(*study.Eyes)
	}
	if study.Weather != nil {
		spec = spec.WithWeathering(*study.Weather)
	}
	if study.Freckles != nil {
		spec = spec.WithFreckles(*study.Freckles)
	}
	if study.Visage != nil {
		spec = spec.WithVisage(*study.Visage)
	}
	return spec
}

// spec is the adult the study begins with, before its seed is put in.
func (study Study) spec(seed uint64) (HumanSpec, error) {
	spec := study.Reference()
	if study.SkinMarks {
		marks, err := SkinMarks(seed, study.ScarRake)
		if err != nil {
			return spec, err
		}
		spec = spec.WithPaint(marks)
	}
	if study.ThinSkin {
		profile, err := thinSkinProfile(study.Auricles)
		if err != nil {
			return spec, err
		}
		spec = spec.WithSkinTransmission(profile)
	}
	return spec, nil
}

// thinSkinProfile is the study's illustrative layers, in metres. The
// shorter auricle cutoff applies across the thinner pinna walls.
func thinSkinProfile(auricles bool) (thing.ThinTissue, error) {
	outer := tissue.Layer{Thickness: .001, Absorption: maths.RGB(85, 145, 220),
		Backscatter: maths.RGB(230, 300, 390)}
	inner := tissue.Layer{Thickness: .020, Absorption: maths.RGB(30, 65, 110),
		Backscatter: maths.RGB(130, 205, 290)}
	if auricles {
		inner.Thickness = .007
	}
	return thing.NewThinTissue([]tissue.Layer{outer, inner, outer}, .20)
}

// body is the study's adult at rest.
func (study Study) body(seed uint64) (*Human, error) {
	spec, err := study.spec(seed)
	if err != nil {
		return nil, err
	}
	spec = spec.WithSkinMottleSeed(seed)
	if study.SurfaceSkin {
		spec.surfaceSkin = true
	} else {
		spec = spec.WithSkinDiffusion(AdultSkinDiffusion())
	}
	return NewHuman(spec)
}

// ReachPose is the studio reach: the thorax and head turn, and the left
// arm lifts and bends.
func ReachPose() skeleton.Pose {
	return skeleton.Pose{}.With("thorax", skeleton.NewTurn(maths.YAxis, .14)).
		With("head", skeleton.NewTurn(maths.YAxis, -.10)).
		With("left-clavicle", skeleton.NewTurn(maths.ZAxis, .10)).
		With("left-upper-arm", skeleton.NewTurn(maths.ZAxis, .40)).
		With("left-forearm", skeleton.NewTurn(maths.XAxis, -.25))
}

// posed is the study's adult in the study's pose.
func (study Study) posed(seed uint64) (posedStudy, error) {
	body, err := study.body(seed)
	if err != nil {
		return posedStudy{}, err
	}
	var pose skeleton.Pose
	if study.Reaching {
		pose = ReachPose()
	}
	if study.WiderStance {
		pose = pose.With("left-thigh", skeleton.NewTurn(maths.ZAxis, stanceAbduction)).
			With("right-thigh", skeleton.NewTurn(maths.ZAxis, -stanceAbduction))
	}
	if study.Stance.Posed {
		pose = study.Stance.Pose
	}
	if point := study.Stance.LookAt; point != nil {
		if pose, err = body.LookAt(pose, *point); err != nil {
			return posedStudy{}, err
		}
	}
	posed, err := body.Pose(pose)
	return posedStudy{body: body, pose: posed}, err
}

// Make is the study from a scene seed, its eyes looking where the gaze
// says. A zero gaze is the eyes' own.
func (study Study) Make(seed uint64, gaze Gaze) (Made, error) {
	posed, err := study.posed(seed)
	if err != nil {
		return Made{}, err
	}
	groom, err := study.groom(posed.body, seed)
	if err != nil {
		return Made{}, err
	}
	return Frame(posed.pose, gaze, groom)
}

// Rig is the study's skeleton and a pose function over it, from a scene
// seed. The groom is made once, and follows each pose.
func (study Study) Rig(seed uint64) (Rig, error) {
	body, err := study.body(seed)
	if err != nil {
		return Rig{}, err
	}
	groom, err := study.groom(body, seed)
	if err != nil {
		return Rig{}, err
	}
	holding := func(key skeleton.Pose, held *visage.Held) (Made, skeleton.BoneFrames, error) {
		pose, err := body.PoseHolding(key, held)
		if err != nil {
			return Made{}, nil, err
		}
		made, err := Frame(pose, Gaze{}, groom)
		return made, pose, err
	}
	rig := Rig{
		Bones: body.RestSkeleton(),
		Pose: func(key skeleton.Pose) (Made, skeleton.BoneFrames, error) {
			return holding(key, nil)
		},
		Holding: holding,
	}
	if groom != nil {
		rig.Comb = func(key skeleton.Pose, held *visage.Held) error {
			pose, err := body.PoseHolding(key, held)
			if err != nil {
				return err
			}
			_, err = groom.Past(pose.Points(), held)
			return err
		}
	}
	return rig, nil
}

// groom is the study's hair on the body, or none when it has none.
func (study Study) groom(body *Human, seed uint64) (*hair.Groom, error) {
	style, err := study.hairStyle(seed)
	if err != nil || style == (HumanHair{}) {
		return nil, err
	}
	return body.Groom(style)
}

// Extent is the box that holds the study at its pose, with room for the
// strands of its groom.
func (study Study) Extent(seed uint64) (maths.Box, error) {
	posed, err := study.posed(seed)
	if err != nil {
		return maths.Box{}, err
	}
	points := posed.pose.Points()
	bounds := geometry.GrowBox(maths.Box{Min: points[0], Max: points[0]}, points[1:])
	reach := longestStudyStrand + strandClearance
	if study.MediumScalp {
		reach = mediumScalpReach
	}
	if study.Grizzled {
		reach = max(reach, 1.1*grizzledBeardLength+strandClearance)
	}
	if study.Hair != nil {
		// a hair the wind has pulled out is longer than the beard
		reach = max(reach, 1.6*study.Hair.Beard+strandClearance)
		if study.Hair.Cut != nil {
			long, err := study.Hair.Cut.Reach()
			if err != nil {
				return maths.Box{}, err
			}
			reach = max(reach, long)
		}
	}
	margin := maths.V(reach, reach, reach)
	return maths.Box{Min: bounds.Min.Sub(margin), Max: bounds.Max.Add(margin)}, nil
}
