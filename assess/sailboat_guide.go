package assess

import (
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
	sassess "github.com/slayer-engine/scrith/assess"
)

// GuideSailboat is the guide to a whole racing yacht made from her numbers, and
// GuideWing the guide to a wing sail, on a yacht or on anything else.
const (
	GuideSailboat = "sailboat"
	GuideWing     = "wing"
)

// SailboatExample is the shortest file that makes a whole yacht. A test builds
// it, and reads what assess says of it.
const SailboatExample = `version: 1
name: my-boat
sailboat: {class: j}
`

// SailboatOwnExample is a yacht with numbers of her own, a part of hers left
// out, one replaced and one added.
const SailboatOwnExample = `version: 1
name: my-boat
sailboat:
  class: j
  length: 41            # metres, over all
  beam: 6.3
  bilge: 0.6            # 0 slack and round, 1 hard
  hull: {colour: [0.010, 0.020, 0.070]}
  rig: {kind: sloop, height: 48, area: 720}
drop: [helm/binnacle]                         # she has none
parts:
  # the same name as one of hers: this takes its place
  - {name: hatch/fore-lid, shape: box, finish: painted-boards, at: [0,2.02,-9.6], size: [0.94,0.045,0.94]}
  # a new name: this is added
  - {name: ensign-staff, shape: beam, finish: varnish, radius: 0.02, points: [[0,1.5,19.2],[0,3.4,19.6]]}
`

// WingExample is a wing on a bare post: no boat is needed. A test builds it.
const WingExample = `version: 1
name: example
parts:
  - {name: post, shape: beam, finish: gunmetal, radius: 0.08, points: [[0,0,0],[0,1,0]]}
wings:
  - name: wing
    at: [0,1,0]       # its foot, on the line it all turns about
    height: 20
    area: 60
    flap: 0.35        # the after 35 hundredths of it is the flap
    camber: 8         # the flap is turned until it curves so much
    trim: 9           # degrees the whole of it is let out
    skin: clear       # and the ribs are seen through it
`

// numbersOf are parameters made of the numbers in a constructor's own file, in
// order, so that a guide cannot say other than what is built.
func numbersOf(order []string, numbers map[string]sailing.Number,
	before string) []sassess.ParamSpec {
	var made []sassess.ParamSpec
	for _, name := range order {
		if one, known := numbers[name]; known {
			made = append(made, number(before+name, one.Unit, one.Least,
				one.Most, one.Usual, one.Says))
		}
	}
	return made
}

// sailboatGuide teaches a yacht from her numbers: write the class, look, and
// then change one number at a time.
func sailboatGuide() Guide {
	classes, err := sailing.Classes()
	if err != nil {
		// the file is in the program, and a test reads it
		return Guide{SpecDescriptor: sassess.SpecDescriptor{
			Family: GuideSailboat, Summary: err.Error()}}
	}
	class := classes["j"]
	params := numbersOf(sailing.Order(), class.Numbers, "")
	for _, kind := range []string{"sloop", "wing"} {
		params = append(params, numbersOf([]string{"height", "area",
			"spinnaker"}, class.Rigs[kind].Numbers, "rig: "+kind+" ")...)
	}
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideSailboat,
		Summary: "A whole racing yacht from the numbers a sailor knows. " +
			"This is all of the shortest file:\n" + SailboatExample +
			"Look at her first. Then change one number, and look again: every " +
			"number left out is the class's, and everything on her moves with " +
			"her hull. Never write a rail, a section or a point for her. " +
			"Say how heavy she is and not how deep her hull is: the depth is " +
			"found that floats it, and the vehicle's table says what it came " +
			"to, with what she rates. " +
			"length less waterline is what hangs over the water at her two " +
			"ends. bow-overhang is the bow's part of it, and the stern has " +
			"the rest. A plumb bow or stern has none, so with one of them " +
			"make the length and the waterline nearer each other. A number " +
			"that cannot be is refused with one that can. " +
			"bow is spoon or plumb, stern counter or plumb, deck teak, " +
			"painted or carbon, and hull's finish lacquer or carbon. rig is " +
			"kind: sloop, wing or none; a wing takes the words of the wing " +
			"guide. Poses: upright, sailing, and for a sloop spinnaker and " +
			"bare-poles. tack is the side the wind is over, starboard or port, " +
			"and she leans away from it: give two that sail together the " +
			"same. " +
			"Her parts have names, which the table lists. Name one under drop " +
			"and she has not got it; write a part of the same name and it is " +
			"yours; write a new name and it is added. x is out to starboard, " +
			"y up from the water and z aft from her middle. Hang what turns " +
			"with the rudder, the wheel, the boom or the wing on the mount of " +
			"that name. With numbers and parts of her own:\n" +
			SailboatOwnExample,
		Params: params,
		Presets: []sassess.SpecPreset{
			{Name: "as-the-class", Summary: "nothing said: one of the ten, " +
				"near enough", Values: sassess.SpecValues{}},
			{Name: "long-and-lean", Summary: "long ends on a narrow hull: she " +
				"looks fast standing still", Values: sassess.SpecValues{
				"length": 42.5, "beam": 6.1, "bilge": .25}},
			{Name: "upright-ends", Summary: "with bow: plumb and stern: " +
				"plumb, a boat of a later time", Values: sassess.SpecValues{
				"length": 28.6, "waterline": 28.2}},
		}},
		Usual: []Usual{
			{"length", 28, 42.5, 39.5, "the ten that were built are 36 and " +
				"over; under that, only with both ends upright"},
			{"beam", 6, 7, 6.7, "the ten that were built"},
			{"sheer", .5, 1.1, .8, "less and she looks flat, more and she " +
				"looks like a fishing boat"},
			{"heel", 12, 24, 17, "more, and her rail is under"},
		}}
}

// wingGuide teaches a wing sail: how high, how big, and how much of it bends.
func wingGuide() Guide {
	numbers, err := sailing.Wing()
	if err != nil {
		// the file is in the program, and a test reads it
		return Guide{SpecDescriptor: sassess.SpecDescriptor{
			Family: GuideWing, Summary: err.Error()}}
	}
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideWing,
		Summary: "A wing sail is a stiff wing stood on its end, in two " +
			"elements with a slot between. The first turns as a mast does, " +
			"and the flap turns on the first; that turn is what curves the " +
			"wing. Never make one from a sail, a foil or a body. " +
			"wings, at the top of any vehicle file, is a list of them. Each " +
			"makes two parts, NAME/main and NAME/flap, on two mounts with " +
			"joints, NAME and NAME/flap, so a pose or a clip can turn either. " +
			"On a sailboat write rig: {kind: wing} and the same words. " +
			"Say height and area, and its length from nose to tail follows. " +
			"sections, as [8, 10, 10], is how tall each piece is, foot " +
			"first, in place of height: a band shows where they meet. " +
			"camber is what drives: a wing with none is a board, and over 12 " +
			"the flap stands out like a door. twist takes some of the flap's " +
			"turn off at the head, where the wind is stronger. lee is the " +
			"side it lifts toward, port unless said, and trim how far it is " +
			"let out to that side. " +
			"skin is clear, and its ribs and spars are seen; cloth; or " +
			"carbon. Give it something to stand on, and stays that end " +
			"outside its skin: put their ends on a strut through it. " +
			"Example:\n" + WingExample,
		Params: numbersOf(sailing.WingOrder(), numbers, ""),
		Presets: []sassess.SpecPreset{
			{Name: "cup-catamaran", Summary: "as the 22 m catamarans of 2013 " +
				"carried", Values: sassess.SpecValues{"height": 40.0,
				"area": 260.0}},
			{Name: "light-air", Summary: "bent and let out, to pull hard in " +
				"little wind", Values: sassess.SpecValues{"camber": 12.0,
				"trim": 14.0, "twist": 3.0}},
		}},
		Usual: []Usual{
			{"camber", 4, 12, 8, "the flap turns 10 to 30 degrees for it"},
			{"taper", .4, .8, .55, "less, and the head stalls first"},
		}}
}
