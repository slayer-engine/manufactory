package primates

import (
	"fmt"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/pigment"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// AdultAnatomy selects the reference chest and external pelvic form.
// Head, skin, hair, body proportions and pose are configured independently.
type AdultAnatomy uint8

const (
	FemaleAnatomy AdultAnatomy = iota
	MaleAnatomy
)

// HumanSpec describes an adult reference. Stature is in metres.
// LegLength scales the ground-to-pelvis distance before stature scaling.
// Torso supplies global breadth, depth, and chest shape. Proportions
// adjusts regional dimensions. Joint motion belongs to Pose.
type HumanSpec struct {
	Anatomy          AdultAnatomy
	Torso            Torso
	Stature          float64
	LegLength        float64
	Proportions      AdultProportions
	Breasts          BreastForm
	Vulvar           VulvarForm
	skinMottle       pigment.Mottle
	skinDiffusion    thing.SubsurfaceProfile
	skinTransmission thing.ThinTissue
	surfaceSkin      bool // no pores in relief, for a tracer without them
	auricles         *AuricleForm
	living           *LivingEyes    // nil for the plain painted globes
	weather          *Weathering    // nil for the smooth skin of the reference
	freckles         *Freckling     // nil for skin without any
	visage           *visage.Person // nil for the reference's own head
}

// AdultHuman is the 1.70 m female reference in a neutral standing pose.
func AdultHuman() HumanSpec {
	return HumanSpec{Torso: Adult(), Stature: humanHeight, LegLength: 1,
		Vulvar:     VulvarForm{Asymmetry: .064},
		skinMottle: pigment.Mottle{Scale: .062, Strength: .13}}
}

// AdultMaleHuman uses the same frame and face with a male chest and pelvis.
func AdultMaleHuman() HumanSpec {
	spec := AdultHuman()
	spec.Anatomy = MaleAnatomy
	spec.Torso.Left = Side{
		Width: .080, Projection: .032, Height: .007,
		AreolaRadius: .013, PapillaRadius: .0032, PapillaProjection: .0027,
	}
	spec.Torso.Right = Side{
		Width: .078, Projection: .030, Height: .005,
		AreolaRadius: .0126, PapillaRadius: .0030, PapillaProjection: .0025,
	}
	return spec
}

const (
	humanHeight = 1.70
	pelvisY     = .80
)

// check validates the authored anatomy and configuration before constructing the mesh.
func (spec HumanSpec) check() error {
	if spec.Anatomy > MaleAnatomy {
		return fmt.Errorf("adult human: unknown anatomy %d", spec.Anatomy)
	}
	if !between(spec.Stature, 1.45, 2.05) || !between(spec.LegLength, .90, 1.10) {
		return fmt.Errorf("adult human: stature or leg proportion outside range")
	}
	if !spec.skinMottle.Valid() {
		return fmt.Errorf("adult human: invalid skin mottle scale or strength")
	}
	torso := spec.Torso
	if torso.LegacyContour || torso.ProximalArms || torso.LateralAttachment ||
		torso.LeftArm != 0 || torso.RightArm != 0 || torso.Pitch != 0 || torso.Twist != 0 {
		return fmt.Errorf("adult human: use native geometry and named joint poses")
	}
	if spec.Anatomy == MaleAnatomy {
		if spec.Breasts != (BreastForm{}) {
			return fmt.Errorf("adult human: breast form requires female anatomy")
		}
		return torso.Check()
	}
	if !spec.Breasts.valid() {
		return fmt.Errorf("adult human: breast form outside sculpting bounds")
	}
	return torso.check(0)
}

// Human holds an indexed exterior and its persistent rest binding.
type Human struct {
	spec         HumanSpec
	points       []maths.Vec
	chart        []maths.Vec
	faces        [][3]int
	lashMargins  [2]lidMargin
	headVertices headVertices
	digitHair    []digitHairPatch
	earFaces     [2]int
	tissue       []tissueMotion
	binding      *skeleton.Skin
	diffusion    thing.Subsurface
	living
}

// living is what a human keeps of a living face, all of it empty for a plain
// one: its shape, the corners along the lids' edges, how each skin point goes
// with the lids, and which points were placed outright.
type living struct {
	face     *faceShape
	lidRings [2]lidRings
	lids     []lidHold
	set      []bool
	// worn is the visage of an adult who has one.
	worn *worn
	// orbits are where the eyes stand.
	orbits eyeOrbits
	// cuts are the finer skin's, chosen when they are first asked for.
	cuts *skinCuts
}

// Validate checks the native adult specification without constructing a mesh.
func (spec HumanSpec) Validate() error {
	_, err := spec.resolved()
	return err
}

// resolved checks the human specification and fills omitted controls with defaults.
func (spec HumanSpec) resolved() (HumanSpec, error) {
	if err := spec.check(); err != nil {
		return HumanSpec{}, err
	}
	proportions, err := spec.Proportions.resolved()
	if err != nil {
		return HumanSpec{}, err
	}
	spec.Proportions = proportions
	vulvar, err := spec.Vulvar.resolved()
	if err != nil {
		return HumanSpec{}, err
	}
	spec.Vulvar = vulvar
	if spec.auricles != nil {
		auricles, err := spec.auricles.resolved()
		if err != nil {
			return HumanSpec{}, err
		}
		spec.auricles = &auricles
	}
	if spec.living != nil {
		eyes, err := spec.living.resolved()
		if err != nil {
			return HumanSpec{}, err
		}
		spec.living = &eyes
	}
	if spec.weather != nil {
		if err := spec.weather.check(); err != nil {
			return HumanSpec{}, err
		}
		if spec.living == nil {
			return HumanSpec{}, fmt.Errorf(
				"adult human: a weathered face needs living eyes")
		}
	}
	if spec.freckles != nil {
		if err := spec.freckles.check(); err != nil {
			return HumanSpec{}, err
		}
	}
	return spec, spec.checkVisage()
}

// NewHuman constructs and binds one native adult skin.
func NewHuman(spec HumanSpec) (*Human, error) {
	spec, err := spec.resolved()
	if err != nil {
		return nil, err
	}
	diffusion, err := thing.NewSubsurface(spec.skinDiffusion)
	if err != nil {
		return nil, err
	}
	anatomy := newHumanAnatomy(spec)
	if anatomy.visage, err = spec.head(); err != nil {
		return nil, err
	}
	bones, err := anatomy.skeleton()
	if err != nil {
		return nil, err
	}
	model, err := anatomy.build()
	if err != nil {
		return nil, err
	}
	points := make([]maths.Vec, len(model.vertices))
	chart := make([]maths.Vec, len(model.vertices))
	tissue := make([]tissueMotion, len(model.vertices))
	for i, vertex := range model.vertices {
		points[i] = spec.measure(vertex.point, vertex.site)
		chart[i], tissue[i] = vertex.chart, vertex.tissue
	}
	binding, err := bones.BindSkin(skeleton.SkinInput{
		Points: points, Blend: skeleton.RigidSkin,
		Weigh: func(index int, _ maths.Vec) []skeleton.Influence {
			return model.vertices[index].weights.influences(bones)
		},
	})
	if err != nil {
		return nil, err
	}
	return &Human{spec: spec, points: points, chart: chart, faces: model.faces,
		lashMargins: model.lashMargins, headVertices: model.headVertices, digitHair: model.digitHair, earFaces: model.earFaces,
		tissue: tissue, binding: binding, diffusion: diffusion, living: model.living()}, nil
}

// living is what the built mesh has of a living face.
func (model *humanMesh) living() living {
	if model.face == nil {
		return living{}
	}
	made := living{face: model.face, lidRings: model.lidRings, orbits: orbitsOf(nil), cuts: &skinCuts{},
		lids: make([]lidHold, len(model.vertices)), set: make([]bool, len(model.vertices))}
	for i, vertex := range model.vertices {
		made.lids[i], made.set[i] = vertex.lid, vertex.set
	}
	if made.worn = model.worn; made.worn != nil {
		made.orbits = orbitsOf(made.worn.head)
		for _, vertex := range model.vertices {
			made.worn.from = append(made.worn.from, vertex.skin-1)
			made.worn.keep = append(made.worn.keep, vertex.keep)
		}
	}
	return made
}

// RestPoints returns the measured neutral geometry in stable vertex order.
func (human *Human) RestPoints() []maths.Vec { return slices.Clone(human.points) }

// PaintPoints returns the canonical material chart in the same vertex order
// as RestPoints. Place pigment masks against these coordinates. Every pose
// interpolates the same points on its corresponding triangles.
func (human *Human) PaintPoints() []maths.Vec { return slices.Clone(human.chart) }

// Faces returns the triangles shared by all poses.
func (human *Human) Faces() [][3]int { return slices.Clone(human.faces) }

// HumanPose holds the final skin points and the concurrent attachment frames.
type HumanPose struct {
	human  *Human
	points []maths.Vec
	bones  *skeleton.SkinPose
	// visage is the head of an adult who has one, doing what its face does.
	visage *visage.Head
	// held is what the lips are closed round, where it is, or nil.
	held *visage.Held
}

// Pose binds the head, arms, legs and digits to the named joint turns and
// then adds soft-tissue displacement to the chest.
func (human *Human) Pose(pose skeleton.Pose) (*HumanPose, error) {
	return human.PoseHolding(pose, nil)
}

// PoseHolding is Pose with the lips closed round something, as a pipe's bit. It is
// told where it is in the posed figure's own space, in metres. It needs a visage,
// and nothing is held where it is nil.
func (human *Human) PoseHolding(pose skeleton.Pose, held *visage.Held) (*HumanPose, error) {
	if held != nil && human.worn == nil {
		return nil, fmt.Errorf("adult human: only a visage has lips to hold with")
	}
	placed, err := human.binding.Pose(pose)
	if err != nil {
		return nil, err
	}
	return human.poseFromSkin(placed, held)
}

// poseFromSkin prepares the posed human surface from skinned points and tissue adjustments.
func (human *Human) poseFromSkin(placed *skeleton.SkinPose, held *visage.Held) (*HumanPose, error) {
	points := placed.Points()
	human.moveTissue(placed, points)
	made := &HumanPose{human: human, points: points, bones: placed, held: held}
	if human.worn == nil {
		human.moveLids(placed, points)
		return made, nil
	}
	var err error
	made.visage, err = human.moveFace(placed, points, held)
	return made, err
}

// Points returns a copy of the posed positions for surface attachments.
func (pose *HumanPose) Points() []maths.Vec { return slices.Clone(pose.points) }

// Frame returns the named rest-to-posed frame for a rigid attachment.
func (pose *HumanPose) Frame(name string) (skeleton.Frame, bool) {
	return pose.bones.Frame(name)
}

// Surface builds a smooth mesh with stable native paint coordinates. A nil
// material uses the human's authored pigment and scattering responses. The wet
// film on a weathered face is not in it: Frame makes both.
func (pose *HumanPose) Surface(material *thing.Material) (thing.Thing, error) {
	if pose.human.spec.living != nil {
		made, err := pose.livingSurface(material)
		if err != nil {
			return thing.Thing{}, err
		}
		return made[0], nil
	}
	faces := pose.human.faces
	shape, err := mesh.NewWithRestPoints(pose.points, pose.human.chart, faces,
		geometry.AreaNormals(pose.points, faces), true)
	if err != nil {
		return thing.Thing{}, err
	}
	if material == nil {
		skin := newHumanSkin(pose.human.spec)
		coloured, err := pose.human.spec.freckled(skin)
		if err != nil {
			return thing.Thing{}, err
		}
		material = &thing.Material{Name: "adult human skin", Gloss: .025, Index: 1.40,
			Satin: .72, Texture: coloured, Finish: skin, Subsurface: pose.human.diffusion,
			ThinTissue: pose.human.spec.skinTransmission}
		if pose.human.spec.surfaceSkin {
			material.Finish = nil
		}
	}
	return thing.Thing{Shape: shape, Material: material}, nil
}
