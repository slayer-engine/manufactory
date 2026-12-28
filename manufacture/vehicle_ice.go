package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Ice is a heap of clear cubes that have begun to melt: their corners are gone,
// their faces are a little hollow, and each has a crack or two in it. A crack is
// a thin space with air in it, which is why it is bright from one side and gone
// from another.

// vehicleIce is how much there is, and how it is heaped.
type vehicleIce struct {
	Count int `yaml:"count"`
	// Radius is the heap's, for what is in a bucket.
	Radius float64 `yaml:"radius"`
	// Edge is how long the side of a cube is.
	Edge float64 `yaml:"edge"`
	// Melt is how round they have gone: nought is from the tray, one is a pebble.
	Melt float64 `yaml:"melt"`
	// Cracks is how many there are in each.
	Cracks int `yaml:"cracks"`
}

// The numbers ice is made with. Its index is measured, 1.31; the rest is by eye.
const (
	iceIndex  = 1.31
	iceRank   = 2
	iceAir    = 1.0003 // what is in a crack
	iceFine   = 4      // times each face of a ball is parted
	iceRoom   = 1.18   // from one cube to the next, in edges
	iceSquare = 9.0    // how square a cube from the tray is, and
	icePebble = 2.2    // how square one is that has nearly gone
	iceGape   = .012   // how wide a crack is, in edges
	iceRim    = 14     // corners round a crack
)

// iceTakes is what a metre of clear ice takes of red, green and blue.
var iceTakes = maths.RGB(1.6, .7, .5)

// checkIce refuses ice that is no ice.
func (spec vehiclePartSpec) checkIce() (maths.Box, error) {
	ice := spec.Ice
	if ice == nil || ice.Count < 1 || ice.Count > 60 || !vehicleDims(ice.Edge) ||
		!(ice.Radius >= 0 && ice.Radius <= 10) || !(ice.Melt >= 0 && ice.Melt <= 1) ||
		ice.Cracks < 0 || ice.Cracks > 8 {
		return maths.Box{}, fmt.Errorf("ice wants its ice: a count of 1 to 60, an edge, " +
			"a radius, a melt from 0 to 1, and up to 8 cracks")
	}
	bounds := maths.Box{}
	for i, at := range ice.heap(spec.Seed) {
		out := maths.V(ice.Edge, ice.Edge, ice.Edge)
		box := maths.NewBox(at.Origin.Sub(out), at.Origin.Add(out))
		if i > 0 {
			box = enclosing(bounds, box)
		}
		bounds = box
	}
	return bounds, nil
}

// heap is where each cube lies, layer on layer, from y nought up.
func (ice vehicleIce) heap(seed uint64) []maths.Subspace {
	apart := ice.Edge * iceRoom
	reach := max(ice.Radius-ice.Edge/2, 0)
	var made []maths.Subspace
	for layer := 0; len(made) < ice.Count; layer++ {
		laid := 0
		shift := apart * .5 * float64(layer%2)
		steps := int(reach/apart) + 1
		for i := -steps; i <= steps; i++ {
			for k := -steps; k <= steps; k++ {
				x, z := float64(i)*apart+shift, float64(k)*apart+shift
				if math.Hypot(x, z) > reach || len(made) == ice.Count {
					continue
				}
				laid++
				made = append(made, ice.lies(x, z, layer, seed+uint64(len(made))*77))
			}
		}
		if laid == 0 { // too narrow a heap for the shifted layer: one on another
			made = append(made, ice.lies(0, 0, layer, seed+uint64(len(made))*77))
		}
	}
	return made
}

// lies is one cube in the heap, turned a little as it fell.
func (ice vehicleIce) lies(x, z float64, layer int, seed uint64) maths.Subspace {
	draw := func(k int64) float64 { return noise.Hash2(seed, k, 5) - .5 }
	turn := maths.Rotation(maths.YAxis, 1.2*draw(1)).Then(
		maths.Rotation(maths.XAxis, .45*draw(2))).Then(maths.Rotation(maths.ZAxis, .45*draw(3)))
	y := ice.Edge * (.5 + .98*float64(layer) + .16*draw(4))
	return maths.NewSubspace(maths.V(x, y, z), turn, 1)
}

// cube is one cube's skin about nought.
func (ice vehicleIce) cube(seed uint64) shell {
	power := iceSquare + (icePebble-iceSquare)*math.Sqrt(ice.Melt)
	at := func(way maths.Vec) maths.Vec {
		sum := math.Pow(math.Abs(way.X), power) + math.Pow(math.Abs(way.Y), power) +
			math.Pow(math.Abs(way.Z), power)
		worn := 1 + .035*noise.Fractal(seed, way.X*2, way.Y*2, way.Z*2, 2)
		return way.Scale(ice.Edge / 2 * worn / math.Pow(sum, 1/power))
	}
	ball := geometry.Icosahedron[face]()
	for range iceFine {
		finer := make([]face, 0, 4*len(ball))
		for _, f := range ball {
			a, b, c := f[0].Unit(), f[1].Unit(), f[2].Unit()
			ab, bc, ca := a.Add(b).Unit(), b.Add(c).Unit(), c.Add(a).Unit()
			finer = append(finer, face{a, ab, ca}, face{ab, b, bc}, face{ca, bc, c}, face{ab, bc, ca})
		}
		ball = finer
	}
	// the way out at a place is square to two short steps over the skin
	out := func(way maths.Vec) maths.Vec {
		const step = .02
		side := way.Cross(maths.V(.3, .9, .2)).Unit()
		over := way.Cross(side)
		one := at(way.Add(side.Scale(step)).Unit()).Sub(at(way.Sub(side.Scale(step)).Unit()))
		two := at(way.Add(over.Scale(step)).Unit()).Sub(at(way.Sub(over.Scale(step)).Unit()))
		n := one.Cross(two).Unit()
		if n.Dot(way) < 0 {
			return n.Scale(-1)
		}
		return n
	}
	var made shell
	for _, f := range ball {
		var p, n [4]maths.Vec
		for k := range f {
			way := f[k].Unit()
			p[k], n[k] = at(way), out(way)
		}
		p[3], n[3] = p[0], n[0]
		made.quad(p, n)
	}
	return made
}

// crack is a thin bent space inside a cube.
func (ice vehicleIce) crack(seed uint64) shell {
	draw := func(k int64) float64 { return noise.Hash2(seed, k, 9) }
	middle := maths.V(draw(1)-.5, draw(2)-.5, draw(3)-.5).Scale(.35 * ice.Edge)
	way := maths.V(draw(4)-.5, draw(5)-.5, draw(6)-.5).Unit()
	side := way.Cross(maths.V(.31, .87, .4)).Unit()
	over := way.Cross(side)
	rim := make([]maths.Vec, iceRim)
	for k := range rim {
		s, c := math.Sincos(2 * math.Pi * float64(k) / iceRim)
		r := ice.Edge * (.16 + .16*draw(int64(20+k)))
		bend := ice.Edge * .10 * (draw(int64(50+k)) - .5)
		rim[k] = middle.Add(side.Scale(c * r)).Add(over.Scale(s * r)).Add(way.Scale(bend))
	}
	gape := way.Scale(ice.Edge * iceGape / 2)
	var made shell
	for k := range rim {
		next := (k + 1) % len(rim)
		one, other := middle.Add(gape), middle.Sub(gape)
		made.flat(one, rim[k], rim[next], one)
		made.flat(other, rim[next], rim[k], other)
	}
	return made
}

// moved is a shell where a frame puts it.
func (made shell) moved(to maths.Subspace) shell {
	var out shell
	for i, f := range made.skin {
		var p, n [4]maths.Vec
		for k := range f {
			p[k] = to.Out(f[k])
			if made.normals[i][k] != (maths.Vec{}) {
				n[k] = to.Orientation.Out(made.normals[i][k])
			}
		}
		p[3], n[3] = p[0], n[0]
		out.quad(p, n)
	}
	return out
}

// iced draws the heap.
func (spec vehiclePartSpec) iced(b *showcaseBuild) error {
	ice := *spec.Ice
	clear, err := clearLook("ice", iceIndex, iceRank, iceTakes)
	if err != nil {
		return err
	}
	air, err := clearLook("air in ice", iceAir, iceRank+1, maths.Light{})
	if err != nil {
		return err
	}
	for i, at := range ice.heap(spec.Seed) {
		seed := spec.Seed + uint64(i)*977
		if err := b.skinned(ice.cube(seed).moved(at), clear); err != nil {
			return err
		}
		for k := range ice.Cracks {
			if err := b.skinned(ice.crack(seed+uint64(k)*31+1).moved(at), air); err != nil {
				return err
			}
		}
	}
	return nil
}
