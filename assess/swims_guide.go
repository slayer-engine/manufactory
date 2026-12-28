package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideSwims is the guide to whales and dolphins that swim along a way.
const GuideSwims = "swims"

// SwimsExample is a book of two dolphins: one that rides beside a boat, and
// one that comes by and leaps. A test reads it and finds nothing wrong.
const SwimsExample = `profiles:
  - kind: rider                       # a name of its own, asked for by species: rider
    of: common-dolphin                # its shape and marks; say only what differs
    length: 2.2
    self:
      dark: 1.1                       # its dark parts against the usual
      fin: {height: 1.1, lean: 1, nicks: [[.6, 1.0, .9]]}
      scars:
        - {side: right, from: [38, .25], to: [47, .45], lines: 4, wide: .1, gap: .55, pale: .6}
    swims:
      seed: 11                        # another seed for every animal
      water: [0, 0, 9.3]              # the scene goes with the boat, so the sea goes past
      path: [[0, 3.3, -.9, -8.3], [5, 3.6, -.8, -8.8], [10, 3.3, -.9, -8.4]]
      temper: {wander: .07, looks: 24}
      acts:
        - {act: ride, at: 0}
        - {act: breathe, at: 4.4}
      clear-of:
        - {name: the hull, from: [.9, .8, 8], to: [.3, .9, -5], radius: 1.6}
  - kind: leaper
    of: common-dolphin
    length: 1.95
    self: {dark: .9, tan: 1.15, fin: {height: .95}}
    swims:
      seed: 23
      water: [0, 0, 9.3]
      path: [[0, 9, -1.3, -8], [10, 9.4, -1.3, -9]]
      temper: {wander: .1, coasts: .3}
      acts:
        - {act: leap, at: 5, height: 1}
`

// swimsGuide teaches how an animal's swim is written: where it is, what it
// does there, and how it is not the next one.
func swimsGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideSwims,
		Summary: "A whale or dolphin that swims is a row in a book beside the " +
			"set: kind is its own name, of the species it is one of, and swims " +
			"where it goes and what it does. You say where and when. The rig " +
			"beats the tail, bends the body along its way, banks it in a turn " +
			"and lets it fall, so never write a beat or a bend. A path is " +
			"points of [second, x, height, z] in metres: y is up, x east and z " +
			"south, and level is the water's height, nought unless you say. Or " +
			"write from, and legs of for, speed, turn and depth: turn is " +
			"degrees a second to its left. Then lay acts on the way, each at " +
			"its second. breathe brings it up to blow and down again. leap " +
			"takes a height; keep the path itself under the water. ride is a " +
			"bow wave's push: it all but stops beating, spreads its flippers " +
			"and steers with small rolls. roll takes for and turn: 360 goes " +
			"round, 180 lies belly up a while and comes back. dive takes for " +
			"and depth, and gape opens the mouth. look turns its eyes: turn is " +
			"forward, up is up, in degrees, and narrow is how far it narrows " +
			"them, 0 to 1. It blinks by itself; blink asks for one more. When " +
			"the camera is close, have it look at what it is near, a little " +
			"before it turns its body there. Beside a boat, either let the " +
			"scene go with her and give the sea's speed as water, or let her " +
			"move and give each animal beside: {at, moves}, with its path told " +
			"from her. Dolphins swim at 2 to 4 metres a second, and none has " +
			"been measured over 11. One that rides at 9 cannot also overtake " +
			"by 3: to change places, give it time, and let the other one drop " +
			"back. In ten seconds let one or two come up to breathe, not all. " +
			"Make each one somebody: its own seed, length, fin, nicks, scars, " +
			"dark and tan, and its own temper: wander drifts it off its way, " +
			"looks leans it over to look, coasts lets it glide between beats. " +
			"No two do the same thing in the same second. Name what they must " +
			"not touch under clear-of, a bar with a radius. What went wrong " +
			"before: two animals crossing at one depth. Send one a body's " +
			"depth under the other. through-another says which two, when, and " +
			"how far to move. bends-too-far is a turn too tight for a back; " +
			"does-not-fall is a path drawn through the air. Look at eight " +
			"moments side by side: the head keeps quiet and the tail does the " +
			"work. Example:\n" + SwimsExample,
		Params: []sassess.ParamSpec{
			number("speed", "m/s", 0, 11, 3, "through the water: two is idling, "+
				"four is going somewhere, eight is all it has for a few seconds"),
			number("turn", "degrees a second", -180, 180, 40, "to its left; "+
				"over ninety only when it is slow"),
			number("leap-height", "metres", .2, 4, 1, "how far its middle rises; "+
				"one is a hop on the way, three is a show"),
			number("wander", "metres", 0, .5, .1, "off its way, slowly"),
			number("looks", "degrees", 0, 60, 20, "how far it leans to look"),
			number("coasts", "of its time", 0, 1, .3, "gliding between beats"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "travelling", Summary: "going somewhere, not hurried",
				Values: sassess.SpecValues{"speed": 3.5, "turn": 0,
					"leap-height": 1, "wander": .15, "looks": 8, "coasts": .25}},
			{Name: "riding", Summary: "held in a bow wave, looking about",
				Values: sassess.SpecValues{"speed": 9, "turn": 0,
					"leap-height": 1, "wander": .08, "looks": 25, "coasts": 0}},
			{Name: "playing", Summary: "slow, close and always turning",
				Values: sassess.SpecValues{"speed": 2, "turn": 60,
					"leap-height": 2, "wander": .2, "looks": 45, "coasts": .5}},
		}}}
}
