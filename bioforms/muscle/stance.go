// Package muscle makes an animal's skin from rows of bone and muscle. The
// bones are posed, each muscle goes where its bone goes, and the muscles melt
// into one skin that knows where each of its points was at rest.
package muscle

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

// Place is a point as a book writes it: x forward, y up from the ground, z to
// the animal's right, in metres.
type Place = [3]float64

// vec is a row's place as a vector.
func vec(at Place) maths.Vec { return maths.V(at[0], at[1], at[2]) }

// Bone is one bone, or a pair of them.
type Bone struct {
	Name, Parent string
	Paired       bool
	From, To     Place
	Thick        [2]float64
}

// Turn is one joint's turn in a pose, in degrees: swing lifts the bone toward
// the sky, turn is to the animal's right, and roll tips it.
type Turn struct {
	Joint             string
	Swing, Turn, Roll float64
}

// Across is a place on the other side of the animal.
func Across(at maths.Vec) maths.Vec { return maths.V(at.X, at.Y, -at.Z) }

// Sides is the sides a row is made on: the right alone, or both.
func Sides(paired bool) []bool {
	if paired {
		return []bool{true, false}
	}
	return []bool{true}
}

// Motion is a bone's motion that can also be undone.
type Motion struct {
	Frame   skeleton.Frame
	zero    maths.Vec
	x, y, z maths.Vec
}

// motionOf is a frame with what is needed to undo it.
func motionOf(frame skeleton.Frame) Motion {
	return Motion{Frame: frame, zero: frame.Apply(maths.Vec{}),
		x: frame.Direction(maths.V(1, 0, 0)), y: frame.Direction(maths.V(0, 1, 0)),
		z: frame.Direction(maths.V(0, 0, 1))}
}

// Back is where a posed point was at rest.
func (moved Motion) Back(p maths.Vec) maths.Vec {
	q := p.Sub(moved.zero)
	return maths.V(q.Dot(moved.x), q.Dot(moved.y), q.Dot(moved.z))
}

// Stance is a skeleton in a pose.
type Stance struct {
	bones   *skeleton.Skeleton
	pose    skeleton.Pose
	motions []Motion
}

// On is the motion of the bone named, on one side when it is one of two.
func (stood *Stance) On(name string, right bool) (Motion, error) {
	at, err := stood.number(name, right)
	if err != nil {
		return Motion{}, err
	}
	return stood.motions[at], nil
}

// number is the place among the bones of the one named, on one side when it is
// one of two.
func (stood *Stance) number(name string, right bool) (int, error) {
	if at, ok := stood.bones.Find(name); ok {
		return at, nil
	}
	side := leftSide
	if right {
		side = rightSide
	}
	at, ok := stood.bones.Find(name + side)
	if !ok {
		return 0, fmt.Errorf("no bone %q", name)
	}
	return at, nil
}

// skeletonOf is the rows' bones at rest.
func skeletonOf(rows []Bone) (*skeleton.Skeleton, error) {
	bones := skeleton.New()
	paired := map[string]bool{}
	for _, row := range rows {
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
			add(leftSide, Across(from), Across(to))); err != nil {
			return nil, err
		}
	}
	return bones, nil
}

// Stand is the skeleton of rows with its joints turned.
func Stand(rows []Bone, turns []Turn) (*Stance, error) {
	bones, err := skeletonOf(rows)
	if err != nil {
		return nil, err
	}
	pose := skeleton.Pose{}
	for _, row := range turns {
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
	return standing(bones, pose), nil
}

// standing is bones in a pose.
func standing(bones *skeleton.Skeleton, pose skeleton.Pose) *Stance {
	stood := &Stance{bones: bones, pose: pose}
	for _, frame := range bones.Frames(pose) {
		stood.motions = append(stood.motions, motionOf(frame))
	}
	return stood
}

// Raised is the same stance lifted by a height, or let down by one less than
// nought.
func (stood *Stance) Raised(by float64) *Stance {
	return standing(stood.bones, stood.pose.Carried(
		skeleton.NewFrame(maths.Identity, maths.V(0, by, 0))))
}
