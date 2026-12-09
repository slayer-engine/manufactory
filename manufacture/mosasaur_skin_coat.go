package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/thing"
)

// The colour of the mosasaur skin. No fossil gives a whole-body colour:
// Lindgren et al. (2010), a Platecarpus, report darkly pigmented stains
// and oblique stripes on the premaxilla, a neck vertebra and along the
// gum line, nothing more. The countershading below, dark back, paler
// flank, light belly, is an authored hypothesis common to marine
// vertebrates, and is a plain tone, not a pattern.
var (
	// skinDorsalColour is the back.
	skinDorsalColour = maths.RGB(.10, .12, .10)
	// skinFlankColour is the flank.
	skinFlankColour = maths.RGB(.29, .30, .26)
	// skinBellyColour is the belly.
	skinBellyColour = maths.RGB(.74, .70, .60)
	// skinLiningColour is the inside of the mouth.
	skinLiningColour = maths.RGB(.22, .082, .075)
)

// The two ends of the countershading, as shares of a section's height
// above or below its centre.
const (
	// skinDarkFrom and skinDarkTo are where the back's dark tone is
	// reached.
	skinDarkFrom, skinDarkTo = .05, .55
	// skinPaleFrom and skinPaleTo are where the belly's pale tone is
	// reached.
	skinPaleFrom, skinPaleTo = -.15, -.65
)

// skinShade is the countershaded tone at a share of a section's height,
// one at the top of the back and minus one at the belly.
func skinShade(share float64) maths.Light {
	dark := skinStep(skinDarkFrom, skinDarkTo, share)
	pale := skinStep(skinPaleFrom, skinPaleTo, share)
	flank := skinFlankColour.Scale(1 - dark).Add(skinDorsalColour.Scale(dark))
	return flank.Scale(1 - pale).Add(skinBellyColour.Scale(pale))
}

// skinBodyCoat is the countershading of the body, read in rest
// coordinates, so it follows the pose.
type skinBodyCoat struct{}

// At is the tone at a rest point of the body.
func (skinBodyCoat) At(point maths.Vec) maths.Light {
	section := skinBlend(skinBodyKeys, point.X)
	rise := point.Y - section[skinKeyCentre]
	reach := section[skinKeyUp]
	if rise < 0 {
		reach = section[skinKeyDown]
	}
	return skinShade(rise / reach)
}

// skinHeadCoat is the countershading of the skull or the mandible, with
// the mouth's lining on the underside of the skull and the top of the
// mandible.
type skinHeadCoat struct{ jaw bool }

// The lining's reach: how far down the skull or up the jaw, and how far
// across, the lining colour runs.
const (
	// skinLiningDepth is the share of a section's height beyond which
	// the lining shows.
	skinLiningDepth = .7
	// skinLiningWidth is the share of a section's half-width within
	// which it shows.
	skinLiningWidth = .85
	// skinNeckCoatFade is the authored distance ahead of the neck's
	// end over which the skull takes on its own countershading.
	skinNeckCoatFade = .18
	// skinExteriorGloss is the shared finish across the skull and trunk.
	skinExteriorGloss = .13
)

// At is the tone at a rest point of the head.
func (coat skinHeadCoat) At(point maths.Vec) maths.Light {
	section := coat.section(point.X)
	rise := point.Y - section[skinKeyCentre]
	if coat.lines(point, section) {
		return skinOralTint(point, math.Abs(point.Z)/section[skinKeyHalf])
	}
	reach := section[skinKeyUp]
	if rise < 0 {
		reach = section[skinKeyDown]
	}
	shade := skinShade(rise / reach)
	if !coat.jaw && point.X < skinBodyFront+skinNeckCoatFade {
		head := skinStep(skinBodyFront, skinBodyFront+skinNeckCoatFade, point.X)
		neck := (skinBodyCoat{}).At(point)
		return neck.Scale(1 - head).Add(shade.Scale(head))
	}
	return shade
}

// section returns the interpolated skull or jaw cross-section at x.
func (coat skinHeadCoat) section(x float64) [skinFields]float64 {
	if coat.jaw {
		return skinBlend(skinJawKeys, x)
	}
	return skinBlend(skinSkullKeys, x)
}

// lines reports whether point falls inside the oral lining region of section.
func (coat skinHeadCoat) lines(point maths.Vec, section [skinFields]float64) bool {
	if math.Abs(point.Z) >= skinLiningWidth*section[skinKeyHalf] {
		return false
	}
	rise := point.Y - section[skinKeyCentre]
	if coat.jaw {
		return rise > skinLiningDepth*section[skinKeyUp]
	}
	return rise < -skinLiningDepth*section[skinKeyDown]
}

// oralAt reports whether point lies inside the skull or jaw mouth lining.
func (coat skinHeadCoat) oralAt(point maths.Vec) bool {
	return coat.lines(point, coat.section(point.X))
}

// The materials.
var (
	skinBodyMaterial = &thing.Material{Name: "mosasaur skin, countershaded",
		Texture: skinBodyCoat{}, Colour: skinFlankColour, Gloss: skinExteriorGloss, Satin: .5}
	skinSkullMaterial = &thing.Material{Name: "mosasaur skull skin",
		Texture: skinHeadCoat{}, Colour: skinFlankColour, Gloss: skinExteriorGloss,
		Satin: .5}
	skinJawMaterial = &thing.Material{Name: "mosasaur jaw skin",
		Texture: skinHeadCoat{jaw: true}, Colour: skinFlankColour,
		Gloss: .15, Satin: .5}
	skinPaddleMaterial = &thing.Material{Name: "mosasaur paddle skin",
		Colour: maths.RGB(.24, .25, .22), Gloss: .13, Satin: .5}
	skinFlukeMaterial = &thing.Material{Name: "mosasaur fluke skin",
		Colour: maths.RGB(.20, .21, .19), Gloss: .13, Satin: .5}
	skinToothMaterial = &thing.Material{Name: "mosasaur tooth enamel",
		Texture: skinEnamel{}, Colour: skinEnamelIvory, Gloss: .28, Satin: .4}
	skinLowerToothMaterial = &thing.Material{Name: "mosasaur lower tooth enamel",
		Texture: skinEnamel{jaw: true}, Colour: skinEnamelIvory, Gloss: .28, Satin: .4}
	skinTongueMaterial = &thing.Material{Name: "mosasaur tongue",
		Texture: skinTongueCoat{}, Colour: skinLiningColour, Gloss: .25, Satin: .4}
	skinPitMaterial = &thing.Material{Name: "mosasaur nostril pit",
		Colour: maths.RGB(.03, .028, .026), Gloss: .05, Satin: .5}
	skinEyeMaterial = &thing.Material{Name: "mosasaur cornea",
		Texture: skinIris{}, Colour: maths.RGB(.13, .086, .039), Gloss: .36, Satin: .21}
)

// skinIris gives the eye a dark outer ring and a broad vertical oval
// pupil. The colouring is an authored soft-tissue choice.
type skinIris struct{}

// At returns the iris, rim or pupil colour on the cornea at point.
func (skinIris) At(point maths.Vec) maths.Light {
	outside := maths.RGB(.023, .018, .013)
	point = point.Unit()
	if point.Z >= 0 {
		return outside
	}
	radius := math.Hypot(point.X, point.Y)
	angle := math.Atan2(point.Y, point.X)
	striae := 1 + .09*math.Sin(23*angle+3*radius)*math.Sin(13*angle)
	iris := maths.RGB(.165, .103, .046).Scale(striae)
	rim := skinStep(.61, .81, radius)
	iris = iris.Scale(1 - rim).Add(outside.Scale(rim))
	pupil := math.Hypot(point.X/.29, point.Y/.41)
	colour := skinStep(.91, 1.04, pupil)
	return iris.Scale(colour).Add(maths.RGB(.006, .005, .004).Scale(1 - colour))
}
