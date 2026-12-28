package drape

import (
	"runtime"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// workers is how many jobs run at once. Nothing that is worked out depends
// on it: every job writes its own places, and sums are taken in one order.
func workers() int { return runtime.GOMAXPROCS(0) }

// block is a three by three matrix, by rows.
type block [9]float64

// times is the block on a vector.
func (one *block) times(at maths.Vec) maths.Vec {
	return maths.V(one[0]*at.X+one[1]*at.Y+one[2]*at.Z, one[3]*at.X+one[4]*at.Y+one[5]*at.Z,
		one[6]*at.X+one[7]*at.Y+one[8]*at.Z)
}

// even adds the same stiffness every way.
func (one *block) even(by float64) {
	one[0] += by
	one[4] += by
	one[8] += by
}

// along adds a stiffness along one way: by times a times b turned.
func (one *block) along(a, b maths.Vec, by float64) {
	a = a.Scale(by)
	one[0] += a.X * b.X
	one[1] += a.X * b.Y
	one[2] += a.X * b.Z
	one[3] += a.Y * b.X
	one[4] += a.Y * b.Y
	one[5] += a.Y * b.Z
	one[6] += a.Z * b.X
	one[7] += a.Z * b.Y
	one[8] += a.Z * b.Z
}

// inverse is the block that undoes one with no way of no stiffness.
func (one *block) inverse() block {
	a, b, c := maths.V(one[0], one[3], one[6]), maths.V(one[1], one[4], one[7]), maths.V(one[2], one[5], one[8])
	x, y, z := b.Cross(c), c.Cross(a), a.Cross(b)
	by := 1 / a.Dot(x)
	x, y, z = x.Scale(by), y.Scale(by), z.Scale(by)
	return block{x.X, x.Y, x.Z, y.X, y.Y, y.Z, z.X, z.Y, z.Z}
}

// net is a square matrix of blocks, a row to a point, kept only where two
// points pull on one another.
type net struct {
	start []int32
	other []int32
	value []block
	self  []int32 // where each row's own block is
}

// newNet is an empty matrix with room for each pair of points given.
func newNet(count int, pairs [][2]int32) *net {
	rows := make([][]int32, count)
	for i := range rows {
		rows[i] = append(rows[i], int32(i))
	}
	for _, one := range pairs {
		rows[one[0]] = append(rows[one[0]], one[1])
		rows[one[1]] = append(rows[one[1]], one[0])
	}
	made := &net{start: make([]int32, count+1), self: make([]int32, count)}
	for i, row := range rows {
		slices.Sort(row)
		row = slices.Compact(row)
		made.other = append(made.other, row...)
		made.start[i+1] = int32(len(made.other))
		made.self[i] = made.slot(int32(i), int32(i))
	}
	made.value = make([]block, len(made.other))
	return made
}

// slot is where the block of a row for another point is kept.
func (one *net) slot(row, other int32) int32 {
	from, to := one.start[row], one.start[row+1]
	at, _ := slices.BinarySearch(one.other[from:to], other)
	return from + int32(at)
}

// batch is how many points a job takes at a time.
const batch = 512

// batched runs a job over a count in batches.
func batched(count int, job func(from, to int)) {
	spread((count+batch-1)/batch, func(k int) { job(k*batch, min((k+1)*batch, count)) })
}

// dot is the sum of two runs of vectors multiplied, by batches added up in
// order, so that it comes to the same bits on any number of cores.
func dot(one, two []maths.Vec, room []float64) float64 {
	batched(len(one), func(from, to int) {
		total := 0.0
		for i := from; i < to; i++ {
			total += one[i].Dot(two[i])
		}
		room[from/batch] = total
	})
	total := 0.0
	for k := range (len(one) + batch - 1) / batch {
		total += room[k]
	}
	return total
}

// solver solves for the points' next moves.
type solver struct {
	undo                 []block
	left, way, pull, own []maths.Vec
	room                 []float64
}

// newSolver has room for so many points.
func newSolver(count int) *solver {
	fresh := func() []maths.Vec { return make([]maths.Vec, count) }
	return &solver{undo: make([]block, count), left: fresh(), way: fresh(), pull: fresh(), own: fresh(),
		room: make([]float64, count/batch+1)}
}

// solve finds x where the matrix, and the touches, on x are right. It goes
// on from the x it is given. (Hestenes and Stiefel 1952, with each point's
// own block to start it.)
func (work *solver) solve(one *net, touches []touch, x, right []maths.Vec, most int, close float64) int {
	count := len(x)
	for i := range work.undo {
		work.undo[i] = one.value[one.self[i]]
	}
	for i := range touches {
		touch := &touches[i]
		for k, id := range touch.at {
			by := touch.share[k] * touch.share[k]
			work.undo[id].even(by * touch.drag)
			work.undo[id].along(touch.out, touch.out, by*(touch.hard-touch.drag))
		}
	}
	batched(count, func(from, to int) {
		for i := from; i < to; i++ {
			work.undo[i] = work.undo[i].inverse()
		}
	})
	work.apply(one, touches, x, work.pull)
	batched(count, func(from, to int) {
		for i := from; i < to; i++ {
			work.left[i] = right[i].Sub(work.pull[i])
			work.own[i] = work.undo[i].times(work.left[i])
			work.way[i] = work.own[i]
		}
	})
	size := dot(work.left, work.own, work.room)
	goal := close * close * max(size, dotUndone(right, work))
	for turn := range most {
		if !(size > goal) {
			return turn
		}
		work.apply(one, touches, work.way, work.pull)
		step := size / dot(work.way, work.pull, work.room)
		batched(count, func(from, to int) {
			for i := from; i < to; i++ {
				x[i] = x[i].Add(work.way[i].Scale(step))
				work.left[i] = work.left[i].Sub(work.pull[i].Scale(step))
				work.own[i] = work.undo[i].times(work.left[i])
			}
		})
		next := dot(work.left, work.own, work.room)
		keep := next / size
		size = next
		batched(count, func(from, to int) {
			for i := from; i < to; i++ {
				work.way[i] = work.own[i].Add(work.way[i].Scale(keep))
			}
		})
	}
	return most
}

// dotUndone is the size of the right hand side as the solver measures it.
func dotUndone(right []maths.Vec, work *solver) float64 {
	batched(len(right), func(from, to int) {
		total := 0.0
		for i := from; i < to; i++ {
			total += right[i].Dot(work.undo[i].times(right[i]))
		}
		work.room[from/batch] = total
	})
	total := 0.0
	for k := range (len(right) + batch - 1) / batch {
		total += work.room[k]
	}
	return total
}

// apply is the matrix and the touches on x.
func (work *solver) apply(one *net, touches []touch, x, into []maths.Vec) {
	batched(len(x), func(from, to int) {
		for i := from; i < to; i++ {
			var sum maths.Vec
			for k := one.start[i]; k < one.start[i+1]; k++ {
				sum = sum.Add(one.value[k].times(x[one.other[k]]))
			}
			into[i] = sum
		}
	})
	batched(len(touches), func(from, to int) {
		for i := from; i < to; i++ {
			touches[i].felt = touches[i].feel(x)
		}
	})
	for i := range touches {
		touches[i].press(into, 1)
	}
}
