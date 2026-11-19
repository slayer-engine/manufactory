package manufacture

import (
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// WalrusFresh5 constructs a fresh deformable walrus from an authored network
// of volumetric kernels. It is an anatomical study, not a measured specimen.
func WalrusFresh5(yaw, phase float64) ([]thing.Thing, error) {
	type mass struct {
		center, radius maths.Vec
		strength       float64
	}
	masses := []mass{
		{maths.V(-.92, 0, 0), maths.V(.70, .55, .57), 1},
		{maths.V(-.28, 0, 0), maths.V(.80, .56, .59), 1},
		{maths.V(.42, 0, 0), maths.V(.74, .54, .57), 1},
		{maths.V(.92, .01, 0), maths.V(.48, .40, .42), .85},
	}
	for _, s := range []float64{-1, 1} {
		masses = append(masses, mass{maths.V(1.30, -.07, s*.13), maths.V(.34, .25, .22), .95})
		masses = append(masses, mass{maths.V(.31, -.21, s*.47), maths.V(.38, .16, .40), .85})
		masses = append(masses, mass{maths.V(-1.34, -.11, s*.22), maths.V(.42, .15, .21), 1.15})
	}
	field := func(p maths.Vec) float64 {
		density := 0.
		for _, m := range masses {
			x := (p.X - m.center.X) / m.radius.X
			y := (p.Y - m.center.Y) / m.radius.Y
			z := (p.Z - m.center.Z) / m.radius.Z
			density += m.strength * math.Exp(-2.1*(x*x+y*y+z*z))
		}
		d := .30 - density
		// A tapered midline cleft separates the two distal hind flippers while
		// preserving their common connection to the pelvis further forward.
		if p.X < -1.38 {
			w := math.Min(1, (-1.38-p.X)/.20)
			d = math.Max(d, (.055-math.Abs(p.Z))*w-.04*(1-w))
		}
		return d
	}
	warp := func(p maths.Vec) maths.Vec {
		u := math.Max(0, math.Min(1, (-p.X-1.1)/.5))
		side := 1.
		if p.Z < 0 {
			side = -1
		}
		p.Y += side * .12 * math.Sin(phase) * u
		if math.Abs(yaw) < 1e-9 {
			return p
		}
		s := 1.6 - p.X
		k := yaw / 3.2
		a := k * s
		return maths.V(1.6-math.Sin(a)/k+p.Z*math.Sin(a), p.Y, (1-math.Cos(a))/k+p.Z*math.Cos(a))
	}
	skin, e := bioformFieldMesh(field, warp)
	if e != nil {
		return nil, e
	}
	coat := &thing.Material{Name: "walrus skin", Colour: maths.RGB(.28, .16, .115), Gloss: .13, Satin: .59}
	ivory := &thing.Material{Name: "walrus ivory", Colour: maths.RGB(.66, .55, .39), Gloss: .15, Satin: .42}
	eye := &thing.Material{Name: "eye and nostril", Colour: maths.RGB(.018, .013, .011), Gloss: .4}
	bristle := &thing.Material{Name: "vibrissae", Colour: maths.RGB(.68, .58, .43), Gloss: .08}
	parts := []thing.Thing{{Shape: skin, Material: coat, Motion: thing.Still(maths.NewSubspace(maths.Vec{}, maths.Identity, 1))}}
	for _, s := range []float64{-1, 1} {
		// The actual surface controls eye placement, rather than an assumed radius.
		lo, hi := 0., .9
		for i := 0; i < 30; i++ {
			z := (lo + hi) * .5
			if field(maths.V(1.02, .15, s*z)) < 0 {
				lo = z
			} else {
				hi = z
			}
		}
		at := warp(maths.V(1.02, .15, s*((lo+hi)*.5+.01)))
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: .027}, Material: eye, Motion: thing.Still(maths.NewSubspace(at, maths.Identity, 1))})
		lo, hi = .9, 1.8
		for i := 0; i < 30; i++ {
			x := (lo + hi) * .5
			if field(maths.V(x, .08, s*.055)) < 0 {
				lo = x
			} else {
				hi = x
			}
		}
		at = warp(maths.V((lo+hi)*.5+.006, .08, s*.055))
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: .012}, Material: eye, Motion: thing.Still(maths.NewSubspace(at, maths.Identity, 1))})
		tooth, e := walrusFresh5Tooth(s, warp)
		if e != nil {
			return nil, e
		}
		parts = append(parts, thing.Thing{Shape: tooth, Material: ivory, Motion: thing.Still(maths.NewSubspace(maths.Vec{}, maths.Identity, 1))})
		for i := 0; i < 100; i++ {
			u := math.Mod(float64(i)*.61803398875, 1)
			v := math.Mod(float64(i)*.41421356237, 1)
			y := .045 - .22*u
			z := s * (.03 + .18*v)
			lo, hi := .9, 1.8
			if field(maths.V(lo, y, z)) >= 0 {
				continue
			}
			for j := 0; j < 24; j++ {
				x := (lo + hi) * .5
				if field(maths.V(x, y, z)) < 0 {
					lo = x
				} else {
					hi = x
				}
			}
			x := (lo + hi) * .5
			start := warp(maths.V(x, y, z))
			tip := warp(maths.V(x+.045+.025*u, y-.025-.045*v, z+s*(.02+.035*u)))
			axis := tip.Sub(start)
			parts = append(parts, thing.Thing{Shape: shape.Tube{Radius: .0008, Thick: .0016, Height: axis.Len()}, Material: bristle, Motion: thing.Still(maths.NewSubspace(start.Add(tip).Scale(.5), maths.Upright(axis), 1))})
		}
	}
	return parts, nil
}
func walrusFresh5Tooth(side float64, warp func(maths.Vec) maths.Vec) (*shape.Mesh, error) {
	const sections, radial = 20, 24
	path := func(t float64) maths.Vec { return maths.V(1.38+.085*t*t, -.13-.47*t, side*(.15+.015*t)) }
	vs := make([]maths.Vec, 0, (sections+1)*radial+2)
	fs := make([][3]int, 0, 2*sections*radial+2*radial)
	for i := 0; i <= sections; i++ {
		t := float64(i) / sections
		c := path(t)
		r := .057 * math.Pow(1-.985*t, .75)
		for j := 0; j < radial; j++ {
			a := 2 * math.Pi * float64(j) / radial
			vs = append(vs, warp(c.Add(maths.V(r*math.Cos(a), 0, r*math.Sin(a)))))
		}
	}
	for i := 0; i < sections; i++ {
		for j := 0; j < radial; j++ {
			a := i*radial + j
			b := i*radial + (j+1)%radial
			c := (i+1)*radial + (j+1)%radial
			d := (i+1)*radial + j
			fs = append(fs, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	a := len(vs)
	vs = append(vs, warp(path(0)))
	b := len(vs)
	vs = append(vs, warp(path(1)))
	for j := 0; j < radial; j++ {
		k := (j + 1) % radial
		fs = append(fs, [3]int{a, k, j}, [3]int{b, sections*radial + j, sections*radial + k})
	}
	return shape.NewMesh(vs, fs, nil, false)
}
