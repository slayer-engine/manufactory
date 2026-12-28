package barber

import (
	"fmt"
	"math"
	"sync/atomic"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// block is what the hair lies on, as a hatter's block is: the skull, the neck
// and the shoulders, with a smooth cup over each ear, for hair goes over an ear
// in one slope and not into its folds.
//
// It answers how far off the skin a place is from a grid of places that have
// been asked for before, since a head of hair asks some millions of times.
type block struct {
	skin   *mesh.Mesh
	corner maths.Vec
	count  [3]int
	// known are metres off the skin, as the bits of a float32, and no bits at
	// all where nobody has asked. Two cuts of one head may ask at once.
	known []atomic.Uint32
	cups  []cup
}

// cup is a piece of a ball that covers one ear.
type cup struct {
	middle maths.Vec
	radius float64
}

// The block's grid, in metres: how far apart its places are, and how far the
// box of them reaches from the head.
const (
	pitch      = .008
	blockSide  = .32
	blockFront = .26
	blockBack  = .30
	blockOver  = .10
	blockUnder = .66
)

// newBlock is the block of a head.
func newBlock(head *Head, at marks) (*block, error) {
	bare, cups := head.Surface.Faces, []cup(nil)
	for _, side := range [...]float64{1, -1} {
		if box, has := head.earBox(side); has {
			var under []maths.Vec
			bare, under = head.without(bare, box, side)
			cups = append(cups, cupOver(under, side))
		}
	}
	skin, err := mesh.New(head.Surface.Points, bare, nil, false)
	if err != nil {
		return nil, fmt.Errorf("the skin under the hair: %w", err)
	}
	made := &block{skin: skin, corner: maths.V(-blockSide, head.Chin-blockUnder,
		at.middle.Z-blockBack), cups: cups}
	size := maths.V(2*blockSide, at.crown.Y+blockOver-made.corner.Y,
		blockBack+blockFront)
	made.count = [3]int{cells(size.X), cells(size.Y), cells(size.Z)}
	made.known = make([]atomic.Uint32, made.count[0]*made.count[1]*made.count[2])
	return made, nil
}

// cells is how many places of the grid a length has.
func cells(length float64) int { return int(length/pitch) + 2 }

// cupOver is the cup over some points of one side, 1 or -1, that are given as if
// it were the left.
func cupOver(points []maths.Vec, side float64) cup {
	const wide, clear = .046, .0015 // metres of half the cup, and over the ear
	box := geometry.GrowBox(maths.Box{Min: points[0], Max: points[0]}, points[1:])
	out := box.Max.X - box.Min.X + clear
	radius := (wide*wide + out*out) / (2 * out)
	middle := mixed(box.Min, box.Max, .5)
	middle.X = side * (box.Max.X + clear - radius)
	return cup{radius: radius, middle: middle}
}

// earBox is the box of the ear on one side, 1 or -1, as if it were the left, and
// whether there is an ear.
func (head *Head) earBox(side float64) (box maths.Box, has bool) {
	var ear []maths.Vec
	for i, face := range head.Surface.Faces {
		if !head.Ear(i) {
			continue
		}
		for _, corner := range face {
			if point := head.Surface.Points[corner]; point.X*side > 0 {
				ear = append(ear, maths.V(point.X*side, point.Y, point.Z))
			}
		}
	}
	if len(ear) == 0 {
		return maths.Box{}, false
	}
	return geometry.GrowBox(maths.Box{Min: ear[0], Max: ear[0]}, ear[1:]), true
}

// without is some faces less those of an ear and of a finger's breadth of skin
// all round it, and the points of what was taken, as if it were the left. That
// skin goes down into the groove behind the ear, and hair lies over it: a block
// that ended there would not know its inside from its outside.
func (head *Head) without(faces [][3]int, ear maths.Box, side float64) (
	bare [][3]int, taken []maths.Vec) {
	const round = .012 // metres
	low := ear.Min.Sub(maths.V(2*round, round, round))
	high := ear.Max.Add(maths.V(round, round, round))
	for _, face := range faces {
		in, corners := false, [3]maths.Vec{}
		for i, corner := range face {
			at := head.Surface.Points[corner]
			at.X *= side
			corners[i] = at
			in = in || at.X > low.X && at.X < high.X && at.Y > low.Y &&
				at.Y < high.Y && at.Z > low.Z && at.Z < high.Z
		}
		if in {
			taken = append(taken, corners[:]...)
		} else {
			bare = append(bare, face)
		}
	}
	return bare, taken
}

// node is how far off the skin one place of the grid is, under it below nought.
func (on *block) node(x, y, z int) float64 {
	index := (z*on.count[1]+y)*on.count[0] + x
	if bits := on.known[index].Load(); bits != 0 {
		return float64(math.Float32frombits(bits))
	}
	place := on.corner.Add(maths.V(float64(x), float64(y), float64(z)).Scale(pitch))
	off := float32(offSkin(on.skin, place))
	on.known[index].Store(math.Float32bits(off))
	return float64(off)
}

// offSkin is how far a place is off a skin, and less than nought inside it.
func offSkin(skin *mesh.Mesh, place maths.Vec) float64 {
	near, met := skin.SurfaceNear(place)
	if !met {
		return math.Inf(1)
	}
	away := place.Sub(near.Point)
	return math.Copysign(away.Len(), away.Dot(near.Normal))
}

// off is how far a place is off the block, and the way straight out of it.
func (on *block) off(place maths.Vec) (float64, maths.Vec) {
	off, out := on.offBare(place)
	if math.IsInf(off, 1) {
		return off, out
	}
	for _, one := range on.cups {
		const round = .012 // metres over which a cup goes over into the skin
		away := place.Sub(one.middle)
		above := away.Len() - one.radius
		share := max(0, min(1, .5+.5*(off-above)/round))
		off = mix(off, above, share) - round*share*(1-share)
		out = mixed(out, away.Unit(), share)
	}
	return off, out.Unit()
}

// offBare is off without the ears. Past the grid there is nothing to touch.
func (on *block) offBare(place maths.Vec) (float64, maths.Vec) {
	at := place.Sub(on.corner).Scale(1 / pitch)
	x, y, z := int(math.Floor(at.X)), int(math.Floor(at.Y)), int(math.Floor(at.Z))
	if x < 0 || y < 0 || z < 0 || x+1 >= on.count[0] || y+1 >= on.count[1] ||
		z+1 >= on.count[2] {
		return math.Inf(1), maths.Vec{}
	}
	at = at.Sub(maths.V(float64(x), float64(y), float64(z)))
	off := 0.0
	var out maths.Vec
	for corner := range 8 {
		i, j, k := corner&1, corner>>1&1, corner>>2
		here := on.node(x+i, y+j, z+k)
		wx, dx := share(i, at.X)
		wy, dy := share(j, at.Y)
		wz, dz := share(k, at.Z)
		off += here * wx * wy * wz
		out = out.Add(maths.V(here*dx*wy*wz, here*wx*dy*wz, here*wx*wy*dz))
	}
	return off, out
}

// share is how much of one end of a cell counts at a place in it, and how that
// changes along it.
func share(end int, at float64) (float64, float64) {
	if end == 0 {
		return 1 - at, -1
	}
	return at, 1
}
