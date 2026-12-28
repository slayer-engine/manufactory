package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/manufactory/manufacture/weldment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// trellisSpec validates a Bimota-style tubular trellis exoskeleton and
// Warhammer-inspired prow ram wrapping an Alfa-proportioned inner hull.
type trellisSpec struct {
	Radius float64
	StartZ float64
	EndZ   float64
	Bays   int
	Sides  int
	Seed   uint64
	// Open is where the cage's top is left open: forward of the first place
	// along her, nothing stands more degrees above level than the second.
	Open *[2]float64
}

// over says whether anything between these places would stand in the open top.
func (t trellisSpec) over(places ...maths.Vec) bool {
	if t.Open == nil {
		return false
	}
	fore, high := math.Inf(1), math.Inf(-1)
	for _, at := range places {
		fore = min(fore, at.Z)
		high = max(high, math.Atan2(at.Y, math.Abs(at.X))/maths.Degree)
	}
	return fore < t.Open[0] && high > t.Open[1]
}

// The foot of the arm that reaches forward to starboard, in the ship's metres,
// and the radius of the braces that carry it where the cage's top is open.
var armFoot = maths.V(8.0, 2.9, -13.4)

const armBrace = .16

// footing carries the forward arm, where the rail it stood by is taken out for
// the open top: three braces, down to the rail each side of it and up to the
// first whole ring.
func (t trellisSpec) footing(rings [][]maths.Vec, steel *meshBatch) {
	bay := (t.EndZ - t.StartZ) / float64(t.Bays)
	aft := int(math.Ceil((armFoot.Z - t.StartZ) / bay))
	if t.Open == nil || aft < 1 || aft > t.Bays {
		return
	}
	for _, at := range []maths.Vec{rings[aft][1], rings[aft][0], rings[aft-1][0]} {
		steel.addStrut(armFoot, at, armBrace, 8)
	}
	steel.addBlendNode(armFoot, 2*armBrace)
}

// checkTrellis validates a trellis-cage part and fills its defaults. Size is
// [radius, startZ, endZ] in metres with endZ beyond startZ; Count is the bay
// count (default 12) and Crowding, rounded, the sides (default 12).
func checkTrellis(spec vehiclePartSpec) (trellisSpec, error) {
	r := spec.Size[0]
	startZ := spec.Size[1]
	endZ := spec.Size[2]
	if r <= 0 || endZ <= startZ {
		return trellisSpec{}, fmt.Errorf("trellis-cage requires size [radius>0, startZ, endZ>startZ]")
	}
	bays := spec.Count
	if bays == 0 {
		bays = 12
	}
	if bays < 4 || bays > 48 {
		return trellisSpec{}, fmt.Errorf("trellis-cage bay count %d outside [4, 48]", bays)
	}
	sides := int(math.Round(spec.Crowding))
	if sides == 0 {
		sides = 12
	}
	if sides < 6 || sides > 32 {
		return trellisSpec{}, fmt.Errorf("trellis-cage sides %d outside [6, 32]", sides)
	}
	if open := spec.OpenTop; open != nil && (open[0] < startZ || open[0] > endZ ||
		!(open[1] >= 0 && open[1] < 90)) {
		return trellisSpec{}, fmt.Errorf("trellis-cage's open-top is [how far " +
			"along it, degrees above level], on the cage and under 90")
	}
	return trellisSpec{Radius: r, StartZ: startZ, EndZ: endZ, Bays: bays,
		Sides: sides, Seed: spec.Seed, Open: spec.OpenTop}, nil
}

// addStrut appends a round-shaded tubular strut between p0 and p1.
func (m *meshBatch) addStrut(p0, p1 maths.Vec, rad float64, segs int) {
	if m.frame != nil && rad >= cageThin {
		m.frame.Pipes = append(m.frame.Pipes, weldment.Pipe{From: p0, To: p1, Radius: rad, Metal: m.metal})
		return
	}
	m.addTube(p0, p1, rad, segs)
}

// addTube appends a tube that is never welded in.
func (m *meshBatch) addTube(p0, p1 maths.Vec, rad float64, segs int) {
	delta := p1.Sub(p0)
	length := delta.Len()
	if length < 1e-5 {
		return
	}
	dir := delta.Scale(1 / length)
	up := maths.YAxis
	if math.Abs(dir.Dot(up)) > 0.92 {
		up = maths.XAxis
	}
	u := dir.Cross(up).Unit()
	v := dir.Cross(u).Unit()

	pRing0 := make([]maths.Vec, segs)
	pRing1 := make([]maths.Vec, segs)
	nRing := make([]maths.Vec, segs)
	for i := range segs {
		ang := fullTurn * float64(i) / float64(segs)
		n := u.Scale(math.Cos(ang)).Add(v.Scale(math.Sin(ang))).Unit()
		off := n.Scale(rad)
		pRing0[i] = p0.Add(off)
		pRing1[i] = p1.Add(off)
		nRing[i] = n
	}
	for i := range segs {
		j := (i + 1) % segs
		b0 := len(m.verts)
		m.verts = append(m.verts, pRing0[i], pRing0[j], pRing1[j], pRing0[i], pRing1[j], pRing1[i])
		m.norms = append(m.norms, nRing[i], nRing[j], nRing[j], nRing[i], nRing[j], nRing[i])
		m.faces = append(m.faces, [3]int{b0, b0 + 1, b0 + 2}, [3]int{b0 + 3, b0 + 4, b0 + 5})
	}
}

// addQuad appends one flat-shaded quad as two triangles.
func (m *meshBatch) addQuad(a, b, c, d maths.Vec) {
	n := b.Sub(a).Cross(c.Sub(a)).Unit()
	m.addTriN(a, b, c, n)
	m.addTriN(a, c, d, n)
}

// addPlate appends a thick rectangular armor slab oriented from local basis.
func (m *meshBatch) addPlate(a, b, c, d maths.Vec, thick float64) {
	e1 := b.Sub(a)
	e2 := d.Sub(a)
	n := e1.Cross(e2).Unit()
	off := n.Scale(thick * 0.5)
	f := [4]maths.Vec{a.Add(off), b.Add(off), c.Add(off), d.Add(off)}
	k := [4]maths.Vec{a.Sub(off), b.Sub(off), c.Sub(off), d.Sub(off)}
	m.addQuad(f[0], f[1], f[2], f[3])
	m.addQuad(k[3], k[2], k[1], k[0])
	for i := range 4 {
		j := (i + 1) % 4
		m.addQuad(k[i], k[j], f[j], f[i])
	}
}

// addBoxAt appends an axis-aligned box centered at center with size s.
func (m *meshBatch) addBoxAt(center, s maths.Vec) {
	hx, hy, hz := s.X*0.5, s.Y*0.5, s.Z*0.5
	p := [8]maths.Vec{
		center.Add(maths.V(-hx, -hy, -hz)),
		center.Add(maths.V(hx, -hy, -hz)),
		center.Add(maths.V(hx, hy, -hz)),
		center.Add(maths.V(-hx, hy, -hz)),
		center.Add(maths.V(-hx, -hy, hz)),
		center.Add(maths.V(hx, -hy, hz)),
		center.Add(maths.V(hx, hy, hz)),
		center.Add(maths.V(-hx, hy, hz)),
	}
	m.addQuad(p[0], p[3], p[2], p[1])
	m.addQuad(p[4], p[5], p[6], p[7])
	m.addQuad(p[0], p[1], p[5], p[4])
	m.addQuad(p[2], p[3], p[7], p[6])
	m.addQuad(p[1], p[2], p[6], p[5])
	m.addQuad(p[3], p[0], p[4], p[7])
}

// addDrum appends a closed cylinder from p0 to p1 with radius rad.
func (m *meshBatch) addDrum(p0, p1 maths.Vec, rad float64, segs int) {
	m.addTube(p0, p1, rad, segs)
	dir := p1.Sub(p0).Unit()
	up := maths.YAxis
	if math.Abs(dir.Dot(up)) > 0.92 {
		up = maths.XAxis
	}
	u := dir.Cross(up).Unit()
	v := dir.Cross(u).Unit()
	// Emit caps with winding opposite to the side wall edges so shared
	// welded perimeter edges always run in opposite directions.
	m.addDiscN(p0, dir.Neg(), u, v.Neg(), rad, segs)
	m.addDiscN(p1, dir, u, v, rad, segs)
}

// addBlendNode appends a smooth low-poly cast fillet sphere at a truss
// junction so intersecting trellis tubes flow organically like welded
// exhaust-mandrel header joints rather than sharp mitred cuts.
func (m *meshBatch) addBlendNode(center maths.Vec, rad float64) {
	if m.frame != nil && rad >= cageThin {
		m.frame.Pipes = append(m.frame.Pipes, weldment.Pipe{From: center, To: center, Radius: .82 * rad, Metal: m.metal})
		return
	}
	const rings, segs = 4, 8
	for ri := range rings {
		p0 := -math.Pi/2 + math.Pi*float64(ri)/rings
		p1 := -math.Pi/2 + math.Pi*float64(ri+1)/rings
		r0, y0 := rad*math.Cos(p0), rad*math.Sin(p0)
		r1, y1 := rad*math.Cos(p1), rad*math.Sin(p1)
		for si := range segs {
			t0 := fullTurn * float64(si) / segs
			t1 := fullTurn * float64(si+1) / segs
			a := center.Add(maths.V(r0*math.Cos(t0), y0, r0*math.Sin(t0)))
			b := center.Add(maths.V(r0*math.Cos(t1), y0, r0*math.Sin(t1)))
			c := center.Add(maths.V(r1*math.Cos(t1), y1, r1*math.Sin(t1)))
			d := center.Add(maths.V(r1*math.Cos(t0), y1, r1*math.Sin(t0)))
			if ri == 0 {
				n := a.Add(c).Add(d).Scale(1.0 / 3.0).Sub(center).Unit()
				m.addTriN(a, c, d, n)
			} else if ri == rings-1 {
				n := a.Add(b).Add(c).Scale(1.0 / 3.0).Sub(center).Unit()
				m.addTriN(a, b, c, n)
			} else {
				n := a.Add(b).Add(c).Add(d).Scale(0.25).Sub(center).Unit()
				m.addTriN(a, b, c, n)
				m.addTriN(a, c, d, n)
			}
		}
	}
}

// trellisCage builds an ancient, battle-worn, enchanted exoskeleton wrapping
// the Alfa-proportioned titanium inner hull: mandrel-blended oxidized titanium
// trellis junctions, Warhammer-inspired prow ram encrusted with barnacles &
// riveted salvage plates from defeated ships, snagged cables, 2 articulated
// Canadarms, external buoyancy tanks, and a heavily weathered moored ~16.5 m
// research shuttle for skyscraper scale. Her searchlights are in the recipe.
func (b *showcaseBuild) trellisCage(t trellisSpec) {
	// Battle-worn abyssal materials — NO pristine glossy red Ducati paint!
	crimsonMat := &thing.Material{Name: "oxidized scarred titanium trellis", Colour: maths.RGB(0.24, 0.25, 0.27), Gloss: 0.22}
	titaniumMat := &thing.Material{Name: "pitted brushed titanium billet", Colour: maths.RGB(0.36, 0.37, 0.38), Gloss: 0.28}
	gunmetalMat := &thing.Material{Name: "dark abyssal armor plate", Colour: maths.RGB(0.11, 0.12, 0.13), Gloss: 0.18}
	brassMat := &thing.Material{Name: "verdigris aged naval bronze", Colour: maths.RGB(0.29, 0.25, 0.15), Gloss: 0.24}
	salvageMat := &thing.Material{Name: "rusted defeated-ship salvage plate", Colour: maths.RGB(0.22, 0.11, 0.08), Gloss: 0.14}
	shuttleWhite := &thing.Material{Name: "weathered moored shuttle hull", Colour: maths.RGB(0.46, 0.47, 0.45), Gloss: 0.18}
	shuttleBlue := &thing.Material{Name: "faded salt-worn shuttle slate", Colour: maths.RGB(0.11, 0.22, 0.28), Gloss: 0.20}
	// under half as bright as the ship's own lamps. Any brighter, and they are
	// loose green dots on the sea over them, 6 to 8 m up
	warmLens := &thing.Material{
		Name:   "shuttle marker lamp",
		Colour: maths.RGB(1.0, 0.85, 0.58),
		Gloss:  0.80,
		Glow:   maths.RGB(1.2, 0.85, 0.40),
	}

	crimson := &meshBatch{mat: crimsonMat}
	titanium := &meshBatch{mat: titaniumMat}
	gunmetal := &meshBatch{mat: gunmetalMat}
	brass := &meshBatch{mat: brassMat}
	salvage := &meshBatch{mat: salvageMat}
	shuttle := &meshBatch{mat: shuttleWhite}
	shuttleTrim := &meshBatch{mat: shuttleBlue}
	rivets := &meshBatch{mat: titaniumMat}
	blanket := &meshBatch{mat: &thing.Material{Name: "quilted white blanket", Colour: maths.RGB(0.62, 0.61, 0.56), Gloss: 0.06,
		// cloth does not rust: it greys and greens
		Texture: weathering.Shell{Clean: maths.RGB(0.66, 0.65, 0.60), Dirty: maths.RGB(0.27, 0.28, 0.22), Seed: t.Seed}}}
	armLens := &meshBatch{mat: &thing.Material{Name: "camera glass", Colour: maths.RGB(0.01, 0.012, 0.02), Gloss: 0.8}}
	marker := &meshBatch{mat: warmLens}

	// The thick pipes of these three melt into one skin. A joint takes the
	// metal of whichever pipe is nearest, so a repair in bronze shows.
	cage := &weldment.Frame{Weld: cageWeld, Cell: cageCell, Dent: cageDent, Seed: t.Seed}
	welds := []*meshBatch{crimson, titanium, brass}
	for i, batch := range welds {
		batch.welded(cage, i)
	}

	// Radius profile following the 81 m Alfa hull with generous open standoff.
	hullRad := func(z float64) float64 {
		if z <= 11.5 {
			return t.Radius
		}
		u := min(max((z-11.5)/27.5, 0), 1)
		return 2.65 + (t.Radius-2.65)*math.Pow(1-u, 1.55)
	}

	// 1. Main Bimota tubular trellis exoskeleton enveloping the inner hull.
	//    Open dorsal slot (angle 62°..118°) lets the sail & porcupine rise cleanly.
	const segs = 8
	ringPts := make([][]maths.Vec, t.Bays+1)
	for bi := 0; bi <= t.Bays; bi++ {
		z := t.StartZ + (t.EndZ-t.StartZ)*float64(bi)/float64(t.Bays)
		r := hullRad(z)
		pts := make([]maths.Vec, t.Sides)
		for si := range t.Sides {
			ang := fullTurn * float64(si) / float64(t.Sides)
			// Slightly wider beam than height for bold capital-ship stance.
			pts[si] = astray(maths.V(r*1.08*math.Cos(ang), r*0.96*math.Sin(ang), z), t.Seed)
		}
		ringPts[bi] = pts
	}
	inDorsalSlot := func(ang float64) bool {
		deg := math.Mod(ang*180/math.Pi+360, 360)
		return deg > 62 && deg < 118
	}
	for bi := 0; bi <= t.Bays; bi++ {
		r := hullRad(t.StartZ + (t.EndZ-t.StartZ)*float64(bi)/float64(t.Bays))
		hoopRad := 0.16
		if bi%3 == 0 {
			hoopRad = 0.23
		}
		for si := range t.Sides {
			sj := (si + 1) % t.Sides
			a0 := fullTurn * (float64(si) + 0.5) / float64(t.Sides)
			if inDorsalSlot(a0) || t.over(ringPts[bi][si], ringPts[bi][sj]) {
				continue
			}
			target := crimson
			if bi%3 == 0 {
				target = titanium
			}
			target.addStrut(ringPts[bi][si], ringPts[bi][sj], hoopRad, segs)
		}
		_ = r
	}
	for bi := 0; bi < t.Bays; bi++ {
		for si := range t.Sides {
			a := fullTurn * float64(si) / float64(t.Sides)
			if inDorsalSlot(a) || t.over(ringPts[bi][si], ringPts[bi+1][si]) {
				continue
			}
			// Longitudinal chord rail
			crimson.addStrut(ringPts[bi][si], ringPts[bi+1][si], 0.19, segs)
			// Skip diagonal across dorsal slot
			sj := (si + 1) % t.Sides
			amid := fullTurn * (float64(si) + 0.5) / float64(t.Sides)
			if inDorsalSlot(amid) || t.over(ringPts[bi][si], ringPts[bi][sj]) {
				continue
			}
			// Alternating Warren diagonal truss members + welded mandrel blend nodes
			if (bi+si)%2 == 0 {
				crimson.addStrut(ringPts[bi][si], ringPts[bi+1][sj], 0.135, segs)
			} else {
				crimson.addStrut(ringPts[bi][sj], ringPts[bi+1][si], 0.135, segs)
			}
			crimson.addBlendNode(ringPts[bi][si], 0.30)
		}
	}

	t.footing(ringPts, titanium)

	// Scatter bolted salvage plates (mismatched rusted hull fragments from
	// ships Architeuthis defeated in battle) & snagged sagging cables.
	for _, sp := range []struct {
		pos  maths.Vec
		size maths.Vec
	}{
		{maths.V(7.45, -1.2, -22.5), maths.V(0.28, 2.2, 4.1)},
		{maths.V(-7.42, 0.6, -15.5), maths.V(0.26, 1.9, 3.8)},
		{maths.V(7.15, 2.1, -6.5), maths.V(0.24, 1.6, 3.2)},
		{maths.V(-6.85, -2.4, 8.5), maths.V(0.28, 2.0, 3.6)},
		{maths.V(6.85, -3.2, -41.5), maths.V(0.30, 2.2, 4.2)},
		{maths.V(-6.85, -3.0, -42.5), maths.V(0.30, 2.1, 4.0)},
	} {
		corner := func(y, z float64) maths.Vec {
			return sp.pos.Add(maths.V(0, y*sp.size.Y/2, z*sp.size.Z/2))
		}
		salvage.addWornPlate(rivets, wornPlate{a: corner(-1, -1), b: corner(-1, 1), c: corner(1, 1.1), d: corner(.8, -1),
			out: maths.V(sp.pos.X, 0, 0), thick: .09, torn: .3, seed: t.Seed + uint64(1000+math.Round(10*sp.pos.Z)+1000)})
	}
	// Snagged cables sagging between bow prow struts and hull trellis
	for _, side := range []float64{-1, 1} {
		cA := maths.V(side*8.6, 5.2, -34.0)
		cB := maths.V(side*7.8, 1.8, -40.5)
		cC := maths.V(side*6.6, -0.4, -45.5)
		gunmetal.addStrut(cA, cB, 0.085, 6)
		gunmetal.addStrut(cB, cC, 0.085, 6)
	}

	// 2. Open-windowed armor belt & billet titanium shoulder plates
	//    Pinned selectively to bays so the Alfa titanium inner hull gleams through.
	for bi := range t.Bays {
		if bi%2 != 0 || bi >= t.Bays-1 {
			continue
		}
		for _, si := range []int{0, 1, 5, 6, 7, 11} {
			if si >= t.Sides {
				continue
			}
			sj := (si + 1) % t.Sides
			a := ringPts[bi][si]
			b := ringPts[bi][sj]
			c := ringPts[bi+1][sj]
			d := ringPts[bi+1][si]
			// Slightly inset inside outer chords with gap so trellis frames every plate.
			ctr := a.Add(b).Add(c).Add(d).Scale(0.25)
			shrink := func(p maths.Vec) maths.Vec { return ctr.Add(p.Sub(ctr).Scale(0.76)) }
			out := maths.V(ctr.X, ctr.Y, 0).Unit()
			lost := noise.Hash2(t.Seed+3, int64(bi), int64(si))
			if cageBitten(ctr) || lost < .10 || t.over(a, b, c, d) {
				continue // gone, and nobody ever made another
			}
			batch, torn := gunmetal, 0.0
			if lost > .62 {
				torn = .25 + .45*noise.Hash2(t.Seed+4, int64(bi), int64(si))
			} else if lost > .52 {
				batch = salvage // cut from some other ship
			}
			batch.addWornPlate(rivets, wornPlate{a: shrink(a), b: shrink(b), c: shrink(c), d: shrink(d),
				out: out, thick: .11, torn: torn, seed: t.Seed + uint64(97*bi+si)})
			// Thin brass rivet strip on port/starboard upper belt
			if torn == 0 && (si == 0 || si == 5 || si == 6 || si == 11) {
				brass.addStrut(shrink(a), shrink(d), 0.08, 6)
			}
		}
	}

	// 3. Enormous Warhammer-inspired Bow Prow / Ram Trellis Structure
	//    Juts 20 m forward of the 11.2 m clear-glass sphere (z = -27.5 .. -57.5)
	//    while flanking it WIDE on port/starboard outriggers so the sphere stays unobstructed.
	for _, side := range []float64{-1, 1} {
		// Upper & lower outrigger shoulder frames clearing the 5.6 m glass sphere
		s0Top := maths.V(side*6.8, 5.2, -27.5)
		s1Top := maths.V(side*8.6, 5.6, -34.0)
		s2Top := maths.V(side*6.4, 7.6, -44.5)
		s3Top := maths.V(side*2.1, 8.8, -53.5)

		s0Mid := maths.V(side*7.8, 0.2, -27.5)
		s1Mid := maths.V(side*9.2, 0.0, -34.0)
		s2Mid := maths.V(side*6.6, 0.4, -45.5)
		s3Mid := maths.V(side*1.8, 0.6, -55.5)

		s0Bot := maths.V(side*6.4, -5.0, -27.5)
		s1Bot := maths.V(side*8.2, -5.2, -34.0)
		s2Bot := maths.V(side*5.2, -5.6, -46.0)
		s3Bot := maths.V(side*1.2, -6.2, -57.0)

		top := []maths.Vec{s0Top, s1Top, s2Top, s3Top}
		mid := []maths.Vec{s0Mid, s1Mid, s2Mid, s3Mid}
		bot := []maths.Vec{s0Bot, s1Bot, s2Bot, s3Bot}

		for i := range 3 {
			crimson.addStrut(top[i], top[i+1], 0.28, segs)
			crimson.addStrut(mid[i], mid[i+1], 0.26, segs)
			titanium.addStrut(bot[i], bot[i+1], 0.30, segs)

			// Vertical + diagonal Bimota triangles
			crimson.addStrut(top[i], mid[i], 0.20, segs)
			crimson.addStrut(mid[i], bot[i], 0.22, segs)
			crimson.addStrut(top[i], mid[i+1], 0.16, segs)
			crimson.addStrut(mid[i], bot[i+1], 0.16, segs)
			titanium.addStrut(top[i+1], mid[i], 0.15, segs)
			brass.addStrut(mid[i+1], bot[i], 0.15, segs)
		}
		// Final prow ridge vertical posts + welded blend nodes at every prow corner
		brass.addStrut(top[3], mid[3], 0.28, segs)
		brass.addStrut(mid[3], bot[3], 0.30, segs)
		for i := range 4 {
			crimson.addBlendNode(top[i], 0.38)
			crimson.addBlendNode(mid[i], 0.38)
			brass.addBlendNode(bot[i], 0.40)
		}
		brass.addBlendNode(top[3], 0.40)
		brass.addBlendNode(mid[3], 0.40)
		brass.addBlendNode(bot[3], 0.42)

		// Warhammer-style steep crimson armored prow cheek plates (lower ram wedge only,
		// split cleanly into two flat non-twisted quads between vertical truss posts).
		out := maths.V(side, 0, -.3)
		crimson.addWornPlate(rivets, wornPlate{a: mid[1], b: mid[2], c: bot[2], d: bot[1],
			out: out, thick: .20, seed: t.Seed + uint64(900+10*side)})
		crimson.addWornPlate(rivets, wornPlate{a: mid[2], b: mid[3], c: bot[3], d: bot[2],
			out: out, thick: .20, torn: .34 * max(0, side), seed: t.Seed + uint64(901+10*side)})
		// Additional triangular fill tying the rear lower cheek cleanly into the brass post
		// Raised brass cathedral ribs across the prow cheek
		brass.addStrut(mid[1].Add(maths.V(side*0.18, 0, 0)), bot[1].Add(maths.V(side*0.18, 0, 0)), 0.14, 6)
		brass.addStrut(mid[2].Add(maths.V(side*0.18, 0, 0)), bot[2].Add(maths.V(side*0.18, 0, 0)), 0.14, 6)
		brass.addStrut(mid[1].Add(maths.V(side*0.18, 0, 0)), mid[2].Add(maths.V(side*0.18, 0, 0)), 0.15, 6)
		brass.addStrut(mid[2].Add(maths.V(side*0.18, 0, 0)), mid[3].Add(maths.V(side*0.18, 0, 0)), 0.15, 6)
		brass.addStrut(bot[1].Add(maths.V(side*0.18, 0, 0)), bot[2].Add(maths.V(side*0.18, 0, 0)), 0.16, 6)
		brass.addStrut(bot[2].Add(maths.V(side*0.18, 0, 0)), bot[3].Add(maths.V(side*0.18, 0, 0)), 0.16, 6)

		// Swept forward hydrofoil dive wings mounted on the mid bow trellis
		wA := maths.V(side*9.1, -1.2, -33.0)
		wB := maths.V(side*16.8, -1.6, -37.2)
		wC := maths.V(side*16.4, -1.6, -40.2)
		wD := maths.V(side*8.6, -1.2, -38.8)
		gunmetal.addPlate(wA, wB, wC, wD, 0.38)
		brass.addStrut(wA, wB, 0.16, 6)
		crimson.addStrut(maths.V(side*8.4, -5.0, -34.0), maths.V(side*13.8, -1.7, -36.8), 0.18, 6)
	}

	// Cross-braced bow prow nose spine & monumental keel ram blade (z = -50 .. -59.5)
	brass.addStrut(maths.V(-2.1, 8.8, -53.5), maths.V(2.1, 8.8, -53.5), 0.28, segs)
	brass.addStrut(maths.V(-1.8, 0.6, -55.5), maths.V(1.8, 0.6, -55.5), 0.28, segs)
	brass.addStrut(maths.V(-1.2, -6.2, -57.0), maths.V(1.2, -6.2, -57.0), 0.32, segs)
	// Center keel ram blade + blended nose tip sphere
	ramTip := maths.V(0, -5.8, -59.8)
	brass.addStrut(maths.V(-1.2, -6.2, -57.0), ramTip, 0.30, 8)
	brass.addStrut(maths.V(1.2, -6.2, -57.0), ramTip, 0.30, 8)
	brass.addStrut(maths.V(0, -2.8, -54.5), ramTip, 0.26, 8)
	brass.addBlendNode(ramTip, 0.40)
	brass.addBlendNode(maths.V(0, -2.8, -54.5), 0.34)
	crimson.addPlate(
		maths.V(0, -2.8, -54.5),
		maths.V(0, -6.2, -57.0),
		maths.V(0, -6.0, -59.5),
		maths.V(0, -4.4, -57.8),
		0.36,
	)

	// Upper bow arch braced solidly into the prow ridges, bow trellis shoulders,
	// and the forward slope of the Alfa sail (no floating members or open cuts).
	archApex := maths.V(0, 10.6, -48.5)
	archMid := maths.V(0, 9.6, -34.0)
	sailAnchor := maths.V(0, 7.6, -19.2)
	crimson.addStrut(maths.V(-2.1, 8.8, -53.5), archApex, 0.26, segs)
	crimson.addStrut(maths.V(2.1, 8.8, -53.5), archApex, 0.26, segs)
	titanium.addStrut(archApex, archMid, 0.24, segs)
	titanium.addStrut(archMid, sailAnchor, 0.24, segs)
	crimson.addStrut(archMid, maths.V(-8.6, 5.6, -34.0), 0.18, segs)
	crimson.addStrut(archMid, maths.V(8.6, 5.6, -34.0), 0.18, segs)
	brass.addStrut(archMid, maths.V(0, 7.2, -34.0), 0.16, segs)
	brass.addStrut(maths.V(-6.8, 5.2, -27.5), maths.V(0, 7.2, -34.0), 0.14, segs)
	brass.addStrut(maths.V(6.8, 5.2, -27.5), maths.V(0, 7.2, -34.0), 0.14, segs)
	crimson.addBlendNode(archApex, 0.36)
	titanium.addBlendNode(archMid, 0.34)
	brass.addBlendNode(maths.V(0, 7.2, -34.0), 0.28)

	// 5. Two Canadarms, one reaching forward to starboard and one aft to port.
	arms := armLooks{blanket: blanket, housing: titanium, dark: gunmetal, lens: armLens}
	arms.canadarm(maths.V(8.2, 4.4, -13.5), maths.V(14.6, 11.2, -16.6), maths.V(18.4, 6.2, -23.2),
		maths.V(-.35, -.80, -.25), t.Seed+50)
	arms.canadarm(maths.V(-8.2, 4.2, 3.5), maths.V(-14.4, 9.6, 8.0), maths.V(-18.6, 4.8, 14.0),
		maths.V(-.5, -.5, .6), t.Seed+60)

	// 6. Moored smaller research ship / shuttle docked alongside starboard
	//    (~16.5 m long vessel moored directly to the trellis gantry for skyscraper scale!)
	sc := maths.V(14.8, -1.8, -3.5)
	// Mooring gantry trusses tying shuttle solidly to Architeuthis's trellis
	for _, dz := range []float64{-4.2, 4.2} {
		hullAnchor := maths.V(7.5, -1.8, sc.Z+dz)
		shuttleAnchor := maths.V(sc.X-2.0, sc.Y, sc.Z+dz)
		titanium.addStrut(hullAnchor, shuttleAnchor, 0.22, 8)
		crimson.addStrut(hullAnchor.Add(maths.V(0, 2.2, 0)), shuttleAnchor.Add(maths.V(0, 0.6, 0)), 0.14, 8)
		brass.addDrum(shuttleAnchor.Add(maths.V(-0.35, 0, 0)), shuttleAnchor.Add(maths.V(0.35, 0, 0)), 0.45, 40)
	}
	// Shuttle fuselage, sail, wings, bow dome, twin thrusters, marker lamps
	shuttle.addDrum(sc.Add(maths.V(0, 0, -6.2)), sc.Add(maths.V(0, 0, 5.2)), 1.95, 40)
	shuttleTrim.addDrum(sc.Add(maths.V(0, 0, -8.0)), sc.Add(maths.V(0, 0, -6.2)), 1.45, 40)
	shuttleTrim.addBoxAt(sc.Add(maths.V(0, 2.15, -1.2)), maths.V(1.1, 1.9, 4.2))
	shuttle.addBoxAt(sc.Add(maths.V(0, -0.2, 0.6)), maths.V(6.6, 0.32, 3.2))
	// Twin stern thruster pods
	for _, side := range []float64{-1, 1} {
		gunmetal.addDrum(sc.Add(maths.V(side*2.1, -0.3, 4.8)), sc.Add(maths.V(side*2.1, -0.3, 6.8)), 0.62, 40)
		marker.addDiscN(sc.Add(maths.V(side*1.5, 0.3, -8.05)), maths.V(0, 0, -1), maths.XAxis, maths.YAxis, 0.26, 40)
	}
	marker.addDiscN(sc.Add(maths.V(0, 2.8, -3.32)), maths.V(0, 0, -1), maths.XAxis, maths.YAxis, 0.22, 40)

	// 7. External buoyancy/ballast manifolds strapped along lower flanks
	for _, side := range []float64{-1, 1} {
		for _, dz := range []float64{-14.0, -4.0, 6.0} {
			gunmetal.addDrum(maths.V(side*6.6, -4.6, dz-3.2), maths.V(side*6.6, -4.6, dz+3.2), 0.78, 40)
			brass.addDrum(maths.V(side*6.6, -4.6, dz-1.6), maths.V(side*6.6, -4.6, dz-1.2), 0.86, 40)
			brass.addDrum(maths.V(side*6.6, -4.6, dz+1.2), maths.V(side*6.6, -4.6, dz+1.6), 0.86, 40)
		}
	}

	if err := melted(*cage, welds); err != nil {
		b.trouble = err
		return
	}
	// Emit all batched meshes into b.object.native.
	for _, batch := range []*meshBatch{crimson, titanium, gunmetal, brass, salvage, rivets, blanket, armLens, shuttle, shuttleTrim, marker} {
		if len(batch.faces) == 0 {
			continue
		}
		mesh, err := shape.NewSurfaceMesh(batch.verts, batch.faces, batch.norms)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape:    mesh,
			Material: batch.mat,
			Motion:   thing.Still(maths.Local()),
		})
	}
}
