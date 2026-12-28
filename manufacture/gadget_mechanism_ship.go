package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
)

// What a ship's engine room is made of, for an assembly's solids: the metals
// of a yacht's cabins, the iron of her frames, and the ore she runs on.

const mechanismOre = "ore"

// oreProud is how far a lump of ore may stand out past its own half size:
// its roughness and its pits together, from ore.reach.
const oreProud = 1.14

const (
	mechanismPolishedBrass slot = mechanismBareTitanium + 1 + iota
	mechanismOldBrass
	mechanismOldCopper
	mechanismShipIron
	mechanismLiveOre
	mechanismCutBrass
	mechanismCutCopper
	mechanismCutSteel
)

// dressShip puts a ship's finishes among an assembly's.
func dressShip(finishes looks) {
	yacht := looks{}
	joineryFinishes(yacht)
	finishes[mechanismPolishedBrass] = yacht[showcasePolishedBrass]
	finishes[mechanismOldBrass] = yacht[showcaseAgedBrass]
	finishes[mechanismOldCopper] = yacht[showcaseCopper]
	// picked by eye: old black paint on plate, browned where it has worn
	finishes[mechanismShipIron] = &thing.Material{Name: "ship's iron",
		Colour: maths.RGB(.050, .048, .046),
		Texture: texture.DimensionStone{Pale: maths.RGB(.062, .060, .056),
			Dark: maths.RGB(.040, .030, .024), Grain: .09, Seed: 81},
		Gloss: .55, Index: 1.5, Satin: .42}
	// a gear as the cutter leaves it: a third of the metal's mirror, spread
	// wide, over its own colour. Polished, a train of gears shows only its
	// neighbours in each other, and no eye can tell what it is. Picked by eye.
	cut := func(name string, colour maths.Light, metal *thing.Metal) *thing.Material {
		return &thing.Material{Name: name, Colour: colour, Metal: metal,
			Gloss: .30, Satin: .62}
	}
	finishes[mechanismCutBrass] = cut("cut brass", maths.RGB(.44, .29, .10), brassMetal())
	finishes[mechanismCutCopper] = cut("cut copper", maths.RGB(.42, .165, .085), thing.Copper())
	finishes[mechanismCutSteel] = cut("cut steel", maths.RGB(.21, .215, .225), thing.Titanium())
	finishes[mechanismLiveOre] = &thing.Material{Name: "live ore",
		Colour: maths.RGB(.03, .03, .03)}
}

// lump is the ore a solid is.
func (solid mechanismSolid) lump() ore {
	return ore{size: solid.Size, seed: solid.Seed}
}

// validOre is whether a solid is a lump of ore with a size on every side.
func (solid mechanismSolid) validOre() bool {
	return vehicleDims(solid.Size[0], solid.Size[1], solid.Size[2]) &&
		solid.Radius == 0 && solid.Bore == 0 && solid.Length == 0 &&
		solid.Taper == 0 && solid.SweepDeg == 0
}

// mined is a lump's own rock, alight if its finish is live ore.
func (solid mechanismSolid) mined() *thing.Material {
	rock := solid.lump()
	made := &thing.Material{Name: fmt.Sprintf("uranium ore %d %v", solid.Seed, solid.Size),
		Colour: maths.RGB(.03, .03, .03), Gloss: .25, Index: 1.7, Satin: .5,
		Texture: oreSkin{rock: rock}}
	if solid.Finish == "live-ore" {
		made.Shine = oreSkin{rock: rock, fire: true}
	}
	return made
}

// tinted is whether a lamp gives a colour in place of a heat.
func (lamp mechanismLamp) tinted() bool { return lamp.Tint != [3]float64{} }

// validTint is why a lamp's colour cannot be: a heat beside it, a flame's
// strength, or a share of light under nought or over one.
func (lamp mechanismLamp) validTint() error {
	for _, share := range lamp.Tint {
		if !(share >= 0 && share <= 1) {
			return fmt.Errorf("a lamp's tint is red, green and blue, each from 0 to 1")
		}
	}
	if lamp.Kelvin != 0 || lamp.Candela != 0 ||
		!(lamp.Watts > 0 && lamp.Watts <= lampMostWatts) {
		return fmt.Errorf("a tinted lamp takes watts, above 0 and at most %d, "+
			"and neither kelvin nor candela", lampMostWatts)
	}
	return nil
}

// tintedLight is a coloured lamp's light, as strong as a white one of its
// watts.
func (lamp mechanismLamp) tintedLight() (light, error) {
	colour, scale, err := boatLamp{Tint: lamp.Tint[:]}.spectrum()
	if err != nil {
		return light{}, err
	}
	made, err := newLight(colour, measure.Watts(lamp.luminance()*scale), everyway{})
	made.luminance = lamp.luminance()
	return made, err
}

const (
	// bigRound is the radius in metres from which a round thing is cut by
	// its size and not only by the picture's detail.
	bigRound = 1.0
	// roundSlack is how far a flat side may lie inside the true round.
	roundSlack = .0015
)

// rounded is how finely a solid is cut: a wheel of metres across needs more
// sides than a knob does to look as round.
func (solid mechanismSolid) rounded(fine cut) cut {
	radius := solid.Radius
	for _, point := range solid.Profile {
		radius = max(radius, point[0])
	}
	if radius >= bigRound {
		fine.around = max(fine.around, int(math.Ceil(math.Pi/math.Acos(1-roundSlack/radius))))
	}
	return fine
}
