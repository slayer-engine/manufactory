package assess

import (
	"fmt"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/speech"
	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideSpeech is the guide to giving a creature a mouth that talks.
const GuideSpeech = "speech"

// SpeechExample is about the least that a creature can say of its mouth, whole.
const SpeechExample = "jaw: {control: gape, talks: 0.34, most: 0.89}\n" +
	"tongue: {reach: tongue-reach, lift: tongue-lift, share: 0.5}"

// speechGuide is what a creature's table of speech takes.
func speechGuide() Guide {
	all, err := speech.Shapes()
	if err != nil {
		panic(err) // the book is part of the library
	}
	var shapes []string
	for _, shape := range all {
		word := shape.Name
		if len(shape.Sounds) > 0 {
			word += " (" + strings.Join(shape.Sounds, " ") + ")"
		}
		shapes = append(shapes, word+": "+shape.Says)
	}
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideSpeech,
			Summary: "A mouth that follows a voice. The voice is a real person's recording, and " +
				"no sound is made here: bring its words with their sounds timed, as `slayer " +
				"stem-performance` writes them, to speech.ReadLine. What is yours to write is the " +
				"creature's table, a small yaml file, for speech.ReadTable; then speech.Speak(table, " +
				"line) gives a take, take.At(seconds) every control at a moment, and take.Breath and " +
				"take.Stress what a chest and a head go by. The least a table needs is a jaw; a " +
				"tongue is worth having:\n" + SpeechExample + "\nLips are shapes:, one row for each " +
				"of these, and each names only the controls it cares for, those that must stay shut " +
				"at 0. " + strings.Join(shapes, "; ") + ". Brows and lids are lives:. " +
				fmt.Sprintf("Check it with the suite %q: ", SpeechFamily) +
				"an M must shut the lips, an F lay the lower one on the teeth, and an OO be round.",
			Params: []sassess.ParamSpec{
				number("talks", "of the jaw's own measure", .05, 1, .3, "how far the jaw drops for "+
					"the widest vowel of quiet talk; a shout goes to twice that by itself"),
				number("most", "of the jaw's own measure", .1, 2, .75, "how far it goes at all"),
				number("share", "share", 0, 1, .5, "how much of a sound's reach and lift the tongue does; "+
					"a long tongue wants less"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "human", Summary: "bioforms/visage/speech.yaml", Values: sassess.SpecValues{
					"talks": .30, "most": .75, "share": .90}},
				{Name: "mosasaur", Summary: "a jaw and a tongue, and no lips to speak of",
					Values: sassess.SpecValues{"talks": .34, "most": .89, "share": .50}},
			}},
		Usual: []Usual{
			{"talks", .15, .5, .3, "less is a mumble and more is chewing; mouths move less than one thinks"},
		},
	}
}
