package pelage

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// UnderShare is how much of the coat's colour the skin under it has. Hair
// shades its own roots, so skin as bright as the hair shows as gaps.
const UnderShare = .55

// Under is a coat's paint as the skin beneath it wears it.
type Under struct{ Paint texture.Texture }

// At is the skin's colour under the hair rooted at a point.
func (under Under) At(p maths.Vec) maths.Light { return under.Paint.At(p).Scale(UnderShare) }

// swatchHalf is half the swatch's length, height and width, in metres: a
// bolster about as round as a small dog's flank.
var swatchHalf = maths.V(.110, .055, .060)

// TwoTone is the swatch's paint: Dark above and Light below, meeting at a
// real edge that the hair itself breaks up.
type TwoTone struct {
	Dark, Light maths.Light
	Seed        uint64
}

// At is the colour of the hair rooted at a point.
func (paint TwoTone) At(p maths.Vec) maths.Light {
	edge := -.012 + .012*noise.Gradient(paint.Seed, p.X*22, 0, p.Z*22)
	much := maths.Smooth(-.0015, .0015, p.Y-edge)
	return paint.Light.Scale(1 - much).Add(paint.Dark.Scale(much))
}

// Combed is the coat combed as a swatch is: along the bolster to the back,
// with a whorl on its near side and a parting along its top, so that one
// picture shows all a lie can do.
func (coat Coat) Combed() Coat {
	coat.Strokes = []Stroke{
		{Name: "along", At: Place{0, 0, 0}, Toward: Place{-1, 0, 0}, Reach: .12},
		{Name: "down", At: Place{-.06, .05, .03}, Toward: Place{-.35, -.6, .75},
			Reach: .035, Paired: true},
	}
	coat.Whorls = []Whorl{{Name: "whorl", At: Place{.055, .010, .050}, Reach: .022,
		Twist: 50, Strong: 1.6}}
	coat.Patches = nil
	return coat
}

// Swatch is a coat on a bolster, resting on the ground at nought: the way to
// see what a coat's numbers do before there is an animal to wear it.
func Swatch(coat Coat, paint texture.Texture, seed uint64) ([]thing.Thing, maths.Box, error) {
	points, faces := bolster()
	made := make([]maths.Vec, len(points))
	normals := make([]maths.Vec, len(points))
	for i, p := range points {
		made[i] = maths.V(p.X, p.Y+swatchHalf.Y, p.Z)
		normals[i] = maths.V(p.X/(swatchHalf.X*swatchHalf.X), p.Y/(swatchHalf.Y*swatchHalf.Y),
			p.Z/(swatchHalf.Z*swatchHalf.Z)).Unit()
	}
	hide, err := mesh.NewWithRestPoints(made, points, faces, normals, true)
	if err != nil {
		return nil, maths.Box{}, fmt.Errorf("pelage: swatch: %w", err)
	}
	parts := []thing.Thing{{Shape: hide, Motion: thing.Still(maths.Local()),
		Material: &thing.Material{Name: "hide", Texture: Under{paint}}}}
	fur, err := coat.Grow(Skin{Points: made, Rest: points, Faces: faces}, paint, seed)
	if err != nil {
		return nil, maths.Box{}, err
	}
	parts = append(parts, fur...)
	box := maths.EmptyBounds()
	for _, one := range parts {
		box = geometry.Enclosing(box, one.Shape.Bounds())
	}
	return parts, box, nil
}

// bolster is an egg about nought, its two ends closed on one corner each.
func bolster() ([]maths.Vec, [][3]int) {
	const around, along = 96, 72
	points := []maths.Vec{maths.V(swatchHalf.X, 0, 0)}
	for i := 1; i < along; i++ {
		down := math.Pi * float64(i) / along
		for j := range around {
			turn := 2 * math.Pi * float64(j) / around
			points = append(points, maths.V(swatchHalf.X*math.Cos(down),
				swatchHalf.Y*math.Sin(down)*math.Cos(turn),
				swatchHalf.Z*math.Sin(down)*math.Sin(turn)))
		}
	}
	last := len(points)
	points = append(points, maths.V(-swatchHalf.X, 0, 0))
	at := func(i, j int) int { return 1 + (i-1)*around + j%around }
	var faces [][3]int
	for j := range around {
		faces = append(faces, [3]int{0, at(1, j), at(1, j+1)},
			[3]int{last, at(along-1, j+1), at(along-1, j)})
		for i := 1; i < along-1; i++ {
			faces = append(faces, [3]int{at(i, j), at(i+1, j), at(i+1, j+1)},
				[3]int{at(i, j), at(i+1, j+1), at(i, j+1)})
		}
	}
	return points, faces
}
