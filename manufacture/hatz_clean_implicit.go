package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// HatzClean is an original scalar-field and circular-arc wing experiment.
// It is not a measured reconstruction or a simulation of tissue or flight.
func HatzClean(fold, seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if fold < 0 || fold > 1 || math.IsNaN(fold) || math.IsInf(fold, 0) || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("hatz clean: invalid pose")
	}
	skin := &thing.Material{Name: "authored hide", Colour: maths.RGB(.26, .25, .19), Satin: .45}
	mem := &thing.Material{Name: "authored membrane", Colour: maths.RGB(.30, .19, .13), Satin: .5}
	dark := &thing.Material{Name: "authored eyes and toes", Colour: maths.RGB(.07, .055, .04), Satin: .35}
	core, e := hatzCleanCore(seconds)
	if e != nil {
		return nil, e
	}
	pieces := []thing.Thing{{Shape: core, Material: skin, Motion: thing.Still(at)}}
	segment := func(a, b maths.Vec, r float64, mat *thing.Material) error {
		axis := b.Sub(a)
		if axis.Len() < 1e-8 {
			return fmt.Errorf("zero segment")
		}
		u := axis.Cross(maths.V(0, 0, 1))
		if u.Len() < 1e-8 {
			u = axis.Cross(maths.Up)
		}
		u = u.Unit().Scale(r)
		v := axis.Cross(u).Unit().Scale(r)
		rings := [][]maths.Vec{sealRing(a, u, v, func(p maths.Vec) maths.Vec { return p }), sealRing(b, u.Scale(.55), v.Scale(.55), func(p maths.Vec) maths.Vec { return p })}
		p, err := sealPiece(rings, mat, at)
		if err != nil {
			return err
		}
		pieces = append(pieces, p)
		return nil
	}
	for _, side := range []float64{-1, 1} {
		joints := hatzCleanJoints(fold, seconds, side)
		for i := 0; i < 3; i++ {
			if err := segment(joints[i], joints[i+1], .10-.02*float64(i), skin); err != nil {
				return nil, err
			}
		}
		surface, e := hatzCleanWing(fold, seconds, side)
		if e != nil {
			return nil, e
		}
		pieces = append(pieces, thing.Thing{Shape: surface, Material: mem, Motion: thing.Still(at)})
		hip := maths.V(-.65, 2.55, side*.3)
		knee := maths.V(-.90, 1.45+.5*(1-fold), side*.45)
		foot := maths.V(-.72, .12+1.1*(1-fold), side*.47)
		if err := segment(hip, knee, .12, skin); err != nil {
			return nil, err
		}
		if err := segment(knee, foot, .07, skin); err != nil {
			return nil, err
		}
		for toe := -1; toe <= 1; toe++ {
			start := foot.Add(maths.V(0, 0, .08*float64(toe)))
			if err := segment(start, start.Add(maths.V(.23, -.035, .03*float64(toe))), .04, dark); err != nil {
				return nil, err
			}
		}
		if fold > .999 {
			pieces = append(pieces, thing.Thing{Shape: shape.Sphere{Radius: .12}, Material: skin, Motion: thing.Still(maths.NewSubspace(joints[2], maths.Identity, 1).Within(at))})
		}
		eye := maths.V(1.66, 4.02+.1*math.Sin(seconds*2*math.Pi/3), side*.24)
		pieces = append(pieces, thing.Thing{Shape: shape.Sphere{Radius: .045}, Material: dark, Motion: thing.Still(maths.NewSubspace(eye, maths.Identity, 1).Within(at))})
	}
	return pieces, nil
}

// Sphere/ellipsoid implicit field with smooth unions; shape, color and neck
// motion are invented from sparse fossils, not specimen measurements.
func hatzCleanField(p maths.Vec, seconds float64) float64 {
	bob := .10 * math.Sin(seconds*2*math.Pi/3)
	blobs := [][6]float64{{-.40, 2.64, 0, .83, .40, .35}, {.34, 2.86, 0, .31, .35, .26}, {.68, 3.20 + bob*.25, 0, .29, .38, .22}, {1.01, 3.55 + bob*.55, 0, .28, .36, .21}, {1.40, 3.86 + bob, 0, .27, .27, .23}, {1.72, 3.93 + bob, 0, .37, .28, .25}, {2.16, 3.84 + bob, 0, .43, .21, .18}, {2.58, 3.72 + bob, 0, .44, .15, .13}, {2.98, 3.61 + bob, 0, .43, .09, .08}, {3.39, 3.49 + bob, 0, .41, .04, .04}}
	f := math.Inf(1)
	for _, b := range blobs {
		q := maths.V((p.X-b[0])/b[3], (p.Y-b[1])/b[4], (p.Z-b[2])/b[5])
		d := (q.Len() - 1) * math.Min(b[3], math.Min(b[4], b[5]))
		if math.IsInf(f, 1) {
			f = d
			continue
		}
		k := .16
		h := math.Max(k-math.Abs(f-d), 0) / k
		f = math.Min(f, d) - h*h*k*.25
	}
	return f
}

type hatzEdge struct{ a, b int }

// Marching tetrahedra welds intersections by sampled-grid edge IDs; a finite
// grid and the chosen level are resolution-limited approximations.
func hatzCleanCore(seconds float64) (*mesh.Mesh, error) {
	const nx, ny, nz = 64, 30, 18
	origin := maths.V(-1.6, 1.95, -.8)
	step := maths.V(5.6/nx, 2.65/ny, 1.6/nz)
	nx1, ny1 := nx+1, ny+1
	id := func(x, y, z int) int { return (z*ny1+y)*nx1 + x }
	point := func(x, y, z int) maths.Vec {
		return origin.Add(maths.V(float64(x)*step.X, float64(y)*step.Y, float64(z)*step.Z))
	}
	count := (nx + 1) * (ny + 1) * (nz + 1)
	vals := make([]float64, count)
	coords := make([]maths.Vec, count)
	for z := 0; z <= nz; z++ {
		for y := 0; y <= ny; y++ {
			for x := 0; x <= nx; x++ {
				i := id(x, y, z)
				coords[i] = point(x, y, z)
				vals[i] = hatzCleanField(coords[i], seconds) - .002
			}
		}
	}
	tetra := [][4]int{{0, 1, 3, 7}, {0, 3, 2, 7}, {0, 2, 6, 7}, {0, 6, 4, 7}, {0, 4, 5, 7}, {0, 5, 1, 7}}
	var points []maths.Vec
	var faces [][3]int
	cache := map[hatzEdge]int{}
	edge := func(a, b int) int {
		if a > b {
			a, b = b, a
		}
		key := hatzEdge{a, b}
		if i, ok := cache[key]; ok {
			return i
		}
		t := vals[a] / (vals[a] - vals[b])
		q := coords[a].Scale(1 - t).Add(coords[b].Scale(t))
		i := len(points)
		points = append(points, q)
		cache[key] = i
		return i
	}
	triangle := func(a, b, c int) {
		p, q, r := points[a], points[b], points[c]
		mid := p.Add(q).Add(r).Scale(1.0 / 3)
		eps := .002
		grad := maths.V(hatzCleanField(mid.Add(maths.V(eps, 0, 0)), seconds)-hatzCleanField(mid.Add(maths.V(-eps, 0, 0)), seconds), hatzCleanField(mid.Add(maths.V(0, eps, 0)), seconds)-hatzCleanField(mid.Add(maths.V(0, -eps, 0)), seconds), hatzCleanField(mid.Add(maths.V(0, 0, eps)), seconds)-hatzCleanField(mid.Add(maths.V(0, 0, -eps)), seconds))
		if q.Sub(p).Cross(r.Sub(p)).Dot(grad) < 0 {
			b, c = c, b
		}
		faces = append(faces, [3]int{a, b, c})
	}
	for z := 0; z < nz; z++ {
		for y := 0; y < ny; y++ {
			for x := 0; x < nx; x++ {
				var cube [8]int
				for k := 0; k < 8; k++ {
					cube[k] = id(x+(k&1), y+((k>>1)&1), z+((k>>2)&1))
				}
				for _, t := range tetra {
					var in, out []int
					for _, k := range t {
						i := cube[k]
						if vals[i] < 0 {
							in = append(in, i)
						} else {
							out = append(out, i)
						}
					}
					switch len(in) {
					case 1:
						triangle(edge(in[0], out[0]), edge(in[0], out[1]), edge(in[0], out[2]))
					case 3:
						triangle(edge(out[0], in[0]), edge(out[0], in[1]), edge(out[0], in[2]))
					case 2:
						a, b := in[0], in[1]
						c, d := out[0], out[1]
						ac, ad, bc, bd := edge(a, c), edge(a, d), edge(b, c), edge(b, d)
						triangle(ac, bc, bd)
						triangle(ac, bd, ad)
					}
				}
			}
		}
	}
	return mesh.New(points, faces, sealSmoothNormals(points, faces), true)
}

// Rotations keep each straight control segment's length constant. This is
// an authored kinematic sketch, not verified Hatz joint morphology.
func hatzCleanJoints(fold, seconds, side float64) [4]maths.Vec {
	shoulder := maths.V(.22, 2.84, side*.34)
	theta := fold * math.Asin(2.72/2.9)
	step := func(length float64) maths.Vec {
		return maths.V(0, -length*math.Sin(theta), side*length*math.Cos(theta))
	}
	elbow := shoulder.Add(step(1.4))
	wrist := elbow.Add(step(1.5))
	phi := fold * math.Pi / 2
	flap := .08 * (1 - fold) * math.Sin(2*math.Pi*seconds/3)
	finger := maths.V(-.18, math.Sin(phi)+flap, side*math.Cos(phi)).Unit().Scale(2.3)
	return [4]maths.Vec{shoulder, elbow, wrist, wrist.Add(finger)}
}

// Each sampled chord is an arc joining its anchors with a chosen rest length.
// Invalid too-distant anchors stretch here and are reported by diagnostics.
func hatzCleanWing(fold, seconds, side float64) (*mesh.Mesh, error) {
	const rows, columns = 24, 14
	joints := hatzCleanJoints(fold, seconds, side)
	open := hatzCleanJoints(0, 0, side)
	mix := func(a, b maths.Vec, t float64) maths.Vec { return a.Scale(1 - t).Add(b.Scale(t)) }
	leading := func(j [4]maths.Vec, t float64) maths.Vec {
		q := t * 3
		i := min(2, int(q))
		return mix(j[i], j[i+1], q-float64(i))
	}
	inner := maths.V(-.95, 2.50, side*.34)
	var top []maths.Vec
	for i := 0; i <= rows; i++ {
		t := float64(i) / rows
		lead := leading(joints, t)
		trail := mix(inner, joints[3], t).Add(maths.V(-.025*t, 0, 0))
		baseLead := leading(open, t)
		baseTrail := mix(inner, open[3], t).Add(maths.V(-.025*t, 0, 0))
		ref := baseTrail.Sub(baseLead).Len()*1.08 + .03
		chord := trail.Sub(lead)
		d := chord.Len()
		direction := chord.Unit()
		spanDir := joints[3].Sub(joints[0]).Unit()
		normal := spanDir.Cross(direction)
		if normal.Len() < 1e-9 {
			normal = maths.Up
		}
		normal = normal.Unit()
		alpha := 0.0
		if d < ref {
			lo, hi := 0.0, math.Pi-.0001
			for k := 0; k < 32; k++ {
				m := (lo + hi) / 2
				if math.Sin(m)/m > d/ref {
					lo = m
				} else {
					hi = m
				}
			}
			alpha = (lo + hi) / 2
		}
		for j := 0; j <= columns; j++ {
			q := float64(j) / columns
			p := mix(lead, trail, q)
			if alpha > 1e-6 {
				rad := d / (2 * math.Sin(alpha))
				u := (2*q - 1) * alpha
				along := rad * math.Sin(u)
				sag := rad * (math.Cos(u) - math.Cos(alpha))
				p = lead.Add(trail).Scale(.5).Add(direction.Scale(along)).Add(normal.Scale(sag))
			}
			top = append(top, p)
		}
	}
	n := len(top)
	normal := maths.V(0, 1-fold, side*fold).Unit().Scale(.008)
	var verts []maths.Vec
	for _, p := range top {
		verts = append(verts, p.Add(normal))
	}
	for _, p := range top {
		verts = append(verts, p.Sub(normal))
	}
	idx := func(i, j int) int { return i*(columns+1) + j }
	var faces [][3]int
	for i := 0; i < rows; i++ {
		for j := 0; j < columns; j++ {
			a, b, c, d := idx(i, j), idx(i+1, j), idx(i+1, j+1), idx(i, j+1)
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d}, [3]int{a + n, c + n, b + n}, [3]int{a + n, d + n, c + n})
		}
	}
	edge := func(a, b int) { faces = append(faces, [3]int{b, a, a + n}, [3]int{b, a + n, b + n}) }
	for j := 0; j < columns; j++ {
		edge(idx(0, j+1), idx(0, j))
		edge(idx(rows, j), idx(rows, j+1))
	}
	for i := 0; i < rows; i++ {
		edge(idx(i, 0), idx(i+1, 0))
		edge(idx(i+1, columns), idx(i, columns))
	}
	v := 0.0
	for _, f := range faces {
		v += verts[f[0]].Dot(verts[f[1]].Cross(verts[f[2]]))
	}
	if v < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	return mesh.New(verts, faces, sealSmoothNormals(verts, faces), true)
}
