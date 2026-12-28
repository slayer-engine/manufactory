package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideSail is the guide to sails: where their corners go, how full they are
// and how they are cut.
const GuideSail = "sail"

// SailExample is a small sloop's mast, boom and forestay with a mainsail and
// a jib set on them. A test builds it and finds nothing floating.
const SailExample = `version: 1
name: example
paint: [0.05,0.05,0.05]
trim: [0.05,0.05,0.05]
# x is out to starboard, y up, z aft. The wind is on the starboard side, so
# everything blows to port, where x is under nought.
parts:
  - {name: mast, shape: beam, finish: metal, radius: 0.08, points: [[0,0,0],[0,12,0]]}
  - {name: boom, shape: beam, finish: metal, radius: 0.06, points: [[0,1.3,0],[-0.42,1.4,4.2]]}
  - {name: forestay, shape: beam, finish: metal, radius: 0.006, points: [[0,0.1,-3.4],[0,9.6,0]]}
  - name: main
    shape: sail
    sail:
      tack: [0,1.4,0.10]        # just aft of the mast, just above the boom
      clew: [-0.41,1.5,4.05]    # on the boom, short of its end
      head: [0,11.7,0.10]
      lee: port
      draft: [0.04,0.11,0.07]   # foot, middle, head
      twist-deg: 9
      roach: 0.35
      cut: cross
      panel: 0.75
      battens: [{up: 0.2, long: 0.9}, {up: 0.4, long: 0.9}, {up: 0.6, long: 0.8}, {up: 0.8, long: 0.6}]
      slides: 0.7
      rope: 0.008
      board: 0.16
      patch: 0.5
      cloth: [0.80,0.77,0.68]
  - name: jib
    shape: sail
    sail:
      tack: [0,0.4,-3.29]       # on the stay: a share of the way up it
      clew: [-0.55,1.0,-0.35]
      head: [0,8.6,-0.36]
      lee: port
      draft: [0.08,0.12,0.09]
      draft-at: 0.36
      twist-deg: 13
      sag: 0.06
      roach: -0.12              # a jib's leech is hollow
      cut: mitre
      panel: 0.75
      slides: 0.7
      patch: 0.4
      cloth: [0.80,0.77,0.68]
`

// sailGuide teaches a sail: corners first, then its shape, then its cloths.
func sailGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideSail,
		Summary: "A sail is its corners. Each is a place on the boat, [out, " +
			"up, along] with along growing aft, and each must be a place " +
			"where something holds it: the tack and head on the mast or on " +
			"a stay, the clew on the boom or at the end of a sheet. For a " +
			"place on a stay, take the same share of the way along it for " +
			"all three numbers. Say lee, the side away from the wind, and " +
			"put the clew on that side too: a sail with its clew on the " +
			"middle line looks like a board. Never make one from a box, a " +
			"foil or a body: they have two skins and no belly. " +
			"Draft is how full it is, foot, middle and head. Under .06 in " +
			"the middle it is a wall, and over .16 a bag. The foot of a main " +
			"laced to a boom is flat, .03 to .05. Twist lets the top fall " +
			"off to leeward and is what makes a sail look alive: none looks " +
			"like tin. Reef nothing and wrinkle nothing yourself: the " +
			"scallops at the slides, the fullness of each cloth and the " +
			"creases from the corners come by themselves. " +
			"Cloths run square to the leech, so their seams slope down " +
			"toward the luff. Old jibs were mitred: from about 1900 to 1960 " +
			"say cut: mitre. For a sail with four corners give its peak: " +
			"the after end of a square top, or, for a quadrilateral jib, " +
			"the upper clew, with square-to: head since its long after edge " +
			"is then its head. A racing sail since about 1990 is cut: " +
			"moulded, grey or black, with yarns. " +
			"Two sails must not touch: keep each clew further to leeward " +
			"than the belly of the sail behind it. A sail does not go " +
			"through a shroud or a spreader: look from ahead. " +
			"Cotton is cream and not white, .80 .77 .68; white in the sun " +
			"has no shape left in it. Example:\n" + SailExample,
		Params: []sassess.ParamSpec{
			number("draft", "of the width", 0, .3, .11,
				"how deep, at the foot, the middle and the head"),
			number("draft-at", "of the width", .25, .5, .42,
				"where it is deepest, from the luff; .36 for a jib"),
			number("twist-deg", "deg", -60, 60, 9,
				"how far the top falls off to leeward"),
			number("sag", "m", 0, 100, .06,
				"how far a jib's stay bows; a two hundredth of its length"),
			number("roach", "m", -100, 100, .35,
				"how far the leech stands out; under nought is hollow"),
			number("foot-round", "m", -100, 100, 0,
				"how far a loose foot hangs"),
			number("panel", "m", .1, 100, .9,
				"how wide one cloth is"),
			number("lit", "of its colour", 0, 1, 0,
				"sun through the cloth, when the lee side is what is seen"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "cotton-main", Summary: "a mainsail of the thirties, close " +
				"hauled: narrow cloths, short battens, little roach",
				Values: sassess.SpecValues{"twist-deg": 8.0, "panel": .5}},
			{Name: "jib", Summary: "on a stay: fuller further forward, more " +
				"twist, a hollow leech", Values: sassess.SpecValues{
				"draft-at": .36, "twist-deg": 13.0}},
			{Name: "moulded", Summary: "a racing sail of today: flat, smooth " +
				"and grey", Values: sassess.SpecValues{"twist-deg": 14.0,
				"draft-at": .44}},
		}},
		Usual: []Usual{
			{"twist-deg", 3, 25, 9, "close hauled; a run has more"},
			{"panel", .3, 1.6, .9, "looms are no wider"},
			{"lit", 0, .12, .05, "more, and the sail shines at night"},
		}}
}
