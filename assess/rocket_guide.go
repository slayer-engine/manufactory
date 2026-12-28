package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideRocket is the guide to a launcher.
const GuideRocket = "rocket"

// RocketExample is a small single-stage rocket with four engines. A test
// builds it and finds nothing adrift, buried or cut into flats.
const RocketExample = `engines:
- {name: small, exit: 1.0, throat: 0.3, bell: 1.3, length: 2.4, jacket: 0.1, flutes: 40, pumps: true, material: titanium, finish: weathered, read: picked}
stacks:
- name: example
  says: A made-up rocket on four engines.
  sections:
  - part: first stage
    open: 1.2            # no skin here: the engines hang in it
    fittings:
    - {fit: engines, engine: small, count: 4, out: 0.85, from-deg: 45}
    - {fit: fins, count: 4, out: 1.5, at: 1.6, tall: 2.4, wide: 1.4, tip: 0.8}
    - {fit: stringers, count: 72, at: 9.0, tall: 1.4, wide: 0.4}
    - {fit: band, at: 10.6, tall: 0.15, wide: 0.05}
    - {fit: raceway, count: 1, from-deg: 20, at: 2.0, tall: 6.5, wide: 0.16}
    bottom: 3.0
    top: 3.0
    length: 14.0
    material: aluminium
    finish: painted
    paint: chalk
    read: picked
  - part: nose
    bottom: 3.0
    top: 0.3
    length: 4.0
    material: aluminium
    finish: painted
    paint: slate
    read: picked
`

// rocketGuide teaches a launcher from the ground up.
func rocketGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideRocket,
		Summary: "A bare cylinder is never a rocket. Write one in " +
			"manufacture/stacks.yaml as sections from the ground up, each " +
			"with its bottom and top width, length, material, finish, and " +
			"where its numbers were read, or picked. Then dress it with " +
			"fittings, in this order. Engines first: people look there " +
			"first. Give the engine's type under engines, with its exit, " +
			"throat and bell, and hang it by count and by out, how far " +
			"from the middle; a second line hangs the one in the centre. " +
			"Set the section's open to about the bell's length: much more " +
			"and the engines float, much less and they are buried. The foot of the " +
			"lowest nozzle stands at nought. Then the outline: fins, " +
			"fairings over the outer engines, a flared skirt on a " +
			"booster, boosters under beside. Then what a person knows it " +
			"by: panels for a roll pattern, stringers for a corrugated " +
			"ring between tanks, a band where stages part, a raceway for " +
			"the pipe up its side, a cluster for tanks lashed together. " +
			"A spacecraft has thrusters, windows, dishes and an escape " +
			"tower. Look at it from below, and from every side: the " +
			"catalogue's own view cuts the foot off a tall one. To light " +
			"it, read the guide to a plume. Example:\n" + RocketExample,
		Params: []sassess.ParamSpec{
			number("exit", "m", .1, 5, 1, "an engine's width at its lip"),
			number("throat", "of exit", .1, .6, .3,
				"where the bell is narrowest"),
			number("bell", "of exit", .6, 2.5, 1.1,
				"longer for an engine that burns high up"),
			number("engines", "", 1, 33, 4, "count what the real one has"),
			number("stringers", "", 36, 144, 96, "about one every 3 to 5 degrees"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "one engine", Summary: "a sounding rocket",
				Values: sassess.SpecValues{"engines": 1.0}},
			{Name: "five engines", Summary: "four round one, as a Saturn V",
				Values: sassess.SpecValues{"engines": 5.0, "exit": 3.7}},
		}}}
}
