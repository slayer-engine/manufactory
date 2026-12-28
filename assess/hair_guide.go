package assess

import (
	"fmt"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/barber"
	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideHair is the guide to a haircut, and to how it is worn and coloured.
const GuideHair = "hair"

// HairExample is a person's hair as the book of people has it, whole.
const HairExample = "hair: {cut: wolf, worn: tousled, colour: copper, grown: 2}"

// hairGuide is what a haircut takes. Its words are the barber's own, and this
// guide only reads them out.
func hairGuide() Guide {
	all, err := barber.AllWords()
	if err != nil {
		panic(err) // the books are part of the library
	}
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideHair,
			Summary: "A haircut on a person who has head: and eyes: in " +
				"manufacture/people.yaml, or barber.Wear in Go. Whole, it is `" +
				HairExample + "`. A cut is what the barber did, texture what grows, and " +
				"worn what was done this morning, so any three go together. Change one word " +
				"at a time. " + known(all.Cuts) + " You cannot see it, so measure it: " +
				"barber.Wear.Read gives lengths, ends, cover and outline, and Faults names " +
				"what is wrong. " + faults(),
			Params: []sassess.ParamSpec{
				words("cut", "wolf", all.Cuts, "what the barber did; the one word that must be there"),
				words("worn", "tousled", all.Worn, "what was done to it this morning"),
				words("texture", "wavy", all.Textures, "what grows; sleek and blown-out "+
					"iron it out, so wear it another way to see it; curls spring up to a "+
					"third of the cut's length, so ask for more length and not less"),
				words("parting", "middle", all.Partings, "where it is parted, on the person's own left or right"),
				words("colour", "copper", all.Colours, "a colourway, a tone, or any \"#rrggbb\" in quotes; "+
					"brows take the colour that grows"),
				number("length", "times", .3, 2.5, 1, "times the cut's own length; 1.15 is a cut asked for a little longer"),
				number("grown", "months", 0, 24, 0, "since the cut and the colour; three is due, and shows the roots"),
			},
			Presets: hairPresets()},
		Usual: []Usual{
			{"length", .8, 1.3, 1, "past this it is another cut: take that one"},
			{"grown", 0, 5, 1, "hair is rarely on the day it was cut; none at all looks new"},
		},
	}
}

// words is a parameter that takes one of some words, with what each means.
func words(name, start string, all []barber.Word, guidance string) sassess.ParamSpec {
	made := sassess.ParamSpec{Name: name, Label: name, Kind: sassess.ParamEnum,
		Default: start}
	means := []string{guidance}
	for _, word := range all {
		made.Choices = append(made.Choices, word.Name)
		means = append(means, word.Name+": "+word.Says)
	}
	made.Guidance = strings.Join(means, "; ")
	return made
}

// known is what each cut is known by, in one sentence.
func known(cuts []barber.Word) string {
	var each []string
	for _, cut := range cuts {
		each = append(each, fmt.Sprintf("a %s by %s", cut.Name, cut.Says))
	}
	return "Know " + strings.Join(each, "; ") + "."
}

// faults are the names of what goes wrong with hair, and what to do.
func faults() string {
	var each []string
	for _, fault := range barber.AllFaults() {
		each = append(each, fmt.Sprintf("%s: %s, so %s", fault.Name, fault.Says,
			fault.Mend))
	}
	return "The faults are " + strings.Join(each, "; ") + "."
}

// hairPresets are heads of hair to begin from.
func hairPresets() []sassess.SpecPreset {
	return []sassess.SpecPreset{
		{Name: "office", Summary: "a bob, ironed, one natural brown", Values: sassess.SpecValues{
			"cut": "bob", "worn": "sleek", "colour": "natural-brown", "grown": 1.0}},
		{Name: "drummer", Summary: "a wolf cut nobody has combed, bleached months ago", Values: sassess.SpecValues{
			"cut": "wolf", "worn": "tousled", "colour": "bleached-and-grown-out", "grown": 2.0}},
		{Name: "morning-after", Summary: "a shag slept on", Values: sassess.SpecValues{
			"cut": "shag", "worn": "slept-on", "colour": "sun-bleached", "grown": 3.0}},
		{Name: "stage", Summary: "long and big, painted light", Values: sassess.SpecValues{
			"cut": "stripper", "worn": "blown-out", "colour": "balayage"}},
		{Name: "recruit", Summary: "a crew cut a week old", Values: sassess.SpecValues{
			"cut": "crew", "worn": "brushed", "colour": "mouse", "grown": .25}},
		{Name: "doorway", Summary: "a chelsea dyed cherry", Values: sassess.SpecValues{
			"cut": "chelsea", "worn": "brushed", "colour": "cherry", "grown": .5}},
		{Name: "potter", Summary: "short thick curls, a shade lighter at the ends", Values: sassess.SpecValues{
			"cut": "curls", "worn": "air-dried", "colour": "sun-bleached", "grown": 1.0}},
		{Name: "painter", Summary: "a pixie gone grey early", Values: sassess.SpecValues{
			"cut": "pixie", "worn": "tousled", "colour": "salt-and-pepper", "grown": 1.0}},
	}
}
