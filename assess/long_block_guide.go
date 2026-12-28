package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideLongBlock is the guide to a piston engine's long block.
const GuideLongBlock = "long-block"

// LongBlockExample is a four-cylinder long block with a pump bracketed to
// it. A test builds it and finds nothing adrift or cut into flats.
const LongBlockExample = `version: gadget-assembly/v1
name: example
title: Example four
fiction: true
geometry-notes: a made-up four to show the order of the parts
libraries: [libraries/long-block-inline.yaml]
drives: {crank: {hz: 1}}
brackets:
  - {hold: accessories/pump, on: short-block/inline-cylinder-bank/crankcase-wall-2}
parts:
  - id: cranktrain
    parts:
      - {id: crankshaft, at: [0, 0.074, 0], solid: {kind: cylinder, finish: steel, radius: 0.018, length: 0.47}}
  - id: short-block
    parts:
      - id: inline-cylinder-bank
        at: [0, 0.074, 0]
        parts:
          - {id: deck-rail-2, at: [0.0533, 0.187, 0], solid: {kind: box, finish: casting, size: [0.01, 0.049, 0.43]}}
          - {id: crankcase-wall-2, at: [0.0473, 0.085, 0], solid: {kind: box, finish: casting, size: [0.0073, 0.123, 0.43]}}
      - {id: sump, at: [0, 0.042, 0], solid: {kind: box, finish: dark, size: [0.133, 0.023, 0.43]}}
      - {id: main-bearing, at: [0, 0.074, -0.215], repeat: {count: 5, step: [0, 0, 0.1075]}, solid: {kind: ring, finish: fin, radius: 0.021, bore: 0.017, length: 0.022}}
  - id: heads
    parts:
      - id: inline-head
        at: [0, 0.074, 0]
        parts:
          - {id: deck-casting, at: [0, 0.231, 0], solid: {kind: box, finish: casting, size: [0.126, 0.019, 0.43]}}
          - {id: cam-cover, at: [0, 0.279, 0], solid: {kind: box, finish: paint, size: [0.128, 0.018, 0.43]}}
  - id: accessories
    parts:
      - {id: pump, at: [0.11, 0.12, -0.1], solid: {kind: cylinder, finish: casting, radius: 0.03, length: 0.05}}
`

// longBlockGuide teaches what a long block is and in what order to write
// one.
func longBlockGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{
		Family: GuideLongBlock,
		Summary: "A long block reads as one casting with a head on it, " +
			"never a stack of plates. Write it in this order: crankshaft " +
			"and main bearings; the bank (crankcase-wall-2, deck-rail-2) " +
			"and the sump; the head (deck-casting, cam-cover), all on " +
			"the crank's axis. Then load libraries/long-block-inline or " +
			"-vee: it casts walls, ribs, core plugs, port faces, gasket, " +
			"covers and bearing caps round those plates. A vee is two " +
			"banks turned about the crank, right- and left-. Last, hang " +
			"accessories: everything off the block goes in brackets, " +
			"{hold: part, on: part}; carry them on a flat plate such as " +
			"crankcase-wall-2, not on a cast outline, whose box is wider " +
			"than its metal. Block length is cylinders times " +
			"pitch; pitch is about 1.25 bores; the deck is about two " +
			"strokes above the crank. Example:\n" + LongBlockExample,
		Params: []sassess.ParamSpec{
			number("bore", "m", .03, .2, .086, "a cylinder's diameter"),
			number("pitch", "bores", 1.1, 1.5, 1.25,
				"from one cylinder's middle to the next"),
			number("cylinders", "", 1, 8, 4, "in one bank"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "four", Summary: "an in-line four",
				Values: sassess.SpecValues{"cylinders": 4.0, "bore": .086}},
			{Name: "six", Summary: "an in-line six",
				Values: sassess.SpecValues{"cylinders": 6.0, "bore": .086}},
		}}}
}
