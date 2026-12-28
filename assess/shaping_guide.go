package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideShaping is the guide to a body's sections, ends and joins.
const GuideShaping = "shaping"

// ShapingExample is a vehicle whose body is not a tube. A test builds it
// and finds nothing cut into flats.
const ShapingExample = `version: 1
name: example
paint: [0.1,0.1,0.1]
trim: [0.1,0.1,0.1]
parts:
  - name: body
    shape: body
    ends: [round, flat]    # the nose closes over; the tail is cut off
    sections:              # [z, half-width, keel-y, deck-y]
      - [-9,0.2,0.3,0.7]
      - [-6,0.9,-0.4,1.2]
      - [-1,1.1,-0.6,1.5]
      - [5,1.1,-0.5,1.3]
      - [9,0.7,-0.1,0.9]
    cross-section:         # by section: 1 a sharp edge, 2 round, 4 flat
      - {at: 0, top: 2, bottom: 2, side: 2}
      - {at: 2, top: 2, bottom: 4, side: 3, waist: 0.35}
      - {at: 4, top: 2, bottom: 4, side: 3, waist: 0.35}
  - name: wing
    shape: foil
    at: [0.6,-0.1,0]       # starts inside the body, so there is no gap
    mirror: true
    sections:              # [out, up, front-z, chord, thickness]
      - [0,0,-3,6.0,0.5]   # front at -3, back at 3
      - [6,0.2,1.2,2.2,0.12] # front swept 4.2 back, back only 0.4
`

// shapingGuide teaches a body that is not a tube, and parts that join.
func shapingGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideShaping,
		Summary: "Few bodies are tubes. For each section ask four things: is " +
			"the top round or flat, is the belly round or flat, how full " +
			"are the sides, and how high is the widest place (waist, 0 at " +
			"the keel and 1 at the deck). Say them in cross-section. Say " +
			"how each end stops: round closes over, flat is cut off. Use " +
			"crease only where the real thing has an edge. Join, do not " +
			"abut: start a wing, a fin or a sail inside the body, so that " +
			"no gap shows. A foil has two edges: write down the sweep of " +
			"the front and of the back separately, since chord moves the " +
			"back. Use the part made for the job: screw for a propeller, " +
			"duct-loft for an intake, foil for a wing, body for a pod or a " +
			"fairing, patch for what lies on a skin; a box only for a box. " +
			"Never copy another vehicle's hull and scale it. Example:\n" +
			ShapingExample,
		Params: []sassess.ParamSpec{
			number("top", "", 1, 12, 2, "1 a ridge, 2 round, 4 or more flat"),
			number("bottom", "", 1, 12, 2, "the same, beneath"),
			number("side", "", 1, 12, 2, "the same, for the sides"),
			number("waist", "share", .05, .95, .5,
				"how high the widest place is, keel to deck"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "flat-belly", Summary: "a fuselage with a flat floor, " +
				"widest low down", Values: sassess.SpecValues{"top": 2.0,
				"bottom": 4.0, "side": 3.0, "waist": .35}},
			{Name: "chined", Summary: "a sharp edge along each side",
				Values: sassess.SpecValues{"side": 1.0}},
		}}}
}
