package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// HatzegopteryxStudy creates an authored azhdarchid body, head and wing
// surfaces. The parts overlap, and the wing folding is not a material solver.
func HatzegopteryxStudy(fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(fold) || math.IsInf(fold, 0) || fold < 0 || fold > 1 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("hatzegopteryx: invalid pose")
	}
	rig := hatzBuilder{at: at, seconds: seconds, hide: &thing.Material{Name: "invented hide", Colour: maths.RGB(.31, .28, .20), Gloss: .08, Satin: .44}, wing: &thing.Material{Name: "invented wing membrane", Colour: maths.RGB(.30, .20, .13), Gloss: .08, Satin: .45}, bill: &thing.Material{Name: "invented rostrum", Colour: maths.RGB(.23, .17, .12), Gloss: .10, Satin: .38}, eye: &thing.Material{Name: "eye", Colour: maths.RGB(.012, .009, .007), Gloss: .30}}
	if err := rig.loft([]maths.Vec{maths.V(-1.25, 2.55, 0), maths.V(-.9, 2.62, 0), maths.V(-.35, 2.68, 0), maths.V(.3, 2.7, 0), maths.V(.65, 2.85, 0), maths.V(.9, 3.2, 0), maths.V(1.18, 3.6, 0), maths.V(1.45, 3.9, 0)}, [][2]float64{{.04, .05}, {.31, .27}, {.45, .36}, {.38, .31}, {.25, .22}, {.19, .18}, {.16, .14}, {.14, .13}}, rig.hide, 1); err != nil {
		return nil, err
	}
	if err := rig.loft([]maths.Vec{maths.V(1.35, 3.9, 0), maths.V(1.7, 3.98, 0), maths.V(2.15, 3.88, 0), maths.V(2.9, 3.70, 0), maths.V(3.85, 3.46, 0)}, [][2]float64{{.15, .14}, {.32, .27}, {.27, .22}, {.14, .12}, {.012, .01}}, rig.bill, 2); err != nil {
		return nil, err
	}
	for _, side := range []float64{-1, 1} {
		p := hatzNeckPose(maths.V(1.8, 4.03, side*.25), seconds, 1)
		rig.parts = append(rig.parts, thing.Thing{Shape: shape.Sphere{Radius: .045}, Material: rig.eye, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(at))})
		s, e, w, tip, inner := hatzWingControls(fold, seconds, side)
		if err := rig.loft([]maths.Vec{s, e, w, tip}, [][2]float64{{.13, .13}, {.10, .09}, {.075, .07}, {.015, .015}}, rig.hide, 0); err != nil {
			return nil, err
		}
		sheet, err := hatzWingSurface(s, e, w, tip, inner, fold, side)
		if err != nil {
			return nil, err
		}
		rig.parts = append(rig.parts, thing.Thing{Shape: sheet, Material: rig.wing, Motion: thing.Still(at)})
		hip := maths.V(-.88, 2.55, side*.25)
		knee := maths.V(-1, 1.45+.45*(1-fold), side*.40)
		foot := maths.V(-.78, .10+1.35*(1-fold), side*.42)
		if err := rig.loft([]maths.Vec{hip, knee, foot}, [][2]float64{{.16, .14}, {.10, .09}, {.07, .07}}, rig.hide, 0); err != nil {
			return nil, err
		}
		for d := -1; d <= 1; d++ {
			p := foot.Add(maths.V(0, 0, float64(d)*.09))
			q := p.Add(maths.V(.25, -.035, float64(d)*.02))
			if err := rig.loft([]maths.Vec{p, q}, [][2]float64{{.05, .05}, {.01, .01}}, rig.bill, 0); err != nil {
				return nil, err
			}
		}
		if fold > .99 {
			rig.parts = append(rig.parts, thing.Thing{Shape: shape.Sphere{Radius: .1}, Material: rig.hide, Motion: thing.Still(maths.NewSubspace(w, maths.Identity, 1).Within(at))})
		}
	}
	return rig.parts, nil
}

type hatzBuilder struct {
	at                    maths.Subspace
	seconds               float64
	hide, wing, bill, eye *thing.Material
	parts                 []thing.Thing
}

// mode 1 bends the skin continuously, mode 2 carries the rigid head.
func (b *hatzBuilder) loft(c []maths.Vec, r [][2]float64, mat *thing.Material, mode int) error {
	var rings [][]maths.Vec
	for i, p := range c {
		axis := c[min(i+1, len(c)-1)].Sub(c[max(i-1, 0)]).Unit()
		u := axis.Cross(maths.V(0, 0, 1))
		if u.Len() < 1e-9 {
			u = axis.Cross(maths.Up)
		}
		u = u.Unit()
		v := axis.Cross(u).Unit()
		rings = append(rings, sealRing(p, u.Scale(r[i][0]), v.Scale(r[i][1]), func(q maths.Vec) maths.Vec {
			if mode == 0 {
				return q
			}
			weight := 1.0
			if mode == 1 {
				weight = math.Max(0, math.Min(1, (q.Y-2.8)/.9))
			}
			return hatzNeckPose(q, b.seconds, weight)
		}))
	}
	p, e := sealPiece(rings, mat, b.at)
	if e != nil {
		return e
	}
	b.parts = append(b.parts, p)
	return nil
}
func hatzNeckPose(p maths.Vec, seconds, weight float64) maths.Vec {
	a := .12 * weight * math.Sin(2*math.Pi*seconds/3)
	x, y := p.X-.65, p.Y-2.8
	return maths.V(.65+x*math.Cos(a)-y*math.Sin(a), 2.8+x*math.Sin(a)+y*math.Cos(a), p.Z)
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

const hatzSpan, hatzChord = 18, 18

// Anchored sinusoidal boundary and explicit pleats: by-eye geometry inspired
// by Webb's outline, not catenaries, stress, dynamics or biology.
func hatzWingSurface(s, e, w, tip, inner maths.Vec, fold, side float64) (*mesh.Mesh, error) {
	var surface []maths.Vec
	normal := maths.V(0, 1-fold, side*fold).Unit()
	for i := 0; i <= hatzSpan; i++ {
		t := float64(i) / hatzSpan
		var lead maths.Vec
		if t < 1.0/3 {
			lead = hatzMix(s, e, t*3)
		} else if t < 2.0/3 {
			lead = hatzMix(e, w, (t-1.0/3)*3)
		} else {
			lead = hatzMix(w, tip, (t-2.0/3)*3)
		}
		trail := hatzMix(inner, tip, t).Add(maths.V(-.04*t, 0, 0))
		trail = hatzMix(trail, lead, .06*math.Sin(math.Pi*t)*(1-fold))
		trail = hatzMix(trail, lead, .80*fold)
		for j := 0; j <= hatzChord; j++ {
			q := float64(j) / hatzChord
			p := hatzMix(lead, trail, q)
			p.Y += .04 * (1 - fold) * math.Sin(math.Pi*q) * math.Sin(math.Pi*t)
			pleat := .40 * fold * math.Sin(6*math.Pi*q) * math.Sin(math.Pi*t)
			p = p.Add(normal.Scale(pleat))
			surface = append(surface, p)
		}
	}
	off := len(surface)
	points := make([]maths.Vec, 0, 2*off)
	for _, p := range surface {
		points = append(points, p.Add(normal.Scale(.0075)))
	}
	for _, p := range surface {
		points = append(points, p.Sub(normal.Scale(.0075)))
	}
	index := func(i, j int) int { return i*(hatzChord+1) + j }
	var faces [][3]int
	for i := 0; i < hatzSpan; i++ {
		for j := 0; j < hatzChord; j++ {
			a, b, c, d := index(i, j), index(i+1, j), index(i+1, j+1), index(i, j+1)
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d}, [3]int{a + off, c + off, b + off}, [3]int{a + off, d + off, c + off})
		}
	}
	edge := func(a, b int) { faces = append(faces, [3]int{b, a, a + off}, [3]int{b, a + off, b + off}) }
	for j := 0; j < hatzChord; j++ {
		edge(index(0, j+1), index(0, j))
		edge(index(hatzSpan, j), index(hatzSpan, j+1))
	}
	for i := 0; i < hatzSpan; i++ {
		edge(index(i, 0), index(i+1, 0))
		edge(index(i+1, hatzChord), index(i, hatzChord))
	}
	volume := 0.0
	for _, f := range faces {
		volume += points[f[0]].Dot(points[f[1]].Cross(points[f[2]]))
	}
	if volume < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	return mesh.New(points, faces, sealSmoothNormals(points, faces), true)
}
