package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// HatzegopteryxStudy is an original azhdarchid study. Its body, limbs and
// thin membranes are separate intersecting pieces, not a single closed skin.
func HatzegopteryxStudy(fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(fold) || math.IsInf(fold, 0) || fold < 0 || fold > 1 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("hatzegopteryx: invalid pose")
	}
	hide := &thing.Material{Name: "invented hide", Colour: maths.RGB(.31, .28, .20), Gloss: .08, Satin: .44}
	wing := &thing.Material{Name: "inferred wing membrane", Colour: maths.RGB(.30, .20, .13), Gloss: .08, Satin: .45}
	beak := &thing.Material{Name: "invented bill", Colour: maths.RGB(.23, .17, .12), Gloss: .10, Satin: .38}
	black := &thing.Material{Name: "eye", Colour: maths.RGB(.012, .009, .007), Gloss: .30}
	var pieces []thing.Thing
	appendLoft := func(c []maths.Vec, r [][2]float64, mat *thing.Material) error {
		var rings [][]maths.Vec
		for i, p := range c {
			v := c[min(i+1, len(c)-1)].Sub(c[max(i-1, 0)]).Unit()
			a := v.Cross(maths.V(0, 0, 1))
			if a.Len() < 1e-9 {
				a = v.Cross(maths.Up)
			}
			a = a.Unit()
			b := v.Cross(a).Unit()
			rings = append(rings, sealRing(p, a.Scale(r[i][0]), b.Scale(r[i][1]), func(q maths.Vec) maths.Vec { return q }))
		}
		obj, e := sealPiece(rings, mat, at)
		if e != nil {
			return e
		}
		pieces = append(pieces, obj)
		return nil
	}
	dot := func(p maths.Vec, r float64, mat *thing.Material) {
		pieces = append(pieces, thing.Thing{Shape: shape.Sphere{Radius: r}, Material: mat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(at))})
	}
	if err := appendLoft([]maths.Vec{maths.V(-1.25, 2.55, 0), maths.V(-.9, 2.62, 0), maths.V(-.35, 2.68, 0), maths.V(.3, 2.7, 0), maths.V(.65, 2.85, 0), maths.V(.9, 3.2, 0), maths.V(1.18, 3.6, 0), maths.V(1.45, 3.9, 0)}, [][2]float64{{.04, .05}, {.31, .27}, {.45, .36}, {.38, .31}, {.25, .22}, {.19, .18}, {.16, .14}, {.14, .13}}, hide); err != nil {
		return nil, err
	}
	if err := appendLoft([]maths.Vec{maths.V(1.35, 3.9, 0), maths.V(1.70, 3.98, 0), maths.V(2.15, 3.88, 0), maths.V(2.9, 3.70, 0), maths.V(3.85, 3.46, 0)}, [][2]float64{{.15, .14}, {.32, .27}, {.27, .22}, {.14, .12}, {.012, .01}}, beak); err != nil {
		return nil, err
	}
	for _, side := range []float64{-1, 1} {
		dot(maths.V(1.8, 4.03, side*.25), .045, black)
		shoulder, elbow, wrist, tip, inner := hatzWingControls(fold, seconds, side)
		if err := appendLoft([]maths.Vec{shoulder, elbow, wrist, tip}, [][2]float64{{.13, .13}, {.10, .09}, {.075, .07}, {.015, .015}}, hide); err != nil {
			return nil, err
		}
		shell, e := hatzWingSurface(shoulder, elbow, wrist, tip, inner, fold, side)
		if e != nil {
			return nil, e
		}
		pieces = append(pieces, thing.Thing{Shape: shell, Material: wing, Motion: thing.Still(at)})
		hip := maths.V(-.88, 2.55, side*.25)
		knee := maths.V(-1, 1.45, side*.40)
		foot := maths.V(-.78, .10, side*.42)
		if fold < 1 {
			foot.Y += 1.35 * (1 - fold)
			knee.Y += .45 * (1 - fold)
		}
		if err := appendLoft([]maths.Vec{hip, knee, foot}, [][2]float64{{.16, .14}, {.10, .09}, {.07, .07}}, hide); err != nil {
			return nil, err
		}
		for digit := -1; digit <= 1; digit++ {
			p := foot.Add(maths.V(0, 0, float64(digit)*.09))
			q := p.Add(maths.V(.25, -.035, float64(digit)*.02))
			if err := appendLoft([]maths.Vec{p, q}, [][2]float64{{.05, .05}, {.01, .01}}, beak); err != nil {
				return nil, err
			}
		}
		if fold > .99 {
			dot(wrist, .10, hide)
		}
	}
	return pieces, nil
}
func hatzMix(a, b maths.Vec, t float64) maths.Vec { return a.Scale(1 - t).Add(b.Scale(t)) }
func hatzWingControls(fold, seconds, side float64) (maths.Vec, maths.Vec, maths.Vec, maths.Vec, maths.Vec) {
	s := maths.V(.32, 2.70, side*.36)
	w := hatzMix(maths.V(.15, 2.80, side*2.70), maths.V(1.08, .10, side*.76), fold)
	v := w.Sub(s)
	d := v.Len()
	u := v.Unit()
	l1, l2 := 1.35, 1.45
	a := (l1*l1 - l2*l2 + d*d) / (2 * d)
	h := math.Sqrt(math.Max(0, l1*l1-a*a))
	forward := maths.V(1, 0, 0).Sub(u.Scale(u.Dot(maths.V(1, 0, 0)))).Unit()
	e := s.Add(u.Scale(a)).Add(forward.Scale(h))
	flap := .1 * math.Sin(2*math.Pi*seconds/3) * (1 - fold)
	flight := maths.V(-.25, flap, side).Unit()
	ground := maths.V(-1.88, 2.15, side*.12).Unit()
	tip := w.Add(hatzMix(flight, ground, fold).Unit().Scale(2.85))
	inner := hatzMix(maths.V(-1.3, 2.38, side*.46), maths.V(-1.18, 2.36, side*.40), fold)
	return s, e, w, tip, inner
}

// A connected span/chord surface replaces the previous central triangle fan.
// Fold compression is invented and not a tissue or stress simulation.
func hatzWingSurface(s, e, w, tip, inner maths.Vec, fold, side float64) (*mesh.Mesh, error) {
	const span, chord = 18, 6
	top := make([]maths.Vec, 0, (span+1)*(chord+1))
	normal := maths.V(0, 1-fold, side*fold).Unit().Scale(.0075)
	for i := 0; i <= span; i++ {
		t := float64(i) / span
		var lead maths.Vec
		if t < 1.0/3 {
			lead = hatzMix(s, e, t*3)
		} else if t < 2.0/3 {
			lead = hatzMix(e, w, (t-1.0/3)*3)
		} else {
			lead = hatzMix(w, tip, (t-2.0/3)*3)
		}
		trail := hatzMix(inner, tip, t).Add(maths.V(-.04*t, 0, 0))
		trail = hatzMix(trail, lead, .80*fold)
		for j := 0; j <= chord; j++ {
			q := float64(j) / chord
			p := hatzMix(lead, trail, q)
			p.Y += .04 * (1 - fold) * math.Sin(math.Pi*q) * math.Sin(math.Pi*t)
			top = append(top, p)
		}
	}
	count := len(top)
	points := make([]maths.Vec, 0, count*2)
	for _, p := range top {
		points = append(points, p.Add(normal))
	}
	for _, p := range top {
		points = append(points, p.Sub(normal))
	}
	idx := func(i, j int) int { return i*(chord+1) + j }
	var faces [][3]int
	for i := 0; i < span; i++ {
		for j := 0; j < chord; j++ {
			a, b, c, d := idx(i, j), idx(i+1, j), idx(i+1, j+1), idx(i, j+1)
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d}, [3]int{a + count, c + count, b + count}, [3]int{a + count, d + count, c + count})
		}
	}
	edge := func(a, b int) { faces = append(faces, [3]int{b, a, a + count}, [3]int{b, a + count, b + count}) }
	for j := 0; j < chord; j++ {
		edge(idx(0, j+1), idx(0, j))
		edge(idx(span, j), idx(span, j+1))
	}
	for i := 0; i < span; i++ {
		edge(idx(i, 0), idx(i+1, 0))
		edge(idx(i+1, chord), idx(i, chord))
	}
	v := 0.0
	for _, f := range faces {
		v += points[f[0]].Dot(points[f[1]].Cross(points[f[2]]))
	}
	if v < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	return mesh.New(points, faces, sealSmoothNormals(points, faces), true)
}
