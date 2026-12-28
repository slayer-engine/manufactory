package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideEmber is the guide to a body lit from inside, GuideDial to one round gauge
// with a word on it, and GuideCutGlass to cut crystal and ice.
const (
	GuideEmber    = "ember"
	GuideDial     = "dial"
	GuideCutGlass = "cut-glass"
)

// EmberExample is a lit body showing between two black shells, with the lamp
// that throws its light. A test builds it.
const EmberExample = `version: 1
name: example
paint: [0.01,0.01,0.01]
trim: [0.1,0.1,0.1]
lamps:
  - {name: seam-under, at: [0,0.65,0.05], tint: [1.0,0.28,0.04], strength: 2.5, beyond: 0.02}
parts:
  - name: tail/core          # swells at the seam, nearly to the shells' edges
    shape: body
    finish: lamp
    at: [0,1.5,0]
    seed: 2
    ember: {hot: [0.92,0.2,0.007], low: [0.34,0.026,0.001], at: [0.05], wide: 0.17, grain: 0.35, sinks: 0.7}
    sections: [[-0.5,0.4,-0.4,0.4],[-0.06,0.47,-0.47,0.47],[0.05,0.50,-0.50,0.50],[0.16,0.47,-0.47,0.47],[0.6,0.4,-0.4,0.4]]
  - {name: tail/fore, shape: body, finish: lacquer, at: [0,1.5,0], ends: [flat, flat], sections: [[-0.6,0.46,-0.46,0.46],[-0.03,0.53,-0.53,0.53]]}
  - {name: tail/aft, shape: body, finish: lacquer, at: [0,1.5,0], ends: [flat, flat], sections: [[0.13,0.53,-0.53,0.53],[0.7,0.46,-0.46,0.46]]}
`

// DialExample is a board with two dials let into it. A test builds it.
const DialExample = `version: 1
name: example
paint: [0.01,0.01,0.01]
trim: [0.1,0.1,0.1]
parts:
  - {name: board/wood, shape: box, finish: varnish, at: [0,1,-0.03], size: [0.5,0.24,0.06], seed: 1}
  - {name: dial/wind, shape: dial, at: [-0.1,1,0.002], radius: 0.07, dial: {word: WIND, least: 0, most: 80, reads: 31, major: 10, minor: 2, calm: [10,40], red: [60,80], shines: 1.0}}
  - {name: dial/tea, shape: dial, at: [0.1,1,0.002], radius: 0.05, dial: {word: TEA, least: 0, most: 4, reads: 1.6, major: 1, minor: 2, calm: [2,4], red: [0,1], shines: 1.0}}
`

// CutGlassExample is a cut tumbler with a drink and one piece of ice in it. A
// test builds it.
const CutGlassExample = `version: 1
name: example
paint: [0.2,0.2,0.2]
trim: [0.1,0.1,0.1]
parts:
  - name: tumbler/glass
    shape: cut-glass
    finish: clear-glass
    at: [0,0,0]
    cut:
      count: 20
      star: 0.004
      outside: [[0.0360,0],[0.0395,0.003],[0.0407,0.010],[0.0415,0.060],[0.0425,0.092]]  # foot to lip
      inside: [[0.0400,0.0925],[0.0383,0.060],[0.0355,0.024],[0.0300,0.0155],[0.0220,0.0150],[0,0.0150]]  # lip to floor
      bands: [{from: 0.006, to: 0.054, rows: 3, deep: 0.0024},{from: 0.060, to: 0.080}]
      pour: {to: 0.034, takes: [2.0,9.5,38]}  # rye
  - {name: tumbler/ice, shape: ice, finish: clear-glass, at: [0,0.0172,0], seed: 14, ice: {count: 1, edge: 0.026, melt: 0.3, cracks: 2}}
`

// cutGlassGuide teaches cut crystal, and the ice that goes in it.
func cutGlassGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideCutGlass,
		Summary: "Cut glass is a thick wall with facets ground into it. Draw the " +
			"outside from the foot up to the lip and the inside from the lip down " +
			"to the floor, and leave a wall twice as thick as the cut is deep, or " +
			"the cut comes through. A band with rows and deep is diamonds; without " +
			"them it is upright flutes. A diamond is best nearly square: its width " +
			"is the way round over count, its height the band over rows. Leave the " +
			"top fifth uncut, for a mouth. Clear glass shows only what is behind " +
			"and beside it: put a lamp or a bright window behind it and dark wood " +
			"under it, never a pale wall on every side. A drink's takes is per " +
			"metre, and a glass is a twentieth of one: rye is [2, 9.5, 38], and " +
			"ten times that is ink. Keep what is poured under half: the light comes " +
			"through the glass above it. ice is a heap of cubes standing on y nought. " +
			"melt over 0.5 makes pebbles; one or two cracks each, or it is snow. " +
			"Every glass on a thing that moves needs a well with a rim. " +
			"Example:\n" + CutGlassExample,
		Params: []sassess.ParamSpec{
			number("count", "", 6, 96, 20, "diamonds round it; a decanter's 28"),
			number("deep", "m", .0002, .02, .0024, "how deep a diamond is cut"),
			number("star", "m", 0, .05, .004, "the star under the foot"),
			number("edge", "m", .005, .2, .026, "of a cube of ice"),
			number("melt", "share", 0, 1, .3, "how far it has gone"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "tumbler", Summary: "heavy, for a hand",
				Values: sassess.SpecValues{"count": 20, "deep": .0024}},
			{Name: "decanter", Summary: "broad in the foot, for a thing that moves",
				Values: sassess.SpecValues{"count": 28, "deep": .0032}},
		}}}
}

// emberGuide teaches a body lit from inside.
func emberGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideEmber,
		Summary: "An ember is a body, or a turned part, lit from inside like a " +
			"coal, for what glows between plates or through holes. Two faults " +
			"are made every time. The first is a source darker than what it " +
			"lights: an ember gives no light to anything else, so lamps throw " +
			"it, and if the floor is bright and the seams are black nobody " +
			"believes it. Raise hot, lower the lamps, and put each lamp just " +
			"outside the seam it stands for, a third of the body's width off, " +
			"not inside, where the shells shut it in. The second is a seam " +
			"that shows only from straight on: let the core swell between the " +
			"shells to within 3 cm of their edges, and leave a gap a quarter " +
			"of a shell long. at names the seams, along the part's own z, and " +
			"wide is how far the heat spreads under the shells' edges. Keep " +
			"blue under a hundredth of red, green near a fifth, and red at the " +
			"seam, with sinks counted in, under 1.6, or it goes pale pink: " +
			"past that a picture has no more orange to give. grain is the " +
			"size of its clouds; make it half as wide as the body. " +
			"Example:\n" + EmberExample,
		Params: []sassess.ParamSpec{
			number("hot", "light", 0, 100, .92, "red at the seam; over 1.6 goes pale"),
			number("low", "light", 0, 100, .34, "red between the seams"),
			number("wide", "m", .01, 5, .17, "how far a seam's heat reaches"),
			number("grain", "m", .01, 5, .35, "the size of its clouds"),
			number("sinks", "share", 0, 4, .7, "how much brighter the bottom is"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "night", Summary: "the only light in the picture",
				Values: sassess.SpecValues{"hot": .92, "low": .34, "sinks": .7}},
			{Name: "banked", Summary: "nearly out",
				Values: sassess.SpecValues{"hot": .45, "low": .10, "sinks": .3}},
		}}}
}

// dialGuide teaches one round gauge.
func dialGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideDial,
		Summary: "A dial is one round gauge with a printed scale, a hand and a " +
			"word. Use it where somebody will read it; a gauge-wall fills a " +
			"wall with gauges nobody reads. It faces z, and its at is the back " +
			"of its face, so on a board 6 cm thick put the board's middle at z " +
			"-0.03 and the dial at 0.002. On a board that leans, give the " +
			"board a mount and hang both on it, so no angle is written twice. " +
			"To lay one flat on a top, turn-deg [-90,0,0]. The word is up to " +
			"16 capitals, and eight are the most that read well. Make the one " +
			"that matters largest and put it in the middle, and part them by " +
			"a fifth of their width. calm and red are arcs of the scale and " +
			"may not lie over each other. A small dial wants few marks: under " +
			"4 cm of radius, four majors and two minors. shines lights the " +
			"marks, not the board: hang a lamp over the board for that. " +
			"To move the hand, say bare: true, give a mount at the dial's " +
			"middle, 2.4 mm before it, a joint with axis [0,0,-1], and hang " +
			"a thin limb of finish lamp on it, from its hub up y. The joint's " +
			"degrees are 270 times the share of the scale, less 135. A beat " +
			"of a degree or two makes it tremble. For a close-up, set a " +
			"turned ring of worn-brass round it and a low dome of " +
			"watch-glass in that. Example:\n" + DialExample,
		Params: []sassess.ParamSpec{
			number("radius", "m", .012, .60, .06, "6 cm reads from a chair"),
			number("major", "", .001, 1000, 1, "from one figure to the next"),
			number("minor", "", 1, 10, 2, "parts between two figures"),
			number("shines", "light", 0, 5, 1, "0 by day; 1 in a dim cabin"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "main", Summary: "read from every chair",
				Values: sassess.SpecValues{"radius": .085, "minor": 5}},
			{Name: "small", Summary: "one of a row",
				Values: sassess.SpecValues{"radius": .034, "minor": 2}},
		}}}
}
