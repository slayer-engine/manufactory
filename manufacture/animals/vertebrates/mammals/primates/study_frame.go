package primates

import (
	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/scene/thing"
)

// eyeRadii are the radii, in metres, of the narrow diffuse response of the
// opaque eye exterior. Picked.
var eyeRadii = [3]float64{.00115, .00086, .00066}

// eyeShare is the share of the eye's light that is the narrow response.
const eyeShare = .32 // picked: with the radii, narrower than skin

// narrowEyeResponse gives each eye's material a narrower diffuse response
// than skin has, leaving the material it was given as it was. Surface
// reflections and the iris reflectance keep their ordinary per-hit
// evaluation.
func narrowEyeResponse(eyes *[2]thing.Thing) error {
	response, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: eyeRadii, Share: eyeShare,
	})
	if err != nil {
		return err
	}
	for index := range eyes {
		material := *eyes[index].Material
		material.Subsurface = response
		eyes[index].Material = &material
	}
	return nil
}

// anyEyes are the eyes the adult has: living ones, or the plain globes looking
// where the gaze says.
func (pose *HumanPose) anyEyes(gaze Gaze) ([]thing.Thing, error) {
	if pose.human.spec.living != nil {
		eyes, err := pose.livingEyes(gaze)
		if err != nil {
			return nil, err
		}
		mouth, err := pose.mouth()
		return append(eyes, mouth...), err
	}
	eyes, err := pose.Eyes(gaze)
	if err != nil {
		return nil, err
	}
	if !pose.human.spec.surfaceSkin {
		if err := narrowEyeResponse(&eyes); err != nil {
			return nil, err
		}
	}
	return eyes[:], nil
}

// anySkin is the skin the adult has, and the wet film over it when there is
// one.
func (pose *HumanPose) anySkin() ([]thing.Thing, error) {
	if pose.human.spec.living != nil {
		return pose.livingSurface(nil)
	}
	skin, err := pose.Surface(nil)
	return []thing.Thing{skin}, err
}

// Frame is a posed adult as things: the skin, the two eyes looking where
// the gaze says, and the fibres of a groom when there is one. The pose is
// kept with them.
func Frame(pose *HumanPose, gaze Gaze, groom *hair.Groom) (Made, error) {
	skin, err := pose.anySkin()
	if err != nil {
		return Made{}, err
	}
	eyes, err := pose.anyEyes(gaze)
	if err != nil {
		return Made{}, err
	}
	parts := append(skin, eyes...)
	if groom == nil {
		return Made{Things: parts, Pose: pose}, nil
	}
	var past hair.Obstacle
	if pose.held != nil {
		past = pose.held
	}
	fibres, err := groom.Past(pose.Points(), past)
	if err != nil {
		return Made{}, err
	}
	return Made{Things: append(parts, fibres...), Pose: pose}, nil
}
