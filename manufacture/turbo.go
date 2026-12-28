package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// The shapes every turbocharger and centrifugal supercharger here is made
// of, whether a Go engine or a recipe asks. A compressor wheel draws air in
// along its shaft at a narrow inducer and throws it out at a wide back
// disc, through blades that curl back, with a short splitter between each
// pair.
//
// A turbine wheel runs the other way: gas enters at the wide rim,
// running straight in, and leaves along the shaft, past fewer and thicker
// blades. Each sits in a volute, a snail whose passage widens from its
// tongue to its mouth.

// What each recipe solid takes, said in every refusal.
const (
	voluteWants = "a volute takes radius (its outer reach), bore (its " +
		"inlet, under half the radius) and length; inlet faces -z"
	wheelWants = "a compressor-wheel or turbine-wheel takes radius (its " +
		"tip) and length; the wheel's eye faces -z, or +z for a turbine"
)

// How finely the shapes are cut.
const (
	voluteTurns = 96 // places round the snail
	voluteSides = 32 // places round its passage
	ductSteps   = 16 // places along the outlet duct
	wheelSides  = 72 // places round a hub
	bladeSteps  = 32 // places along a blade, eye to rim
	bladeSpans  = 8  // places across a blade, hub to shroud
)

// The volute's proportions, picked by eye against photographs of
// turbocharger covers; shares of its width, passage or bore.
const (
	voluteWall  = 1.12 // the passage starts this far outside the bore
	voluteRoom  = 2.2  // reach over bore is this many passage radii
	tongueShare = .28  // the passage at the tongue, of its widest
	voluteDeep  = .34  // the passage's widest axial half, of the width
	voluteBack  = .12  // the passage sits this far behind the middle
	beadOut     = 1.16 // the hose bead's radius, of the mouth's
	beadLong    = .2   // the bead's length, of the mouth's radius
	mouthBore   = .80  // the open mouth, of the duct's radius
	mouthDeep   = 1.5  // how far in the mouth is open, of its radius
	ductPull    = .40  // the curve's handles, of the duct's chord
)

// voluteShape is a snail housing about the z axis, its inlet at -z, with
// its outlet duct leaving on a tangent for the mouth it is given.
type voluteShape struct {
	radius, bore, width float64
	// inner is where the passage's inside edge runs.
	inner float64
	// mouth is where the duct ends, and lip its radius there.
	mouth maths.Vec
	lip   float64
	// turn is -1 to wind the other way, flip -1 to face the inlet +z.
	turn, flip float64
}

// newVolute is a volute of a reach, bore and width, its duct on the
// tangent at the x axis, ending at the reach.
func newVolute(radius, bore, width float64) voluteShape {
	shape := voluteShape{radius: radius, bore: bore, width: width,
		inner: bore * voluteWall, turn: 1, flip: 1}
	// the bead stays inside the housing's width
	shape.lip = min(shape.passage(), (.5-voluteBack)*width/beadOut)
	shape.mouth = maths.V(shape.inner+shape.passage(),
		radius-beadLong*shape.lip, voluteBack*width)
	return shape
}

// toward sends the duct to a mouth of a radius, winding to suit its side.
func (shape voluteShape) toward(mouth maths.Vec, lip float64) voluteShape {
	if mouth.X < 0 {
		shape.turn = -1
	}
	shape.mouth, shape.lip = shape.placed(mouth), lip
	return shape
}

// placed maps between the canonical snail and the shape's own space; it is
// its own inverse.
func (shape voluteShape) placed(p maths.Vec) maths.Vec {
	return maths.V(shape.turn*p.X, p.Y, shape.flip*p.Z)
}

// passage is the widest radius of the passage.
func (shape voluteShape) passage() float64 {
	return (shape.radius - shape.inner) / voluteRoom
}

// leaving is the angle at which the snail's tangent points at the mouth.
func (shape voluteShape) leaving() float64 {
	far := math.Hypot(shape.mouth.X, shape.mouth.Y)
	end := shape.inner + shape.passage()
	return math.Atan2(shape.mouth.Y, shape.mouth.X) -
		math.Acos(min(end/far, 1))
}

// section is one ring of the passage: round a centre, across a normal by
// one radius and along the other axis by another.
func (shape voluteShape) section(centre, normal, along maths.Vec,
	across, deep float64) []maths.Vec {
	ring := make([]maths.Vec, voluteSides)
	for i := range ring {
		sine, cosine := math.Sincos(fullTurn * float64(i) / voluteSides)
		ring[i] = shape.placed(centre.Add(normal.Scale(across * cosine)).
			Add(along.Scale(deep * sine)))
	}
	return ring
}

// scroll is the rings of the snail from tongue to where the duct leaves.
func (shape voluteShape) scroll(end float64) [][]maths.Vec {
	widest, deep := shape.passage(), voluteDeep*shape.width
	rings := make([][]maths.Vec, 0, voluteTurns+1)
	for i := range voluteTurns + 1 {
		share := float64(i) / voluteTurns
		sine, cosine := math.Sincos(end - fullTurn*(1-share))
		grown := tongueShare + (1-tongueShare)*share
		out := maths.V(cosine, sine, 0)
		centre := out.Scale(shape.inner + widest*grown).
			Add(maths.V(0, 0, voluteBack*shape.width))
		rings = append(rings, shape.section(centre, out, maths.ZAxis,
			widest*grown, deep*grown))
	}
	return rings
}

// bezier is a cubic curve's point and direction at a share of it.
func bezier(p [4]maths.Vec, t float64) (at, way maths.Vec) {
	s := 1 - t
	at = p[0].Scale(s * s * s).Add(p[1].Scale(3 * s * s * t)).
		Add(p[2].Scale(3 * s * t * t)).Add(p[3].Scale(t * t * t))
	way = p[1].Sub(p[0]).Scale(s * s).
		Add(p[2].Sub(p[1]).Scale(2 * s * t)).
		Add(p[3].Sub(p[2]).Scale(t * t))
	return at, way.Unit()
}

// ductCurve is the control points of the duct, and its direction out.
func (shape voluteShape) ductCurve(end float64) ([4]maths.Vec, maths.Vec) {
	sine, cosine := math.Sincos(end)
	from := maths.V(cosine, sine, 0).Scale(shape.inner + shape.passage()).
		Add(maths.V(0, 0, voluteBack*shape.width))
	way := shape.mouth.Sub(from).Unit()
	reach := shape.mouth.Sub(from).Len() * ductPull
	tangent := maths.V(-sine, cosine, 0)
	return [4]maths.Vec{from, from.Add(tangent.Scale(reach)),
		shape.mouth.Sub(way.Scale(reach)), shape.mouth}, way
}

// ductRingAt is a ring of the duct about a point, square to a direction.
func (shape voluteShape) ductRingAt(at, way maths.Vec,
	across, deep float64) []maths.Vec {
	normal := way.Cross(maths.ZAxis).Unit()
	return shape.section(at, normal, normal.Cross(way), across, deep)
}

// duct is the rings from the snail to the mouth, then its hose bead and
// the walls of the opening.
func (shape voluteShape) duct(end float64) [][]maths.Vec {
	curve, out := shape.ductCurve(end)
	widest, deep := shape.passage(), voluteDeep*shape.width
	var rings [][]maths.Vec
	for i := 1; i <= ductSteps; i++ {
		share := float64(i) / ductSteps
		at, way := bezier(curve, share)
		rings = append(rings, shape.ductRingAt(at, way,
			widest+(shape.lip-widest)*share, deep+(shape.lip-deep)*share))
	}
	lip := shape.lip
	for _, step := range [][2]float64{{0, beadOut}, {beadLong, beadOut},
		{beadLong, mouthBore}, {-mouthDeep, mouthBore}} {
		at := shape.mouth.Add(out.Scale(step[0] * lip))
		rings = append(rings,
			shape.ductRingAt(at, out, lip*step[1], lip*step[1]))
	}
	return rings
}

// weldOne moves the corner of a skin nearest a place onto it, so that the
// skin and what stands there are one piece. It joins them at one corner
// only: two shells that share an edge are not a mesh.
func weldOne(skin surface, to maths.Vec) {
	near := skin[0][0]
	for _, one := range skin {
		for _, p := range one {
			if p.Sub(to).Len() < near.Sub(to).Len() {
				near = p
			}
		}
	}
	for i := range skin {
		for k := range skin[i] {
			if skin[i][k] == near {
				skin[i][k] = to
			}
		}
	}
}

// plate is the cover across the middle of the snail: a short inlet pipe
// with its bead, flaring back into the passage.
func (shape voluteShape) plate() surface {
	half, bore := shape.width/2, shape.bore
	rim := shape.inner + tongueShare*shape.passage()
	return shape.facing(revolved([][2]float64{
		{bore, -half}, {bore * beadOut, -half},
		{bore * beadOut, -.84 * half}, {bore * 1.07, -.80 * half},
		{bore * 1.07, -.50 * half}, {rim, -.26 * half},
		{rim, voluteBack * shape.width},
		{shape.inner, voluteBack * shape.width},
		{bore, -.40 * half},
	}, wheelSides))
}

// facing turns a skin made with its eye at -z to face as the shape does.
func (shape voluteShape) facing(skin surface) surface {
	for i := range skin {
		for k := range skin[i] {
			skin[i][k] = shape.placed(skin[i][k])
		}
	}
	return outwardMechanismSkin(skin)
}

// skin is the snail, its duct and its cover plate, each closed.
func (shape voluteShape) skin(cut) surface {
	end := shape.leaving()
	rings := append(shape.scroll(end), shape.duct(end)...)
	skin := surface(geometry.Loft[face](rings))
	plate := shape.plate()
	// the inside of the passage, half way round the snail
	weldOne(plate, rings[voluteTurns/2][voluteSides/2])
	return append(skin, plate...)
}

// revolved is a closed loop of radius and height pairs turned about z.
func revolved(profile [][2]float64, sides int) surface {
	at := func(i, j int) maths.Vec {
		sine, cosine := math.Sincos(fullTurn * float64(i%sides) /
			float64(sides))
		point := profile[j%len(profile)]
		return maths.V(point[0]*cosine, point[0]*sine, point[1])
	}
	var skin surface
	for i := range sides {
		for j := range profile {
			skin = geometry.Quad(skin, at(i, j), at(i+1, j),
				at(i+1, j+1), at(i, j+1))
		}
	}
	return outwardMechanismSkin(skin)
}
