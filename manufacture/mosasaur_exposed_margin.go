package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/texture"
)

// Four lower crowns sit in shallow scallops in the opposing upper edge.
// Use the established row spacing and the rearward lean of the crown.
// The two sides are deliberately asynchronous in their distribution.
func skinLowerSocket(p maths.Vec) float64 {
	indices := [4]int{1, 4, 8, 12}
	if p.Z < 0 {
		indices = [4]int{2, 5, 9, 13}
	}
	var pocket float64
	for _, i := range indices {
		root := skinLowerFirst - float64(i)*skinLowerGap + .004*math.Sin(float64(i)*2.2)
		tip := root - .020
		pocket = max(pocket, 1-maths.Smooth(.007, .034, math.Abs(p.X-tip)))
	}
	return pocket
}

// skinTightMargin pulls the skull and jaw margins inward and scallops sockets for lower crowns.
func skinTightMargin(p maths.Vec, jaw bool) maths.Vec {
	if p.X <= skinLipStart || p.X >= skinSkullTip {
		return p
	}
	span := maths.Smooth(skinLipStart, 4.15, p.X) * (1 - maths.Smooth(5.065, skinSkullTip, p.X))
	if jaw {
		// Keep only a small fraction of the closed cuff at the upper edge
		// of the dentary. Its outer flank follows its own bony width.
		seated := skinLowerLip(p, 0)
		return p.Add(seated.Sub(p).Scale(.12))
	}
	section := skinBlend(skinSkullKeys, p.X)
	side := maths.Smooth(.38, .73, math.Abs(p.Z)/section[skinKeyHalf])
	// The inferior maxillary wall rises toward the selected lower tips.
	// Spread that displacement through the section to keep the ordered
	// surface continuous and leave the dorsal face and orbit unaffected.
	height := (p.Y - section[skinKeyCentre]) / section[skinKeyDown]
	ventral := 1 - maths.Smooth(-.77, .65, height)
	socket := skinLowerSocket(p) * span * side * ventral
	seated := skinUpperLip(p, 0)
	out := p.Add(seated.Sub(p).Scale(.13))
	out.Y += .054 * socket
	out.Z -= math.Copysign(.017*socket, p.Z)
	return out
}

type exposedMarginCoat struct {
	base texture.Texture
	jaw  bool
}

// At returns the exposed gum and flank coat colour at rest point p.
func (coat exposedMarginCoat) At(p maths.Vec) maths.Light { return coat.Within(p, 0) }

// Within returns the exposed gum and flank coat colour filtered over footprint fp.
func (coat exposedMarginCoat) Within(p maths.Vec, fp float64) maths.Light {
	base := texture.Sample(coat.base, p, fp)
	if p.X <= skinLipStart || p.X >= skinSkullTip {
		return base
	}
	section := skinHeadCoat{jaw: coat.jaw}.section(p.X)
	rise := (section[skinKeyCentre] - p.Y) / section[skinKeyDown]
	if coat.jaw {
		rise = (p.Y - section[skinKeyCentre]) / section[skinKeyUp]
	}
	lat := math.Abs(p.Z) / section[skinKeyHalf]
	span := maths.Smooth(skinLipStart, 4.16, p.X)
	// Carry flank pigment down to the gum line on the outer face. Leave
	// the central palate and the throat's ventral countershading intact.
	face := span * maths.Smooth(.45, .80, lat) * maths.Smooth(-.38, .45, rise)
	edge := rise - .76 - .035*math.Sin(47*p.X+8*p.Z)
	line := (1 - maths.Smooth(.035, .15, math.Abs(edge))) * (1 - maths.Smooth(.004, .016, fp))
	tint := skinFlankColour.Scale(.76 - .36*line)
	return base.Scale(1 - .85*face).Add(tint.Scale(.85 * face))
}
