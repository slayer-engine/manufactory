package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Bent ply is a chair's shell: thin veneers glued in a press, so the sheet
// curves and its edge shows every layer. A pad may lie in it, which follows the
// same curve and is drawn in where it is buttoned and creased.
//
// The shell stands in its own x and y, y up it, and is hollow toward plus z. Its
// place is the middle of the face the pad lies on.

type vehiclePly struct {
	// Curl is how far the two sides come forward, and Foot and Head how far the
	// bottom and the top do, in metres. Below nought they roll away.
	Curl float64 `yaml:"curl"`
	Foot float64 `yaml:"foot"`
	Head float64 `yaml:"head"`
	// Layers is how many veneers there are; Face is the colour of the two that
	// show and Core of the pale ones between, as linear light. Grain is the
	// face's darker figure.
	Layers int        `yaml:"layers"`
	Face   [3]float64 `yaml:"face"`
	Core   [3]float64 `yaml:"core"`
	// Upright runs the grain up the shell, in stripes and arches. Left out it
	// runs across, and a shell that is deeply curled both ways then shows its
	// rings as a target does.
	Upright bool    `yaml:"upright,omitempty"`
	Pad     *plyPad `yaml:"pad,omitempty"`
}

type plyPad struct {
	// Thick is how far the pad stands off the shell at its fullest.
	Thick  float64    `yaml:"thick"`
	Colour [3]float64 `yaml:"colour"`
	// Buttons are where it is drawn in, from its middle, and Creases how far up
	// it each seam across it is.
	Buttons [][2]float64 `yaml:"buttons"`
	Creases []float64    `yaml:"creases"`
}

const (
	plySquare  = 4.6 // the superellipse of the outline
	plyBend    = 2.6 // how late toward the side the curl comes
	plyRound   = 176 // places round the outline
	plyRings   = 26
	padRings   = 78
	padInset   = .965 // the pad's outline, of the shell's
	padPlump   = 2.7  // how square the pad's side is
	padPull    = .60  // how deep a button is drawn, of the pad
	padReach   = .058
	padSeam    = .24 // how deep a crease is, of the pad
	padNarrow  = .017
	padWelt    = .0048
	padWrinkle = .0016
	padButton  = .0125
	// The hide's grain, fine enough to fade out across a room. A coarser one
	// keeps its finest creases when they are under a pixel, and they beat in ribs.
	padGrain = .0014
)

// checkPly refuses ply that cannot be bent, and says the room it takes.
func (spec vehiclePartSpec) checkPly() (maths.Box, error) {
	p, w, h, thick := spec.Ply, spec.Size[0], spec.Size[1], spec.Size[2]
	if p == nil || !vehicleDims(w, h, thick) || thick > .2*min(w, h) {
		return maths.Box{}, fmt.Errorf("bent ply requires its ply and size [width, height, thickness]")
	}
	if p.Layers < 3 || p.Layers > 21 || p.Layers%2 == 0 {
		return maths.Box{}, fmt.Errorf("bent ply of %d layers: want an odd number from 3 to 21, so it does not warp", p.Layers)
	}
	most := max(math.Abs(p.Curl), math.Abs(p.Foot), math.Abs(p.Head))
	if !(most <= .4*min(w, h)) {
		return maths.Box{}, fmt.Errorf("bent ply curls %g m, and would crack past %g", most, .4*min(w, h))
	}
	deep := thick
	if p.Pad != nil {
		if !vehicleDims(p.Pad.Thick) || p.Pad.Thick > .5*min(w, h) {
			return maths.Box{}, fmt.Errorf("bent ply's pad is %g m thick", p.Pad.Thick)
		}
		for _, at := range p.Pad.Buttons {
			if math.Abs(at[0]) > .45*w || math.Abs(at[1]) > .45*h {
				return maths.Box{}, fmt.Errorf("the button at %g, %g is off the pad", at[0], at[1])
			}
		}
		deep += p.Pad.Thick * 1.1
	}
	reach := maths.V(w/2+deep, h/2+deep, 2*most+deep+.02)
	return maths.NewBox(reach.Scale(-1), reach), nil
}

// place is where the shell's hollow face is, over x and y from its middle, and
// so far off it.
func (p vehiclePly) place(x, y, w, h, off float64) maths.Vec {
	lies := func(x, y float64) float64 {
		z := p.Curl * math.Pow(math.Abs(2*x/w), plyBend)
		if y < 0 {
			return z + p.Foot*math.Pow(-2*y/h, plyBend)
		}
		return z + p.Head*math.Pow(2*y/h, plyBend)
	}
	const step = 1e-4
	z := lies(x, y)
	out := maths.V(-(lies(x+step, y)-lies(x-step, y))/(2*step), -(lies(x, y+step)-lies(x, y-step))/(2*step), 1).Unit()
	return maths.V(x, y, z).Add(out.Scale(off))
}

// outline is the shell's edge at a turn round it, as shares of its half size.
func plyOutline(k int) (x, y float64) {
	s, c := math.Sincos(2 * math.Pi * float64(k) / plyRound)
	r := math.Pow(math.Pow(math.Abs(c), plySquare)+math.Pow(math.Abs(s), plySquare), -1/plySquare)
	return r * c, r * s
}

// swells is how far the pad stands off the shell at a share of the way out from
// its middle, before it is buttoned.
func (pad plyPad) swells(out float64) float64 {
	return pad.Thick * math.Pow(max(1-math.Pow(out, 7), 0), 1/padPlump)
}

// drawn is how much of the pad's height is left where buttons and seams pull.
func (pad plyPad) drawn(x, y float64) float64 {
	left := 1.0
	for _, at := range pad.Buttons {
		gone := math.Hypot(x-at[0], y-at[1]) / padReach
		left *= 1 - padPull*math.Exp(-gone*1.6)
	}
	for _, at := range pad.Creases {
		gone := (y - at) / padNarrow
		left *= 1 - padSeam/(1+gone*gone)
	}
	return left
}

// disc is a skin over the outline: rings from the middle out, each at the place
// it is told.
func disc(rings int, flip bool, at func(ring float64, k int) maths.Vec) (*mesh.Mesh, error) {
	var pile glassPile
	face := func(a, b, c int) {
		if flip {
			b, c = c, b
		}
		pile.faces = append(pile.faces, [3]int{a, b, c})
	}
	pile.corners = append(pile.corners, at(0, 0))
	for j := 1; j <= rings; j++ {
		for k := range plyRound {
			pile.corners = append(pile.corners, at(float64(j)/float64(rings), k))
			next := (k + 1) % plyRound
			a, b := 1+(j-1)*plyRound+k, 1+(j-1)*plyRound+next
			if j == 1 {
				face(0, a, b)
				continue
			}
			c, d := a-plyRound, b-plyRound
			face(c, a, b)
			face(c, b, d)
		}
	}
	return mesh.New(pile.corners, pile.faces, nil, true)
}

// hoop is a skin round the outline between edges, each a line of places.
func hoop(edges ...func(k int) maths.Vec) (*mesh.Mesh, error) {
	var pile glassPile
	for j, edge := range edges {
		for k := range plyRound {
			pile.corners = append(pile.corners, edge(k))
			if j == 0 {
				continue
			}
			next := (k + 1) % plyRound
			a, b := (j-1)*plyRound+k, (j-1)*plyRound+next
			pile.faces = append(pile.faces, [3]int{a, b, a + plyRound}, [3]int{b, b + plyRound, a + plyRound})
		}
	}
	return mesh.New(pile.corners, pile.faces, nil, true)
}

// ply builds a bent shell, its edge and what is upholstered on it.
func (spec vehiclePartSpec) ply(b *showcaseBuild) error {
	p, w, h, thick := *spec.Ply, spec.Size[0], spec.Size[1], spec.Size[2]
	put := func(shape *mesh.Mesh, err error, of thing.Material) {
		if err != nil {
			b.trouble = fmt.Errorf("bent ply's %s: %w", of.Name, err)
			return
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: shape,
			Motion: thing.Still(maths.Local()), Material: &of})
	}
	at := func(share float64, k int, off float64) maths.Vec {
		x, y := plyOutline(k)
		return p.place(share*x*w/2, share*y*h/2, w, h, off)
	}
	face := maths.RGB(p.Face[0], p.Face[1], p.Face[2])
	along, across := maths.V(1, 0, 0), maths.V(0, 1, 0)
	if p.Upright {
		along, across = across, along
	}
	veneer := thing.Material{Name: fmt.Sprintf("rosewood veneer, %v, %d", p.Face, spec.Seed), Colour: face,
		Gloss: .7, Index: 1.5, Satin: .30,
		Texture: weathering.Timber{Base: face, Along: along, Across: across, Seed: spec.Seed}}
	front, err := disc(plyRings, false, func(ring float64, k int) maths.Vec { return at(ring, k, 0) })
	put(front, err, veneer)
	back, err := disc(plyRings, true, func(ring float64, k int) maths.Vec { return at(ring, k, -thick) })
	put(back, err, veneer)
	for layer := range p.Layers {
		colour := face
		if layer%2 == 1 {
			colour = maths.RGB(p.Core[0], p.Core[1], p.Core[2])
		}
		from, to := -thick*float64(layer)/float64(p.Layers), -thick*float64(layer+1)/float64(p.Layers)
		rim, err := hoop(func(k int) maths.Vec { return at(1, k, to) }, func(k int) maths.Vec { return at(1, k, from) })
		put(rim, err, thing.Material{Name: fmt.Sprintf("ply edge, %.4f %.4f %.4f", colour.R, colour.G, colour.B),
			Colour: colour, Gloss: .5, Index: 1.5, Satin: .35})
	}
	if p.Pad != nil {
		p.padded(spec, put)
	}
	return b.trouble
}

// padded lays the pad in the shell: its cover, the welt round it and its buttons.
func (p vehiclePly) padded(spec vehiclePartSpec, put func(*mesh.Mesh, error, thing.Material)) {
	pad, w, h := *p.Pad, spec.Size[0], spec.Size[1]
	hide := thing.Material{Name: fmt.Sprintf("lounge leather, %v", pad.Colour),
		Colour: maths.RGB(pad.Colour[0], pad.Colour[1], pad.Colour[2]), Gloss: .75, Index: 1.45, Satin: .42,
		Crinkle: &thing.Crinkle{Size: padGrain, Slope: .12, Seed: 8}}
	// off is how high the cover is: full, pulled down at each button, and
	// gathered a little in lines that run to it
	off := func(out, x, y float64) float64 {
		high := pad.swells(out) * pad.drawn(x, y)
		for i, at := range pad.Buttons {
			gone := math.Hypot(x-at[0], y-at[1])
			turn := math.Atan2(y-at[1], x-at[0])
			high += padWrinkle * math.Exp(-math.Pow((gone-.034)/.026, 2)) *
				math.Sin(9*turn+6.3*noise.Hash2(spec.Seed, int64(i), 5))
		}
		soft := noise.Hash2(spec.Seed, 9, 9) * 6.3
		return high * (1 + .035*math.Sin(11*x/w+soft)*math.Sin(9*y/h+soft*1.7))
	}
	cover, err := disc(padRings, false, func(ring float64, k int) maths.Vec {
		out := 1 - math.Pow(1-ring, 1.7) // closer together where the side turns down
		x, y := plyOutline(k)
		x, y = out*padInset*x*w/2, out*padInset*y*h/2
		return p.place(x, y, w, h, max(off(out, x, y), 0)+4e-4)
	})
	put(cover, err, hide)
	const about = 8
	var edges []func(int) maths.Vec
	for i := range about + 1 {
		s, c := math.Sincos(2 * math.Pi * float64(i%about) / about) // the last is the first
		edges = append(edges, func(k int) maths.Vec {
			const out = .992
			x, y := plyOutline(k)
			reach := padInset * (out + 2*padWelt*c/min(w, h))
			return p.place(reach*x*w/2, reach*y*h/2, w, h, pad.swells(out)+padWelt*s)
		})
	}
	welt, err := hoop(edges...)
	put(welt, err, hide)
	for _, at := range pad.Buttons {
		share := max(math.Abs(2*at[0]/w), math.Abs(2*at[1]/h)) / padInset
		high := pad.swells(share) * pad.drawn(at[0], at[1])
		knob, err := disc(8, false, func(ring float64, k int) maths.Vec {
			s, c := math.Sincos(2 * math.Pi * float64(k) / plyRound)
			return p.place(at[0]+padButton*ring*c, at[1]+padButton*ring*s, w, h,
				high+.001+.006*math.Sqrt(max(1-ring*ring, 0)))
		})
		put(knob, err, hide)
	}
}
