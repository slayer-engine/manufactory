package assess

import (
	_ "embed"

	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideCloth is the guide to towels, jerseys and empty suits.
const GuideCloth = "cloth"

//go:embed cloth_guide.md
var clothText string

// clothGuide is the guide to cloth that hangs with nobody in it. Its ranges
// are picked by eye.
func clothGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideCloth,
			Summary: clothText,
			Params: []sassess.ParamSpec{
				number("deep", "share", 0, .7, .5,
					"how far an empty sleeve falls in between its folds"),
				number("crumple", "share", 0, .2, .14,
					"how far it is creased across"),
				number("folds", "count", 1, 24, 7,
					"how many folds go round it: more for more cloth"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "empty-sleeve", Summary: "canvas with no arm in it",
					Values: sassess.SpecValues{"deep": .55, "folds": 6.0,
						"crumple": .15}},
				{Name: "empty-body", Summary: "a suit's body on a former",
					Values: sassess.SpecValues{"deep": .42, "folds": 9.0,
						"crumple": .12}},
			}},
		Usual: []Usual{
			{"deep", .35, .62, .5, "less is cardboard, more is string"},
			{"crumple", .08, .17, .14, "with none it looks pressed"},
		},
	}
}
