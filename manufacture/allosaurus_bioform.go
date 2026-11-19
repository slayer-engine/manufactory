package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// AllosaurusStudy reconstructs the second original walking study. Separate
// closed parts intersect; the model is not a continuous whole-animal mesh.
func AllosaurusStudy(seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("allosaurus: non-finite time")
	}
	root := maths.NewSubspace(maths.V(seconds*(.56/1.2), 0, 0), maths.Identity, 1).Within(at)
	hide := &thing.Material{Name: "invented neutral allosaur hide", Colour: maths.RGB(.25, .27, .19), Gloss: .08, Satin: .45}
	dark := &thing.Material{Name: "invented claw and mouth", Colour: maths.RGB(.07, .065, .045), Gloss: .12}
	eye := &thing.Material{Name: "allosaur eye", Colour: maths.RGB(.012, .01, .008), Gloss: .3}
	parts := []thing.Thing{}
	add := func(centers []maths.Vec, radii [][2]float64, mat *thing.Material) error {
		var rings [][]maths.Vec
		for i, p := range centers {
			t := centers[min(i+1, len(centers)-1)].Sub(centers[max(i-1, 0)]).Unit()
			v := t.Cross(maths.V(0, 0, 1))
			if v.Len() < 1e-8 {
				v = t.Cross(maths.Up)
			}
			v = v.Unit()
			w := t.Cross(v).Unit()
			rings = append(rings, sealRing(p, v.Scale(radii[i][0]), w.Scale(radii[i][1]), func(p maths.Vec) maths.Vec { return p }))
		}
		part, e := sealPiece(rings, mat, root)
		if e != nil {
			return e
		}
		parts = append(parts, part)
		return nil
	}
	ball := func(p maths.Vec, r float64, mat *thing.Material) {
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: r}, Material: mat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(root))})
	}
	// Tail to neck: visible masses use repeated curved cross sections.
	centers := []maths.Vec{maths.V(-4.2, 1.56, 0), maths.V(-3.7, 1.61, 0), maths.V(-3, 1.66, 0), maths.V(-2.2, 1.72, 0), maths.V(-1.5, 1.79, 0), maths.V(-.8, 1.85, 0), maths.V(-.2, 1.88, 0), maths.V(.5, 1.91, 0), maths.V(1.05, 1.95, 0), maths.V(1.42, 2.06, 0), maths.V(1.75, 2.22, 0), maths.V(2.0, 2.34, 0)}
	radii := [][2]float64{{.02, .02}, {.09, .07}, {.20, .14}, {.34, .26}, {.47, .34}, {.60, .45}, {.67, .49}, {.63, .47}, {.49, .38}, {.33, .26}, {.25, .21}, {.23, .20}}
	if err := add(centers, radii, hide); err != nil {
		return nil, err
	}
	// A distinct deep skull and lower jaw, both modeled rather than imported.
	if err := add([]maths.Vec{maths.V(1.90, 2.37, 0), maths.V(2.12, 2.39, 0), maths.V(2.50, 2.36, 0), maths.V(2.90, 2.32, 0), maths.V(3.18, 2.28, 0)}, [][2]float64{{.22, .20}, {.36, .27}, {.35, .25}, {.27, .20}, {.08, .09}}, hide); err != nil {
		return nil, err
	}
	if err := add([]maths.Vec{maths.V(2.0, 2.13, 0), maths.V(2.42, 2.10, 0), maths.V(2.88, 2.10, 0), maths.V(3.15, 2.18, 0)}, [][2]float64{{.09, .15}, {.12, .18}, {.10, .14}, {.035, .04}}, hide); err != nil {
		return nil, err
	}
	for _, side := range []float64{-1, 1} {
		hip, knee, ankle, heel := allosaurusLeg(seconds, side)
		if err := add([]maths.Vec{hip, hip.Add(knee.Sub(hip).Scale(.45)), knee, knee.Add(ankle.Sub(knee).Scale(.55)), ankle, heel}, [][2]float64{{.31, .24}, {.29, .23}, {.16, .14}, {.13, .105}, {.09, .085}, {.105, .09}}, hide); err != nil {
			return nil, err
		}
		for toe := -1; toe <= 1; toe++ {
			z := side*.36 + float64(toe)*.12
			p := maths.V(heel.X, heel.Y, z)
			q := p.Add(maths.V(.40, 0, float64(toe)*.045))
			if err := add([]maths.Vec{p, p.Add(q.Sub(p).Scale(.5)), q}, [][2]float64{{.095, .085}, {.075, .065}, {.045, .04}}, hide); err != nil {
				return nil, err
			}
			if err := add([]maths.Vec{q, q.Add(maths.V(.14, -.025, 0))}, [][2]float64{{.045, .04}, {.008, .008}}, dark); err != nil {
				return nil, err
			}
		}
		sh := maths.V(1.0, 1.73, side*.4)
		el := maths.V(.93, 1.39, side*.48)
		wr := maths.V(1.16, 1.22, side*.44)
		if err := add([]maths.Vec{sh, el, wr}, [][2]float64{{.15, .13}, {.10, .09}, {.065, .055}}, hide); err != nil {
			return nil, err
		}
		for f := -1; f <= 1; f++ {
			p := wr.Add(maths.V(0, float64(f)*.045, 0))
			q := p.Add(maths.V(.19, -.11, -side*.02))
			if err := add([]maths.Vec{p, q, q.Add(maths.V(.06, -.06, 0))}, [][2]float64{{.04, .04}, {.025, .025}, {.008, .008}}, dark); err != nil {
				return nil, err
			}
		}
		ball(maths.V(2.23, 2.49, side*.26), .04, eye)
		if err := add([]maths.Vec{maths.V(2.12, 2.55, side*.22), maths.V(2.23, 2.68, side*.22)}, [][2]float64{{.08, .07}, {.012, .012}}, hide); err != nil {
			return nil, err
		}
		// A dark line merely indicates the jaw; not a tooth reconstruction.
		if err := add([]maths.Vec{maths.V(2.08, 2.18, side*.20), maths.V(2.55, 2.15, side*.20), maths.V(3.08, 2.20, side*.11)}, [][2]float64{{.012, .012}, {.012, .012}, {.006, .006}}, dark); err != nil {
			return nil, err
		}
	}
	return parts, nil
}

// A stance foot cancels root translation; the loop speed is .56m per 1.2s.
// This is a contact constraint, not a solution for forces or balance.
func allosaurusLeg(seconds, side float64) (maths.Vec, maths.Vec, maths.Vec, maths.Vec) {
	phase := math.Mod(seconds/2, 1)
	if phase < 0 {
		phase++
	}
	if side > 0 {
		phase = math.Mod(phase+.5, 1)
	}
	x, lift := 0.0, 0.0
	if phase < .6 {
		x = .28 - .56*phase/.6
	} else {
		u := (phase - .6) / .4
		x = -.28 + .56*u
		lift = .20 * math.Sin(math.Pi*u)
	}
	hip := maths.V(0, 1.65, side*.36)
	ankle := maths.V(x, .40+lift, side*.36)
	heel := maths.V(x, .095+lift, side*.36)
	dx, dy := ankle.X-hip.X, ankle.Y-hip.Y
	d := math.Hypot(dx, dy)
	u, l := .88, .73
	a := (u*u - l*l + d*d) / (2 * d)
	h := math.Sqrt(math.Max(0, u*u-a*a))
	knee := maths.V(hip.X+a*dx/d-h*dy/d, hip.Y+a*dy/d+h*dx/d, hip.Z)
	return hip, knee, ankle, heel
}
