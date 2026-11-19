package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// AllosaurusStudy is an original form with one tail-to-skull skin and
// separate, overlapping limb/jaw/claw surfaces. Appearance is conjectural.
func AllosaurusStudy(seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("allosaurus: non-finite time")
	}
	root := maths.NewSubspace(maths.V(seconds*(.56/1.2), 0, 0), maths.Identity, 1).Within(at)
	skin := &thing.Material{Name: "allosaurus authored skin", Colour: maths.RGB(.24, .26, .18), Gloss: .07, Satin: .48}
	keratin := &thing.Material{Name: "allosaurus speculative claws", Colour: maths.RGB(.08, .065, .045), Gloss: .12}
	black := &thing.Material{Name: "allosaurus eye", Colour: maths.RGB(.012, .01, .008), Gloss: .3}
	var out []thing.Thing
	add := func(centers []maths.Vec, radii [][2]float64, mat *thing.Material) error {
		var rings [][]maths.Vec
		for i, p := range centers {
			axis := centers[min(i+1, len(centers)-1)].Sub(centers[max(i-1, 0)]).Unit()
			u := axis.Cross(maths.V(0, 0, 1))
			if u.Len() < 1e-9 {
				u = axis.Cross(maths.Up)
			}
			u = u.Unit()
			v := axis.Cross(u).Unit()
			rings = append(rings, sealRing(p, u.Scale(radii[i][0]), v.Scale(radii[i][1]), func(p maths.Vec) maths.Vec { return p }))
		}
		made, err := sealPiece(rings, mat, root)
		if err != nil {
			return err
		}
		out = append(out, made)
		return nil
	}
	dot := func(p maths.Vec, r float64, mat *thing.Material) {
		out = append(out, thing.Thing{Shape: shape.Sphere{Radius: r}, Material: mat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(root))})
	}
	// New smooth continuous backbone profile: x,y,height,width.
	knots := [][4]float64{{-4.2, 1.56, .02, .02}, {-3.7, 1.61, .09, .08}, {-3, 1.66, .20, .15}, {-2.2, 1.72, .33, .25}, {-1.5, 1.79, .47, .34}, {-.8, 1.85, .60, .45}, {-.2, 1.88, .67, .49}, {.5, 1.91, .63, .47}, {1.05, 1.95, .49, .38}, {1.4, 2.06, .33, .26}, {1.75, 2.23, .26, .22}, {2.05, 2.34, .29, .23}, {2.30, 2.39, .39, .26}, {2.65, 2.37, .35, .25}, {2.95, 2.30, .26, .19}, {3.18, 2.25, .10, .10}, {3.2, 2.24, .02, .02}}
	var c []maths.Vec
	var r [][2]float64
	for i := 0; i < len(knots)-1; i++ {
		for k := 0; k < 4; k++ {
			t := float64(k) / 4
			a, b := knots[i], knots[i+1]
			v := maths.V(a[0]+(b[0]-a[0])*t, a[1]+(b[1]-a[1])*t, 0)
			ry := alfaHermite(knots[max(i-1, 0)][2], a[2], b[2], knots[min(i+2, len(knots)-1)][2], t)
			rz := alfaHermite(knots[max(i-1, 0)][3], a[3], b[3], knots[min(i+2, len(knots)-1)][3], t)
			c = append(c, v)
			r = append(r, [2]float64{ry, rz})
		}
	}
	end := knots[len(knots)-1]
	c = append(c, maths.V(end[0], end[1], 0))
	r = append(r, [2]float64{end[2], end[3]})
	if err := add(c, r, skin); err != nil {
		return nil, err
	}
	// Lower jaw remains a separate piece, the reference does not prove its skin.
	if err := add([]maths.Vec{maths.V(2.02, 2.11, 0), maths.V(2.4, 2.08, 0), maths.V(2.85, 2.10, 0), maths.V(3.12, 2.18, 0)}, [][2]float64{{.08, .13}, {.11, .17}, {.09, .14}, {.025, .035}}, skin); err != nil {
		return nil, err
	}
	for _, side := range []float64{-1, 1} {
		hip, knee, ankle, heel := allosaurusLeg(seconds, side)
		// Deep overlapping hip root and a single multi-section leg envelope.
		inside := hip.Add(maths.V(-.10, .14, -side*.09))
		mid := hip.Add(knee.Sub(hip).Scale(.47))
		shin := knee.Add(ankle.Sub(knee).Scale(.55))
		if err := add([]maths.Vec{inside, hip, mid, knee, shin, ankle, heel}, [][2]float64{{.28, .25}, {.31, .24}, {.27, .22}, {.155, .14}, {.12, .105}, {.09, .085}, {.10, .09}}, skin); err != nil {
			return nil, err
		}
		for toe := -1; toe <= 1; toe++ {
			z := side*.36 + float64(toe)*.13
			p := maths.V(heel.X, heel.Y, z)
			q := p.Add(maths.V(.43, 0, float64(toe)*.06))
			tip := q.Add(maths.V(.16, -.025, float64(toe)*.02))
			if err := add([]maths.Vec{p, p.Add(q.Sub(p).Scale(.5)), q}, [][2]float64{{.095, .085}, {.07, .06}, {.045, .04}}, skin); err != nil {
				return nil, err
			}
			if err := add([]maths.Vec{q, tip}, [][2]float64{{.045, .04}, {.006, .006}}, keratin); err != nil {
				return nil, err
			}
		}
		sh := maths.V(1.0, 1.75, side*.38)
		el := maths.V(.93, 1.40, side*.48)
		wr := maths.V(1.16, 1.22, side*.44)
		if err := add([]maths.Vec{sh, el, wr}, [][2]float64{{.15, .13}, {.10, .09}, {.065, .055}}, skin); err != nil {
			return nil, err
		}
		for f := -1; f <= 1; f++ {
			p := wr.Add(maths.V(0, float64(f)*.045, 0))
			q := p.Add(maths.V(.20, -.11, -side*.025))
			if err := add([]maths.Vec{p, q, q.Add(maths.V(.06, -.07, 0))}, [][2]float64{{.04, .04}, {.022, .022}, {.006, .006}}, keratin); err != nil {
				return nil, err
			}
		}
		dot(maths.V(2.25, 2.48, side*.255), .04, black)
		if err := add([]maths.Vec{maths.V(2.16, 2.57, side*.22), maths.V(2.26, 2.69, side*.22)}, [][2]float64{{.075, .065}, {.012, .012}}, skin); err != nil {
			return nil, err
		}
	}
	return out, nil
}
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
	upper, lower := .88, .73
	a := (upper*upper - lower*lower + d*d) / (2 * d)
	h := math.Sqrt(math.Max(0, upper*upper-a*a))
	knee := maths.V(hip.X+a*dx/d-h*dy/d, hip.Y+a*dy/d+h*dx/d, hip.Z)
	return hip, knee, ankle, heel
}
