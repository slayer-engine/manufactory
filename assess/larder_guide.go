package assess

import (
	_ "embed"

	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideLarder is the guide to food, its vessels and labels, cradles and rope.
const GuideLarder = "larder"

//go:embed larder_guide.md
var larderText string

// larderGuide is the guide to what a larder and a cellar are stocked with.
// Its ranges are picked by eye, and rope's by what is recalled of real rope.
func larderGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideLarder,
			Summary: larderText,
			Params: []sassess.ParamSpec{
				number("milk", "share", 0, 1, .4,
					"how cloudy a jam is: with none it is black between the fruit"),
				number("stained", "share", 0, 1, .58,
					"how much of a leaf the paste is on; its rib stays pale"),
				number("full", "share", 0, .97, .86,
					"how far up a vessel is filled; let some be half gone"),
				number("turn-deg", "deg", 0, 180, 16,
					"how far a stowed row's jars are turned, either way"),
				number("lay", "thicknesses", 2, 6, 3.2,
					"how far along a rope one strand takes to go round it"),
				number("loose", "share", 0, 1, .35,
					"how far a coil's turns stray from each other"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "marmalade", Summary: "it glows between its peel",
					Values: sassess.SpecValues{"milk": .42, "full": .86}},
				{Name: "kimchi", Summary: "red on the leaf and not on the rib",
					Values: sassess.SpecValues{"milk": .62, "stained": .58,
						"full": .92}},
				{Name: "used-shelf", Summary: "jars somebody eats from",
					Values: sassess.SpecValues{"turn-deg": 18.0}},
				{Name: "coil-on-deck", Summary: "rope put down by hand",
					Values: sassess.SpecValues{"lay": 3.2, "loose": .35}},
			}},
		Usual: []Usual{
			{"milk", .2, .95, .4, "a jam with none is black between its fruit"},
			{"stained", .4, .75, .58, "less is clean cabbage, more is all red"},
			{"lay", 2.6, 4.2, 3.2, "more looks like a stick of candy"},
			{"loose", .1, .7, .35, "nobody puts a rope down perfectly"},
		},
	}
}
