package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideBeard is the guide to a full beard.
const GuideBeard = "beard"

// beardGuide is what a beard takes. Its lengths and shares were picked by
// eye on the captain, 2026-12-22.
func beardGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideBeard,
			Summary: "A full beard on a posed adult: primates.Beard in Go, or the kind " +
				"adult-human-male-grizzled. Its two materials should be plain surface colours: a pale " +
				"clear fibre draws nearly black, and the Metal tracer refuses it.",
			Params: []sassess.ParamSpec{
				number("length", "m", .004, .16, .085, "the longest strand, at the chin; cheeks grow a third of it"),
				number("density", "per m2", 1, 3_000_000, 900_000, "roots; fewer than 400,000 and the skin shows through"),
				number("radius", "m", .000015, .00015, .000062, "a real whisker's; thicker looks like straw"),
				number("grey", "share", 0, 1, .42, "white strands on the cheeks; the chin and moustache always have more"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "old-captain", Summary: "long, and greying from the chin", Values: sassess.SpecValues{
					"length": .085, "density": 900_000.0, "radius": .000062, "grey": .42}},
				{Name: "young-mate", Summary: "short and all one colour", Values: sassess.SpecValues{
					"length": .02, "density": 900_000.0, "radius": .000062, "grey": 0.0}},
			}},
		Usual: []Usual{
			{"length", .01, .12, .085, "under a centimetre is stubble, and past twelve it needs to rest on the chest"},
			{"density", 400_000, 1_500_000, 900_000, "fewer shows skin, and more costs triangles nobody sees"},
			{"radius", .00004, .00008, .000062, "whiskers are thicker than scalp hair, but not by much"},
			{"grey", 0, 1, .42, "grey is a share"},
		},
	}
}
