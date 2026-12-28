package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideGrooming is the guide to how a person wears hair and beard.
const GuideGrooming = "hair-and-beard"

// groomingGuide is what a beard and brows take. Every number was found by
// drawing one face close and looking, 2026-12-23.
func groomingGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideGrooming,
			Summary: "Hair on a person: hair: in manufacture/people.yaml, or primates.Grooming " +
				"in Go. A beard of one length, one colour and one edge reads as a wall. Break " +
				"all three: patchy breaks the colour, thin the edge, and wind the length and " +
				"the way it lies. part shows the lips, and a face with no mouth has no " +
				"expression. Wind is one way for the whole person: turn them, and turn the " +
				"coat and the smoke with them.",
			Params: []sassess.ParamSpec{
				number("beard", "m", 0, .14, .05, "the longest strand, at the chin; nought leaves what they had"),
				number("white", "share", 0, 1, .3, "white hairs in the beard; the chin always has more"),
				number("patchy", "share", 0, 1, .6, "how unevenly the white came in"),
				number("thin", "share", 0, 1, .7, "how far the edge thins to stubble; none is a costume beard"),
				number("part", "share", 0, 1, .6, "how far the moustache is combed off the lips"),
				number("wind", "share", 0, 1, .2, "how far it is blown to one side, with loose hairs"),
				number("brows", "share", 0, 1, .3, "long wiry white hairs in the eyebrows; they come after fifty"),
				number("recede", "share", 0, 1, .2, "how far the hairline has gone back"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "a-week", Summary: "has not shaved for a week", Values: sassess.SpecValues{
					"beard": .008, "white": .10, "patchy": .5, "thin": 1.0, "part": .3, "wind": .1,
					"brows": .0, "recede": .1}},
				{Name: "trimmed", Summary: "goes to a barber", Values: sassess.SpecValues{
					"beard": .025, "white": .35, "patchy": .5, "thin": .5, "part": .5, "wind": .05,
					"brows": .2, "recede": .3}},
				{Name: "at-sea", Summary: "months from a barber, on deck", Values: sassess.SpecValues{
					"beard": .062, "white": .45, "patchy": .9, "thin": .9, "part": .8, "wind": .55,
					"brows": .8, "recede": .3}},
			}},
		Usual: []Usual{
			{"thin", .4, 1, .7, "a beard with a hard edge is glued on"},
			{"patchy", .2, 1, .6, "white spread evenly reads as dust"},
			{"part", .3, 1, .6, "lips behind hair cannot be read"},
		},
	}
}
