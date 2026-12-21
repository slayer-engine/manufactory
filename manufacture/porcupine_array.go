package manufacture

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// porcupineArraySpec specifies a flat tessellated array of alternating upright
// and inverted equilateral triangular Porcupine cells (rows * cols total cells).
type porcupineArraySpec struct {
	Rows  int
	Cols  int
	Side  float64 // triangle edge length in metres
	Phase float64 // animation phase in [0..1) driving the rigged contacts & wave
}

// checkPorcupineArray validates a porcupine-array part and fills its defaults.
// Count is the row count and Crowding, rounded, is the column count; either
// left at zero takes a default. Errors name the bound that was exceeded.
func checkPorcupineArray(spec vehiclePartSpec) (porcupineArraySpec, error) {
	rows := spec.Count
	if rows == 0 {
		rows = 250
	}
	cols := int(math.Round(spec.Crowding))
	if cols == 0 {
		cols = 400
	}
	side := spec.Size[0]
	if side <= 0 {
		side = 0.28
	}
	if rows < 2 || cols < 2 {
		return porcupineArraySpec{}, fmt.Errorf("porcupine-array requires rows >= 2 and cols >= 2")
	}
	if rows*cols > 250_000 {
		return porcupineArraySpec{}, fmt.Errorf("porcupine-array %d cells exceeds 250,000 safety limit", rows*cols)
	}
	// Accept animation phase from spec.Start[0] (default 0).
	phase := spec.Start[0]
	return porcupineArraySpec{Rows: rows, Cols: cols, Side: side, Phase: phase}, nil
}

// meshBatch accumulates disconnected front-facing triangles into one GPU-ready
// shape.Mesh per material bucket so 100,000 cells (400,000 emitters) upload as
// ~10 compact BVH meshes instead of millions of individual Thing transforms.
type meshBatch struct {
	verts []maths.Vec
	norms []maths.Vec
	faces [][3]int
	mat   *thing.Material
}

// addTri appends one flat triangle a, b, c to the batch. Its normal is fixed
// at +Z for all three corners, so the caller must wind the corners to face it.
func (m *meshBatch) addTri(a, b, c maths.Vec) {
	base := len(m.verts)
	n := maths.V(0, 0, 1)
	m.verts = append(m.verts, a, b, c)
	m.norms = append(m.norms, n, n, n)
	m.faces = append(m.faces, [3]int{base, base + 1, base + 2})
}

// evalPorcupineArrayRig computes the deterministic addressable [R, G, B, W] rig
// levels for cell (row, col) at normalized UV (u, v in [0..1]) and seamless
// looping phase t in [0..1).
func evalPorcupineArrayRig(u, v, t float64) porcupineCellRig {
	ang := 2 * math.Pi * t
	// Subtle background trace grid.
	r, g, b := 0.01, 0.015, 0.035
	w := 0.06 + 0.10*(0.5+0.5*math.Sin((u*3.0+v*1.5)*math.Pi-ang))

	// Contact 1: Crimson submarine threat-lock gliding smoothly with pulsing white core.
	tu1 := 0.28 + 0.10*math.Sin(ang)
	tv1 := 0.62 + 0.05*math.Cos(ang)
	if d := math.Hypot((u-tu1)/0.11, (v-tv1)/0.16); d < 1.0 {
		k := 1.0 - d
		r = max(r, 0.25+0.75*k)
		coreR := 0.19 + 0.05*math.Sin(ang*2)
		if d < coreR {
			r, g, b, w = 1.0, 0.92, 0.90, 1.0
		}
	}
	// Contact 2: Emerald-teal bio/whale contact swimming along a curved track.
	tu2 := 0.66 - 0.11*math.Sin(ang)
	tv2 := 0.56 + 0.06*math.Sin(ang*2)
	if d := math.Hypot((u-tu2)/0.14, (v-tv2-0.08*math.Sin(u*18-ang))/0.13); d < 1.0 {
		k := 1.0 - d
		g = max(g, 0.22+0.78*k)
		b = max(b, 0.18+0.62*k)
	}
	// Contact 3: Sweeping cyan-blue cavitation wake streak across lower-right.
	wv := 0.28 + 0.05*math.Cos(ang)
	if d := math.Hypot((u-0.52)/0.28, (v-wv-0.06*math.Sin(u*12+ang))/0.065); d < 1.0 {
		k := 1.0 - d
		b = max(b, 0.25+0.75*k)
		g = max(g, 0.12+0.48*k)
	}
	// Diagonal warm-amber -> hot-blue center-tube calibration wave scrolling seamlessly.
	wrap := math.Mod((u+v)-t*2.0+4.0, 2.0)
	band := math.Min(wrap, 2.0-wrap)
	if band < 0.11 {
		w = max(w, 1.0-band/0.11)
	}
	return porcupineCellRig{R: r, G: g, B: b, W: w}
}

// quantizeLevel buckets a brightness v in [0, 1] into one of four levels:
// 0 off, 1 dim, 2 mid, 3 bright. Values outside [0, 1] fall in the end buckets.
func quantizeLevel(v float64) int {
	switch {
	case v < 0.08:
		return 0 // off/whisper
	case v < 0.42:
		return 1 // dim
	case v < 0.76:
		return 2 // mid
	default:
		return 3 // bright/full
	}
}

// porcupineArray builds a flat tessellated wall of rows*cols alternating △/▽
// triangular Porcupine cells (default 250*400 = 100,000 cells, 400,000
// addressable RGBW emitters) using merged per-bucket shape.Meshes.
func (b *showcaseBuild) porcupineArray(spec porcupineArraySpec) {
	t0 := time.Now()
	s := spec.Side
	h := s * math.Sqrt(3) / 2.0
	halfStep := s * 0.5
	totalW := float64(spec.Cols+1) * halfStep
	totalH := float64(spec.Rows) * h

	// Base plate & 4-channel x 4-level emitter batches.
	plateBatch := &meshBatch{
		mat: &thing.Material{Name: "parray matte iron plate", Colour: maths.RGB(0.055, 0.060, 0.068), Gloss: 0.02},
	}
	mkBuckets := func(prefix string, col func(lvl int) maths.Light, glow func(lvl int) maths.Light) [4]*meshBatch {
		var out [4]*meshBatch
		for lvl := range 4 {
			out[lvl] = &meshBatch{
				mat: &thing.Material{
					Name:   fmt.Sprintf("%s-%d", prefix, lvl),
					Colour: col(lvl),
					Glow:   glow(lvl),
					Gloss:  0.0,
				},
			}
		}
		return out
	}
	rBuckets := mkBuckets("parray-r",
		func(l int) maths.Light { return maths.RGB(0.18+0.26*float64(l), 0.03, 0.02) },
		func(l int) maths.Light {
			if l == 0 {
				return maths.RGB(0.015, 0.004, 0.004)
			}
			return maths.RGB(0.95*float64(l)*1.15, 0.08*float64(l), 0.05*float64(l))
		},
	)
	gBuckets := mkBuckets("parray-g",
		func(l int) maths.Light { return maths.RGB(0.03, 0.18+0.26*float64(l), 0.08) },
		func(l int) maths.Light {
			if l == 0 {
				return maths.RGB(0.004, 0.018, 0.008)
			}
			return maths.RGB(0.06*float64(l), 0.85*float64(l)*1.1, 0.25*float64(l))
		},
	)
	bBuckets := mkBuckets("parray-b",
		func(l int) maths.Light { return maths.RGB(0.03, 0.08+0.12*float64(l), 0.20+0.26*float64(l)) },
		func(l int) maths.Light {
			if l == 0 {
				return maths.RGB(0.006, 0.010, 0.028)
			}
			return maths.RGB(0.06*float64(l), 0.35*float64(l), 1.0*float64(l)*1.15)
		},
	)
	// Center tube: dim warm amber -> hot blue-white at level 3.
	wCols := [4]maths.Light{
		maths.RGB(0.14, 0.08, 0.03),
		maths.RGB(1.0, 0.50, 0.16),
		maths.RGB(1.0, 0.72, 0.34),
		maths.RGB(0.68, 0.88, 1.0),
	}
	wGlows := [4]maths.Light{
		maths.RGB(0.04, 0.018, 0.006),
		maths.RGB(0.75, 0.32, 0.08),
		maths.RGB(1.8, 1.1, 0.42),
		maths.RGB(2.6, 3.2, 4.2),
	}
	wBuckets := mkBuckets("parray-w",
		func(l int) maths.Light { return wCols[l] },
		func(l int) maths.Light { return wGlows[l] },
	)

	phase := spec.Phase
	if raw := os.Getenv("PORCUPINE_PHASE"); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			phase = v
		}
	}
	// Tessellate alternating upright (△) and inverted (▽) equilateral triangles.
	const zEmitter = 0.014
	const eRad = 0.024
	inset := 0.006
	for row := range spec.Rows {
		v := (float64(row) + 0.5) / float64(spec.Rows)
		y0 := -totalH*0.5 + float64(row)*h
		for col := range spec.Cols {
			u := (float64(col) + 0.5) / float64(spec.Cols)
			xLeft := -totalW*0.5 + float64(col)*halfStep
			up := (row+col)%2 == 0
			var v0, v1, v2 maths.Vec
			if up {
				v0 = maths.V(xLeft+inset, y0+inset, 0)
				v1 = maths.V(xLeft+s-inset, y0+inset, 0)
				v2 = maths.V(xLeft+halfStep, y0+h-inset, 0)
			} else {
				v0 = maths.V(xLeft+inset, y0+h-inset, 0)
				v1 = maths.V(xLeft+s-inset, y0+h-inset, 0)
				v2 = maths.V(xLeft+halfStep, y0+inset, 0)
			}
			plateBatch.addTri(v0, v1, v2)

			center := v0.Add(v1).Add(v2).Scale(1.0 / 3.0)
			rig := evalPorcupineArrayRig(u, v, phase)

			// Place 3 corner emitters (R, G, B) + 1 smaller center emitter (W).
			corners := [3]maths.Vec{v0, v1, v2}
			buckets := [3]*meshBatch{
				rBuckets[quantizeLevel(rig.R)],
				gBuckets[quantizeLevel(rig.G)],
				bBuckets[quantizeLevel(rig.B)],
			}
			for k := range 3 {
				pt := center.Add(corners[k].Sub(center).Scale(0.54))
				buckets[k].addTri(
					maths.V(pt.X-eRad, pt.Y-eRad*0.7, zEmitter),
					maths.V(pt.X+eRad, pt.Y-eRad*0.7, zEmitter),
					maths.V(pt.X, pt.Y+eRad*1.05, zEmitter),
				)
			}
			wb := wBuckets[quantizeLevel(rig.W)]
			const wr = eRad * 0.72
			wb.addTri(
				maths.V(center.X-wr, center.Y-wr*0.7, zEmitter+0.002),
				maths.V(center.X+wr, center.Y-wr*0.7, zEmitter+0.002),
				maths.V(center.X, center.Y+wr*1.05, zEmitter+0.002),
			)
		}
	}

	// Emit every non-empty batch as a single shape.Mesh into b.object.native.
	all := make([]*meshBatch, 0, 17)
	all = append(all, plateBatch)
	for _, group := range [4][4]*meshBatch{rBuckets, gBuckets, bBuckets, wBuckets} {
		for _, batch := range group {
			all = append(all, batch)
		}
	}
	emitted := 0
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
		emitted++
	}
	_ = t0
	_ = emitted
}
