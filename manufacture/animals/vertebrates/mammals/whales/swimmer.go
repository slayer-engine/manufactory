package whales

import (
	"fmt"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/swimming"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Swimmer is one whale or dolphin on its way: ask it for any moment.
type Swimmer struct {
	// Swim is its way and its rig, for whoever wants to know where it is and
	// how fast without its skin.
	Swim  *swimming.Swim
	bones *skeleton.Skeleton
	posed func(swimming.Moment) ([]thing.Thing, error)
}

// Performs is whether the profile moves by the swimming rig: every dolphin
// does, and any other whale whose row says how it swims.
func (p Profile) Performs() bool { return p.Dolphin != nil || p.Swims != nil }

// onTheSpot is the swim of an animal whose row says none: at an easy speed,
// held in one place, as an animal in a tank of running water is.
func onTheSpot() swimming.Spec {
	const easy = -2.5 // metres a second of water past it; chosen
	return swimming.Spec{Path: [][4]float64{{}}, Water: [3]float64{easy, 0, 0},
		Level: 10}
}

// Swimmer readies the profile's animal and its way.
func (p Profile) Swimmer() (*Swimmer, error) {
	spec := onTheSpot()
	if p.Swims != nil {
		spec = *p.Swims
	}
	made := &Swimmer{}
	body, err := p.body(made)
	if err != nil {
		return nil, err
	}
	made.Swim, err = swimming.New(made.bones, body, spec)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p.Kind, err)
	}
	return made, nil
}

// Way is the profile's swim alone, with none of its skin made: enough to say
// where it goes and what is wrong with it.
func (p Profile) Way() (*swimming.Swim, error) {
	if p.Dolphin == nil {
		made, err := p.Swimmer()
		if err != nil {
			return nil, err
		}
		return made.Swim, nil
	}
	const whole = 100 // hundredths
	shape := newDolphinShape(p.Dolphin, p.long()/whole)
	bones, err := shape.bones()
	if err != nil {
		return nil, err
	}
	spec := onTheSpot()
	if p.Swims != nil {
		spec = *p.Swims
	}
	return swimming.New(bones, shape.swimmer(bones), spec)
}

// body readies the bones and skin of the animal, and says to the rig what
// they are.
func (p Profile) body(made *Swimmer) (swimming.Body, error) {
	if p.Dolphin == nil {
		return p.model.orcaSwimmer(made, p)
	}
	self := DolphinSelf{}
	if p.Self != nil {
		self = *p.Self
	}
	animal, err := p.dolphin.animal(self, p.long(), p.Satin)
	if err != nil {
		return swimming.Body{}, err
	}
	made.bones, made.posed = animal.bones, animal.posed
	return animal.shape.swimmer(animal.bones), nil
}

// The orca as the rig is told of it, in metres in rest space. Her joints'
// bends are chosen: a stiff chest and most of the bending in the tail.
const (
	orcaSnoutX = 3.06  // x of the snout's tip
	orcaNotchX = -2.61 // x of the notch of the flukes
	orcaHingeX = -2.25 // x behind which the flukes pitch by themselves
)

// orcaBends is how far each region of her back bends in all, in degrees, up
// or down and to either side. Chosen.
var orcaBends = map[string][2]float64{
	"": {0, 0}, "C": {8, 8}, "T": {12, 8}, "L": {42, 22}, "Ca": {80, 32}}

// orcaSwimmer readies the orca's own bones and skin for the rig.
func (model *orcaModel) orcaSwimmer(made *Swimmer, p Profile) (swimming.Body, error) {
	bones, err := model.orcaSkeleton()
	if err != nil {
		return swimming.Body{}, err
	}
	made.bones = bones
	made.posed = func(now swimming.Moment) ([]thing.Thing, error) {
		return model.orcaPosed(bones, now.Pose, maths.Local(), p.Palette, p.Satin)
	}
	section := model.orcaTrunkProfile().at(orcaBlowX)
	return swimming.Body{Length: orcaSnoutX - orcaNotchX, Snout: orcaSnoutX,
		Middle:   orcaSpyHopPivot,
		Blowhole: maths.V(orcaBlowX, section.centre+section.high, 0),
		Back:     backOf(bones, orcaBends), Hinge: orcaHingeX,
		Flippers: swimming.Pair{Right: "right-humerus", Left: "left-humerus"},
		Rings:    model.orcaRings()}, nil
}

// orcaRings is balls that fill her body, one at each station of her trunk.
func (model *orcaModel) orcaRings() []swimming.Ring {
	rings := make([]swimming.Ring, 0, len(model.stations))
	for _, one := range model.stations {
		rings = append(rings, swimming.Ring{At: maths.V(one.x, one.centre, 0),
			Radius: (one.high + one.wide) / 2})
	}
	return rings
}

// At is the animal at a moment, where its way has brought it.
func (made *Swimmer) At(moment time.Duration) ([]thing.Thing, error) {
	return made.posed(made.Swim.At(moment.Seconds()))
}

// BonesAt is its bones alone at a moment, to see what its skin rides on.
func (made *Swimmer) BonesAt(moment time.Duration) ([]thing.Thing, error) {
	now := made.Swim.At(moment.Seconds())
	points, faces := made.bones.Draw(made.bones.Frames(now.Pose), nil)
	drawn, err := mesh.New(points, faces, geometry.UnitNormals(points, faces), true)
	if err != nil {
		return nil, err
	}
	return []thing.Thing{{Shape: drawn, Material: orcaBoneMaterial(),
		Motion: thing.Still(maths.Local())}}, nil
}
