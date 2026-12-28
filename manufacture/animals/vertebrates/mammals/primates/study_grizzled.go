package primates

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// grizzledBeardLength is the longest strand of the grizzled study's beard,
// in metres.
const grizzledBeardLength = .085

// greyHair is a hair that has lost some or all of its pigment. White hair
// is bright because light passes from strand to strand many times; a
// surface colour gives that sum directly, where a clear fibre would need
// every one of those passes traced.
func greyHair(name string, colour maths.Light) *thing.Material {
	return &thing.Material{Name: name, Colour: colour, Gloss: .10, Index: 1.54, Satin: .52}
}

// grizzle ages the hair a study already has, and gives it a beard.
func (style *HumanHair) grizzle(seed uint64) {
	iron := greyHair("iron grey hair", maths.RGB(.155, .142, .130))
	white := greyHair("white hair", maths.RGB(.66, .64, .60))
	if style.Scalp != nil {
		style.Scalp.Material = iron
		style.Scalp.Line = Hairline{FrontRise: .012, TempleRecession: .018, Peak: .003, Asymmetry: .002}
	}
	if style.Eyebrows != nil {
		style.Eyebrows.Material = iron
		style.Eyebrows.Length, style.Eyebrows.Density = .0145, 2_600_000
		style.Eyebrows.Left.Fullness, style.Eyebrows.Right.Fullness = 1.6, 1.5
	}
	style.Beard = &Beard{
		Seed: noise.Mix(seed ^ 0x6265617264), Length: grizzledBeardLength,
		Grey: .42, Dark: iron, White: white,
	}
}
