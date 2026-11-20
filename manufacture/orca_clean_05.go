package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// OrcaClean05 constructs a single original ring skin and an illustrative
// weighted axial skeleton. The body and movement are not measurements.
func OrcaClean05(phase float64, at maths.Subspace) ([]thing.Thing, error) {
	const along, around = 128, 96
	rest := make([]maths.Vec, 0, (along-1)*around+2)
	rest = append(rest, maths.V(-3.10, 0, 0))
	window := func(x, centre, width float64) float64 { q := (x - centre) / width; return math.Exp(-q * q) }
	angleWindow := func(a, centre, width float64) float64 {
		d := math.Atan2(math.Sin(a-centre), math.Cos(a-centre))
		return math.Exp(-d * d / (width * width))
	}
	for i := 1; i < along; i++ {
		u := float64(i) / along
		x := -3.10 + 6.20*u
		trunk := math.Pow(math.Sin(math.Pi*u), .64)
		// The forehead is rounded; the posterior third narrows toward the tail.
		ry := .73 * trunk * (.70 + .30*u)
		rz := .79 * trunk * (.72 + .28*u)
		for j := 0; j < around; j++ {
			a := 2 * math.Pi * float64(j) / around
			y, z := ry*math.Cos(a), rz*math.Sin(a)
			dorsal := .68 * window(x, -.18, .60) * angleWindow(a, 0, .22)
			y += dorsal
			for _, side := range []float64{-1, 1} {
				fin := .78 * window(x, .82, .65) * angleWindow(a, side*1.91, .27)
				fluke := 1.22 * window(x, -2.62, .39) * angleWindow(a, side*math.Pi/2, .19)
				z += side * (fin + fluke)
				y -= .18 * fin
			}
			rest = append(rest, maths.V(x, y, z))
		}
	}
	rest = append(rest, maths.V(3.10, 0, 0))
	posed := make([]maths.Vec, len(rest))
	for i, p := range rest {
		// Three overlapping joint controls: applied from shoulder toward tail.
		for j, pivot := range []float64{-.55, -1.35, -2.10} {
			w := math.Max(0, math.Min(1, (pivot-p.X)/.70))
			w = w * w * (3 - 2*w)
			angle := .10 * w * math.Sin(phase+.42*float64(j))
			dx := p.X - pivot
			p.X = pivot + dx*math.Cos(angle) - p.Y*math.Sin(angle)
			p.Y = dx*math.Sin(angle) + p.Y*math.Cos(angle)
		}
		posed[i] = p
	}
	faces := make([][3]int, 0, 2*around*(along-1))
	for j := 0; j < around; j++ {
		k := (j + 1) % around
		faces = append(faces, [3]int{0, 1 + k, 1 + j})
	}
	for i := 0; i < along-2; i++ {
		for j := 0; j < around; j++ {
			k := (j + 1) % around
			a := 1 + i*around + j
			b := 1 + i*around + k
			c := a + around
			d := b + around
			faces = append(faces, [3]int{a, b, c}, [3]int{b, d, c})
		}
	}
	pole := len(rest) - 1
	base := 1 + (along-2)*around
	for j := 0; j < around; j++ {
		k := (j + 1) % around
		faces = append(faces, [3]int{pole, base + j, base + k})
	}
	normals := make([]maths.Vec, len(posed))
	for _, f := range faces {
		n := posed[f[1]].Sub(posed[f[0]]).Cross(posed[f[2]].Sub(posed[f[0]]))
		for _, v := range f {
			normals[v] = normals[v].Add(n)
		}
	}
	skin, err := mesh.NewWithRestPoints(posed, rest, faces, normals, true)
	if err != nil {
		return nil, err
	}
	material := &thing.Material{Name: "orca clean 05 rest-space paint", Texture: orca05Paint{}, Colour: maths.RGB(.02, .025, .03), Gloss: .20, Satin: .40}
	return []thing.Thing{{Shape: skin, Material: material, Motion: thing.Still(at)}}, nil
}

type orca05Paint struct{}

func (orca05Paint) At(p maths.Vec) maths.Light {
	// Authored individual markings in undeformed mesh coordinates.
	if p.Y < -.30+.13*math.Cos(p.X*1.4) && p.X > -1.8 && p.X < 2.6 && math.Abs(p.Z) < .68 {
		return maths.RGB(.73, .75, .71)
	}
	ex, ey := (p.X-1.55)/.36, (p.Y-.16)/.13
	if ex*ex+ey*ey < 1 && math.Abs(p.Z) > .39 {
		return maths.RGB(.74, .76, .73)
	}
	sx, sy := (p.X+.75)/.42, (p.Y-.56)/.12
	if sx*sx+sy*sy < 1 && math.Abs(p.Z) < .55 {
		return maths.RGB(.12, .14, .15)
	}
	eyeX, eyeY := (p.X-2.0)/.055, (p.Y+.07)/.04
	if eyeX*eyeX+eyeY*eyeY < 1 && math.Abs(p.Z) > .35 {
		return maths.RGB(.07, .075, .08)
	}
	return maths.RGB(.017, .022, .026)
}
