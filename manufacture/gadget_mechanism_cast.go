package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// The proportions of a long block, each a share of its wall's thickness
// or of its own width, picked by eye against production engine blocks.
const (
	panFlange   = 3.0  // how far the pan rail stands out, in walls
	skirtDrop   = .5   // the skirt under the crank, in half widths
	endWalls    = 1.8  // an end cover's thickness, in walls
	bellFlange  = 1.08 // the bellhousing flange, wider than the block
	crankHole   = .42  // the crank's way through, in half widths
	crownRise   = .32  // the cam cover's crown, in half widths
	crownPoints = 16   // corners along the crown
	gasketHigh  = .004 // metres of gasket seen between head and block
	headFoot    = .006 // where the head's side starts above the deck
	boltInset   = .93  // the flange's bolts, inside its outline
)

// blockCast gathers one bank's castings.
type blockCast struct {
	of    blockMeasure
	path  string
	parts []mechanismPart
}

// add puts one solid into the bank's frame, turned in degrees.
func (cast *blockCast) add(name string, at, turn maths.Vec,
	solid mechanismSolid) {
	local := maths.NewSubspace(at,
		mechanismRotation([3]float64{turn.X, turn.Y, turn.Z}), 1)
	chain := append(append([]mechanismFrame(nil), cast.of.frames...),
		mechanismFrame{trans: local})
	cast.parts = append(cast.parts, mechanismPart{path: cast.path + name,
		solid: solid, motion: mechanismMotion(chain), frames: chain})
}

// plate is an outline cast to a thickness, along the engine.
func plate(finish string, outline [][2]float64, thick float64,
	holes ...mechanismHole) mechanismSolid {
	return mechanismSolid{Kind: mechanismPierced, Finish: finish,
		Outline: outline, Length: thick, Holes: holes}
}

// slab is a casting's square boss, rib or flange.
func slab(finish string, x, y, z float64) mechanismSolid {
	return mechanismSolid{Kind: "box", Finish: finish,
		Size: [3]float64{x, y, z}}
}

// boss is a casting's round boss, plug or bolt, along its own z.
func boss(finish string, radius, length float64) mechanismSolid {
	return mechanismSolid{Kind: "cylinder", Finish: finish,
		Radius: radius, Length: length}
}

// foot is the bottom of the skirt, under the crank.
func (of blockMeasure) foot() float64 { return -skirtDrop * of.wallX }

// outside is the block's right side from the pan rail to the cam cover.
func (of blockMeasure) outside() [][2]float64 {
	t, low := of.wall, of.foot()
	rail := of.railX + of.railW/2 + t/3
	return [][2]float64{{of.wallX + panFlange*t, low},
		{of.wallX + panFlange*t, low + 1.5*t},
		{of.wallX + t/2, low + 3*t}, {of.wallX + t/2, of.railY},
		{rail, of.railY + t}, {rail, of.deck},
		{of.headX, of.deck + headFoot}, {of.headX, of.coverY},
		{of.coverX + t/2, of.coverY}, {of.coverX + t/2, of.coverY + t}}
}

// inside is the right wall's inner face, from the top down.
func (of blockMeasure) inside() [][2]float64 {
	t := of.wall
	return [][2]float64{{of.headX - t, of.coverY + t},
		{of.headX - t, of.deck + headFoot},
		{of.railX - of.railW/2, of.deck},
		{of.railX - of.railW/2, of.railY + t},
		{of.wallX - t/2, of.railY}, {of.wallX - t/2, of.foot()}}
}

// mirrored is an outline on the other side, wound the other way.
func mirrored(outline [][2]float64) [][2]float64 {
	out := slices.Clone(outline)
	for i := range out {
		out[i][0] = -out[i][0]
	}
	slices.Reverse(out)
	return out
}

// walls casts each side from the pan rail to the cam cover in one.
func (cast *blockCast) walls() {
	of := cast.of
	right := append(of.outside(), of.inside()...)
	at := maths.V(0, 0, of.along)
	cast.add("right-side", at, maths.Vec{},
		plate("casting", right, of.length))
	cast.add("left-side", at, maths.Vec{},
		plate("casting", mirrored(right), of.length))
}

// ends covers the block's front with its timing cover and its back with
// the flange a gearbox bolts to.
func (cast *blockCast) ends() {
	of := cast.of
	thick := endWalls * of.wall
	side := of.outside()
	whole := append(slices.Clone(side), [2]float64{of.coverX, of.roofY})
	whole = append(whole, mirrored(whole)...)
	crank := mechanismHole{Radius: crankHole * of.wallX}
	front := of.along - of.length/2 - thick/2
	cast.add("timing-cover", maths.V(0, 0, front), maths.Vec{},
		plate("casting", whole, thick, crank))
	flange := slices.Clone(whole)
	for i := range flange {
		flange[i][0] *= bellFlange
	}
	back := of.along + of.length/2 + thick/2
	cast.add("bell-flange", maths.V(0, 0, back), maths.Vec{},
		plate("casting", flange, thick, crank))
	for i, at := range flange {
		if i%2 == 0 {
			cast.add(fmt.Sprintf("bell-bolt-%d", i),
				maths.V(at[0]*boltInset, at[1]*boltInset, back+thick/2),
				maths.Vec{}, boss("steel", of.wall*.7, thick))
		}
	}
}

// pitch is how far apart the cylinders stand.
func (of blockMeasure) pitch() float64 {
	return math.Abs(of.bearings[1] - of.bearings[0])
}

// sides gives both walls their ribs, core plugs, pan bolts, port faces
// and the gasket the head sits on.
func (cast *blockCast) sides() {
	of := cast.of
	for _, hand := range []float64{-1, 1} {
		name := map[float64]string{-1: "left", 1: "right"}[hand]
		cast.add(name+"-gasket", maths.V(hand*(of.headX-of.wall/2),
			of.deck+headFoot/2, of.along), maths.Vec{},
			slab("dark", of.wall*1.3, gasketHigh, of.length))
		cast.add(name+"-pan-rail", maths.V(hand*(of.wallX+2*of.wall),
			of.foot()+1.8*of.wall, of.along), maths.Vec{},
			slab("casting", 2*of.wall, of.wall, of.length))
		for i, along := range of.bearings {
			cast.rib(fmt.Sprintf("%s-%d", name, i+1), hand, along)
		}
		for i, along := range of.bearings[1:] {
			middle := (along + of.bearings[i]) / 2
			cast.between(fmt.Sprintf("%s-%d", name, i+1), hand, middle)
		}
	}
}

// rib is one bulkhead's rib on a side, with its pan bolt.
func (cast *blockCast) rib(name string, hand, along float64) {
	of := cast.of
	low, t := of.foot()+2*of.wall, of.wall
	along = min(max(along, of.along-of.length/2+t), of.along+of.length/2-t)
	cast.add("rib-"+name, maths.V(hand*(of.wallX+t), (low+of.railY)/2, along),
		maths.Vec{}, slab("casting", t*1.4, of.railY-low, t*1.6))
	cast.add("pan-bolt-"+name,
		maths.V(hand*(of.wallX+2.2*t), of.foot()+2.6*t, along),
		maths.V(90, 0, 0), boss("steel", t*.55, t*1.2))
}

// between is what a side carries abreast of a cylinder: a core plug in
// the water jacket and the face a port's manifold bolts to.
func (cast *blockCast) between(name string, hand, along float64) {
	of := cast.of
	wide, t := of.pitch(), of.wall
	cast.add("core-plug-"+name, maths.V(hand*(of.wallX+t/2),
		(of.foot()+of.railY)*.6, along), maths.V(0, 90, 0),
		boss("steel", wide*.17, t))
	high := of.deck + (of.coverY-of.deck)*.45
	cast.add("port-face-"+name, maths.V(hand*of.headX, high, along),
		maths.V(0, 90, 0), boss("casting", wide*.24, t*1.6))
}

// crown is the cam cover's rounded top, its filler and its bolts.
func (cast *blockCast) crown() {
	of := cast.of
	wide, rise := of.coverX*.86, of.coverX*crownRise
	arc := make([][2]float64, 0, crownPoints+1)
	for i := range crownPoints + 1 {
		sin, cos := math.Sincos(math.Pi * float64(i) / crownPoints)
		arc = append(arc, [2]float64{wide * cos, of.roofY + rise*sin})
	}
	cast.add("cam-crown", maths.V(0, 0, of.along), maths.Vec{},
		plate("paint", arc, of.length*.94))
	cast.add("oil-filler", maths.V(0, of.roofY+rise,
		of.along-of.length*.3), maths.V(90, 0, 0),
		boss("dark", of.coverX*.22, of.wall*2.4))
	for i, along := range of.bearings {
		for _, hand := range []float64{-1, 1} {
			cast.add(fmt.Sprintf("cover-bolt-%d-%d", i+1, int(hand)+2),
				maths.V(hand*of.coverX*.93, of.roofY, along*.96),
				maths.V(90, 0, 0), boss("steel", of.wall*.5, of.wall))
		}
	}
}

// caps holds the crank up under each main bearing.
func (cast *blockCast) caps() {
	of := cast.of
	for i, along := range of.bearings {
		cast.add(fmt.Sprintf("bearing-cap-%d", i+1),
			maths.V(0, -of.wallX*.33, along), maths.Vec{},
			slab("steel", of.wallX*1.3, of.wallX*.3, of.wall*2.4))
		for _, hand := range []float64{-1, 1} {
			cast.add(fmt.Sprintf("cap-bolt-%d-%d", i+1, int(hand)+2),
				maths.V(hand*of.wallX*.45, -of.wallX*.5, along),
				maths.V(90, 0, 0), boss("steel", of.wall*.6, of.wall*1.4))
		}
	}
}
