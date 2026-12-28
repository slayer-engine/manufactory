package assess

import (
	_ "embed"

	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideRoom is the guide to rooms: their walls, their light, and the way a
// person has through them.
const GuideRoom = "room"

//go:embed room_guide.md
var roomText string

// roomGuide is what the shapes that only rooms have take, and what is usual.
func roomGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideRoom,
			Summary: roomText,
			Params: []sassess.ParamSpec{
				number("under.radius", "m", .5, 40, 5.295,
					"the hull's radius inside its plate, for a bulkhead"),
				number("panes.sill", "degrees", 0, 80, 35,
					"where a hull's glass begins, above level"),
				number("panes.crown", "degrees", 5, 90, 66,
					"where plate begins again over it, above level"),
				number("lining.inset", "m", 0, 1, .10,
					"how far in from its sail's skin a lining is"),
				number("spiral.step-deg", "degrees", 8, 45, 22.5,
					"how much further round each tread of a spiral stair is"),
				number("spiral.riser", "m", .1, .3, .20,
					"a spiral's rise over its risers: how high one steps"),
				number("guard.gap", "m", 0, .3, .040,
					"between a guard's pickets, where small dogs live"),
				number("radius", "m", 0, 40, 5.157,
					"a gas tube's bend; nought is straight"),
				number("across", "m", 0, 100, .16,
					"a lamp's width; nought throws shadows with hard edges"),
				number("quilt.loose", "share", 0, .3, .08,
					"how much too much cloth there is; more stands in rolls"),
				number("quilt.heft", "share", 0, 1, .8,
					"how heavy the cloth is for its stiffness"),
				number("walkway", "m", .5, 3, .9,
					"the narrowest place between furniture on the way through"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "shaded-lamp", Summary: "a flame inside a shade",
					Values: sassess.SpecValues{"across": .16}},
				{Name: "slept-in", Summary: "a bed somebody got out of",
					Values: sassess.SpecValues{"quilt.loose": .08,
						"quilt.heft": .8}},
			}},
		Usual: []Usual{
			{"walkway", .6, 2, .9,
				"under .6 a person turns sideways (picked)"},
			{"spiral.riser", .17, .22, .20,
				"over .22 one pulls oneself up by the rail (picked)"},
			{"guard.gap", 0, .045, .040,
				"a small dog's skull is 6 cm wide"},
			{"quilt.loose", 0, .12, .08,
				"over .12 a quilt looks blown up (picked)"},
			{"across", .05, .4, .16,
				"a table lamp's flame and glass; a ceiling's is wider (picked)"},
		},
	}
}
