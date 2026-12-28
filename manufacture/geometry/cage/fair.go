package cage

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Hold is a point of the net whose place on the finished skin is known, and
// how hard it is held there. One is firm; a tenth is a hint.
type Hold struct {
	Point int
	Firm  float64
}

// Fair finds where a net must stand for its skin to pass through what is
// held, bending as little as it can everywhere else. It is worked out once
// for a set of holds and then answers for any places at once.
type Fair struct {
	holds []Hold
	masks []tally
	root  envelope
	count int
}

// leastSpan keeps two points that stand in one place from dividing by nought.
const leastSpan = 1e-3

// NewFair prepares a net for a set of holds. Shape, when it is given, is
// where the net stands now: bending is then measured by its true lengths,
// and without it every edge counts alike.
func NewFair(net Net, shape []maths.Vec, holds []Hold) (*Fair, error) {
	found, err := net.join()
	if err != nil {
		return nil, err
	}
	system := newMatrix(net.Count)
	for point, pull := range net.bends(found, shape) {
		if len(pull.from) == 0 {
			return nil, fmt.Errorf("cage: point %d is joined to nothing", point)
		}
		system.square(pull, 1)
	}
	fair := &Fair{holds: holds, count: net.Count}
	for _, hold := range holds {
		mask := net.mask(found, hold.Point)
		fair.masks = append(fair.masks, mask)
		system.square(mask, hold.Firm*hold.Firm)
	}
	fair.root, err = system.factor()
	return fair, err
}

// mask is a net point's place on the finished skin, as shares of the net. A
// point with a face that is not four-sided stands for itself.
func (net Net) mask(found joined, point int) tally {
	for _, index := range found.faces[point] {
		if len(net.Faces[index]) != quadSides {
			return tally{from: []int{point}, share: []float64{1}}
		}
	}
	from, share := net.restOf(found, point)
	return tally{from: from, share: share}
}

// bends is, for each point, how far it stands off the mean of its neighbours.
func (net Net) bends(found joined, shape []maths.Vec) []tally {
	pulls := make([]tally, net.Count)
	sizes := make([]float64, net.Count)
	middles := net.middles(shape)
	for index, ends := range found.edges {
		pull := 1.0
		if shape != nil {
			long := shape[ends[0]].Sub(shape[ends[1]]).Len() + leastSpan
			sides := found.beside[index]
			wide := middles[sides[0]].Sub(middles[sides[1]]).Len() + leastSpan
			pull = wide / long
			sizes[ends[0]] += wide * long / 4
			sizes[ends[1]] += wide * long / 4
		}
		pulls[ends[0]].add(ends[1], pull)
		pulls[ends[0]].add(ends[0], -pull)
		pulls[ends[1]].add(ends[0], pull)
		pulls[ends[1]].add(ends[1], -pull)
	}
	for point := range pulls {
		scale := 1 / float64(len(found.spokes[point]))
		if shape != nil {
			scale = 1 / math.Sqrt(sizes[point])
		}
		for i := range pulls[point].share {
			pulls[point].share[i] *= scale
		}
	}
	return pulls
}

// middles are the middles of a net's faces, or nothing for no shape.
func (net Net) middles(shape []maths.Vec) []maths.Vec {
	if shape == nil {
		return nil
	}
	made := make([]maths.Vec, len(net.Faces))
	for i, face := range net.Faces {
		for _, point := range face {
			made[i] = made[i].Add(shape[point].Scale(1 / float64(len(face))))
		}
	}
	return made
}

// Solve is where the net stands when each hold's skin is at its place, given
// in the order of the holds. The places may as well be moves: then what it
// gives is how far each point of the net goes.
func (fair *Fair) Solve(places []maths.Vec) ([]maths.Vec, error) {
	if len(places) != len(fair.holds) {
		return nil, fmt.Errorf("cage: %d places for %d holds", len(places),
			len(fair.holds))
	}
	var sides [3][]float64
	for axis := range sides {
		sides[axis] = make([]float64, fair.count)
	}
	for i, place := range places {
		firm := fair.holds[i].Firm * fair.holds[i].Firm
		for k, point := range fair.masks[i].from {
			share := firm * fair.masks[i].share[k]
			sides[0][point] += share * place.X
			sides[1][point] += share * place.Y
			sides[2][point] += share * place.Z
		}
	}
	for axis := range sides {
		sides[axis] = fair.root.solve(sides[axis])
	}
	made := make([]maths.Vec, fair.count)
	for point := range made {
		made[point] = maths.V(sides[0][point], sides[1][point], sides[2][point])
	}
	return made, nil
}
