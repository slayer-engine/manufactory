// How an adult of this library stands to be dressed by the wardrobe: their joints
// and their skin in the words the wardrobe has for a body.
package manufacture

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals/primates"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	wardrobe "github.com/slayer-engine/manufactory/manufacture/clothing/wear"
	"github.com/slayer-engine/scrith/maths"
)

// How somebody stands to be dressed, in degrees: the arms held clear of the
// sides, and the toes pointed down while a leg goes in. Picked.
const (
	armsClear = 23.
	toesDown  = 50.
)

// turnedJoints is a pose a share of the way from how somebody stands to be
// dressed to how they stand, with the toes so far down.
func turnedJoints(who wardrobe.Person, share, toes float64) skeleton.Pose {
	turns := map[string][3]float64{}
	for name, degrees := range who.Stands {
		turns[name] = [3]float64{share * degrees[0], share * degrees[1], share * degrees[2]}
	}
	add := func(name string, axis int, angle float64) {
		one := turns[name]
		one[axis] += angle
		turns[name] = one
	}
	add("left-upper-arm", 2, (1-share)*armsClear)
	add("right-upper-arm", 2, (share-1)*armsClear)
	add("left-foot", 0, toes)
	add("right-foot", 0, toes)
	var pose skeleton.Pose
	for _, name := range slices.Sorted(maps.Keys(turns)) {
		pose = jointTurned(pose, name, turns[name])
	}
	return pose
}

// dressable is an adult in the words the wardrobe has for a body. They are
// measured with their arms held clear.
func dressable(human *primates.Human, who wardrobe.Person) (*measure.Body, error) {
	measured, err := human.Pose(turnedJoints(who, 0, 0))
	if err != nil {
		return nil, err
	}
	ready, err := human.Pose(turnedJoints(who, 0, toesDown))
	if err != nil {
		return nil, err
	}
	body := &measure.Body{Rest: measured.Points(), Faces: human.Faces(), Bones: map[string]measure.Bone{}}
	body.Between = func(share float64) []maths.Vec {
		stood, err := human.Pose(turnedJoints(who, share, (1-share)*toesDown))
		if err != nil {
			// the same joints were turned by less just above
			panic(err)
		}
		return stood.Points()
	}
	body.Posed = body.Between(1)
	if err := boned(body, human.RestSkeleton(), measured, ready); err != nil {
		return nil, err
	}
	body.Bridged = body.Lap()
	return body, nil
}

// boned puts the adult's joints in the words the wardrobe has for them.
func boned(body *measure.Body, bones *skeleton.Skeleton, measured, ready *primates.HumanPose) error {
	find := func(name string) (measure.Bone, error) {
		at, ok := bones.Find(name)
		was, one := measured.Frame(name)
		now, two := ready.Frame(name)
		if !ok || !one || !two {
			return measure.Bone{}, fmt.Errorf("the adult has no %s", name)
		}
		bone := bones.Bone(at)
		made := measure.Bone{From: was.Apply(bone.Head()), To: was.Apply(bone.Tail()), Carry: measure.Still}
		if strings.HasSuffix(name, measure.Foot) {
			made.Carry = moved(was, now, bone.Head())
		}
		return made, nil
	}
	pelvis, err := find("pelvis")
	if err != nil {
		return err
	}
	neck, err := find("neck")
	if err != nil {
		return err
	}
	if body.Bones[measure.Head], err = find("head"); err != nil {
		return err
	}
	body.Bones[measure.Trunk] = measure.Bone{From: pelvis.From, To: neck.From, Carry: measure.Still}
	body.Top = neck.To.Y
	for _, side := range []string{measure.Left, measure.Right} {
		for _, name := range []string{measure.UpperArm, measure.Forearm, measure.Thigh, measure.Shin, measure.Foot} {
			whole := measure.Side(side, name)
			if body.Bones[whole], err = find(side + "-" + name); err != nil {
				return err
			}
		}
	}
	return nil
}

// moved takes a place carried by one frame to where another carries it.
func moved(was, now skeleton.Frame, heart maths.Vec) func(maths.Vec) maths.Vec {
	ways := [3]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis}
	from, to := was.Apply(heart), now.Apply(heart)
	return func(at maths.Vec) maths.Vec {
		away, there := at.Sub(from), to
		for _, way := range ways {
			along := away.Dot(was.Apply(heart.Add(way)).Sub(from))
			there = there.Add(now.Apply(heart.Add(way)).Sub(to).Scale(along))
		}
		return there
	}
}
