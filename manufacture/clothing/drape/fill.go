package drape

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// How a hollow is bridged where a body asks for it, in metres. Picked.
const (
	bridged   = .024 // half of the widest hollow that cloth goes straight over
	fillFades = .020 // the way in from the box's sides over which it begins
)

// Bridging is the number of the rules hollows are bridged by, as Rules is of
// those that cloth falls by. It changes nothing for a body with no hollow.
const Bridging = 2

// fieldOf is the field round a body's skin at one moment, with its hollows
// bridged where it asks for that.
func fieldOf(body *measure.Body, points []maths.Vec) *Shell {
	made := NewShell(points, body.Faces)
	if body.Bridged != nil {
		made.fill(*body.Bridged)
	}
	return made
}

// fill bridges the hollows of a skin inside a box, as what is worn next to it
// does: a hoop so big, rolled over the skin from front to back, does not go
// into them. It is done in upright slices, each by itself, so that one leg is
// never joined to the other. Nothing the skin has is ever outside what is
// made.
func (shell *Shell) fill(box maths.Box) {
	low, high := shell.cellsIn(box)
	reach := int(math.Ceil(bridged/shellGrain)) + 1
	spread(high[0]-low[0]+1, func(row int) {
		cut := shell.slice(low[0]+row, low, high, reach)
		rolled := cut.rolled(reach)
		for j := low[1]; j <= high[1]; j++ {
			for k := low[2]; k <= high[2]; k++ {
				at := [3]int{low[0] + row, j, k}
				one := shell.index(at)
				was := float64(shell.far[one])
				share := inBox(shell.place(at), box)
				shell.far[one] = float32((1-share)*was + share*min(rolled(j, k), was))
			}
		}
	})
}

// slice is an upright cut through a field, from front to back, with how far
// each place is from the skin in the cut itself.
type slice struct {
	low, size [2]int
	far       []float64
}

// at is how far a place of the cut is from the skin in it.
func (cut *slice) at(j, k int) float64 {
	return cut.far[(j-cut.low[0])*cut.size[1]+k-cut.low[1]]
}

// round runs over the places of a cut within a reach of one, with how far
// off each is, in metres.
func (cut *slice) round(j, k, reach int, job func(q, r int, off float64)) {
	for q := max(j-reach, cut.low[0]); q <= min(j+reach, cut.low[0]+cut.size[0]-1); q++ {
		for r := max(k-reach, cut.low[1]); r <= min(k+reach, cut.low[1]+cut.size[1]-1); r++ {
			job(q, r, shellGrain*math.Hypot(float64(q-j), float64(r-k)))
		}
	}
}

// slice is the cut at one place along x, a reach wider than a box. How far a
// place is from the skin in the cut is told from the places inside the skin
// that are near it, each of which knows how deep it is.
func (shell *Shell) slice(i int, low, high [3]int, reach int) *slice {
	cut := &slice{}
	for axis := range 2 {
		cut.low[axis] = max(low[axis+1]-reach, 0)
		cut.size[axis] = min(high[axis+1]+reach, shell.size[axis+1]-1) - cut.low[axis] + 1
	}
	cut.far = make([]float64, cut.size[0]*cut.size[1])
	for n := range cut.far {
		j, k := cut.low[0]+n/cut.size[1], cut.low[1]+n%cut.size[1]
		cut.far[n] = float64(shell.far[shell.index([3]int{i, j, k})])
		if cut.far[n] < 0 {
			continue
		}
		cut.far[n] = shellGrain * float64(reach)
		cut.round(j, k, reach, func(q, r int, off float64) {
			if deep := float64(shell.far[shell.index([3]int{i, q, r})]); deep < 0 {
				cut.far[n] = min(cut.far[n], deep+off)
			}
		})
	}
	return cut
}

// rolled is how far a place of the cut is from the skin that a hoop leaves:
// the hoop's own size less how far the place is from where its middle can be.
func (cut *slice) rolled(reach int) func(j, k int) float64 {
	return func(j, k int) float64 {
		best := shellGrain * float64(reach)
		cut.round(j, k, reach, func(q, r int, off float64) {
			if spare := cut.at(q, r) - bridged; spare >= 0 {
				best = min(best, off-spare)
			}
		})
		return bridged - best
	}
}

// cellsIn are the least and the most of the kept places in a box.
func (shell *Shell) cellsIn(box maths.Box) (low, high [3]int) {
	from, to := box.Min.Sub(shell.low), box.Max.Sub(shell.low)
	for axis, pair := range [3][2]float64{{from.X, to.X}, {from.Y, to.Y}, {from.Z, to.Z}} {
		low[axis] = max(int(pair[0]/shellGrain), 0)
		high[axis] = min(int(pair[1]/shellGrain)+1, shell.size[axis]-1)
	}
	return low, high
}

// inBox is nought at a box's sides and one well inside it.
func inBox(at maths.Vec, box maths.Box) float64 {
	in := min(at.X-box.Min.X, box.Max.X-at.X, at.Y-box.Min.Y, box.Max.Y-at.Y, at.Z-box.Min.Z, box.Max.Z-at.Z)
	return maths.Smooth(0, fillFades, in)
}
