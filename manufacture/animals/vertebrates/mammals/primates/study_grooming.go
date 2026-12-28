package primates

import (
	"fmt"

	"github.com/slayer-engine/manufactory/bioforms/barber"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Grooming is how a person wears their hair, and what years and weather have
// done to it. Each number but the beard's length is a share from zero to one,
// and an adult who does not ask has the hair of the study they begin as.
type Grooming struct {
	// Beard is the length of the longest strand, in metres, and nought leaves
	// the study's own beard, or none.
	Beard float64
	// White is the share of white hairs in the beard, and Patchy how unevenly
	// they have come in.
	White, Patchy float64
	// Thin is how far the beard thins toward its edge, down to stubble. Part
	// is how far the moustache is combed off the lips.
	Thin, Part float64
	// Wind is how far weather has blown it all to one side.
	Wind float64
	// Brows is how wild the eyebrows have grown: long wiry white ones, that
	// stand out from the rest.
	Brows float64
	// Recede is how far the hairline has gone back.
	Recede float64
	// Far is for somebody seen from far off, or small: hairs so many times as
	// thick and as few, and the white and the dark nearer to each other, as
	// they are to an eye that cannot part them. Nought and one are as they grow.
	Far float64
	// Cut, when set, is a haircut in place of the study's own scalp hair. It
	// needs a head of the person's own.
	Cut *barber.Wear
}

// The lengths a beard may have, in metres.
const beardLeast, beardMost = .006, .14

// Validate checks the numbers without growing anything.
func (groom Grooming) Validate() error {
	if groom.Beard != 0 && !between(groom.Beard, beardLeast, beardMost) {
		return fmt.Errorf("adult human: a beard is %.3f to %.3f m long",
			beardLeast, beardMost)
	}
	for _, share := range [...]float64{groom.White, groom.Patchy, groom.Thin,
		groom.Part, groom.Wind, groom.Brows, groom.Recede} {
		if !between(share, 0, 1) {
			return fmt.Errorf("adult human: white, patchy, thin, part, wind, " +
				"brows and recede lie in [0, 1]")
		}
	}
	if groom.Far != 0 && !between(groom.Far, 1, farMost) {
		return fmt.Errorf("adult human: far is nought, or 1 to %d", farMost)
	}
	if groom.Cut != nil {
		return groom.Cut.Check()
	}
	return nil
}

// farMost is as thick as hairs may be drawn, in their own thicknesses.
const farMost = 6

// blended is the white and the dark of a beard as far off as it is seen.
func (groom Grooming) blended(dark, white maths.Light) (maths.Light, maths.Light) {
	const each = .09 // of the way to each other, a time as thick: picked
	share := each * max(groom.Far-1, 0)
	return dark.Scale(1 - share).Add(white.Scale(share)),
		white.Scale(1 - share).Add(dark.Scale(share))
}

// groomed is a style worn so.
func (groom Grooming) groomed(style *HumanHair, seed uint64) error {
	groom.faceHair(style, seed)
	if groom.Cut == nil {
		return nil
	}
	return groom.barbered(style, seed)
}

// faceHair is a style's hairline, brows and beard worn so.
func (groom Grooming) faceHair(style *HumanHair, seed uint64) {
	dark, pale := groom.blended(maths.RGB(.155, .142, .130), maths.RGB(.66, .64, .60))
	iron, white := greyHair("iron grey hair", dark), greyHair("white hair", pale)
	style.Far = groom.Far
	if style.Scalp != nil {
		// metres a hairline goes back by, over the brow and at the temples
		const over, beside = .010, .012
		style.Scalp.Line.FrontRise += over * groom.Recede
		style.Scalp.Line.TempleRecession += beside * groom.Recede
	}
	if style.Eyebrows != nil && groom.Brows > 0 {
		style.Eyebrows.Radius = .000033
		style.Eyebrows.Wiry, style.Eyebrows.White = groom.Brows, white
	}
	if groom.Beard > 0 && style.Beard == nil {
		style.Beard = &Beard{Seed: noise.Mix(seed ^ 0x6265617264), Dark: iron, White: white}
	}
	if style.Beard == nil {
		return
	}
	if groom.Beard > 0 {
		style.Beard.Length = groom.Beard
	}
	style.Beard.Grey = groom.White
	style.Beard.Radius = .000046 // finer than the plain beard, to be seen close
	style.Beard.Unkempt = Unkempt{Patchy: groom.Patchy, Thin: groom.Thin,
		Part: groom.Part, Wind: groom.Wind}
}
