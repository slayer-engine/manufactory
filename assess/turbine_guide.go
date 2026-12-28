package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideTurbine is the guide to a turbine's bladed stages.
const GuideTurbine = "turbine"

// TurbineExample is two compressor stages with a row of vanes between them.
// A test builds it and finds full rows, and nothing adrift.
const TurbineExample = `version: gadget-assembly/v1
name: example
title: Example compressor
fiction: true
geometry-notes: a made-up spool to show a rotor stage, a stator stage and what the library adds
libraries: [libraries/power-unit-hardware.yaml]
drives: {gas: {hz: 1}}
parts:
  - id: stator
    parts:
      - id: compressor-stage-1
        at: [0, 0, 0.065]
        parts:
          - {id: carrier, solid: {kind: ring, finish: casting, radius: 0.52, bore: 0.47, length: 0.04}}
          - {id: vane, at: [0, 0.29, 0], rotate-deg: [0, 27, 0], repeat: {count: 15, turn-deg: 24}, solid: {kind: blade, finish: fin, size: [0.01, 0.19, 0.03], taper: 0.9}}
  - id: spool
    joint: {kind: spin, drive: gas}
    parts:
      - {id: shaft, at: [0, 0, 0.065], solid: {kind: cylinder, finish: steel, radius: 0.06, length: 0.3}}
      - id: compressor-stage-1
        parts:
          - {id: disc, solid: {kind: cylinder, finish: steel, radius: 0.27, length: 0.05}}
          - {id: blade, at: [0, 0.265, 0], rotate-deg: [0, -27, 0], repeat: {count: 19, turn-deg: 18.947368}, solid: {kind: blade, finish: steel, size: [0.01, 0.19, 0.055], taper: 0.8}}
      - id: compressor-stage-2
        at: [0, 0, 0.13]
        parts:
          - {id: disc, solid: {kind: cylinder, finish: steel, radius: 0.27, length: 0.05}}
          - {id: blade, at: [0, 0.265, 0], rotate-deg: [0, -27, 0], repeat: {count: 19, turn-deg: 18.947368}, solid: {kind: blade, finish: steel, size: [0.01, 0.18, 0.055], taper: 0.8}}
`

// turbineGuide teaches how to write a stage, and what not to write.
func turbineGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideTurbine,
		Summary: "A turbine is stages on a shaft along z, the inlet at -z. A " +
			"rotor stage is a disc and a row of blades, on the spinning " +
			"shaft. A stator stage is a carrier ring in the case and a row " +
			"of vanes, half way between two discs. Name the stage nodes " +
			"compressor-stage-N or turbine-stage-N, with blade in the " +
			"rotor's and vane in the stator's; for steam moving-row-N with " +
			"blade and fixed-row-N with nozzle-vane. Then load " +
			"libraries/power-unit-hardware.yaml: it knows a row by its " +
			"name, and sets how many blades, how thick, and how they bow " +
			"and twist, and adds the rims, the drum, the shrouds and the " +
			"nose. So write one blade with repeat, and take care over only " +
			"four things: where its root stands, which is just inside the " +
			"disc's rim; its span; its chord; and its stagger. A " +
			"compressor's blade has negative stagger and its vane " +
			"positive; a turbine's are the other way. A row that looks " +
			"sparse wants a longer chord, not a bigger count. Real blades " +
			"nearly overlap: if you can see through a row from the " +
			"front, it is wrong. Vanes reach from the rotor's drum to " +
			"the case. A turbofan's first row is a fan, far bigger than " +
			"the core behind it. Example:\n" + TurbineExample,
		Params: []sassess.ParamSpec{
			number("span", "of tip radius", .05, .8, .4,
				"long at the inlet of a compressor and at a turbine's end"),
			number("chord", "of span", .1, 1.5, .3,
				"the blade's width along the flow"),
			number("stagger-deg", "deg", -70, 70, -27,
				"its turn from the axis"),
			number("taper", "", .1, 1, .8, "its tip's size against its root's"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "compressor blade", Summary: "slim, turned one way",
				Values: sassess.SpecValues{"stagger-deg": -27.0}},
			{Name: "turbine blade", Summary: "fat, turned the other",
				Values: sassess.SpecValues{"stagger-deg": 34.0,
					"chord": .4}},
		}}}
}
