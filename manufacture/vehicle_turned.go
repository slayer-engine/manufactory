package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	turnedSides  = 144
	turnedCrease = 32.0 // degrees: a sharper corner than this stays sharp
	studSquash   = .55
)

// checkTurned refuses an outline that cannot be turned.
func (spec vehiclePartSpec) checkTurned() (maths.Box, error) {
	if len(spec.Outline) < 3 || len(spec.Outline) > 128 {
		return maths.Box{}, fmt.Errorf("a turned part needs an outline of 3 to 128 [radius, y]")
	}
	wide, low, high := 0.0, math.Inf(1), math.Inf(-1)
	for i, p := range spec.Outline {
		next := spec.Outline[(i+1)%len(spec.Outline)]
		if !vehicleValues(p[:], 10000) || p[0] < 0 {
			return maths.Box{}, fmt.Errorf("outline place %d is [radius, y], and no radius is under nought", i+1)
		}
		if math.Hypot(p[0]-next[0], p[1]-next[1]) < 1e-7 {
			return maths.Box{}, fmt.Errorf("outline place %d is the next one again", i+1)
		}
		wide, low, high = max(wide, p[0]), min(low, p[1]), max(high, p[1])
	}
	if wide == 0 || low == high {
		return maths.Box{}, fmt.Errorf("a turned part has a width and a height")
	}
	if err := spec.checkArc(); err != nil {
		return maths.Box{}, err
	}
	return maths.NewBox(maths.V(-wide, low, -wide), maths.V(wide, high, wide)), nil
}

// checkArc refuses an arc that is not part of a turn, or an outline that is no
// shape to close its ends with.
func (spec vehiclePartSpec) checkArc() error {
	if spec.Arc == nil {
		return nil
	}
	from, to := spec.Arc[0], spec.Arc[1]
	if !vehicleValues(spec.Arc[:], 360) || to-from < 1 || to-from > 359 {
		return fmt.Errorf("arc is [from, to] in degrees, the first the less, " +
			"and from 1 to 359 of them between")
	}
	if _, err := geometry.Pierced(spec.Outline, nil); err != nil {
		return fmt.Errorf("the ends of an arc: %w", err)
	}
	return nil
}

// turnedArc is where a turned part starts and stops round its axis, in radians,
// and how many steps it goes in.
func (spec vehiclePartSpec) turnedArc() (from, to float64, steps int) {
	if spec.Arc == nil {
		return 0, 2 * math.Pi, turnedSides
	}
	share := (spec.Arc[1] - spec.Arc[0]) / 360
	return spec.Arc[0] * maths.Degree, spec.Arc[1] * maths.Degree,
		max(2, int(math.Ceil(turnedSides*share)))
}

// arcEnds closes the two ends of an arc with the outline itself. hand is over
// nought for an outline that runs anticlockwise, and at gives each end's own
// cosine and sine, the very ones its last quads have.
func (made *shell) arcEnds(outline [][2]float64, hand float64,
	at func(end int) (cos, sin float64)) {
	pieces, err := geometry.Pierced(outline, nil)
	if err != nil {
		return // checkArc has said so
	}
	for end := range 2 {
		cos, sin := at(end)
		for _, one := range pieces {
			var p [3]maths.Vec
			for i, at := range one {
				p[i] = maths.V(at[0]*cos, at[1], at[0]*sin)
			}
			if (end == 0) == (hand > 0) {
				p[1], p[2] = p[2], p[1]
			}
			made.flat(p[0], p[1], p[2], p[0])
		}
	}
}

// turned is an outline carried once round y, as on a lathe, or as far round as
// its arc says. The outline is closed: it goes up the outside and back down the
// inside of a hollow thing.
func (spec vehiclePartSpec) turned() bentSkin {
	line := spec.Outline
	n := len(line)
	area := 0.0
	for i, p := range line {
		q := line[(i+1)%n]
		area += p[0]*q[1] - q[0]*p[1]
	}
	hand := math.Copysign(1, area)
	face := func(i int) (x, y float64) {
		p, q := line[(i+n)%n], line[(i+n+1)%n]
		long := math.Hypot(q[0]-p[0], q[1]-p[1])
		return hand * (q[1] - p[1]) / long, -hand * (q[0] - p[0]) / long
	}
	// the way out at an end of an edge: shared with its neighbour if smooth
	out := func(edge, beside int) (x, y float64) {
		ax, ay := face(edge)
		bx, by := face(beside)
		if ax*bx+ay*by < math.Cos(turnedCrease*maths.Degree) {
			return ax, ay
		}
		long := math.Hypot(ax+bx, ay+by)
		return (ax + bx) / long, (ay + by) / long
	}
	from, to, steps := spec.turnedArc()
	angle := func(k int) (cos, sin float64) {
		at := from + (to-from)*float64(k)/float64(steps)
		return math.Cos(at), math.Sin(at)
	}
	var skin shell
	for i, p := range line {
		q := line[(i+1)%n]
		px, py := out(i, i-1)
		qx, qy := out(i, i+1)
		for k := range steps {
			c0, s0 := angle(k)
			c1, s1 := angle(k + 1)
			skin.quad([4]maths.Vec{maths.V(p[0]*c0, p[1], p[0]*s0), maths.V(q[0]*c0, q[1], q[0]*s0),
				maths.V(q[0]*c1, q[1], q[0]*s1), maths.V(p[0]*c1, p[1], p[0]*s1)},
				[4]maths.Vec{maths.V(px*c0, py, px*s0), maths.V(qx*c0, qy, qx*s0),
					maths.V(qx*c1, qy, qx*s1), maths.V(px*c1, py, px*s1)})
		}
	}
	if spec.Arc != nil {
		skin.arcEnds(line, hand, func(end int) (cos, sin float64) {
			return angle(end * steps)
		})
	}
	return skin.form()
}

// vehicleAround repeats a part round an axis through a place.
type vehicleAround struct {
	Count  int        `yaml:"count"`
	Axis   string     `yaml:"axis"`
	Centre [3]float64 `yaml:"centre"`
	// FromDeg and ToDeg are the arc it is spread over, both ends used. Left
	// out, it goes all the way round.
	FromDeg float64 `yaml:"from-deg"`
	ToDeg   float64 `yaml:"to-deg"`
}

// turns are the frames of a part repeated round, the first where it is written.
func (round *vehicleAround) turns() ([]maths.Subspace, error) {
	if round == nil {
		return []maths.Subspace{maths.Local()}, nil
	}
	axis, known := map[string]maths.Vec{"x": maths.XAxis, "y": maths.YAxis, "z": maths.ZAxis}[round.Axis]
	arc := [2]float64{round.FromDeg, round.ToDeg}
	if !known || round.Count < 2 || round.Count > 360 || !vehicleValues(arc[:], 360) ||
		!vehicleValues(round.Centre[:], 10000) {
		return nil, fmt.Errorf("around requires a count from 2 to 360 and an axis, x, y or z")
	}
	step := 360 / float64(round.Count)
	if round.FromDeg != round.ToDeg {
		step = (round.ToDeg - round.FromDeg) / float64(round.Count-1)
	}
	centre := vehicleVec(round.Centre)
	var made []maths.Subspace
	for i := range round.Count {
		turn := maths.Rotation(axis, (round.FromDeg+step*float64(i))*maths.Degree)
		made = append(made, maths.NewSubspace(centre.Sub(turn.Out(centre)), turn, 1))
	}
	return made, nil
}

// ore is a rough lump of rock, split flat in places as rock splits: a ball
// cut by planes and then roughened. Size is its width, height and depth.
type ore struct {
	size [3]float64
	seed uint64
}

const (
	oreCuts   = 19
	oreSplits = 6
)

// reach is how far the rock goes from its middle in a direction, as a share
// of its half size.
func (rock ore) reach(way maths.Vec) float64 {
	far := 1.0
	for i := range oreCuts {
		up := 2*noise.Hash2(rock.seed, int64(i), 1) - 1
		turn := 2 * math.Pi * noise.Hash2(rock.seed, int64(i), 2)
		flat := math.Sqrt(1 - up*up)
		face := maths.V(flat*math.Cos(turn), up, flat*math.Sin(turn))
		if toward := face.Dot(way); toward > 0 {
			far = min(far, (.62+.30*noise.Hash2(rock.seed, int64(i), 3))/toward)
		}
	}
	rough := noise.Fractal(rock.seed+5, way.X*2.4, way.Y*2.4, way.Z*2.4, 6)
	pits := noise.Fractal(rock.seed+6, way.X*9, way.Y*9, way.Z*9, 3)
	return far * (1 + .10*rough + .022*pits)
}

// skin is the lump's surface, a ball split finely and then broken.
func (rock ore) skin() shell {
	ball := geometry.Icosahedron[face]()
	for range oreSplits {
		finer := make([]face, 0, 4*len(ball))
		for _, f := range ball {
			a, b, c := f[0].Unit(), f[1].Unit(), f[2].Unit()
			ab, bc, ca := a.Add(b).Unit(), b.Add(c).Unit(), c.Add(a).Unit()
			finer = append(finer, face{a, ab, ca}, face{ab, b, bc}, face{ca, bc, c}, face{ab, bc, ca})
		}
		ball = finer
	}
	at := func(v maths.Vec) maths.Vec {
		way := v.Unit()
		p := way.Scale(rock.reach(way))
		return maths.V(p.X*rock.size[0]/2, p.Y*rock.size[1]/2, p.Z*rock.size[2]/2)
	}
	for i, f := range ball {
		ball[i] = face{at(f[0]), at(f[1]), at(f[2])}
	}
	return shell{skin: ball, normals: make([][3]maths.Vec, len(ball))}
}

// oreSkin paints the lump: pitch black, with a yellow and rust crust in its
// hollows. Fire is the light that stands in its cracks.
type oreSkin struct {
	rock ore
	fire bool
}

// At is the ore's colour, or its light, at a place in its own space.
func (skin oreSkin) At(point maths.Vec) maths.Light {
	seed := skin.rock.seed
	if skin.fire {
		a := math.Abs(noise.Fractal(seed+31, point.X*2.6, point.Y*2.6, point.Z*2.6, 4))
		b := math.Abs(noise.Fractal(seed+32, point.X*6, point.Y*6, point.Z*6, 3))
		crack := math.Exp(-a/.016) + .35*math.Exp(-b/.018)
		breath := .5 + .5*noise.Fractal(seed+33, point.X*1.3, point.Y*1.3, point.Z*1.3, 2)
		glow := crack * breath
		return maths.RGB(.35*glow, 1.7*glow, 4.2*glow).Add(maths.RGB(.004, .035, .10))
	}
	crust := noise.Fractal(seed+41, point.X*3.1, point.Y*3.1, point.Z*3.1, 4)
	fine := noise.Fractal(seed+42, point.X*38, point.Y*38, point.Z*38, 3)
	black := maths.RGB(.022, .021, .024).Scale(1 + .6*fine)
	yellow := maths.RGB(.36, .25, .045).Scale(1 + .4*fine)
	rust := maths.RGB(.17, .060, .020)
	share := min(1, max(0, (crust-.10)/.22))
	edge := min(1, max(0, (crust-.02)/.12))
	return black.Scale(1 - edge).Add(rust.Scale(edge * (1 - share))).Add(yellow.Scale(edge * share))
}

// mined gives a lump of ore its colour and, if it is live, its light.
func (item vehiclePart) mined(pieces []thing.Thing, index int) {
	rock := ore{size: item.spec.Size, seed: item.spec.Seed}
	made := thing.Material{Name: fmt.Sprintf("uranium ore %d", index),
		Colour: maths.RGB(.03, .03, .03), Gloss: .25, Index: 1.7, Satin: .5,
		Texture: oreSkin{rock: rock}}
	if item.finish == showcaseLive {
		made.Shine = oreSkin{rock: rock, fire: true}
	}
	pieces[0].Material = &made
}
