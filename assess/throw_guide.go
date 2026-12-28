package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideThrow is the guide to a blanket over something, and to the straps that
// lie on a cushion.
const GuideThrow = "throw"

// ThrowExample is a buttoned back with a belt on it, and a striped blanket over
// an arm beside it. A test builds it.
const ThrowExample = `version: 1
name: example
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: chair/back
    shape: cushion
    finish: hide
    colour: [0.060,0.008,0.014]
    at: [0,0.5,0]
    size: [0.53,0.84,0.17]
    seed: 1
    upholstery:
      plush: 0.75
      buttons: [5,7]
      button: 0.016
      straps:
        - {line: [[-0.262,-0.25],[-0.17,-0.31],[0,-0.335],[0.17,-0.31],[0.262,-0.25]], wide: 0.045, colour: [0.21,0.115,0.04], tuck: [0.07,0.07]}
        - {line: [[0.138,0.3],[0.142,0.12],[0.105,-0.24],[0.09,-0.356]], wide: 0.045, colour: [0.21,0.115,0.04], over: 1, sewn: 0.052}
  - {name: blanket/wool, shape: throw, finish: alcantara, colour: [0.34,0.22,0.10], at: [0.5,0,0], seed: 2, throw: {over: [[-0.068,0.43],[-0.058,0.62],[0,0.672],[0.058,0.62],[0.067,0.31]], wide: 0.32, thick: 0.013, folds: 0.03}}
  - {name: blanket/stripe, shape: throw, finish: alcantara, colour: [0.02,0.06,0.04], at: [0.5,0,0], seed: 2, throw: {over: [[-0.068,0.43],[-0.058,0.62],[0,0.672],[0.058,0.62],[0.067,0.31]], wide: 0.32, thick: 0.013, folds: 0.03, band: [-0.11,-0.075]}}
`

// throwGuide teaches cloth that lies on things.
func throwGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideThrow,
		Summary: "Cloth and webbing are never flat boards. A belt on a chair is " +
			"one of the cushion's straps: say where its middle goes on the face, " +
			"and it lies on the puffs, dips to the buttons and turns over the " +
			"edge by its tuck. Bring shoulder belts in toward the lap, let the lap " +
			"belt sag, lay one over the other with over: 1, and end a strap with " +
			"sewn, never with a square cut. A blanket is a throw: a line over what " +
			"holds it up, hem to hem, half its own thickness clear of the thing. " +
			"One hem hangs lower than the other. folds of 3 cm is wool; it stays " +
			"flat on top whatever you say. A stripe is the same throw and the same " +
			"seed again, with a band, in the stripe's colour: it follows every fold. " +
			"Example:\n" + ThrowExample,
		Params: []sassess.ParamSpec{
			number("wide", "m", .01, 3, .045, "a belt's; a blanket's is 0.3 to 1.5"),
			number("sewn", "m", 0, .5, .052, "of a strap, turned back and stitched"),
			number("thick", "m", .001, .05, .013, "a blanket folded once"),
			number("folds", "m", 0, .08, .03, "how deep they are at a hem"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "belt", Summary: "webbing, as in a car",
				Values: sassess.SpecValues{"wide": .045, "sewn": .052}},
			{Name: "blanket", Summary: "wool over an arm",
				Values: sassess.SpecValues{"wide": .32, "thick": .013, "folds": .03}},
		}}}
}
