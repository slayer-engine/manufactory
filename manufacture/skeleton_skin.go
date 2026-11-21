package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// Skin bound to a skeleton: each point of the hide at rest is held by the
// bones near it, each in proportion to how near, and goes where those
// bones carry it in the pose. Near a joint two bones share the skin, so it
// bends there without a seam. A bone that should hold only the skin close
// round it, as a limb bone inside the body wall, is given a short reach.

// skinHoldNear is the distance inside which a bone holds the skin as
// firmly as at its own surface, so the weights stay finite at a bone.
const skinHoldNear = .02

// skinDriver is one bone that holds the skin: its index, its middle line at
// rest as points, and its reach, by which distances from it are divided.
type skinDriver struct {
	bone  int
	line  []maths.Vec
	reach float64
}

// spanned is a bone form that can say where its middle line runs.
type spanned interface {
	middle() []maths.Vec
}

// skinDrivers is the drivers named, each with its reach, from the
// skeleton's bones, in the skeleton's own order so that the sum over them
// comes out the same each time; a name that is no bone, or a bone with no
// middle line, is refused.
func (body *skeleton) skinDrivers(reaches map[string]float64) ([]skinDriver, error) {
	for name := range reaches {
		if _, there := body.index[name]; !there {
			return nil, fmt.Errorf("%w: %s holds no skin", errBonePose, name)
		}
	}
	drivers := make([]skinDriver, 0, len(reaches))
	for at, piece := range body.bones {
		reach, held := reaches[piece.name]
		if !held {
			continue
		}
		line, ok := piece.form.(spanned)
		if !ok {
			return nil, fmt.Errorf("skeleton: %s has no middle line", piece.name)
		}
		drivers = append(drivers, skinDriver{bone: at, line: line.middle(), reach: reach})
	}
	return drivers, nil
}

// skinBound is the function that carries a point of the rest hide to its
// place in the pose given by motions, held by drivers.
func skinBound(drivers []skinDriver, motions []maths.Subspace) func(maths.Vec) maths.Vec {
	return func(p maths.Vec) maths.Vec {
		total, moved := 0., maths.Vec{}
		for _, driver := range drivers {
			far := driver.distance(p) / driver.reach
			weight := 1 / math.Pow(far*far+skinHoldNear*skinHoldNear, 2)
			total += weight
			moved = moved.Add(motions[driver.bone].Out(p).Scale(weight))
		}
		return moved.Scale(1 / total)
	}
}

// distance is how far p lies from the driver's middle line.
func (driver skinDriver) distance(p maths.Vec) float64 {
	if len(driver.line) == 1 {
		return p.Sub(driver.line[0]).Len()
	}
	nearest := math.Inf(1)
	for i := 1; i < len(driver.line); i++ {
		nearest = math.Min(nearest,
			walrusSegmentDistance(p, driver.line[i-1], driver.line[i]))
	}
	return nearest
}

// middle is a long bone's middle line, end to end.
func (piece longBone) middle() []maths.Vec { return []maths.Vec{piece.from, piece.to} }

// middle is a blade's middle line, end to end.
func (piece flatBone) middle() []maths.Vec { return []maths.Vec{piece.from, piece.to} }

// middle is a vertebra's centrum, head to tail.
func (piece vertebra) middle() []maths.Vec { return []maths.Vec{piece.head, piece.tail} }

// middle is a curved bone's line at five points along it.
func (piece curvedBone) middle() []maths.Vec {
	const points = 5
	line := make([]maths.Vec, points)
	for i := range line {
		line[i] = piece.at(float64(i) / (points - 1))
	}
	return line
}

// aim is the turn of the bone named, added to turns, that points the bone
// from its joint along direction in the pose, as the pose stood before it.
// The bone's own direction is from its joint to the far end of its middle
// line.
func (body *skeleton) aim(turns []jointTurn, name string,
	direction maths.Vec) ([]jointTurn, error) {
	motions, err := body.posed(turns)
	if err != nil {
		return nil, err
	}
	at, there := body.index[name]
	if !there {
		return nil, fmt.Errorf("%w: %s", errBonePose, name)
	}
	line, ok := body.bones[at].form.(spanned)
	if !ok {
		return nil, fmt.Errorf("skeleton: %s has no middle line", name)
	}
	points := line.middle()
	piece := body.bones[at]
	now := motions[at].Out(points[len(points)-1]).Sub(motions[at].Out(piece.joint)).Unit()
	want := direction.Unit()
	axis := now.Cross(want)
	angle := math.Acos(math.Max(-1, math.Min(1, now.Dot(want))))
	if axis.Len() < boneTiny {
		return turns, nil
	}
	if piece.parent >= 0 {
		axis = motions[piece.parent].Orientation.In(axis)
	}
	return append(turns, jointTurn{bone: name, axis: axis, angle: angle}), nil
}
