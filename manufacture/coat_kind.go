package manufacture

import (
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/manufactory/manufacture/clothing"
	"github.com/slayer-engine/scrith/maths"
)

// coatReach is how far, in metres, a coat stands past the skin it covers,
// its buttons and collar included.
const coatReach = .08

// dressedStudy is the row of an adult study wearing a peacoat.
type dressedStudy struct {
	study adultHumanStudy
	coat  clothing.Peacoat
}

// owner is the package that builds the adult human: the kind is that adult,
// and the clothes are put on what it made.
func (dressedStudy) owner() string { return packagePath[primates.Human]() }

// made is the study, and the coat and scarf fitted to its pose.
func (row dressedStudy) made(from seed) (good, error) {
	made, err := row.study.made(from)
	if err != nil {
		return good{}, err
	}
	return row.dressed(made)
}

// dressed is a posed study with the clothes put on it.
func (row dressedStudy) dressed(made good) (good, error) {
	worn, err := row.coat.Dress(made.humanPose)
	if err != nil {
		return good{}, err
	}
	made.native = append(made.native, worn...)
	return made, nil
}

// poseRig lets a pose clip drive the study, its clothes fitted again to every
// pose, so that a coat goes with the body in it.
func (row dressedStudy) poseRig(from seed) (poseRig, error) {
	rig, err := row.study.poseRig(from)
	if err != nil {
		return poseRig{}, err
	}
	bare := rig.pose
	rig.pose = func(key skeleton.Pose, held *visage.Held) (good, skeleton.BoneFrames, error) {
		made, frames, err := bare(key, held)
		if err != nil {
			return good{}, nil, err
		}
		made, err = row.dressed(made)
		return made, frames, err
	}
	return rig, nil
}

// extent is the study's box with room for the cloth over it.
func (row dressedStudy) extent(from seed) (maths.Box, error) {
	box, err := row.study.extent(from)
	if err != nil {
		return maths.Box{}, err
	}
	margin := maths.V(coatReach, coatReach, coatReach)
	return maths.Box{Min: box.Min.Sub(margin), Max: box.Max.Add(margin)}, nil
}

// clothedRows are the kinds of the adult in clothes.
func clothedRows() map[string]maker {
	return map[string]maker{
		"adult-human-male-peacoat": dressedStudy{
			study: studyRow(primates.Study{Male: true}), coat: clothing.DefaultPeacoat()},
	}
}
