package larder

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// stencil is a label brushed straight on to cloth or wood. It is laid flat at
// a place, and is on whatever is near enough to that.
type stencil struct {
	print *Print
	// middle is its own middle, and right and up are the ways over it.
	middle, right, up maths.Vec
	// wide and high are its size, and reach how far off its plane it is
	// still on, all in metres.
	wide, high, reach float64
}

// on is a place on the stencil's print, and whether it is there at all.
func (one stencil) on(p maths.Vec) (maths.Vec, bool) {
	off := p.Sub(one.middle)
	u, v := .5+off.Dot(one.right)/one.wide, .5+off.Dot(one.up)/one.high
	far := math.Abs(off.Dot(one.right.Cross(one.up)))
	return maths.V(u, v, 0), far <= one.reach && min(u, v) >= 0 &&
		max(u, v) <= 1
}

// stencilled is cloth or wood with stencils on it. A skin painted with it has
// its own places for its chart.
type stencilled struct {
	under texture.Texture
	marks []stencil
}

// At is the colour at a place, seen from no distance.
func (cloth stencilled) At(p maths.Vec) maths.Light {
	return cloth.Within(p, 0)
}

// Within is the colour under a pixel so many metres wide. What a stencil's
// paper would show is the cloth itself.
func (cloth stencilled) Within(p maths.Vec, footprint float64) maths.Light {
	colour := texture.Sample(cloth.under, p, footprint)
	for _, mark := range cloth.marks {
		if at, there := mark.on(p); there {
			ink, paper := mark.print.At(at), mark.print.ground
			colour = maths.RGB(colour.R*min(1, ink.R/paper.R),
				colour.G*min(1, ink.G/paper.G),
				colour.B*min(1, ink.B/paper.B))
		}
	}
	return colour
}

// stencil lays a label on a material, whose name then says so. No label is
// no stencil.
func (on *bench) stencil(of *thing.Material, label *Label, lies stencil) {
	if label == nil {
		return
	}
	print, err := label.Sheet(lies.wide, lies.high)
	if err != nil {
		on.faults = append(on.faults, err)
		return
	}
	lies.print = print
	cloth, already := of.Texture.(stencilled)
	if !already {
		cloth = stencilled{under: of.Texture}
	}
	cloth.marks = append(cloth.marks, lies)
	of.Texture, of.Name = cloth, of.Name+", "+label.key()
}

// onFront is a stencil on what faces plus z.
func onFront(up, out, wide, high, reach float64) stencil {
	return stencil{middle: maths.V(0, up, out), right: maths.V(1, 0, 0),
		up: maths.V(0, 1, 0), wide: wide, high: high, reach: reach}
}

// fromOver is a stencil on what faces up, its foot to the front.
func fromOver(up, wide, high, reach float64) stencil {
	return stencil{middle: maths.V(0, up, 0), right: maths.V(1, 0, 0),
		up: maths.V(0, 0, -1), wide: wide, high: high, reach: reach}
}

// jute is sacking: threads two ways, none of them even, and handled.
type jute struct {
	colour maths.Light
	seed   uint64
}

// A sack's threads, in metres; picked by eye.
const (
	juteThread = .0016
	juteSlub   = .030 // how long a thick place in a thread is
)

// At is the cloth at a place, seen from no distance.
func (cloth jute) At(p maths.Vec) maths.Light { return cloth.Within(p, 0) }

// Within is the cloth under a pixel so many metres wide. Threads finer than
// it are not there.
func (cloth jute) Within(p maths.Vec, footprint float64) maths.Light {
	const threads, stains, dark, light = .42, .30, .62, .30
	fine := 1 - maths.Smooth(.4*juteThread, 1.5*juteThread, footprint)
	up := p.Y + p.Z
	weft := noise.Fractal(cloth.seed, p.X/juteSlub, up/juteThread, 0, 2)
	warp := noise.Fractal(cloth.seed+1, p.X/juteThread, up/juteSlub, 0, 2)
	worn := noise.Fractal(cloth.seed+2, p.X*9, p.Y*9, p.Z*9, 3)
	return clamped(cloth.colour.Scale(dark + light +
		threads*fine*(weft+warp) + stains*worn))
}

// sacking is jute as a material. Its colour is picked.
func sacking(seed uint64) *thing.Material {
	return &thing.Material{Name: fmt.Sprintf("sacking, %d", seed),
		Colour: light([3]float64{.40, .275, .135}), Gloss: .05, Index: 1.4,
		Texture: jute{light([3]float64{.40, .275, .135}), seed},
		Crinkle: &thing.Crinkle{Size: 2 * juteThread, Slope: .22, Seed: 21}}
}

// twined is string or netting. Its colour is picked.
func twined(name string, colour [3]float64) *thing.Material {
	return &thing.Material{Name: name, Colour: light(colour), Gloss: .08,
		Index: 1.4, Crinkle: &thing.Crinkle{Size: .0012, Slope: .3, Seed: 22}}
}

// The colours of string: new, and tarred against the wet. Picked.
var (
	paleTwine   = [3]float64{.50, .39, .22}
	tarredTwine = [3]float64{.105, .062, .028}
)
