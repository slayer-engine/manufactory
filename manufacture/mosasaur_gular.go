package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// A closed gular sling. Its top cuff is embedded in the rear palate and
// its bottom cuff in the mandibular floor. Behind the hinge the same
// surface continues into the neck. The two side walls are the cheeks.
// Their leading edges reach further along the jaw than the central throat.
const gularTop, gularFloor = -.012, -.134

func skinGularSling() skinSolid {
	const sides, layers = 48, 12
	var solid skinSolid
	for layer := 0; layer <= layers; layer++ {
		v := float64(layer) / layers
		for i := range sides {
			angle := 2 * math.Pi * float64(i) / sides
			c, s := math.Cos(angle), math.Sin(angle)
			front := maths.Smooth(.0, .45, c)
			x := 3.855 + .215*math.Copysign(math.Sqrt(math.Abs(c)), c) + .188*front*s*s
			// Keep the forward wings medial to the posterior tooth roots,
			// including at their greatest extent when the mouth opens.
			width := (.135 - .054*maths.Smooth(4.01, 4.14, x)) * (1 - .09*v)
			z := width * math.Copysign(math.Sqrt(math.Abs(s)), s)
			y := gularTop + (gularFloor-gularTop)*v
			solid.points = append(solid.points, maths.V(x, y, z))
		}
	}
	for layer := 0; layer < layers; layer++ {
		for i := range sides {
			a := layer*sides + i
			b := layer*sides + (i+1)%sides
			solid.faces = append(solid.faces, [3]int{a, b, a + sides}, [3]int{b, b + sides, a + sides})
		}
	}
	// The cap centres lie toward the back of the non-convex leading
	// edge; the entire fan stays within the soft body's footprint.
	for _, layer := range []int{0, layers} {
		y := solid.points[layer*sides].Y
		centre := len(solid.points)
		solid.points = append(solid.points, maths.V(3.83, y, 0))
		for i := range sides {
			solid.faces = append(solid.faces, [3]int{centre, layer*sides + i, layer*sides + (i+1)%sides})
		}
	}
	return solid
}

func (maker skinMaker) gularBind(rest maths.Vec) maths.Vec {
	depth := max(0, min(1, (gularTop-rest.Y)/(gularTop-gularFloor)))
	front := maths.Smooth(3.73, skinHingeX+.035, rest.X)
	neck := maker.rig(rest)
	upper := neck.Add(maker.head(rest).Sub(neck).Scale(front))
	return upper.Add(maker.jaw(rest).Sub(upper).Scale(front * depth))
}

type skinGularCoat struct{}

func (skinGularCoat) At(rest maths.Vec) maths.Light {
	inside := skinOralTint(rest, .36+3.2*math.Abs(rest.Z))
	// Recessed central throat is dark; outer folds approach the adjacent
	// neck colour at their rear attachment.
	outside := skinBodyCoat{}.At(rest)
	outer := maths.Smooth(.045, .123, math.Abs(rest.Z)) * (1 - maths.Smooth(3.97, 4.14, rest.X))
	return inside.Scale(1 - .8*outer).Add(outside.Scale(.8 * outer))
}

var skinGularMaterial = &thing.Material{Name: "mosasaur gular sling and cheek lining", Texture: skinGularCoat{}, Colour: skinGumShade, Gloss: .10, Satin: .30}
