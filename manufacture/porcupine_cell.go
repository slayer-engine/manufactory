package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/thing"
)

// porcupineCellRig holds the four independently addressable, dimmable emitter
// channels for one triangular Porcupine sensor-bay panel (each in [0, 1]).
type porcupineCellRig struct {
	R float64 // red plasma gas intensity [0..1]
	G float64 // green plasma gas intensity [0..1]
	B float64 // blue plasma gas intensity [0..1]
	W float64 // central dim-warm-to-hot-blue plasma intensity [0..1]
}

// checkPorcupineCell reads rig levels from spec.Start/spec.Crowding or defaults
// to a balanced hero showcase state (R=0.95, G=0.90, B=1.0, W=0.45).
func checkPorcupineCell(spec vehiclePartSpec) (porcupineCellRig, error) {
	clamp := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	if spec.Start == ([3]float64{}) && spec.Crowding == 0 {
		return porcupineCellRig{R: 0.95, G: 0.90, B: 1.0, W: 0.45}, nil
	}
	if spec.Start[0] < 0 || spec.Start[1] < 0 || spec.Start[2] < 0 || spec.Crowding < 0 {
		return porcupineCellRig{}, fmt.Errorf("porcupine-cell rig levels must be >= 0")
	}
	return porcupineCellRig{
		R: clamp(spec.Start[0]),
		G: clamp(spec.Start[1]),
		B: clamp(spec.Start[2]),
		W: clamp(spec.Crowding),
	}, nil
}

// porcupinePlasmaSet holds the three concentric translucent glow layers used
// inside one Warp-sculpted clear blown-glass bulb.
type porcupinePlasmaSet struct {
	core, mid, outer *thing.Material
}

// makePorcupinePlasma builds the three glow layers for one bulb, named after
// name, from the core, mid and outer colours. The glow scales with level; at
// or below 0.001 all three layers are one dark, nearly clear "off" material.
func makePorcupinePlasma(name string, coreCol, midCol, outerCol maths.Light, level float64) porcupinePlasmaSet {
	if level <= 0.001 {
		off := &thing.Material{Name: name + " off", Colour: maths.RGB(0.04, 0.04, 0.05), Through: 0.96, Gloss: 0.0}
		return porcupinePlasmaSet{core: off, mid: off, outer: off}
	}
	return porcupinePlasmaSet{
		core: &thing.Material{
			Name: name + " core", Colour: coreCol, Glow: coreCol.Scale(4.6 * level),
			Through: 0.58, Gloss: 0.0,
		},
		mid: &thing.Material{
			Name: name + " mid", Colour: midCol, Glow: midCol.Scale(2.1 * level),
			Through: 0.82, Gloss: 0.0,
		},
		outer: &thing.Material{
			Name: name + " outer", Colour: outerCol, Glow: outerCol.Scale(0.60 * level),
			Through: 0.93, Gloss: 0.0,
		},
	}
}

// porcupineSharedMats is the set of materials one porcupine cell shares among
// its parts: plate, hardware, glass, cage, plaque and the four plasma sets.
type porcupineSharedMats struct {
	plate, rim, brass, socket, glass, mica, anode, cage, arc *thing.Material
	plaque, enamel, stencil                                  *thing.Material
	rPlasma, gPlasma, bPlasma, wPlasma                       porcupinePlasmaSet
}

// newPorcupineSharedMats builds the shared materials for the cell levels in
// rig. Only the centre lamp depends on rig.W: warm amber below 0.78, cooling
// toward a blue-white arc as W approaches 1.
func newPorcupineSharedMats(rig porcupineCellRig) porcupineSharedMats {
	// Center lamp is dim warm amber normally; only near W = 1.0 does it cool
	// down into a hot blue-white arc.
	var wCol maths.Light
	if rig.W < 0.78 {
		t := rig.W / 0.78
		wCol = maths.RGB(1.0, 0.38+0.32*t, 0.08+0.20*t)
	} else {
		t := (rig.W - 0.78) / 0.22
		wCol = maths.RGB(1.0-0.38*t, 0.70+0.16*t, 0.28+0.72*t)
	}
	return porcupineSharedMats{
		plate:   &thing.Material{Name: "pcell matte iron plate", Colour: maths.RGB(0.065, 0.070, 0.076), Gloss: 0.02},
		rim:     &thing.Material{Name: "pcell distressed rim", Colour: maths.RGB(0.24, 0.18, 0.10), Gloss: 0.04},
		brass:   &thing.Material{Name: "pcell worn brass bolt", Colour: maths.RGB(0.36, 0.26, 0.12), Gloss: 0.05},
		socket:  &thing.Material{Name: "pcell tarnished socket", Colour: maths.RGB(0.19, 0.15, 0.09), Gloss: 0.04},
		glass:   &thing.Material{Name: "pcell borosilicate glass", Colour: maths.RGB(0.88, 0.94, 0.98), Gloss: 0.96, Index: 1.49, Through: 0.94},
		mica:    &thing.Material{Name: "pcell aged mica spacer", Colour: maths.RGB(0.52, 0.46, 0.39), Gloss: 0.06, Through: 0.32},
		anode:   &thing.Material{Name: "pcell heat-darkened anode", Colour: maths.RGB(0.085, 0.088, 0.10), Gloss: 0.10},
		cage:    &thing.Material{Name: "pcell weathered titanium cage", Colour: maths.RGB(0.35, 0.36, 0.39), Gloss: 0.10},
		arc:     &thing.Material{Name: "pcell electric arc blue-white", Colour: maths.RGB(0.82, 0.92, 1.0), Glow: maths.RGB(14.0, 20.0, 32.0)},
		plaque:  &thing.Material{Name: "pcell brass address plaque", Colour: maths.RGB(0.42, 0.31, 0.14), Gloss: 0.08},
		enamel:  &thing.Material{Name: "pcell dark enamel field", Colour: maths.RGB(0.04, 0.042, 0.048), Gloss: 0.04},
		stencil: &thing.Material{Name: "pcell stamped brass glyph", Colour: maths.RGB(0.68, 0.56, 0.32), Gloss: 0.10},
		rPlasma: makePorcupinePlasma("pcell red", maths.RGB(1.0, 0.36, 0.28), maths.RGB(1.0, 0.12, 0.08), maths.RGB(0.95, 0.06, 0.04), rig.R),
		gPlasma: makePorcupinePlasma("pcell green", maths.RGB(0.38, 1.0, 0.58), maths.RGB(0.10, 0.95, 0.35), maths.RGB(0.06, 0.80, 0.28), rig.G),
		bPlasma: makePorcupinePlasma("pcell blue", maths.RGB(0.42, 0.72, 1.0), maths.RGB(0.12, 0.40, 1.0), maths.RGB(0.08, 0.25, 0.95), rig.B),
		wPlasma: makePorcupinePlasma("pcell warm-blue", wCol, wCol.Scale(0.85), wCol.Scale(0.55), rig.W),
	}
}

// buildPorcupineTubeGlass builds the single shared hollow Warp-sculpted
// blown-glass bulb envelope (barrel -> smooth shoulder -> pinched exhaust pip)
// oriented along local +Y at scale sc.
func buildPorcupineTubeGlass(sc float64) (warp.Solid, error) {
	glassBarrel, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(0, -0.032*sc, 0),
		End:              maths.V(0, 0.024*sc, 0),
		Up:               maths.XAxis,
		StartRadius:      0.0168 * sc,
		EndRadius:        0.0168 * sc,
		InnerStartRadius: 0.0146 * sc,
		InnerEndRadius:   0.0146 * sc,
		Ends:             warp.OpenEnds,
	})
	if err != nil {
		return nil, err
	}
	glassShoulder, err := warp.NewTube(warp.TubeSpec{
		Start:            maths.V(0, 0.022*sc, 0),
		End:              maths.V(0, 0.042*sc, 0),
		Up:               maths.XAxis,
		StartRadius:      0.0168 * sc,
		EndRadius:        0.0080 * sc,
		InnerStartRadius: 0.0144 * sc,
		InnerEndRadius:   0.0056 * sc,
		Ends:             warp.OpenEnds,
	})
	if err != nil {
		return nil, err
	}
	glassPip, err := warp.NewTube(warp.TubeSpec{
		Start:       maths.V(0, 0.040*sc, 0),
		End:         maths.V(0, 0.052*sc, 0),
		Up:          maths.XAxis,
		StartRadius: 0.0078 * sc,
		EndRadius:   0.0022 * sc,
		Ends:        warp.ClosedEnds,
	})
	if err != nil {
		return nil, err
	}
	upperGlass, err := warp.NewSmoothUnion(glassShoulder, glassPip, 0.0045*sc)
	if err != nil {
		return nil, err
	}
	return warp.NewSmoothUnion(glassBarrel, upperGlass, 0.0055*sc)
}

// addPorcupineTubeUnit places one complete, identical Porcupine vacuum tube
// (socket, collar, cold pins/mica/anodes, blue-white spark arc between two
// tungsten electrodes, 3-layer stratified plasma gas, Warp blown-glass bulb,
// and weathered matte titanium protective wire cage) inside parentFrame.
// The tube stands along parentFrame's +Y axis, base socket at Y = 0.
func (b *showcaseBuild) addPorcupineTubeUnit(m porcupineSharedMats, plasma porcupinePlasmaSet, sc float64, parentFrame maths.Subspace) error {
	mk := func(s mechanismSolid, around int) (thing.Thing, error) {
		mesh, err := s.skin(cut{around: around}).shaded(nil)
		return thing.Thing{Shape: mesh}, err
	}
	upright := maths.Rotation(maths.XAxis, math.Pi/2.0)
	put := func(th thing.Thing, x, y, z float64, mat *thing.Material, rot maths.Orientation) {
		th.Material = mat
		th.Motion = thing.Still(maths.NewSubspace(maths.V(x, y, z), rot, 1).Within(parentFrame))
		b.object.native = append(b.object.native, th)
	}

	socket, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.020 * sc, Length: 0.016 * sc}, 20)
	if err != nil {
		return err
	}
	collar, err := mk(mechanismSolid{Kind: "ring", Radius: 0.022 * sc, Bore: 0.0165 * sc, Length: 0.008 * sc}, 20)
	if err != nil {
		return err
	}
	pinBase, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0019 * sc, Length: 0.018 * sc}, 8)
	if err != nil {
		return err
	}
	micaDisc, err := mk(mechanismSolid{Kind: "ring", Radius: 0.0145 * sc, Bore: 0.0082 * sc, Length: 0.0024 * sc}, 18)
	if err != nil {
		return err
	}
	anodeBox, err := boxShape(0.0045*sc, 0.038*sc, 0.015*sc).skin(cut{around: 8}).shaded(nil)
	if err != nil {
		return err
	}
	electrodeTip, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0020 * sc, Length: 0.014 * sc}, 10)
	if err != nil {
		return err
	}
	arcCore, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0015 * sc, Length: 0.011 * sc}, 10)
	if err != nil {
		return err
	}
	gasCore, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0052 * sc, Length: 0.046 * sc}, 18)
	if err != nil {
		return err
	}
	gasMid, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0098 * sc, Length: 0.050 * sc}, 20)
	if err != nil {
		return err
	}
	gasOuter, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0138 * sc, Length: 0.054 * sc}, 22)
	if err != nil {
		return err
	}
	gasBand, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0112 * sc, Length: 0.0052 * sc}, 20)
	if err != nil {
		return err
	}
	blownBulb, err := buildPorcupineTubeGlass(sc)
	if err != nil {
		return err
	}
	cageBar, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0016 * sc, Length: 0.076 * sc}, 8)
	if err != nil {
		return err
	}
	cageRing, err := mk(mechanismSolid{Kind: "ring", Radius: 0.0208 * sc, Bore: 0.0178 * sc, Length: 0.0035 * sc}, 20)
	if err != nil {
		return err
	}
	cageTopRing, err := mk(mechanismSolid{Kind: "ring", Radius: 0.0128 * sc, Bore: 0.0100 * sc, Length: 0.0032 * sc}, 18)
	if err != nil {
		return err
	}

	const yBase = 0.040
	// Turned-brass socket & collar.
	put(socket, 0, 0.008*sc, 0, m.socket, upright)
	put(collar, 0, 0.016*sc, 0, m.rim, upright)
	// Cold non-emissive internal machinery + blue-white electric arc.
	for p := range 6 {
		pa := fullTurn * float64(p) / 6.0
		put(pinBase, 0.009*sc*math.Cos(pa), 0.019*sc, 0.009*sc*math.Sin(pa), m.cage, upright)
	}
	put(micaDisc, 0, yBase*sc-0.018*sc, 0, m.mica, upright)
	put(micaDisc, 0, yBase*sc+0.018*sc, 0, m.mica, upright)
	put(thing.Thing{Shape: anodeBox}, -0.0095*sc, yBase*sc, 0, m.anode, maths.Identity)
	put(thing.Thing{Shape: anodeBox}, 0.0095*sc, yBase*sc, 0, m.anode, maths.Identity)
	put(electrodeTip, 0, yBase*sc-0.011*sc, 0, m.anode, upright)
	put(electrodeTip, 0, yBase*sc+0.011*sc, 0, m.anode, upright)
	put(arcCore, 0, yBase*sc, 0, m.arc, upright)
	// 3 concentric translucent plasma gas layers + horizontal striations.
	put(gasOuter, 0, yBase*sc, 0, plasma.outer, upright)
	put(gasMid, 0, yBase*sc, 0, plasma.mid, upright)
	put(gasCore, 0, yBase*sc, 0, plasma.core, upright)
	for _, gy := range []float64{-0.018, -0.006, 0.006, 0.017} {
		put(gasBand, 0, (yBase+gy)*sc, 0, plasma.mid, upright)
	}
	// Hollow Warp-sculpted clear blown-glass bulb envelope.
	put(thing.Thing{Shape: blownBulb}, 0, yBase*sc, 0, m.glass, maths.Identity)
	// Weathered matte titanium protective wire cage.
	put(cageRing, 0, yBase*sc, 0, m.cage, upright)
	put(cageRing, 0, (yBase-0.035)*sc, 0, m.cage, upright)
	put(cageTopRing, 0, (yBase+0.038)*sc, 0, m.cage, upright)
	for c := range 4 {
		ca := fullTurn*float64(c)/4.0 + math.Pi/4.0
		cx, cz := 0.0195*sc*math.Cos(ca), 0.0195*sc*math.Sin(ca)
		put(cageBar, cx, yBase*sc, cz, m.cage, upright)
		// Upper converging strut.
		p0 := maths.V(cx, (yBase+0.035)*sc, cz)
		p1 := maths.V(0.0114*sc*math.Cos(ca), (yBase+0.038)*sc, 0.0114*sc*math.Sin(ca))
		dir := p1.Sub(p0)
		length := dir.Len()
		if length > 1e-6 {
			strut, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0016 * sc, Length: length}, 6)
			if err != nil {
				return err
			}
			mid := p0.Add(p1).Scale(0.5)
			rot := maths.LookAtUp(mid, p1, maths.YAxis)
			put(strut, mid.X, mid.Y, mid.Z, m.cage, rot)
		}
	}
	return nil
}

// addAddressPlaque mounts a riveted brass radial address plaque flush on the
// given local XY/Z frame.
func (b *showcaseBuild) addAddressPlaque(m porcupineSharedMats, frame maths.Subspace) {
	plaqueMesh, err := boxShape(0.044, 0.0032, 0.013).skin(cut{around: 4}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	enamelMesh, err := boxShape(0.036, 0.0018, 0.009).skin(cut{around: 4}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	glyphMesh, err := boxShape(0.0026, 0.0015, 0.0046).skin(cut{around: 4}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	microRivet, err := (mechanismSolid{Kind: "cylinder", Radius: 0.0016, Length: 0.0032}).skin(cut{around: 8}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	upright := maths.Rotation(maths.XAxis, math.Pi/2.0)
	b.object.native = append(b.object.native,
		thing.Thing{Shape: plaqueMesh, Material: m.plaque, Motion: thing.Still(frame)},
		thing.Thing{Shape: enamelMesh, Material: m.enamel, Motion: thing.Still(engineFrameAt(maths.V(0, 0.0014, 0)).Within(frame))},
		thing.Thing{Shape: microRivet, Material: m.brass, Motion: thing.Still(maths.NewSubspace(maths.V(-0.0195, 0.0024, 0), upright, 1).Within(frame))},
		thing.Thing{Shape: microRivet, Material: m.brass, Motion: thing.Still(maths.NewSubspace(maths.V(0.0195, 0.0024, 0), upright, 1).Within(frame))},
	)
	for g, gx := range []float64{-0.014, -0.009, -0.004, 0.0015, 0.0065, 0.011, 0.015} {
		hScale := 1.0
		if g == 3 {
			hScale = 0.55
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape: glyphMesh, Material: m.stencil,
			Motion: thing.Still(maths.NewSubspace(maths.V(gx, 0.0024, 0), maths.Identity, hScale).Within(frame)),
		})
	}
}

// porcupineCell builds the hero 4-tube addressable triangular panel assembly
// centered at the origin facing +Z, using the exact same shared tube unit
// (Warp blown-glass bulb, stratified plasma gas, cold machinery + blue-white
// spark arc, weathered matte titanium cage), plumb distressed brass hex bolts
// & washers, and riveted radial address plaque as porcupineCellExploded.
func (b *showcaseBuild) porcupineCell(rig porcupineCellRig) {
	m := newPorcupineSharedMats(rig)

	const (
		plateR   = 0.160
		plateT   = 0.018
		tubeOffR = 0.078
		boltR    = 0.126
	)

	// Matte oxidized-iron triangular backing plate facing +Z.
	plateMesh, err := (mechanismSolid{Kind: "cylinder", Radius: plateR, Length: plateT}).skin(cut{around: 3}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	b.object.native = append(b.object.native, thing.Thing{
		Shape:    plateMesh,
		Material: m.plate,
		Motion:   thing.Still(maths.NewSubspace(maths.V(0, 0, -plateT*0.5), maths.Rotation(maths.ZAxis, math.Pi/2.0), 1)),
	})

	// Perimeter raised frame rails.
	var corners [3]maths.Vec
	for k := range 3 {
		ang := fullTurn*float64(k)/3.0 + math.Pi/2.0
		corners[k] = maths.V(plateR*0.92*math.Cos(ang), plateR*0.92*math.Sin(ang), 0.002)
	}
	for k := range 3 {
		b.rod(corners[k], corners[(k+1)%3], 0.006, showcaseDark)
	}

	// Plumb distressed brass hex bolts & washers at the 3 triangle corners.
	boltHead, err := (mechanismSolid{Kind: "cylinder", Radius: 0.011, Length: 0.008}).skin(cut{around: 6}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	washer, err := (mechanismSolid{Kind: "ring", Radius: 0.015, Bore: 0.006, Length: 0.0028}).skin(cut{around: 18}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	// Tip tube unit's local +Y forward onto the panel's +Z normal.
	faceZ := maths.Rotation(maths.XAxis, math.Pi/2.0)

	// Riveted radial address plaque flush inside the lower apron of the triangle.
	b.addAddressPlaque(m, maths.NewSubspace(maths.V(0, -0.062, 0.002), faceZ, 1))

	// Place 3 BIG (1.24x) corner R/G/B tubes + corner mounting bolts.
	plasmas := [3]porcupinePlasmaSet{m.rPlasma, m.gPlasma, m.bPlasma}
	for k := range 3 {
		ang := fullTurn*float64(k)/3.0 + math.Pi/2.0
		bx, by := boltR*math.Cos(ang), boltR*math.Sin(ang)
		spin := maths.Rotation(maths.ZAxis, float64(k)*0.45)
		b.object.native = append(b.object.native,
			thing.Thing{Shape: washer, Material: m.rim, Motion: thing.Still(maths.NewSubspace(maths.V(bx, by, 0.002), spin, 1))},
			thing.Thing{Shape: boltHead, Material: m.brass, Motion: thing.Still(maths.NewSubspace(maths.V(bx, by, 0.007), spin, 1))},
		)
		tx, ty := tubeOffR*math.Cos(ang), tubeOffR*math.Sin(ang)
		if err := b.addPorcupineTubeUnit(m, plasmas[k], 1.24, maths.NewSubspace(maths.V(tx, ty, 0), faceZ, 1)); err != nil {
			b.trouble = err
			return
		}
	}

	// Central small (0.88x) dim-warm-to-hot-blue tube using the exact same builder.
	if err := b.addPorcupineTubeUnit(m, m.wPlasma, 0.88, maths.NewSubspace(maths.V(0, 0, 0), faceZ, 1)); err != nil {
		b.trouble = err
		return
	}
}

// porcupineCellExploded lays out all five sub-assemblies AND one fully
// assembled unit side by side inside a white studio cove using the exact
// same shared tube unit and plaque builders as porcupineCell.
func (b *showcaseBuild) porcupineCellExploded(rig porcupineCellRig) {
	m := newPorcupineSharedMats(rig)
	const sc = 1.35

	// Matte white studio cove floor + backdrop wall.
	coveMat := &thing.Material{Name: "studio white cove", Colour: maths.RGB(0.88, 0.89, 0.90), Gloss: 0.02}
	coveFloor, err := boxShape(1.9, 0.02, 1.4).skin(cut{around: 4}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	coveWall, err := boxShape(1.9, 1.2, 0.02).skin(cut{around: 4}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	b.object.native = append(b.object.native,
		thing.Thing{Shape: coveFloor, Material: coveMat, Motion: thing.Still(engineFrameAt(maths.V(0, -0.068, 0.0)))},
		thing.Thing{Shape: coveWall, Material: coveMat, Motion: thing.Still(engineFrameAt(maths.V(0, 0.52, -0.28)))},
	)

	mk := func(s mechanismSolid, around int) (thing.Thing, error) {
		mesh, err := s.skin(cut{around: around}).shaded(nil)
		return thing.Thing{Shape: mesh}, err
	}
	place := func(th thing.Thing, x, y, z float64, mat *thing.Material, rot maths.Orientation) {
		th.Material = mat
		th.Motion = thing.Still(maths.NewSubspace(maths.V(x, y, z), rot, 1))
		b.object.native = append(b.object.native, th)
	}
	upright := maths.Rotation(maths.XAxis, math.Pi/2.0)

	// 1. Three plumb distressed brass hex bolts & washers (x = -0.46..-0.36).
	boltHead, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.012 * sc, Length: 0.008 * sc}, 6)
	if err != nil {
		b.trouble = err
		return
	}
	boltShank, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0055 * sc, Length: 0.026 * sc}, 12)
	if err != nil {
		b.trouble = err
		return
	}
	washer, err := mk(mechanismSolid{Kind: "ring", Radius: 0.016 * sc, Bore: 0.0062 * sc, Length: 0.0028 * sc}, 20)
	if err != nil {
		b.trouble = err
		return
	}
	for i, bx := range []float64{-0.46, -0.41, -0.36} {
		yaw := maths.Rotation(maths.YAxis, float64(i)*0.42-0.3).Then(upright)
		place(boltShank, bx, -0.016, 0, m.rim, yaw)
		place(washer, bx, 0.001, 0, m.rim, yaw)
		place(boltHead, bx, 0.008, 0, m.brass, yaw)
	}

	// 2. Flat triangular oxidized-iron base plate + socket + fitted address plaque (x = -0.22).
	plateMesh, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.092, Length: 0.014}, 3)
	if err != nil {
		b.trouble = err
		return
	}
	socket, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.020 * sc, Length: 0.016 * sc}, 20)
	if err != nil {
		b.trouble = err
		return
	}
	collar, err := mk(mechanismSolid{Kind: "ring", Radius: 0.022 * sc, Bore: 0.0165 * sc, Length: 0.008 * sc}, 20)
	if err != nil {
		b.trouble = err
		return
	}
	place(plateMesh, -0.22, -0.036, 0, m.plate, upright)
	place(socket, -0.22, -0.018, 0, m.socket, upright)
	place(collar, -0.22, -0.006, 0, m.rim, upright)
	b.addAddressPlaque(m, engineFrameAt(maths.V(-0.22, -0.027, 0.033)))

	// 3. Cold internal machinery + bright blue-white electric arc (x = 0.0).
	pinBase, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0019 * sc, Length: 0.018 * sc}, 8)
	if err != nil {
		b.trouble = err
		return
	}
	micaDisc, err := mk(mechanismSolid{Kind: "ring", Radius: 0.0145 * sc, Bore: 0.0082 * sc, Length: 0.0024 * sc}, 18)
	if err != nil {
		b.trouble = err
		return
	}
	anodeBox, err := boxShape(0.0045*sc, 0.038*sc, 0.015*sc).skin(cut{around: 8}).shaded(nil)
	if err != nil {
		b.trouble = err
		return
	}
	electrodeTip, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0020 * sc, Length: 0.014 * sc}, 10)
	if err != nil {
		b.trouble = err
		return
	}
	arcCore, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0015 * sc, Length: 0.011 * sc}, 10)
	if err != nil {
		b.trouble = err
		return
	}
	for p := range 6 {
		pa := fullTurn * float64(p) / 6.0
		place(pinBase, 0.009*sc*math.Cos(pa), -0.028*sc, 0.009*sc*math.Sin(pa), m.cage, upright)
	}
	place(micaDisc, 0, -0.018*sc, 0, m.mica, upright)
	place(micaDisc, 0, 0.018*sc, 0, m.mica, upright)
	b.object.native = append(b.object.native,
		thing.Thing{Shape: anodeBox, Material: m.anode, Motion: thing.Still(engineFrameAt(maths.V(-0.0095*sc, 0, 0)))},
		thing.Thing{Shape: anodeBox, Material: m.anode, Motion: thing.Still(engineFrameAt(maths.V(0.0095*sc, 0, 0)))},
	)
	place(electrodeTip, 0, -0.011*sc, 0, m.anode, upright)
	place(electrodeTip, 0, 0.011*sc, 0, m.anode, upright)
	place(arcCore, 0, 0, 0, m.arc, upright)

	// 4. Warp-sculpted clear blown-glass bulb + stratified plasma gas (x = +0.17).
	gasCore, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0052 * sc, Length: 0.046 * sc}, 18)
	if err != nil {
		b.trouble = err
		return
	}
	gasMid, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0098 * sc, Length: 0.050 * sc}, 20)
	if err != nil {
		b.trouble = err
		return
	}
	gasOuter, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0138 * sc, Length: 0.054 * sc}, 22)
	if err != nil {
		b.trouble = err
		return
	}
	gasBand, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0112 * sc, Length: 0.0052 * sc}, 20)
	if err != nil {
		b.trouble = err
		return
	}
	blownBulb, err := buildPorcupineTubeGlass(sc)
	if err != nil {
		b.trouble = err
		return
	}
	b.object.native = append(b.object.native,
		thing.Thing{Shape: blownBulb, Material: m.glass, Motion: thing.Still(engineFrameAt(maths.V(0.17, 0.0, 0)))},
	)
	place(gasOuter, 0.17, -0.002*sc, 0, m.rPlasma.outer, upright)
	place(gasMid, 0.17, -0.002*sc, 0, m.rPlasma.mid, upright)
	place(gasCore, 0.17, -0.002*sc, 0, m.rPlasma.core, upright)
	for _, gy := range []float64{-0.018, -0.006, 0.006, 0.017} {
		place(gasBand, 0.17, gy*sc, 0, m.rPlasma.mid, upright)
	}

	// 5. Weathered matte titanium protective wire cage (x = +0.34).
	cageBar, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0016 * sc, Length: 0.076 * sc}, 8)
	if err != nil {
		b.trouble = err
		return
	}
	cageRing, err := mk(mechanismSolid{Kind: "ring", Radius: 0.0208 * sc, Bore: 0.0178 * sc, Length: 0.0035 * sc}, 20)
	if err != nil {
		b.trouble = err
		return
	}
	cageTopRing, err := mk(mechanismSolid{Kind: "ring", Radius: 0.0128 * sc, Bore: 0.0100 * sc, Length: 0.0032 * sc}, 18)
	if err != nil {
		b.trouble = err
		return
	}
	place(cageRing, 0.34, 0.0, 0, m.cage, upright)
	place(cageRing, 0.34, -0.035*sc, 0, m.cage, upright)
	place(cageTopRing, 0.34, 0.038*sc, 0, m.cage, upright)
	for c := range 4 {
		ca := fullTurn*float64(c)/4.0 + math.Pi/4.0
		cx, cz := 0.0195*sc*math.Cos(ca), 0.0195*sc*math.Sin(ca)
		place(cageBar, 0.34+cx, 0.0, cz, m.cage, upright)
		p0 := maths.V(0.34+cx, 0.035*sc, cz)
		p1 := maths.V(0.34+0.0114*sc*math.Cos(ca), 0.038*sc, 0.0114*sc*math.Sin(ca))
		dir := p1.Sub(p0)
		strut, err := mk(mechanismSolid{Kind: "cylinder", Radius: 0.0016 * sc, Length: dir.Len()}, 6)
		if err != nil {
			b.trouble = err
			return
		}
		place(strut, (p0.X+p1.X)*0.5, (p0.Y+p1.Y)*0.5, (p0.Z+p1.Z)*0.5, m.cage, maths.LookAtUp(p0.Add(p1).Scale(0.5), p1, maths.YAxis))
	}

	// 6. Fully assembled single-tube fixture using the exact shared unit (x = +0.52).
	const ax = 0.52
	place(plateMesh, ax, -0.036, 0, m.plate, upright)
	b.addAddressPlaque(m, engineFrameAt(maths.V(ax, -0.027, 0.033)))
	for c := range 3 {
		ca := fullTurn*float64(c)/3.0 + math.Pi/2.0
		bx, bz := ax+0.056*math.Cos(ca), 0.056*math.Sin(ca)
		place(washer, bx, -0.026, bz, m.rim, upright)
		place(boltHead, bx, -0.020, bz, m.brass, upright)
	}
	if err := b.addPorcupineTubeUnit(m, m.rPlasma, sc, engineFrameAt(maths.V(ax, -0.028, 0))); err != nil {
		b.trouble = err
		return
	}
}
