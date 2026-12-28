package canids

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
)

// lidsShut is half of what shut lids still open by, in degrees: a dark line.
const lidsShut = 2.5

// drawnIn is how far a ball sinks behind shut lids, as a share of its radius:
// as far out as when he wakes, the lids of a black dog look like open eyes.
const drawnIn = .44

// shut is the eye asleep.
func (row eyeRow) shut() eyeRow {
	at := vec(row.At).Sub(vec(row.Facing).Unit().Scale(drawnIn * row.Radius))
	row.At, row.Tall = place{at.X, at.Y, at.Z}, lidsShut
	return row
}

// lidStages is how many steps an eye that blinks shuts in. Chosen: a blink is
// three frames of film, and none of them needs more.
const lidStages = 4

// lidded is the eye of a waking dog with its lids shut by a share.
func (row eyeRow) lidded(share float64) eyeRow {
	row.Tall += (lidsShut - row.Tall) * share
	return row
}

// sleepRow is a pose taken asleep: the eyes are shut, and Sunk is how far the
// dog lies down into what is under it, as a share of its height. Its underside
// is flat there, at nought, so it is set down at the height of the bed. Folds
// are the soft of it that spreads and gathers when it lies so, on the bones
// along the middle: without them a dog asleep is its joints in a heap.
type sleepRow struct {
	Sunk  float64
	Folds []muscle.Row
}

// asleep is why the breed's sleeping poses cannot be made, or nil.
func (profile Breed) asleep() error {
	for name, row := range profile.Asleep {
		if _, ok := profile.Poses[name]; !ok {
			return fmt.Errorf("asleep in no pose %q", name)
		}
		if !(row.Sunk >= 0 && row.Sunk < .3) {
			return errors.New("a dog asleep sinks by nought to .3 of its height")
		}
		for at, fold := range row.Folds {
			if err := fold.Checked(); err != nil {
				return fmt.Errorf("%s: fold %d: %w", name, at, err)
			}
			if fold.Paired {
				return fmt.Errorf("%s: fold %d is on both sides of a dog that lies on one", name, at)
			}
		}
	}
	return nil
}

// sunk is how far a dog in the pose named is pressed flat below, and whether
// it is asleep.
func (profile Breed) sunk(pose string) (float64, bool) {
	row, asleep := profile.Asleep[pose]
	return max(row.Sunk, pressed), asleep
}

// overturned adds the poses that are others turned over, left for right. A
// sleeping pose turned over is asleep.
func (profile Breed) overturned() error {
	for name, of := range profile.Mirrored {
		turns, ok := profile.Poses[of]
		if !ok || profile.Mirrored[of] != "" {
			return fmt.Errorf("pose %q is %q turned over, and there is none", name, of)
		}
		over := make([]muscle.Turn, len(turns))
		for i, one := range turns {
			joint := one.Joint
			if bone, right := strings.CutSuffix(joint, "-right"); right {
				joint = bone + "-left"
			} else if bone, left := strings.CutSuffix(joint, "-left"); left {
				joint = bone + "-right"
			}
			over[i] = muscle.Turn{Joint: joint, Swing: one.Swing, Turn: -one.Turn, Roll: -one.Roll}
		}
		profile.Poses[name] = over
		if row, asleep := profile.Asleep[of]; asleep {
			row.Folds = slices.Clone(row.Folds)
			for i := range row.Folds {
				row.Folds[i].From[2] *= -1
				row.Folds[i].To[2] *= -1
			}
			profile.Asleep[name] = row
		}
	}
	return nil
}
