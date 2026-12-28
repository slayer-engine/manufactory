package cage

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// mostLevels bounds how often a net may be divided: five times makes a
// thousand faces of one.
const mostLevels = 5

// blend says each of many points as a mean of others: the shares from
// starts[i] to starts[i+1] are point i's.
type blend struct {
	starts []int32
	from   []int32
	share  []float32
}

// add ends one more point's shares.
func (mean *blend) add(from []int, share []float64) {
	if len(mean.starts) == 0 {
		mean.starts = append(mean.starts, 0)
	}
	for i, point := range from {
		mean.from = append(mean.from, int32(point))
		mean.share = append(mean.share, float32(share[i]))
	}
	mean.starts = append(mean.starts, int32(len(mean.from)))
}

// of is the means of some points. The work is split between the processors.
func (mean blend) of(points []maths.Vec) []maths.Vec {
	count := len(mean.starts) - 1
	made := make([]maths.Vec, count)
	workers := min(runtime.GOMAXPROCS(0), 1+count/4096)
	var wait sync.WaitGroup
	for worker := range workers {
		wait.Go(func() {
			mean.fill(made, points, count*worker/workers,
				count*(worker+1)/workers)
		})
	}
	wait.Wait()
	return made
}

// fill makes the points from first up to end.
func (mean blend) fill(made, points []maths.Vec, first, end int) {
	for i := first; i < end; i++ {
		var sum maths.Vec
		for at := mean.starts[i]; at < mean.starts[i+1]; at++ {
			point, share := points[mean.from[at]], float64(mean.share[at])
			sum.X += share * point.X
			sum.Y += share * point.Y
			sum.Z += share * point.Z
		}
		made[i] = sum
	}
}

// Skin is a net divided some number of times. It holds no places: Points
// stands it wherever the net's points stand.
type Skin struct {
	steps []blend
	limit blend
	faces [][]int
	// from is the net's face each finer face came of
	from  []int
	count int
}

// Divide divides a net by Catmull and Clark's rule. The last points are then
// carried to where they would come to rest if it were divided for ever, so a
// coarse skin and a fine one lie on the same surface.
func (net Net) Divide(levels int) (*Skin, error) {
	if levels < 1 || levels > mostLevels {
		return nil, fmt.Errorf("cage: divide one to %d times, not %d",
			mostLevels, levels)
	}
	skin := &Skin{from: make([]int, len(net.Faces))}
	for i := range skin.from {
		skin.from[i] = i
	}
	for range levels {
		found, err := net.join()
		if err != nil {
			return nil, err
		}
		step, finer, from := net.halve(found)
		for i, face := range from {
			from[i] = skin.from[face]
		}
		skin.steps, skin.from = append(skin.steps, step), from
		net = finer
	}
	found, err := net.join()
	if err != nil {
		return nil, err
	}
	skin.limit = net.rest(found)
	skin.faces, skin.count = net.Faces, net.Count
	return skin, nil
}

// halve is one division: the finer net's points as means of this one's, how
// they are joined, and the face each finer face came of. The old points keep
// their numbers; then come one an edge, and one a face.
func (net Net) halve(found joined) (blend, Net, []int) {
	var step blend
	for point := range net.Count {
		step.add(net.keptPoint(found, point))
	}
	for index, ends := range found.edges {
		step.add(net.edgePoint(ends, found.beside[index]))
	}
	for _, face := range net.Faces {
		step.add(face, even(len(face), 1))
	}
	finer := Net{Count: net.Count + len(found.edges) + len(net.Faces)}
	var from []int
	for index, face := range net.Faces {
		middle := net.Count + len(found.edges) + index
		for corner, point := range face {
			next := face[(corner+1)%len(face)]
			before := face[(corner+len(face)-1)%len(face)]
			finer.Faces = append(finer.Faces, []int{point,
				net.Count + found.number[edgeOf(point, next)], middle,
				net.Count + found.number[edgeOf(before, point)]})
			from = append(from, index)
		}
	}
	return step, finer, from
}

// even is one share split evenly.
func even(count int, whole float64) []float64 {
	shares := make([]float64, count)
	for i := range shares {
		shares[i] = whole / float64(count)
	}
	return shares
}

// tally adds up shares of points that may be met more than once.
type tally struct {
	from  []int
	share []float64
}

// add gives a point some more.
func (sum *tally) add(point int, share float64) {
	for i, known := range sum.from {
		if known == point {
			sum.share[i] += share
			return
		}
	}
	sum.from, sum.share = append(sum.from, point), append(sum.share, share)
}

// spread gives every corner of a face an even part of a share.
func (sum *tally) spread(face []int, share float64) {
	for _, point := range face {
		sum.add(point, share/float64(len(face)))
	}
}

// edgePoint is the mean of an edge's ends and the middles of its two faces.
func (net Net) edgePoint(ends edge, beside []int) ([]int, []float64) {
	var sum tally
	for _, end := range ends {
		sum.add(end, .25)
	}
	for _, face := range beside {
		sum.spread(net.Faces[face], .25)
	}
	return sum.from, sum.share
}

// keptPoint is where an old point goes: with n edges at it, the mean of its
// faces' middles, twice that of its edges' middles, and n-3 times itself,
// over n.
func (net Net) keptPoint(found joined, point int) ([]int, []float64) {
	var sum tally
	faces, spokes := found.faces[point], found.spokes[point]
	count := float64(len(spokes))
	sum.add(point, (count-3)/count)
	for _, face := range faces {
		sum.spread(net.Faces[face], 1/(count*count))
	}
	for _, spoke := range spokes {
		for _, end := range found.edges[spoke] {
			sum.add(end, 1/(count*count))
		}
	}
	return sum.from, sum.share
}

// rest is where each point of a net of four-sided faces ends: n squared of
// itself, four of each neighbour and one of each corner across, over n(n+5).
func (net Net) rest(found joined) blend {
	var limit blend
	for point := range net.Count {
		from, share := net.restOf(found, point)
		limit.add(from, share)
	}
	return limit
}

// restOf is rest for one point, whose faces must all be four-sided.
func (net Net) restOf(found joined, point int) ([]int, []float64) {
	var sum tally
	count := float64(len(found.spokes[point]))
	whole := count * (count + 5)
	sum.add(point, count*count/whole)
	for _, spoke := range found.spokes[point] {
		ends := found.edges[spoke]
		sum.add(ends[0]+ends[1]-point, 4/whole)
	}
	for _, index := range found.faces[point] {
		face := net.Faces[index]
		for corner, at := range face {
			if at == point {
				sum.add(face[(corner+2)%quadSides], 1/whole)
			}
		}
	}
	return sum.from, sum.share
}

// Points stands the skin on a net whose points are given.
func (skin *Skin) Points(net []maths.Vec) []maths.Vec {
	for _, step := range skin.steps {
		net = step.of(net)
	}
	return skin.limit.of(net)
}

// Count is how many points the skin has.
func (skin *Skin) Count() int { return skin.count }

// Triangles are the skin's faces, each cut in two along the shorter way as
// it is numbered, and for each the net's face that it came of.
func (skin *Skin) Triangles() (faces [][3]int, from []int) {
	for i, face := range skin.faces {
		faces = append(faces, [3]int{face[0], face[1], face[2]},
			[3]int{face[0], face[2], face[3]})
		from = append(from, skin.from[i], skin.from[i])
	}
	return faces, from
}
