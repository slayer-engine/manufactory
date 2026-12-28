package canids

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The grid an ear is drawn on: up its length and across it.
const (
	earRows   = 56
	earAcross = 28
	earRim    = 5 // how many cells in from its edge the coat comes round it
)

// Within an ear the hair is thin over the skin; picked.
const (
	innerDensity = .14
	innerLength  = .8
)

// curve is a point a share of the way along a line, each point passed through.
// Past either end it goes on as the line does.
func curve(line []maths.Vec, share float64) maths.Vec {
	scaled := math.Max(0, math.Min(share, 1-1e-9)) * float64(len(line)-1)
	at := int(scaled)
	t := scaled - float64(at)
	point := func(i int) maths.Vec {
		switch last := len(line) - 1; {
		case i < 0:
			return line[0].Scale(2).Sub(line[1])
		case i > last:
			return line[last].Scale(2).Sub(line[last-1])
		}
		return line[i]
	}
	a, b, c, d := point(at-1), point(at), point(at+1), point(at+2)
	mix := geometry.CatmullRom
	return maths.V(mix(a.X, b.X, c.X, d.X, t), mix(a.Y, b.Y, c.Y, d.Y, t),
		mix(a.Z, b.Z, c.Z, d.Z, t))
}

// pinna is the bare front of an ear: dark down in its funnel, paler and warmer
// toward the tip, with veins branching up it.
type pinna struct {
	skin       maths.Light
	root, rise maths.Vec // rise is a whole ear long
}

// pinna is the row's ear front on the side given.
func (row earRow) pinna(skin maths.Light, right bool) pinna {
	root := sided(vec(row.Line[0]), right)
	return pinna{skin: skin, root: root,
		rise: sided(vec(row.Line[len(row.Line)-1]), right).Sub(root)}
}

// At is the front's colour at p, a rest point.
func (front pinna) At(p maths.Vec) maths.Light {
	const veins, thin = 34, .10
	share := p.Sub(front.root).Dot(front.rise) / front.rise.Dot(front.rise)
	deep := maths.Smooth(-.05, .55, share)
	vein := math.Abs(noise.Gradient(11, p.X*veins, p.Y*veins*.35, p.Z*veins))
	shade := (.22 + .78*deep) * (1 - .22*(1-maths.Smooth(0, thin, vein)))
	return front.skin.Scale(shade)
}

// leaf is an ear's cupped sheet at rest, lifted through the middle and not at
// its edge, so that two of them close on one another.
func (row earRow) leaf(right bool, lift float64) []maths.Vec {
	line := make([]maths.Vec, len(row.Line))
	for i, at := range row.Line {
		line[i] = sided(vec(at), right)
	}
	facing := sided(vec(row.Facing).Unit(), right)
	points := []maths.Vec{}
	for i := range earRows + 1 {
		share := float64(i) / earRows
		at := curve(line, share)
		way := curve(line, share+.01).Sub(curve(line, share-.01)).Unit()
		side := way.Cross(facing).Unit()
		front := side.Cross(way).Unit()
		// a funnel at the root, broad above it, and drawn to a point
		closing := math.Pow(math.Max(.002, 1-math.Pow(share, 2.1)), .62)
		// drawn in at the root, cup and all, so that when an ear leans its
		// corners stay inside the skull
		rooted := maths.Smooth(0, .24, share)
		wide := row.Width * closing * (.20 + .24*rooted + .56*maths.Smooth(0, .32, share))
		// a cup is as deep as it is wide allows: one still deep where its width
		// has run out ends, seen edge on, in a bar
		curl := row.Cup * closing * (.15 + .85*rooted) * (1 - .55*share + .15*(1-maths.Smooth(0, .30, share)))
		folds := .16 * row.Cup * (1 - maths.Smooth(.18, .62, share)) * maths.Smooth(0, .12, share)
		for k := range earAcross + 1 {
			over := 2*float64(k)/earAcross - 1
			// gristle stands in ridges up the lower half of the cup
			ridge := folds * (1 - over*over) * math.Cos(3*math.Pi*over)
			points = append(points, at.Add(side.Scale(wide*over)).
				Add(front.Scale(curl*over*over+ridge+lift*(1-over*over)*(1-.6*share))))
		}
	}
	return points
}

// ear is one ear: a furred back, and a front of thin hair over the skin.
func (flesh *body) ear(right bool, worn coat, fur pelage.Coat, seed uint64) ([]thing.Thing, error) {
	row := flesh.profile.Ears
	moved, err := flesh.Stood.On(row.On, right)
	if err != nil {
		return nil, err
	}
	facing := sided(vec(row.Facing).Unit(), right)
	faces := [][3]int{}
	for i := range earRows {
		for k := range earAcross {
			a := i*(earAcross+1) + k
			c := a + earAcross + 1
			faces = append(faces, [3]int{a, a + 1, c}, [3]int{a + 1, c + 1, c})
		}
	}
	middle := earRows/2*(earAcross+1) + earAcross/2
	parts := []thing.Thing{}
	for _, inner := range []bool{false, true} {
		half := -row.Thick / 2
		if inner {
			half = -half
		}
		rest, sides := row.leaf(right, half), append([][3]int{}, faces...)
		if (geometry.UnitNormals(rest, sides)[middle].Dot(facing) > 0) != inner {
			geometry.ReverseFaces(sides)
		}
		skin := carried(rest, sides, moved)
		shape, err := skin.Mesh()
		if err != nil {
			return nil, err
		}
		material := &thing.Material{Name: "ear back", Texture: hide{worn}, Gloss: .06, Satin: .5}
		if inner {
			material = &thing.Material{Name: "ear front", Colour: light(flesh.dog.Pinna),
				Texture: row.pinna(light(flesh.dog.Pinna), right), Gloss: .1, Satin: .5}
		}
		parts = append(parts, thing.Thing{Shape: shape, Material: material})
		bare, furred := [][3]int{}, skin.Faces
		if inner { // the fur comes round the edge, and stops
			furred = nil
			for i, f := range skin.Faces {
				if k := i / 2 % earAcross; k < earRim || k >= earAcross-earRim {
					furred = append(furred, f)
				} else {
					bare = append(bare, f)
				}
			}
		}
		thin := fur
		thin.Density *= innerDensity
		thin.Length *= innerLength
		for _, one := range []struct {
			coat  pelage.Coat
			faces [][3]int
		}{{fur, furred}, {thin, bare}} {
			if len(one.faces) == 0 {
				continue
			}
			grown, err := one.coat.Grow(pelage.Skin{Points: skin.Points, Rest: skin.Rest,
				Faces: one.faces}, worn, seed+31)
			if err != nil {
				return nil, err
			}
			parts = append(parts, grown...)
		}
	}
	return parts, nil
}
