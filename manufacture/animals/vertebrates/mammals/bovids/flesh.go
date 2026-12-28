package bovids

import (
	"fmt"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/scrith/mesh"
)

// body is an antelope's flesh in a pose, and the bones that what grows on it
// goes with.
type body struct {
	*muscle.Body
	profile Profile
	// where the eyes, horns and ears stand, the right and then the left,
	// and where each row of hair does.
	eyes, horns, ears [2]motion
	hairs             []motion
}

// bodyOf lays a row's flesh on its bones in the pose named.
func bodyOf(profile Profile, pose string) (*body, error) {
	stood, err := muscle.Stand(profile.Bones, profile.Poses[pose])
	if err != nil {
		return nil, err
	}
	flesh, err := muscle.Lay(stood, profile.Flesh, profile.Hollows)
	if err != nil {
		return nil, err
	}
	made := &body{Body: flesh, profile: profile}
	return made, made.mount()
}

// mount finds the bones that what grows on the skin is carried by.
func (flesh *body) mount() error {
	profile := flesh.profile
	for _, one := range []struct {
		what, on string
		into     *[2]motion
	}{{"eye", profile.Eye.On, &flesh.eyes}, {"horns", profile.Horns.On, &flesh.horns},
		{"ears", profile.Ears.On, &flesh.ears}} {
		for at, right := range muscle.Sides(true) {
			moved, err := flesh.Stood.On(one.on, right)
			if err != nil {
				return fmt.Errorf("%s: %w", one.what, err)
			}
			one.into[at] = moved
		}
	}
	for _, row := range profile.Hair {
		moved, err := flesh.Stood.On(row.On, true)
		if err != nil {
			return fmt.Errorf("%s: %w", row.Name, err)
		}
		flesh.hairs = append(flesh.hairs, moved)
	}
	return nil
}

// skin is the flesh's surface on cells of the size given, in metres.
func (flesh *body) skin(cell float64) (*mesh.Mesh, error) {
	made, err := flesh.Skin(cell)
	if err != nil {
		return nil, err
	}
	return made.Mesh()
}
