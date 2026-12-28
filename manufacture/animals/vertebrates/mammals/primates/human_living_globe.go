package primates

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/ocular"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A living eye is five things. The white turns in at its edge under an iris
// three millimetres behind the cornea, whose pupil is a well. The cornea is clear, and full of water back to the iris, so the iris is seen
// through it as it is in life: a little large, and moving against the white
// as the eye is walked round. The tears are a bead of clear water where the
// lids meet the eye. The flesh is the pink at the inner corner.

// The body's measures, in metres from the globe's centre along the gaze.
const (
	irisRoot    = .00578 // the iris's radius
	irisDepth   = .00992 // of its root
	irisRise    = .00024 // of the pupil's edge over the root
	irisClimb   = .00050 // of the root's own edge, up to the white
	pupilWell   = .0072  // of the well's floor
	limbusOuter = .00602 // where the white begins to turn in
	limbusInner = .00532 // where it has gone under the iris
	// irisRelief is how far a pale fibre stands over a dark crypt.
	irisRelief = .00007
	// whiteRelief is the unevenness of the wet white, which breaks up what
	// it reflects.
	whiteRelief = .000022
)

// How finely a living eye is made: round it, and from ring to ring.
const (
	eyeAround  = 320
	whiteRings = 150
	irisRings  = 84
	clearRings = 90
)

// eyePlace is where a posed eye stands: the eye's own space, +Z along the
// gaze, to the figure's.
type eyePlace struct {
	orbit eyeOrbit
	turn  maths.Orientation
	pose  *HumanPose
}

// at is the posed place of a point in the eye's own space.
func (place eyePlace) at(point maths.Vec) maths.Vec {
	point = place.turn.Out(point)
	point.Y *= globeHeight
	head, _ := place.pose.Frame("head")
	return head.Apply(place.pose.human.spec.point(
		headPosition(place.orbit.centre.Add(point))))
}

// ringed is a skin of rings about the gaze, the back one first, closed by a
// pole at each end. Place gives a ring's radius and depth at an angle.
type ringed struct {
	rings       int
	back, front maths.Vec
	place       func(ring int, angle float64) maths.Vec
}

// build makes the posed mesh, its rest points in the eye's own space.
func (skin ringed) build(place eyePlace, material *thing.Material) (thing.Thing, error) {
	var model humanMesh
	add := func(at maths.Vec) int {
		return model.add(humanVertex{point: place.at(at), chart: at})
	}
	var previous []int
	for ring := range skin.rings {
		rim := make([]int, eyeAround)
		for column := range rim {
			rim[column] = add(skin.place(ring, 2*math.Pi*float64(column)/eyeAround))
		}
		if ring == 0 {
			back := make([]int, len(rim))
			for i, index := range rim {
				back[len(rim)-1-i] = index
			}
			model.cap(back, add(skin.back))
		} else {
			model.connect(previous, rim)
		}
		previous = rim
	}
	model.cap(previous, add(skin.front))
	return model.painted(material)
}

// painted is the mesh as a thing of one material.
func (model *humanMesh) painted(material *thing.Material) (thing.Thing, error) {
	points := make([]maths.Vec, len(model.vertices))
	chart := make([]maths.Vec, len(model.vertices))
	for i, vertex := range model.vertices {
		points[i], chart[i] = vertex.point, vertex.chart
	}
	shape, err := mesh.NewWithRestPoints(points, chart, model.faces,
		geometry.AreaNormals(points, model.faces), true)
	if err != nil {
		return thing.Thing{}, fmt.Errorf("%s: %w", material.Name, err)
	}
	return thing.Thing{Shape: shape, Material: material}, nil
}

// white is the wet white of the eye. At the iris it turns in under it, so that
// the one passes softly into the other.
func (place eyePlace) white(eyes LivingEyes, paint *ocular.Lived) (thing.Thing, error) {
	edge := math.Asin(limbusOuter / globeRadius)
	brim := globeRadius * math.Cos(edge)
	const turnRings = 16 // the last rings, which turn in
	skin := ringed{rings: whiteRings + turnRings,
		back: maths.V(0, 0, -globeRadius), front: maths.V(0, 0, pupilWell-.002),
		place: func(ring int, angle float64) maths.Vec {
			sine, cosine := math.Sincos(angle)
			if ring >= whiteRings {
				along := float64(ring-whiteRings+1) / turnRings
				radius := mix(limbusOuter, limbusInner, along)
				depth := brim - .0011*along*along
				return maths.V(radius*cosine, radius*sine, depth)
			}
			polar := mix(math.Pi-.03, edge, math.Pow(float64(ring)/(whiteRings-1), .7))
			out := maths.V(math.Sin(polar)*cosine, math.Sin(polar)*sine, math.Cos(polar))
			rough := whiteRough(eyes.Seed, out)
			return out.Scale(globeRadius + rough*maths.Smooth(edge, edge+.1, polar))
		}}
	return skin.build(place, &thing.Material{Name: "living eye", Texture: paint,
		Gloss: mix(.45, 1, eyes.Wet), Index: tearIndex, Satin: mix(.34, .15, eyes.Wet)})
}

// iris is the iris and the pupil's well. It is dry to the eye: what shines in
// front of it is the cornea.
func (place eyePlace) iris(eyes LivingEyes, paint *ocular.Lived) (thing.Thing, error) {
	pupil := eyes.Pupil * irisRoot
	bright := paint.At(maths.V(.72*irisRoot, 0, irisDepth)).Luminance()
	skin := ringed{rings: irisRings,
		back: maths.V(0, 0, pupilWell-.001), front: maths.V(0, 0, pupilWell),
		place: func(ring int, angle float64) maths.Vec {
			sine, cosine := math.Sincos(angle)
			radius, depth := irisSection(float64(ring)/(irisRings-1), pupil)
			at := maths.V(radius*cosine, radius*sine, depth)
			if radius > pupil {
				tone := paint.At(at).Luminance()/bright - 1
				at.Z += irisRelief * math.Max(-1, math.Min(1, tone))
			}
			return at
		}}
	return skin.build(place, &thing.Material{Name: "living iris", Texture: paint})
}

// whiteRough is the unevenness of the white at a direction from its centre.
func whiteRough(seed uint64, out maths.Vec) float64 {
	at := out.Scale(1000 * globeRadius)
	coarse := noiseAt(seed+61, at.Scale(.42))
	fine := noiseAt(seed+62, at.Scale(1.3))
	return whiteRelief * (coarse + .45*fine)
}

// irisSection is the radius and depth at a share of the way from the iris's
// root in to the pupil, and down it.
func irisSection(share, pupil float64) (radius, depth float64) {
	const sill = .90 // the share where the iris ends
	if share < sill {
		along := share / sill
		radius = mix(irisRoot, pupil, along)
		// the root climbs to meet the white, so that no wall stands round it
		climb := maths.Smooth(.78, 1, radius/irisRoot)
		return radius, irisDepth + irisRise*maths.Smooth(0, 1, along) + irisClimb*climb
	}
	along := (share - sill) / (1 - sill)
	return pupil * (1 - .25*along), mix(irisDepth+irisRise, pupilWell, along)
}

// tearIndex is water with a little salt and protein in it: human tears are
// 1.337, by the refractometry ocular.md cites.
const tearIndex = 1.337

// clearWater is a clear wet body a lamp shines through.
func clearWater(name string, satin float64) *thing.Material {
	return &thing.Material{Name: name, Through: 1, Pane: true, Gloss: 1,
		Index: tearIndex, Satin: satin}
}

// cornea is the clear dome, sunk under the white just past the iris.
func (place eyePlace) cornea() (thing.Thing, error) {
	const (
		rim    = .0067  // the dome's radius where it ends
		sunk   = .00034 // how far under the white it is by then
		clear  = .0056  // where it starts to sink
		inside = .0052  // the depth of its flat back, behind the iris
	)
	skin := ringed{rings: clearRings, back: maths.V(0, 0, inside),
		front: maths.V(0, 0, radialGlobe(1)),
		place: func(ring int, angle float64) maths.Vec {
			sine, cosine := math.Sincos(angle)
			if ring < 2 {
				radius := .55 * rim * float64(ring+1)
				return maths.V(radius*cosine, radius*sine, inside)
			}
			polar := math.Asin(rim/globeRadius) * (1 - float64(ring-2)/(clearRings-2))
			across, front := math.Sincos(polar)
			radius := radialGlobe(front) -
				sunk*maths.Smooth(clear, rim, across*globeRadius)
			return maths.V(across*cosine, across*sine, front).Scale(radius)
		}}
	return skin.build(place, clearWater("living cornea", .13))
}
