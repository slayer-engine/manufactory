package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// HatzegopteryxStudy builds an original, highly speculative giant azhdarchid.
// fold=0 extends the wings; fold=1 is a four-supported ground pose. Bone
// lengths and the membrane are not known for the incomplete holotype.
func HatzegopteryxStudy(fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(fold) || math.IsInf(fold, 0) || fold < 0 || fold > 1 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("hatzegopteryx: invalid pose")
	}
	hide := &thing.Material{Name: "invented azhdarchid skin", Colour: maths.RGB(.31, .28, .20), Gloss: .08, Satin: .44}
	wing := &thing.Material{Name: "invented wing membrane", Colour: maths.RGB(.30, .20, .13), Gloss: .08, Satin: .45}
	beak := &thing.Material{Name: "invented edentulous rostrum", Colour: maths.RGB(.23, .17, .12), Gloss: .10, Satin: .38}
	black := &thing.Material{Name: "eye", Colour: maths.RGB(.012, .009, .007), Gloss: .30}
	var parts []thing.Thing
	loft := func(points []maths.Vec, radius [][2]float64, mat *thing.Material) error {
		var rings [][]maths.Vec
		for i, p := range points {
			v := points[min(i+1, len(points)-1)].Sub(points[max(i-1, 0)]).Unit()
			u := v.Cross(maths.V(0, 0, 1))
			if u.Len() < 1e-9 {
				u = v.Cross(maths.Up)
			}
			u = u.Unit()
			w := v.Cross(u).Unit()
			rings = append(rings, sealRing(p, u.Scale(radius[i][0]), w.Scale(radius[i][1]), func(p maths.Vec) maths.Vec { return p }))
		}
		p, e := sealPiece(rings, mat, at)
		if e != nil {
			return e
		}
		parts = append(parts, p)
		return nil
	}
	ball := func(p maths.Vec, r float64, mat *thing.Material) {
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: r}, Material: mat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(at))})
	}
	if err := loft([]maths.Vec{maths.V(-1.25, 2.55, 0), maths.V(-.9, 2.62, 0), maths.V(-.35, 2.68, 0), maths.V(.35, 2.68, 0), maths.V(.65, 2.72, 0)}, [][2]float64{{.04, .05}, {.31, .27}, {.45, .36}, {.39, .32}, {.08, .08}}, hide); err != nil {
		return nil, err
	}
	if err := loft([]maths.Vec{maths.V(.48, 2.72, 0), maths.V(.78, 3.12, 0), maths.V(1.13, 3.59, 0), maths.V(1.45, 3.90, 0)}, [][2]float64{{.22, .20}, {.19, .18}, {.16, .14}, {.14, .13}}, hide); err != nil {
		return nil, err
	}
	if err := loft([]maths.Vec{maths.V(1.36, 3.93, 0), maths.V(1.75, 3.98, 0), maths.V(2.2, 3.88, 0), maths.V(2.9, 3.70, 0), maths.V(3.85, 3.46, 0)}, [][2]float64{{.13, .13}, {.30, .26}, {.26, .21}, {.14, .12}, {.012, .01}}, beak); err != nil {
		return nil, err
	}
	for _, side := range []float64{-1, 1} {
		ball(maths.V(1.80, 4.02, side*.25), .045, black)
		shoulder, elbow, wrist, tip, inner := hatzWingControls(fold, seconds, side)
		if err := loft([]maths.Vec{shoulder, elbow, wrist, tip}, [][2]float64{{.13, .13}, {.10, .09}, {.075, .07}, {.015, .015}}, hide); err != nil {
			return nil, err
		}
		skin, e := hatzMembrane([]maths.Vec{shoulder, elbow, wrist, tip, inner}, .015)
		if e != nil {
			return nil, e
		}
		parts = append(parts, thing.Thing{Shape: skin, Material: wing, Motion: thing.Still(at)})
		// Both hind toes and fore-hands contact y=0 in the authored ground pose.
		hip := maths.V(-.88, 2.55, side*.25)
		knee := maths.V(-1.0, 1.45, side*.40)
		foot := maths.V(-.78, .10, side*.42)
		if fold < 1 {
			foot.Y += 1.35 * (1 - fold)
			knee.Y += .45 * (1 - fold)
		}
		if err := loft([]maths.Vec{hip, knee, foot}, [][2]float64{{.16, .14}, {.10, .09}, {.07, .07}}, hide); err != nil {
			return nil, err
		}
		for digit := -1; digit <= 1; digit++ {
			p := foot.Add(maths.V(0, 0, float64(digit)*.09))
			q := p.Add(maths.V(.25, -.035, float64(digit)*.02))
			if err := loft([]maths.Vec{p, q}, [][2]float64{{.05, .05}, {.01, .01}}, beak); err != nil {
				return nil, err
			}
		}
		if fold > .99 {
			ball(wrist, .10, hide)
		}
	}
	return parts, nil
}
func hatzMix(a, b maths.Vec, t float64) maths.Vec { return a.Scale(1 - t).Add(b.Scale(t)) }
func hatzWingControls(fold, seconds, side float64) (maths.Vec, maths.Vec, maths.Vec, maths.Vec, maths.Vec) {
	flap := .30 * math.Sin(2*math.Pi*seconds/3) * (1 - fold)
	s := maths.V(.32, 2.70, side*.36)
	e := hatzMix(maths.V(.20, 2.75+flap*.2, side*1.45), maths.V(.55, 1.55, side*.65), fold)
	w := hatzMix(maths.V(.15, 2.80+flap*.45, side*2.70), maths.V(1.08, .10, side*.76), fold)
	t := hatzMix(maths.V(-.55, 2.70+flap, side*5.50), maths.V(-.80, 2.25, side*.88), fold)
	inner := hatzMix(maths.V(-1.30, 2.38, side*.46), maths.V(-1.18, 2.36, side*.40), fold)
	return s, e, w, t, inner
}

// Closed thin shell, not a measured physiological membrane. Controls are
// interpolated freely, so extreme folds may self-intersect or stretch.
func hatzMembrane(perimeter []maths.Vec, thickness float64) (*mesh.Mesh, error) {
	n := len(perimeter)
	normal := perimeter[1].Sub(perimeter[0]).Cross(perimeter[n-1].Sub(perimeter[0]))
	if normal.Len() < 1e-8 {
		return nil, fmt.Errorf("hatzegopteryx: collapsed membrane")
	}
	normal = normal.Unit().Scale(thickness / 2)
	center := maths.Vec{}
	for _, p := range perimeter {
		center = center.Add(p)
	}
	center = center.Scale(1 / float64(n))
	p := make([]maths.Vec, 0, 2*n+2)
	for _, v := range perimeter {
		p = append(p, v.Add(normal))
	}
	for _, v := range perimeter {
		p = append(p, v.Sub(normal))
	}
	p = append(p, center.Add(normal), center.Sub(normal))
	top, bottom := 2*n, 2*n+1
	var faces [][3]int
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		faces = append(faces, [3]int{top, i, j}, [3]int{bottom, n + j, n + i}, [3]int{i, n + i, n + j}, [3]int{i, n + j, j})
	}
	vol := 0.0
	for _, f := range faces {
		vol += p[f[0]].Dot(p[f[1]].Cross(p[f[2]]))
	}
	if vol < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	return mesh.New(p, faces, sealSmoothNormals(p, faces), true)
}
