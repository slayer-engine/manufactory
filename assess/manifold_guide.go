package assess

import sassess "github.com/slayer-engine/scrith/assess"

// GuideManifold is the guide to intake and exhaust manifolds.
const GuideManifold = "manifold"

// ManifoldExample is a head with a gathered exhaust manifold on one side and
// a plenum on the other. A test builds it and finds nothing to say of it.
const ManifoldExample = `version: gadget-assembly/v1
name: example
title: Example manifolds
fiction: true
geometry-notes: a made-up three-port head to show runners that melt into one pipe
parts:
  - {id: head, at: [0, 0.286, 0], solid: {kind: box, finish: casting, size: [0.128, 0.06, 0.34]}}
  - {id: exhaust-manifold, solid: {kind: manifold, finish: hot, radius: 0.0135, trunk-m: 0.023, mouth-m: 0.016, gather: true, leave: [1, 0, 0], ports: [[0.063, 0.286, -0.108], [0.063, 0.286, 0], [0.063, 0.286, 0.108]], path: [[0.124, 0.248, 0], [0.122, 0.206, 0]]}}
  - {id: intake-manifold, solid: {kind: manifold, finish: fin, radius: 0.0145, trunk-m: 0.031, mouth-m: 0.024, leave: [-1, 0, 0], ports: [[-0.063, 0.29, -0.108], [-0.063, 0.29, 0], [-0.063, 0.29, 0.108]], path: [[-0.15, 0.305, 0.125], [-0.15, 0.305, -0.131], [-0.15, 0.305, -0.178]]}}
`

// manifoldGuide teaches a manifold as one casting.
func manifoldGuide() Guide {
	return Guide{SpecDescriptor: sassess.SpecDescriptor{Family: GuideManifold,
		Summary: "A manifold is one solid, never a pipe to each port and a " +
			"bar across them. Its runners leave the head square, bend, and " +
			"melt into the trunk. Solid kind manifold takes ports, the " +
			"middle of each port's face on the head; leave, the way out of " +
			"the head; radius, a runner's; path, the trunk, ending at the " +
			"mouth; trunk-m, its radius; and mouth-m, its radius at the " +
			"mouth. For an exhaust into a turbocharger say gather: true: " +
			"all the runners meet at the start of a path of two points, the " +
			"second at the turbine's inlet and the first about four " +
			"runner radii back from it. Stand the turbocharger about eight " +
			"radii below the ports and six out from them, so there is room " +
			"to bend. For a log manifold or an intake plenum leave gather " +
			"out: the path runs along the row of ports, about six radii " +
			"from them, then on to one more point for the neck. Two banks " +
			"of a vee share one plenum with mirror: true. Copy the ports " +
			"from the head; if a manifold ends in the air nothing " +
			"will tell you, so look. Racing and old aero engines have " +
			"short open stacks and no manifold at all. Example:\n" +
			ManifoldExample,
		Params: []sassess.ParamSpec{
			number("radius", "of port", 1, 2, 1.35, "a runner's radius"),
			number("trunk-m", "of port", 1.5, 5, 2.3, "the trunk's radius"),
			number("mouth-m", "of port", 1, 4, 1.6, "its radius at the mouth"),
			number("ports", "", 2, 32, 3, "one for each cylinder it serves"),
			choice("gather", []string{"", "true"},
				"true for an exhaust that feeds one turbine"),
		},
		Presets: []sassess.SpecPreset{
			{Name: "turbo exhaust", Summary: "runners gathered to one mouth",
				Values: sassess.SpecValues{"gather": "true"}},
			{Name: "plenum", Summary: "a wide trunk with runners in its side",
				Values: sassess.SpecValues{"trunk-m": 3.2}},
		}}}
}
