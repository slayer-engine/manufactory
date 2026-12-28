package assess

import (
	_ "embed"

	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideAnimalWays is the guide to how a small animal gets about in a place
// made for people: its steps, its gaps, its doors and its lift.
const GuideAnimalWays = "animal-ways"

//go:embed animal_ways_guide.md
var animalWaysText string

// RideExample is a book of one dog that goes into a lift, is carried up and
// trots out. A test holds it to the clip of a lift that is made.
//
//go:embed animal_ways_ride.yaml
var RideExample string

// animalWaysGuide is what a way for a small animal is measured by, with the
// sizes of a small dog, measured on two of them, 2026-12-24.
func animalWaysGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideAnimalWays,
			Summary: animalWaysText + "\n" + RideExample,
			Params: []sassess.ParamSpec{
				number("rise", "m", 0, .5, .05, "from one step to the next"),
				number("gap", "m", 0, 1, .045,
					"clear, between bars, or behind a tread with no riser"),
				number("hole", "m", 0, 1, .026,
					"the narrow way across a hole in a floor"),
				number("fence", "m", 0, 2, .6, "how high the close bars go"),
				number("door.wide", "m", 0, 2, .34, "clear"),
				number("door.high", "m", 0, 2, .48, "clear, from the floor"),
				number("still", "s", 0, 60, 4,
					"how long a weight is still before the lift goes"),
				number("eyes", "m", .02, 2, .35, "how high the camera is"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "small-dog", Summary: "29 cm at the withers: breast " +
					"0.14, skull 0.060, paw 0.029, stance 0.28",
					Values: sassess.SpecValues{"rise": .05, "gap": .045,
						"hole": .026, "fence": .6, "door.wide": .34,
						"door.high": .48, "eyes": .35}},
			}},
		Usual: []Usual{
			{"rise", 0, .11, .05,
				"a small dog steps over .11, and its breast is at .14 (measured)"},
			{"gap", 0, .045, .045,
				"a small dog's skull is .060 across (measured)"},
			{"hole", 0, .026, .026,
				"a small dog's paw is .029 across (measured)"},
			{"fence", .45, 1.2, .6,
				"a small dog's ears are at .40 (measured)"},
			{"still", 2, 8, 4, "less and it leaves as one gets in (picked)"},
		},
	}
}
