package primates

import (
	"fmt"

	"github.com/slayer-engine/manufactory/bioforms/ocular"
	"github.com/slayer-engine/scrith/maths"
)

// LivingEyes asks for eyes fit to be seen close: a clear cornea standing over
// a recessed iris, a white that is not white, tears along the lids, the pink
// of the inner corner, and lids that have a thickness and follow the gaze.
// An adult who does not ask has the plain painted globes.
//
// Lid is the lid's thickness in metres, and zero is the reference. The rest
// are shares from zero to one.
type LivingEyes struct {
	// Iris picks the colour, and Seed the pattern and the veins.
	Iris ocular.Colour
	Seed uint64
	// Pupil is the pupil's radius over the iris's. Zero is the reference,
	// for a dim evening; a bright day is about .25.
	Pupil float64
	Lid   float64
	// Droop lowers the upper lid and hoods its outer end, as age does.
	Droop float64
	// Wet is how much water stands along the lids and shines on the white.
	Wet float64
	// Yellow, Red and Arcus are ocular.LivedSpec's.
	Yellow, Red, Arcus float64
}

// The reference eye, and what a lid may be.
const (
	// lidReference is the thickness of an adult's lid at its edge, in
	// metres: about two millimetres in life, a little under it here so that
	// the lashes do not stand off the eye.
	lidReference      = .0016
	lidLeast, lidMost = .0008, .0026
	// pupilReference is the pupil's share of the iris by lamplight.
	pupilReference = .36
	// ringReference is how dark the limbal ring is.
	ringReference = .60
)

// WithLivingEyes gives the adult eyes to be seen close.
func (spec HumanSpec) WithLivingEyes(eyes LivingEyes) HumanSpec {
	spec.living = &eyes
	return spec
}

// resolved fills what was left at zero and checks the rest.
func (eyes LivingEyes) resolved() (LivingEyes, error) {
	if eyes.Lid == 0 {
		eyes.Lid = lidReference
	}
	if eyes.Pupil == 0 {
		eyes.Pupil = pupilReference
	}
	if !between(eyes.Lid, lidLeast, lidMost) || !between(eyes.Pupil, .12, .75) {
		return eyes, fmt.Errorf("adult human: a lid is %.4f to %.4f m thick, "+
			"and a pupil .12 to .75 of its iris", lidLeast, lidMost)
	}
	for _, share := range [...]float64{eyes.Droop, eyes.Wet, eyes.Yellow,
		eyes.Red, eyes.Arcus} {
		if !between(share, 0, 1) {
			return eyes, fmt.Errorf(
				"adult human: droop, wet, yellow, red and arcus lie in [0, 1]")
		}
	}
	return eyes, nil
}

// texture is one eye's paint: the iris, and what life has done to the white.
func (eyes LivingEyes) texture(side humanSide) (*ocular.Lived, error) {
	seed := 2*eyes.Seed + 1
	if side.sign < 0 {
		seed++
	}
	spec := ocular.Human(ocular.HumanIris{Colour: eyes.Iris, Seed: seed})
	spec.Radius = irisRoot
	spec.Pupil = ocular.Pupil{HalfWidth: eyes.Pupil, HalfHeight: eyes.Pupil}
	spec.Palette.Sclera = maths.RGB(.56, .52, .485)
	spec.Morphology.ScleralVessels = 0
	plain, err := ocular.NewSurface(spec)
	if err != nil {
		return nil, err
	}
	return ocular.NewLived(plain, ocular.LivedSpec{Globe: globeRadius,
		Yellow: eyes.Yellow, Red: eyes.Red, Ring: ringReference,
		Arcus: eyes.Arcus, Seed: seed})
}
