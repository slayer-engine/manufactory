package primates

import (
	"fmt"
	"slices"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// HumanSpec describes an adult female reference. Stature is in metres.
// LegLength scales the ground-to-pelvis distance before stature scaling.
// Torso supplies the build and soft tissues. Joint motion belongs to Pose.
type HumanSpec struct {
	Torso     Torso
	Stature   float64
	LegLength float64
}

// AdultHuman is a 1.70 m neutral standing specimen.
func AdultHuman() HumanSpec {
	return HumanSpec{Torso: Adult(), Stature: humanHeight, LegLength: 1}
}

const (
	humanHeight = 1.70
	pelvisY     = .80
)

func (spec HumanSpec) check() error {
	if !between(spec.Stature, 1.45, 2.05) || !between(spec.LegLength, .90, 1.10) {
		return fmt.Errorf("adult human: stature or leg proportion outside range")
	}
	torso := spec.Torso
	if torso.LegacyContour || torso.ProximalArms || torso.LateralAttachment ||
		torso.LeftArm != 0 || torso.RightArm != 0 || torso.Pitch != 0 || torso.Twist != 0 {
		return fmt.Errorf("adult human: use native geometry and named joint poses")
	}
	return torso.Check()
}

// point maps the authored anatomy into the specimen's proportions while
// preserving the ground, pelvis landmark and stature.
func (spec HumanSpec) point(point maths.Vec) maths.Vec {
	pelvis := pelvisY * spec.LegLength
	height := point.Y * spec.LegLength
	if point.Y > pelvisY {
		height = pelvis + (point.Y-pelvisY)*(humanHeight-pelvis)/(humanHeight-pelvisY)
	}
	return maths.V(point.X*spec.Torso.Width, height, point.Z*spec.Torso.Depth).
		Scale(spec.Stature / humanHeight)
}

// Human holds an indexed exterior and its persistent rest binding.
type Human struct {
	spec    HumanSpec
	points  []maths.Vec
	chart   []maths.Vec
	faces   [][3]int
	tissue  []tissueMotion
	binding *skeleton.Skin
}

// NewHuman constructs and binds one native adult skin.
func NewHuman(spec HumanSpec) (*Human, error) {
	if err := spec.check(); err != nil {
		return nil, err
	}
	anatomy := newHumanAnatomy(spec)
	bones, err := anatomy.skeleton()
	if err != nil {
		return nil, err
	}
	model := anatomy.build()
	points := make([]maths.Vec, len(model.vertices))
	chart := make([]maths.Vec, len(model.vertices))
	tissue := make([]tissueMotion, len(model.vertices))
	for i, vertex := range model.vertices {
		points[i] = spec.point(vertex.point)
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
		tissue: tissue, binding: binding}, nil
}

// RestPoints and Faces return copies in stable vertex and face order.
func (human *Human) RestPoints() []maths.Vec { return slices.Clone(human.points) }

// Faces returns the triangles shared by all poses.
func (human *Human) Faces() [][3]int { return slices.Clone(human.faces) }

// HumanPose holds the final skin points and the concurrent attachment frames.
type HumanPose struct {
	human  *Human
	points []maths.Vec
	bones  *skeleton.SkinPose
}

// Pose binds the head, arms, legs and digits to the named joint turns and
// then adds soft-tissue displacement to the chest.
func (human *Human) Pose(pose skeleton.Pose) (*HumanPose, error) {
	placed, err := human.binding.Pose(pose)
	if err != nil {
		return nil, err
	}
	points := placed.Points()
	human.moveTissue(placed, points)
	return &HumanPose{human: human, points: points, bones: placed}, nil
}

// Points returns a copy of the posed positions for surface attachments.
func (pose *HumanPose) Points() []maths.Vec { return slices.Clone(pose.points) }

// Frame returns the named rest-to-posed frame for a rigid attachment.
func (pose *HumanPose) Frame(name string) (skeleton.Frame, bool) {
	return pose.bones.Frame(name)
}

// Surface builds a smooth mesh with stable native paint coordinates. A nil
// material uses the existing torso paint as a base for the full exterior.
func (pose *HumanPose) Surface(material *thing.Material) (thing.Thing, error) {
	faces := pose.human.faces
	shape, err := mesh.NewWithRestPoints(pose.points, pose.human.chart, faces,
		geometry.AreaNormals(pose.points, faces), true)
	if err != nil {
		return thing.Thing{}, err
	}
	if material == nil {
		paint := pose.human.spec.Torso
		paint.Width, paint.Depth = 1, 1
		material = &thing.Material{Name: "adult human skin", Gloss: .025, Index: 1.40,
			Satin: .72, Texture: humanSkin{base: skin{spec: paint}}}
	}
	return thing.Thing{Shape: shape, Material: material}, nil
}
