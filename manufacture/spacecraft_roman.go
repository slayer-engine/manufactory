package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// romanSolarPanels follows NASA's six-panel SASS, two fixed and four
// deployable: https://science.nasa.gov/missions/roman-space-telescope/building-roman/.
const romanSolarPanels = 6

const romanShade slot = spaceSecondary + 1
const romanSolarString slot = romanShade + 1

// roman builds the observatory around its published aperture and deployed
// envelope. Internal dimensions and component spacing are authored choices.
func (row spacecraft) roman(assembly *instrumentAssembly,
	size spacecraftSize,
) {
	row.romanOpticalAssembly(assembly, size)
	row.romanBus(assembly, size)
	row.romanSolarArray(assembly, size)
	row.romanHighGainAntenna(assembly, size)
}

// romanOpticalAssembly makes the long outer barrel, its pupil, and the
// primary and secondary mirrors visible from the open end.
func (row spacecraft) romanOpticalAssembly(a *instrumentAssembly,
	size spacecraftSize,
) {
	aperture := size.aperture
	radius := aperture * spacecraftValue("roman-barrel-radius")
	wall := aperture * spacecraftValue("roman-barrel-wall")
	length := aperture * spacecraftValue("roman-barrel-length")
	front := -size.length*spaceHalf + aperture*spaceHalf
	axis := maths.About(maths.XAxis, math.Pi*spaceHalf)
	pose := maths.NewSubspace(maths.V(spaceZero, spaceZero, front), axis, spaceOne)
	barrel := turnedProfile{points: [][coordinatePair]float64{
		{radius - wall, spaceZero}, {radius, spaceZero},
		{radius, length * spacecraftValue("roman-barrel-shoulder")},
		{radius * spacecraftValue("roman-barrel-rear-taper"), length},
		{radius*spacecraftValue("roman-barrel-rear-taper") - wall, length},
		{radius - wall, length * spacecraftValue("roman-barrel-shoulder")},
	}}
	a.add(barrel, pose, body)

	// The baffles and the central secondary supports are dark structural parts.
	for _, fraction := range []float64{.035, .08, .125, .17, .215, .26, .32, .40, .49, .60, .74} {
		at := front + length*fraction
		clearance := wall * 0.05
		ring := turnedProfile{points: [][coordinatePair]float64{
			{radius - wall*spacecraftValue("roman-baffle-opening"), spaceZero},
			{radius - wall*spacecraftValue("roman-baffle-opening"), wall},
			{radius - wall - clearance, wall},
			{radius - wall - clearance, spaceZero},
		}}
		a.add(ring, maths.NewSubspace(maths.V(spaceZero, spaceZero, at),
			axis, spaceOne), romanShade)
	}

	primaryAt := maths.V(spaceZero, spaceZero,
		front+length*spacecraftValue("roman-primary-depth"))
	primaryPose := maths.NewSubspace(primaryAt,
		maths.About(maths.XAxis, -math.Pi*spaceHalf), spaceOne)
	a.add(mirrorDish{radius: aperture * spaceHalf,
		depth: aperture * spacecraftValue("roman-mirror-depth")},
		primaryPose, spaceMirror)

	secondaryAt := maths.V(spaceZero, spaceZero,
		front+length*spacecraftValue("roman-secondary-position"))
	secondaryRadius := aperture * spacecraftValue("roman-secondary-radius")
	for spoke := range triangleCorners {
		angle := fullTurn * float64(spoke) / triangleCorners
		outer := maths.V(0.96*radius*math.Cos(angle),
			0.96*radius*math.Sin(angle), secondaryAt.Z)
		inner := maths.V(secondaryRadius*1.2*math.Cos(angle),
			secondaryRadius*1.2*math.Sin(angle), secondaryAt.Z)
		a.rod(outer, inner, aperture*spacecraftValue("roman-spider-radius"),
			spaceStructure)
	}
	secondaryPose := maths.NewSubspace(secondaryAt,
		maths.About(maths.XAxis, -math.Pi*spaceHalf), spaceOne)
	a.add(mirrorDish{radius: secondaryRadius,
		depth: aperture * spacecraftValue("roman-mirror-depth")},
		secondaryPose, spaceSecondary)

	row.romanApertureCover(a, size, front, radius)
}

// romanApertureCover approximates the deployed fabric canopy and side
// curtains seen in NASA's imagery. Panel proportions are visual estimates.
func (row spacecraft) romanApertureCover(a *instrumentAssembly,
	size spacecraftSize, front, radius float64,
) {
	aperture := size.aperture
	thick := aperture * .009
	lip := front - aperture*.48
	aft := front + aperture*.69
	tipWidth, rootWidth := radius*1.33, radius*1.04
	tipY, rootY := radius*1.27, radius*1.07
	romanShadePanel(a, [4]maths.Vec{
		maths.V(-tipWidth, tipY, lip), maths.V(tipWidth, tipY, lip),
		maths.V(rootWidth, rootY, aft), maths.V(-rootWidth, rootY, aft),
	}, maths.V(0, thick, 0))
	for _, side := range []float64{-spaceOne, spaceOne} {
		tip := maths.V(side*tipWidth, tipY, lip)
		root := maths.V(side*rootWidth, rootY, aft)
		lowerTip := maths.V(side*tipWidth, radius*.55, lip)
		lowerRoot := maths.V(side*rootWidth, -radius*.72, aft)
		seam := maths.V(0, -thick*.25, 0)
		romanShadePanel(a, [4]maths.Vec{tip.Add(seam), root.Add(seam), lowerRoot, lowerTip},
			maths.V(side*thick, 0, 0))
		a.rod(tip, root, thick*.50, romanShade)
		a.rod(lowerTip, lowerRoot, thick*.50, romanShade)
		// The folded skirts continue back along the sides of the barrel.
		skirtStart := maths.V(0, 0, thick*.65)
		skirtEnd := aft + aperture*.67
		romanShadePanel(a, [4]maths.Vec{
			root.Add(skirtStart), maths.V(side*radius*.94, radius*.93, skirtEnd),
			maths.V(side*radius*.94, -radius*.79, skirtEnd), lowerRoot.Add(skirtStart),
		}, maths.V(side*thick, 0, 0))
	}
}

func romanShadePanel(a *instrumentAssembly, rim [4]maths.Vec, offset maths.Vec) {
	var outer [4]maths.Vec
	centre := offset.Scale(.5)
	for i, corner := range rim {
		outer[i] = corner.Add(offset)
		centre = centre.Add(corner.Scale(.25))
	}
	var mesh surface
	mesh = quad(mesh, rim[0], rim[1], rim[2], rim[3])
	mesh = quad(mesh, outer[0], outer[1], outer[2], outer[3])
	for i := range rim {
		j := (i + 1) % len(rim)
		mesh = quad(mesh, rim[i], rim[j], outer[j], outer[i])
	}
	for i, face := range mesh {
		normal := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
		if normal.Dot(centre.Sub(face[0])) > 0 {
			mesh[i][1], mesh[i][2] = mesh[i][2], mesh[i][1]
		}
	}
	a.add(fixedSurface(mesh), maths.Local(), romanShade)
}

// romanBus models the avionics bus, instrument carrier, thermal blankets,
// and the visible service panels from NASA's assembled observatory views.
func (row spacecraft) romanBus(a *instrumentAssembly, size spacecraftSize) {
	aperture := size.aperture
	width := aperture * spacecraftValue("roman-bus-width")
	height := aperture * spacecraftValue("roman-bus-height")
	length := aperture * spacecraftValue("roman-bus-length")
	centre := aperture * spacecraftValue("roman-bus-center-z")
	front := centre - length*spaceHalf
	a.box(width, height, length,
		maths.V(-width*spaceHalf, -height*spaceHalf, front), body)

	// Six avionics units stand in for the visible module panels and
	// instrument-carrier faces. Their order is an authored layout.
	bayWidth := aperture * spacecraftValue("roman-bay-width")
	bayHeight := aperture * spacecraftValue("roman-bay-height")
	bayDepth := aperture * spacecraftValue("roman-bay-depth")
	for sideIndex := range 2 {
		side := -float64(spaceOne)
		if sideIndex == 1 {
			side = spaceOne
		}
		for bay := range 3 {
			z := front + aperture*spacecraftValue("roman-bay-first-z") +
				float64(bay)*aperture*spacecraftValue("roman-bay-step")
			x := side*width*spaceHalf - side*bayDepth
			a.box(bayDepth, bayHeight, bayWidth,
				maths.V(x-bayDepth*spaceHalf,
					height*spacecraftValue("roman-bay-y"), z), spaceFoil)
			a.box(bayDepth*spacecraftValue("roman-bay-rail"),
				bayHeight*spacecraftValue("roman-bay-rail"), bayWidth,
				maths.V(x-bayDepth*spaceHalf,
					height*spacecraftValue("roman-bay-y")+bayHeight,
					z), spaceStructure)
		}
	}

	// The Wide Field Instrument and Coronagraph sit under the carrier.
	moduleWidth := aperture * spacecraftValue("roman-instrument-width")
	moduleHeight := aperture * spacecraftValue("roman-instrument-height")
	moduleDepth := aperture * spacecraftValue("roman-instrument-depth")
	moduleY := -height*spaceHalf - moduleHeight
	for instrument := range 2 {
		x := -moduleWidth*spaceHalf + float64(instrument)*
			(moduleWidth+aperture*spacecraftValue("roman-instrument-gap"))*spaceHalf
		z := centre + aperture*spacecraftValue("roman-instrument-setback")
		a.box(moduleWidth, moduleHeight, moduleDepth,
			maths.V(x, moduleY, z), spaceStructure)
		// A shallow dark end panel identifies each separate instrument housing.
		a.box(moduleWidth*spacecraftValue("roman-instrument-face"),
			moduleHeight*spacecraftValue("roman-instrument-face"),
			aperture*spacecraftValue("roman-instrument-face-depth"),
			maths.V(x+moduleWidth*spacecraftValue("roman-instrument-face-inset"),
				moduleY+moduleHeight*spacecraftValue("roman-instrument-face-inset"),
				z+moduleDepth), spaceFoil)
	}

	// Pale and warm reflective blankets wrap the two long bus sides.
	blanketHeight := height * spacecraftValue("roman-blanket-height")
	blanketDepth := length * spacecraftValue("roman-blanket-depth")
	blanketThick := aperture * spacecraftValue("roman-blanket-thickness")
	for _, side := range []float64{-spaceOne, spaceOne} {
		x := side * (width*spaceHalf + blanketThick*spaceHalf)
		a.box(blanketThick, blanketHeight, blanketDepth,
			maths.V(x-blanketThick*spaceHalf,
				-blanketHeight*spaceHalf,
				centre-blanketDepth*spaceHalf), spaceFoil)
	}

	// Lower sunshades make two separate silver planes below the instruments.
	shieldWidth := aperture * spacecraftValue("roman-lower-shield-width")
	shieldDepth := aperture * spacecraftValue("roman-lower-shield-depth")
	shieldGap := aperture * spacecraftValue("roman-lower-shield-gap")
	shieldY := -height*spaceHalf - moduleHeight -
		aperture*spacecraftValue("roman-lower-shield-drop")
	for _, side := range []float64{-spaceOne, spaceOne} {
		a.box(shieldWidth, aperture*spacecraftValue("roman-lower-shield-thickness"),
			shieldDepth, maths.V(side*(shieldWidth+shieldGap)*spaceHalf-
				shieldWidth*spaceHalf, shieldY, centre-shieldDepth*spaceHalf), spaceFoil)
	}
}

// romanSolarArray makes the two fixed centre panels and four deployed
// panels in a single plane, each with a visible fine cell grid.
func (row spacecraft) romanSolarArray(a *instrumentAssembly,
	size spacecraftSize,
) {
	aperture := size.aperture
	width := aperture * spacecraftValue("roman-panel-width")
	depth := aperture * spacecraftValue("roman-panel-depth")
	thick := aperture * spacecraftValue("roman-panel-thickness")
	gap := aperture * spacecraftValue("roman-panel-gap")
	baseX := -(width*spacecraftValue("roman-panel-rows") + gap) * spaceHalf
	baseZ := aperture * spacecraftValue("roman-panel-first-z")
	height := aperture * spacecraftValue("roman-array-y")
	panels := romanSolarPanels
	for panel := range panels {
		rowIndex, column := panel/int(spacecraftValue("roman-panel-columns")),
			panel%int(spacecraftValue("roman-panel-columns"))
		x := baseX + float64(rowIndex)*(width+gap)
		z := baseZ + float64(column)*(depth+gap)
		at := maths.V(x, height, z)
		a.box(width, thick, depth, at, romanShade)
		row.romanSolarGrid(a, x, height+thick, z, width, depth, aperture)
	}

	// Four rails carry the array and tie it back into the instrument bus.
	rail := aperture * spacecraftValue("roman-array-rail-radius")
	for _, x := range []float64{baseX, baseX + width + gap} {
		start := maths.V(x+width*spaceHalf, height, baseZ-aperture*spacecraftValue("roman-panel-rail-aft"))
		end := maths.V(x+width*spaceHalf, height, baseZ+depth*3+
			gap*2+aperture*spacecraftValue("roman-panel-rail-forward"))
		a.rod(start, end, rail, spaceStructure)
	}
}

// romanSolarGrid gives each panel separate photovoltaic tiles. The tile
// subdivisions represent the reference appearance, not a flight inventory.
func (row spacecraft) romanSolarGrid(a *instrumentAssembly,
	x, y, z, width, depth, aperture float64,
) {
	const columns, rows = 16, 12
	pitchX, pitchZ := width/columns, depth/rows
	gap := aperture * .0015
	for column := range columns {
		slot := leaf
		if column >= columns/2 {
			slot = romanSolarString
		}
		for row := range rows {
			at := maths.V(x+float64(column)*pitchX+gap, y+.001,
				z+float64(row)*pitchZ+gap)
			a.box(pitchX-2*gap, .004, pitchZ-2*gap, at, slot)
		}
	}
}

// romanHighGainAntenna places the dish aft of the Solar Array Sun Shield.
func (row spacecraft) romanHighGainAntenna(a *instrumentAssembly,
	size spacecraftSize,
) {
	aperture := size.aperture
	base := maths.V(aperture*spacecraftValue("roman-antenna-x"),
		aperture*spacecraftValue("roman-antenna-base-y"),
		aperture*spacecraftValue("roman-antenna-base-z"))
	centre := maths.V(aperture*spacecraftValue("roman-antenna-x"),
		aperture*spacecraftValue("roman-antenna-height"),
		aperture*spacecraftValue("roman-antenna-z"))
	a.rod(base, centre, aperture*spacecraftValue("roman-antenna-mast-radius"),
		spaceStructure)
	dish := mirrorDish{radius: aperture * spacecraftValue("roman-antenna-radius"),
		depth: aperture * spacecraftValue("roman-antenna-depth")}
	pose := maths.NewSubspace(centre,
		maths.About(maths.ZAxis, -math.Pi*spaceHalf), spaceOne)
	a.add(dish, pose, spaceFoil)
	for spoke := range int(spacecraftValue("roman-antenna-spokes")) {
		angle := fullTurn * float64(spoke) /
			spacecraftValue("roman-antenna-spokes")
		innerRadius := aperture * spacecraftValue("roman-antenna-spoke-inner")
		start := centre.Add(maths.V(innerRadius*math.Cos(angle), spaceZero,
			innerRadius*math.Sin(angle)))
		end := centre.Add(maths.V(spacecraftValue("roman-antenna-radius")*aperture*
			math.Cos(angle), spaceZero,
			spacecraftValue("roman-antenna-radius")*aperture*math.Sin(angle)))
		a.rod(start, end, aperture*spacecraftValue("roman-antenna-spoke-radius"),
			spaceStructure)
	}
}
