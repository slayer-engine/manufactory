package manufacture

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// A manifold joins a row of ports on a head to one pipe. It is one skin,
// not tubes pushed into each other: each runner leaves its port square,
// bends to the trunk and melts into it, a flange holds the runners to the
// head, and another ends the pipe.
//
// Gathered, the runners all arrive at the start of the trunk, side by
// side, as a turbocharger's exhaust manifold does. Not gathered, each
// arrives square into the side of the trunk, as at an intake plenum or a
// log manifold.
//
// We leave the real thing here: a cast or welded manifold is hollow with
// a thin wall and its flanges are drilled and studded. Ours is solid but
// for the open mouth, and its flanges are plain.
type manifoldShape struct {
	// ports is the middle of each port's face on the head.
	ports []maths.Vec
	// leave is the way out of the head, one unit long.
	leave maths.Vec
	// trunk is the pipe the runners join, ending at the mouth.
	trunk []maths.Vec
	// runner, body and mouth are the radii of a runner, of the trunk and
	// of the trunk at its mouth.
	runner, body, mouth float64
	gather              bool
	// mirror turns leave over in x for the ports at -x, so that the two
	// banks of a vee can share one plenum.
	mirror bool
}

// The manifold's proportions, picked by eye; shares of the runner's radius
// unless said otherwise.
const (
	manifoldCell    = .32  // the mesh's cell
	manifoldFinest  = 260  // the most cells along the longest side
	manifoldSteps   = 24   // straight pieces along a runner
	manifoldPull    = .46  // a runner's handles, of its chord
	manifoldBead    = .14  // the blend where runners pass each other
	manifoldMelt    = 1.3  // the blend where runners arrive
	manifoldMelting = 3.2  // how far from the trunk the melt begins
	flangeReach     = 1.5  // a port flange's radius
	flangeThick     = .52  // its thickness
	flangeWeb       = .8   // the bar between neighbouring flanges
	flangeRound     = .6   // a flange's rounded rim, of its half thickness
	manifoldCrease  = -.5  // faces turned this far apart still shade as one
	flangeSpan      = 10   // ports farther apart than this are not barred
	flangeFillet    = .35  // the blend of a runner into its flange
	mouthReach      = 1.34 // the mouth flange, of the mouth's radius
	mouthThick      = .26  // its thickness, of the mouth's radius
	mouthOpen       = .76  // the open bore, of the mouth's radius
	mouthDepth      = 1.4  // how deep it is open, of the mouth's radius
	manifoldSpread  = .55  // gathered runners stand this far off the
	// trunk's middle, of its radius
)

// manifoldRun is one runner as straight pieces, with the box they fill.
type manifoldRun struct {
	points []maths.Vec
	box    maths.Box
}

// segmentDistance is how far p is from the segment, and the share of the
// way along it of the nearest place.
func segmentDistance(p, a, b maths.Vec) (float64, float64) {
	ab := b.Sub(a)
	t := 0.0
	if long := ab.Dot(ab); long > 0 {
		t = math.Min(math.Max(p.Sub(a).Dot(ab)/long, 0), 1)
	}
	return p.Sub(a.Add(ab.Scale(t))).Len(), t
}

// outside is how far p is outside the box, at least nought.
func outside(p maths.Vec, box maths.Box) float64 {
	return maths.V(max(box.Min.X-p.X, p.X-box.Max.X, 0),
		max(box.Min.Y-p.Y, p.Y-box.Max.Y, 0),
		max(box.Min.Z-p.Z, p.Z-box.Max.Z, 0)).Len()
}

// wayAt is the direction of the trunk's piece that starts at i.
func (made manifoldShape) wayAt(i int) maths.Vec {
	return made.trunk[i+1].Sub(made.trunk[i]).Unit()
}

// out is the way out of the head at a port.
func (made manifoldShape) out(port maths.Vec) maths.Vec {
	if made.mirror && port.X < 0 {
		return maths.V(-made.leave.X, made.leave.Y, made.leave.Z)
	}
	return made.leave
}

// joins is where each runner arrives at the trunk and which way it is
// heading when it does.
func (made manifoldShape) joins() (at, way []maths.Vec) {
	at = make([]maths.Vec, len(made.ports))
	way = make([]maths.Vec, len(made.ports))
	if made.gather {
		start, along := made.trunk[0], made.wayAt(0)
		square := func(p maths.Vec) maths.Vec {
			d := p.Sub(start)
			return d.Sub(along.Scale(d.Dot(along)))
		}
		widest := 0.0
		for _, port := range made.ports {
			widest = max(widest, square(port).Len())
		}
		for i, port := range made.ports {
			at[i] = start
			if widest > 0 {
				at[i] = start.Add(square(port).
					Scale(manifoldSpread * made.body / widest))
			}
			way[i] = along
		}
		return at, way
	}
	// the neck is not joined: every piece but the last, when there are two
	body := len(made.trunk) - 1
	if body > 1 {
		body--
	}
	for i, port := range made.ports {
		near := math.Inf(1)
		for k := range body {
			far, t := segmentDistance(port, made.trunk[k], made.trunk[k+1])
			if far < near {
				near = far
				at[i] = made.trunk[k].Add(made.trunk[k+1].
					Sub(made.trunk[k]).Scale(t))
			}
		}
		into := at[i].Sub(port.Add(made.out(port).Scale(2 * made.runner)))
		way[i] = into.Unit()
	}
	return at, way
}

// runs is each runner from its port to its join.
func (made manifoldShape) runs() []manifoldRun {
	at, way := made.joins()
	runs := make([]manifoldRun, len(made.ports))
	for i, port := range made.ports {
		reach := at[i].Sub(port).Len() * manifoldPull
		curve := [4]maths.Vec{port, port.Add(made.out(port).Scale(reach)),
			at[i].Sub(way[i].Scale(reach)), at[i]}
		run := manifoldRun{box: maths.NewBox(port, port)}
		for step := range manifoldSteps + 1 {
			p, _ := bezier(curve, float64(step)/manifoldSteps)
			run.points = append(run.points, p)
			run.box = enclosing(run.box, maths.NewBox(p, p))
		}
		runs[i] = run
	}
	return runs
}

// bounds is the box the skin keeps inside, found without making it.
func (made manifoldShape) bounds() maths.Box {
	box := maths.NewBox(made.trunk[0], made.trunk[0])
	for _, run := range made.runs() {
		box = enclosing(box, run.box)
	}
	for _, p := range made.trunk {
		box = enclosing(box, maths.NewBox(p, p))
	}
	r := max(made.runner*(flangeReach+manifoldMelt/4), made.body,
		made.mouth*mouthReach)
	reach := maths.V(r, r, r)
	return maths.NewBox(box.Min.Sub(reach), box.Max.Add(reach))
}

// field is the signed distance to the manifold, near its surface.
func (made manifoldShape) field() func(maths.Vec) float64 {
	runs := made.runs()
	r, last := made.runner, len(made.trunk)-1
	mouth, out := made.trunk[last], made.wayAt(last-1)
	// radius of the trunk at each of its points
	radius := func(i int) float64 {
		if i == last {
			return made.mouth
		}
		return made.body
	}
	trunk := func(p maths.Vec) float64 {
		best := math.Inf(1)
		for i := range last {
			far, t := segmentDistance(p, made.trunk[i], made.trunk[i+1])
			d := far - (radius(i) + (radius(i+1)-radius(i))*t)
			if i == last-1 {
				// the mouth is cut square
				d = max(d, p.Sub(mouth).Dot(out))
			}
			best = min(best, d)
		}
		return best
	}
	// disc is a flat round plate about a middle, square to an axis, its
	// rim rounded so the mesh turns the corner smoothly.
	disc := func(p, middle, axis maths.Vec, reach, half float64) float64 {
		d := p.Sub(middle)
		along := d.Dot(axis)
		round := half * flangeRound
		x := d.Sub(axis.Scale(along)).Len() - reach + round
		y := math.Abs(along) - half + round
		return math.Hypot(max(x, 0), max(y, 0)) + min(max(x, y), 0) - round
	}
	// the port flanges, in the row's order, barred together
	half := flangeThick * r / 2
	row := slices.Clone(made.ports)
	spread := maths.Vec{}
	for _, p := range row {
		d := p.Sub(row[0])
		if d.Len() > spread.Len() {
			spread = d
		}
	}
	slices.SortStableFunc(row, func(a, b maths.Vec) int {
		switch x, y := a.Dot(spread), b.Dot(spread); {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	})
	flange := func(p maths.Vec) float64 {
		d := math.Inf(1)
		for i, port := range row {
			leave := made.out(port)
			d = geometry.SmoothMin(d, disc(p, port.Add(leave.Scale(half)), leave,
				flangeReach*r, half), r)
			// a bar only between near ports of one bank
			if i == 0 || port.Sub(row[i-1]).Len() > flangeSpan*r ||
				made.out(row[i-1]) != leave {
				continue
			}
			a := row[i-1].Add(leave.Scale(half))
			b := port.Add(leave.Scale(half))
			flat := p.Sub(leave.Scale(p.Sub(a).Dot(leave)))
			far, _ := segmentDistance(flat, a,
				b.Sub(leave.Scale(b.Sub(a).Dot(leave))))
			d = geometry.SmoothMin(d, max(far-flangeWeb*r,
				math.Abs(p.Sub(a).Dot(leave))-half), r)
		}
		return d
	}
	return func(p maths.Vec) float64 {
		main := trunk(p)
		// runners that pass are a weld bead apart; arriving, they melt
		near := 0.0
		if made.gather {
			near = 1 - p.Sub(made.trunk[0]).Len()/
				(manifoldMelting*r+made.body)
		} else {
			near = 1 - max(main, 0)/(manifoldMelting*r*.5)
		}
		near = math.Min(math.Max(near, 0), 1)
		near = near * near * (3 - 2*near)
		width := r * (manifoldBead + (manifoldMelt-manifoldBead)*near)
		d := math.Inf(1)
		for i, run := range runs {
			if outside(p, run.box) > min(d, 1e300)+r+width {
				continue
			}
			far := math.Inf(1)
			for k := range manifoldSteps {
				one, _ := segmentDistance(p, run.points[k],
					run.points[k+1])
				far = min(far, one)
			}
			// nothing of a runner is behind its own port
			one := far - r
			if behind := p.Sub(made.ports[i]).Dot(made.out(made.ports[i])); far < 2*r {
				one = max(one, -behind)
			}
			d = geometry.SmoothMin(d, one, width)
		}
		d = geometry.SmoothMin(d, main, r*max(.3, near*manifoldMelt))
		d = geometry.SmoothMin(d, flange(p), r*flangeFillet)
		thick := mouthThick * made.mouth
		d = geometry.SmoothMin(d, disc(p, mouth.Sub(out.Scale(thick/2)), out,
			mouthReach*made.mouth, thick/2), r*flangeFillet)
		deep := mouthDepth * made.mouth
		bore := disc(p, mouth.Sub(out.Scale(deep/2-thick)), out,
			mouthOpen*min(made.mouth, made.body), deep/2+thick)
		return max(d, -bore)
	}
}

// normals shades the whole skin as one surface: it has no edge that is
// meant, only ones the mesh cuts.
func (made manifoldShape) normals(skin surface) [][3]maths.Vec {
	return geometry.CreasedAt(skin, manifoldCrease)
}

// skin is the manifold as one closed surface.
func (made manifoldShape) skin(cut) surface {
	box := made.bounds()
	thin := min(made.runner, made.mouth)
	cell := manifoldCell * thin
	size := box.Max.Sub(box.Min)
	cell = max(cell, max(size.X, size.Y, size.Z)/manifoldFinest)
	edge := maths.V(2*cell, 2*cell, 2*cell)
	return unpocketed(surface(geometry.Isosurface[face](made.field(),
		box.Min.Sub(edge), box.Max.Add(edge), cell)))
}

// unpocketed is a skin without the pockets sealed inside it, which face
// inward and are never seen: where runners close round a gap.
func unpocketed(skin surface) surface {
	of := map[maths.Vec]maths.Vec{}
	var root func(maths.Vec) maths.Vec
	root = func(p maths.Vec) maths.Vec {
		next, known := of[p]
		if !known || next == p {
			of[p] = p
			return p
		}
		of[p] = root(next)
		return of[p]
	}
	for _, f := range skin {
		of[root(f[0])] = root(f[1])
		of[root(f[1])] = root(f[2])
	}
	held := map[maths.Vec]float64{}
	for _, f := range skin {
		held[root(f[0])] += f[0].Dot(f[1].Cross(f[2]))
	}
	kept := skin[:0]
	for _, f := range skin {
		if held[root(f[0])] > 0 {
			kept = append(kept, f)
		}
	}
	return kept
}

// manifold adds one manifold to an engine built in Go: ports on the head,
// the way out of it, and the trunk to the mouth, all in the engine's space.
func (a *gadgetAssembly) manifold(role slot, made manifoldShape) {
	a.add(made, gadgetAt(0, 0, 0), role)
}

// bent marks the manifold as shaded by its curve.
func (manifoldShape) bent() {}
