package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideFreckles is the guide to freckled skin.
const GuideFreckles = "freckles"

// frecklesGuide is what freckles take. The numbers were found by plotting the
// skin of several faces near and far, 2026-12-24.
func frecklesGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideFreckles,
			Summary: "Freckles on any adult, at any age: freckles: in " +
				"manufacture/people.yaml, or primates.Freckling in Go. Whole, it is " +
				"`freckles: {seed: 4, many: 0.5, dark: 0.6, spread: 0.5}`. many and dark " +
				"both start at nought, so say both or nothing shows. They are brown in the " +
				"skin and not on it: on any tone each is the skin's own colour, deeper and " +
				"warmer. They stand in clusters over the nose and the tops of the cheeks, " +
				"never alike on the two sides, and never on lids, lips or ears. seed only " +
				"moves the clusters: try three before you change a number. Age spots are " +
				"another thing, and come of weather's sun.",
			Params: []sassess.ParamSpec{
				number("many", "share", 0, 1, .5, "how thickly they stand on the nose and upper cheeks; "+
					"a quarter is a dusting, one leaves little bare skin between"),
				number("dark", "share", 0, 1, .6, "how dark the darkest are; most are much fainter"),
				number("spread", "share", 0, 1, .5, "how far out they go: none is the nose and upper "+
					"cheeks alone, one the whole face, the outer forearms and the shoulders"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "dusting", Summary: "seen only near by", Values: sassess.SpecValues{
					"many": .30, "dark": .45, "spread": .25}},
				{Name: "summer", Summary: "what the sun brings out by August", Values: sassess.SpecValues{
					"many": .55, "dark": .60, "spread": .50}},
				{Name: "redhead", Summary: "all over, and all year", Values: sassess.SpecValues{
					"many": .90, "dark": .70, "spread": .90}},
			}},
		Usual: []Usual{
			{"many", .15, .95, .5, "fewer than that are moles, and want places of their own"},
			{"dark", .30, .85, .6, "past it they are ink, and under .3 they go out in soft light"},
			{"spread", 0, 1, .5, "many with no spread is a mask across the nose; give them both"},
		},
	}
}
