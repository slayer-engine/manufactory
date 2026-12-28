package barber

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// Colourway is tones in places, as colours.yaml has it.
type Colourway struct {
	Says string `yaml:"says"`
	// Lengths is the hair at large, and Natural what grows out of the head.
	Lengths string `yaml:"lengths"`
	Natural string `yaml:"natural"`
	// Roots is how much of the natural colour shows, in millimetres.
	Roots float64 `yaml:"roots"`
	// Ends begin at the share From of a hair, give or take half of Over.
	Ends    string   `yaml:"ends"`
	From    float64  `yaml:"from"`
	Over    float64  `yaml:"over"`
	Panels  []Panel  `yaml:"panels"`
	Streaks []Streak `yaml:"streaks"`
}

// Panel is a whole part of the head in a colour, or a share of its hairs. A
// share of nought is all of them.
type Panel struct {
	Where  string  `yaml:"where"`
	Colour string  `yaml:"colour"`
	Share  float64 `yaml:"share"`
}

// Streak is a colour in some locks here and there, each so many millimetres
// wide. A streak of no width is hair by hair.
type Streak struct {
	Colour string  `yaml:"colour"`
	Share  float64 `yaml:"share"`
	Wide   float64 `yaml:"wide"`
}

// hexLong is how long "#rrggbb" is.
const hexLong = 7

// light is the light a hair of an "#rrggbb" gives back.
func light(hex string) (maths.Light, error) {
	var red, green, blue uint8
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &red, &green, &blue); err != nil ||
		len(hex) != hexLong {
		return maths.Light{}, fmt.Errorf("%q is not a colour like %q", hex, "#5e3a28")
	}
	return maths.RGB(linear(red), linear(green), linear(blue)), nil
}

// linear takes one channel of a screen's colour to light, by the standard's
// curve.
func linear(channel uint8) float64 {
	const toe, slope, offset, power = .04045, 12.92, .055, 2.4
	value := float64(channel) / math.MaxUint8
	if value <= toe {
		return value / slope
	}
	return math.Pow((value+offset)/(1+offset), power)
}

// checkHex refuses a tone that is no colour.
func checkHex(hex string) error {
	_, err := light(hex)
	return err
}

// light is the light of a tone by its name, or of an "#rrggbb" itself.
func (known *book) light(colour string) (maths.Light, error) {
	if hex, named := known.tones[colour]; named {
		return light(hex)
	}
	return light(colour)
}

// colourway is a colourway by name, or one colour all over.
func (known *book) colourway(colour string) (Colourway, error) {
	if way, named := known.ways[colour]; named {
		return way, nil
	}
	if _, err := known.light(colour); err != nil {
		return Colourway{}, fmt.Errorf("no colourway or tone is %q, and %w",
			colour, err)
	}
	return Colourway{Says: "one colour", Lengths: colour, Natural: colour}, nil
}

// wheres are the places a panel may be.
var wheres = []string{"top", "crown", "side", "lock", "back", "nape", "fringe",
	"left", "right", "front", "under"}

// checkWay refuses a colourway with a colour or a place nobody knows.
func (known *book) checkWay(way Colourway) error {
	if way.Says == "" {
		return fmt.Errorf("it does not say what it looks like")
	}
	for _, colour := range way.colours() {
		if _, err := known.light(colour); err != nil {
			return err
		}
	}
	limits := []limit{{"roots", way.Roots, 0, 300}, {"from", way.From, 0, 1},
		{"over", way.Over, 0, 1}}
	for _, panel := range way.Panels {
		if !slices.Contains(wheres, panel.Where) {
			return fmt.Errorf("no part of a head is %q", panel.Where)
		}
		limits = append(limits, limit{"panel's share", panel.Share, 0, 1})
	}
	for _, streak := range way.Streaks {
		limits = append(limits, limit{"streak's share", streak.Share, 0, 1},
			limit{"streak's wide", streak.Wide, 0, 80})
	}
	return within(limits)
}

// colours are the colourway's own, each once: the lengths first.
func (way Colourway) colours() []string {
	all := []string{way.Lengths, way.Natural}
	if way.Ends != "" {
		all = append(all, way.Ends)
	}
	for _, panel := range way.Panels {
		all = append(all, panel.Colour)
	}
	for _, streak := range way.Streaks {
		all = append(all, streak.Colour)
	}
	var made []string
	for _, colour := range all {
		if !slices.Contains(made, colour) {
			made = append(made, colour)
		}
	}
	return made
}

// Brows is the colour of the brows that go with a head of hair: what grows out
// of it, and a little darker.
func (wear Wear) Brows() (maths.Light, error) {
	const darker = .8
	made, err := wear.style()
	if err != nil {
		return maths.Light{}, err
	}
	plain, err := made.known.light(made.way.Natural)
	return shaded(plain, darker), err
}

// shaded is a colour so many times as light, and never as light as white.
func shaded(plain maths.Light, times float64) maths.Light {
	const lightest = .95
	part := func(channel float64) float64 { return min(lightest, channel*times) }
	return maths.RGB(part(plain.R), part(plain.G), part(plain.B))
}
