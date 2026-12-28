package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/submarines/architeuthis"
	"github.com/slayer-engine/scrith/maths"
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

// porcupineMost is the most rings, and the most panels round one: enough for the
// hundred thousand panels of the real bay and half as many again.
const porcupineMost = 300

// step is how far it is from one ring of panels to the next.
func (p porcupineSpec) step() float64 { return p.Length / float64(p.Rings) }

// scale is the size of a panel's lamps and bolts against those drawn for a
// step of porcupineStep.
func (p porcupineSpec) scale() float64 { return min(p.step()/porcupineStep, 1) }

const porcupineStep = .1923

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
	if rings < 4 || rings > porcupineMost {
		return porcupineSpec{}, fmt.Errorf("porcupine-shell ring count %d outside [4, %d]", rings, porcupineMost)
	}
	around := int(math.Round(spec.Crowding))
	if around == 0 {
		around = 64
	}
	if around < 8 || around > porcupineMost {
		return porcupineSpec{}, fmt.Errorf("porcupine-shell around count %d outside [8, %d]", around, porcupineMost)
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

// porcupineCell is one panel of the shell: its corners, the way it faces, and its
// place on the contact pattern.
type porcupineCell struct {
	corners [3]maths.Vec
	inward  maths.Vec
	u, v    float64
}

// centre is the middle of the panel.
func (cell porcupineCell) centre() maths.Vec {
	return cell.corners[0].Add(cell.corners[1]).Add(cell.corners[2]).Scale(1.0 / 3.0)
}

// porcupineCells is every panel, in the order that numbers them: the barrel by
// rings, but for the floor, and then the two ends.
func porcupineCells(p porcupineSpec) []porcupineCell {
	var cells []porcupineCell
	halfLen, r := p.Length*0.5, p.Radius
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
			cells = append(cells, porcupineCell{[3]maths.Vec{a0, a1, b0}, inward, u, v})
			cells = append(cells, porcupineCell{[3]maths.Vec{a1, b1, b0}, inward, u, v})
		}
	}

	// Tessellate BOTH hemispherical endcaps with alternating △/▽ panels.
	for _, endSign := range []float64{-1, 1} {
		capCenter := maths.V(0, 0, endSign*halfLen)
		// as deep as the rings of the barrel
		latSteps := max(3, int(math.Round(r*math.Pi*0.46/p.step())))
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
				cells = append(cells, porcupineCell{[3]maths.Vec{a0, a1, b0}, inward, u, v})
				cells = append(cells, porcupineCell{[3]maths.Vec{a1, b1, b0}, inward, u, v})
			}
		}
	}

	return cells
}

// porcupineShell lines the entire 10 m lozenge "Porcupine" sensor bay interior
// edge-to-edge with our unified alternating △/▽ triangular panels (3 distressed
// brass corner bolts + 3 larger R/G/B corner tubes + 1 smaller center
// warm-amber-to-hot-blue tube) batched into compact BVH trees, the lamps
// lit from one rig's table so thousands of addressable cells are made once.
//
// It has titanium ribs and J-hooks with draped cables. Its lamps and the pelts on
// its floor are parts of their own.
func (b *showcaseBuild) porcupineShell(p porcupineSpec) {
	halfLen := p.Length * 0.5
	r := p.Radius

	// Strictly matte materials (Gloss 0.0–0.02) except satin steel ribs.
	iron := &thing.Material{Name: "porcupine matte iron", Colour: maths.RGB(0.055, 0.060, 0.068), Gloss: 0.01}
	steelRib := &thing.Material{Name: "porcupine satin titanium rib", Colour: maths.RGB(0.20, 0.19, 0.18),
		Metal: thing.Titanium(), Gloss: .8, Satin: .45,
		Crinkle: &thing.Crinkle{Size: .006, Slope: .06, Seed: 4}}
	agedCopper := &thing.Material{Name: "porcupine old copper", Colour: maths.RGB(.14, .055, .025),
		Metal: thing.Copper(), Gloss: .85, Satin: .42,
		Film:    &thing.Film{Index: 1.5, Thickness: 1, Absorbs: [3]float64{.14, .22, .30}},
		Crinkle: &thing.Crinkle{Size: .02, Slope: .05, Seed: 6}}
	rubberCable := &thing.Material{Name: "porcupine matte cable", Colour: maths.RGB(0.045, 0.048, 0.052), Gloss: 0.0}

	// The triangular panels, matching porcupine_array.go's.
	panels := newPorcupinePanels(p.scale())

	for _, cell := range porcupineCells(p) {
		panels.stamp(cell.corners, cell.inward, cell.u, cell.v)
	}

	if b.emitPanels(panels); b.trouble != nil {
		return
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
		Motion: thing.Still(engineFrameAt(maths.V(0, -1.98, 0))),
	})

	// Structural satin steel ribs + parallel matte copper & braided cable rings.
	// a rib is as wide as a hand and close to the eye, so it is cut finer than the rest
	fine := b.fine
	fine.around = max(fine.around, 192)
	ribMesh, err := (mechanismSolid{Kind: "ring", Radius: r + 0.06, Bore: r - 0.16, Length: 0.13}).skin(fine).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	conduitRingMesh, err := (mechanismSolid{Kind: "ring", Radius: r - 0.04, Bore: r - 0.082, Length: 0.042}).skin(fine).shaded(nil)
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

	// J-hooks carrying hung cables, each with a bare copper earth beneath it.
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
			// a cable hangs in a curve, a little differently from each hook
			sag := 0.11 + 0.02*float64((i*3+int(deg))%4)
			hung := func(share float64) maths.Vec {
				return a.Add(c.Sub(a).Scale(share)).Sub(maths.V(0, sag*4*share*(1-share), 0))
			}
			const spans = 12
			off := maths.V(0, -0.055, 0)
			for s := range spans {
				from, to := hung(float64(s)/spans), hung(float64(s+1)/spans)
				b.rod(from, to, 0.030, showcaseDark)
				b.rod(from.Add(off), to.Add(off), 0.016, showcaseCopper)
			}
		}
	}

}

// porcupineQuills is the back of a shell's lamps: a pair of quills behind every
// panel, from the same list.
func (b *showcaseBuild) porcupineQuills(p porcupineSpec) error {
	stamped := newPorcupinePanels(p.scale())
	var panels []architeuthis.Panel
	for _, cell := range porcupineCells(p) {
		stamped.stamp(cell.corners, cell.inward, cell.u, cell.v)
		panel := architeuthis.Panel{Centre: cell.centre(), Inward: cell.inward}
		for k, corner := range cell.corners {
			panel.Colours[k] = panel.Centre.Add(corner.Sub(panel.Centre).Scale(shellTubeAlong))
		}
		panels = append(panels, panel)
	}
	board, err := stamped.board()
	if err != nil {
		return err
	}
	made, err := architeuthis.Quills(panels, board, p.Seed, min(p.scale()*1.15, 1), brassMetal())
	b.object.native = append(b.object.native, made...)
	return err
}
