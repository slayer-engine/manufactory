package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideWeather is the guide to a face that has been lived in.
const GuideWeather = "weathered-face"

// weatherGuide is what a weathered face takes. Every number was found by
// drawing one face close and looking, 2026-12-23.
func weatherGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideWeather,
			Summary: "Skin that has had years: weather: in manufacture/people.yaml, or " +
				"primates.Weathering in Go. It needs eyes: beside it. Light it from low and " +
				"to one side: lines are shape, and a lamp beside the camera wipes them out. " +
				"Colour is in the skin and shine is on it, and they are separate keys: sun " +
				"and veins redden and brown, oil lays a clear film with small hard lights on " +
				"nose, brow, lids and lower lip. Do not raise them all together. A sailor has " +
				"lines, sun and veins; a clerk of the same age has age, and little else.",
			Params: []sassess.ParamSpec{
				number("age", "share", 0, 1, .4, "the larger shape: bags, hooded lids, hollow temples, the fold to the mouth"),
				number("lines", "share", 0, 1, .4, "brow lines, crow's feet and the fine net of squinting"),
				number("sun", "share", 0, 1, .3, "ruddy nose, cheeks and ears, brown spots, a brow kept pale by a cap"),
				number("veins", "share", 0, 1, .2, "broken veins on the nose and cheeks"),
				number("dry", "share", 0, 1, .2, "chalk and flakes on the ridges"),
				number("oil", "share", 0, 1, .4, "a wet film over the skin; none is powder, one is sweat"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "forty", Summary: "indoors, and well", Values: sassess.SpecValues{
					"age": .30, "lines": .35, "sun": .15, "veins": .05, "dry": .10, "oil": .40}},
				{Name: "old-clerk", Summary: "seventy years under a roof", Values: sassess.SpecValues{
					"age": .85, "lines": .55, "sun": .20, "veins": .30, "dry": .45, "oil": .25}},
				{Name: "sailor", Summary: "sixty years of wind and salt", Values: sassess.SpecValues{
					"age": .80, "lines": .90, "sun": .75, "veins": .70, "dry": .50, "oil": .60}},
			}},
		Usual: []Usual{
			{"lines", .05, .95, .4, "a face with none is wax when it is seen close"},
			{"sun", .05, .9, .3, "with none the skin is one colour all over, as paint is"},
			{"oil", .15, .8, .4, "with none there is no small hard light, and the skin reads as clay"},
		},
	}
}
