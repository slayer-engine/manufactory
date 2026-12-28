package larder

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Sacks, and what is dry and fine enough to be a heap and not pieces.

// The hem of a sack, sewn shut at both ends, in metres.
const (
	sackHem  = .0045 // half as thick as the hem is
	sackSewn = .945  // where along the sack its stitches are
)

// lying is a full sack on its side, a hem at each end of x.
type lying struct {
	half maths.Vec // half as wide, high and deep as it is
	seed uint64
}

// fat is how full it is at a place along it, from nought at a hem to one.
func (sack lying) fat(along float64) float64 {
	const blunt, round = 3.4, .55
	left := 1 - math.Pow(min(math.Abs(along)/sackSewn, 1), blunt)
	return math.Pow(left, round)
}

// middle is how high its middle is at a place along it.
func (sack lying) middle(along float64) float64 {
	const lifted = .45
	thick := sackHem + (sack.half.Y-sackHem)*sack.fat(along)
	return thick + lifted*(sack.half.Y-thick)
}

// at is a place on it: how far round, and how far along from minus one.
func (sack lying) at(round, along float64) maths.Vec {
	const across, up = .80, .72 // how square it is: it is stacked, and sags
	const ears, near, waist = .07, .05, .05
	sine, cosine := math.Sincos(fullTurn * round)
	fat, end := sack.fat(along), 1-math.Abs(along)
	lump := noise.Fractal(sack.seed, 2.4*along, sine, cosine, 3)
	fold := noise.Fractal(sack.seed+1, 1.5*along, 9*cosine,
		math.Copysign(3, sine), 2)
	thick := (sack.half.Y - sackHem) * fat *
		(1 + .16*lump + .30*fold*math.Exp(-end/.16))
	deep := sack.half.Z * (1 - ears - waist*(1-fat) + .10*lump*fat +
		ears*math.Exp(-end*end/(near*near)))
	at := maths.V(sack.half.X*along, sack.middle(along)+
		(sackHem+thick)*squarer(sine, up), deep*squarer(cosine, across))
	at.Y = min(max(at.Y, 0), 2*sack.half.Y)
	at.Z = min(max(at.Z, -sack.half.Z), sack.half.Z)
	return at
}

// sack is one lying down, sewn at both ends, with what is in it on its side
// and its top.
func (ware Ware) sack(on *bench, form wareForm) {
	const rows, round = 84, 72
	size := maths.V(form.Size[0], form.high()/2, form.Size[1])
	is := lying{size, on.seed}
	skin := &Skin{}
	skin.Wrap(rows, round, false, 0, func(u, v float64) maths.Vec {
		// more rows toward the hems, where it narrows
		along := -math.Cos(math.Pi *
			min(max((v*rows-1)/(rows-2), 0), 1))
		if v == 0 || v == 1 {
			return maths.V(size.X*along, is.middle(along), 0)
		}
		return is.at(u, along)
	})
	skin.Paint = slices.Clone(skin.Corners)
	cloth := sacking(on.seed)
	wide := 1.5 * size.X
	on.stencil(cloth, ware.Side, onFront(size.Y, size.Z, wide,
		1.1*size.Y, .5*size.Z))
	on.stencil(cloth, ware.Top, fromOver(2*size.Y, wide, 1.3*size.Z,
		.7*size.Y))
	on.put(skin, Edged, cloth)
	on.sewn(is)
}

// sewn is the string along both hems, over and under.
func (on *bench) sewn(is lying) {
	const stitches, string, in = 26, .0013, .92
	skin := &Skin{}
	for _, end := range []float64{-1, 1} {
		var line []maths.Vec
		along := end * (1 + sackSewn) / 2
		for i := range stitches + 1 {
			line = append(line, maths.V(is.half.X*along,
				is.middle(along)+sackHem*float64(1-2*(i%2)),
				in*is.half.Z*(2*float64(i)/stitches-1)))
		}
		skin.Cord(line, string, 6, end, nil)
	}
	on.put(skin, Edged, twined("sack string", paleTwine))
}

// openSackLine is a standing sack with its mouth rolled down: [in, up] as
// shares of ten centimetres in and of its height up. Picked.
var openSackLine = [][2]float64{{.40, 0}, {.12, .004}, {.02, .05},
	{-.03, .20}, {0, .50}, {.05, .74}, {.10, .85}, {.09, .87}, {-.08, .85},
	{-.17, .89}, {-.15, .955}, {-.02, 1}, {.12, .985}, {.19, .94},
	{.21, .86}, {.22, .74}}

// openSack stands with its mouth rolled down and a heap in it.
func (ware Ware) openSack(on *bench, form wareForm) {
	const inch, full, rim, rolled = .1, .87, .008, .030
	high, plan := form.high(), form.plan()
	plan.Wide, plan.Deep = plan.Wide-rolled, plan.Deep-rolled
	line := make([][2]float64, len(openSackLine))
	for i, p := range openSackLine {
		line[i] = [2]float64{inch * p[0], high * p[1]}
	}
	line = eased(line)
	skin, stations := &Skin{}, plan.stations()
	across := len(stations) - 1
	skin.Sheet(len(line)-1, across, func(u, v float64) maths.Vec {
		here := stations[int(math.Round(u*float64(across)))]
		p := line[int(math.Round(v*float64(len(line)-1)))]
		spot := plan.at(here, p[0]+on.pleat(here, p[1]/high))
		return maths.V(spot[0], p[1], spot[1])
	}, func(float64, float64) maths.Vec { return maths.Vec{} })
	skin.Paint = slices.Clone(skin.Corners)
	cloth := sacking(on.seed)
	on.stencil(cloth, ware.Side, onFront(.42*high, plan.Deep, 1.3*plan.Wide,
		.34*high, .4*plan.Deep))
	on.put(skin, Edged, cloth)
	plan.Wide, plan.Deep = plan.Wide-rim, plan.Deep-rim
	on.filled(ware.Holds, plan, .01, full*high)
}

// pleat is how far a standing sack's side goes in at a station and a height:
// slow folds low down, and the pleats its mouth is rolled in.
func (on *bench) pleat(here station, up float64) float64 {
	const slack, tucked = .030, .016
	x, z := here.out[0], here.out[1]
	return slack*noise.Fractal(on.seed, 2.2*x, 3*up, 2.2*z, 3) +
		tucked*up*up*noise.Fractal(on.seed+1, 7*x, 1.2*up, 7*z, 2)
}

// Heap is what is dry and too small to be made piece by piece: flour, rice,
// coffee. It is one skin with a bump for each grain it can show.
type Heap struct {
	// Grain is how big one is, across and thick, in metres. Under a fifth of
	// a millimetre it is flour.
	Grain [2]float64 `yaml:"grain"`
	// Mound is how far its middle stands over its edge.
	Mound  float64     `yaml:"mound"`
	Colour [3]float64  `yaml:"colour"`
	Second *[3]float64 `yaml:"second"`
}

// flourGrain is a grain too small to be told from the next, in metres.
const flourGrain = .0002

// grain is the grain at a place on the heap. They lie every way, so the place
// is stirred first.
func (heap Heap) grain(x, z float64, seed uint64) noise.Nearest {
	size := max(heap.Grain[0], flourGrain)
	const stir = .45
	turned := stir * noise.Fractal(seed+7, x/(4*size), 0, z/(4*size), 2)
	return noise.Cellular(seed, x/size+turned, 0, z/size-turned)
}

// high is how far a place stands over the heap's edge.
func (heap Heap) high(x, z, share float64, seed uint64) float64 {
	const dug, broad, dome = .30, 7, .60
	up := heap.Mound * (1 - share*share) *
		(1 + dug*noise.Fractal(seed+3, x*broad, 0, z*broad, 3))
	if heap.Grain[0] <= flourGrain {
		return up
	}
	near := min(heap.grain(x, z, seed).First/dome, 1)
	return up + heap.Grain[1]*math.Sqrt(1-near*near)
}

// skin is the heap's top inside a plan, its edge at a level.
func (heap Heap) skin(plan Plan, level float64, seed uint64) *Skin {
	const finest, each, coarsest = 240, 4.5, .004
	span := 2 * max(plan.Wide, plan.Deep)
	step := max(min(heap.Grain[0]/each, coarsest), span/finest)
	if heap.Grain[0] <= flourGrain {
		step = coarsest
	}
	across, rows := int(2*plan.Wide/step), int(2*plan.Deep/step)
	skin, past := &Skin{}, make([]bool, 0, (rows+1)*(across+1))
	skin.Sheet(rows, across, func(u, v float64) maths.Vec {
		at := maths.V(plan.Wide*(2*u-1), level, plan.Deep*(1-2*v))
		room, out := plan.room(at)
		past = append(past, room < 0)
		at = at.Add(out.Scale(min(room, 0)))
		share := math.Hypot(at.X/plan.Wide, at.Z/plan.Deep)
		at.Y += heap.high(at.X, at.Z, min(share, 1), seed)
		return at
	}, func(float64, float64) maths.Vec { return maths.Vec{} })
	skin.Paint = slices.Clone(skin.Corners)
	skin.Faces = slices.DeleteFunc(skin.Faces, func(face [3]int) bool {
		return past[face[0]] && past[face[1]] && past[face[2]]
	})
	return skin
}

// heaped is the colour of a heap, grain by grain.
type heaped struct {
	heap Heap
	seed uint64
}

// At is the colour at a place on it.
func (paint heaped) At(p maths.Vec) maths.Light { return paint.Within(p, 0) }

// Within is the colour under a pixel so many metres wide.
func (paint heaped) Within(p maths.Vec, footprint float64) maths.Light {
	const dark, gap, tone = .55, .16, .12
	colour, second := light(paint.heap.Colour), light(paint.heap.Colour)
	if paint.heap.Second != nil {
		second = light(*paint.heap.Second)
	}
	const half = .5
	if size := paint.heap.Grain[0]; size > flourGrain && footprint < size {
		found := paint.heap.grain(p.X, p.Z, paint.seed)
		return mixed(colour, second, found.Identity).Scale(dark +
			(1-dark)*maths.Smooth(0, gap, found.Border))
	}
	return clamped(mixed(colour, second, half).Scale(1 + tone*
		noise.Fractal(paint.seed, p.X*20, p.Y*20, p.Z*20, 3)))
}

// texture.Footprinted is what a heap and a stencilled cloth both are.
var _, _ texture.Footprinted = heaped{}, stencilled{}

// heap puts a heap in a plan, its edge at a level.
func (on *bench) heap(name string, heap Heap, plan Plan, level float64) {
	on.put(heap.skin(plan, level, on.seed), Round, &thing.Material{
		Name: name, Colour: light(heap.Colour), Gloss: .12, Index: 1.4,
		Texture: heaped{heap, on.seed}})
}

// filled puts what a dry thing holds in it: a heap, or pieces up to a level
// and piled over it.
func (on *bench) filled(name string, plan Plan, floor, level float64) {
	const over = .07 // a crate is filled past its rim
	if on.inside.Heap != nil {
		on.heap(name, *on.inside.Heap, plan, level)
		return
	}
	on.pieces(name, FlatCell(floor, level+over, plan))
}

// pieces puts the pieces of what is held in a room.
func (on *bench) pieces(name string, cell Cell) {
	made, err := Fill(name, on.inside.Bits, cell, on.seed)
	if err != nil {
		on.faults = append(on.faults, err)
		return
	}
	on.made = append(on.made, made...)
}
