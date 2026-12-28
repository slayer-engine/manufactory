package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideRound is the guide to how round a vehicle's parts are cut.
const GuideRound = "round"

// roundGuide is what a part says about its flats and its edges.
func roundGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideRound,
		Summary: "A body, foil, tub or duct-loft curves through its " +
			"sections, so write only the sections that fix the shape; more " +
			"are not needed to make it round. Say faceted: true on a part " +
			"whose flats are wanted: it is built with straight lines between " +
			"sections and not asked about. Say crease: [3, 5] to keep a real " +
			"edge (a chine, a step, a crank) at those sections, counted from " +
			"nought. A turn of 45 degrees, or a lone sharp one, is kept " +
			"unasked.",
		Params: []sassess.ParamSpec{
			{Name: "faceted", Label: "faceted", Kind: sassess.ParamBool,
				Default: false, Guidance: "true only when the flats are meant"},
			number("count", "sides", 0, 256, 0, "a body's sides round, a "+
				"multiple of four; 0 takes enough to be round"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "round", Summary: "say nothing: curved and fine enough",
				Values: sassess.SpecValues{"faceted": false}},
			{Name: "flats", Summary: "a slab-sided thing, its edges meant",
				Values: sassess.SpecValues{"faceted": true}},
		}}}
}
