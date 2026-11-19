package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// OrcaBioform constructs the fourth authored surface study. The body and
// dorsal/pectoral fins are joined; the tail lobes are separate closed meshes.
func OrcaBioform(stroke float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(stroke) || math.IsInf(stroke, 0) || math.Abs(stroke) > 1 {
		return nil, fmt.Errorf("orca bioform: stroke must be in [-1,1]")
	}
	body, err := orcaBioSkin(stroke)
	if err != nil {
		return nil, err
	}
	material := &thing.Material{Name: "orca rest-space coat", Texture: orcaBioCoat{}, Gloss: .18, Satin: .55}
	dark := &thing.Material{Name: "dark flukes", Colour: maths.RGB(.025, .032, .038), Gloss: .18, Satin: .55}
	result := []thing.Thing{{Shape: body, Material: material, Motion: thing.Still(at)}}
	for _, s := range []float64{-1, 1} {
		var rows [][]maths.Vec
		for _, p := range [][4]float64{{-3.1, .03, .19, .06}, {-3.15, .40, .32, .055}, {-3.23, .85, .27, .04}, {-3.29, 1.2, .10, .02}, {-3.3, 1.24, .01, .005}} {
			rows = append(rows, sealRing(maths.V(p[0], 0, s*p[1]), maths.V(p[2], 0, 0), maths.V(0, p[3], 0), func(v maths.Vec) maths.Vec { return orcaBioPose(v, stroke) }))
		}
		part, e := sealPiece(rows, dark, at)
		if e != nil {
			return nil, e
		}
		result = append(result, part)
	}
	return result, nil
}
func orcaBioRadius(x float64) (float64, float64) {
	u := (x + 3.25) / 6.5
	b := .065 + .82*math.Pow(math.Max(0, math.Sin(math.Pi*u)), .65)*(.65+.6*u)
	return b, b * 1.04
}
func orcaBioPose(p maths.Vec, stroke float64) maths.Vec {
	t := math.Max(0, math.Min(1, (.6-p.X)/3.85))
	angle := math.Atan(-.95 * stroke * t / 3.85)
	return maths.V(p.X-p.Y*math.Sin(angle), p.Y*math.Cos(angle)+.475*stroke*t*t, p.Z)
}
func orcaBioSkin(stroke float64) (*mesh.Mesh, error) {
	const length, meridians = 128, 80
	rest := make([]maths.Vec, 0, (length+1)*meridians+2)
	points := make([]maths.Vec, 0, cap(rest))
	tri := make([][3]int, 0, length*meridians*2+2*meridians)
	for i := 0; i <= length; i++ {
		x := -3.25 + 6.5*float64(i)/length
		ry, rz := orcaBioRadius(x)
		for j := 0; j < meridians; j++ {
			a := 2 * math.Pi * float64(j) / meridians
			c, s := math.Cos(a), math.Sin(a)
			// Narrow raised ridge on top, swept aft toward its tip.
			dorsal := .73 * math.Exp(-math.Pow((x+.30)/.36, 2)) * math.Exp(-math.Pow(2*math.Sin(a/2)/.14, 2))
			// The center shifts backwards near the ridge tip, producing a swept paddle.
			across := math.Abs(c + .42)
			tip := math.Max(0, 1-across/.28)
			center := .70 - .68*tip
			paddle := 1.05 * math.Exp(-math.Pow((x-center)/.40, 2)) * math.Exp(-math.Pow(across/.14, 2))
			p := maths.V(x, (ry+dorsal+paddle)*c, (rz+paddle)*s)
			rest = append(rest, p)
			points = append(points, orcaBioPose(p, stroke))
		}
	}
	for i := 0; i < length; i++ {
		for j := 0; j < meridians; j++ {
			a := i*meridians + j
			b := i*meridians + (j+1)%meridians
			c := b + meridians
			d := a + meridians
			tri = append(tri, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	for _, i := range []int{0, length} {
		x := -3.25
		if i == length {
			x = 3.25
		}
		p := maths.V(x, 0, 0)
		n := len(rest)
		rest = append(rest, p)
		points = append(points, orcaBioPose(p, stroke))
		for j := 0; j < meridians; j++ {
			k := (j + 1) % meridians
			if i == 0 {
				tri = append(tri, [3]int{n, k, j})
			} else {
				tri = append(tri, [3]int{n, i*meridians + j, i*meridians + k})
			}
		}
	}
	var signed float64
	for _, f := range tri {
		signed += points[f[0]].Dot(points[f[1]].Cross(points[f[2]]))
	}
	if signed < 0 {
		for i := range tri {
			tri[i][1], tri[i][2] = tri[i][2], tri[i][1]
		}
	}
	return mesh.NewWithRestPoints(points, rest, tri, sealSmoothNormals(points, tri), true)
}

type orcaBioCoat struct{}

func (orcaBioCoat) At(p maths.Vec) maths.Light {
	black, white := maths.RGB(.018, .025, .031), maths.RGB(.76, .79, .78)
	ry, rz := orcaBioRadius(p.X)
	boundary := -.62*ry + .29*(1-maths.Smooth(-2.4, -.65, p.X))
	belly := (1 - maths.Smooth(boundary, boundary+.07, p.Y)) * maths.Smooth(-3.1, -2.8, p.X) * (1 - maths.Smooth(2.85, 3.22, p.X)) * (1 - maths.Smooth(rz*.96, rz*1.05, math.Abs(p.Z)))
	patch := (1 - maths.Smooth(.78, 1, math.Hypot((p.X-1.85)/.48, (p.Y-.16)/.14))) * maths.Smooth(.28, .49, math.Abs(p.Z))
	saddle := (1 - maths.Smooth(.72, 1, math.Hypot((p.X+.83)/.28, (p.Y-.63)/.18))) * maths.Smooth(.5, .62, p.Y)
	c := black.Scale(1 - belly).Add(white.Scale(belly))
	c = c.Scale(1 - patch).Add(white.Scale(patch))
	return c.Scale(1 - saddle).Add(maths.RGB(.11, .14, .15).Scale(saddle))
}
