package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideYacht is the guide to a sailing hull: its rails, its paint, its deck
// and how it heels.
const GuideYacht = "yacht"

// YachtExample is a small keel boat with a painted bottom and a laid deck,
// heeled. A test builds it and finds nothing buried or floating.
const YachtExample = `version: 1
name: example
paint: [0.02,0.05,0.12]
trim: [0.6,0.6,0.58]
# x is out to starboard, y up from the water, z aft; z 0 is halfway along.
root: ship                 # all of it hangs on ship, and heels with it
turns: {ship: 12}          # over nought is to port
base-pose: sailing
poses:
  upright: {turns: {ship: 0}}
mounts:
  ship: {at: [0,0,0], joint: {axis: [0,0,1], least: -40, most: 40}}
parts:
  - name: hull
    shape: body
    finish: lacquer
    rails:                 # [along, out, up], all with the keel's stations
      - {name: middle, points: [[-5,0,0.98],[-3.5,0,0.88],[-1.5,0,0.78],[0,0,0.74],[1.5,0,0.72],[3.5,0,0.74],[5,0,0.78]]}
      - {name: deck-edge, edge: true, points: [[-5,0.06,1.0],[-3.5,0.75,0.89],[-1.5,1.32,0.79],[0,1.45,0.75],[1.5,1.40,0.73],[3.5,1.08,0.75],[5,0.62,0.79]]}
      - {name: side, points: [[-5,0.05,0.90],[-3.5,0.62,0.45],[-1.5,1.28,0.30],[0,1.46,0.26],[1.5,1.40,0.27],[3.5,1.00,0.40],[5,0.50,0.66]]}
      - {name: bilge, points: [[-5,0.03,0.80],[-3.5,0.32,0.12],[-1.5,0.80,-0.15],[0,0.98,-0.22],[1.5,0.90,-0.20],[3.5,0.55,0.12],[5,0.25,0.58]]}
      - {name: garboard, points: [[-5,0.015,0.74],[-3.5,0.08,-0.10],[-1.5,0.20,-0.62],[0,0.24,-0.85],[1.5,0.20,-0.85],[3.5,0.12,0.02],[5,0.08,0.545]]}
      - {name: keel, points: [[-5,0,0.72],[-3.5,0,-0.15],[-1.5,0,-1.0],[0,0,-1.45],[1.5,0,-1.52],[3.5,0,-0.02],[5,0,0.54]]}
    coats:                 # the highest first; each is a line on the side view
      - {below: [[-4,0.16],[0,0.08],[4,0.14]], colour: [0.8,0.8,0.76], gloss: 0.6}
      - {below: [[-4,0.06],[0,0.0],[4,0.05]], colour: [0.12,0.02,0.015], gloss: 0.15}
  - name: deck
    shape: laid-deck
    seed: 4
    laid:
      part: hull
      rail: deck-edge
      ends: [-4.95,4.98]
      plank: 0.055
      seam: 0.005
      covering: 0.10
      king: 0.12
      camber: 0.05
      lift: 0.01
      toe: [0.05,0.035]
      wells: [[1.6,3.2,0.45]]
      wood: [0.60,0.425,0.25]
      trim: [0.20,0.075,0.030]
`

// yachtGuide teaches a sailing hull, from its keel's line to its deck.
func yachtGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideYacht,
		Summary: "A yacht is known by three lines: the sheer, one long hollow " +
			"along the edge of the deck, lowest a little aft of the middle; " +
			"the keel, in profile; and the deck's edge from above. Write " +
			"those by number and look at the side, the front and the top of " +
			"them before anything else. An old one is long in the air at " +
			"both ends: the waterline is two thirds of the length. " +
			"Make the hull a body of rails, middle, deck-edge with edge: true, " +
			"then down the side to the keel. Give every rail under the " +
			"water a point at each station the keel has one. With fewer, " +
			"the two sides cross where the keel turns sharply, and the hull " +
			"is refused: two faces run an edge the same way. " +
			"The deck: laid-deck lies on the hull by the name of its rail, and " +
			"has no place of its own. Keep the hull's own middle rail level " +
			"with the edge, since the camber is the deck's. A cockpit is a " +
			"well in the deck and an opening of the same size, seen from " +
			"above, in the hull. " +
			"Paint: coats are lines on the side view. The white boot top is " +
			"above the water, not on it, and sweeps up a hand's breadth " +
			"toward each end; level, it looks as if it droops. " +
			"A line drawn on the side with trace needs reach: 4 or so, since " +
			"a hull is much further off at its ends than amidships. " +
			"Heel is the root's turn, so the numbers stay upright. A racing " +
			"yacht close hauled heels 15 to 20 degrees, and off the wind 5. " +
			"Two boats in one wind lean the same way. To put her on the " +
			"other tack write tacks: {written: starboard, across: [sail, " +
			"sheet]}, with the side the wind is over as you wrote her and " +
			"the parts that change sides, and a pose with tack: port. " +
			"Never mirror her, or her letters read backwards. " +
			"What assess says that is not so: daylight, right through a hull " +
			"that has a cockpit. Example:\n" + YachtExample,
		Params: []sassess.ParamSpec{
			number("heel", "deg", -40, 40, 17, "the root's turn, to leeward"),
			number("plank", "m", .01, 1, .06, "how wide a deck plank is"),
			number("seam", "m", .001, .1, .005, "the caulking between two"),
			number("covering", "m", .01, 2, .2, "the board along the edge"),
			number("camber", "m", 0, 1, .1,
				"how much higher the middle of the deck is than its edge"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "close-hauled", Summary: "heeled, all she will carry set",
				Values: sassess.SpecValues{"heel": 17.0}},
			{Name: "running", Summary: "off the wind, nearly upright, under a " +
				"spinnaker", Values: sassess.SpecValues{"heel": 5.0}},
		}},
		Usual: []Usual{
			{"heel", 0, 25, 17, "more, and her rail is under"},
			{"plank", .04, .12, .06, "wider is a jetty"},
			{"seam", .003, .008, .005, "wider is a grille"},
		}}
}
