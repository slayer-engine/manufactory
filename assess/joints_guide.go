package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideJoints is the guide to what moves: hinges, slides, poses and clips.
const GuideJoints = "joints"

// JointsExample is a small made-up flying thing that opens its cases, folds
// its legs and beats its wings. A test builds it and finds nothing wrong.
const JointsExample = `version: 1
name: example
paint: [0.03,0.03,0.05]
trim: [0.75,0.28,0.04]
mounts:
  thorax: {at: [0,0.75,0]}
  # mirror gives each a port twin, and one to all that hangs on it
  case/hinge: {on: thorax, at: [0.1,0.34,-0.2], mirror: true, joint: {axis: [0,0,1], least: 0, most: 110}}
  wing/root: {on: thorax, at: [0.30,0.20,-0.1], mirror: true, joint: {axis: [0,0,1], least: -35, most: 60}}
  wing/blade: {on: wing/root, at: [0.15,0,0], joint: {axis: [1,0,0], least: -25, most: 50}}
  leg/hip: {on: thorax, at: [0.28,-0.12,0.1], mirror: true, joint: {axis: [0,0,1], least: -80, most: 40}}
  leg/knee: {on: leg/hip, at: [0.55,0,0], joint: {axis: [0,0,1], least: -130, most: 0}}
turns: {leg/hip: 20, leg/knee: -110}      # standing
readings:                                 # numbers that change, for lamps, embers and dials
  breath: {least: 0, most: 1.5, rest: 1}
clip: take-off
clips:
  take-off:
    keys:                                 # the case is open before the wing beats
      - at: {value: 0, unit: s}
      - at: {value: 0.6, unit: s}
        turns: {case/hinge: 100, leg/hip: -60, leg/knee: -60}
    beats:
      breath: {rate-hz: 0.2, shakes: 0.3} # a third dimmer and brighter, for ever
      wing/root: {rate-hz: 2, sweep: [-25,45], begins: {value: 0.6, unit: s}, grows: {value: 0.4, unit: s}}
      wing/blade: {follows: wing/root, twist: [-8,35]}   # nose down as it falls, up as it rises
lamps:                                    # each goes with its mount, as its glass does
  - {name: nose, mount: thorax, at: [0,0,-0.85], aim: [0,-0.4,-1], arc: 50, soft: 10, kelvin: 2700, strength: 3, follows: breath}
  - {name: wing-tip, mount: wing/blade, at: [1.12,0,0.05], aim: [0,-1,0], arc: 90, soft: 20, kelvin: 2700, strength: 1.5, beyond: 0.08}
  - {name: port-wing-tip, mount: port/wing/blade, at: [-1.12,0,0.05], aim: [0,-1,0], arc: 90, soft: 20, kelvin: 2700, strength: 1.5, beyond: 0.08}
parts:
  - {name: thorax, shape: body, mount: thorax, finish: lacquer, sections: [[-0.8,0.12,-0.12,0.12],[-0.45,0.32,-0.32,0.32],[0,0.36,-0.36,0.36],[0.5,0.26,-0.26,0.26],[0.9,0.06,-0.06,0.06]], ends: [round, round]}
  - {name: case, shape: foil, mount: case/hinge, mirror: true, finish: lacquer, sections: [[-0.03,-0.01,-0.3,0.7,0.03],[0.25,0.0,-0.32,0.85,0.03],[0.5,-0.05,-0.2,0.6,0.015]]}
  - {name: wing/spar, shape: beam, mount: wing/root, mirror: true, finish: brass, radius: 0.025, points: [[-0.05,0,0],[0.22,0,0]]}
  - {name: wing/pane, shape: foil, mount: wing/blade, mirror: true, finish: trim, sections: [[0,0,-0.12,0.3,0.03],[0.7,0.02,-0.2,0.5,0.02],[1.25,0,-0.05,0.25,0.01]]}
  - {name: wing/lamp, shape: body, mount: wing/blade, mirror: true, at: [1.12,0,0.05], finish: lamp, sections: [[-0.06,0.025,-0.02,0.02],[0,0.05,-0.035,0.035],[0.06,0.025,-0.02,0.02]], ends: [round, round]}
  - {name: leg/thigh, shape: beam, mount: leg/hip, mirror: true, finish: gunmetal, radius: 0.045, points: [[0,0,0],[0.55,0,0]]}
  - {name: leg/shin, shape: beam, mount: leg/knee, mirror: true, finish: gunmetal, radius: 0.03, points: [[0,0,0],[0.85,0,0]]}
`

// jointsGuide teaches what moves: the chain of mounts first, then where it
// stands, then what moves it.
func jointsGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideJoints,
		Summary: "What moves hangs on a mount that is a joint. Work from the " +
			"body outward: a hip on the thorax, a knee on the hip, a part on " +
			"each. Write each mount as if everything it hangs on were at " +
			"nought: its at is measured from its parent, and its part's points " +
			"from the joint, so a shin begins at [0,0,0]. A joint has an axis, a " +
			"least and a most, and rests at nought unless you give it a rest. " +
			"Which way is up: on the starboard side, a positive turn about " +
			"[0,0,1] lifts what reaches out along x, and one about [1,0,0] lifts " +
			"its front edge. Mirror a mount once, at the first that is off the " +
			"middle, and the port side does the same in a mirror; never write " +
			"the port side with the signs changed by hand. port/ before a name " +
			"is that side alone, for a walk or a bank. To lean the whole of it, " +
			"as a yacht heels, write root: ship at the top of the file, and " +
			"ship as a mount with a joint: all that names no mount hangs on it, " +
			"and it is mirrored first and leant after. turns and slides say " +
			"where joints stand, in the file and in each pose; a clip says how " +
			"they move, and a pose plays one with clip. Keys are for what is " +
			"done once; beats are for what goes on, and begins lets the one hand " +
			"over to the other. A joint that a key leaves out goes back to its " +
			"pose, so write its turn again to hold it. A wing is two joints: a " +
			"root that sweeps, and a blade on it that twists. Give the blade " +
			"follows and twist: nose a little down as the root falls, and well " +
			"up as it rises, or the wing pushes down as hard as it lifts. A tip " +
			"that follows with a lead-deg of -30 to -60 lags as a real one " +
			"bends. What went wrong before: a wing that beat inside its shut " +
			"case. Open the case with a key and begin the beat at that key's " +
			"time. swept-through names the two parts, the moment, and the last " +
			"angle that was clear. A lamp is two things: a light under lamps, " +
			"and a part of finish lamp for its glass. Give both one mount and " +
			"one at, and the light goes with the glass, under a root too. Start " +
			"the light past its glass with beyond, or the glass shades it. " +
			"lamps have no mirror: write the port one too, on port/ and the " +
			"mount's name, with the x of its at and aim the other way. " +
			"What changes and does not move is a reading: a height, a breath. " +
			"Say its least, its most and its rest under readings, and move it " +
			"with the same keys and beats: reads, from the least to the most, " +
			"or shakes, to either side of its keys. A lamp or an ember that " +
			"follows one is that many times as bright, so rest it at 1; a dial " +
			"that reads one shows it. Never write a new file for each picture " +
			"of a film: a clip moves all of it, and it is built once. " +
			"Look at it at four moments, never at nought alone. Example:\n" +
			JointsExample,
		Params: []sassess.ParamSpec{
			number("rate", "Hz", .01, 1000, 2, "whole beats in a second; an eye "+
				"follows three, and a film of 24 pictures shows no more than ten"),
			number("rise", "degrees", -360, 360, 45, "the most of a wing's sweep"),
			number("fall", "degrees", -360, 360, -25, "the least of it, nearer "+
				"level than the rise"),
			number("feather", "degrees", -360, 360, 35, "the twist as it rises"),
			number("lead", "degrees", -360, 360, -40, "of a tip behind its root"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "slow-wing", Summary: "a great wing, seen to beat",
				Values: sassess.SpecValues{"rate": 1.5, "rise": 45, "fall": -25,
					"feather": 35, "lead": -45}},
			{Name: "insect-wing", Summary: "a blur, for sound more than sight",
				Values: sassess.SpecValues{"rate": 25, "rise": 60, "fall": -40,
					"feather": 45, "lead": -20}},
		}}}
}
