package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideCockpit is the guide to a canopy and the cockpit under it.
const GuideCockpit = "cockpit"

// CockpitExample is a small aircraft with a canopy and a cockpit. A test
// builds it, and finds a panel of instruments and nothing buried or adrift.
const CockpitExample = `version: 1
name: example
paint: [0.5,0.5,0.5]
trim: [0.3,0.3,0.3]
# facts: one seat, 1960s, dials; canopy 2.6 long, highest a third of the way
parts:
  - name: airframe/fuselage
    shape: body
    sections: [[-5,0.05,0.9,1.0],[-3.5,0.5,0.6,1.6],[-1,0.7,0.4,1.8],[4,0.4,0.7,1.5]]
  - name: airframe/canopy
    shape: canopy          # finds the skin itself: say only what you see
    finish: clear-glass
    canopy: {body: airframe/fuselage, from: -3.4, peak: -2.3, to: -0.7, top: 2.15, wide: 0.48}
  - name: airframe/cockpit
    shape: cockpit         # opens the skin and furnishes the room
    cockpit: {canopy: airframe/canopy, body: airframe/fuselage, panel: dials, sight: reflector, bows: [-2.9]}
`

// cockpitGuide teaches what to say of a cockpit, and what never to place.
func cockpitGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideCockpit,
		Summary: "Glass with nothing under it looks like a toy. Write three " +
			"parts in this order: the body; a canopy on it; a cockpit " +
			"under that. Never place a seat, a dial or a floor yourself: the " +
			"cockpit cuts the skin open, lets in a tub, and hangs all of it " +
			"from where the pilot's eye is. For the canopy read a side " +
			"view: where the glass begins, where it is highest, where it " +
			"ends, and how high the top is. The top is 0.5 to 0.8 m over " +
			"the skin for a fighter: a person's head and shoulders. It is one " +
			"smooth curve, never a peak. For the cockpit say " +
			"the date with panel: dials until about 1970, mixed until about " +
			"1985, screens after. seats has one number for each seat in " +
			"line, 1.4 to 1.8 apart; abreast: 2 for side by side. bows are " +
			"the metal frames over the glass: look for them, and leave them " +
			"out where the glass is one piece. finish: coated-glass is for " +
			"low-observable aircraft alone, and clear-glass for the rest. A " +
			"Soviet cockpit is turquoise: colour: [0.10,0.27,0.27]. If it " +
			"says the glass is too low or too narrow, raise top, or move " +
			"the seat back; do not make the body smaller. Then look from " +
			"outside and from the eye: you should read the " +
			"instruments from both. Example:\n" + CockpitExample,
		Params: []sassess.ParamSpec{
			number("top", "m", 0, 100, 2.15,
				"height of the glass, half a metre or more over the skin"),
			number("wide", "m", .3, 3, .5, "half the glass's width: 0.42 to "+
				"0.6 for one seat, 1 or more for two abreast"),
			number("screen", "", 1, 6, 1.7,
				"1 is a straight windscreen, 2 a round one"),
			number("throttles", "", 1, 8, 1, "one for each engine"),
			choice("panel", []string{"", "dials", "mixed", "screens"},
				"by the date of the aircraft"),
			choice("sight", []string{"", "none", "reflector", "head-up"},
				"none unless it is armed; head-up from about 1970"),
			choice("stick", []string{"", "centre", "side", "yoke"},
				"a yoke for bombers and transports"),
			choice("seat", []string{"", "ejection", "crew"},
				"crew before about 1950 and for transports"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "fighter 1960", Summary: "dials and a reflector sight",
				Values: sassess.SpecValues{"panel": "dials",
					"sight": "reflector"}},
			{Name: "fighter 1975", Summary: "two screens among the dials",
				Values: sassess.SpecValues{"panel": "mixed",
					"sight": "head-up"}},
			{Name: "fighter 2000", Summary: "screens",
				Values: sassess.SpecValues{"panel": "screens",
					"sight": "head-up"}},
		}}}
}
