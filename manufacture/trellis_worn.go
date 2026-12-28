package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/weldment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The cage's welds and plates, in metres; picked.
const (
	cageWeld   = .085 // how far a joint flows
	cageCell   = .075
	cageDent   = .040
	cageThin   = .13 // a pipe under this is bolted on, not welded in
	cageAstray = .16 // how far fifty years have knocked a joint from true
	plateCell  = .17
	plateHead  = .048 // a rivet's radius
	plateStep  = .42  // from rivet to rivet
)

// welded sends a batch's thick pipes to be melted into a frame, as one metal.
func (m *meshBatch) welded(frame *weldment.Frame, metal int) { m.frame, m.metal = frame, metal }

// melted gives the frame's faces back to the batches they came from.
func melted(frame weldment.Frame, batches []*meshBatch) error {
	skin, err := frame.Melt()
	if err != nil {
		return err
	}
	places := make([]map[int]int, len(batches))
	for i := range places {
		places[i] = map[int]int{}
	}
	for i, face := range skin.Faces {
		metal := skin.Metals[i]
		batch := batches[metal]
		var own [3]int
		for k, at := range face {
			place, found := places[metal][at]
			if !found {
				place = len(batch.verts)
				places[metal][at] = place
				batch.verts = append(batch.verts, skin.Points[at])
				batch.norms = append(batch.norms, skin.Normals[at])
			}
			own[k] = place
		}
		batch.faces = append(batch.faces, own)
	}
	return nil
}

// astray moves a joint a little from where it was built.
func astray(at maths.Vec, seed uint64) maths.Vec {
	push := func(use uint64) float64 {
		return noise.Gradient(seed+use, at.X*.31, at.Y*.31, at.Z*.23)
	}
	return at.Add(maths.V(push(0), push(1), push(2)).Scale(2 * cageAstray))
}

// wornPlate is a plate of armour: its corners, which way is out, its thickness,
// how much of a corner is torn off as a share of its width, and its seed.
type wornPlate struct {
	a, b, c, d  maths.Vec
	out         maths.Vec
	thick, torn float64
	seed        uint64
}

// addWornPlate appends a dented plate, its torn corner bent out, and its
// rivets.
func (m *meshBatch) addWornPlate(rivets *meshBatch, plate wornPlate) {
	a, b, c, d := plate.a, plate.b, plate.c, plate.d
	flat := b.Sub(a).Cross(d.Sub(a)).Unit()
	if flat.Dot(plate.out) < 0 {
		b, d, flat = d, b, flat.Neg()
	}
	draw := func(use int) float64 { return noise.Hash2(plate.seed, int64(use), 7) }
	wide := (b.Sub(a).Len() + c.Sub(d).Len()) / 2
	tall := (d.Sub(a).Len() + c.Sub(b).Len()) / 2
	n, k := max(3, int(math.Ceil(wide/plateCell))), max(3, int(math.Ceil(tall/plateCell)))
	corner := int(4 * draw(0))
	// near is how far a place on the plate is from its torn corner, one at
	// the end of the tear
	near := func(u, v float64) float64 {
		if corner&1 == 1 {
			u = 1 - u
		}
		if corner&2 == 2 {
			v = 1 - v
		}
		return math.Hypot(u*wide, v*tall) / max(plate.torn*min(wide, tall), 1e-6)
	}
	at := func(u, v float64) maths.Vec {
		p := a.Scale((1 - u) * (1 - v)).Add(b.Scale(u * (1 - v))).Add(c.Scale(u * v)).Add(d.Scale((1 - u) * v))
		lift := .13 * math.Sin(math.Pi*u) * math.Sin(math.Pi*v)
		for i := range 4 {
			x, y := (u-draw(10+4*i))*wide, (v-draw(11+4*i))*tall
			size := .25 + .8*draw(12+4*i)
			lift -= .30 * draw(13+4*i) * draw(13+4*i) * math.Exp(-(x*x+y*y)/(size*size))
		}
		lift += .035 * noise.Gradient(plate.seed, u*wide*1.1, v*tall*1.1, .5)
		if plate.torn > 0 {
			curl := max(0, 1.9-near(u, v)) / 1.9
			lift += .75 * plate.torn * curl * curl * math.Copysign(1, draw(1)-.35)
		}
		return p.Add(flat.Scale(lift))
	}
	gone := make([]bool, n*k)
	if plate.torn > 0 {
		for i := range gone {
			u, v := (float64(i%n)+.5)/float64(n), (float64(i/n)+.5)/float64(k)
			gone[i] = near(u, v)+.9*noise.Gradient(plate.seed+1, u*wide*1.9, v*tall*1.9, .5) < 1
		}
	}
	// two cells that touch only at a corner would share an edge four ways
	for changed := true; changed; {
		changed = false
		for y := range k - 1 {
			for x := range n - 1 {
				i := y*n + x
				if gone[i] == gone[i+n+1] && gone[i+1] == gone[i+n] && gone[i] != gone[i+1] {
					gone[i], gone[i+1], gone[i+n], gone[i+n+1] = true, true, true, true
					changed = true
				}
			}
		}
	}
	first := len(m.verts)
	step := 1e-3
	for _, side := range []float64{1, -1} {
		for y := range k + 1 {
			for x := range n + 1 {
				u, v := float64(x)/float64(n), float64(y)/float64(k)
				p := at(u, v)
				normal := at(u+step, v).Sub(p).Cross(at(u, v+step).Sub(p)).Unit()
				m.verts = append(m.verts, p.Add(flat.Scale(side*plate.thick/2)))
				m.norms = append(m.norms, normal.Scale(side))
			}
		}
	}
	under := (n + 1) * (k + 1)
	has := func(x, y int) bool { return x >= 0 && y >= 0 && x < n && y < k && !gone[y*n+x] }
	wall := func(p, q int) {
		m.addQuad(m.verts[p], m.verts[p+under], m.verts[q+under], m.verts[q])
	}
	for y := range k {
		for x := range n {
			if !has(x, y) {
				continue
			}
			p := first + y*(n+1) + x
			q, r, s := p+1, p+n+2, p+n+1
			m.faces = append(m.faces, [3]int{p, q, r}, [3]int{p, r, s},
				[3]int{p + under, r + under, q + under}, [3]int{p + under, s + under, r + under})
			if !has(x, y-1) {
				wall(p, q)
			}
			if !has(x+1, y) {
				wall(q, r)
			}
			if !has(x, y+1) {
				wall(r, s)
			}
			if !has(x-1, y) {
				wall(s, p)
			}
		}
	}
	// rivets round the edge, where there is still plate and they have held
	rivet := func(u, v float64, use int) {
		if plate.torn > 0 && near(u, v) < 1.35 || draw(use) < .12 {
			return
		}
		rivets.addBlendNode(at(u, v).Add(flat.Scale(plate.thick/2)), plateHead)
	}
	inU, inV := .13/wide, .13/tall
	along, up := max(2, int(wide/plateStep)), max(2, int(tall/plateStep))
	for i := range along {
		u := (float64(i) + .5) / float64(along)
		rivet(u, inV, 100+i)
		rivet(u, 1-inV, 200+i)
	}
	for i := range up {
		v := (float64(i) + .5) / float64(up)
		rivet(inU, v, 300+i)
		rivet(1-inU, v, 400+i)
	}
}

// cageBitten is whether a plate stood where something once took hold of the
// ship: along her starboard side forward, over the scar in the hull.
func cageBitten(at maths.Vec) bool {
	return at.X > 4 && math.Abs(at.Y) < 3.6 && at.Z > -24.5 && at.Z < -9
}
