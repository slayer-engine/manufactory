package bovids

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// The names a paired bone's two are given.
const (
	rightSide = "-right"
	leftSide  = "-left"
)

// vec is a row's place as a vector.
func vec(at place) maths.Vec { return maths.V(at[0], at[1], at[2]) }

// light is a row's colour as light.
func light(at place) maths.Light { return maths.RGB(at[0], at[1], at[2]) }

// across is a place on the other side of the animal.
func across(at maths.Vec) maths.Vec { return maths.V(at.X, at.Y, -at.Z) }

// motion is a bone's motion that can also be undone.
type motion struct {
	frame   skeleton.Frame
	zero    maths.Vec
	x, y, z maths.Vec
}

// motionOf is a frame with what is needed to undo it.
func motionOf(frame skeleton.Frame) motion {
	return motion{frame: frame, zero: frame.Apply(maths.Vec{}),
		x: frame.Direction(maths.V(1, 0, 0)), y: frame.Direction(maths.V(0, 1, 0)),
		z: frame.Direction(maths.V(0, 0, 1))}
}

// back is where a posed point was at rest.
func (moved motion) back(p maths.Vec) maths.Vec {
	q := p.Sub(moved.zero)
	return maths.V(q.Dot(moved.x), q.Dot(moved.y), q.Dot(moved.z))
}

// stance is a skeleton in a pose.
type stance struct {
	bones   *skeleton.Skeleton
	motions []motion
}

// on is the motion of the bone named, on one side when it is one of two.
func (stood *stance) on(name string, right bool) (motion, error) {
	at, ok := stood.bones.Find(name)
	if !ok {
		side := leftSide
		if right {
			side = rightSide
		}
		if at, ok = stood.bones.Find(name + side); !ok {
			return motion{}, fmt.Errorf("no bone %q", name)
		}
	}
	return stood.motions[at], nil
}

// skeletonOf is the row's bones at rest.
func (profile Profile) skeletonOf() (*skeleton.Skeleton, error) {
	bones := skeleton.New()
	paired := map[string]bool{}
	for _, row := range profile.Bones {
		from, to := vec(row.From), vec(row.To)
		add := func(side string, from, to maths.Vec) error {
			parent := row.Parent
			if paired[parent] {
				parent += side
			}
			return bones.Add(row.Name+side, parent, from, to, row.Thick[0],
				row.Thick[1])
		}
		if !row.Paired {
			if err := add("", from, to); err != nil {
				return nil, err
			}
			continue
		}
		paired[row.Name] = true
		if err := errors.Join(add(rightSide, from, to),
			add(leftSide, across(from), across(to))); err != nil {
			return nil, err
		}
	}
	return bones, nil
}

// stand is the skeleton in the pose named.
func (profile Profile) stand(name string) (*stance, error) {
	bones, err := profile.skeletonOf()
	if err != nil {
		return nil, err
	}
	pose := skeleton.Pose{}
	for _, row := range profile.Poses[name] {
		for _, one := range []struct {
			axis  maths.Vec
			angle float64
		}{
			{maths.V(1, 0, 0), row.Roll}, {maths.V(0, 0, 1), row.Swing},
			{maths.V(0, -1, 0), row.Turn},
		} {
			if one.angle != 0 {
				pose = pose.Compose(row.Joint,
					skeleton.NewTurn(one.axis, one.angle*math.Pi/180))
			}
		}
	}
	if err := bones.Check(pose); err != nil {
		return nil, err
	}
	stood := &stance{bones: bones}
	for _, frame := range bones.Frames(pose) {
		stood.motions = append(stood.motions, motionOf(frame))
	}
	return stood, nil
}
