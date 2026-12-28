package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuidePlume is the guide to a rocket's plume.
const GuidePlume = "plume"

// plumeGuide teaches how to light a rocket. Nothing here assesses a plume:
// it is a glowing gas and no mesh, so it has to be looked at.
func plumeGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuidePlume,
		Summary: "A plume is glowing gas. Never model one from cones or " +
			"shells. In Go, Firing(\"saturn-v\", Thrust{Throttle: 1}) is " +
			"the thing with its engines lit; a thing asked for by name " +
			"stays cold, and should. To light a new one, give it a row in " +
			"manufacture/rocket_burns.yaml: main and beside for a " +
			"stack and its boosters, parts for a vehicle's own " +
			"nozzles, lips for an engine on a stand. The places come from " +
			"the made thing; never copy numbers out of its recipe. " +
			"Say the propellant and the true height. Kerosene " +
			"is an opaque orange torch with soot; hydrogen a faint blue " +
			"with bright diamonds; a solid booster blinding white, then " +
			"thick pale smoke; alcohol pale orange with diamonds; ammonia " +
			"pale violet; hypergolic barely there. At the pad it is " +
			"narrow and bright. By 10 km it swells, and past 40 km it is " +
			"a wide faint bell with no diamonds. The assessor cannot see " +
			"a plume, and a catalogue picture leaves it out. Stage it, " +
			"and look from the side and from below: the flame starts " +
			"at the lip of every nozzle, the jets of a cluster meet a few " +
			"diameters aft, and it is many times longer than the rocket " +
			"is wide.",
		Params: []sassess.ParamSpec{
			choice("propellant", []string{"kerosene", "hydrogen", "solid",
				"alcohol", "ammonia", "hypergolic"},
				"what this engine really burns"),
			number("altitude", "m", 0, 400000, 0, "above the sea"),
			number("throttle", "", 0, 1, 1, "0 is out"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "lift-off", Summary: "a kerosene first stage at the pad",
				Values: sassess.SpecValues{"propellant": "kerosene"}},
			{Name: "high up", Summary: "the same, a minute or two on",
				Values: sassess.SpecValues{"propellant": "kerosene",
					"altitude": 45000.0}},
		}}}
}
