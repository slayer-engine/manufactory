package assess

import (
	"fmt"

	"github.com/slayer-engine/manufactory/bioforms/visage"
	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideHead is the guide to somebody's head, and GuideFace to what the face on
// it does.
const (
	GuideHead = "head"
	GuideFace = "face"
)

// headGuide is what a person's head takes. The numbers are the book's own, and
// this guide only reads them out.
func headGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideHead,
			Summary: "A head that stands a close look: head: in manufacture/people.yaml, or " +
				"HumanSpec.WithVisage in Go. It needs eyes: beside it. Say man, 0 for a woman " +
				"and 1 for a man, then numbers: only those that are not as usual. A face is " +
				"known by three or four things; pick those, move each by one or two of its " +
				"spreads, and leave the rest. Give left: and right: a millimetre between " +
				"them on brow-height and corner-height, for nobody's sides are alike. Age is " +
				"the age- numbers together, nought to one, with weather: for the skin. " +
				"What you cannot see, read back: Landmarks gives every place in millimetres.",
			Params:  headParams(),
			Presets: headPresets()},
		Usual: []Usual{
			{"ear-length", 52, 70, 60, "past this the ears are what one sees first"},
			{"ear-out", 13, 24, 18, "ears further out than this read as handles"},
			{"ear-top-out", -1.5, 5, 0, "the top by itself; 3 reads from the front as ears " +
				"that stick out, though ear-out is usual and the lobe lies close"},
			{"nose-out", 13, 23, 18, "a longer one is a mask's in profile"},
			{"tip-turn", -10, 14, 0, "it turns the whole end about its foot; past this " +
				"the nostrils look at whoever looks at them"},
			{"above-tip", -1.2, 2, 0, "the ridge just over the tip, and nose-line is all of " +
				"it; a tip turned up with less than 0 here is a ski jump, and 1 mends it"},
			{"pupils", 55, 72, 63, "the eyes, the lids and the gaze go together; move " +
				"inner-corners and outer-corners by as much, or the whites are uneven"},
			{"eye-depth", -3, 3, 0, "how far forward the eyes are; deep ones are in the " +
				"brow's shade and want a lower lamp, and past 3 they bulge"},
			{"upper-lid", 2.8, 5.2, 4.2, "at rest it covers a millimetre or two of the " +
				"iris; lower is asleep, and one that clears the iris is staring"},
			{"brow-ridge", -1.2, 1.2, 0, "more shades the eyes until no one can read them"},
			{"mouth-forward", -5, 2, -3.4, "lips that lead the nose's foot look swollen"},
		},
	}
}

// headParams reads the book of controls out as keys.
func headParams() []sassess.ParamSpec {
	all, err := visage.Controls()
	if err != nil {
		panic(err) // the book is part of the library
	}
	made := []sassess.ParamSpec{number("man", "share", 0, 1, .5,
		"0 takes the usual values of women, 1 those of men")}
	for _, one := range all {
		made = append(made, number(one.Name, one.Unit, one.Range[0],
			one.Range[1], (one.Women[0]+one.Men[0])/2,
			fmt.Sprintf("%s; women %g, men %g, give or take %g", one.Says,
				one.Women[0], one.Men[0], max(one.Women[1], one.Men[1]))))
	}
	return made
}

// headPresets are a few people to begin from. Nobody in them is anybody.
func headPresets() []sassess.SpecPreset {
	return []sassess.SpecPreset{
		{Name: "young-woman", Summary: "thirty, full cheeks, a short nose",
			Values: sassess.SpecValues{"man": 0.0, "cheek-flesh": .8,
				"nose-length": 46.0, "tip-turn": 6.0, "upper-lip-full": 1.4,
				"lower-lip-full": 1.6, "jaw-width": 104.0, "upper-lid": 4.6}},
		{Name: "strong-woman", Summary: "fifty, long and bony, a high nose",
			Values: sassess.SpecValues{"man": 0.0, "face-width": 131.0,
				"cheekbone-out": 2.0, "cheek-hollow": .3, "cheek-flesh": -.2,
				"nose-length": 52.0, "nose-line": 1.2, "chin-length": 47.0,
				"age-eyes": .35, "age-cheeks": .3, "age-mouth": .3}},
		{Name: "broad-man", Summary: "forty, heavy, a wide jaw",
			Values: sassess.SpecValues{"man": 1.0, "face-width": 150.0,
				"jaw-width": 128.0, "neck-round": 134.0, "cheek-flesh": .8,
				"nose-width": 40.0, "under-chin": .8, "brow-ridge": .6}},
		{Name: "old-man", Summary: "seventy, everything gone down a little",
			Values: sassess.SpecValues{"man": 1.0, "cheek-flesh": -.5,
				"temple-hollow": .9, "ear-length": 68.0, "age-brow": .7,
				"age-eyes": .7, "age-cheeks": .7, "age-mouth": .7,
				"age-jaw": .6, "age-neck": .8, "age-nose": .6, "age-ears": .5}},
	}
}

// faceGuide is what the face of such a head does.
func faceGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideFace,
			Summary: "What a face does: face: with actions: in manufacture/people.yaml, or a " +
				"pose clip's turns in a set, where face-smile: [60, 0, 0] is six tenths of a " +
				"smile, and left-face- or right-face- is one side alone. Nought is rest and one " +
				"is as far as it goes; most of what people do is under .5. No feeling is one " +
				"action. A smile without cheeks-up is a waiter's. In a film nothing starts " +
				"together: the eyes go first, the brows a tenth of a second on, the mouth last, " +
				"and it leaves in the same order. Give one side a little more.",
			Params: faceParams(),
			Presets: []sassess.SpecPreset{
				{Name: "smile", Summary: "pleased, lips shut", Values: sassess.SpecValues{
					"smile": .6, "cheeks-up": .45, "dimple": .3}},
				{Name: "grin", Summary: "delighted, and shows it", Values: sassess.SpecValues{
					"smile": .65, "cheeks-up": .8, "lids-tight": .35, "lip-up": .4,
					"lips-part": .8, "jaw-open": .13}},
				{Name: "wonder", Summary: "sees something beautiful overhead",
					Values: sassess.SpecValues{"brow-inner-up": .8, "brow-outer-up": .5,
						"lids-up": .35, "lips-part": .45, "jaw-open": .18, "smile": .18}},
				{Name: "worry", Summary: "waits for bad news", Values: sassess.SpecValues{
					"brow-inner-up": .7, "brow-down": .35, "corners-down": .25,
					"lips-tight": .3}},
				{Name: "anger", Summary: "holds it in", Values: sassess.SpecValues{
					"brow-down": .9, "lids-tight": .5, "lids-up": .2, "lips-tight": .7,
					"nostrils-wide": .4}},
				{Name: "grief", Summary: "about to weep", Values: sassess.SpecValues{
					"brow-inner-up": .8, "corners-down": .7, "chin-up": .6,
					"lids-tight": .3}},
				{Name: "fright", Summary: "has just seen it", Values: sassess.SpecValues{
					"brow-inner-up": .8, "brow-outer-up": .7, "brow-down": .3, "lids-up": .9,
					"stretch": .5, "lips-part": .6, "jaw-open": .2}},
			}},
		Usual: []Usual{
			{"smile", 0, .8, .4, "a whole one shows every tooth, and is kept for laughing. " +
				"Past .3 the cheek folds from the wing of the nose round the mouth's corner, " +
				"and past .7 a second time outside it, by itself"},
			{"cheeks-up", 0, 1, .4, "it fills the cheek under the eye and pushes the lower lid " +
				"up into an arch. Give it as much as the smile, or a little more: less is polite"},
			{"jaw-open", 0, .4, .15, "more is a yawn or a shout"},
			{"lids-up", 0, .9, .3, "white all round the iris is terror, and nothing else"},
			{"brow-inner-up", 0, .8, .25, "both ends all the way lift the brow eight or " +
				"nine millimetres and crease the forehead; that is surprise, and it lasts " +
				"a second. Under .2 the skin stays smooth"},
			{"brow-outer-up", 0, .8, .2, "alone and on one side it is doubt"},
		},
	}
}

// faceParams reads the book of actions out as keys.
func faceParams() []sassess.ParamSpec {
	all, err := visage.Actions()
	if err != nil {
		panic(err) // the book is part of the library
	}
	var made []sassess.ParamSpec
	for _, one := range all {
		made = append(made, number(one.Name, "share", 0, 1, 0,
			fmt.Sprintf("%s (action unit %s)", one.Says, one.Unit)))
	}
	return made
}
