package briar

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// flat is a place in a half-plane through the bowl's axis: out from it, and
// up it, in metres.
type flat struct{ out, up float64 }

// outline is the bowl's wall from heel to rim, as shares of half its width
// and of its height; picked off the photograph. It is turned about the axis.
var outline = []flat{
	{0, 0}, {.40, .008}, {.66, .048}, {.85, .12}, {.965, .22}, {1, .34},
	{.99, .46}, {.955, .60}, {.90, .74}, {.86, .86}, {.845, .95},
}

// The bowl's chamber and rim; the sizes are recalled from pipes at large.
const (
	woodTop    = .976 // of the bowl's height; the gold covers the rest
	boreShare  = .476 // chamber across, of the bowl's width: 20 mm in 42
	boreFloor  = .28  // of the bowl's height, the chamber's lowest place
	lipRound   = .0008
	curveSteps = 8 // pieces between two points of the outline
)

// The shank and its join to the bowl; picked by eye.
const (
	rootRadius  = .200 // of the bowl's width, where the shank starts
	jointRadius = .225 // of the bowl's width, at the band
	blend       = .26  // of the bowl's width, how far the join rounds
)

// cell is the side of one cell the wood's skin is cut from, m.
const cell = .00045

// profile is the outline made smooth, in metres, closed back to the axis.
func profile(spec Spec) []flat {
	half := spec.BowlWidth / 2
	point := func(i int) flat {
		return outline[min(max(i, 0), len(outline)-1)]
	}
	var line []flat
	for i := range len(outline) - 1 {
		for k := range curveSteps {
			share := float64(k) / curveSteps
			a, b, c, d := point(i-1), point(i), point(i+1), point(i+2)
			out := geometry.CatmullRom(a.out, b.out, c.out, d.out, share)
			up := geometry.CatmullRom(a.up, b.up, c.up, d.up, share)
			line = append(line, flat{out * half, up * spec.BowlHeight})
		}
	}
	last := point(len(outline) - 1)
	top := woodTop * spec.BowlHeight
	return append(line, flat{last.out * half, last.up * spec.BowlHeight},
		flat{(last.out - .05) * half, top}, flat{0, top})
}

// widthAt is how far the wall stands from the axis at a height.
func widthAt(line []flat, up float64) float64 {
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		if up >= a.up && up <= b.up && b.up > a.up {
			return a.out + (b.out-a.out)*(up-a.up)/(b.up-a.up)
		}
	}
	return line[len(line)-1].out
}

// within is the signed distance from a place to the closed outline, below
// nought inside it. The axis itself closes it and is no wall.
func within(line []flat, at flat) float64 {
	least, inside := math.Inf(1), false
	for i := 1; i < len(line); i++ {
		a, b := line[i-1], line[i]
		dx, dy := b.out-a.out, b.up-a.up
		t := ((at.out-a.out)*dx + (at.up-a.up)*dy) / (dx*dx + dy*dy)
		t = min(max(t, 0), 1)
		x, y := at.out-a.out-t*dx, at.up-a.up-t*dy
		least = math.Min(least, x*x+y*y)
		if (a.up > at.up) != (b.up > at.up) &&
			at.out < a.out+dx*(at.up-a.up)/dy {
			inside = !inside
		}
	}
	if inside {
		return -math.Sqrt(least)
	}
	return math.Sqrt(least)
}

// shank is the signed distance to the shank: round, thickening toward its
// end, and cut off square in the middle of the band.
func (at layout) shank(place maths.Vec) float64 {
	long := at.joint.Sub(at.root).Len()
	run := place.Sub(at.root).Dot(at.rise)
	t := min(max(run/long, 0), 1)
	width := at.spec.BowlWidth
	radius := width * (rootRadius + (jointRadius-rootRadius)*t)
	off := place.Sub(at.root.Add(at.rise.Scale(t*long))).Len() - radius
	return math.Max(off, run-long)
}

// chamber is the signed distance to the bore: round bottomed, open above.
func (spec Spec) chamber(place maths.Vec) float64 {
	radius := boreShare * spec.BowlWidth / 2
	low := boreFloor*spec.BowlHeight + radius
	up := math.Min(place.Y-low, 0)
	return math.Sqrt(place.X*place.X+up*up+place.Z*place.Z) - radius
}

// field is the signed distance to the whole of the wood.
func (at layout) field(line []flat) func(maths.Vec) float64 {
	join := blend * at.spec.BowlWidth
	return func(place maths.Vec) float64 {
		bowl := within(line, flat{math.Hypot(place.X, place.Z), place.Y})
		both := geometry.SmoothMin(bowl, at.shank(place), join)
		return -geometry.SmoothMin(-both, at.spec.chamber(place), lipRound)
	}
}

// The box the mesher cuts in, in its own units.
var (
	gridLow  = maths.V(-1.9, -.75, -1)
	gridSpan = maths.V(3.8, 1.5, 2)
)

// woodBox is the box the wood lies well inside.
func (at layout) woodBox() maths.Box {
	half := at.spec.BowlWidth/2 + sideRoom
	return maths.NewBox(maths.V(-half, -endRoom, -half),
		maths.V(half, math.Max(at.spec.BowlHeight,
			at.joint.Y+half)+endRoom, math.Max(half, at.joint.Z+half)))
}

// skin cuts the wood's one closed skin from its field.
func (at layout) skin() (*shape.Mesh, error) {
	box := at.woodBox()
	span := box.Max.Sub(box.Min)
	world := func(p maths.Vec) maths.Vec {
		p = p.Sub(gridLow)
		return box.Min.Add(maths.V(p.X/gridSpan.X*span.X,
			p.Y/gridSpan.Y*span.Y, p.Z/gridSpan.Z*span.Z))
	}
	field := at.field(profile(at.spec))
	shifted := func(p maths.Vec) maths.Vec { return world(p).Sub(at.button) }
	return geometry.FieldMeshShared(
		func(p maths.Vec) float64 { return field(world(p)) }, shifted,
		int(span.X/cell), int(span.Y/cell), int(span.Z/cell))
}
