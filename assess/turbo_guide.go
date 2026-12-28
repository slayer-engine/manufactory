package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideTurbo is the guide to turbochargers, superchargers and blowers.
const GuideTurbo = "turbocharger"

// TurboExample is a turbocharger of its own four solids. A test builds it
// and finds nothing adrift or cut into flats.
const TurboExample = `version: gadget-assembly/v1
name: example
title: Example turbocharger
fiction: true
geometry-notes: a made-up turbocharger to show its two snails and the shaft between
drives: {shaft: {hz: 1}}
parts:
  - {id: compressor-cover, at: [0, 0, -0.028], cover: true, solid: {kind: volute, finish: casting, radius: 0.062, bore: 0.024, length: 0.036}}
  - {id: bearing-housing, at: [0, 0, 0.001], solid: {kind: ring, finish: dark, radius: 0.022, bore: 0.0086, length: 0.030}}
  - {id: turbine-cover, at: [0, 0, 0.030], rotate-deg: [0, 180, 0], cover: true, solid: {kind: volute, finish: hot, radius: 0.058, bore: 0.022, length: 0.032}}
  - id: rotating-group
    joint: {kind: spin, drive: shaft}
    parts:
      - {id: common-shaft, solid: {kind: cylinder, finish: steel, radius: 0.0062, length: 0.070}}
      - {id: compressor-wheel, at: [0, 0, -0.028], solid: {kind: compressor-wheel, finish: steel, radius: 0.036, length: 0.032}}
      - {id: turbine-wheel, at: [0, 0, 0.030], solid: {kind: turbine-wheel, finish: blade, radius: 0.033, length: 0.028}}
`

// turboGuide teaches what a turbocharger shows, and the solids for it.
func turboGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideTurbo,
		Summary: "A turbocharger is two snails back to back with a narrow " +
			"waist between them. The cold one is pale cast aluminium, the " +
			"hot one brown iron and a little smaller. Never draw a drum or " +
			"a plain ring for either: solid kind volute is a snail that " +
			"grows round to its own outlet pipe, with an inlet at its eye. " +
			"The two wheels are not the same: a compressor-wheel has " +
			"swept blades with short ones between, a turbine-wheel fewer " +
			"and deeper ones. They share one shaft, on one spin joint. On an " +
			"engine do not write all this: load " +
			"libraries/turbochargers.yaml and say use: turbocharger with a " +
			"scale. At scale 1 it reaches 0.062 m; a road car's is 1 to " +
			"1.3, a truck's 1.2 to 1.7. The hot snail faces the exhaust " +
			"manifold and the cold inlet faces open air. Stand it clear of " +
			"the block, or none of it is seen. A supercharger driven by the " +
			"crank is use: centrifugal-supercharger. A Roots blower is " +
			"two lobe-rotor solids that mesh, geared together, " +
			"one with sweep-deg turned the other way. Example:\n" +
			TurboExample,
		Params: []sassess.ParamSpec{
			number("radius", "m", .02, 1, .062,
				"the snail's furthest reach from the shaft"),
			number("bore", "of radius", .2, .49, .39,
				"the hole at the snail's eye"),
			number("length", "of radius", .3, 1, .58, "the snail's depth"),
			number("wheel", "of radius", .4, .7, .58,
				"the wheel's radius: it stays inside the snail"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "road car", Summary: "one for a two litre four",
				Values: sassess.SpecValues{"radius": .07}},
			{Name: "truck", Summary: "one for a thirteen litre six",
				Values: sassess.SpecValues{"radius": .1}},
		}}}
}
