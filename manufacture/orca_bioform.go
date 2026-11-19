package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// OrcaBioform is the current original body/pose study. Its proportions and
// stroke are authored; it is not a measurement of an individual animal.
func OrcaBioform(stroke float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(stroke) || math.IsInf(stroke, 0) || math.Abs(stroke) > 1 {
		return nil, fmt.Errorf("orca bioform: stroke must be in [-1,1]")
	}
	body, err := orcaBioSkin(stroke)
	if err != nil {
		return nil, err
	}
	coat := &thing.Material{Name: "orca study rest-coordinate markings", Texture: orcaBioCoat{}, Gloss: .18, Satin: .55}
	fins := &thing.Material{Name: "orca study fins", Colour: maths.RGB(.025, .032, .038), Gloss: .18, Satin: .55}
	result := []thing.Thing{{Shape: body, Material: coat, Motion: thing.Still(at)}}
	for _, rings := range orcaBioFins(stroke) {
		item, err := sealPiece(rings, fins, at)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

// orcaBioBend is a smooth prescribed rear-body flex, not a locomotion solver.
func orcaBioBend(p maths.Vec, stroke float64) maths.Vec {
	s := math.Max(0, math.Min(1, (.4-p.X)/3.65))
	y := .42 * stroke * s * s
	angle := math.Atan(-.84 * stroke * s / 3.65)
	return maths.V(p.X-p.Y*math.Sin(angle), p.Y*math.Cos(angle)+y, p.Z)
}

// The first candidate uses a sinusoidal envelope, with closed end caps.
func orcaBioSkin(stroke float64) (*mesh.Mesh, error) {
	const rings, around = 64, 32
	rest := make([]maths.Vec, 0, (rings+1)*around+2)
	posed := make([]maths.Vec, 0, cap(rest))
	faces := make([][3]int, 0, rings*around*2+around*2)
	for i := 0; i <= rings; i++ {
		u := float64(i) / rings
		x := -3.25 + 6.5*u
		radius := .025 + .76*math.Pow(math.Sin(math.Pi*u), .62)
		for k := 0; k < around; k++ {
			a := 2 * math.Pi * float64(k) / around
			p := maths.V(x, radius*math.Cos(a), radius*math.Sin(a))
			rest = append(rest, p)
			posed = append(posed, orcaBioBend(p, stroke))
		}
	}
	for i := 0; i < rings; i++ {
		for k := 0; k < around; k++ {
			a := i*around + k
			b := i*around + (k+1)%around
			c := b + around
			d := a + around
			faces = append(faces, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	for _, row := range []int{0, rings} {
		x := -3.25
		if row > 0 {
			x = 3.25
		}
		p := maths.V(x, 0, 0)
		index := len(rest)
		rest = append(rest, p)
		posed = append(posed, orcaBioBend(p, stroke))
		for k := 0; k < around; k++ {
			n := (k + 1) % around
			if row == 0 {
				faces = append(faces, [3]int{index, n, k})
			} else {
				faces = append(faces, [3]int{index, row*around + k, row*around + n})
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

// The first coat intentionally keeps the patterns simple, to test placement.
type orcaBioCoat struct{}

func (orcaBioCoat) At(p maths.Vec) maths.Light {
	dark := maths.RGB(.018, .025, .031)
	pale := maths.RGB(.76, .79, .78)
	belly := 1 - maths.Smooth(-.50, -.30, p.Y)
	belly *= maths.Smooth(-2.9, -2.1, p.X) * (1 - maths.Smooth(2.85, 3.2, p.X))
	patch := (1 - maths.Smooth(.76, 1, math.Hypot((p.X-1.83)/.42, (p.Y-.22)/.17))) * maths.Smooth(.25, .47, math.Abs(p.Z))
	saddle := (1 - maths.Smooth(.75, 1, math.Hypot((p.X+.75)/.45, (p.Y-.58)/.22))) * maths.Smooth(.15, .35, math.Abs(p.Z))
	c := dark.Scale(1 - belly).Add(pale.Scale(belly))
	c = c.Scale(1 - patch).Add(pale.Scale(patch))
	return c.Scale(1 - saddle).Add(maths.RGB(.22, .27, .28).Scale(saddle))
}

type orcaBioFinSection struct{ x, y, z, chord, thick float64 }

func orcaBioFins(stroke float64) [][][]maths.Vec {
	var out [][][]maths.Vec
	ring := func(center, a, b maths.Vec) []maths.Vec {
		return sealRing(center, a, b, func(p maths.Vec) maths.Vec { return orcaBioBend(p, stroke) })
	}
	var dorsal [][]maths.Vec
	for _, s := range []orcaBioFinSection{{-.25, .58, 0, .55, .12}, {-.4, .93, 0, .39, .08}, {-.61, 1.25, 0, .16, .035}, {-.69, 1.32, 0, .012, .006}} {
		dorsal = append(dorsal, ring(maths.V(s.x, s.y, s.z), maths.V(s.chord, 0, 0), maths.V(0, 0, s.thick)))
	}
	out = append(out, dorsal)
	for _, side := range []float64{-1, 1} {
		var paddle, fluke [][]maths.Vec
		for _, s := range []orcaBioFinSection{{1.1, -.28, .52, .35, .08}, {.90, -.46, .93, .44, .08}, {.55, -.58, 1.32, .33, .05}, {.36, -.61, 1.44, .02, .008}} {
			paddle = append(paddle, ring(maths.V(s.x, s.y, side*s.z), maths.V(s.chord, 0, 0), maths.V(0, s.thick, 0)))
		}
		for _, s := range []orcaBioFinSection{{-3.05, 0, .02, .23, .06}, {-3.1, 0, .40, .32, .055}, {-3.15, 0, .83, .27, .04}, {-3.18, 0, 1.21, .12, .02}, {-3.2, 0, 1.30, .012, .006}} {
			fluke = append(fluke, ring(maths.V(s.x, s.y, side*s.z), maths.V(s.chord, 0, 0), maths.V(0, s.thick, 0)))
		}
		out = append(out, paddle, fluke)
	}
	return out
}
