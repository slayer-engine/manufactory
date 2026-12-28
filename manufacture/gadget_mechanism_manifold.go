package manufacture

import (
	"fmt"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The solid a recipe builds an intake or exhaust manifold from.
const solidManifold = "manifold"

// What it takes, said in every refusal.
const manifoldWants = "a manifold takes ports (2 to 32 places on the " +
	"head), leave (the way out of the head), path (the trunk, ending at " +
	"the mouth), radius (a runner's), trunk-m (the trunk's radius), " +
	"mouth-m (its radius at the mouth), gather (true when the runners " +
	"meet at the trunk's start) and mirror (true when ports at -x leave " +
	"the other way across)"

// The most and fewest ports a manifold takes.
const (
	manifoldFewest = 2
	manifoldMost   = 32
	// a path of more points than a collector or a plenum and its neck
	manifoldBent = 3
)

// manifoldRefusal is why a manifold cannot be made, or nothing.
func (solid mechanismSolid) manifoldRefusal() error {
	sized := func(v float64) bool { return v >= drawnClosest && v <= 10 }
	ok := len(solid.Ports) >= manifoldFewest &&
		len(solid.Ports) <= manifoldMost && solid.validPath() &&
		sized(solid.Radius) && sized(solid.TrunkM) && sized(solid.MouthM) &&
		mechanismVector(solid.Leave) && mechanismVec(solid.Leave).Len() > 0 &&
		solid.Size == [3]float64{} && solid.Bore == 0 && solid.Length == 0 &&
		solid.Taper == 0 && solid.SweepDeg == 0
	for _, port := range solid.Ports {
		ok = ok && mechanismVector(port)
	}
	if ok {
		return nil
	}
	return fmt.Errorf("invalid %q dimensions: %s", solid.Kind, manifoldWants)
}

// manifold is the shape a manifold solid describes.
func (solid mechanismSolid) manifold() manifoldShape {
	made := manifoldShape{leave: mechanismVec(solid.Leave).Unit(),
		runner: solid.Radius, body: solid.TrunkM, mouth: solid.MouthM,
		gather: solid.Gather, mirror: solid.Mirror}
	for _, port := range solid.Ports {
		made.ports = append(made.ports, mechanismVec(port))
	}
	made.trunk = make([]maths.Vec, len(solid.Path))
	for i, p := range solid.Path {
		made.trunk[i] = mechanismVec(p)
	}
	// a pipe of many points bends smoothly through them
	if len(solid.Path) > manifoldBent {
		made.trunk = solid.tubeCentres()
	}
	return made
}

// shading is how a solid's skin is shaded: creased, but a manifold as
// one surface.
// It is not called normals: a form with that method is shaded by it wherever
// it is used, and a recipe's solid drawn alone is flat.
func (solid mechanismSolid) shading(skin surface) [][3]maths.Vec {
	if solid.Kind == solidManifold {
		return solid.manifold().normals(skin)
	}
	return geometry.Creased(skin)
}
