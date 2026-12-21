package manufacture

import (
	"math"
	"math/rand/v2"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// seagrassMeadow builds a dense, multi-species ocean-floor flora tile modeled
// on distillery.yaml's layered `plants:` tussocks (hair-grass, moor-grass,
// rush, heather, and creeping mats) translated to a temperate New Zealand kelp
// forest floor: dense arching/fanning emerald-olive eelgrass tussocks, golden-
// russet macroalgae plumes, deep-teal sea-sedge clumps, rust-crimson coralline
// mounds, and low creeping benthic turf mats that leave little bare silt showing.
type seagrassMeadow struct{}

var seagrassTileBox = maths.NewBox(maths.V(-7.5, -0.1, -7.5), maths.V(7.5, 2.2, 7.5))

// extent returns the fixed tile box, 15 m square and 2.3 m tall. It ignores
// the seed, so every meadow occupies the same bounds.
func (seagrassMeadow) extent(seed) (maths.Box, error) { return seagrassTileBox, nil }

// made builds the meadow for from at the "quick" detail level.
func (seagrassMeadow) made(from seed) (good, error) {
	return seagrassMeadow{}.madeAt(from, "quick")
}

// madeAt builds the meadow for from at the named detail level. The same seed
// number always gives the same meadow.
func (seagrassMeadow) madeAt(from seed, detail string) (good, error) {
	rng := rand.New(rand.NewPCG(uint64(from.number)*7919+17, 0x5ea64a55))

	// 5 layered species buckets + rocky reef & blue/purple kina sea urchins:
	emeraldMat := &thing.Material{Name: "seagrass emerald tussock", Colour: maths.RGB(0.055, 0.16, 0.075), Gloss: 0.14}
	oliveMat := &thing.Material{Name: "seagrass olive moor-plume", Colour: maths.RGB(0.11, 0.14, 0.045), Gloss: 0.12}
	tealMat := &thing.Material{Name: "seagrass deep-teal rush", Colour: maths.RGB(0.032, 0.12, 0.11), Gloss: 0.16}
	rustMat := &thing.Material{Name: "pink-purple coralline algae crust", Colour: maths.RGB(0.32, 0.10, 0.22), Gloss: 0.10}
	ochreMat := &thing.Material{Name: "golden-amber benthic alga", Colour: maths.RGB(0.29, 0.19, 0.055), Gloss: 0.10}
	rockMat := &thing.Material{Name: "dark coralline reef rock", Colour: maths.RGB(0.10, 0.10, 0.11), Gloss: 0.08}
	urchinMat := &thing.Material{Name: "nz kina blue-purple sea urchin", Colour: maths.RGB(0.08, 0.18, 0.42), Gloss: 0.18}

	emerald := &meshBatch{mat: emeraldMat}
	olive := &meshBatch{mat: oliveMat}
	teal := &meshBatch{mat: tealMat}
	rust := &meshBatch{mat: rustMat}
	ochre := &meshBatch{mat: ochreMat}
	rock := &meshBatch{mat: rockMat}
	urchin := &meshBatch{mat: urchinMat}

	// Subtle ambient current bias (keeps clumps radiating in 360° like true
	// tussocks rather than parallel vertical pickets).
	driftX, driftZ := 0.22, 0.14

	// addArchedBlade emits a 2-segment parabolic fanning blade matching
	// distillery.yaml's tuft {lean, bend} silhouette.
	addArchedBlade := func(m *meshBatch, root maths.Vec, height, width, yaw, lean, bend float64) {
		dirX, dirZ := math.Cos(yaw), math.Sin(yaw)
		side := maths.V(-dirZ, 0, dirX)
		p0 := root
		w0 := width * 0.5

		// Mid point bows outward and upward.
		midOut := lean * height * 0.42
		p1 := maths.V(
			root.X+(dirX*midOut+driftX*height*0.18),
			root.Y+height*0.62,
			root.Z+(dirZ*midOut+driftZ*height*0.18),
		)
		w1 := w0 * 0.65

		// Tip droops gracefully past the midpoint like a real tussock blade.
		tipOut := (lean + bend*0.65) * height * 0.85
		p2 := maths.V(
			root.X+(dirX*tipOut+driftX*height*0.42),
			root.Y+height*(1.0-0.28*bend),
			root.Z+(dirZ*tipOut+driftZ*height*0.42),
		)

		l0, r0 := p0.Sub(side.Scale(w0)), p0.Add(side.Scale(w0))
		l1, r1 := p1.Sub(side.Scale(w1)), p1.Add(side.Scale(w1))
		n0 := r0.Sub(l0).Cross(p1.Sub(l0)).Unit()
		m.addTriN(l0, r0, r1, n0)
		m.addTriN(l0, r1, l1, n0)
		n1 := r1.Sub(l1).Cross(p2.Sub(l1)).Unit()
		m.addTriN(l1, r1, p2, n1)
	}

	// Patch field (smooth sin/cos clusters echoing distillery.yaml's patches:).
	patchAt := func(x, z, freq, phase float64) float64 {
		return 0.5 + 0.5*math.Sin(x*freq+phase)*math.Cos(z*freq*0.85-phase*0.6)
	}

	cells, span := 24, 14.0
	if detail == "demo" {
		cells = 30
	} else if detail == "hull" {
		cells = 14
	}
	step := span / float64(cells)

	for ix := range cells {
		for iz := range cells {
			cx := -span*0.5 + (float64(ix)+rng.Float64())*step
			cz := -span*0.5 + (float64(iz)+rng.Float64())*step
			clumpCenter := maths.V(cx, -0.02, cz)

			pOchre := patchAt(cx, cz, 0.45, 0.7)
			pRust := patchAt(cx, cz, 0.55, 2.3)

			// Pick dominant layered species for this cell's tussock.
			var mat *meshBatch
			var blades int
			var hMin, hSpan, wBase, foot, lean, bend float64
			switch {
			case pRust > 0.72:
				// Low dense red-rust coralline mound (like heather).
				mat, blades = rust, 26
				hMin, hSpan, wBase, foot, lean, bend = 0.22, 0.34, 0.085, 0.36, 0.55, 0.50
			case pOchre > 0.70:
				// Golden-russet plume tussock (like purple moor-grass).
				mat, blades = ochre, 24
				hMin, hSpan, wBase, foot, lean, bend = 0.42, 0.65, 0.075, 0.30, 0.48, 0.55
			case (ix+iz)%3 == 0:
				// Deep-teal upright sea-sedge clump (like soft rush).
				mat, blades = teal, 22
				hMin, hSpan, wBase, foot, lean, bend = 0.55, 0.90, 0.068, 0.24, 0.32, 0.38
			case (ix+iz)%2 == 0:
				// Olive arching eelgrass tussock.
				mat, blades = olive, 26
				hMin, hSpan, wBase, foot, lean, bend = 0.40, 0.72, 0.078, 0.32, 0.52, 0.58
			default:
				// Lush emerald tussock (primary carpet).
				mat, blades = emerald, 28
				hMin, hSpan, wBase, foot, lean, bend = 0.38, 0.70, 0.082, 0.34, 0.55, 0.60
			}

			for range blades {
				yaw := rng.Float64() * fullTurn
				rFoot := foot * math.Sqrt(rng.Float64())
				root := clumpCenter.Add(maths.V(math.Cos(yaw)*rFoot, 0, math.Sin(yaw)*rFoot))
				h := hMin + hSpan*rng.Float64()
				w := wBase * (0.75 + 0.55*rng.Float64())
				l := lean * (0.75 + 0.65*rng.Float64())
				bd := bend * (0.70 + 0.70*rng.Float64())
				addArchedBlade(mat, root, h, w, yaw, l, bd)
			}

			// Creeping benthic low mat blades (like crowberry) hiding bare silt.
			for range 6 {
				yaw := rng.Float64() * fullTurn
				rFoot := 0.45 * math.Sqrt(rng.Float64())
				root := clumpCenter.Add(maths.V(math.Cos(yaw)*rFoot, 0, math.Sin(yaw)*rFoot))
				addArchedBlade(emerald, root, 0.14+0.16*rng.Float64(), 0.11, yaw, 0.85, 0.65)
			}
		}
	}

	// Scatter craggy reef rocks encrusted with blue/purple kina sea urchins
	// and pink-purple coralline algae crusts (matching underwater reef photos).
	for range 16 {
		rx := -span*0.46 + rng.Float64()*span*0.92
		rz := -span*0.46 + rng.Float64()*span*0.92
		rr := 0.45 + 0.85*rng.Float64()
		rh := 0.25 + 0.55*rng.Float64()
		rock.addBoxAt(maths.V(rx, rh*0.32, rz), maths.V(rr*1.4, rh, rr*1.2))
		// Cluster of spiny kina sea urchins atop and around the rock.
		for range 5 + rng.IntN(6) {
			ang := rng.Float64() * fullTurn
			ur := rr * (0.25 + 0.55*rng.Float64())
			uc := maths.V(rx+math.Cos(ang)*ur, rh*0.76, rz+math.Sin(ang)*ur)
			urchin.addBlendNode(uc, 0.085+0.045*rng.Float64())
			for range 10 {
				theta := rng.Float64() * fullTurn
				phi := 0.2 + rng.Float64()*1.25
				dir := maths.V(math.Cos(theta)*math.Sin(phi), math.Cos(phi), math.Sin(theta)*math.Sin(phi))
				urchin.addStrut(uc, uc.Add(dir.Scale(0.18+0.12*rng.Float64())), 0.012, 4)
			}
		}
	}

	out := good{extent: &seagrassTileBox}
	for _, batch := range []*meshBatch{emerald, olive, teal, rust, ochre, rock, urchin} {
		if len(batch.faces) == 0 {
			continue
		}
		mesh, err := shape.NewSurfaceMesh(batch.verts, batch.faces, batch.norms)
		if err != nil {
			return good{}, err
		}
		out.native = append(out.native, thing.Thing{
			Shape:    mesh,
			Material: batch.mat,
			Motion:   thing.Still(maths.Local()),
		})
	}
	return out, nil
}
