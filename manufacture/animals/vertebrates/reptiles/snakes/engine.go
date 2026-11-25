// Package snakes builds the checked, static snake profiles in local metres.
package snakes

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

// Result is one static snake's visible parts and conservative local extent.
type Result struct {
	Parts  []thing.Thing
	Bounds maths.Box
}

// Extent bounds the straight static animal and its eyes without building it.
// The X axis runs from tail to snout, centered on the origin.
func Extent(p Profile) (maths.Box, error) {
	if err := p.Validate(); err != nil {
		return maths.Box{}, err
	}
	wide, high := 0., 0.
	for _, s := range p.Stations {
		wide = math.Max(wide, s.Width*p.Length)
		high = math.Max(high, s.Height*p.Length)
	}
	eye := p.Head.EyeSize * p.Length
	return maths.Box{Min: maths.V(-p.Length/2-eye, -high-eye, -wide-eye), Max: maths.V(p.Length/2+eye, high+eye, wide+eye)}, nil
}

// Build constructs a single closed, unposed body and paired eyes. The body
// and its paint retain their own snapshots of the checked profile.
func Build(p Profile) (Result, error) {
	box, err := Extent(p)
	if err != nil {
		return Result{}, err
	}
	p.Stations = append([]Station(nil), p.Stations...)
	const around = 24
	const subdivisions = 4
	rows := (len(p.Stations)-1)*subdivisions + 1
	points := make([]maths.Vec, 0, rows*around+2)
	ring := func(at, width, height float64) {
		for j := 0; j < around; j++ {
			angle := 2 * math.Pi * float64(j) / around
			points = append(points, maths.V((at-.5)*p.Length, height*p.Length*math.Cos(angle), width*p.Length*math.Sin(angle)))
		}
	}
	for i := 0; i < len(p.Stations)-1; i++ {
		a, b := p.Stations[i], p.Stations[i+1]
		for step := 0; step < subdivisions; step++ {
			f := float64(step) / subdivisions
			ring(a.At+(b.At-a.At)*f, a.Width+(b.Width-a.Width)*f, a.Height+(b.Height-a.Height)*f)
		}
	}
	last := p.Stations[len(p.Stations)-1]
	ring(last.At, last.Width, last.Height)
	points = append(points, maths.V(-p.Length/2, 0, 0), maths.V(p.Length/2, 0, 0))
	faces := geometry.IndexedLoftFaces(rows, around)
	skin, err := mesh.New(points, faces, geometry.UnitNormals(points, faces), true)
	if err != nil {
		return Result{}, err
	}
	body := thing.Thing{Shape: skin, Material: &thing.Material{Name: p.Kind + " skin", Texture: snakePaint{profile: p}, Satin: .24}, Motion: thing.Still(maths.Local())}
	parts := []thing.Thing{body}
	width, height := section(p.Stations, p.Head.EyeAt)
	eyeRadius := p.Head.EyeSize * p.Length
	centreY := p.Head.EyeHeight * height * p.Length
	centreZ := width * p.Length * math.Sqrt(1-p.Head.EyeHeight*p.Head.EyeHeight)
	look := &thing.Material{Name: p.Kind + " eyes", Colour: maths.RGB(.015, .012, .009), Gloss: .32, Satin: .28}
	for _, side := range []float64{-1, 1} {
		centre := maths.V((p.Head.EyeAt-.5)*p.Length, centreY, side*centreZ)
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: eyeRadius}, Material: look, Motion: thing.Still(maths.NewSubspace(centre, maths.Identity, 1))})
	}
	return Result{Parts: parts, Bounds: box}, nil
}

// section linearly interpolates authored half-radii; all radii are positive.
func section(stations []Station, at float64) (wide, high float64) {
	at = math.Max(0, math.Min(1, at))
	for i := 1; i < len(stations); i++ {
		a, b := stations[i-1], stations[i]
		if at <= b.At {
			f := (at - a.At) / (b.At - a.At)
			return a.Width + (b.Width-a.Width)*f, a.Height + (b.Height-a.Height)*f
		}
	}
	last := stations[len(stations)-1]
	return last.Width, last.Height
}
