// Package weldment melts straight pipes together into one skin, each joint
// swollen as a weld is, and gives back which pipe each face came from.
package weldment

import (
	"errors"
	"math"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Pipe is a round pipe from From to To. One whose ends are the same is a ball.
// Metal is the caller's own number for what it is made of.
type Pipe struct {
	From, To maths.Vec
	Radius   float64
	Metal    int
}

// Frame is pipes to be welded. Weld is how far a joint flows, Cell the size of
// the skin's facets, and Dent how deep the wear goes, all in metres.
type Frame struct {
	Pipes            []Pipe
	Weld, Cell, Dent float64
	Seed             uint64
}

// Skin is a welded frame's surface: its corners and normals, and its faces
// and the metal of each.
type Skin struct {
	Points, Normals []maths.Vec
	Faces           [][3]int
	Metals          []int
	edges           map[[2]int]bool // the ways round faces already go
}

// most is the count of lattice cells past which a frame is refused.
const most = 60_000_000

// hairs is how far in a second sheet stands, in metres.
const hairs = 1e-4

// ErrFrame is a frame that cannot be welded.
var ErrFrame = errors.New("weldment: a frame needs pipes with a radius over " +
	"a cell, a weld and a cell over nought, and a dent of nought or more " +
	"under half its thinnest pipe")

type cell [3]int32

// away is how far a place is from a pipe's skin, below nought inside it.
func (pipe Pipe) away(at maths.Vec) float64 {
	along, from := pipe.To.Sub(pipe.From), at.Sub(pipe.From)
	share := 0.0
	if long := along.Dot(along); long > 0 {
		share = min(max(from.Dot(along)/long, 0), 1)
	}
	return from.Sub(along.Scale(share)).Len() - pipe.Radius
}

// check says whether the frame can be welded.
func (frame Frame) check() error {
	if len(frame.Pipes) == 0 || !(frame.Weld > 0) || !(frame.Cell > 0) ||
		!(frame.Dent >= 0) {
		return ErrFrame
	}
	for _, pipe := range frame.Pipes {
		if !(pipe.Radius > frame.Cell) || pipe.Radius < 2*frame.Dent {
			return ErrFrame
		}
	}
	return nil
}

// Melt is the skin over the whole frame.
func (frame Frame) Melt() (Skin, error) {
	if err := frame.check(); err != nil {
		return Skin{}, err
	}
	size := frame.Cell
	reach := 4*frame.Weld + frame.Dent + 2*size
	near := map[cell][]int32{} // the pipes near each block of cells
	const block = 6
	wide := size * block
	for i, pipe := range frame.Pipes {
		pad := pipe.Radius + reach
		low, high := cellOf(least(pipe.From, pipe.To).Sub(maths.V(pad, pad, pad)), wide),
			cellOf(greatest(pipe.From, pipe.To).Add(maths.V(pad, pad, pad)), wide)
		if span(low, high) > most {
			return Skin{}, ErrFrame
		}
		for x := low[0]; x <= high[0]; x++ {
			for y := low[1]; y <= high[1]; y++ {
				for z := low[2]; z <= high[2]; z++ {
					middle := maths.V(float64(x)+.5, float64(y)+.5, float64(z)+.5).Scale(wide)
					if pipe.away(middle) < reach+wide*.87 {
						near[cell{x, y, z}] = append(near[cell{x, y, z}], int32(i))
					}
				}
			}
		}
	}
	blocks := make([]cell, 0, len(near))
	for key := range near {
		blocks = append(blocks, key)
	}
	slices.SortFunc(blocks, func(a, b cell) int { return slices.Compare(a[:], b[:]) })

	value := func(at maths.Vec) float64 {
		return frame.field(near[cellOf(at, wide)], at)
	}
	corner := func(c cell) maths.Vec {
		return maths.V(float64(c[0]), float64(c[1]), float64(c[2])).Scale(size)
	}
	// every block's lattice is worked out at once, each on its own
	held := make([][]float64, len(blocks))
	var all sync.WaitGroup
	next := atomic.Int64{}
	for range runtime.GOMAXPROCS(0) {
		all.Go(func() {
			for i := int(next.Add(1)) - 1; i < len(blocks); i = int(next.Add(1)) - 1 {
				own, close := make([]float64, block*block*block), near[blocks[i]]
				for n := range own {
					own[n] = frame.field(close, corner(cell{blocks[i][0]*block + int32(n%block),
						blocks[i][1]*block + int32(n/block%block), blocks[i][2]*block + int32(n/block/block)}))
				}
				held[i] = own
			}
		})
	}
	all.Wait()
	number := make(map[cell]int, len(blocks))
	for i, key := range blocks {
		number[key] = i
	}
	node := func(c cell) float64 {
		var key cell
		for axis := range 3 {
			key[axis] = int32(math.Floor(float64(c[axis]) / block))
		}
		i, found := number[key]
		if !found {
			return size // clear of every pipe
		}
		return held[i][c[0]-key[0]*block+block*(c[1]-key[1]*block+block*(c[2]-key[2]*block))]
	}
	skin := Skin{edges: map[[2]int]bool{}}
	places := map[cell]int{}
	// place is the one corner the skin has in a cell it passes through: the
	// middle of where it crosses the cell's edges.
	place := func(c cell) int {
		if at, ok := places[c]; ok {
			return at
		}
		var sum maths.Vec
		count := 0.0
		for axis := range 3 {
			for turn := range 4 {
				a := c
				a[(axis+1)%3] += int32(turn & 1)
				a[(axis+2)%3] += int32(turn >> 1)
				b := a
				b[axis]++
				from, to := node(a), node(b)
				if (from < 0) == (to < 0) {
					continue
				}
				sum = sum.Add(corner(a).Add(corner(b).Sub(corner(a)).Scale(from / (from - to))))
				count++
			}
		}
		at := sum.Scale(1 / count)
		step := size * .5
		slope := maths.V(
			value(at.Add(maths.V(step, 0, 0)))-value(at.Sub(maths.V(step, 0, 0))),
			value(at.Add(maths.V(0, step, 0)))-value(at.Sub(maths.V(0, step, 0))),
			value(at.Add(maths.V(0, 0, step)))-value(at.Sub(maths.V(0, 0, step))))
		skin.Points = append(skin.Points, at)
		skin.Normals = append(skin.Normals, slope.Unit())
		places[c] = len(skin.Points) - 1
		return places[c]
	}
	for i, key := range blocks {
		low, high := slices.Min(held[i]), slices.Max(held[i])
		if low > 2*size || high < -2*size {
			continue // the skin is not near this block
		}
		for n := range block * block * block {
			c := cell{key[0]*block + int32(n%block),
				key[1]*block + int32(n/block%block), key[2]*block + int32(n/block/block)}
			from := node(c)
			for axis := range 3 {
				b := c
				b[axis]++
				if (from < 0) == (node(b) < 0) {
					continue
				}
				var ring [4]int
				for i, turn := range [4][2]int32{{0, 0}, {-1, 0}, {-1, -1}, {0, -1}} {
					d := c
					d[(axis+1)%3] += turn[0]
					d[(axis+2)%3] += turn[1]
					ring[i] = place(d)
				}
				if from >= 0 {
					ring[1], ring[3] = ring[3], ring[1]
				}
				metal := frame.metal(near[cellOf(corner(c), wide)], corner(c))
				skin.add(ring[0], ring[1], ring[2], metal)
				skin.add(ring[0], ring[2], ring[3], metal)
			}
		}
	}
	return skin, nil
}

// add puts in a face, unless it has no area.
func (skin *Skin) add(a, b, c, metal int) {
	p, q, r := skin.Points[a], skin.Points[b], skin.Points[c]
	if q.Sub(p).Cross(r.Sub(p)).Len() < 1e-10 {
		return
	}
	face := [3]int{a, b, c}
	taken := false
	for k := range face {
		taken = taken || skin.edges[[2]int{face[k], face[(k+1)%3]}]
	}
	if taken {
		// two sheets meet along this edge. A mesh takes corners in one place
		// for one corner, so the second sheet stands a hair further in, and
		// no two such sheets by the same hair
		hair := hairs * (1 + float64(len(skin.Points))*1e-7)
		for k, at := range face {
			skin.Points = append(skin.Points, skin.Points[at].Sub(skin.Normals[at].Scale(hair)))
			skin.Normals = append(skin.Normals, skin.Normals[at])
			face[k] = len(skin.Points) - 1
		}
	}
	for k := range face {
		skin.edges[[2]int{face[k], face[(k+1)%3]}] = true
	}
	skin.Faces = append(skin.Faces, face)
	skin.Metals = append(skin.Metals, metal)
}

// field is how far a place is from the melted skin. The sum does not care
// which pipe comes first, and swells more where more pipes meet.
func (frame Frame) field(near []int32, at maths.Vec) float64 {
	closest := math.Inf(1)
	for _, i := range near {
		closest = min(closest, frame.Pipes[i].away(at))
	}
	if math.IsInf(closest, 1) {
		return frame.Cell
	}
	sum := 0.0
	for _, i := range near {
		sum += math.Exp((closest - frame.Pipes[i].away(at)) / frame.Weld)
	}
	melted := closest - frame.Weld*math.Log(sum)
	if frame.Dent == 0 || math.Abs(melted) > 3*frame.Dent+2*frame.Cell {
		return melted
	}
	// knocks: broad shallow hollows, only ever inward, and a rough skin
	knock := noise.Gradient(frame.Seed, at.X*.9, at.Y*.9, at.Z*.9)
	rough := noise.Gradient(frame.Seed+1, at.X*4.5, at.Y*4.5, at.Z*4.5)
	return melted + frame.Dent*(math.Max(0, knock-.12)*1.7+.12*rough)
}

// metal is what the nearest pipe is made of.
func (frame Frame) metal(near []int32, at maths.Vec) int {
	closest, metal := math.Inf(1), 0
	for _, i := range near {
		if far := frame.Pipes[i].away(at); far < closest {
			closest, metal = far, frame.Pipes[i].Metal
		}
	}
	return metal
}

// cellOf is the cell of a lattice a place falls in.
func cellOf(at maths.Vec, size float64) cell {
	return cell{int32(math.Floor(at.X/size + 1e-9)),
		int32(math.Floor(at.Y/size + 1e-9)), int32(math.Floor(at.Z/size + 1e-9))}
}

// span is how many cells a block from low to high holds, both ends counted.
func span(low, high cell) float64 {
	return float64(high[0]-low[0]+1) * float64(high[1]-low[1]+1) * float64(high[2]-low[2]+1)
}

// least is the lower of two places on every axis.
func least(a, b maths.Vec) maths.Vec {
	return maths.V(min(a.X, b.X), min(a.Y, b.Y), min(a.Z, b.Z))
}

// greatest is the higher of two places on every axis.
func greatest(a, b maths.Vec) maths.Vec {
	return maths.V(max(a.X, b.X), max(a.Y, b.Y), max(a.Z, b.Z))
}
