package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideSpinnaker is the guide to sails flown free: the corners, how much
// cloth, and what must keep clear of them.
const GuideSpinnaker = "spinnaker"

// SpinnakerExample is a small sloop running before the wind, with a
// spinnaker on its pole and the guy and the sheet that hold it. A test builds
// it and finds nothing floating, and nothing through the sail.
const SpinnakerExample = `version: 1
name: example
paint: [0.05,0.05,0.05]
trim: [0.05,0.05,0.05]
# x is out to starboard, y up, z aft. The wind is from astern, a little on the
# starboard side: the pole goes out to starboard, and the main boom to port.
parts:
  - {name: mast, shape: beam, finish: metal, radius: 0.08, points: [[0,0,0],[0,12,0]]}
  - {name: forestay, shape: beam, finish: metal, radius: 0.006, points: [[0,0.1,-3.4],[0,9.6,0]]}
  # as long as the forestay is ahead of the mast, and square to the wind
  - {name: pole, shape: beam, finish: metal, radius: 0.04, points: [[0,1.7,-0.08],[3.0,1.9,-1.9]]}
  - name: spinnaker
    shape: sail
    sail:
      tack: [3.0,1.9,-1.9]       # at the end of the pole
      clew: [-1.3,1.9,-3.7]      # as high as the tack, and out past the stay
      head: [0,9.5,-0.25]        # just ahead of the forestay
      lee: ahead
      flown: {sort: symmetric, area: 42}
      cut: cross
      panel: 0.6
      patch: 0.7
      lit: 0.12
      cloth: [0.64,0.63,0.59]
  # the guy holds the pole back, and the sheet holds the clew
  - {name: guy, shape: beam, finish: rubber, radius: 0.008, points: [[3.0,1.9,-1.9],[1.2,0.7,3.4]]}
  - {name: sheet, shape: beam, finish: rubber, radius: 0.008, points: [[-1.3,1.9,-3.7],[-1.2,0.7,3.4]]}
`

// spinnakerGuide teaches a sail that nothing holds but its three corners.
func spinnakerGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideSpinnaker,
		Summary: "A spinnaker is a sail with flown. Give it three corners, its " +
			"sort and its area, and it works out the rest: how wide it is, " +
			"where it is widest, how deep, and how its cloths run. The table " +
			"of the vehicle then says what it chose; read that line, and move " +
			"a corner if it is not what you want. If the area does not fit the " +
			"corners it says what would. " +
			"Two sorts. A symmetric one goes on a pole, and is for running: " +
			"its tack is the end of the pole, on the windward side, and its " +
			"clew is as high as its tack, on the other. The pole is as long as " +
			"the forestay's foot is ahead of the mast, and stands square to " +
			"the wind. An asymmetric one has no pole: its tack is on a sprit " +
			"ahead of the bow, on the middle line, and its clew is well aft " +
			"and to leeward. Say lee: ahead for the first, and port or " +
			"starboard for the second. " +
			"The foot of a symmetric one is narrow, tack to clew about 1.3 " +
			"times the pole, for the sail is widest at the shoulders and not " +
			"at the foot. Its area is about one and a half times the luff " +
			"times the pole, more than the mainsail. If the table says it is " +
			"widest at 0 of the way up, bring the clew in or give it more. " +
			"Head just ahead of the stay, and never behind it. The whole sail " +
			"flies ahead of the forestay: it blows ahead of the line between " +
			"its edges by full times its width, so set the tack and clew far " +
			"enough forward. The jib is dropped when it is set. " +
			"What else belongs in the picture: the guy, from the pole's end " +
			"aft, outside the shrouds, to the quarter; a sheet from the clew, " +
			"outside the shrouds, to the lee quarter; a lift and a downhaul " +
			"to the pole; the main boom squared out on the other side; the " +
			"backstay taut; and less heel than on the wind. Put it all in a " +
			"pose, which drops the jib and swings the boom. " +
			"Cross cut is right before about 1960; after it, cut: radial, " +
			"with a crown of another colour if you like. " +
			"The sun behind it is half its beauty. A set of slayer's lets " +
			"light through by the names of the cloths, spinnaker* and " +
			"doubled spinnaker*, and then the seams go dark against the " +
			"light by themselves. Cloth and what it lets through come to " +
			"under one: with .3 let through, no cloth is over .65. lit is a " +
			"glow that stands in where a set says nothing, .12 or so: it " +
			"does not know where the sun is, lights both sides the same, " +
			"and still shines at night. Example:\n" + SpinnakerExample,
		Params: []sassess.ParamSpec{
			number("area", "m2", .1, 10000, 42, "how much cloth is in it"),
			number("full", "of the width", .1, .5, .3,
				"how deep each level is; .25 for an asymmetric one"),
			number("skirt", "of the foot", 0, .25, .06,
				"how far the foot hangs under its corners"),
			number("crown-down", "of the height", 0, 1, .42,
				"how far down the top's colour goes"),
			number("lit", "of its colour", 0, 1, .12,
				"sun through the cloth, when the shaded side is what is seen"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "symmetric", Summary: "on a pole, for running: round, with " +
				"wide shoulders", Values: sassess.SpecValues{"full": .3}},
			{Name: "asymmetric", Summary: "tacked to a sprit, for reaching: " +
				"flatter, and deepest toward its luff",
				Values: sassess.SpecValues{"full": .25, "skirt": .05}},
		}},
		Usual: []Usual{
			{"full", .16, .4, .3, "flatter, and it would fall in on itself"},
			{"skirt", .02, .12, .06, "more drags on the deck"},
			{"lit", 0, .25, .12, "more, and it is a lantern"},
		}}
}
