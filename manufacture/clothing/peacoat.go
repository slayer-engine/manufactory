// Package clothing makes what a posed adult wears, fitted to the skin of
// the pose.
package clothing

import (
	"errors"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The names of the materials, by which an assessor knows each piece.
const (
	ClothName  = "peacoat melton wool"
	BrassName  = "peacoat brass button"
	ThreadName = "peacoat button thread"
	ScarfName  = "peacoat scarf"
	JerseyName = "peacoat jersey"
)

// ErrCoat is a coat that cannot be made.
var ErrCoat = errors.New("manufactory/clothing: a peacoat needs an adult's " +
	"pose, a thickness over nought and a clearance of nought or more")

// Peacoat is a heavy double-breasted coat and its scarf.
type Peacoat struct {
	// Clearance is the room left between skin and cloth, and Thickness the
	// cloth's own, in metres.
	Clearance, Thickness float64
	// Wear is nought for new and one for a lifetime at sea.
	Wear float64
	Seed uint64
}

// DefaultPeacoat is an old sea coat in five millimetre melton.
func DefaultPeacoat() Peacoat {
	return Peacoat{Clearance: .008, Thickness: .005, Wear: .8, Seed: 1}
}

// tailor is one coat being made for one body.
type tailor struct {
	coat  Peacoat
	body  wearer
	table *trunkTable
	cloth *thing.Material
	made  []thing.Thing
}

// room is from the skin to the cloth's outer face.
func (made *tailor) room() float64 { return made.coat.Clearance + made.coat.Thickness }

// lay gives a sheet its thickness and keeps it.
func (made *tailor) lay(cloth sheet, thickness float64) error {
	one, err := cloth.thick(thickness, made.cloth)
	if err != nil {
		return err
	}
	made.made = append(made.made, one)
	return nil
}

// Dress is the coat, its buttons and the scarf, on the adult as posed.
func (coat Peacoat) Dress(pose *primates.HumanPose) ([]thing.Thing, error) {
	if pose == nil || !(coat.Thickness > 0) || !(coat.Clearance >= 0) {
		return nil, ErrCoat
	}
	body, err := measure(pose)
	if err != nil {
		return nil, err
	}
	made := &tailor{coat: coat, body: body,
		cloth: &thing.Material{Name: ClothName, Colour: navy, Satin: .9,
			Texture: Wool{Seed: coat.Seed, Wear: coat.Wear}}}
	made.table = fit(body.trunk, made.room())
	for _, step := range []func() error{made.trunk, made.arms, made.fronts,
		made.collar, made.trim, made.buttons, made.scarf} {
		if err := step(); err != nil {
			return nil, err
		}
	}
	return made.made, nil
}

// seamHair is half the parting of the trunk's two front edges below the
// throat, in radians: the lapped front hides it.
const seamHair = .004

// trunk is the body of the coat, hem to neck, parted at the throat.
func (made *tailor) trunk() error {
	return made.lay(draw(161, 193, func(u, v float64) maths.Vec {
		y := hemHeight + (neckline-hemHeight)*v
		open := max(opening(y), seamHair)
		return made.on(open+u*(2*math.Pi-2*open), y, 0)
	}), made.coat.Thickness)
}

// arms are the two sleeves.
func (made *tailor) arms() error {
	for i, sign := range [2]float64{1, -1} {
		if err := made.lay(made.sleeve(made.body.arms[i], sign), made.coat.Thickness); err != nil {
			return err
		}
	}
	return nil
}
