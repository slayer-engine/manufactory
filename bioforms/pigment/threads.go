package pigment

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Threads are fine wandering lines, such as the broken veins of a face that
// has been out in the wind. They are laid on the chart's XY plane, seen from
// +Z, which suits skin that faces that way more or less.
type Threads struct {
	Seed uint64
	// Count is how many threads are tried. One is grown where Region says,
	// as often as its coverage there.
	Count int
	// Length is a thread's greatest, and Radius its half width where it is
	// widest, in chart units.
	Length, Radius float64
	// Wander is how far it turns from its way, in radians a step.
	Wander float64
	// Least and Most are the corners of the plane the threads start in, and
	// Depth the least Z of the skin that shows them.
	Least, Most maths.Vec
	Region      Mask
}

// threadSteps is how many straight pieces a thread has at most.
const threadSteps = 14

// threadPiece is one straight piece of a thread, its half width and how far
// along the thread it is.
type threadPiece struct {
	ax, ay, bx, by, half, strength float64
}

// threadNet is grown threads, and which pass near each cell of a grid.
type threadNet struct {
	pieces []threadPiece
	cells  map[[2]int][]int32
	cell   float64
	least  float64
	region Mask
}

// NewThreads grows the threads once. The mask is safe to read from many.
func NewThreads(spec Threads) (Mask, error) {
	if spec.Count < 1 || !positive(spec.Length) || !positive(spec.Radius) ||
		spec.Wander < 0 || !finite(spec.Least) || !finite(spec.Most) || spec.Region == nil {
		return nil, fmt.Errorf("pigment: threads need a count, a length, a radius, " +
			"a finite box and a region")
	}
	net := &threadNet{cells: map[[2]int][]int32{}, cell: spec.Length / 8,
		least: spec.Least.Z, region: spec.Region}
	for thread := range spec.Count {
		draw := func(k int64) float64 { return noise.Hash2(spec.Seed, int64(thread), k) }
		at := maths.V(spec.Least.X+draw(0)*(spec.Most.X-spec.Least.X),
			spec.Least.Y+draw(1)*(spec.Most.Y-spec.Least.Y), spec.Most.Z)
		if draw(2) < spec.Region.Coverage(at, 0) {
			net.grow(spec, at, uint64(thread))
		}
	}
	return net, nil
}

// grow runs one thread from its start, thinning, with now and then a fork.
func (net *threadNet) grow(spec Threads, at maths.Vec, thread uint64) {
	seed := noise.Mix(spec.Seed + 7*thread + 1)
	draw := func(k, step int64) float64 { return noise.Hash2(seed, k, step) }
	heading := 2 * math.Pi * draw(0, 0)
	steps := threadSteps/2 + int(draw(1, 0)*threadSteps/2)
	stride := spec.Length * (.45 + .55*draw(2, 0)) / threadSteps
	strength := .35 + .65*draw(3, 0)
	x, y := at.X, at.Y
	for step := range steps {
		along := float64(step) / float64(steps)
		half := spec.Radius * (.45 + .55*math.Sin(math.Pi*(.15+.8*along)))
		heading += spec.Wander * 2 * (draw(4, int64(step)) - .5)
		nextX, nextY := x+stride*math.Cos(heading), y+stride*math.Sin(heading)
		net.add(threadPiece{x, y, nextX, nextY, half, strength})
		if draw(5, int64(step)) < .22 {
			turn := heading + math.Copysign(.8, draw(6, int64(step))-.5)
			long := 1.6 * stride
			net.add(threadPiece{nextX, nextY, nextX + long*math.Cos(turn),
				nextY + long*math.Sin(turn), .6 * half, .8 * strength})
		}
		x, y = nextX, nextY
	}
}

// add keeps a piece in every cell it may show in.
func (net *threadNet) add(piece threadPiece) {
	index := int32(len(net.pieces))
	net.pieces = append(net.pieces, piece)
	room := 3 * piece.half
	low := net.cellAt(min(piece.ax, piece.bx)-room, min(piece.ay, piece.by)-room)
	high := net.cellAt(max(piece.ax, piece.bx)+room, max(piece.ay, piece.by)+room)
	for x := low[0]; x <= high[0]; x++ {
		for y := low[1]; y <= high[1]; y++ {
			net.cells[[2]int{x, y}] = append(net.cells[[2]int{x, y}], index)
		}
	}
}

// cellAt is the grid cell a place is in.
func (net *threadNet) cellAt(x, y float64) [2]int {
	return [2]int{int(math.Floor(x / net.cell)), int(math.Floor(y / net.cell))}
}

// Coverage is how much of a thread is at a point. One narrower than the pixel
// is as much fainter.
func (net *threadNet) Coverage(point maths.Vec, footprint float64) float64 {
	if point.Z < net.least {
		return 0
	}
	var most float64
	for _, index := range net.cells[net.cellAt(point.X, point.Y)] {
		piece := net.pieces[index]
		half := math.Hypot(piece.half, max(0, footprint)/2)
		away := piece.away(point.X, point.Y) / half
		most = max(most, piece.strength*piece.half/half*(1-maths.Smooth(.3, 1.8, away)))
	}
	if most == 0 {
		return 0
	}
	return most * net.region.Coverage(point, footprint)
}

// away is how far a place is from the piece.
func (piece threadPiece) away(x, y float64) float64 {
	dx, dy := piece.bx-piece.ax, piece.by-piece.ay
	along := ((x-piece.ax)*dx + (y-piece.ay)*dy) / (dx*dx + dy*dy)
	along = max(0, min(1, along))
	return math.Hypot(x-piece.ax-along*dx, y-piece.ay-along*dy)
}
