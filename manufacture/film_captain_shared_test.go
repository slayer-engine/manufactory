// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"sync"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
)

// The captain takes about half a minute to dress, and as long again to comb for
// his pipe through a shot. His tests share one who is dressed, and one combing for
// each shot. They may not change what they are given.

// theCaptain is his kind.
func theCaptain() shodStudy { return peopleRows()["adult-human-male-captain"].(shodStudy) }

// captainRig is the captain dressed, to be posed. He takes one pose at a time,
// whichever test asks.
var captainRig = sync.OnceValues(func() (poseRig, error) {
	rig, err := theCaptain().poseRig(sow(7))
	if err != nil {
		return rig, err
	}
	var guard sync.Mutex
	pose, comb := rig.pose, rig.comb
	rig.pose = func(key skeleton.Pose, held *visage.Held) (good, skeleton.BoneFrames, error) {
		guard.Lock()
		defer guard.Unlock()
		return pose(key, held)
	}
	rig.comb = func(key skeleton.Pose, held *visage.Held) error {
		guard.Lock()
		defer guard.Unlock()
		return comb(key, held)
	}
	return rig, nil
})

// captainCoated is the captain at rest in his coat, without his legs on.
var captainCoated = sync.OnceValues(func() (good, error) { return theCaptain().dressedStudy.made(sow(7)) })

// dressedAlready gives a clip the captain who is dressed.
type dressedAlready struct{}

// poseRig is the shared captain's, whatever the seed: every test has him at 7.
func (dressedAlready) poseRig(seed) (poseRig, error) { return captainRig() }

// captainShot is a shot the captain is in, posed once at each time asked for.
type captainShot struct {
	keys  []skeleton.PoseKey
	guard sync.Mutex
	posed func(time.Duration) (good, error)
	made  map[time.Duration]good
}

// lookedUp is the shot of lookingUp, and nodded the film's own O4.
var (
	lookedUp = &captainShot{keys: lookingUp()}
	nodded   = &captainShot{keys: filmClips["O4"]}
)

// at is the captain at a time of the shot, his pipe in his mouth.
func (shot *captainShot) at(when time.Duration) (good, error) {
	shot.guard.Lock()
	defer shot.guard.Unlock()
	if shot.posed == nil {
		spec := BioformClipSpec{Keys: shot.keys, Smooth: true, Props: []BoneProp{{Name: "pipe", Bone: "head",
			Kind: BriarPipeKind, Placement: inHisMouth()}}}
		posed, err := authoredBioformClip{rig: dressedAlready{}, spec: spec}.prepareDeformation(sow(7), "quick")
		if err != nil {
			return good{}, err
		}
		shot.posed, shot.made = posed, map[time.Duration]good{}
	}
	if made, found := shot.made[when]; found {
		return made, nil
	}
	made, err := shot.posed(when)
	if err == nil {
		shot.made[when] = made
	}
	return made, err
}

// clip is the captain and how he moves in the shot.
func (shot *captainShot) clip() (poseRig, *skeleton.PoseClip, error) {
	rig, err := captainRig()
	if err != nil {
		return poseRig{}, nil, err
	}
	clip, err := rig.bones.NewPoseClip(shot.keys)
	if err != nil {
		return poseRig{}, nil, err
	}
	return rig, clip.WithSmoothTiming(), nil
}
