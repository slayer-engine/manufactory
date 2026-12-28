package primates

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// WithVisage gives the adult a head of package visage in place of the
// reference's: one that stands a close look, is somebody by numbers, and
// whose face moves. It needs living eyes. Everything that is painted, grown
// or worn by the paint chart lies on it as it does on the reference.
func (spec HumanSpec) WithVisage(who visage.Person) HumanSpec {
	spec.visage = &who
	return spec
}

// checkVisage refuses a visage that the rest of the adult cannot wear.
func (spec HumanSpec) checkVisage() error {
	if spec.visage == nil {
		return nil
	}
	if spec.living == nil {
		return fmt.Errorf("adult human: a visage needs living eyes")
	}
	return spec.visage.Check()
}

// eyesApart is how far the pupils of the reference adult are from each other,
// in a visage's millimetres.
const eyesApart = 2 * eyeHalfSpacing / millimetre

// eyeOrbits are where both of an adult's eyes stand, the left one first.
type eyeOrbits [len(humanSides)]eyeOrbit

// orbitsOf are where an adult's eyes stand: in a visage where its lids are,
// and in one without where the reference's do.
func orbitsOf(head *visage.Head) eyeOrbits {
	var made eyeOrbits
	for i, side := range humanSides {
		made[i] = side.orbit()
	}
	if head == nil {
		return made
	}
	for i, eye := range head.Eyes() {
		usual := humanSides[i].at(eyesApart/2, 0, 0)
		moved := eye.Middle.Sub(usual).Scale(millimetre)
		made[i].centre = made[i].centre.Add(moved)
	}
	return made
}

// head makes the visage the adult asks for, or none. Its eyes are where the
// reference's are unless it says otherwise.
func (spec HumanSpec) head() (*visage.Head, error) {
	if spec.visage == nil {
		return nil, nil
	}
	who := *spec.visage
	who.Numbers = map[string]float64{"pupils": eyesApart, "eye-depth": 0}
	for name, value := range spec.visage.Numbers {
		who.Numbers[name] = value
	}
	return visage.New(who)
}

// worn is the visage an adult wears: the head, which of its skin's points
// each of the adult's own is, or minus one, and how much of the face's moves
// that point keeps where the neck joins the body.
type worn struct {
	head *visage.Head
	from []int
	keep []float64
	rest []maths.Vec
}

// Face bones carry what a visage's face does, as the eyelids' bone does a
// blink: each is a child of the head and named for its action, as
// face-smile, or left-face-smile for one side of it alone. Turn it about X;
// a degree is a hundredth of as far as the action goes.
const faceBone = "face-"

// faceTurn is the turn of a face bone, in radians, at which its action has
// gone as far as it goes.
const faceTurn = 100 * maths.Degree

// faceSides are the parts of a face that a face bone may be of.
var faceSides = [...]string{"", "left-", "right-"}

// faceBones are the bones of a visage's face, after all others.
func faceBones() ([]humanBone, error) {
	actions, err := visage.Actions()
	if err != nil {
		return nil, err
	}
	at := headPosition(maths.V(0, eyeHeight, 0))
	var bones []humanBone
	for _, one := range actions {
		for _, side := range faceSides {
			bones = append(bones, humanBone{side + faceBone + one.Name, "head",
				at, at.Add(maths.V(0, 0, globeRadius)), .003, proportionSite{}})
		}
	}
	return bones, nil
}

// WithFace is a pose with the face doing something as well: its actions as
// turns of the face bones. The eyes are aimed with Human.LookAt.
func WithFace(pose skeleton.Pose, face visage.Expression) (skeleton.Pose,
	error,
) {
	if face.Look != [2]float64{} {
		return pose, fmt.Errorf("adult human: aim living eyes with LookAt")
	}
	if err := face.Check(); err != nil {
		return pose, err
	}
	for i, amounts := range [...]map[string]float64{face.Actions, face.Left,
		face.Right} {
		for name, amount := range amounts {
			pose = pose.With(faceSides[i]+faceBone+name,
				skeleton.NewTurn(maths.XAxis, amount*faceTurn))
		}
	}
	return pose, nil
}

// expression reads what a face does off posed bones.
func expression(bones *skeleton.SkinPose) (visage.Expression, error) {
	face := visage.Expression{Actions: map[string]float64{},
		Left: map[string]float64{}, Right: map[string]float64{}}
	actions, err := visage.Actions()
	if err != nil {
		return face, err
	}
	const least = 1e-6 // of an action: less than this is rest
	for _, one := range actions {
		for i, into := range [...]map[string]float64{face.Actions, face.Left,
			face.Right} {
			way := facing(bones, faceSides[i]+faceBone+one.Name)
			amount := math.Atan2(-way.Y, way.Z) / faceTurn
			if math.Abs(amount) > least {
				into[one.Name] = amount
			}
		}
	}
	return face, nil
}

// expressed is where the head's skin is at rest with the face doing what the
// bones say, and the head as it then is. A face at rest gives none.
func (human *Human) expressed(bones *skeleton.SkinPose, held *visage.Held) (
	[]maths.Vec, *visage.Head, error,
) {
	face, err := expression(bones)
	if err != nil {
		return nil, nil, err
	}
	head := human.worn.head
	if held == nil && len(face.Actions)+len(face.Left)+len(face.Right) == 0 {
		return nil, head, nil
	}
	if head, err = head.Express(face); err != nil {
		return nil, nil, err
	}
	head = head.Holding(human.inVisage(bones, held))
	skin, err := head.Skin(visageLevels)
	if err != nil {
		return nil, nil, err
	}
	scale := millimetre * human.spec.Stature / humanHeight
	moved := make([]maths.Vec, len(human.points))
	for i, from := range human.worn.from {
		if from >= 0 {
			moved[i] = skin.Points[from].Sub(human.worn.rest[from]).
				Scale(scale * human.worn.keep[i])
		}
	}
	return moved, head, nil
}

// inVisage is something held in the posed figure's space as the visage has it, in
// its own millimetres and with the head at rest.
func (human *Human) inVisage(bones *skeleton.SkinPose, held *visage.Held) *visage.Held {
	if held == nil {
		return nil
	}
	const step = 10 // millimetres, to measure the way there by
	head, _ := bones.Frame("head")
	out := func(at maths.Vec) maths.Vec {
		return head.Apply(human.spec.point(fromVisage(at)))
	}
	mouth := maths.V(0, -70, 25) // of the usual adult
	from := out(mouth)
	var ways [3]maths.Vec
	for i, axis := range [...]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		ways[i] = out(mouth.Add(axis.Scale(step))).Sub(from).Scale(1.0 / step)
	}
	turned := func(way maths.Vec) maths.Vec {
		return maths.V(way.Dot(ways[0])/ways[0].Dot(ways[0]),
			way.Dot(ways[1])/ways[1].Dot(ways[1]), way.Dot(ways[2])/ways[2].Dot(ways[2]))
	}
	made := &visage.Held{Sections: slices.Clone(held.Sections)}
	for i, one := range made.Sections {
		made.Sections[i] = visage.HeldSection{Middle: mouth.Add(turned(one.Middle.Sub(from))),
			Side: turned(one.Side).Unit(),
			Wide: one.Wide / ways[0].Len(), High: one.High / ways[1].Len()}
	}
	return made
}

// moveFace carries the skin with the face, and the lids round the eyes.
func (human *Human) moveFace(bones *skeleton.SkinPose,
	points []maths.Vec, held *visage.Held,
) (*visage.Head, error) {
	moved, doing, err := human.expressed(bones, held)
	if err != nil {
		return nil, err
	}
	head, _ := bones.Frame("head")
	turns := human.lidTurnsOf(bones)
	for i, hold := range human.lids {
		by, rest := maths.Vec{}, human.points[i]
		if moved != nil {
			by = moved[i]
			rest = rest.Add(by)
		}
		if hold.upper != 0 || hold.lower != 0 {
			by = by.Add(turns.carry(rest, hold))
		}
		if by != (maths.Vec{}) {
			points[i] = points[i].Add(head.Direction(by))
		}
	}
	return doing, nil
}

// How the inside of a mouth looks, as linear reflectance, picked by eye: teeth
// that are young and teeth that have had a lifetime of tobacco and tea, gums
// and tongue.
var (
	toothColour    = maths.RGB(.58, .52, .40)
	oldToothColour = maths.RGB(.34, .26, .15)
	gumColour      = maths.RGB(.46, .19, .16)
	tongueColour   = maths.RGB(.44, .20, .17)
)

// mouthMaterial is what a part of the mouth is made of, on somebody whose face
// has had so many of its years, from nought to one. All of it is wet.
func mouthMaterial(part string, years float64) *thing.Material {
	made := &thing.Material{Name: "living " + strings.ReplaceAll(part, "-", " "),
		Colour: gumColour, Gloss: .8, Index: tearIndex, Satin: .30}
	switch {
	case strings.HasSuffix(part, "teeth"):
		made.Colour = mixLight(toothColour, oldToothColour, years)
		made.Index, made.Satin = 1.62, .18
	case part == "tongue":
		made.Colour, made.Satin = tongueColour, .45
	}
	return made
}

// mouth is what is inside the mouth of an adult who wears a visage, and
// nothing in one who does not.
func (pose *HumanPose) mouth() ([]thing.Thing, error) {
	if pose.human.worn == nil {
		return nil, nil
	}
	parts, err := pose.visage.Mouth()
	if err != nil {
		return nil, err
	}
	years := 0.0
	if weather := pose.human.spec.weather; weather != nil {
		years = weather.Age
	}
	head, _ := pose.Frame("head")
	made := make([]thing.Thing, 0, len(parts))
	for _, part := range parts {
		points := make([]maths.Vec, len(part.Points))
		for i, at := range part.Points {
			points[i] = head.Apply(pose.human.spec.point(fromVisage(at)))
		}
		shape, err := mesh.NewWithRestPoints(points, slices.Clone(part.Points),
			part.Faces, geometry.AreaNormals(points, part.Faces), true)
		if err != nil {
			return nil, fmt.Errorf("adult human: the %s: %w", part.Name, err)
		}
		made = append(made, thing.Thing{Shape: shape,
			Material: mouthMaterial(part.Name, years)})
	}
	return made, nil
}

// fromVisage is a place of a visage in the reference adult's space: both have
// the eyes' middles in the same place.
func fromVisage(at maths.Vec) maths.Vec {
	eyes := headPosition(maths.V(0, eyeHeight, eyeDepth))
	return eyes.Add(at.Scale(millimetre))
}
