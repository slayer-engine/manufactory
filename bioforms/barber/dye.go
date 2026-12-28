package barber

import (
	"fmt"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/thing"
)

// shades are what a colour is times, for hairs of one head are not all alike.
var shades = [...]float64{.82, 1.14}

// dye is a colourway made up into materials: each colour in every shade.
type dye struct {
	way       Colourway
	colours   []string
	materials []*thing.Material
}

// dye makes a style's colours up. They are plain surface colours, for the
// Metal tracer refuses the scattering of a single fibre.
func (made style) dye() (dye, error) {
	const index = 1.54 // hair's
	pot := dye{way: made.way, colours: made.way.colours()}
	for _, colour := range pot.colours {
		plain, err := made.known.light(colour)
		if err != nil {
			return dye{}, err
		}
		for i, shade := range shades {
			pot.materials = append(pot.materials, &thing.Material{
				Name:   fmt.Sprintf("hair, %s, shade %d", colour, i+1),
				Colour: shaded(plain, shade), Index: index,
				Gloss: made.worn.Gloss, Satin: made.worn.Satin})
		}
	}
	return pot, nil
}

// tone is a colour's material for one hair, whose shade is by chance.
func (pot dye) tone(colour string, chance float64) int {
	shade := min(len(shades)-1, int(chance*float64(len(shades))))
	return slices.Index(pot.colours, colour)*len(shades) + shade
}

// tint is the colours of one hair so long, from its root out, so much of it
// having grown since it was coloured.
func (pot dye) tint(one *root, long, grown float64) hair.Tint {
	const least = .01 // a share of a hair no end begins before
	lengths, ends := pot.worn(one)
	chance := one.draw(drawShade)
	made := hair.Tint{Length: pot.tone(lengths, chance)}
	if pot.way.Natural != pot.way.Lengths {
		shown := (pot.way.Roots*mm + grown) * mix(.7, 1.3, one.draw(drawRoots))
		made.Root = pot.tone(pot.way.Natural, chance)
		made.Grown = min(1, shown/long)
	}
	if ends != "" {
		at := pot.way.From + pot.way.Over*(one.draw(drawEnds)-.5)
		made.End, made.Dipped = pot.tone(ends, chance), max(least, min(1, at))
	}
	return made
}

// worn is the colour of a hair's length and of its end, by the panels and the
// streaks it is in.
func (pot dye) worn(one *root) (lengths, ends string) {
	lengths, ends = pot.way.Lengths, pot.way.Ends
	for i, panel := range pot.way.Panels {
		whole := panel.Share == 0
		if one.spot.in(panel.Where) &&
			(whole || one.draw(drawPanel+uint64(i)) < panel.Share) {
			lengths, ends = panel.Colour, ""
		}
	}
	for i, streak := range pot.way.Streaks {
		if one.streaked(drawStreak+uint64(i), streak) {
			lengths = streak.Colour
		}
	}
	return lengths, ends
}

// streaked says whether a hair is in one of a streak's locks.
func (one *root) streaked(number uint64, streak Streak) bool {
	if streak.Wide == 0 {
		return one.draw(number) < streak.Share
	}
	cells := hair.Clumps{Seed: noise.Mix(one.seed + number), Spacing: streak.Wide * mm}
	return drawAt(one.seed+number, cells.Target(one.site.Point)) < streak.Share
}
