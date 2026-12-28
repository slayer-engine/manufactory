package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideWalks is the guide to animals on four legs that go along a way.
const GuideWalks = "walks"

// WalksExample is a book of two dogs that go through a door together: one goes
// ahead and sits, and one goes after her. A test reads it and finds nothing
// wrong.
const WalksExample = `profiles:
  - kind: first                       # a name of its own, asked for by species: first
    of: miniature-pinscher-black      # its body and marks; say only what differs
    walks:
      seed: 3                         # another seed for every animal
      from: {at: [0, 0, 0], heading: 0, speed: 0.95}
      legs:
        - {for: 3, speed: 0.95}       # a small dog's trot
        - {for: 1.5, speed: 0.9, turn: 50}
        - {for: 6, speed: 0}
      sills:
        - {name: door sill, from: [1.5, 0, 0.5], to: [1.5, 0, -0.5], high: 0.08, deep: 0.08}
      acts:
        - {act: look, at: 6, for: 1.5, turn: 40}
        - {act: sit, at: 7, for: 3}
      temper: {looks: 10, listens: 12}
  - kind: second
    of: miniature-pinscher-red
    walks:
      seed: 8
      after: {who: first, by: 0.25, gap: 0.45, beside: 0.05}
      sills:
        - {name: door sill, from: [1.5, 0, 0.5], to: [1.5, 0, -0.5], high: 0.08, deep: 0.08}
      acts:
        - {act: sniff, at: 7, for: 2}
        - {act: wag, at: 9}
      temper: {step: 1.06, looks: 14, listens: 18, wags: 8}
`

// CarefulExample is a dog that goes over a deep coaming one foot at a time. A
// test reads it and finds nothing wrong.
const CarefulExample = `profiles:
  - kind: careful-one
    of: miniature-pinscher-red
    walks:
      seed: 5
      from: {at: [0, 0, 0], heading: 0, speed: 0.12}
      legs: [{for: 17, speed: 0.12}]
      acts: [{act: careful, at: 0, for: 17}]
      steps:                            # toward is the heading that goes up
        - {name: on, from: [0.9, 0, 0.5], to: [0.9, 0, -0.5], toward: 0, high: 0.11}
        - {name: off, from: [1.09, 0, 0.5], to: [1.09, 0, -0.5], toward: 180, high: 0.11}
`

// carefulWords is what the guide says of floors that are not flat, and of the
// slow gait for them.
const carefulWords = "Where the floor goes up and stays up, write a step: from " +
	"and to are the ends of its edge, toward the heading that goes up it, high " +
	"how much, and over, for a slope and no edge, how long it is. Feet land on " +
	"the one floor or the other and never on the edge. A sill is for what is " +
	"thin, .08 deep or less, and is hopped at a walk or a trot. A coaming deep " +
	"enough to stand on is two steps, onto it and off. For those there is the " +
	"act careful: one foot in the air at a time, the body over the other three. " +
	"Give it a speed of .12, for at .18 a shin meets the edge, and .11 high at " +
	"the most; more than that wants a ramp or a lift. A floor that carries it is " +
	"a ride: from and to in seconds and by in metres, the same three numbers as " +
	"the clip of the lift it is in, and it must be standing by then. Example:\n" +
	CarefulExample

// walksGuide teaches how an animal's walk is written: where it goes, what it
// does there, how it is not the next one, and what the faults look like to
// somebody who cannot see them.
func walksGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideWalks,
		Summary: "A dog that goes somewhere is a row in a book beside the set: " +
			"kind is its own name, of the species it is one of, and walks where " +
			"it goes and what it does. You say where and when; the rig puts " +
			"down every foot and works each leg out from it, bends the back " +
			"round a corner and lets ears and tail follow. So never write a " +
			"step, a bounce or an ear. A way is one of three: a path of points " +
			"[second, x, height of the floor, z] in metres; or from, and legs of " +
			"for, speed and turn, turn being degrees a second to its left; or " +
			"after, for one who goes after another over the same ground: who, by " +
			"seconds, gap in metres, beside to the right. y is up, x east and z " +
			"south. The speed picks the gait: under .3 metres a second it " +
			"shuffles, at .55 a small dog walks, at .95 it trots, at 2.2 it " +
			"scampers and at 3.8 it runs. A stop is a " +
			"leg with speed: 0. It turns by walking, so a turn needs a speed. " +
			"For one to pass another, give both a path of its own. " +
			"What lies across the way is a sill, in both rows: feet go over it " +
			"and none lands on it. Then lay acts on the way. look turns the " +
			"head, ears first: turn is to its left, up is up, in degrees; listen " +
			"turns the ears alone; shake is a wave from head to rump, with its " +
			"eyes shut; wag takes how wide. It blinks by itself; blink asks for " +
			"one more. sit, lie, sniff and bow are its " +
			"breed's postures, for once it has stopped; without for, it stays " +
			"so. Getting up is the end of a sit. skid is for a corner taken too " +
			"fast on boards: all four feet stay down and slide, and turn is how " +
			"far its hips swing out to its right. collar, in the row, puts a " +
			"strap on the neck with a vial that swings by itself; the longer " +
			"the vial and the smaller clear, the more it knocks. " +
			"Things that give a drawing " +
			"away, each with what it is called here. foot-slides: a foot that is " +
			"down moves over the floor, as if on ice; its body has gone on " +
			"without it. foot-floats: it is down and not on the floor. " +
			"leg-too-short is why, most often: go slower there, or stop before " +
			"you sit. in-step: two dogs whose feet fall together are horses on a " +
			"carousel; give each its own seed and one of them temper: {step: " +
			"1.06}. through-another: widen the gap, or give beside. " +
			"turns-too-tight: take longer over the corner. A dog that never " +
			"looks about, or never stops moving once it has stopped, is a toy: " +
			"give looks and listens, and let one act end before the next. The " +
			"moments its claws touch are a list the maker gives, for whoever " +
			"makes their sound. Example:\n" + WalksExample + carefulWords,
		Params: []sassess.ParamSpec{
			number("speed", "m/s", 0, 6, .95, "over the floor: .55 walks, .95 "+
				"trots, 2.2 scampers, 3.8 runs, for a dog of .3 m"),
			number("turn", "degrees a second", -360, 360, 50, "to its left"),
			number("gap", "metres", 0, 10, .45, "behind the one ahead, withers "+
				"to withers, beyond the seconds of by"),
			number("step", "of the usual", .3, 3, 1.06, "quicker, shorter steps "+
				"at the same speed"),
			number("wander", "metres", 0, .5, .03, "off its way, slowly"),
			number("looks", "degrees", 0, 60, 12, "how far its head turns by "+
				"itself now and then"),
			number("listens", "degrees", 0, 60, 15, "and each ear"),
			number("wags", "degrees", 0, 60, 8, "how wide its tail goes when it "+
				"is only going along"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "going-ahead", Summary: "knows where it is going",
				Values: sassess.SpecValues{"speed": .95, "turn": 50, "gap": .45,
					"step": 1.0, "wander": 0.0, "looks": 10, "listens": 12,
					"wags": 4}},
			{Name: "tagging-along", Summary: "behind, and into everything",
				Values: sassess.SpecValues{"speed": .95, "turn": 50, "gap": .45,
					"step": 1.06, "wander": .04, "looks": 18, "listens": 18,
					"wags": 10}},
		}},
		Usual: []Usual{
			{"turn", -90, 90, 50, "at a trot; tighter wants a walk"},
			{"step", .85, 1.2, 1.06, "far from one and it minces, or wades"},
			{"looks", 4, 30, 12, "none is a toy, and more is a dog afraid"},
			{"listens", 4, 35, 15, "ears that never move are cut from card"},
		},
	}
}
