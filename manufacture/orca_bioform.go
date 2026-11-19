package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// OrcaBioform returns an original integrated-surface study with separate flukes.
func OrcaBioform(stroke float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(stroke) || math.IsInf(stroke, 0) || math.Abs(stroke) > 1 {
		return nil, fmt.Errorf("orca bioform: stroke must be in [-1,1]")
	}
	body, e := orcaBioSkin(stroke)
	if e != nil {
		return nil, e
	}
	things := []thing.Thing{{Shape: body, Material: &thing.Material{Name: "rest-space orca coat", Texture: orcaBioCoat{}, Gloss: .18, Satin: .55}, Motion: thing.Still(at)}}
	mat := &thing.Material{Name: "separate flukes", Colour: maths.RGB(.025, .032, .038), Gloss: .18, Satin: .55}
	for _, side := range []float64{-1, 1} {
		var rings [][]maths.Vec
		for _, s := range [][4]float64{{-3.1, .03, .19, .06}, {-3.15, .40, .32, .055}, {-3.23, .85, .27, .04}, {-3.29, 1.2, .10, .02}, {-3.3, 1.24, .01, .005}} {
			rings = append(rings, sealRing(maths.V(s[0], 0, side*s[1]), maths.V(s[2], 0, 0), maths.V(0, s[3], 0), func(p maths.Vec) maths.Vec { return orcaBioPose(p, stroke) }))
		}
		tail, err := sealPiece(rings, mat, at)
		if err != nil {
			return nil, err
		}
		things = append(things, tail)
	}
	return things, nil
}

// Profile values are authored, not specimen measurements.
var orcaBioX = []float64{-3.25, -3.03, -2.7, -2.15, -1.5, -.8, 0, .8, 1.5, 2.15, 2.7, 3.04, 3.2, 3.25}
var orcaBioY = []float64{.055, .085, .15, .32, .53, .69, .79, .81, .73, .60, .46, .32, .18, .06}
var orcaBioZ = []float64{.07, .10, .19, .39, .60, .76, .86, .85, .76, .65, .50, .35, .22, .08}

// Smooth Hermite interpolation with harmonic slopes avoids knot flattening.
func orcaBioProfile(x float64, v []float64) float64 {
	n := len(v)
	i := 0
	for i < n-2 && x > orcaBioX[i+1] {
		i++
	}
	delta := func(j int) float64 { return (v[j+1] - v[j]) / (orcaBioX[j+1] - orcaBioX[j]) }
	slope := func(j int) float64 {
		if j == 0 {
			return delta(0)
		}
		if j == n-1 {
			return delta(n - 2)
		}
		a, b := delta(j-1), delta(j)
		if a*b <= 0 {
			return 0
		}
		return 2 * a * b / (a + b)
	}
	h := orcaBioX[i+1] - orcaBioX[i]
	t := (x - orcaBioX[i]) / h
	t2 := t * t
	t3 := t2 * t
	return (2*t3-3*t2+1)*v[i] + (t3-2*t2+t)*h*slope(i) + (-2*t3+3*t2)*v[i+1] + (t3-t2)*h*slope(i+1)
}
func orcaBioPose(p maths.Vec, stroke float64) maths.Vec {
	s := math.Max(0, math.Min(1, (.6-p.X)/3.85))
	a := math.Atan(-.95 * stroke * s / 3.85)
	return maths.V(p.X-p.Y*math.Sin(a), p.Y*math.Cos(a)+.475*stroke*s*s, p.Z)
}
func orcaBioSkin(stroke float64) (*mesh.Mesh, error) {
	const nx, na = 128, 64
	rest := make([]maths.Vec, 0, (nx+1)*na+2)
	posed := make([]maths.Vec, 0, cap(rest))
	faces := make([][3]int, 0, nx*na*2+na*2)
	for i := 0; i <= nx; i++ {
		x := -3.25 + 6.5*float64(i)/nx
		ry, rz := orcaBioProfile(x, orcaBioY), orcaBioProfile(x, orcaBioZ)
		for j := 0; j < na; j++ {
			a := 2 * math.Pi * float64(j) / na
			ca, sa := math.Cos(a), math.Sin(a)
			// The fin extends outward from the same radial surface: no seam at its root.
			dorsal := .62 * math.Exp(-math.Pow((x+.35)/.48, 4)) * math.Exp(-math.Pow(math.Sin(a/2)/.105, 2))
			paddle := .76 * math.Exp(-math.Pow((x-.40)/.50, 4)) * math.Exp(-math.Pow((ca+.42)/.15, 2))
			p := maths.V(x, (ry+dorsal+paddle)*ca, (rz+paddle)*sa)
			rest = append(rest, p)
			posed = append(posed, orcaBioPose(p, stroke))
		}
	}
	for i := 0; i < nx; i++ {
		for j := 0; j < na; j++ {
			a := i*na + j
			b := i*na + (j+1)%na
			c := b + na
			d := a + na
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	for _, i := range []int{0, nx} {
		x := -3.25
		if i == nx {
			x = 3.25
		}
		p := maths.V(x, 0, 0)
		n := len(rest)
		rest = append(rest, p)
		posed = append(posed, orcaBioPose(p, stroke))
		for j := 0; j < na; j++ {
			k := (j + 1) % na
			if i == 0 {
				faces = append(faces, [3]int{n, k, j})
			} else {
				faces = append(faces, [3]int{n, i*na + j, i*na + k})
			}
		}
	}
	var volume float64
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

type orcaBioCoat struct{}

func (orcaBioCoat) At(p maths.Vec) maths.Light {
	black, white := maths.RGB(.018, .025, .031), maths.RGB(.76, .79, .78)
	threshold := -.46 + .42*(1-maths.Smooth(-2.4, -.65, p.X))
	belly := (1 - maths.Smooth(threshold, threshold+.07, p.Y)) * maths.Smooth(-3.1, -2.8, p.X) * (1 - maths.Smooth(2.85, 3.22, p.X))
	patch := (1 - maths.Smooth(.78, 1, math.Hypot((p.X-1.85)/.48, (p.Y-.16)/.14))) * maths.Smooth(.28, .49, math.Abs(p.Z))
	saddle := (1 - maths.Smooth(.75, 1, math.Hypot((p.X+.8)/.32, (p.Y-.69)/.18))) * maths.Smooth(.5, .62, p.Y)
	c := black.Scale(1 - belly).Add(white.Scale(belly))
	c = c.Scale(1 - patch).Add(white.Scale(patch))
	return c.Scale(1 - saddle).Add(maths.RGB(.19, .23, .24).Scale(saddle))
}
