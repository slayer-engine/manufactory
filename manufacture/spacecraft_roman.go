package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// romanSolarPanels follows NASA's six-panel SASS, two fixed and four
// deployable: https://science.nasa.gov/missions/roman-space-telescope/building-roman/.
const romanSolarPanels = 6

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
	for _, fraction := range []float64{0.24, 0.49, 0.74} {
		at := front + length*fraction
		clearance := wall * 0.05
		ring := turnedProfile{points: [][coordinatePair]float64{
			{radius - wall*spacecraftValue("roman-baffle-opening"), spaceZero},
			{radius - wall*spacecraftValue("roman-baffle-opening"), wall},
			{radius - wall - clearance, wall},
			{radius - wall - clearance, spaceZero},
		}}
		a.add(ring, maths.NewSubspace(maths.V(spaceZero, spaceZero, at),
			axis, spaceOne), spaceStructure)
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

// romanApertureCover frames the deployed aperture with the dark visor panels.
func (row spacecraft) romanApertureCover(a *instrumentAssembly,
	size spacecraftSize, front, radius float64,
) {
	aperture := size.aperture
	depth := aperture * spacecraftValue("roman-cover-depth")
	thick := aperture * spacecraftValue("roman-cover-thickness")
	wide := radius * spacecraftValue("roman-cover-width")
	// A sun-facing hood runs aft from the upper rim without closing the pupil.
	a.box(wide, thick, depth,
		maths.V(-wide*spaceHalf, radius*spacecraftValue("roman-cover-rise"),
			front+aperture*spacecraftValue("roman-cover-setback")), spaceStructure)
	// The two side cheeks protect the entrance while leaving its centre open.
	cheek := aperture * spacecraftValue("roman-cover-cheek")
	for _, side := range []float64{-spaceOne, spaceOne} {
		x := side * (radius - cheek)
		a.box(cheek, radius*spacecraftValue("roman-cover-cheek-height"), depth,
			maths.V(x-cheek*spaceHalf, -radius*spaceHalf,
				front+aperture*spacecraftValue("roman-cover-setback")),
			spaceStructure)
	}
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
		a.box(width, thick, depth, at, leaf)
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

// romanSolarGrid adds the silver cell dividers visible on the dark panels.
func (row spacecraft) romanSolarGrid(a *instrumentAssembly,
	x, y, z, width, depth, aperture float64,
) {
	bar := aperture * spacecraftValue("roman-panel-grid-width")
	columns := int(spacecraftValue("roman-panel-grid-columns"))
	for column := 1; column < columns; column++ {
		atX := x + width*float64(column)/float64(columns) - bar*spaceHalf
		a.box(bar, bar, depth, maths.V(atX, y, z), spaceStructure)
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
