package eyewear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Lenses, in millimetres. Picked.
const (
	plainThick = 1.8 // a lens with an even tint, or none
	glassAhead = .9  // the lens's face ahead of the middle of its rim
	grooved    = .5  // how far a lens goes into its rim
	glassRings = 26  // rings of places from a lens's middle to its edge
)

// thick is how thick a lens is at a height, in metres. A tint that fades is
// thinner glass at the foot.
func (one *front) thick(y float64) float64 {
	tint := one.row.Tint
	if tint.Through == nil || tint.Fade >= 1 {
		return one.unit * plainThick
	}
	foot := max(thickest*tint.Fade, thinnest)
	share := min(max(y/(one.unit*one.row.Lens.High)+.5, 0), 1)
	return one.unit * (foot + (foot/tint.Fade-foot)*share)
}

// glassBack is where the back of a lens is, behind or ahead of the front's
// middle, at a place on the flat.
func (made *Glasses) glassBack(flat maths.Vec) float64 {
	one := made.front
	return one.bulge(math.Abs(flat.X)-one.middle, flat.Y) + one.unit*glassAhead - one.thick(flat.Y)
}

// How a coating lies on a lens, in millimetres: just ahead of its face, so
// that no ray takes the two for one. A real one is a thousandth as thick.
const (
	coatAhead = .15
	coatThick = .12
)

// lenses are the two lenses, or the one: a face, a back and an edge, which is
// in the rim.
func (made *Glasses) lenses() []*solid.Shape { return made.slabs(glassAhead, made.front.thick) }

// slabs are a pane over each eye, or one over both.
func (made *Glasses) slabs(ahead float64, thick func(y float64) float64) []*solid.Shape {
	if made.Row.Lens.Whole {
		return []*solid.Shape{made.slab(1, ahead, thick)}
	}
	return []*solid.Shape{made.slab(1, ahead, thick), made.slab(-1, ahead, thick)}
}

// coats are the coatings on the two lenses, when they have any.
func (made *Glasses) coats() []*solid.Shape {
	if made.Row.Tint.Coat == nil {
		return nil
	}
	thin := func(float64) float64 { return made.front.unit * coatThick }
	const ahead = glassAhead + coatAhead + coatThick
	return made.slabs(ahead, thin)
}

// coat is what a coating is made of. It bends nothing, and its face throws
// back so much of each colour as a metal of those colours would. What its back
// throws back is lost: a renderer follows the first mirror a look meets.
func (made *Glasses) coat() *thing.Material {
	const nothing = 1 // the refractive index of air
	return &thing.Material{Name: made.Row.Name + " coating", Gloss: 1, Index: nothing, Through: 1, Pane: true,
		Metal: finish.Mirrored(*made.Row.Tint.Coat)}
}

// slab is a pane of a lens's outline and its curve, so many millimetres ahead
// of the middle of the rim and so thick at each height.
func (made *Glasses) slab(sign, ahead float64, thick func(y float64) float64) *solid.Shape {
	one, shape := made.front, &solid.Shape{}
	count := len(one.hole)
	// its rings grow from a place that sees all its edge: well over the
	// notch, in a whole one
	from := 0.0
	if one.row.Lens.Whole {
		from = .45 * one.unit * one.row.Lens.High / 2
	}
	place := func(ring, k int, back bool) maths.Vec {
		at := one.hole[k%count]
		long := math.Hypot(at[0], at[1]-from)
		share := float64(ring) / glassRings * (1 + one.unit*grooved/long)
		x, y := share*at[0], from+share*(at[1]-from)
		z := one.bulge(x, y) + one.unit*ahead
		if back {
			z -= thick(y)
		}
		return made.placed(maths.V(sign*(one.middle+x), y, z))
	}
	face := func(a, b, c int, flip bool) {
		if flip {
			b, c = c, b
		}
		shape.Faces = append(shape.Faces, [3]int{a, b, c})
	}
	for _, back := range [2]bool{false, true} {
		flip := back == (sign > 0)
		heart := len(shape.Points)
		shape.Points = append(shape.Points, place(0, 0, back))
		for ring := 1; ring <= glassRings; ring++ {
			for k := range count {
				shape.Points = append(shape.Points, place(ring, k, back))
			}
		}
		at := func(ring, k int) int { return heart + 1 + (ring-1)*count + k%count }
		for k := range count {
			face(heart, at(1, k), at(1, k+1), flip)
			for ring := 1; ring < glassRings; ring++ {
				face(at(ring, k), at(ring+1, k), at(ring+1, k+1), flip)
				face(at(ring, k), at(ring+1, k+1), at(ring, k+1), flip)
			}
		}
	}
	first := len(shape.Points)
	for k := range count {
		shape.Points = append(shape.Points, place(glassRings, k, false), place(glassRings, k, true))
	}
	for k := range count {
		a, b := first+2*k, first+2*((k+1)%count)
		face(a, a+1, b+1, sign < 0)
		face(a, b+1, b, sign < 0)
	}
	shape.Out = finish.Outward(shape.Points, shape.Faces)
	return shape
}

// glass is what the lenses are made of: a clear dielectric that bends and
// mirrors by its own index, and takes from light by how far it goes in it.
func (made *Glasses) glass() (*thing.Material, error) {
	taken := maths.RGB(6, 4, 5) // a metre of clear glass, picked near float glass
	if through := made.Row.Tint.Through; through != nil {
		top := made.front.thick(math.Inf(1))
		each := func(share float64) float64 { return -math.Log(min(max(share, .002), 1)) / top }
		taken = maths.RGB(each(through[0]), each(through[1]), each(through[2]))
	}
	name := made.Row.Name + " lens"
	medium, err := thing.NewClearMedium(name, taken, 1)
	// a pane, so that a lamp's light gets through to the face behind it
	return &thing.Material{Name: name, Gloss: 1, Index: finish.Unlike(made.Row.Lens.Index, name), Through: 1,
		Rank: 1, Pane: true, ClearMedium: medium}, err
}
