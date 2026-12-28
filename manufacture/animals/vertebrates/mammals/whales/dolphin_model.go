package whales

import (
	"math"
	"slices"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/swimming"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// dolphinModel is a species' shape at its own length, and its skin, cut from
// the field on first use and shared by every animal of the species.
type dolphinModel struct {
	shape    *dolphinShape
	skinOnce sync.Once
	skin     dolphinSkin
}

// newDolphinModel lays out a species at its length in metres.
func newDolphinModel(form *DolphinForm, length float64) *dolphinModel {
	const whole = 100 // hundredths
	return &dolphinModel{shape: newDolphinShape(form, length/whole)}
}

// cut is the species' skin.
func (model *dolphinModel) cut() dolphinSkin {
	model.skinOnce.Do(func() { model.skin = cutSkin(model.shape) })
	return model.skin
}

// dolphinAnimal is one dolphin, ready to be posed: its skin bound to bones
// of its own length, and the parts that are not skin.
type dolphinAnimal struct {
	shape  *dolphinShape // at its own length
	bones  *skeleton.Skeleton
	bound  *skeleton.Skin
	rest   []maths.Vec // where its paint is, without its own fin
	faces  [][3]int
	blow   []blowPoint
	lids   []lidPoint
	skin   *thing.Material
	teeth  [2]*mesh.Mesh // upper and lower
	tooth  *thing.Material
	tongue *mesh.Mesh
	flesh  *thing.Material
	eye    *mesh.Mesh
	eyes   *thing.Material
}

// blowPoint is a point of the skin by the blowhole, and how far it goes in
// when that is wide open.
type blowPoint struct {
	index int
	by    maths.Vec
}

// animal makes one dolphin of the species, so many metres long.
func (model *dolphinModel) animal(self DolphinSelf, length, satin float64) (*dolphinAnimal, error) {
	const whole = 100 // hundredths
	size := length / whole / model.shape.unit
	cut := model.cut()
	made := &dolphinAnimal{faces: cut.faces,
		shape: newDolphinShape(model.shape.form, model.shape.unit*size)}
	var err error
	if made.bones, err = made.shape.bones(); err != nil {
		return nil, err
	}
	own := make([]maths.Vec, len(cut.points))
	made.rest = make([]maths.Vec, len(cut.points))
	for i, p := range cut.points {
		made.rest[i] = p.Scale(size)
		own[i] = model.shape.ownFin(p, self.Fin).Scale(size)
	}
	weigh := model.shape.weigh(made.bones, orcaSpans(made.bones, 1/size))
	made.bound, err = made.bones.BindSkin(skeleton.SkinInput{Points: own,
		Weigh: func(index int, _ maths.Vec) []skeleton.Influence {
			return weigh(cut.points[index])
		}})
	if err != nil {
		return nil, err
	}
	made.blow = made.shape.blowPoints(made.rest)
	made.lids = made.shape.lidPoints(made.rest)
	made.dress(newDolphinPaint(model.shape, self, size), satin)
	return made, made.fittings()
}

// orcaSpans is the skull and column of a whale as its skin is bound to
// them, with every length made so many times as long.
func orcaSpans(bones *skeleton.Skeleton, times float64) []mammals.Span {
	spans := orcaAxis(bones)
	for i := range spans {
		spans[i].Middle *= times
		spans[i].Run *= times
	}
	return spans
}

// ownFin moves a point of the species' fin to where this animal has it: up
// or down with its height, back with its lean, and in where it has a nick.
func (made *dolphinShape) ownFin(p maths.Vec, own DolphinOwnFin) maths.Vec {
	unit := made.unit
	foot := made.form.Fin.Foot * unit
	out := p.Y - foot
	if out <= 0 || p.X < made.fin.tip-2*unit || p.X > made.fin.front+unit {
		return p
	}
	share := out / made.fin.long
	back := made.body.at(p.X).top - foot
	clear := orcaStep(back, back+1.5*unit, out)
	front, rear, _, _ := made.fin.edges(out)
	p.X -= clear * own.Lean * unit * share * share
	near := orcaClamp01((p.X - rear) / math.Max(front-rear, unit/10))
	for _, nick := range own.Nicks {
		across := (share - nick[0]) * made.fin.long / (nick[2] * unit)
		p.X += clear * nick[1] * unit * orcaSlit(across, 1) *
			math.Max(0, 1-2.2*near)
	}
	p.Y += clear * (or1(own.Height) - 1) * (out - back)
	return p
}

// How the blowhole opens: a hollow this deep, long and wide, in hundredths.
// Chosen by eye: a coin's breadth on a two metre dolphin.
const (
	blowDeep = 1.15
	blowLong = .62
	blowWide = 1.05 // of the shut line's half width
	blowWall = 2.4  // how steep its sides are
)

// blowPoints is every point of the skin that moves when it breathes.
func (made *dolphinShape) blowPoints(rest []maths.Vec) []blowPoint {
	unit := made.unit
	half := made.form.Blowhole.Half * unit
	var moved []blowPoint
	for i, p := range rest {
		across := p.Z / (blowWide * half)
		line := made.blow.X + dolphinSlitHorn*unit*(p.Z/half)*(p.Z/half)/2
		along := (p.X - line) / (blowLong * unit)
		left := 1 - along*along - across*across
		if left <= 0 || p.Y < made.blow.Y-3*unit {
			continue
		}
		deep := orcaStep(0, 1, math.Min(blowWall*left, 1))
		moved = append(moved, blowPoint{i, maths.V(0, -blowDeep*unit*deep, 0)})
	}
	return moved
}

// dress makes the skin's material: its colour, dry, and over it a clear film
// of water that is told apart from it, so either can be changed alone.
func (made *dolphinAnimal) dress(paint dolphinPaint, satin float64) {
	const water = 1.34 // refractive index of the film
	colours := made.shape.form.Colours
	made.skin = &thing.Material{Name: "dolphin skin", Texture: paint,
		Colour: colours.Rear, Gloss: 1, Index: water, Satin: satin}
	made.tooth = &thing.Material{Name: "dolphin tooth", Colour: colours.Tooth,
		Gloss: 1, Index: water, Satin: .2}
	made.flesh = &thing.Material{Name: "dolphin tongue", Colour: colours.Mouth,
		Gloss: 1, Index: water, Satin: .3}
	made.eyes = &thing.Material{Name: "dolphin eye", Colour: colours.Iris,
		Texture: dolphinIris{iris: colours.Iris, pupil: colours.Pupil,
			radius: made.shape.form.Eye.Radius * made.shape.unit},
		Gloss: 1, Index: water, Satin: .03}
}

// fittings makes the eyeball and both rows of teeth.
func (made *dolphinAnimal) fittings() error {
	const sides = 40 // round the middle of an eye
	radius := made.shape.form.Eye.Radius * made.shape.unit
	ball := geometry.Ball[[3]maths.Vec](sides)
	normals := make([][3]maths.Vec, len(ball))
	for i, face := range ball {
		normals[i] = face
		for corner := range face {
			ball[i][corner] = face[corner].Scale(radius)
		}
	}
	var err error
	if made.eye, err = geometry.FaceMesh(ball, normals); err != nil {
		return err
	}
	for row := range made.teeth {
		points, faces := made.shape.teeth(row == 1)
		if len(faces) == 0 {
			continue
		}
		made.teeth[row], err = mesh.New(points, faces,
			geometry.UnitNormals(points, faces), true)
		if err != nil {
			return err
		}
	}
	points, faces := made.shape.tongue()
	made.tongue, err = mesh.New(points, faces,
		geometry.UnitNormals(points, faces), true)
	return err
}

// A tooth, in hundredths of the length: a small cone. Chosen by eye from what
// is said of them: many, small and sharp.
const (
	toothRadius = .055
	toothHigh   = .24
	toothRoot   = .08 // how far its foot is set in
	toothIn     = .80 // how far out on the beak the row lies, of its width
	toothFirst  = 1.1 // from the beak's tip to the first
	toothLast   = 2.2 // from the mouth's corner to the last
	toothLean   = .25 // how far it leans back, of its height
	toothSides  = 7   // round a tooth
)

// teeth is one jaw's teeth, as the animal is made, with its mouth open.
func (made *dolphinShape) teeth(lower bool) ([]maths.Vec, [][3]int) {
	form, unit := made.form, made.unit
	from, to := form.Mouth.Tip[0]+toothFirst, form.Mouth.Corner[0]-toothLast
	var points []maths.Vec
	var faces [][3]int
	up := -1.
	if lower {
		up = 1
	}
	for tooth := range form.Mouth.Teeth {
		along := from + (to-from)*(float64(tooth)+.5)/float64(form.Mouth.Teeth)
		x := made.along(along)
		share := (x - made.corner.X) / made.mouthLong
		y := made.corner.Y + share*made.mouthLong*math.Tan(made.mouthRise)
		one := made.beak.at(x)
		high := math.Abs(one.height(y))
		out := one.wide * math.Pow(math.Max(0, 1-math.Pow(high, one.corner)),
			1/one.corner) * toothIn
		for _, side := range orcaSides {
			foot := maths.V(x, y-up*toothRoot*unit, side.sign*out)
			tip := foot.Add(maths.V(-toothLean*toothHigh*unit,
				up*(toothHigh+toothRoot)*unit, 0))
			if lower {
				foot, tip = made.opened(foot), made.opened(tip)
			}
			points, faces = cone(points, faces, foot, tip, toothRadius*unit)
		}
	}
	return points, faces
}

// opened is where a point of the shut lower jaw is when the mouth is open as
// it is made.
func (made *dolphinShape) opened(p maths.Vec) maths.Vec {
	from := p.Sub(made.corner)
	return made.corner.Add(maths.Rotation(maths.ZAxis, -dolphinOpen).Out(from))
}

// cone adds a closed cone to points and faces, from its foot to its tip.
func cone(points []maths.Vec, faces [][3]int, foot, tip maths.Vec,
	radius float64) ([]maths.Vec, [][3]int) {
	way := tip.Sub(foot).Unit()
	side := way.Cross(maths.ZAxis).Unit()
	over := way.Cross(side)
	first := len(points)
	points = append(points, foot, tip)
	for i := range toothSides {
		angle := 2 * math.Pi * float64(i) / toothSides
		points = append(points, foot.Add(side.Scale(radius*math.Cos(angle))).
			Add(over.Scale(radius*math.Sin(angle))))
	}
	for i := range toothSides {
		a, b := first+2+i, first+2+(i+1)%toothSides
		faces = append(faces, [3]int{a, b, first + 1}, [3]int{b, a, first})
	}
	return points, faces
}

// posed is the dolphin at a moment of its swim: its skin first, then its
// teeth, its tongue and its eyes.
func (made *dolphinAnimal) posed(now swimming.Moment) ([]thing.Thing, error) {
	placed, err := made.bound.Pose(now.Pose)
	if err != nil {
		return nil, err
	}
	points := placed.Points()
	skull, _ := placed.Frame(dolphinSkull)
	for _, one := range made.blow {
		points[one.index] = points[one.index].
			Add(skull.Direction(one.by).Scale(now.Blow))
	}
	for _, one := range made.lids {
		points[one.index] = points[one.index].Add(skull.Direction(
			made.shape.shutBy(made.rest[one.index], one.angle*now.Lids)))
	}
	faces := slices.Clone(made.faces)
	skin, err := mesh.NewWithRestPoints(points, made.rest, faces,
		geometry.UnitNormals(points, faces), true)
	if err != nil {
		return nil, err
	}
	parts := []thing.Thing{{Shape: skin, Material: made.skin,
		Motion: thing.Still(maths.Local())}}
	for row, name := range []string{dolphinSkull, dolphinJaw} {
		if made.teeth[row] == nil {
			continue
		}
		frame, _ := placed.Frame(name)
		parts = append(parts, thing.Thing{Shape: made.teeth[row],
			Material: made.tooth, Motion: thing.Still(frame.Place(maths.Local()))})
	}
	jaw, _ := placed.Frame(dolphinJaw)
	parts = append(parts, thing.Thing{Shape: made.tongue, Material: made.flesh,
		Motion: thing.Still(jaw.Place(maths.Local()))})
	for _, side := range orcaSides {
		frame, _ := placed.Frame(dolphinEyeball + side.name)
		parts = append(parts, thing.Thing{Shape: made.eye, Material: made.eyes,
			Motion: thing.Still(frame.Place(made.shape.eyeball(side.sign)))})
	}
	return parts, nil
}

// eyeball is where an eye's ball sits at rest, its own z looking out.
func (made *dolphinShape) eyeball(side float64) maths.Subspace {
	out := maths.V(made.eyeOut.X, made.eyeOut.Y, side*made.eyeOut.Z)
	across := maths.YAxis.Cross(out).Unit()
	return maths.Subspace{Origin: maths.V(made.eye.X, made.eye.Y, side*made.eye.Z),
		Orientation: maths.Orientation{X: across, Y: out.Cross(across), Z: out}}
}
