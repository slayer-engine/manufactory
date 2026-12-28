package assess

import (
	_ "embed"

	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideFittings is the guide to lamps, mirrors, pipes and wheels.
const GuideFittings = "fittings"

//go:embed fittings_guide.md
var fittingsText string

// fittingsGuide is the guide to what is fixed to a car's body.
func fittingsGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideFittings, Summary: fittingsText,
		Params: []sassess.ParamSpec{number("longest", "m", .01, 5, .15,
			"a part's longest side; nothing in it is thinner than a 24th of this")},
		Presets: []sassess.SpecPreset{
			{Name: "lamp", Summary: "rings and discs in a hole", Values: sassess.SpecValues{"longest": .15}},
			{Name: "mirror", Summary: "a shell on a stalk", Values: sassess.SpecValues{"longest": .2}}}}}
}
