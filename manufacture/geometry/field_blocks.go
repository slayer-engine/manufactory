package geometry

import (
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// axes is the axes of a grid.
const axes = 3

// blockCells is how many cells a side a block of a grid has. A smaller block
// is passed by oftener and a larger one saves more: chosen, not tuned.
const blockCells = 8

// Sides says whether a field has one sign all through a block, given by its
// middle and by half its size along each axis, and any value of that sign. It
// must be sure: a surface in a block said to have none is a hole.
type Sides func(middle, half maths.Vec) (value float64, one bool)

// blocks is which blocks of a grid no surface crosses, and a value of the
// field in each. No blocks at all is a grid of which nothing is known.
type blocks struct {
	count [axes]int
	value []float64
	clear []bool
}

// blocksOf asks every block of a grid of cells which side it is on, by the
// hands given. point is the place of a corner of the grid.
func blocksOf(sides Sides, point func(i, j, k int) maths.Vec,
	cells [axes]int, hands int,
) blocks {
	if sides == nil {
		return blocks{}
	}
	made := blocks{}
	whole := 1
	for axis, long := range cells {
		made.count[axis] = (long + blockCells - 1) / blockCells
		whole *= made.count[axis]
	}
	made.value, made.clear = make([]float64, whole), make([]bool, whole)
	ask := func(hand int) {
		for at := hand; at < whole; at += hands {
			i := at / (made.count[1] * made.count[2])
			j := at / made.count[2] % made.count[1]
			k := at % made.count[2]
			low := point(i*blockCells, j*blockCells, k*blockCells)
			high := point(min((i+1)*blockCells, cells[0]),
				min((j+1)*blockCells, cells[1]),
				min((k+1)*blockCells, cells[2]))
			made.value[at], made.clear[at] = sides(low.Add(high).Scale(.5),
				high.Sub(low).Scale(.5))
		}
	}
	var group sync.WaitGroup
	for hand := range hands {
		group.Go(func() { ask(hand) })
	}
	group.Wait()
	return made
}

// at is the number of a block by its place among them.
func (made blocks) at(i, j, k int) int {
	return (i*made.count[1]+j)*made.count[2] + k
}

// cell is whether a cell is in a block no surface crosses.
func (made blocks) cell(i, j, k int) bool {
	return made.clear != nil &&
		made.clear[made.at(i/blockCells, j/blockCells, k/blockCells)]
}

// corner is a value for a corner of the grid that needs none of its own: one
// every block it touches is passed by. Its sign is all that is read of it.
func (made blocks) corner(i, j, k int) (value float64, clear bool) {
	if made.clear == nil {
		return 0, false
	}
	is, js, ks := made.touched(0, i), made.touched(1, j), made.touched(2, k)
	for _, a := range is {
		for _, b := range js {
			for _, c := range ks {
				at := made.at(a, b, c)
				if !made.clear[at] {
					return 0, false
				}
				value = made.value[at]
			}
		}
	}
	return value, true
}

// touched is the blocks along an axis that a corner is a corner of: one twice
// over, or the two it stands between.
func (made blocks) touched(axis, corner int) [2]int {
	last := made.count[axis] - 1
	return [2]int{max(0, (corner-1)/blockCells), min(last, corner/blockCells)}
}
