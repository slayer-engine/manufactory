package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideCoachwork is the guide to a car's body, its openings and its glass.
const GuideCoachwork = "coachwork"

// CoachworkExample is a small coupe made of rails, openings and traces. A
// test builds it and finds nothing buried or floating.
const CoachworkExample = `version: 1
name: example
paint: [0.3,0.05,0.04]
trim: [0.02,0.02,0.02]
# facts: length 3.9, width 1.66, height 1.3, wheelbase 2.3
parts:
  - name: body/shell
    shape: body
    finish: lacquer
    rails:                 # each point is [along, out, up], nose to tail
      - {name: top, points: [[-1.95,0,0.50],[-1.15,0,0.74],[-0.55,0,0.86],[-0.1,0,1.26],[0.2,0,1.30],[0.6,0,1.24],[1.35,0,0.88],[1.95,0,0.72]]}
      - {name: mid, points: [[-1.95,0.12,0.498],[-1.15,0.21,0.738],[-0.55,0.26,0.86],[-0.1,0.23,1.253],[0.2,0.24,1.293],[0.6,0.225,1.23],[1.35,0.21,0.878],[1.95,0.19,0.718]]}   # half way out, a quarter of the way down
      - {name: roof-edge, points: [[-1.95,0.24,0.49],[-1.15,0.42,0.73],[-0.55,0.52,0.86],[-0.1,0.46,1.23],[0.2,0.48,1.27],[0.6,0.45,1.20],[1.35,0.42,0.87],[1.95,0.38,0.71]]}
      - {name: gutter, points: [[-1.95,0.32,0.48],[-1.15,0.52,0.74],[-0.55,0.59,0.86],[-0.1,0.53,1.18],[0.2,0.55,1.21],[0.6,0.52,1.14],[1.35,0.52,0.87],[1.95,0.46,0.69]]}
      - {name: belt, points: [[-1.95,0.38,0.46],[-1.55,0.60,0.70],[-1.15,0.64,0.78],[-0.55,0.68,0.86],[0.6,0.68,0.87],[1.15,0.68,0.85],[1.95,0.54,0.66]]}
      - {name: waist, points: [[-1.95,0.42,0.40],[-1.75,0.68,0.46],[-1.15,0.80,0.55],[-0.3,0.77,0.58],[0.4,0.78,0.58],[1.15,0.83,0.58],[1.75,0.74,0.54],[1.95,0.58,0.50]]}
      - {name: sill, points: [[-1.95,0.385,0.32],[-1.75,0.645,0.24],[-1.15,0.763,0.20],[1.15,0.782,0.20],[1.95,0.505,0.34]]}   # a corner is two rails, 2 to 3 cm apart
      - {name: under, points: [[-1.95,0.36,0.298],[-1.75,0.62,0.217],[-1.15,0.74,0.18],[1.15,0.76,0.18],[1.95,0.48,0.319]]}
      - {name: floor, points: [[-1.95,0.342,0.297],[-1.75,0.589,0.215],[-1.15,0.703,0.18],[1.15,0.722,0.18],[1.95,0.456,0.318]]}   # and a third, to hold a wide floor level
      - {name: belly, points: [[-1.95,0,0.28],[-1.75,0,0.18],[1.75,0,0.18],[1.95,0,0.30]]}
    openings:              # beyond: leave the floor alone
      - {view: side, oval: [-1.15,0.31,0.34,0.34], beyond: 0.45, mirror: true, lip: 0.04}
      - {view: side, oval: [1.15,0.31,0.34,0.34], beyond: 0.45, mirror: true, lip: 0.04}
  - name: glass/side
    shape: trace           # the skin itself, inside a line drawn on a view
    finish: window-glass
    mirror: true
    trace: {part: body/shell, view: side, outline: [[-0.42,0.90],[-0.08,1.15],[0.2,1.19],[0.55,1.12],[0.9,0.91]], curve: true, round: 0.03, out: 0.002, deep: 0.01}
  - name: line/door
    shape: trace
    finish: dark
    mirror: true
    trace: {part: body/shell, view: side, line: [[-0.5,0.85],[-0.5,0.27],[0.45,0.27],[0.45,0.86]], round: 0.06, out: 0.001, deep: 0.005}
  - {name: wheel/front, shape: wheel, at: [0.71,0.30,-1.15], size: [0.30,0.19,0], count: 5, mirror: true}
  - {name: wheel/rear, shape: wheel, at: [0.72,0.30,1.15], size: [0.30,0.19,0], count: 5, mirror: true}
`

// coachworkGuide teaches a car: its lines first, then what is cut in it,
// then what is laid on it.
func coachworkGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideCoachwork,
		Summary: "A car is not a tube and not a pile of boxes: it is one " +
			"skin run through a few lines. Name the lines a person would " +
			"draw, the middle of the top first, then round the starboard " +
			"side to the middle of the belly: roof edge, gutter, belt, " +
			"waist, sill. Each is a rail of a body, with points [along, " +
			"out, up] from nose to tail. Every rail begins and ends at the " +
			"same place along; put points only where the line turns. The " +
			"order never changes, so a line that is the roof edge in the " +
			"middle is a line of the bonnet in front. Set the top rail from " +
			"the side view and the waist from the plan, and draw it before " +
			"anything else. Between the middle of the roof and its edge put a " +
			"rail half way out and a quarter of the way down, or the roof " +
			"grows two humps. A tight turn, as from roof to glass, needs a " +
			"rail at each side of it, or the skin bulges to get round; a " +
			"corner, as under a sill or a bumper, is two rails 2 to 3 cm " +
			"apart, and a third 4 cm on if what follows is wide and flat, or " +
			"it sags. " +
			"edge: true is a knife edge: keep it for what is not " +
			"painted metal. Two rails must never cross. From the side, the " +
			"bonnet and the front wing each fall to the bumper in one " +
			"curve: give them four or five points over the last half metre, " +
			"each step down steeper than the one before, and no step " +
			"straight down until under the lamp. A tail leans: its top is " +
			"further aft or further forward than its foot, never the same. " +
			"A wing that grows out of the rear wings is met by them: raise " +
			"the rail under each of its ends over the last 40 cm, until it " +
			"runs into the wing at the wing's own height and slope. Wheel " +
			"arches, lamps and " +
			"intakes are openings: an outline on a flat view, with a lip " +
			"turned in and something dark or bright set behind. Glass, " +
			"lids, lenses and shut lines are shape: trace: the skin inside " +
			"an outline drawn on the side, front, rear or top. Draw the " +
			"outline as the photograph shows it from there; it finds the " +
			"skin, and it always fits. A window has curved sides and rounded " +
			"corners: say curve: true and round together, and space its " +
			"points about evenly; an outline of straight sides looks cut " +
			"with scissors. A shut line is a trace with line, " +
			"4 to 5 mm wide, dark, a millimetre out. out under nought sets " +
			"glass back in its opening. A skin that is nearly edge on in a " +
			"view is stretched: trace it from the view it faces. A frame " +
			"that goes round where the skin turns away tears if it is a " +
			"strip: give the line a rod, a radius, in place of deep and " +
			"wide. Two traces " +
			"that lie over each other want half a millimetre between them. " +
			"Two curved bodies may be one hoop or handle: a rail body whose " +
			"rails go over, down a leg, back up its inside and along " +
			"underneath. A line must not " +
			"cross or double back on itself: make it two. Keep deep under 2 cm where the skin " +
			"turns tightly, and put a flat box behind a deep hole. " +
			"Example:\n" + CoachworkExample,
		Params: []sassess.ParamSpec{
			number("lip", "m", 0, 1, .04, "how far an arch's edge turns in"),
			number("wide", "m", .001, .1, .0045, "a shut line"),
			number("out", "m", -1, 1, .002, "how far a trace stands off the "+
				"skin; under nought is set in"),
			number("deep", "m", .001, 1, .01, "how thick a trace is"),
			number("round", "m", 0, 1, .03, "the radius of an outline's "+
				"corners; with curve: true, of those that turn past 40 degrees"),
			number("beyond", "m", 0, 10, .45, "an opening cuts no skin nearer "+
				"the middle than this"),
			number("reach", "m", 0, 100, 1, "how far behind the nearest skin "+
				"in the outline more of it counts"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "wheel-arch", Summary: "an oval on the side view, 3 to 5 " +
				"cm bigger than the tyre", Values: sassess.SpecValues{
				"lip": .04, "beyond": .45}},
			{Name: "shut-line", Summary: "dark, thin, just proud",
				Values: sassess.SpecValues{"wide": .0045, "out": .001,
					"deep": .005}},
			{Name: "window", Summary: "glass flush in the skin",
				Values: sassess.SpecValues{"out": .002, "deep": .01,
					"round": .03}},
		}}}
}
