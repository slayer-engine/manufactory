package manufacture

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A strap is webbing that lies on a cushion, as a belt does on a chair nobody
// is in. It rests on the puffs, sinks a little toward the buttons between them,
// tilts with what is under it, and may turn down over the cushion's edge.

// vehicleStrap is one strap on a cushion.
type vehicleStrap struct {
	// Line is where its middle goes on the cushion's face, [across, up] from
	// the face's middle in metres, a smooth curve through the points.
	Line [][2]float64 `yaml:"line"`
	// Wide is the webbing's width, and Colour the light it gives back.
	Wide   float64    `yaml:"wide"`
	Colour [3]float64 `yaml:"colour"`
	// Over is how many straps it lies on top of.
	Over int `yaml:"over"`
	// Tuck is how far down past the edge each end goes, first and last.
	Tuck [2]float64 `yaml:"tuck"`
	// Sewn turns its last end back on itself, that far, and stitches it down.
	Sewn float64 `yaml:"sewn"`
}

// How webbing is made and lies, in metres; picked by eye from car belts.
const (
	strapThick  = .0014
	strapClear  = .0004 // between webbing and what it lies on
	strapStep   = .004  // from one ring to the next
	strapAcross = 5     // places it is held up at across its width
	strapBend   = .16   // the radius it bends to between two puffs
	strapFar    = .088  // how far along another puff still holds it up
	strapRound  = .0006 // taken off its upper edges
	strapTurn   = .010  // the radius it goes over an edge on
	strapPitch  = .0055 // from one stitch to the next, a stitch being most of it
	strapThread = .0007
	strapRib    = .0021 // from one rib of the weave to the next
	strapFold   = .020  // the least that can be sewn back
	strapMost   = 12    // on one cushion
)

// check refuses a strap that cannot lie on a cushion.
func (strap vehicleStrap) check(made cushion) error {
	long := pathLong(strap.Line)
	switch {
	case !made.cover.padded():
		return errors.New("a strap lies on a cushion that says how plush it is")
	case len(strap.Line) < 2 || len(strap.Line) > 24 || long < 4*strapStep:
		return errors.New("a strap's line is 2 to 24 points, and has a length")
	case !(strap.Wide >= .010 && strap.Wide <= .120):
		return errors.New("a strap is from 0.01 to 0.12 wide")
	case strap.Over < 0 || strap.Over > 4:
		return errors.New("a strap lies over at most four others")
	case !(min(strap.Tuck[0], strap.Tuck[1]) >= 0 &&
		max(strap.Tuck[0], strap.Tuck[1]) <= made.deep):
		return errors.New("a tuck is no deeper than the cushion")
	case strap.Sewn != 0 && !(strap.Sewn >= strapFold && strap.Sewn < long/2):
		return errors.New("what is sewn back is from 0.02 to half of the strap")
	}
	for _, at := range strap.Line {
		if !vehicleValues(at[:], 10) {
			return errors.New("a strap's points are in metres")
		}
	}
	return nil
}

// strapRing is one place along a strap: its middle, the way across it and the
// way out of it.
type strapRing struct{ at, side, out maths.Vec }

// evenSteps is a path cut into steps of nearly one length.
func evenSteps(path [][2]float64, step float64) [][2]float64 {
	count := max(2, int(pathLong(path)/step))
	even := [][2]float64{path[0]}
	each, gone := pathLong(path)/float64(count), 0.0
	for i := 1; i < len(path); i++ {
		from, to := path[i-1], path[i]
		long := math.Hypot(to[0]-from[0], to[1]-from[1])
		for len(even) < count && float64(len(even))*each <= gone+long {
			share := (float64(len(even))*each - gone) / long
			even = append(even, [2]float64{from[0] + share*(to[0]-from[0]),
				from[1] + share*(to[1]-from[1])})
		}
		gone += long
	}
	return append(even, path[len(path)-1])
}

// held is how high the cushion holds each place of a strap up, across it and
// along it, before the webbing's own stiffness.
func (strap vehicleStrap) held(made cushion, line [][2]float64) [][strapAcross]float64 {
	high := make([][strapAcross]float64, len(line))
	for i, at := range line {
		way := lineWay(line, i)
		for k := range strapAcross {
			off := strap.offset(k)
			high[i][k] = made.laid(at[0]-off*way[1], at[1]+off*way[0]).Z
		}
	}
	return high
}

// offset is how far to the side a place across the strap is.
func (strap vehicleStrap) offset(k int) float64 {
	return strap.Wide * (float64(k)/(strapAcross-1) - .5)
}

// lineWay is the way a line goes at a point, of length one.
func lineWay(line [][2]float64, i int) [2]float64 {
	from, to := line[max(i-1, 0)], line[min(i+1, len(line)-1)]
	long := math.Hypot(to[0]-from[0], to[1]-from[1])
	return [2]float64{(to[0] - from[0]) / long, (to[1] - from[1]) / long}
}

// rings are the strap along the face. At each place it stands on the highest
// thing near, less what it can bend down on the way from there, and tilts so
// that it touches on both sides.
func (strap vehicleStrap) rings(made cushion) []strapRing {
	line := evenSteps(curvedLine(strap.Line, false), strapStep)
	held := strap.held(made, line)
	near := int(strapFar / strapStep)
	rings := make([]strapRing, len(line))
	for i, at := range line {
		var high [strapAcross]float64
		for k := range high {
			high[k] = math.Inf(-1)
			for j := max(0, i-near); j <= min(len(line)-1, i+near); j++ {
				off := float64(i-j) * strapStep
				high[k] = max(high[k], held[j][k]-off*off/(2*strapBend))
			}
		}
		lean := (high[strapAcross-1] - high[0]) / strap.Wide
		middle := math.Inf(-1)
		for k := range high {
			middle = max(middle, high[k]-lean*strap.offset(k))
		}
		way := lineWay(line, i)
		rings[i] = strapRing{side: maths.V(-way[1], way[0], lean).Unit(),
			at: maths.V(at[0], at[1],
				middle+strapClear+float64(strap.Over)*(strapThick+strapClear))}
	}
	return strap.facing(strap.tucked(rings))
}

// facing gives each ring its way out, square to the strap.
func (strap vehicleStrap) facing(rings []strapRing) []strapRing {
	for i := range rings {
		way := rings[min(i+1, len(rings)-1)].at.Sub(rings[max(i-1, 0)].at)
		out := way.Cross(rings[i].side).Unit()
		rings[i].out = out
	}
	return rings
}

// tucked is the strap with its ends taken over the edge and down.
func (strap vehicleStrap) tucked(rings []strapRing) []strapRing {
	first, last := rings[0], rings[len(rings)-1]
	head := strap.over(first, first.at.Sub(rings[1].at), strap.Tuck[0])
	tail := strap.over(last, last.at.Sub(rings[len(rings)-2].at), strap.Tuck[1])
	all := make([]strapRing, 0, len(head)+len(rings)+len(tail))
	for i := range head {
		all = append(all, head[len(head)-1-i])
	}
	return append(append(all, rings...), tail...)
}

// over is the rings from an end round a quarter turn and straight down.
func (strap vehicleStrap) over(end strapRing, way maths.Vec, down float64) []strapRing {
	if down == 0 {
		return nil
	}
	const turns = 6
	way = maths.V(way.X, way.Y, 0).Unit()
	flat := strapRing{side: maths.V(end.side.X, end.side.Y, 0).Unit()}
	var rings []strapRing
	for k := 1; k <= turns; k++ {
		sine, cosine := math.Sincos(math.Pi / 2 * float64(k) / turns)
		flat.at = end.at.Add(way.Scale(strapTurn * sine)).
			Add(maths.V(0, 0, -strapTurn*(1-cosine)))
		rings = append(rings, flat)
	}
	flat.at = flat.at.Add(maths.V(0, 0, -down))
	return append(rings, flat)
}

// webbed is a strap's skin over some of its rings, lifted off them.
func (strap vehicleStrap) webbed(rings []strapRing, lift float64) shell {
	half := strap.Wide / 2
	outline := [6][2]float64{{-half, 0}, {half, 0}, {half, strapThick - strapRound},
		{half - strapRound, strapThick}, {strapRound - half, strapThick},
		{-half, strapThick - strapRound}}
	ring := func(one strapRing) (at [6]maths.Vec) {
		for k, p := range outline {
			at[k] = one.at.Add(one.side.Scale(p[0])).Add(one.out.Scale(p[1] + lift))
		}
		return at
	}
	var made shell
	for i := 1; i < len(rings); i++ {
		p, q := ring(rings[i-1]), ring(rings[i])
		under, over := rings[i-1].out, rings[i].out
		for k := range p {
			next := (k + 1) % len(p)
			var n [4]maths.Vec
			switch k {
			case 0:
				n = [4]maths.Vec{under.Scale(-1), under.Scale(-1), over.Scale(-1), over.Scale(-1)}
			case 3:
				n = [4]maths.Vec{under, under, over, over}
			}
			made.quad([4]maths.Vec{p[k], p[next], q[next], q[k]}, n)
		}
	}
	first, last := ring(rings[0]), ring(rings[len(rings)-1])
	for k := 1; k < len(first)-1; k++ {
		made.flat(first[0], first[k+1], first[k], first[0])
		made.flat(last[0], last[k], last[k+1], last[0])
	}
	return made
}

// stitches are the threads that hold a sewn end down: a box of them.
func (strap vehicleStrap) stitches(rings []strapRing, lift float64) shell {
	var made shell
	inset := strap.Wide/2 - .004
	dash := func(at strapRing, along maths.Vec, off float64) {
		middle := at.at.Add(at.side.Scale(off)).Add(at.out.Scale(lift))
		across := along.Cross(at.out).Unit()
		made.dash(middle, along.Scale(strapPitch*.36), across.Scale(strapThread), at.out.Scale(strapThread))
	}
	for i := 1; i < len(rings)-1; i++ {
		along := rings[i+1].at.Sub(rings[i-1].at).Unit()
		dash(rings[i], along, inset)
		dash(rings[i], along, -inset)
	}
	for _, end := range []strapRing{rings[1], rings[len(rings)-2]} {
		for off := -inset + strapPitch; off < inset; off += strapPitch {
			dash(end, end.side, off)
		}
	}
	return made
}

// dash is one stitch: a low roof over its length.
func (made *shell) dash(at, along, across, up maths.Vec) {
	p := [4]maths.Vec{at.Sub(along).Sub(across), at.Add(along).Sub(across),
		at.Add(along).Add(across), at.Sub(along).Add(across)}
	top := [2]maths.Vec{at.Sub(along.Scale(.7)).Add(up), at.Add(along.Scale(.7)).Add(up)}
	made.flat(p[3], p[2], p[1], p[0])
	made.flat(p[0], p[1], top[1], top[0])
	made.flat(p[2], p[3], top[0], top[1])
	made.flat(p[1], p[2], top[1], p[1])
	made.flat(p[3], p[0], top[0], p[3])
}

// strapped adds every strap, each its webbing and then its thread.
func (made cushion) strapped(b *showcaseBuild) {
	for _, strap := range made.cover.Straps {
		rings := strap.rings(made)
		web := strap.webbed(rings, 0)
		thread := shell{}
		if strap.Sewn > 0 {
			count := min(len(rings), int(strap.Sewn/strapStep)+1)
			fold := rings[len(rings)-count:]
			over := strap.webbed(fold, strapThick+strapClear)
			web.skin = append(web.skin, over.skin...)
			web.normals = append(web.normals, over.normals...)
			thread = strap.stitches(fold, 2*strapThick+strapClear)
		}
		b.add(web.form(), maths.Local(), showcaseAlcantara)
		if len(thread.skin) > 0 {
			b.add(thread.form(), maths.Local(), showcaseThread)
		}
	}
}

// webbing is a strap's look: ribs along it, and the shade of long use.
type webbing struct {
	base maths.Light
	seed uint64
}

// At is the webbing at a place in the cushion's own space.
func (web webbing) At(point maths.Vec) maths.Light {
	rib := math.Sin(2*math.Pi*point.X/strapRib) * math.Sin(2*math.Pi*point.Y/strapRib)
	worn := noise.Fractal(web.seed+31, point.X/.05, point.Y/.05, point.Z/.05, 2)
	return web.base.Scale(1 + .16*rib + .22*worn)
}

// webbed gives the straps' pieces their colours. The straps were drawn before
// the last many pieces.
func (made cushion) webbed(pieces []thing.Thing, many int) {
	at := len(pieces) - many
	for i := len(made.cover.Straps) - 1; i >= 0; i-- {
		strap := made.cover.Straps[i]
		at--
		if strap.Sewn > 0 {
			at--
		}
		cut := *pieces[at].Material
		look := threadLook{colour: &strap.Colour}
		cut = *look.dyed(&cut)
		cut.Texture = webbing{base: cut.Colour, seed: made.seed + uint64(i)}
		pieces[at].Material = &cut
	}
}
