package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideFacts is the guide to writing a model's facts before its numbers.
const GuideFacts = "facts"

// FactsExample is a vehicle file that begins with its facts. A test builds
// it and holds its station table to them.
const FactsExample = `version: 1
name: example
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
# facts: length 100 m, beam 12 m, height 16 m
# sail: from 0.30 to 0.55 of length, 4 m above the deck (1/3 of the depth),
# front steep, back long and sloping
parts:
  - name: hull/outer
    shape: body
    sections:            # [z, half-width, keel-y, deck-y]; nose at -50
      - [-50,0.4,-0.4,0.4]
      - [-40,5.2,-5.2,5.2]
      - [-20,6,-6,6]
      - [20,6,-6,6]
      - [50,0.4,-0.4,0.4]
  - name: hull/sail
    shape: foil
    at: [0,5.5,0]        # its root is sunk 0.5 into the deck at y 6
    turn-deg: [0,0,90]   # stands the foil up: first number is now height
    sections:            # [height, side, front-z, chord, thickness]
      - [0,0,-20,25,3]
      - [2,0,-19.5,18,2.5]
      - [4.5,0,-19,10,1.6]
`

// factsGuide teaches the facts first, and the table after.
func factsGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideFacts,
		Summary: "Before any coordinate, write what you know as comments: " +
			"length, width, height; where each big piece starts and ends " +
			"as a share of length from the nose; how high it sits; which " +
			"of its edges is steeper. Mark a guess as a guess. A ship's " +
			"draught is only the part under water. Then write sections that " +
			"give those numbers. After building, read the station table " +
			"(manufacture.VehicleStations) line by line against your " +
			"comments, and fix the sections, not the comments. Sink each " +
			"part a little into the one it stands on. Example:\n" +
			FactsExample,
		Params: []sassess.ParamSpec{
			number("length", "m", 0, 1000, 100, "nose to tail"),
			number("from", "share", 0, 1, .3,
				"where a piece starts, from the nose"),
			number("to", "share", 0, 1, .55,
				"where it ends, from the nose"),
			number("above", "depths", 0, 10, .33,
				"how far it stands over the body, in body depths"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "submarine-sail", Summary: "a third of the way back, " +
				"front steep", Values: sassess.SpecValues{
				"from": .3, "to": .55, "above": .33}},
		}}}
}
