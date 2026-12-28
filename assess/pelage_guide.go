package assess

import sassess "github.com/slayer-engine/scrith/assess"

// The guides to a furred animal and a parrot.
const (
	GuideFur    = "fur"
	GuideCanid  = "canid"
	GuideParrot = "parrot"
)

// furGuide is what a coat of short or long hair takes. Its ranges were found by
// drawing dogs and swatches and looking, beside photographs of real ones.
func furGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideFur,
			Summary: "A coat of real strands on an animal's skin: fur: in canids/profiles.yaml, or pelage.Coat " +
				"in Go. Get the lie right first: write a stroke (a place, a way, a reach) wherever the hair " +
				"changes its way, nose to tail, and a whorl at the breastbone, the elbow and the fold of the " +
				"flank. Then the thin places as patches (temples, throat, belly, armpit, inside the ear), then " +
				"the colours. A longer coat is the same strokes with other numbers. Look at a swatch before a body, and " +
				"then at the size it will be seen: from across a room no hair is seen, only the shine and the " +
				"edge, and a tight bright coat there is rubber. Ask for enough rays, too: 16 to a pixel is grain " +
				"on a dog 200 pixels long.",
			Params: []sassess.ParamSpec{
				number("length", "of the animal's drawn height", .001, 1, .042, "a pinscher .042 (12 mm), a mane .3; shorter on face, ears and feet by patches"),
				number("radius", "the same", 1e-6, .01, .00018, "of a strand; a dog's is .05 mm"),
				number("density", "to the unit squared", 1, 1e9, 235000, "enough that no skin shows between; for a radius half as big, twice as many"),
				number("lift", "deg", 0, 90, 19, "off the skin at the root; 6 to 12 lies tight, 19 has a soft edge, 30 is a fluffy dog"),
				number("settle", "deg", -90, 90, 4, "off the skin at the tip; less than nought and it dives into the skin"),
				number("stray", "deg", 0, 90, 6, "how far one hair leaves its neighbours' way"),
				number("drift", "deg", 0, 90, 13, "how far whole tufts do"),
				number("gloss", "share", 0, 1, .42, "how much the coat shines"),
				number("satin", "share", 0, 1, .56, "how wide the shine spreads: .2 is wet, .7 is felt"),
				number("sleek", "share", 0, 1, .36, "how far it shines as one surface and not hair by hair; nought is grey speckle on a tight black coat, one is plastic"),
				number("guard-share", "of the strands", 0, .3, .05, "guard: {share}: the few hairs that stand past the rest, and make the edge soft where light is behind it; past a tenth the coat is staring"),
				number("guard-length", "times the coat's", 1, 4, 1.6, "guard: {length}"),
				number("guard-lift", "deg", 0, 45, 8, "guard: {lift}: added to the coat's own"),
				number("mottle-tufts", "share", 0, 1, .16, "mottle: {tufts}, beside the row's base colour: patches a finger wide; on a tight black coat they are dirt, on a woolly one they are the wool"),
				number("mottle-hairs", "share", 0, 1, .34, "mottle: {hairs}: how unlike one hair is to the next, which is what keeps a tight coat from looking moulded"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "smooth-dog", Summary: "the pinschers as they are: right from a hand's breadth and from the door", Values: sassess.SpecValues{
					"length": .042, "radius": .00018, "density": 235000.0, "lift": 19.0, "settle": 4.0, "stray": 6.0,
					"drift": 13.0, "gloss": .42, "satin": .56, "sleek": .36}},
				{Name: "tight-and-glossy", Summary: "a show coat, or a horse in summer, for a close portrait only", Values: sassess.SpecValues{
					"length": .030, "radius": .00018, "density": 235000.0, "lift": 9.0, "settle": 1.0, "stray": 2.5,
					"drift": 3.0, "gloss": .74, "satin": .40, "sleek": .66}},
				{Name: "short-and-harsh", Summary: "an antelope, a terrier out of trim", Values: sassess.SpecValues{
					"length": .040, "radius": .00025, "density": 130000.0, "lift": 16.0, "settle": 6.0, "stray": 10.0,
					"drift": 9.0, "gloss": .4, "satin": .55, "sleek": .4}},
				{Name: "long-and-soft", Summary: "a collie, a mane, a goat in winter", Values: sassess.SpecValues{
					"length": .16, "radius": .00020, "density": 90000.0, "lift": 28.0, "settle": -18.0, "stray": 14.0,
					"drift": 18.0, "gloss": .5, "satin": .5, "sleek": .3}},
			}},
		Usual: []Usual{
			{"lift", 4, 35, 19, "flatter and the hairs lie inside the skin, steeper and the animal is startled"},
			{"stray", 1, 20, 6, "none is a comb's work, and more is a stray's coat"},
			{"satin", .28, .7, .56, "tighter glitters and looks wet, wider is felt"},
			{"sleek", .2, .8, .36, "less speckles where the coat is black, more is moulded plastic"},
			{"guard-share", 0, .12, .05, "that many long hairs are a coat that wants brushing"},
		},
	}
}

// canidGuide is how a dog, or a fox or a wolf, is written.
func canidGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideCanid,
			Summary: "A dog, or its kin: a row of canids/profiles.yaml, kinds like miniature-pinscher-black, poses " +
				"standing, watching, sitting, stepping, and curled, curled-left and dozing, asleep: set those at the top of " +
				"the bed, for the dog already lies into it. Representation far is for across a room. Another dog of a " +
				"breed is a short row: height, stoutness, colours, patches, and breed: with the breed's name. " +
				"Another breed writes bones, flesh, head, fur and poses, in shares of its height at the withers. " +
				"Work in this order. One, measure a photograph taken side on: every joint as (forward, up) from " +
				"the withers. Two, the bones. Three, flesh along them, each length as thick where it ends as the " +
				"next where it begins. Four, the head: skull flat, a step before the eyes, a muzzle as level as " +
				"the skull. Five, fur, then colour. Six, poses: every foot that bears weight is on the ground, " +
				"and a trot lifts a fore and the hind across from it, the elbow staying by the ribs. Look at the " +
				"breast when he sits: ribs whose round end reaches the front swing up into a ball, so let flesh " +
				"on the neck make the breast. Asleep, start from the outline and not from the joints: fill the shape in flat " +
				"black, from the door and from above, and it must be one round thing, broken by nothing but the " +
				"ears. Bend the loin and the rump till the rump comes round to the face, ride the head on the " +
				"ring, press every leg inside, and lay folds: lengths of soft hide round the rim, one in " +
				"the middle, one behind the skull. Bones without folds are joints in a heap. " +
				"These are the proportions to hold it to.",
			Params: []sassess.ParamSpec{
				number("body-length", "withers", .5, 3, 1.02, "breastbone to rump; a pinscher is square, a dachshund twice as long as high"),
				number("chest-depth", "withers", .2, .8, .47, "withers to breastbone, at the elbow"),
				number("flank-height", "withers", .2, .9, .58, "the belly's highest point, before the thigh"),
				number("hock-height", "withers", .1, .45, .25, "the point of the hock"),
				number("head-length", "withers", .2, .7, .45, "nose to the back of the skull"),
				number("muzzle-share", "of the head", .1, .7, .45, "nose to the stop"),
				number("skull-width", "withers", .1, .5, .27, "at the eyes"),
				number("forearm", "withers", .02, .3, .105, "front to back, near the elbow"),
				number("pastern", "withers", .02, .2, .075, "front to back"),
				number("neck", "withers", .05, .5, .26, "top to throat, half way along"),
				number("melt", "of the thickness", 0, 3, .15, "over: how far one length of a limb melts into the next; lengths no longer than they are thick, as down a tail, want hardly any, for three melt at once"),
				number("lids", "deg", 5, 90, 34, "tall: half of what the lids open; wide: is about 60"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "square-and-dry", Summary: "a pinscher", Values: sassess.SpecValues{
					"body-length": 1.02, "chest-depth": .47, "flank-height": .58, "hock-height": .25, "head-length": .45,
					"muzzle-share": .45, "skull-width": .27, "forearm": .105, "pastern": .075, "neck": .26}},
				{Name: "running-hound", Summary: "deep, tucked and long in the leg; recalled, not measured", Values: sassess.SpecValues{
					"body-length": 1.05, "chest-depth": .50, "flank-height": .68, "hock-height": .22, "head-length": .42,
					"muzzle-share": .52, "skull-width": .18, "forearm": .085, "pastern": .06, "neck": .20}},
			}},
		Usual: []Usual{
			{"body-length", .95, 2.1, 1.02, "shorter than it is tall is a drawing mistake in every breed"},
			{"chest-depth", .42, .56, .47, "shallower is a puppy, deeper is on short legs"},
			{"flank-height", .50, .70, .58, "higher is a whippet's waist"},
			{"hock-height", .18, .32, .25, "a high hock reads as a deer"},
			{"head-length", .38, .52, .45, "the whole likeness is here; measure it on a photograph"},
			{"forearm", .08, .18, .105, "thinner and he is on stilts"},
			{"melt", .005, .4, .15, "two lengths of one thickness that melt deeply swell where they meet: a tail has knuckles, a leg is bamboo"},
			{"lids", 24, 42, 34, "wider and the eye is a bead in a ring"},
		},
	}
}

// parrotGuide is how a parrot, or another bird dressed feather by feather, is
// written.
func parrotGuide() Guide {
	return Guide{
		SpecDescriptor: sassess.SpecDescriptor{Family: GuideParrot,
			Summary: "A parrot: a row of birds.yaml whose plan is parrot, poses standing, curious, wing-open and " +
				"gliding. Set the figures in this order: length; bill (straight, cere to tip); head; the bill's " +
				"depth and turn; tarsus and toe (a book's toe has its claw in it: take 10 mm off); contour, the " +
				"length of a breast feather, a third of which is hidden; covert; rim. Then colour in this order: " +
				"back, breast, crown, the shut wing's bright webs, what is under the wing. Count the feathers " +
				"across the breast on a photograph and match the count. Judge at the size it will be seen: a " +
				"rim true to the millimetre can vanish at arm's length. Compare a drawn colour with the row's: " +
				"if every one is dark by the same share the light is at fault, not the row.",
			Params: []sassess.ParamSpec{
				number("bill-depth", "of the bill", .05, 1.2, .32, "at the cere; it keeps that for two thirds of its length and then goes to a point"),
				number("bill-turn", "rad", 0, 3.2, 1.62, "from the cere to the tip: a kea's 1.6, a macaw's near 2.5"),
				number("contour", "of the bird", .01, .2, .054, "a breast feather, its hidden root and all"),
				number("covert", "m", .003, .2, .032, "the longest small feather of the shut wing"),
				number("rim", "m", 0, .02, .0027, "the dark end of a feather: a crescent at its tip, not a line round it"),
				number("eye-ring", "times an old kea's", .2, 5, 1, "a kea in its first year has 1.6, and yellow"),
				number("bar-count", "", 0, 20, 7, "rows of pale notches under a flight feather"),
				number("wing-tip", "of the length", .5, 1.1, .92, "how far from bill to tail the shut wing reaches"),
				number("wing-bend", "of the length", .1, .6, .32, "how far from the bill the shut wing begins"),
			},
			Presets: []sassess.SpecPreset{
				{Name: "kea", Summary: "an old cock kea", Values: sassess.SpecValues{
					"bill-depth": .32, "bill-turn": 1.62, "contour": .054, "covert": .032, "rim": .0027,
					"eye-ring": 1.0, "bar-count": 7.0, "wing-tip": .92, "wing-bend": .32}},
			}},
		Usual: []Usual{
			{"bill-depth", .25, 1, .32, "a thin one is a curlew's"},
			{"contour", .035, .08, .054, "bigger and the bird wears roof tiles, smaller and it is a hedgehog"},
			{"rim", .001, .004, .0027, "a sixth of what shows of the feather is as bold as they come"},
			{"bar-count", 5, 12, 7, "three or four wide ones are a wasp"},
			{"wing-tip", .8, .98, .92, "past this the tail is swallowed and the bird ends in a spike"},
			{"wing-bend", .26, .42, .32, "nearer the bill and the wings are shoulder pads"},
		},
	}
}
