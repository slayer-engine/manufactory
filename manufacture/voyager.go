package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/research"
	"github.com/janearc/slayer/scene/thing"
)

// voyagerBusSides follows NASA's description of the electronics bus as a
// large ten-sided box. Other placements and surface colours are picked.
const voyagerBusSides = 10

const (
	voyagerRtgCount = 3
	voyagerBoomBays = 10
	voyagerDishRibs = 12
)

// voyagerRows gives both identical twin spacecraft one shared assembly.
// The mission numbers are identical; their separate kinds let sets identify
// the two probes without inventing different hardware.
func voyagerRows() map[string]maker {
	return map[string]maker{
		"voyager-1": voyagerMaker{},
		"voyager-2": voyagerMaker{},
	}
}

type voyagerMaker struct{}

func (maker voyagerMaker) made(from seed) (good, error) {
	return maker.madeAt(from, "quick")
}

func (voyagerMaker) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		//ninja:vow feint maker needs a value; Things refuses this one
		return good{}, errGood
	}
	around := int(spacecraftValue("sides-" + detail))
	// This assembly has many capped struts. Keep their shared tessellation
	// within Things' 100k-face flattening limit even at demo complexity.
	if around > 48 {
		around = 48
	}
	assembly := &instrumentAssembly{
		fine:   cut{around: around},
		object: good{dressed: voyagerLooks()},
	}
	voyagerMaker{}.bus(assembly)
	voyagerMaker{}.highGainAntenna(assembly)
	voyagerMaker{}.magnetometerBoom(assembly)
	voyagerMaker{}.radioAntennae(assembly)
	voyagerMaker{}.rtgBoom(assembly)
	voyagerMaker{}.scienceBoom(assembly)
	voyagerMaker{}.thrusters(assembly)
	object, err := assembly.finish(voyagerBounds())
	if err != nil {
		return good{}, err
	}
	return *object, nil
}

func voyagerLooks() looks {
	looks := spacecraftLooks("spitzer")
	looks[body] = thing.Diffuse("Voyager electronics bus", maths.RGB(.22, .16, .10))
	looks[spaceMirror] = thing.Polished("pale high-gain reflector",
		maths.RGB(.63, .67, .72), .14, 1.45)
	looks[spaceStructure] = &thing.Material{Name: "aluminium spacecraft truss",
		Colour: maths.RGB(.55, .59, .63), Gloss: .72, Metal: thing.Aluminium()}
	looks[spaceFoil] = thing.Polished("gold-toned thermal blanket",
		maths.RGB(.58, .34, .12), .28, 1.7)
	looks[spaceSecondary] = thing.Diffuse("instrument housings",
		maths.RGB(.42, .46, .5))
	looks[spacePanel] = thing.Diffuse("Voyager equipment panel",
		maths.RGB(.34, .39, .43))
	looks[spaceGold] = thing.Polished("gold-toned thermal hardware",
		maths.RGB(.62, .36, .13), .3, 1.6)
	return looks
}

func voyagerBounds() maths.Box {
	return maths.SegmentBox(maths.V(-14.1, -1.9, -7.4),
		maths.V(7.5, 4.0, 7.4), 0)
}

func (voyagerMaker) bus(assembly *instrumentAssembly) {
	diameter := research.Value("voyager-bus-diameter-metres")
	radius := diameter * spaceHalf
	height := 1.5 // picked bus height; only its diameter is measured
	previous := assembly.fine
	assembly.fine.around = voyagerBusSides
	assembly.add(turnedProfile{points: [][coordinatePair]float64{
		{0, -height * spaceHalf}, {radius, -height * spaceHalf},
		{radius, height * spaceHalf}, {0, height * spaceHalf},
	}}, maths.Local(), body)
	assembly.fine = previous

	// Ten individually faced equipment bays echo the documented bus sides.
	panelWidth, panelHeight, panelDepth := .48, .78, .045
	panelRadius := radius + .06
	for side := range voyagerBusSides {
		angle := fullTurn * (float64(side) + spaceHalf) / voyagerBusSides
		x, z := panelRadius*math.Cos(angle),
			-panelRadius*math.Sin(angle)
		pose := maths.NewSubspace(maths.V(x, -panelHeight*spaceHalf, z),
			maths.About(maths.YAxis, angle), spaceOne)
		assembly.boxAt(panelWidth, panelHeight, panelDepth,
			maths.V(-panelWidth*spaceHalf, 0, -panelDepth*spaceHalf),
			pose, spaceFoil)
		// Each bay is a separate panel. Its radial stand-off leaves a
		// visible seam above the bus shell without coplanar struts.
	}

	// The triangular feet sit below the bus. Their positions are picked;
	// NASA's 3.8 m height is measured from the central reflector structure
	// to the feet, not as a bounding box of the deployed booms.
	for foot := range 3 {
		angle := fullTurn * float64(foot) / 3
		upper := maths.V(.54*math.Cos(angle), -.56,
			.54*math.Sin(angle))
		toe := maths.V(1.12*math.Cos(angle), -1.78,
			1.12*math.Sin(angle))
		assembly.rod(upper, toe, .045, spaceStructure)
		assembly.rod(toe, toe.Add(maths.V(.28, 0, .12)), .035,
			spaceStructure)
	}
	assembly.rod(maths.V(0, -.73, 0), maths.V(0, -1.32, 0), .1,
		spaceStructure)
}

func (voyagerMaker) highGainAntenna(assembly *instrumentAssembly) {
	diameter := research.Value("voyager-hga-diameter-metres")
	radius := diameter * spaceHalf
	centre := maths.V(0, 2, 1.12) // picked offset from the bus
	depth, thickness := .39, .035 // picked reflector profile
	pose := maths.NewSubspace(centre, maths.About(maths.XAxis,
		math.Pi*spaceHalf), spaceOne)
	assembly.add(radioDish{radius: radius, depth: depth,
		thickness: thickness}, pose, spaceMirror)

	// Twelve rear ribs expose the dish's depth without putting capped
	// struts edge-to-edge around its reflector lip.
	for rib := range voyagerDishRibs {
		angle := fullTurn * float64(rib) / voyagerDishRibs
		rim := maths.V(radius*math.Cos(angle),
			centre.Y+radius*math.Sin(angle), centre.Z+depth-.10)
		// Stagger the inner ends around a small feed hub instead of
		// terminating twelve capped rods at one coincident point.
		apex := maths.V(.12*math.Cos(angle),
			centre.Y+.12*math.Sin(angle), centre.Z-.30)
		assembly.rod(apex, rim, .025, spaceStructure)
	}

	// The three-point support tower, central feed and circular subreflector
	// keep the dish readable as a communication antenna.
	for arm := range 3 {
		angle := fullTurn * float64(arm) / 3
		start := maths.V(.7*math.Cos(angle), .95,
			.7*math.Sin(angle))
		end := maths.V(.72*math.Cos(angle), centre.Y-.12,
			centre.Z-.18)
		assembly.rod(start, end, .045, spaceStructure)
	}
	assembly.rod(maths.V(0, centre.Y, centre.Z-.18),
		maths.V(0, centre.Y, centre.Z+.55), .035, spaceGold)
	assembly.rod(maths.V(0, centre.Y, centre.Z+.48),
		maths.V(0, centre.Y, centre.Z+.68), .085, spaceSecondary)
}

func (voyagerMaker) magnetometerBoom(assembly *instrumentAssembly) {
	length := research.Value("voyager-magnetometer-boom-metres")
	start, end := -research.Value("voyager-bus-diameter-metres")*spaceHalf,
		-research.Value("voyager-bus-diameter-metres")*spaceHalf-length
	halfWidth, halfHeight := .19, .19 // picked lattice section
	for _, y := range []float64{-halfHeight, halfHeight} {
		for _, z := range []float64{-halfWidth, halfWidth} {
			assembly.rod(maths.V(start, y, z), maths.V(end, y, z), .018,
				spaceStructure)
		}
	}
	step := length / voyagerBoomBays
	for bay := range voyagerBoomBays {
		// Shorten each diagonal just inside the longitudinal rails. The
		// small visual gap avoids coincident edges between capped struts.
		back := start - float64(bay)*step - .04
		front := start - float64(bay+1)*step + .04
		for _, side := range []float64{-spaceOne, spaceOne} {
			for _, face := range []float64{-spaceOne, spaceOne} {
				a := maths.V(back, side*halfHeight, face*halfWidth)
				b := maths.V(front, side*halfHeight,
					-face*halfWidth)
				assembly.rod(a, b, .014, spaceStructure)
			}
		}
	}

	// The instrument heads are two visible packages on the outboard lattice.
	for index, x := range []float64{end + .45, end + .02*length} {
		assembly.box(.34, .24, .32,
			maths.V(x, -.12, -.16), spaceSecondary)
		assembly.rod(maths.V(x, .12, 0),
			maths.V(x, .30+float64(index)*.08, 0), .025, spaceGold)
	}
}

func (voyagerMaker) radioAntennae(assembly *instrumentAssembly) {
	length := research.Value("voyager-radio-antennas-metres")
	for _, side := range []float64{-spaceOne, spaceOne} {
		root := maths.V(.54, .18, side*.08)
		run := maths.V(length/math.Sqrt(2), 0,
			side*length/math.Sqrt(2))
		assembly.rod(root, root.Add(run), .009, spaceStructure)
		assembly.rod(root.Add(run.Scale(.92)), root.Add(run), .025,
			spaceGold)
	}
	// Short, paired stays at the hinge make the V root look deployed.
	for _, side := range []float64{-spaceOne, spaceOne} {
		root := maths.V(.50, .18, side*.025)
		assembly.rod(root,
			root.Add(maths.V(0, side*.42, side*.42)), .025,
			spaceStructure)
	}
}

func (voyagerMaker) rtgBoom(assembly *instrumentAssembly) {
	length := research.Value("voyager-rtg-boom-metres")
	base := maths.V(.82, -.42, .1)
	end := base.Add(maths.V(length, 0, 0))
	assembly.rod(base, end, .035, spaceStructure)
	for _, z := range []float64{-.22, .22} {
		assembly.rod(base.Add(maths.V(0, 0, z)),
			end.Add(maths.V(0, 0, z)), .02, spaceStructure)
	}
	segment := length / voyagerRtgCount
	for unit := range voyagerRtgCount {
		startX := base.X + float64(unit)*segment + .07
		stopX := base.X + float64(unit+1)*segment - .07
		centreY := base.Y
		assembly.rod(maths.V(startX, centreY, 0),
			maths.V(stopX, centreY, 0), .25, spaceSecondary)
		// Cooling ribs and end rings belong to each of the three generator
		// cans; their spacing is authored because the sources give no sizes.
		for rib := range 4 {
			x := startX + (stopX-startX)*float64(rib+1)/5
			for spoke := range 8 {
				angle := fullTurn * float64(spoke) / 8
				point := maths.V(x, centreY+.27*math.Cos(angle),
					.27*math.Sin(angle))
				assembly.rod(point,
					point.Add(maths.V(.018, 0, 0)), .024, spaceGold)
			}
		}
		for _, x := range []float64{startX, stopX} {
			for spoke := range 12 {
				angle := fullTurn * float64(spoke) / 12
				point := maths.V(x, centreY+.27*math.Cos(angle),
					.27*math.Sin(angle))
				assembly.rod(point,
					point.Add(maths.V(.025, 0, 0)), .018, spaceStructure)
			}
		}
	}
}

func (voyagerMaker) scienceBoom(assembly *instrumentAssembly) {
	length := research.Value("voyager-science-boom-metres")
	base := maths.V(.08, .14, -.68)
	end := base.Add(maths.V(0, 0, -length))
	assembly.rod(base, end, .055, spaceStructure)
	// Movable scan platform with independent camera and spectrometer heads.
	platform := maths.V(end.X, end.Y+.12, end.Z)
	assembly.box(.92, .18, .58,
		platform.Add(maths.V(-.46, -.09, -.29)), spaceFoil)
	for _, at := range []maths.Vec{
		platform.Add(maths.V(-.29, .2, -.12)),
		platform.Add(maths.V(.02, .2, -.12)),
	} {
		assembly.rod(at, at.Add(maths.V(0, 0, -.34)), .1,
			spaceSecondary)
		assembly.rod(at.Add(maths.V(0, 0, -.34)),
			at.Add(maths.V(0, 0, -.43)), .04, spaceMirror)
	}
	assembly.box(.34, .31, .28,
		platform.Add(maths.V(.18, .18, .12)), spaceSecondary)
	assembly.box(.46, .08, .36,
		platform.Add(maths.V(-.23, -.18, .3)), spaceGold)
	// Optical calibration target on a small outboard bracket.
	assembly.rod(platform.Add(maths.V(.4, .05, .22)),
		platform.Add(maths.V(.70, .42, .32)), .025, spaceStructure)
	assembly.box(.34, .34, .035,
		platform.Add(maths.V(.53, .42, .30)), spacePanel)
}

func (voyagerMaker) thrusters(assembly *instrumentAssembly) {
	// NASA's flight report identifies sixteen attitude-control thrusters;
	// their exact nozzle placements here are a picked visual distribution.
	for nozzle := range 16 {
		angle := fullTurn * float64(nozzle) / 16
		at := maths.V(.92*math.Cos(angle), -.22,
			.92*math.Sin(angle))
		run := maths.V(.18*math.Cos(angle), -.10,
			.18*math.Sin(angle))
		assembly.rod(at, at.Add(run), .055, spaceGold)
	}
}
