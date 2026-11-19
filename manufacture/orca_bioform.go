package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// OrcaBioform builds candidate 2, an authored resident female study.
func OrcaBioform(stroke float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(stroke) || math.IsInf(stroke, 0) || math.Abs(stroke) > 1 {
		return nil, fmt.Errorf("orca bioform: stroke must be in [-1,1]")
	}
	skin, err := orcaBioSkin(stroke)
	if err != nil {
		return nil, err
	}
	dark := &thing.Material{Name: "orca fins", Colour: maths.RGB(.025, .032, .038), Gloss: .18, Satin: .55}
	things := []thing.Thing{{Shape: skin, Material: &thing.Material{Name: "rest-space orca coat", Texture: orcaBioCoat{}, Gloss: .18, Satin: .55}, Motion: thing.Still(at)}}
	for _, r := range orcaBioFins(stroke) {
		part, e := sealPiece(r, dark, at)
		if e != nil {
			return nil, e
		}
		things = append(things, part)
	}
	return things, nil
}

// Two independently tabulated radii allow a stout forebody and narrow stalk.
type orcaBioSection struct{ x, vertical, lateral float64 }

var orcaBioSections = []orcaBioSection{
	{-3.25, .055, .07}, {-3.03, .085, .10}, {-2.7, .15, .19}, {-2.15, .32, .39},
	{-1.5, .53, .60}, {-.8, .69, .76}, {0, .79, .86}, {.8, .81, .85},
	{1.5, .73, .76}, {2.15, .60, .65}, {2.70, .46, .50}, {3.04, .32, .35},
	{3.20, .18, .22}, {3.25, .06, .08},
}

func orcaRadii(x float64) (float64, float64) {
	for i := 1; i < len(orcaBioSections); i++ {
		a, b := orcaBioSections[i-1], orcaBioSections[i]
		if x <= b.x {
			t := (x - a.x) / (b.x - a.x)
			t = t * t * (3 - 2*t)
			return a.vertical + (b.vertical-a.vertical)*t, a.lateral + (b.lateral-a.lateral)*t
		}
	}
	return .06, .08
}
func orcaBioBend(p maths.Vec, stroke float64) maths.Vec {
	s := math.Max(0, math.Min(1, (.6-p.X)/3.85))
	a := math.Atan(-.95 * stroke * s / 3.85)
	return maths.V(p.X-p.Y*math.Sin(a), p.Y*math.Cos(a)+.475*stroke*s*s, p.Z)
}
func orcaBioSkin(stroke float64) (*mesh.Mesh, error) {
	const nx, na = 96, 40
	rest := make([]maths.Vec, 0, (nx+1)*na+2)
	posed := make([]maths.Vec, 0, cap(rest))
	faces := make([][3]int, 0, nx*na*2+na*2)
	for i := 0; i <= nx; i++ {
		x := -3.25 + 6.5*float64(i)/nx
		ry, rz := orcaRadii(x)
		for j := 0; j < na; j++ {
			a := 2 * math.Pi * float64(j) / na
			p := maths.V(x, ry*math.Cos(a), rz*math.Sin(a))
			rest = append(rest, p)
			posed = append(posed, orcaBioBend(p, stroke))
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
		posed = append(posed, orcaBioBend(p, stroke))
		for j := 0; j < na; j++ {
			k := (j + 1) % na
			if i == 0 {
				faces = append(faces, [3]int{n, k, j})
			} else {
				faces = append(faces, [3]int{n, i*na + j, i*na + k})
			}
		}
	}
	var v float64
	for _, f := range faces {
		v += posed[f[0]].Dot(posed[f[1]].Cross(posed[f[2]]))
	}
	if v < 0 {
		for i := range faces {
			faces[i][1], faces[i][2] = faces[i][2], faces[i][1]
		}
	}
	return mesh.NewWithRestPoints(posed, rest, faces, sealSmoothNormals(posed, faces), true)
}

type orcaBioCoat struct{}

func (orcaBioCoat) At(p maths.Vec) maths.Light {
	dark, pale := maths.RGB(.018, .025, .031), maths.RGB(.76, .79, .78)
	// A swept-up light flank projects aft from the underside.
	threshold := -.49 + .37*(1-maths.Smooth(-2.5, -.7, p.X))
	belly := (1 - maths.Smooth(threshold, threshold+.09, p.Y)) * maths.Smooth(-3.15, -2.8, p.X) * (1 - maths.Smooth(2.85, 3.22, p.X))
	patch := (1 - maths.Smooth(.78, 1, math.Hypot((p.X-1.85)/.48, (p.Y-.16)/.14))) * maths.Smooth(.28, .49, math.Abs(p.Z))
	// Open gray saddle wraps across the back, not detached pale dots.
	saddle := (1 - maths.Smooth(.75, 1, math.Hypot((p.X+.82)/.47, (p.Y-.62)/.37))) * maths.Smooth(.27, .50, p.Y)
	c := dark.Scale(1 - belly).Add(pale.Scale(belly))
	c = c.Scale(1 - patch).Add(pale.Scale(patch))
	return c.Scale(1 - saddle).Add(maths.RGB(.19, .23, .24).Scale(saddle))
}

type orcaLoft struct{ x, y, z, chord, thick float64 }

func orcaBioFins(stroke float64) [][][]maths.Vec {
	ring := func(c, u, v maths.Vec) []maths.Vec {
		return sealRing(c, u, v, func(p maths.Vec) maths.Vec { return orcaBioBend(p, stroke) })
	}
	var out [][][]maths.Vec
	var dorsal [][]maths.Vec
	for _, s := range []orcaLoft{{-.22, .70, 0, .57, .12}, {-.36, .98, 0, .40, .08}, {-.57, 1.25, 0, .18, .04}, {-.67, 1.31, 0, .02, .008}} {
		dorsal = append(dorsal, ring(maths.V(s.x, s.y, s.z), maths.V(s.chord, 0, 0), maths.V(0, 0, s.thick)))
	}
	out = append(out, dorsal)
	for _, side := range []float64{-1, 1} {
		var fin, tail [][]maths.Vec
		for _, s := range []orcaLoft{{.9, -.35, .62, .30, .09}, {.62, -.52, .98, .43, .09}, {.28, -.67, 1.25, .40, .07}, {-.01, -.75, 1.40, .28, .045}, {-.15, -.76, 1.43, .025, .008}} {
			fin = append(fin, ring(maths.V(s.x, s.y, side*s.z), maths.V(s.chord, 0, 0), maths.V(0, s.thick, 0)))
		}
		for _, s := range []orcaLoft{{-3.10, 0, .03, .19, .06}, {-3.15, 0, .40, .32, .055}, {-3.23, 0, .85, .27, .04}, {-3.29, 0, 1.2, .10, .02}, {-3.3, 0, 1.24, .01, .005}} {
			tail = append(tail, ring(maths.V(s.x, s.y, side*s.z), maths.V(s.chord, 0, 0), maths.V(0, s.thick, 0)))
		}
		out = append(out, fin, tail)
	}
	return out
}
