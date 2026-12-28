package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideLeadedWing is the guide to a leaded wing, and GuideCarapace to the domed
// shell that covers one.
const (
	GuideLeadedWing = "leaded-wing"
	GuideCarapace   = "carapace"
)

// LeadedWingExample is a small leaded wing. A test builds it.
const LeadedWingExample = `version: 1
name: example
paint: [0.01,0.01,0.01]
trim: [0.1,0.1,0.1]
parts:
  - name: wing/glass
    shape: leaded-wing
    finish: old-brass      # of the veins; the lead is always dark
    mirror: true
    at: [0.3,1,0]          # the hinge
    seed: 3
    leaded-wing:
      thick: 0.008
      lead: 0.012
      milk: 0.05
      vary: 0.5
      margin: [0.02,0.06,0.42]
      front: [[0.95,0.42,0.04],[0.42,0.04,0.34],[0.02,0.42,0.60]]  # root to tip
      back: [[0.98,0.72,0.20],[0.55,0.20,0.55],[0.30,0.80,0.66]]
      cuts: [{along: 6, rows: 1},{along: 7, rows: 2}]  # one less than the veins
      veins:               # front edge first; [out, up, aft] from root to rim
        - {name: costa, wide: 0.04, points: [[0,0,-0.06],[1,0,-0.15],[1.9,0,-0.02]]}
        - {name: media, wide: 0.03, points: [[0,0,0],[1,0.02,0.15],[2,0,0.30]]}
        - {name: back-edge, wide: 0.02, points: [[0,0,0.08],[0.7,0,0.45],[1.4,0,0.70]]}
`

// CarapaceExample is one wing case. A test builds it.
const CarapaceExample = `version: 1
name: example
paint: [0.01,0.01,0.01]
trim: [0.1,0.1,0.1]
parts:
  - name: case/shell
    shape: carapace
    finish: lacquer
    mirror: true
    carapace:
      full: 2.4
      thick: 0.05
      ribs: 5
      deep: 0.012
      lining: copper
      metal: old-brass
      bead: 0.02
      stud: 0.012
      apart: 0.14
      stations:            # [z, inner x, outer x, crown y, edge y]
        - [0,0.01,0.7,0.6,0.2]
        - [0.3,0.01,1.1,0.8,0]
        - [1.5,0.01,1.2,0.8,-0.1]
        - [2.4,0.01,0.8,0.4,-0.2]
        - [2.7,0.03,0.3,0,-0.2]
      inlay:               # shares of the way along, and out from the middle
        - {points: [[0.1,0.3],[0.3,0.5],[0.6,0.4]], wide: 0.02, curl: [1.4,-1.4], round: 0.09}
`

// leadedWingGuide teaches a leaded wing.
func leadedWingGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideLeadedWing,
		Summary: "A leaded wing is its long veins and the glass between them. " +
			"Take the veins from a drawing of a real wing, never from memory " +
			"of a leaf: they leave the root close together, run nearly " +
			"straight for half the wing, and part toward the rim. Write the " +
			"front edge first and the back edge last, each from the hinge " +
			"out, and end each at the rim; the rim is drawn through their " +
			"ends, so space the ends evenly round the tip and never let two " +
			"veins cross. The band along the front edge is narrow with long " +
			"pieces, one row; the bands behind get wider, with two or three " +
			"rows, which make six-sided pieces. Raise every second vein 1 or 2 " +
			"cm, as an insect's are, and the pieces catch the light apart. " +
			"front and back are how much red, green and blue gets through, " +
			"root to tip. Keep one or two of the three under 0.1 or the wing " +
			"looks like sweets in milk: pale glass washes out against a bright " +
			"sky. Change the hue along the wing by neighbours, not round the " +
			"whole wheel. The glass has no light of its own: it shows its " +
			"colours with something bright behind it, and grey with the sun " +
			"behind you, so put the sun or a bright sky beyond the wing. It " +
			"throws its colours on a pale floor. " +
			"Example:\n" + LeadedWingExample,
		Params: []sassess.ParamSpec{
			number("thick", "m", .002, .05, .008, "the glass"),
			number("lead", "m", .003, .05, .014, "about 1 part in 25 of a piece"),
			number("milk", "share", 0, .99, .05, "opal: over 0.15 goes chalky"),
			number("vary", "share", 0, 1, .55, "how unlike its neighbour a piece is"),
			number("mark-at", "share", 0, 1, .8, "where the wasp's dark cell is "+
				"on the front edge; 0 leaves it out"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "church", Summary: "deep colours, heavy lead",
				Values: sassess.SpecValues{"milk": .03, "lead": .016}},
			{Name: "opal", Summary: "a table lamp's glass, softer",
				Values: sassess.SpecValues{"milk": .14, "lead": .010}},
		}}}
}

// carapaceGuide teaches a beetle's domed shell.
func carapaceGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideCarapace,
		Summary: "A carapace is half of a beetle's back, hollow beneath; mirror " +
			"it for the other half. Each station is [z, inner x, outer x, " +
			"crown y, edge y]: the crown is its height at the middle line and " +
			"the edge its height at the rim. Put the widest station a third " +
			"of the way back. At the tail bring the last four stations close " +
			"together, 0.6, 0.3 and 0.1 of the length apart, with the outer x " +
			"falling faster each time, or it ends square like a box. Make the " +
			"first station narrow too, or the shoulder is a cut pipe. Leave 5 " +
			"mm to the middle line on a case that opens, and nought on a " +
			"shield that does not. What goes under it needs its own room: at " +
			"every station keep the crown the thickness of the shell, and 5 cm " +
			"more, over what lies there. For one that opens put its hinge at " +
			"nought, on the shoulder a third of its width in from the rim, " +
			"and write the stations from there. ribs are hollows; studs stand " +
			"in them. An inlay's curl is in turns, and its two ends look " +
			"right curling opposite ways. Metal shows best as old-brass; " +
			"polished-brass goes white under a pale sky. " +
			"Example:\n" + CarapaceExample,
		Params: []sassess.ParamSpec{
			number("full", "", 1.2, 8, 2.4, "2 is round, 3 is a loaf"),
			number("thick", "m", .005, .5, .05, "thick enough to see at the rim"),
			number("deep", "m", 0, .25, .012, "how deep a rib's hollow is"),
			number("bead", "m", 0, .5, .02, "the bar round the rim"),
			number("apart", "m", 0, 5, .14, "from one stud to the next"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "wing-case", Summary: "ribbed and studded",
				Values: sassess.SpecValues{"full": 2.4, "deep": .014}},
			{Name: "shield", Summary: "smooth, before the cases",
				Values: sassess.SpecValues{"full": 2.5, "deep": 0.0}},
		}}}
}
