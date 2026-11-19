package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// HatzSweep is an independent explicit-skin azhdarchid shape study. It uses
// authored controls, not a measured specimen, flight dynamics or a cloth model.
func HatzSweep(fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(fold) || math.IsInf(fold, 0) || fold < 0 || fold > 1 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("hatz sweep: invalid pose")
	}
	hide := &thing.Material{Name: "invented hide", Colour: maths.RGB(.27, .25, .19), Satin: .45}
	wing := &thing.Material{Name: "inferred membrane", Colour: maths.RGB(.29, .19, .13), Satin: .48}
	dark := &thing.Material{Name: "invented eyes and claws", Colour: maths.RGB(.07, .05, .035), Satin: .35}
	body, err := hatzSweepBody(seconds)
	if err != nil {
		return nil, err
	}
	out := []thing.Thing{{Shape: body, Material: hide, Motion: thing.Still(at)}}
	capsule := func(a, b maths.Vec, r float64, mat *thing.Material) error {
		v := b.Sub(a)
		u := v.Cross(maths.V(0, 0, 1))
		if u.Len() < 1e-9 {
			u = v.Cross(maths.Up)
		}
		u = u.Unit().Scale(r)
		w := v.Cross(u).Unit().Scale(r)
		rings := [][]maths.Vec{sealRing(a, u, w, func(v maths.Vec) maths.Vec { return v }), sealRing(b, u.Scale(.6), w.Scale(.6), func(v maths.Vec) maths.Vec { return v })}
		p, e := sealPiece(rings, mat, at)
		if e != nil {
			return e
		}
		out = append(out, p)
		return nil
	}
	for _, side := range []float64{-1, 1} {
		j := hatzSweepWingJoints(fold, seconds, side)
		for i := 0; i < 3; i++ {
			if err := capsule(j[i], j[i+1], .11-.025*float64(i), hide); err != nil {
				return nil, err
			}
		}
		membrane, e := hatzSweepWing(j, fold, side)
		if e != nil {
			return nil, e
		}
		out = append(out, thing.Thing{Shape: membrane, Material: wing, Motion: thing.Still(at)})
		hip := maths.V(-.72, 2.55, side*.30)
		knee := maths.V(-1.02, 1.42+.4*(1-fold), side*.42)
		ankle := maths.V(-.78, .06+1.1*(1-fold), side*.45)
		if err := capsule(hip, knee, .13, hide); err != nil {
			return nil, err
		}
		if err := capsule(knee, ankle, .10, hide); err != nil {
			return nil, err
		}
		for d := -1; d <= 1; d++ {
			p := ankle.Add(maths.V(0, 0, .09*float64(d)))
			q := p.Add(maths.V(.27, 0, .025*float64(d)))
			if err := capsule(p, q, .06, dark); err != nil {
				return nil, err
			}
		}
		if fold > .999 {
			out = append(out, thing.Thing{Shape: shape.Sphere{Radius: .105}, Material: hide, Motion: thing.Still(maths.NewSubspace(j[2], maths.Identity, 1).Within(at))})
		}
		p := hatzSweepPose(maths.V(1.82, 3.98, side*.23), seconds)
		out = append(out, thing.Thing{Shape: shape.Sphere{Radius: .045}, Material: dark, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(at))})
	}
	return out, nil
}
func hatzSweepSmooth(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}
func hatzSweepPose(p maths.Vec, seconds float64) maths.Vec {
	weight := hatzSweepSmooth(.2, 1.5, p.X)
	ang := .1 * weight * math.Sin(seconds*2*math.Pi/3)
	x, y := p.X-.2, p.Y-2.7
	return maths.V(.2+x*math.Cos(ang)-y*math.Sin(ang), 2.7+x*math.Sin(ang)+y*math.Cos(ang), p.Z)
}
func hatzSweepBody(seconds float64) (*mesh.Mesh, error) {
	const nx, around = 96, 32
	var rest, posed []maths.Vec
	var faces [][3]int
	for i := 0; i <= nx; i++ {
		x := -1.3 + 5.2*float64(i)/nx
		y := 2.66 + 1.25*hatzSweepSmooth(.15, 1.6, x) - .52*hatzSweepSmooth(2.0, 3.9, x)
		g := func(c, w float64) float64 { return math.Exp(-math.Pow((x-c)/w, 4)) }
		ry := .025 + .39*g(-.4, .85) + .16*g(.9, .75) + .24*g(1.8, .55) + .12*math.Exp(-math.Pow((x-2.7)/.8, 2))
		rz := .72 * ry
		for k := 0; k < around; k++ {
			a := 2 * math.Pi * float64(k) / around
			p := maths.V(x, y+ry*math.Cos(a), rz*math.Sin(a))
			rest = append(rest, p)
			posed = append(posed, hatzSweepPose(p, seconds))
		}
	}
	for i := 0; i < nx; i++ {
		for k := 0; k < around; k++ {
			a, b := i*around+k, i*around+(k+1)%around
			c, d := b+around, a+around
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	for _, i := range []int{0, nx} {
		x := -1.3
		if i == nx {
			x = 3.9
		}
		y := 2.66 + 1.25*hatzSweepSmooth(.15, 1.6, x) - .52*hatzSweepSmooth(2, 3.9, x)
		p := maths.V(x, y, 0)
		n := len(rest)
		rest = append(rest, p)
		posed = append(posed, hatzSweepPose(p, seconds))
		for k := 0; k < around; k++ {
			q := (k + 1) % around
			if i == 0 {
				faces = append(faces, [3]int{n, q, k})
			} else {
				faces = append(faces, [3]int{n, i*around + k, i*around + q})
			}
		}
	}
	volume := 0.0
	for _, f := range faces {
		volume += posed[f[0]].Dot(posed[f[1]].Cross(posed[f[2]]))
	}
	if volume < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	return mesh.NewWithRestPoints(posed, rest, faces, sealSmoothNormals(posed, faces), true)
}
func hatzSweepWingJoints(fold, seconds, side float64) [4]maths.Vec {
	s := maths.V(.15, 2.75, side*.35)
	angle := 1.15 * fold
	forward := func(length float64) maths.Vec {
		return maths.V(0, -length*math.Sin(angle), side*length*math.Cos(angle))
	}
	e := s.Add(forward(1.35))
	w := e.Add(forward(1.55))
	fingerAngle := 1.45 * fold
	lift := .06 * (1 - fold) * math.Sin(seconds*2*math.Pi/3)
	direction := maths.V(-.28, math.Sin(fingerAngle)+lift, side*math.Cos(fingerAngle)).Unit()
	return [4]maths.Vec{s, e, w, w.Add(direction.Scale(2.35))}
}

// Three adjacent wing patches share indexed anchors and a shallow drawn-in
// trailing boundary. The boundary is an authored shape, not a catenary.
func hatzSweepWing(j [4]maths.Vec, fold, side float64) (*mesh.Mesh, error) {
	rear := maths.V(-1.05, 2.50, side*.30)
	tip := j[3]
	bend := rear.Scale(.40).Add(tip.Scale(.60))
	bend = bend.Scale(.83).Add(j[2].Scale(.17))
	outline := []maths.Vec{j[0], j[1], j[2], j[3], bend, rear}
	tris := [][3]int{{0, 1, 5}, {1, 2, 5}, {2, 4, 5}, {2, 3, 4}}
	normal := maths.V(0, 1-fold, side*fold).Unit().Scale(.012)
	n := len(outline)
	var points []maths.Vec
	for _, p := range outline {
		points = append(points, p.Add(normal))
	}
	for _, p := range outline {
		points = append(points, p.Sub(normal))
	}
	var faces [][3]int
	for _, f := range tris {
		faces = append(faces, f, [3]int{f[0] + n, f[2] + n, f[1] + n})
	}
	for i := 0; i < n; i++ {
		q := (i + 1) % n
		faces = append(faces, [3]int{q, i, i + n}, [3]int{q, i + n, q + n})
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
