package manufacture

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// porcupineSpec validates a 1:1 radially coupled sensor-bay capsule shell:
// barrel length, capsule radius, axial rings, circumferential cells, and seed.
type porcupineSpec struct {
	Length float64
	Radius float64
	Rings  int
	Around int
	Seed   uint64
}

// checkPorcupine validates a porcupine-shell part and fills its defaults.
// Size is [length, radius, _] in metres; Count is the ring count (default 48)
// and Crowding, rounded, is the cells around (default 64). Out-of-range counts
// are errors.
func checkPorcupine(spec vehiclePartSpec) (porcupineSpec, error) {
	length, radius := spec.Size[0], spec.Size[1]
	if !vehicleDims(length, radius) {
		return porcupineSpec{}, fmt.Errorf("porcupine-shell requires positive size [length, radius, _]")
	}
	rings := spec.Count
	if rings == 0 {
		rings = 48
	}
	if rings < 4 || rings > 180 {
		return porcupineSpec{}, fmt.Errorf("porcupine-shell ring count %d outside [4, 180]", rings)
	}
	around := int(math.Round(spec.Crowding))
	if around == 0 {
		around = 64
	}
	if around < 8 || around > 200 {
		return porcupineSpec{}, fmt.Errorf("porcupine-shell around count %d outside [8, 200]", around)
	}
	seed := spec.Seed
	if seed == 0 {
		seed = 100001
	}
	return porcupineSpec{Length: length, Radius: radius, Rings: rings, Around: around, Seed: seed}, nil
}

// addTriN appends one triangle with explicit outward/inward vertex normal n.
func (m *meshBatch) addTriN(a, b, c, n maths.Vec) {
	base := len(m.verts)
	m.verts = append(m.verts, a, b, c)
	m.norms = append(m.norms, n, n, n)
	m.faces = append(m.faces, [3]int{base, base + 1, base + 2})
}

// addDiscN appends a small regular polygon (oriented perpendicular to n) at center.
func (m *meshBatch) addDiscN(center, n, right, up maths.Vec, rad float64, sides int) {
	var pts []maths.Vec
	for k := range sides {
		ang := fullTurn * float64(k) / float64(sides)
		pts = append(pts, center.Add(right.Scale(rad*math.Cos(ang))).Add(up.Scale(rad*math.Sin(ang))))
	}
	for k := 1; k < sides-1; k++ {
		m.addTriN(pts[0], pts[k], pts[k+1], n)
	}
}

// porcupineShell lines the entire 10 m lozenge "Porcupine" sensor bay interior
// edge-to-edge with our unified alternating △/▽ triangular panels (3 distressed
// brass corner bolts + 3 larger R/G/B corner tubes + 1 smaller center
// warm-amber-to-hot-blue tube) batched into compact BVH trees using
// evalPorcupineArrayRig so thousands of curved addressable cells render fast
// on Metal.
//
// It retains steel ribs, J-hooks + draped cables, low 2400 K foot
// Edison lamps, and unwrapped mottled harbor-seal hides.
func (b *showcaseBuild) porcupineShell(p porcupineSpec) {
	halfLen := p.Length * 0.5
	r := p.Radius

	// Strictly matte materials (Gloss 0.0–0.02) except satin steel ribs.
	iron := &thing.Material{Name: "porcupine matte iron", Colour: maths.RGB(0.055, 0.060, 0.068), Gloss: 0.01}
	steelRib := &thing.Material{Name: "porcupine satin steel rib", Colour: maths.RGB(0.32, 0.34, 0.38), Gloss: 0.14}
	agedCopper := &thing.Material{Name: "porcupine matte copper", Colour: maths.RGB(0.38, 0.21, 0.11), Gloss: 0.02}
	rubberCable := &thing.Material{Name: "porcupine matte cable", Colour: maths.RGB(0.045, 0.048, 0.052), Gloss: 0.0}
	edisonGlow := &thing.Material{Name: "porcupine edison foot", Colour: maths.RGB(1.0, 0.72, 0.34), Glow: maths.RGB(6.2, 3.1, 0.95)}

	// Unwrapped harbor seal (Phoca vitulina) pelts: completely matte fur.
	sealLight := &thing.Material{Name: "seal hide silver grey", Colour: maths.RGB(0.30, 0.31, 0.32), Gloss: 0.0}
	sealTaupe := &thing.Material{Name: "seal hide warm taupe", Colour: maths.RGB(0.25, 0.22, 0.19), Gloss: 0.0}
	sealSpot := &thing.Material{Name: "seal hide dark spot", Colour: maths.RGB(0.09, 0.09, 0.10), Gloss: 0.0}
	sealSeam := &thing.Material{Name: "seal hide leather seam", Colour: maths.RGB(0.06, 0.045, 0.03), Gloss: 0.0}

	// Batched tessellated panel & emitter buckets matching porcupine_array.go.
	plateBatch := &meshBatch{mat: &thing.Material{Name: "pshell matte iron plate", Colour: maths.RGB(0.075, 0.078, 0.085), Gloss: 0.02}}
	boltBatch := &meshBatch{mat: &thing.Material{Name: "pshell worn brass bolt", Colour: maths.RGB(0.38, 0.27, 0.12), Gloss: 0.05}}
	cageBatch := &meshBatch{mat: &thing.Material{Name: "pshell weathered cage rim", Colour: maths.RGB(0.30, 0.32, 0.35), Gloss: 0.08}}

	mkBuckets := func(prefix string, col, glow func(int) maths.Light) [4]*meshBatch {
		var out [4]*meshBatch
		for lvl := range 4 {
			out[lvl] = &meshBatch{
				mat: &thing.Material{
					Name: fmt.Sprintf("%s-%d", prefix, lvl), Colour: col(lvl), Glow: glow(lvl), Gloss: 0.0,
				},
			}
		}
		return out
	}
	rBuckets := mkBuckets("pshell-r",
		func(l int) maths.Light { return maths.RGB(0.16+0.26*float64(l), 0.03, 0.02) },
		func(l int) maths.Light {
			if l == 0 {
				return maths.RGB(0.012, 0.004, 0.004)
			}
			return maths.RGB(0.95*float64(l)*1.15, 0.08*float64(l), 0.05*float64(l))
		},
	)
	gBuckets := mkBuckets("pshell-g",
		func(l int) maths.Light { return maths.RGB(0.03, 0.16+0.26*float64(l), 0.08) },
		func(l int) maths.Light {
			if l == 0 {
				return maths.RGB(0.004, 0.015, 0.008)
			}
			return maths.RGB(0.06*float64(l), 0.85*float64(l)*1.1, 0.25*float64(l))
		},
	)
	bBuckets := mkBuckets("pshell-b",
		func(l int) maths.Light { return maths.RGB(0.03, 0.08+0.12*float64(l), 0.18+0.26*float64(l)) },
		func(l int) maths.Light {
			if l == 0 {
				return maths.RGB(0.006, 0.010, 0.026)
			}
			return maths.RGB(0.06*float64(l), 0.35*float64(l), 1.0*float64(l)*1.15)
		},
	)
	wCols := [4]maths.Light{
		maths.RGB(0.12, 0.07, 0.03),
		maths.RGB(1.0, 0.50, 0.16),
		maths.RGB(1.0, 0.72, 0.34),
		maths.RGB(0.68, 0.88, 1.0),
	}
	wGlows := [4]maths.Light{
		maths.RGB(0.03, 0.014, 0.005),
		maths.RGB(0.70, 0.30, 0.08),
		maths.RGB(1.7, 1.05, 0.40),
		maths.RGB(2.4, 3.0, 4.0),
	}
	wBuckets := mkBuckets("pshell-w", func(l int) maths.Light { return wCols[l] }, func(l int) maths.Light { return wGlows[l] })

	// Helper: stamp one unified triangular panel (plate + 3 brass bolts +
	// 3 larger R/G/B corner tubes + 1 smaller W center tube) oriented inward.
	stampPanel := func(v0, v1, v2, inward maths.Vec, u, v float64) {
		center := v0.Add(v1).Add(v2).Scale(1.0 / 3.0)
		// Slight inset so dark frame seams remain visible between adjacent triangles.
		p0 := center.Add(v0.Sub(center).Scale(0.95))
		p1 := center.Add(v1.Sub(center).Scale(0.95))
		p2 := center.Add(v2.Sub(center).Scale(0.95))
		plateBatch.addTriN(p0, p1, p2, inward)

		up := maths.YAxis
		if math.Abs(inward.Dot(up)) > 0.92 {
			up = maths.XAxis
		}
		right := up.Cross(inward).Unit()
		orthoUp := inward.Cross(right).Unit()

		rig := evalPorcupineArrayRig(u, v, 0.0)
		corners := [3]maths.Vec{p0, p1, p2}
		buckets := [3]*meshBatch{
			rBuckets[quantizeLevel(rig.R)],
			gBuckets[quantizeLevel(rig.G)],
			bBuckets[quantizeLevel(rig.B)],
		}
		for k := range 3 {
			// Corner distressed brass mounting bolt.
			boltPos := center.Add(corners[k].Sub(center).Scale(0.80)).Add(inward.Scale(0.012))
			boltBatch.addDiscN(boltPos, inward, right, orthoUp, 0.010, 6)
			// Larger corner R/G/B vacuum-tube face + cage ring silhouette.
			tubePos := center.Add(corners[k].Sub(center).Scale(0.46)).Add(inward.Scale(0.022))
			cageBatch.addDiscN(tubePos.Add(inward.Scale(-0.004)), inward, right, orthoUp, 0.027, 8)
			buckets[k].addDiscN(tubePos, inward, right, orthoUp, 0.020, 8)
		}
		// Smaller central warm-amber -> hot-blue tube.
		cPos := center.Add(inward.Scale(0.020))
		cageBatch.addDiscN(cPos.Add(inward.Scale(-0.004)), inward, right, orthoUp, 0.019, 8)
		wBuckets[quantizeLevel(rig.W)].addDiscN(cPos, inward, right, orthoUp, 0.014, 8)
	}

	// Tessellate the entire barrel with alternating △/▽ triangular panels.
	rings := p.Rings
	around := p.Around
	for ri := range rings {
		z0 := -halfLen + p.Length*float64(ri)/float64(rings)
		z1 := -halfLen + p.Length*float64(ri+1)/float64(rings)
		v := (float64(ri) + 0.5) / float64(rings)
		for ai := range around {
			t0 := fullTurn * float64(ai) / float64(around)
			t1 := fullTurn * float64(ai+1) / float64(around)
			tm := 0.5 * (t0 + t1)
			if math.Sin(tm) < -0.58 {
				continue
			}
			u := (float64(ai) + 0.5) / float64(around)
			a0 := maths.V(r*math.Cos(t0), r*math.Sin(t0), z0)
			a1 := maths.V(r*math.Cos(t1), r*math.Sin(t1), z0)
			b0 := maths.V(r*math.Cos(t0), r*math.Sin(t0), z1)
			b1 := maths.V(r*math.Cos(t1), r*math.Sin(t1), z1)
			inward := maths.V(-math.Cos(tm), -math.Sin(tm), 0)
			stampPanel(a0, a1, b0, inward, u, v)
			stampPanel(a1, b1, b0, inward, u, v)
		}
	}

	// Tessellate BOTH hemispherical endcaps with alternating △/▽ panels.
	for _, endSign := range []float64{-1, 1} {
		capCenter := maths.V(0, 0, endSign*halfLen)
		const latSteps = 10
		for li := range latSteps {
			p0 := (math.Pi * 0.46) * float64(li) / float64(latSteps)
			p1 := (math.Pi * 0.46) * float64(li+1) / float64(latSteps)
			pm := 0.5 * (p0 + p1)
			r0, z0 := r*math.Cos(p0), endSign*r*math.Sin(p0)
			r1, z1 := r*math.Cos(p1), endSign*r*math.Sin(p1)
			segs := max(12, int(math.Round(float64(around)*math.Cos(pm))))
			v := 0.5 + 0.42*endSign*(float64(li)+0.5)/float64(latSteps)
			for ai := range segs {
				t0 := fullTurn * float64(ai) / float64(segs)
				t1 := fullTurn * float64(ai+1) / float64(segs)
				a0 := capCenter.Add(maths.V(r0*math.Cos(t0), r0*math.Sin(t0), z0))
				a1 := capCenter.Add(maths.V(r0*math.Cos(t1), r0*math.Sin(t1), z0))
				b0 := capCenter.Add(maths.V(r1*math.Cos(t0), r1*math.Sin(t0), z1))
				b1 := capCenter.Add(maths.V(r1*math.Cos(t1), r1*math.Sin(t1), z1))
				inward := capCenter.Sub(a0.Add(b1).Scale(0.5)).Unit()
				u := (float64(ai) + 0.5) / float64(segs)
				stampPanel(a0, a1, b0, inward, u, v)
				stampPanel(a1, b1, b0, inward, u, v)
			}
		}
	}

	// Emit all batched panel/emitter meshes into b.object.native.
	all := make([]*meshBatch, 0, 20)
	all = append(all, plateBatch, boltBatch, cageBatch)
	for _, group := range [4][4]*meshBatch{rBuckets, gBuckets, bBuckets, wBuckets} {
		for _, batch := range group {
			all = append(all, batch)
		}
	}
	for _, batch := range all {
		if len(batch.faces) == 0 {
			continue
		}
		mesh, err := shape.NewSurfaceMesh(batch.verts, batch.faces, batch.norms)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape: mesh, Material: batch.mat, Motion: thing.Still(maths.Local()),
		})
	}

	// Outer sealed shell, endcap bulkheads, and lower deck skirt.
	shellMesh, err := (mechanismSolid{Kind: "ring", Radius: r + 0.16, Bore: r + 0.04, Length: p.Length + 0.6}).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	b.object.native = append(b.object.native, thing.Thing{
		Shape: shellMesh, Material: iron, Motion: thing.Still(maths.Local()),
	})
	endCapMesh, err := (mechanismSolid{Kind: "cylinder", Radius: r + 0.14, Length: 0.22}).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	for _, endSign := range []float64{-1, 1} {
		b.object.native = append(b.object.native, thing.Thing{
			Shape: endCapMesh, Material: iron,
			Motion: thing.Still(engineFrameAt(maths.V(0, 0, endSign*(halfLen+r*0.92)))),
		})
	}
	floorSkirtMesh, err := boxShape(r*2.15, 0.30, p.Length+r*2.0).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	b.object.native = append(b.object.native, thing.Thing{
		Shape: floorSkirtMesh, Material: iron,
		Motion: thing.Still(engineFrameAt(maths.V(0, -1.68, 0))),
	})

	// Unwrapped harbor-seal hides laid across the floor grating island.
	hideRng := rand.New(rand.NewPCG(p.Seed, 888))
	peltTorsoMesh, err := boxShape(0.68, 0.022, 0.92).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	peltShoulderMesh, err := boxShape(0.50, 0.021, 0.36).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	peltTailMesh, err := boxShape(0.30, 0.021, 0.34).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	flipperMesh, err := boxShape(0.24, 0.019, 0.16).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	spotMesh, err := boxShape(0.085, 0.008, 0.125).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	seamMeshZ, err := boxShape(0.022, 0.024, 8.2).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	for _, pl := range []struct {
		x, z, yaw float64
		mat       *thing.Material
	}{
		{-0.76, -2.05, 0.08, sealLight}, {0.02, -2.15, -0.05, sealTaupe}, {0.78, -1.95, -0.09, sealLight},
		{-0.78, 0.05, -0.06, sealTaupe}, {0.0, -0.10, 0.04, sealLight}, {0.76, 0.15, 0.07, sealTaupe},
		{-0.74, 2.05, 0.06, sealLight}, {0.04, 2.15, -0.03, sealTaupe}, {0.76, 2.05, -0.08, sealLight},
	} {
		yaw := maths.Rotation(maths.YAxis, pl.yaw)
		put := func(mesh shape.Shape, lx, ly, lz float64, mat *thing.Material, scale float64) {
			pos := maths.V(pl.x, -1.385+ly, pl.z).Add(yaw.Out(maths.V(lx, 0, lz)))
			b.object.native = append(b.object.native, thing.Thing{
				Shape: mesh, Material: mat, Motion: thing.Still(maths.NewSubspace(pos, yaw, scale)),
			})
		}
		put(peltTorsoMesh, 0, 0, 0, pl.mat, 1)
		put(peltShoulderMesh, 0, -0.001, -0.58, pl.mat, 1)
		put(peltTailMesh, 0, -0.001, 0.56, pl.mat, 1)
		put(flipperMesh, -0.38, -0.002, -0.32, pl.mat, 1)
		put(flipperMesh, 0.38, -0.002, -0.32, pl.mat, 1)
		put(flipperMesh, -0.22, -0.002, 0.68, pl.mat, 0.78)
		put(flipperMesh, 0.22, -0.002, 0.68, pl.mat, 0.78)
		for range 16 {
			put(spotMesh, (hideRng.Float64()-0.5)*0.56, 0.014, (hideRng.Float64()-0.5)*0.92, sealSpot, 0.55+hideRng.Float64()*0.75)
		}
	}
	for _, sx := range []float64{-0.39, 0.39} {
		b.object.native = append(b.object.native, thing.Thing{
			Shape: seamMeshZ, Material: sealSeam, Motion: thing.Still(engineFrameAt(maths.V(sx, -1.388, 0))),
		})
	}

	// Structural satin steel ribs + parallel matte copper & braided cable rings.
	ribMesh, err := (mechanismSolid{Kind: "ring", Radius: r + 0.06, Bore: r - 0.16, Length: 0.13}).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	conduitRingMesh, err := (mechanismSolid{Kind: "ring", Radius: r - 0.04, Bore: r - 0.082, Length: 0.042}).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	for i := range 7 {
		z := -halfLen + p.Length*float64(i)/6.0
		b.object.native = append(b.object.native,
			thing.Thing{Shape: ribMesh, Material: steelRib, Motion: thing.Still(engineFrameAt(maths.V(0, 0, z)))},
			thing.Thing{Shape: conduitRingMesh, Material: agedCopper, Motion: thing.Still(engineFrameAt(maths.V(0, 0, z+0.12)))},
			thing.Thing{Shape: conduitRingMesh, Material: rubberCable, Motion: thing.Still(engineFrameAt(maths.V(0, 0, z-0.12)))},
		)
	}

	// Stylized cable-holding J-hooks carrying draped heavy braided cables.
	for _, deg := range []float64{22, 52, 78, 102, 128, 158, 198, -18} {
		ang := deg * math.Pi / 180
		inward := maths.V(-math.Cos(ang), -math.Sin(ang), 0)
		baseR := r - 0.12
		var hookPts []maths.Vec
		for i := range 7 {
			z := -halfLen + p.Length*float64(i)/6.0
			wallPt := maths.V(baseR*math.Cos(ang), baseR*math.Sin(ang), z)
			tipPt := wallPt.Add(inward.Scale(0.26))
			lipPt := tipPt.Add(maths.V(0, 0.085, 0))
			b.rod(wallPt, tipPt, 0.022, showcaseDark)
			b.rod(tipPt, lipPt, 0.018, showcaseRubber)
			hookPts = append(hookPts, tipPt.Add(maths.V(0, 0.025, 0)))
		}
		for i := 0; i < len(hookPts)-1; i++ {
			a, c := hookPts[i], hookPts[i+1]
			mid := a.Add(c).Scale(0.5).Add(maths.V(0, -0.14, 0))
			b.rod(a, mid, 0.030, showcaseDark)
			b.rod(mid, c, 0.030, showcaseDark)
			off := maths.V(0, -0.055, 0)
			b.rod(a.Add(off), mid.Add(off), 0.016, showcaseHot)
			b.rod(mid.Add(off), c.Add(off), 0.016, showcaseHot)
		}
	}

	// Dimmer low 2400 K Edison anchor globes tucked along the floor hide edge.
	edisonMesh, err := (mechanismSolid{Kind: "cylinder", Radius: 0.068, Length: 0.12}).skin(b.fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	for _, anchor := range []maths.Vec{
		maths.V(-1.12, -1.32, -2.65), maths.V(1.12, -1.32, -2.65),
		maths.V(-1.18, -1.32, -1.25), maths.V(1.18, -1.32, -1.25),
		maths.V(-1.22, -1.32, 0.45), maths.V(1.22, -1.32, 0.45),
		maths.V(-1.12, -1.32, 2.25), maths.V(1.12, -1.32, 2.25),
	} {
		b.object.native = append(b.object.native, thing.Thing{
			Shape: edisonMesh, Material: edisonGlow, Motion: thing.Still(engineFrameAt(anchor)),
		})
	}
}
