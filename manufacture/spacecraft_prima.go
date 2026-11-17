package manufacture

import (
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/maths"
)

// prima builds the open telescope, service bus, folded-looking layered shield,
// structural trusses and side antenna seen in NASA/JPL's selected concept.
// Only the 1.8 m primary is a NASA-reported scale; the outer layout is picked.
func (row spacecraft) prima(assembly *instrumentAssembly, size spacecraftSize) {
	aperture := size.aperture
	busHeight := aperture * primaValue("bus-height")
	busWidth := aperture * primaValue("bus-width")
	busDepth := aperture * primaValue("bus-depth")
	assembly.box(busWidth, busHeight, busDepth,
		maths.V(-busWidth*spaceHalf, -busHeight*spaceHalf, -busDepth), body)

	wall := aperture * primaValue("tube-wall")
	tubeLength := size.length
	outer := size.radius
	profile := []ComponentProfilePoint{
		{Radius: measure.Metres(outer), Height: measure.Metres(spaceZero)},
		{Radius: measure.Metres(outer), Height: measure.Metres(tubeLength)},
		{Radius: measure.Metres(outer - wall), Height: measure.Metres(tubeLength)},
		{Radius: measure.Metres(outer - wall), Height: measure.Metres(spaceZero)},
	}
	axis := maths.About(maths.XAxis, math.Pi*spaceHalf)
	pose := maths.NewSubspace(maths.V(spaceZero, spaceZero, spaceZero), axis, spaceOne)
	ComponentSpec{Form: ComponentDrum, Frame: pose,
		Radius: measure.Metres(outer), Height: measure.Metres(tubeLength),
		Smooth: true, Profile: profile}.appendTo(assembly, body)

	// Recess the primary behind the open tube lip so the concept reads as an
	// optical instrument rather than a capped cylinder.
	primaryZ := tubeLength * 0.88
	primary := mirrorDish{radius: aperture * spaceHalf,
		depth: aperture * primaValue("mirror-depth")}
	assembly.add(primary, maths.NewSubspace(maths.V(spaceZero, spaceZero, primaryZ),
		axis, spaceOne), spaceMirror)
	for arm := range triangleCorners {
		angle := fullTurn * float64(arm) / triangleCorners
		radial := maths.V(math.Cos(angle), math.Sin(angle), spaceZero)
		assembly.rod(radial.Scale(outer*spaceHalf),
			radial.Scale(aperture*spaceHalf).Add(maths.V(0, 0, primaryZ)),
			aperture*primaValue("strut-radius"), spaceStructure)
	}

	// The artist concept shows a broad, dark, folded-looking body behind the
	// telescope. Four separated convex kite plates stand in for its layers.
	layers := int(primaValue("shield-layers"))
	for layer := range layers {
		share := spaceOne - float64(layer)*primaValue("shield-contraction")
		outline := kite(size.span*spaceHalf*share,
			size.shieldLength*spaceHalf*share)
		plate := instrumentPlate{outline: outline,
			thickness: aperture * primaValue("shield-thickness")}
		z := -float64(layer) * aperture * primaValue("shield-layer-gap")
		assembly.add(plate, maths.NewSubspace(maths.V(spaceZero, spaceZero, z),
			axis, spaceOne), spaceFoil)
	}

	// Four picked struts tie the bus to the outer shield corners, leaving the
	// open front and the shield's wedge silhouette visible between them.
	halfX, halfY := size.span*spaceHalf, size.shieldLength*spaceHalf
	for _, side := range []float64{-spaceOne, spaceOne} {
		for _, aft := range []float64{-spaceOne, spaceOne} {
			assembly.rod(maths.V(side*busWidth*spaceHalf, aft*busHeight*spaceHalf,
				-busDepth*spaceHalf),
				maths.V(side*halfX*primaValue("truss-inset"),
					aft*halfY*primaValue("truss-inset"),
					-aperture*primaValue("shield-layer-gap")),
				aperture*primaValue("strut-radius"), spaceStructure)
		}
	}

	// A small side-mounted communications dish and its boom are visible in the
	// concept. Its diameter and exact mounting pose are visual choices.
	dishRadius := aperture * primaValue("antenna-radius")
	dishAt := maths.V(aperture*primaValue("antenna-x"),
		busHeight*primaValue("antenna-y"),
		-busDepth*primaValue("antenna-z"))
	assembly.rod(maths.V(0, spaceZero, -busDepth*spaceHalf),
		dishAt, aperture*primaValue("strut-radius"), spaceStructure)
	dishPose := maths.NewSubspace(dishAt, axis, spaceOne)
	assembly.add(mirrorDish{radius: dishRadius,
		depth: aperture * primaValue("antenna-depth")}, dishPose, spaceFoil)
}
