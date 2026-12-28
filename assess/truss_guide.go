package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideTruss is the guide to an open truss: a boom, a mast, a braced frame.
const GuideTruss = "truss"

// TrussExample is a mast standing out of a canister, with a head on its end.
// A test builds it and finds nothing adrift or cut into flats.
const TrussExample = `version: gadget-assembly/v1
name: example
title: Example mast
fiction: true
geometry-notes: a made-up mast to show how a truss is held at both ends
parts:
  - {id: canister, at: [0, 0, -0.1], solid: {kind: cylinder, finish: casting, radius: 0.18, length: 0.4}}
  - {id: mast, at: [0, 0, 1.55], solid: {kind: truss, finish: steel, length: 3.0, radius: 0.12, wire: 0.008, sides: 3, bays: 15, crossed: true}}
  - {id: head-plate, at: [0, 0, 3.07], solid: {kind: cylinder, finish: dark, radius: 0.15, length: 0.06}}
`

// trussGuide teaches a truss as one part, and what holds it.
func trussGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideTruss,
		Summary: "A truss is one part, never many rods. Longerons run its " +
			"whole length, battens frame it at every station, and " +
			"diagonals cross every face of every bay: solid kind truss " +
			"makes all of them and their joints. It lies along z about " +
			"its middle. Say its length; its radius, from the middle to a " +
			"longeron; its wire, a longeron's own radius; its sides; and " +
			"its bays. Make each bay about as long as the truss is wide: " +
			"bays = length over (1.7 x radius) for a mast. Too few bays " +
			"and it reads as two wires. A mast that unrolls or unfolds in " +
			"space has sides: 3 and crossed: true, thin cables both ways. " +
			"A welded frame or a crane has sides: 4 and stiff diagonals. " +
			"Both ends go inside something: a canister, a bus, a head " +
			"plate. Real members are often too thin to see from where the " +
			"whole craft is seen; draw them up to twice as thick, and " +
			"say so in a comment. Example:\n" + TrussExample,
		Params: []sassess.ParamSpec{
			number("radius", "m", .001, 100, .12, "middle to a longeron"),
			number("wire", "of radius", .01, .25, .07,
				"a longeron's radius; battens and diagonals follow it"),
			number("sides", "", 3, 8, 3, "3 for a mast, 4 for a frame"),
			number("bays", "", 1, 60, 15, "length over 1.7 radii"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "deployable mast", Summary: "three longerons and cables",
				Values: sassess.SpecValues{"sides": 3.0, "wire": .06}},
			{Name: "braced frame", Summary: "four longerons and stiff tubes",
				Values: sassess.SpecValues{"sides": 4.0, "wire": .1}},
		}}}
}
