package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
	"github.com/janearc/slayer/kernel/scene/texture"
)

// These oral colours are authored. Read them in rest space so the paint
// follows the jaw without swimming between frames.
var (
	skinPalateShade = maths.RGB(.114, .030, .034)
	skinGumShade    = maths.RGB(.294, .113, .092)
	skinEnamelRoot  = maths.RGB(.49, .377, .259)
	skinEnamelIvory = maths.RGB(.655, .594, .470)
)

// skinOralAt keeps the exterior skin pattern and scale finish away from
// the mouth even where the lining colour varies.
func skinOralAt(coat texture.Texture, point maths.Vec) bool {
	oral, ok := coat.(interface{ oralAt(maths.Vec) bool })
	return ok && oral.oralAt(point)
}

// skinOralTint computes the mucosal palate-to-gum gradient colour at rest point.
func skinOralTint(point maths.Vec, side float64) maths.Light {
	edge := skinStep(.13, .83, side)
	far := skinStep(4.02, 4.78, point.X)
	middle := skinPalateShade.Scale(1 - far).Add(skinLiningColour.Scale(far))
	colour := middle.Scale(1 - edge).Add(skinGumShade.Scale(edge))
	cloud := noise.Gradient(142, 12*point.X, 23*point.Y, 20*point.Z)
	grain := noise.Gradient(143, 35*point.X, 38*point.Y, 32*point.Z)
	return colour.Scale(1 + .22*cloud + .07*grain)
}

type skinTongueCoat struct{}

// At returns the tongue mucosa colour at rest point.
func (skinTongueCoat) At(point maths.Vec) maths.Light {
	return skinOralTint(point, .30+math.Abs(point.Z)*11)
}

// skinEnamel darkens the cervical enamel near the gum and adds low
// contrast warm variation along each row.
type skinEnamel struct{ jaw bool }

// At returns the root-to-crown enamel colour at rest point.
func (coat skinEnamel) At(point maths.Vec) maths.Light {
	section := skinBlend(skinSkullKeys, point.X)
	root := skinLowerEdge(skinSkullKeys, point.X, skinUpperLateral*section[skinKeyHalf])
	crownHeight := root - point.Y
	if coat.jaw {
		section = skinBlend(skinJawKeys, point.X)
		root = skinSurfaceHeight(skinJawKeys, point.X, skinLowerLateral*section[skinKeyHalf])
		crownHeight = point.Y - root
	}
	tip := skinStep(-.008, .054, crownHeight)
	colour := skinEnamelRoot.Scale(1 - tip).Add(skinEnamelIvory.Scale(tip))
	warmth := noise.Gradient(52, 13*point.X, 7*point.Y, 8*point.Z)
	return colour.Times(maths.RGB(1+.10*warmth, 1+.075*warmth, 1+.038*warmth))
}
