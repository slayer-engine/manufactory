package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideCoat is the guide to a peacoat.
const GuideCoat = CoatFamily

// coatGuide is what a peacoat takes. Its cloth weights and fit are
// recalled from naval issue, not read this session.
func coatGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideCoat,
			Summary: "A heavy double-breasted wool coat and scarf on a posed adult: the kind " +
				"adult-human-male-peacoat, or clothing.Peacoat in Go. It is fitted outside the skin, " +
				"so ask CoatSuite after changing the pose.",
			Params: []sassess.ParamSpec{
				number("clearance", "m", 0, .05, .008, "room between skin and cloth; a jersey goes under a peacoat"),
				number("thickness", "m", .001, .02, .005, "the cloth's own; melton is heavy, and thin cloth reads as a shirt"),
				number("wear", "share", 0, 1, .8, "0 is new navy, 1 is slate at shoulders and cuffs and salt at the hem"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "sea-coat", Summary: "old, faded and salted", Values: sassess.SpecValues{
					"clearance": .008, "thickness": .005, "wear": .8}},
				{Name: "new-issue", Summary: "dark and unmarked", Values: sassess.SpecValues{
					"clearance": .008, "thickness": .005, "wear": .05}},
				{Name: "over-a-jumper", Summary: "roomier, for a thick jumper", Values: sassess.SpecValues{
					"clearance": .014, "thickness": .006, "wear": .5}},
			}},
		Usual: []Usual{
			{"clearance", .004, .02, .008, "less and the skin comes through when he moves, more and it is a tent"},
			{"thickness", .004, .006, .005, "melton is four to six millimetres"},
			{"wear", 0, 1, .8, "wear is a share"},
		},
	}
}
