package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideLivingEyes is the guide to eyes that are to be seen close.
const GuideLivingEyes = "living-eyes"

// livingEyesGuide is what a person's eyes take. Every number was found by
// drawing one face close and looking, 2026-12-23.
func livingEyesGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideLivingEyes,
			Summary: "Eyes for a face seen close: eyes: in manufacture/people.yaml, or " +
				"primates.LivingEyes in Go. They have a clear cornea over a sunken iris, so " +
				"light them from one side and up: one small lamp gives one spark in each eye, " +
				"and a face with no lamp has dead eyes. Give the person looks-at, a point in " +
				"metres; the lids go with the gaze. An eye turns 23 degrees aside and 16 up, " +
				"so to look higher turn neck and head in stands first, and leave the eyes the " +
				"last few degrees. Nobody's white is white: leave yellow and red above nought. " +
				"From across a room the plain globes do, and cost far less.",
			Params: []sassess.ParamSpec{
				number("pupil", "of the iris", .12, .75, .36, "small by day, .25; large in the dark, .5"),
				number("lid", "m", .0008, .0026, .0016, "how thick the lid's edge is; thin lids look cut out of paper"),
				number("droop", "share", 0, 1, .2, "how far the upper lid has come down; nought is a stare"),
				number("wet", "share", 0, 1, .8, "the water along the lids; nought is a doll"),
				number("yellow", "share", 0, 1, .3, "how far the white has gone to ivory"),
				number("red", "share", 0, 1, .3, "blood in the white, most at the corners"),
				number("arcus", "share", 0, 1, 0, "the pale ring inside the iris; it comes after fifty"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "young", Summary: "clear, and wide open", Values: sassess.SpecValues{
					"pupil": .36, "lid": .0016, "droop": .05, "wet": .8, "yellow": .08, "red": .12, "arcus": 0.0}},
				{Name: "tired", Summary: "up all night", Values: sassess.SpecValues{
					"pupil": .40, "lid": .0018, "droop": .45, "wet": .7, "yellow": .25, "red": .75, "arcus": 0.0}},
				{Name: "weathered", Summary: "sixty years of wind and salt", Values: sassess.SpecValues{
					"pupil": .33, "lid": .0018, "droop": .55, "wet": .9, "yellow": .6, "red": .6, "arcus": .35}},
			}},
		Usual: []Usual{
			{"droop", .03, .8, .2, "none is a stare, and more than .8 is asleep"},
			{"wet", .4, 1, .8, "a dry eye has no spark along the lid and reads as glass"},
			{"yellow", .04, .8, .3, "a white with nothing in it glows out of the face"},
			{"red", .06, .9, .3, "with none there are no veins, and close to it is china"},
		},
	}
}
