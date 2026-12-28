package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideFeatures is the guide to the small things on a body's skin.
const GuideFeatures = "features"

// FeaturesExample is a vehicle whose small things are laid on its skin. A
// test builds it and finds nothing buried or floating.
const FeaturesExample = `version: 1
name: example
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
# features: a row of windows each side, a round hatch on top, a door to
# starboard, a drain beneath
parts:
  - name: hull
    shape: body
    sections: [[-15,0.3,-0.3,0.3],[-10,2,-2,2],[8,2,-2,2],[15,0.4,0.6,1.4]]
  - name: windows
    shape: patch           # a piece of the skin itself, so it bends with it
    on: {part: hull, z: -8, up: 0.6}    # 0.6 above the middle, on the side
    repeat: 16             # each copy finds the skin again
    step: [0,0,0.9]
    mirror: true           # and the port side
    size: [0.35,0.01,0.25] # round the body, how proud, along it
    radius: 0.1            # rounds the corners
    finish: glass
  - name: hatch
    shape: patch
    on: {part: hull, z: -9, out: 0}     # out: from the middle of the top
    size: [0.8,0.03,0.8]
    radius: 0.4            # half the size: a round lid
    finish: dark
  - name: door
    shape: patch
    on: {part: hull, z: 7.5, up: 0.1}
    size: [1.9,0.015,1]
    radius: 0.12
    finish: trim
  - name: drain
    shape: duct            # any part can stand on the skin: y is out of it
    on: {part: hull, z: 2, out: 0, under: true}
    turn-deg: [90,0,0]
    size: [0.08,0.06,0.12]
    finish: metal
`

// featuresGuide teaches what to list, and how to lay it on a skin.
func featuresGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideFeatures,
		Summary: "Before you build, list what a person would name in a " +
			"photograph: windows, doors, hatches, slots, louvres, vents, " +
			"rivets, lights, masts. Say how many, where the row starts and " +
			"ends, and write one part for each. A box is not a feature: a " +
			"box laid on a curved skin is half buried and half floating. " +
			"Use shape: patch with on, which follows the skin; for a thing " +
			"that sticks out, any shape with on, whose y points out of the " +
			"skin and minus z forward. Do not work out where the skin is: " +
			"say how far along (z) and how high (up) or how far from the " +
			"middle of the top (out). mirror puts it on both " +
			"sides and port: true on the port side alone. The body, or the " +
			"duct-loft of a nacelle, must be written first. " +
			"A patch on a side is [height, proud, length]; on the top " +
			"[width, proud, length]. A row is one part with repeat and step; " +
			"a row with a gap in it is two parts. Real openings come in " +
			"uneven groups: split the row where the picture does. A joint or a belt " +
			"round a body takes band: true, which keeps it to its z where " +
			"the body narrows. A slanted slot takes the middle number of " +
			"turn-deg. Keep a few centimetres from the end of a body. A " +
			"door, lid or hatch is the colour of the skin round it: it shows " +
			"by its edge, so never paint it lighter or outline it in black. " +
			"Afterwards every feature must show and every feature must " +
			"touch: assess says part-buried and part-floating. Example:\n" +
			FeaturesExample,
		Params: []sassess.ParamSpec{
			number("z", "m", -1000, 1000, 0, "how far along the body"),
			number("up", "m", -100, 100, 0,
				"height on the side; say this or out, not both"),
			number("out", "m", -100, 100, 0,
				"distance from the middle of the top; under: true is beneath"),
			number("proud", "m", .001, 1, .01, "how far a patch stands out: "+
				"a centimetre for glass, three for a lid"),
			number("radius", "m", 0, 100, .1,
				"rounds a patch's corners; half its size makes it round"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "window", Summary: "a cabin window, barely proud",
				Values: sassess.SpecValues{"up": .6, "proud": .01,
					"radius": .1}},
			{Name: "hatch", Summary: "a round lid on the middle of the top",
				Values: sassess.SpecValues{"out": 0.0, "proud": .03,
					"radius": .4}},
		}}}
}
