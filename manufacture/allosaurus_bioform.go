package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// AllosaurusStudy builds an authored Allosaurus fragilis biped. Its trunk is
// a closed loft; overlapping limbs are separate closed lofts, not one skin.
func AllosaurusStudy(seconds float64, place maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("allosaurus: non-finite time")
	}
	skin := &thing.Material{Name: "allosaurus invented neutral hide", Colour: maths.RGB(.28, .30, .22), Gloss: .08, Satin: .4}
	claw := &thing.Material{Name: "authored dark claws", Colour: maths.RGB(.09, .075, .055), Gloss: .12}
	eye := &thing.Material{Name: "authored dark eyes", Colour: maths.RGB(.025, .020, .012), Gloss: .25}
	var parts []thing.Thing
	// x, height, vertical radius, lateral radius; head faces +X.
	var body [][]maths.Vec
	for _, q := range [][4]float64{{-4.2, 1.58, .025, .025}, {-3.8, 1.62, .08, .08}, {-3.1, 1.68, .17, .14}, {-2.2, 1.73, .30, .26}, {-1.35, 1.79, .45, .37}, {-.5, 1.82, .58, .46}, {.35, 1.86, .60, .47}, {.95, 1.93, .49, .39}, {1.45, 2.09, .31, .25}, {1.85, 2.27, .27, .22}, {2.25, 2.33, .36, .27}, {2.70, 2.32, .34, .26}, {3.10, 2.25, .19, .18}, {3.2, 2.24, .03, .05}} {
		body = append(body, sealRing(maths.V(q[0], q[1], 0), maths.V(0, q[2], 0), maths.V(0, 0, q[3]), func(p maths.Vec) maths.Vec { return p }))
	}
	main, err := sealPiece(body, skin, place)
	if err != nil {
		return nil, err
	}
	parts = append(parts, main)
	sphere := func(p maths.Vec, r float64, mat *thing.Material) {
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: r}, Material: mat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(place))})
	}
	addTube := func(points []maths.Vec, radii []float64, mat *thing.Material) error {
		var rings [][]maths.Vec
		for i, p := range points {
			a := points[max(i-1, 0)]
			b := points[min(i+1, len(points)-1)]
			t := b.Sub(a).Unit()
			v := t.Cross(maths.V(0, 0, 1))
			if v.Len() < 1e-6 {
				v = t.Cross(maths.Up)
			}
			v = v.Unit().Scale(radii[i])
			w := t.Cross(v).Unit().Scale(radii[i])
			rings = append(rings, sealRing(p, v, w, func(v maths.Vec) maths.Vec { return v }))
		}
		item, e := sealPiece(rings, mat, place)
		if e != nil {
			return e
		}
		parts = append(parts, item)
		return nil
	}
	for _, side := range []float64{-1, 1} {
		ankle, knee, hip := allosaurusLeg(seconds, side)
		// Muscle envelopes are independent, intersecting pieces in this first pass.
		if err := addTube([]maths.Vec{hip, hip.Add(knee.Sub(hip).Scale(.45)), knee}, []float64{.26, .24, .13}, skin); err != nil {
			return nil, err
		}
		if err := addTube([]maths.Vec{knee, knee.Add(ankle.Sub(knee).Scale(.55)), ankle}, []float64{.14, .11, .075}, skin); err != nil {
			return nil, err
		}
		sphere(knee, .14, skin)
		sphere(ankle, .09, skin)
		footY := ankle.Y - .32
		for toe := -1; toe <= 1; toe++ {
			z := side*.36 + float64(toe)*.12
			a := maths.V(ankle.X, footY+.10, z)
			b := maths.V(ankle.X+.40, footY+.10, z+float64(toe)*.035)
			if err := addTube([]maths.Vec{a, b}, []float64{.10, .055}, skin); err != nil {
				return nil, err
			}
			sphere(b, .055, claw)
		}
		shoulder := maths.V(1.02, 1.74, side*.42)
		elbow := maths.V(.94, 1.40, side*.49)
		wrist := maths.V(1.18, 1.21, side*.46)
		if err := addTube([]maths.Vec{shoulder, elbow, wrist}, []float64{.15, .095, .065}, skin); err != nil {
			return nil, err
		}
		for f := -1; f <= 1; f++ {
			start := wrist.Add(maths.V(0, float64(f)*.045, 0))
			end := start.Add(maths.V(.18, -.10, side*.015))
			if err := addTube([]maths.Vec{start, end}, []float64{.045, .015}, claw); err != nil {
				return nil, err
			}
		}
		sphere(maths.V(2.42, 2.44, side*.25), .045, eye)
	}
	return parts, nil
}

// allosaurusLeg returns ankle, knee and hip for an authored two-second loop.
// The foot stays vertically on y=0 during stance; world X is not locked.
func allosaurusLeg(seconds, side float64) (maths.Vec, maths.Vec, maths.Vec) {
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
		lift = .23 * math.Sin(math.Pi*u)
	}
	hip := maths.V(0, 1.65, side*.36)
	ankle := maths.V(x, .32+lift, side*.36)
	dx, dy := ankle.X-hip.X, ankle.Y-hip.Y
	d := math.Hypot(dx, dy)
	upper, lower := .88, .73
	a := (upper*upper - lower*lower + d*d) / (2 * d)
	h := math.Sqrt(math.Max(0, upper*upper-a*a))
	knee := maths.V(hip.X+a*dx/d-h*dy/d, hip.Y+a*dy/d+h*dx/d, hip.Z)
	return ankle, knee, hip
}
