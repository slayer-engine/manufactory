package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/thing"
)

// A closed gular sling. Its top cuff is embedded in the rear palate and
// its bottom cuff in the mandibular floor. Behind the hinge the same
// surface continues into the neck. The two side walls are the cheeks.
// Their leading edges reach further along the jaw than the central throat.
const gularTop, gularFloor = -.012, -.134

// skinGularSling builds the closed mesh for the gular throat sling and cheek lining.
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

// gularBind blends a rest point on the gular sling between the neck, skull and jaw frames.
func (maker skinMaker) gularBind(rest maths.Vec) maths.Vec {
	depth := max(0, min(1, (gularTop-rest.Y)/(gularTop-gularFloor)))
	front := maths.Smooth(3.73, skinHingeX+.035, rest.X)
	neck := maker.rig(rest)
	upper := neck.Add(maker.head(rest).Sub(neck).Scale(front))
	return upper.Add(maker.jaw(rest).Sub(upper).Scale(front * depth))
}

type skinGularCoat struct{}

// At returns the throat-to-neck gradient colour at rest point rest.
func (skinGularCoat) At(rest maths.Vec) maths.Light {
	inside := skinOralTint(rest, .36+3.2*math.Abs(rest.Z))
	// Recessed central throat is dark; outer folds approach the adjacent
	// neck colour at their rear attachment.
	outside := skinBodyCoat{}.At(rest)
	outer := maths.Smooth(.045, .123, math.Abs(rest.Z)) * (1 - maths.Smooth(3.97, 4.14, rest.X))
	return inside.Scale(1 - .8*outer).Add(outside.Scale(.8 * outer))
}

var skinGularMaterial = &thing.Material{Name: "mosasaur gular sling and cheek lining", Texture: skinGularCoat{}, Colour: skinGumShade, Gloss: .10, Satin: .30}

// gularExteriorBind stretches the existing low neck surface to a seat inside
// the opened jaw. Dorsal skin, oral lining and the upper lip keep their own
// binding. Rest points and topology are shared exactly with the stock coat.
func (maker skinMaker) gularExteriorBind(p maths.Vec) maths.Vec {
	posed := maker.axialWithLip(p)
	const back = 3.12
	if p.X <= back || p.X >= skinBodyFront {
		return posed
	}
	neck := skinBlend(skinBodyKeys, p.X)
	head := skinBlend(skinSkullKeys, p.X)
	occiput := maths.Smooth(skinOcciputStart, skinOcciputEnd, p.X)
	centre := neck[skinKeyCentre] + occiput*(head[skinKeyCentre]-neck[skinKeyCentre])
	depth := neck[skinKeyDown] + occiput*(head[skinKeyDown]-neck[skinKeyDown])
	width := neck[skinKeyHalf] + occiput*(head[skinKeyHalf]-neck[skinKeyHalf])
	span := max(-1., min(1., p.Z/width))
	lateral := maths.Smooth(.40, .91, math.Abs(span))
	// Recruit the visible side of the neck down to the belly. Across
	// the dorsal midline only the low original ventral mask applies.
	low := maths.Smooth(.16-.47*lateral, .68-.53*lateral, (centre-p.Y)/depth)
	along := maths.Smooth(back, 3.77, p.X) * (1 - maths.Smooth(3.88, skinBodyFront, p.X))
	weight := low * along
	if weight == 0 {
		return posed
	}
	// Carry lateral fibres to the actual outside jaw contour. The small
	// inset puts their endpoint inside the mandibular skin. A rolling
	// fold between the embedded seat and the fixed neck remains visible
	// from the side even at full gape.
	seatX := 4.50 + .58*(p.X-3.825)
	jawWidth := skinBlend(skinJawKeys, seatX)[skinKeyHalf]
	seatZ := .995 * jawWidth * span
	seat := maths.V(seatX, skinLowerEdge(skinJawKeys, seatX, seatZ)+.006+.05*(p.Y-centre+depth), seatZ)
	neutralSeat := maker.head(seat)
	hingeDelta := maker.jaw(seat).Sub(neutralSeat)
	open := maths.Smooth(.035, .61, maker.gape)
	// Progressively unfold the slack between the neck and its forward
	// seat. The lower edge remains buried at the centre of the band.
	stretch := neutralSeat.Sub(posed).Scale(open)
	fold := maths.V(0, -.042, .058*span).Scale(open * 4 * weight * (1 - weight) * lateral)
	rolled := maker.head(p.Add(fold)).Sub(maker.head(p))
	return posed.Add(hingeDelta.Add(stretch).Scale(weight * maths.Smooth(.035, .14, maker.gape))).Add(rolled)
}
