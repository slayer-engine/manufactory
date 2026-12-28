package drape

import (
	"math"
	"slices"
	"sync"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// shellGrain is the side of a cell of the field round a body, in metres.
const shellGrain = .009

// Shell is how far any place is from somebody's skin, less than nought
// inside. It is read from a net of places where it was worked out exactly.
type Shell struct {
	low  maths.Vec
	size [3]int
	far  []float32
	// stood is how much farther out than the skin it is taken to be.
	stood float64
}

// layerStands is how far off the wearer each layer over another is held
// while it goes on alone: about what a layer under it is thick, with its
// folds. Picked.
const layerStands = .004

// under is the field of the same wearer with so many layers on them.
func (shell *Shell) under(layers int) *Shell {
	made := *shell
	made.stood = float64(layers) * layerStands
	return &made
}

// Room round the body the field is kept in, in metres.
const shellRoom = .08

// NewShell is the field round a skin.
func NewShell(points []maths.Vec, faces [][3]int) *Shell {
	low, high := points[0], points[0]
	for _, at := range points {
		low = maths.V(min(low.X, at.X), min(low.Y, at.Y), min(low.Z, at.Z))
		high = maths.V(max(high.X, at.X), max(high.Y, at.Y), max(high.Z, at.Z))
	}
	room := maths.V(shellRoom, shellRoom, shellRoom)
	made := &Shell{low: low.Sub(room)}
	wide := high.Add(room).Sub(made.low)
	made.size = [3]int{int(wide.X/shellGrain) + 2, int(wide.Y/shellGrain) + 2, int(wide.Z/shellGrain) + 2}
	made.worked(points, faces)
	return made
}

// Shod is the field round somebody as they stand, with what is on their feet.
func Shod(body *measure.Body) *Shell {
	made := fieldOf(body, body.Posed)
	for _, one := range body.Shod {
		other := &Shell{low: made.low, size: made.size}
		other.worked(one.Points, one.Faces)
		for i, far := range other.far {
			made.far[i] = min(made.far[i], far)
		}
	}
	return made
}

// worked works out the field for a skin in the box the shell has.
func (made *Shell) worked(points []maths.Vec, faces [][3]int) {
	inside := made.insides(points, faces)
	made.far = made.fars(points, faces)
	for i, in := range inside {
		if in >= 2 {
			made.far[i] = -made.far[i]
		}
	}
}

// count is how many places the field is kept at.
func (shell *Shell) count() int { return shell.size[0] * shell.size[1] * shell.size[2] }

// index is a place's number.
func (shell *Shell) index(at [3]int) int {
	return (at[1]*shell.size[0]+at[0])*shell.size[2] + at[2]
}

// place is where a kept place is.
func (shell *Shell) place(at [3]int) maths.Vec {
	return shell.low.Add(maths.V(float64(at[0]), float64(at[1]), float64(at[2])).Scale(shellGrain))
}

// spread runs a job for every number under a count, over the machine's
// cores. A job must write only what is its own.
func spread(count int, job func(int)) {
	hands := min(count, workers())
	var group sync.WaitGroup
	for hand := range hands {
		group.Go(func() {
			for i := hand; i < count; i += hands {
				job(i)
			}
		})
	}
	group.Wait()
}

// fars is how far each kept place is from the skin. Near the skin it is
// exact. Farther off, each place tries the triangles its neighbours are
// nearest to, passed along in sweeps both ways on each axis.
func (shell *Shell) fars(points []maths.Vec, faces [][3]int) []float32 {
	near := make([]int32, shell.count())
	far := make([]float32, shell.count())
	for i := range near {
		near[i], far[i] = -1, math.MaxFloat32
	}
	try := func(at [3]int, id int32) {
		if id < 0 {
			return
		}
		face := faces[id]
		away := toFace(shell.place(at), points[face[0]], points[face[1]], points[face[2]])
		if one := shell.index(at); float32(away) < far[one] {
			far[one], near[one] = float32(away), id
		}
	}
	rows := shell.binned(points, faces)
	spread(shell.size[1], func(j int) {
		for _, id := range rows[j] {
			low, high := shell.around(points, faces[id])
			for i := low[0]; i <= high[0]; i++ {
				for k := low[2]; k <= high[2]; k++ {
					try([3]int{i, j, k}, id)
				}
			}
		}
	})
	for range 2 {
		for axis := range 3 {
			shell.sweep(axis, near, try)
		}
	}
	return far
}

// sweep passes nearest triangles along an axis, there and back.
func (shell *Shell) sweep(axis int, near []int32, try func([3]int, int32)) {
	u, v := (axis+1)%3, (axis+2)%3
	spread(shell.size[u]*shell.size[v], func(line int) {
		var at [3]int
		at[u], at[v] = line/shell.size[v], line%shell.size[v]
		last := int32(-1)
		pass := func(k int) {
			at[axis] = k
			try(at, last)
			last = near[shell.index(at)]
		}
		for k := range shell.size[axis] {
			pass(k)
		}
		for k := shell.size[axis] - 1; k >= 0; k-- {
			pass(k)
		}
	})
}

// around is the kept places within a cell or two of a triangle.
func (shell *Shell) around(points []maths.Vec, face [3]int) (low, high [3]int) {
	a, b, c := points[face[0]].Sub(shell.low), points[face[1]].Sub(shell.low), points[face[2]].Sub(shell.low)
	for axis, all := range [3][3]float64{{a.X, b.X, c.X}, {a.Y, b.Y, c.Y}, {a.Z, b.Z, c.Z}} {
		low[axis] = max(int(slices.Min(all[:])/shellGrain)-1, 0)
		high[axis] = min(int(slices.Max(all[:])/shellGrain)+2, shell.size[axis]-1)
	}
	return low, high
}

// binned is the triangles near each level of kept places.
func (shell *Shell) binned(points []maths.Vec, faces [][3]int) [][]int32 {
	rows := make([][]int32, shell.size[1])
	for id, face := range faces {
		low, high := shell.around(points, face)
		for j := low[1]; j <= high[1]; j++ {
			rows[j] = append(rows[j], int32(id))
		}
	}
	return rows
}

// toFace is how far a place is from a triangle. (Ericson 2005, 5.1.5.)
func toFace(at, a, b, c maths.Vec) float64 {
	near, _ := onFace(at, a, b, c)
	return at.Sub(near).Len()
}

// onFace is the place on a triangle nearest another, and its shares of the
// three corners.
func onFace(at, a, b, c maths.Vec) (maths.Vec, [3]float64) {
	ab, ac, ap := b.Sub(a), c.Sub(a), at.Sub(a)
	d1, d2 := ab.Dot(ap), ac.Dot(ap)
	if d1 <= 0 && d2 <= 0 {
		return a, [3]float64{1, 0, 0}
	}
	bp := at.Sub(b)
	d3, d4 := ab.Dot(bp), ac.Dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return b, [3]float64{0, 1, 0}
	}
	if vc := d1*d4 - d3*d2; vc <= 0 && d1 >= 0 && d3 <= 0 {
		v := d1 / (d1 - d3)
		return a.Add(ab.Scale(v)), [3]float64{1 - v, v, 0}
	}
	cp := at.Sub(c)
	d5, d6 := ab.Dot(cp), ac.Dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return c, [3]float64{0, 0, 1}
	}
	if vb := d5*d2 - d1*d6; vb <= 0 && d2 >= 0 && d6 <= 0 {
		w := d2 / (d2 - d6)
		return a.Add(ac.Scale(w)), [3]float64{1 - w, 0, w}
	}
	if va := d3*d6 - d5*d4; va <= 0 && d4 >= d3 && d5 >= d6 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return b.Add(c.Sub(b).Scale(w)), [3]float64{0, 1 - w, w}
	}
	va, vb, vc := d3*d6-d5*d4, d5*d2-d1*d6, d1*d4-d3*d2
	whole := 1 / (va + vb + vc)
	v, w := vb*whole, vc*whole
	return a.Add(ab.Scale(v)).Add(ac.Scale(w)), [3]float64{1 - v - w, v, w}
}

// insides is, for each kept place, how many of three lines out of it along
// the axes say it is inside. Two of three is enough, so a small hole in the
// skin, such as a mouth, does no harm.
func (shell *Shell) insides(points []maths.Vec, faces [][3]int) []uint8 {
	votes := make([]uint8, shell.count())
	for axis := range 3 {
		shell.voted(axis, points, faces, votes)
	}
	return votes
}

// parts is a place as three numbers.
func parts(at maths.Vec) [3]float64 { return [3]float64{at.X, at.Y, at.Z} }

// aslant keeps a line out of the body from running along an edge of it.
var aslant = [2]float64{1.37e-7, 2.11e-7}

// voted counts, along one axis, how many times each line has met the skin
// before it comes to each kept place.
func (shell *Shell) voted(axis int, points []maths.Vec, faces [][3]int, votes []uint8) {
	u, v := (axis+1)%3, (axis+2)%3
	low := parts(shell.low)
	lines := make([][]float64, shell.size[u]*shell.size[v])
	for _, face := range faces {
		a, b, c := parts(points[face[0]]), parts(points[face[1]]), parts(points[face[2]])
		from, to := shell.around(points, face)
		for p := from[u]; p <= to[u]; p++ {
			for q := from[v]; q <= to[v]; q++ {
				x := low[u] + float64(p)*shellGrain + aslant[0]
				y := low[v] + float64(q)*shellGrain + aslant[1]
				if at, met := pierced(a, b, c, axis, x, y); met {
					line := p*shell.size[v] + q
					lines[line] = append(lines[line], at)
				}
			}
		}
	}
	spread(len(lines), func(line int) {
		met := lines[line]
		slices.Sort(met)
		var at [3]int
		at[u], at[v] = line/shell.size[v], line%shell.size[v]
		passed := 0
		for k := range shell.size[axis] {
			for passed < len(met) && met[passed] < low[axis]+float64(k)*shellGrain {
				passed++
			}
			at[axis] = k
			votes[shell.index(at)] += uint8(passed & 1)
		}
	})
}

// pierced is where a line along an axis meets a triangle.
func pierced(a, b, c [3]float64, axis int, x, y float64) (float64, bool) {
	u, v := (axis+1)%3, (axis+2)%3
	side := func(p, q [3]float64) float64 { return (q[u]-p[u])*(y-p[v]) - (q[v]-p[v])*(x-p[u]) }
	one, two, three := side(b, c), side(c, a), side(a, b)
	if (one < 0 || two < 0 || three < 0) && (one > 0 || two > 0 || three > 0) {
		return 0, false
	}
	whole := one + two + three
	if whole == 0 {
		return 0, false
	}
	return (one*a[axis] + two*b[axis] + three*c[axis]) / whole, true
}

// At is how far a place is out of the skin, and the way out. Past the
// field's own box it is far.
func (shell *Shell) At(at maths.Vec) (float64, maths.Vec) {
	from := at.Sub(shell.low).Scale(1 / shellGrain)
	i, j, k := int(math.Floor(from.X)), int(math.Floor(from.Y)), int(math.Floor(from.Z))
	if i < 0 || j < 0 || k < 0 || i >= shell.size[0]-1 || j >= shell.size[1]-1 || k >= shell.size[2]-1 {
		return shellRoom, maths.Vec{}
	}
	x, y, z := from.X-float64(i), from.Y-float64(j), from.Z-float64(k)
	var v [8]float64
	for one := range 8 {
		v[one] = float64(shell.far[shell.index([3]int{i + one&1, j + one>>1&1, k + one>>2&1})])
	}
	mix := func(a, b, t float64) float64 { return a + (b-a)*t }
	x00, x10 := mix(v[0], v[1], x), mix(v[2], v[3], x)
	x01, x11 := mix(v[4], v[5], x), mix(v[6], v[7], x)
	y0, y1 := mix(x00, x10, y), mix(x01, x11, y)
	way := maths.V(mix(mix(v[1]-v[0], v[3]-v[2], y), mix(v[5]-v[4], v[7]-v[6], y), z),
		mix(x10-x00, x11-x01, z), y1-y0)
	if way.Len() > 0 {
		way = way.Unit()
	}
	return mix(y0, y1, z) - shell.stood, way
}
