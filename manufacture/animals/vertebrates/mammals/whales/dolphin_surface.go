package whales

import (
	"math"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// How a dolphin's skin is cut from its field: a coarse lattice finds it, its
// points are then drawn onto the field exactly, and long edges are cut in
// two where the animal has something small. All in hundredths of its length,
// and chosen: 2.1 metres of dolphin has points about 5 mm apart on its flank,
// 3 on its head and fins' edges, and a little over 1 round its eyes.
const (
	skinStep     = .27 // the lattice's step
	skinPlain    = 1.2 // steps apart that points are on a plain flank
	skinHead     = .16 // points apart on the head
	skinEdge     = .15 // on the edges of fins
	skinFine     = .055
	skinLid      = .032 // on the lids
	skinRim      = .045 // on the edges of the lips
	skinLips     = .08
	skinPasses   = 4   // times long edges are cut
	skinEases    = 6   // times the points are evened out after
	skinLongEdge = 1.4 // over what is wanted, that an edge is cut
	skinBlock    = 6   // lattice steps a side in one block looked at
	skinSure     = 2.2 // how far off a block must be, over its size, to skip
)

// dolphinSkin is the skin as it is made, mouth open: its points, and the
// triangles joining them, wound outward.
type dolphinSkin struct {
	points []maths.Vec
	faces  [][3]int
}

// cutSkin cuts the skin of a shape.
func cutSkin(shape *dolphinShape) dolphinSkin {
	lattice := shape.lattice()
	values := lattice.sampleNear(shape.fattened().away)
	lattice.joinAll(values)
	points, cells := lattice.vertices(values)
	points, faces := orcaCompact(points,
		orcaDropTwins(lattice.faces(values, cells, points)))
	skin := dolphinSkin{points: points, faces: faces}
	skin.onto(shape, 0)
	for range skinPasses {
		before := len(skin.points)
		skin.cutEdges(shape)
		skin.onto(shape, before)
	}
	for range skinEases {
		skin.ease()
		skin.onto(shape, 0)
	}
	return skin
}

// ease moves every point part of the way to the middle of those it is joined
// to, so that they lie evenly and an edge runs true.
func (skin *dolphinSkin) ease() {
	const share = .5 // of the way; chosen
	sums, counts := make([]maths.Vec, len(skin.points)), make([]float64, len(skin.points))
	for _, f := range skin.faces {
		for corner, a := range f {
			sums[a] = sums[a].Add(skin.points[f[(corner+1)%3]])
			counts[a]++
		}
	}
	for i, p := range skin.points {
		skin.points[i] = p.Add(sums[i].Scale(1 / counts[i]).Sub(p).Scale(share))
	}
}

// lattice is the grid that holds the whole shape with room to spare.
func (made *dolphinShape) lattice() orcaLattice {
	form, unit := made.form, made.unit
	step := skinStep * unit
	const room = 1.5
	tip := made.flipperRoot.Add(made.flipperOut.Scale(made.flipperReach))
	low := maths.V(math.Min(made.flukes.tip, made.flukes.back)-room*unit,
		0, 0)
	for _, row := range form.Body {
		low.Y = math.Min(low.Y, row[2]*unit)
	}
	low.Y = math.Min(low.Y, tip.Y) - room*unit
	low.Z = -math.Max(form.Flukes.Span*unit, tip.Z) - room*unit
	high := maths.V(made.along(form.Beak[0][0])+room*unit,
		(form.Fin.High+room)*unit, -low.Z)
	count := func(from, to float64) int { return int((to-from)/step) + 2 }
	return orcaLattice{low: low, step: step, nx: count(low.X, high.X),
		ny: count(low.Y, high.Y), nz: count(low.Z, high.Z)}
}

// sampleNear reads the field at the lattice's points, but where a whole
// block is well off the skin it fills the block with how far its middle is.
func (l orcaLattice) sampleNear(field func(maths.Vec) float64) []float32 {
	values := make([]float32, l.nx*l.ny*l.nz)
	var group sync.WaitGroup
	for worker := range orcaWorkers {
		group.Go(func() {
			for k := worker * skinBlock; k < l.nz; k += orcaWorkers * skinBlock {
				for j := 0; j < l.ny; j += skinBlock {
					for i := 0; i < l.nx; i += skinBlock {
						l.block(values, field, i, j, k)
					}
				}
			}
		})
	}
	group.Wait()
	return values
}

// block reads the field over one block of the lattice, or skips it.
func (l orcaLattice) block(values []float32, field func(maths.Vec) float64,
	i0, j0, k0 int) {
	half := float64(skinBlock) / 2
	middle := l.point(float64(i0)+half, float64(j0)+half, float64(k0)+half)
	far := field(middle)
	skip := math.Abs(far) > skinSure*half*math.Sqrt(3)*l.step
	for k := k0; k < min(k0+skinBlock, l.nz); k++ {
		for j := j0; j < min(j0+skinBlock, l.ny); j++ {
			for i := i0; i < min(i0+skinBlock, l.nx); i++ {
				value := far
				if !skip {
					value = field(l.point(float64(i), float64(j), float64(k)))
				}
				values[l.index(i, j, k)] = float32(value)
			}
		}
	}
}

// point is a place on the lattice.
func (l orcaLattice) point(i, j, k float64) maths.Vec {
	return l.low.Add(maths.V(i, j, k).Scale(l.step))
}

// onto draws the points from a place in their list on onto the shape's skin
// exactly, each the way the field falls, and never far.
func (skin *dolphinSkin) onto(shape *dolphinShape, from int) {
	const (
		tries = 4
		near  = 1e-5 // metres off that is on
	)
	most := skinStep * shape.unit
	var group sync.WaitGroup
	for worker := range orcaWorkers {
		group.Go(func() {
			for i := from + worker; i < len(skin.points); i += orcaWorkers {
				start := skin.points[i]
				p := start
				for range tries {
					off := shape.away(p)
					if math.Abs(off) < near {
						break
					}
					way := slope(shape.away, p)
					steep := way.Dot(way)
					if steep < .04 { // on a crease; leave it where it is
						break
					}
					p = p.Sub(way.Scale(off / steep))
				}
				if p.Finite() && p.Sub(start).Len() < most {
					skin.points[i] = p
				}
			}
		})
	}
	group.Wait()
}

// apart is how far apart points of the skin should be about p, in metres.
func (made *dolphinShape) apart(p maths.Vec) float64 {
	unit := made.unit
	if p.X > made.corner.X-dolphinHeadBack*unit {
		return unit * made.apartOnHead(p)
	}
	want := skinPlain * skinStep
	if math.Abs(p.Z) > made.flipperRoot.Z || p.X < made.flukes.front ||
		p.Y > (made.form.Fin.Foot+3)*unit {
		want = made.apartOnFins(p, want)
	}
	return unit * want
}

// apartOnHead is how far apart points should be on the head, in hundredths.
func (made *dolphinShape) apartOnHead(p maths.Vec) float64 {
	shut, _, inside := made.jaw(p)
	eye := made.eyeAt(shut)
	const rim = -.20 // hundredths in from the outside, where a lip ends
	outside := made.head(shut) > rim*made.unit
	switch {
	case eye.Len() < 1.9 && eye.Z > 0 && lidGap(eye.X, eye.Y) < .75:
		return skinLid
	case outside && math.Abs(inside) < .10*made.unit && p.X > made.corner.X:
		return skinRim
	case eye.Len() < 2.4, made.crease(shut, 2*creaseWide*made.unit) > 0,
		made.seam(shut) > 0,
		p.Sub(made.blow).Len() < 1.6*made.form.Blowhole.Half*made.unit:
		return skinFine
	case outside && math.Abs(inside) < .35*made.unit && p.X > made.corner.X-.5*made.unit:
		return skinLips
	}
	return skinHead
}

// apartOnFins is how far apart points should be on a fin: closer near its
// edges.
func (made *dolphinShape) apartOnFins(p maths.Vec, want float64) float64 {
	const near = .9 // hundredths from an edge
	unit := made.unit
	fore, out, _ := made.flipperAt(p)
	foot := made.form.Fin.Foot * unit
	for _, one := range []struct {
		blade  dolphinBlade
		x, out float64
		gap    float64
	}{{made.fin, p.X, p.Y - foot, made.finAway(p)},
		{made.flukes, p.X, math.Abs(p.Z), made.flukesAway(p)},
		{made.flipper, fore, out, made.flippersAway(p)}} {
		if one.gap > .3*unit {
			continue
		}
		front, back, _, _ := one.blade.edges(one.out)
		if front-one.x < near*unit || one.x-back < near*unit ||
			one.blade.long-one.out < near*unit {
			return skinEdge
		}
	}
	return want
}

// cutEdges puts a point in the middle of every edge longer than is wanted
// where it lies, and makes two, three or four triangles of each that has
// one, so that no two triangles come apart.
func (skin *dolphinSkin) cutEdges(shape *dolphinShape) {
	middles := map[[2]int]int{}
	middle := func(a, b int) int {
		edge := [2]int{min(a, b), max(a, b)}
		if at, known := middles[edge]; known {
			return at
		}
		p, q := skin.points[a], skin.points[b]
		half := p.Add(q).Scale(.5)
		middles[edge] = -1
		if p.Sub(q).Len() > skinLongEdge*shape.apart(half) {
			middles[edge] = len(skin.points)
			skin.points = append(skin.points, half)
		}
		return middles[edge]
	}
	faces := make([][3]int, 0, len(skin.faces))
	for _, f := range skin.faces {
		cuts := [3]int{middle(f[0], f[1]), middle(f[1], f[2]), middle(f[2], f[0])}
		faces = append(faces, cutFace(f, cuts)...)
	}
	skin.faces = faces
}

// cutFace is a triangle cut at the middles of its edges, minus one where an
// edge is whole: cut 0 is between corners 0 and 1, and so on round.
func cutFace(f, cuts [3]int) [][3]int {
	count := 0
	for _, cut := range cuts {
		if cut >= 0 {
			count++
		}
	}
	for turn := range 3 {
		a, b, c := f[turn], f[(turn+1)%3], f[(turn+2)%3]
		ab, bc, ca := cuts[turn], cuts[(turn+1)%3], cuts[(turn+2)%3]
		switch {
		case count == 0:
			return [][3]int{f}
		case count == 3:
			return [][3]int{{a, ab, ca}, {b, bc, ab}, {c, ca, bc}, {ab, bc, ca}}
		case count == 1 && ab >= 0:
			return [][3]int{{a, ab, c}, {ab, b, c}}
		case count == 2 && ca < 0:
			return [][3]int{{a, ab, c}, {ab, b, bc}, {ab, bc, c}}
		}
	}
	return [][3]int{f}
}
