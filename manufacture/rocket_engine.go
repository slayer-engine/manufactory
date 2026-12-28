package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A rocket engine is one shape, whatever it flies on: a bell that opens
// from a narrow throat to a wide exit, a combustion chamber above the
// throat, and, on an engine fed by pumps, the pump, its ducts and the
// struts that carry its thrust up into the stage. Engines are data:
// stacks.yaml lists each type by its sizes, and every launcher that
// flies it, and the museum exhibits, build it from here.
//
// We leave the real thing in three places. Cooling tubes are flutes on
// one jacket, not hundreds of separate tubes. Plumbing is the few large
// ducts a person sees, not the hundred small lines. Each engine of a
// cluster is the same, where real clusters mirror their ducting.

// The nozzle is the part another reader of a made craft looks for. Each
// one is a thing of its own, its material named "nozzle", the engine's
// type and its number among the craft's nozzles, as "nozzle f-1 3". Its
// axis is straight up and down, the exhaust leaving downward: in the
// thing's shape bounds the exit plane is Min.Y, the axis runs through the
// middle of x and z, and the exit radius is half the width in x.
const nozzlePrefix = "nozzle "

// How a bell and its fittings are cut. All picked by eye.
const (
	bellSteps    = 24   // rings from the throat to the exit
	bellFlare    = 1.6  // a bell's slope at the throat over its mean: one is a cone, two ends parallel
	bellWall     = 0.03 // the wall, as a share of the exit radius
	fluteDepth   = 0.03 // how far a jacket's flutes sink, as a share of its radius
	fluteSides   = 8    // corners round one flute
	fluteStand   = 0.01 // how far a jacket stands off its nozzle, as a share of the radius
	ductRings    = 0.11 // the main duct's radius, as a share of the exit radius
	strutGirth   = 0.04 // a thrust strut's radius, as a share of the exit radius
	chamberSwell = 1.75 // a chamber's radius as a multiple of the throat's
)

// rocketEngine is one type of engine: the sizes of it, in metres.
type rocketEngine struct {
	Name string
	// Exit and Throat are diameters; Bell is the length from the exit to
	// the throat, and Length the whole engine to the top of its mount.
	Exit, Throat, Bell, Length float64
	// Jacket is the share of the bell, from the exit up, that is bare;
	// above it the bell is fluted with cooling tubes. One leaves it bare.
	Jacket float64
	Flutes int
	// Manifold asks for the turbine exhaust ring where the jacket ends,
	// as an F-1 has; Pumps for the turbopump and its ducts.
	Manifold, Pumps bool
	// Metal is the nozzle's look: material and finish, or paint.
	Material, Finish, Paint string
	Read                    string
	look, pale              *thing.Material
}

// sound checks a type's sizes and makes its looks.
func (engine *rocketEngine) sound() error {
	whose := "engine " + engine.Name
	if engine.Name == "" || engine.Read == "" {
		return fmt.Errorf("manufacture: stacks: an engine with no name, or " +
			"nowhere its sizes were read")
	}
	if !sound(engine.Exit) || !sound(engine.Throat) || !sound(engine.Bell) ||
		!sound(engine.Length) || !(engine.Throat < engine.Exit) ||
		!(engine.Bell < engine.Length) || !(engine.Jacket > spaceZero) ||
		!(engine.Jacket <= spaceOne) || engine.Flutes < spaceZero {
		return fmt.Errorf("manufacture: stacks: %s: exit %v, throat %v, "+
			"bell %v, length %v, jacket %v", whose, engine.Exit, engine.Throat,
			engine.Bell, engine.Length, engine.Jacket)
	}
	each := stackSection{Part: engine.Name, Material: engine.Material,
		Finish: engine.Finish, Paint: engine.Paint}
	look, err := each.look(whose)
	if err != nil {
		return err
	}
	engine.look = look
	pale, err := surfaceOf(whose, "aluminium", "weathered")
	if err != nil {
		return err
	}
	engine.pale = pale
	return nil
}

// bellRadius is the outer radius of a bell at a height above its exit:
// the exit radius at the lip, the throat's at the bell's length, curving
// as a contoured nozzle does.
func bellRadius(exit, throat, length, height float64) float64 {
	share := math.Min(math.Max(height/length, spaceZero), spaceOne)
	open := spaceOne - share
	return throat + (exit-throat)*(bellFlare*open-(bellFlare-spaceOne)*open*open)
}

// bellProfile is the closed section of a bell's wall, exit at height nought
// and throat at length: up the outside and down the inside, so that one can
// look up into it. The widest point is the lip, at exactly the exit radius.
func bellProfile(exit, throat, length, wall float64) [][2]float64 {
	wall = math.Min(wall, throat*spaceHalf)
	points := make([][2]float64, spaceZero, (bellSteps+spaceOne)*2)
	for step := range bellSteps + spaceOne {
		height := length * float64(step) / bellSteps
		points = append(points, [2]float64{
			bellRadius(exit, throat+wall, length, height), height})
	}
	for step := bellSteps; step >= spaceZero; step-- {
		height := length * float64(step) / bellSteps
		points = append(points, [2]float64{
			bellRadius(exit, throat+wall, length, height) - wall, height})
	}
	return points
}

// flutedBell is the jacket of cooling tubes round a bell: the bell's own
// contour from one height to another, stood a little out, its radius
// rising and falling round the axis, a crest for each tube.
type flutedBell struct {
	exit, throat, length, low, high float64
	flutes                          int
}

// flats says the flutes are its tubes, and not a circle cut coarsely.
func (flutedBell) flats() {}

// skin is the jacket as one closed wall.
func (shape flutedBell) skin(fine cut) surface {
	around := shape.flutes * fluteSides
	point := func(step, side int, inner bool) maths.Vec {
		height := shape.low + (shape.high-shape.low)*float64(step)/bellSteps
		radius := bellRadius(shape.exit, shape.throat, shape.length, height)
		turn := fullTurn * float64(side%around) / float64(around)
		ripple := (spaceOne + math.Cos(turn*float64(shape.flutes))) * spaceHalf
		out := radius * (spaceOne + fluteStand + fluteDepth*ripple)
		if inner {
			out = radius * (spaceOne - fluteDepth*spaceHalf)
		}
		return maths.V(out*math.Cos(turn), height, -out*math.Sin(turn))
	}
	var skin surface
	for side := range around {
		for step := range bellSteps {
			skin = quad(skin, point(step, side, false), point(step, side+1, false),
				point(step+1, side+1, false), point(step+1, side, false))
			skin = quad(skin, point(step, side, true), point(step+1, side, true),
				point(step+1, side+1, true), point(step, side+1, true))
		}
		skin = quad(skin, point(spaceZero, side, true), point(spaceZero, side+1, true),
			point(spaceZero, side+1, false), point(spaceZero, side, false))
		skin = quad(skin, point(bellSteps, side, false), point(bellSteps, side+1, false),
			point(bellSteps, side+1, true), point(bellSteps, side, true))
	}
	return skin
}

// ringProfile is a torus about the axis: a round section of the given
// girth whose middle runs at a radius and height.
func ringProfile(radius, height, girth float64) roundProfile {
	const corners = 96 // picked: round enough for a pipe
	points := make([][2]float64, corners)
	for corner := range points {
		turn := fullTurn * float64(corner) / corners
		points[corner] = [2]float64{radius + girth*math.Cos(turn),
			height + girth*math.Sin(turn)}
	}
	return roundProfile{turnedProfile{points: points}}
}

// pipe lays a duct smoothly through its points.
func (assembly *instrumentAssembly) pipe(radius float64, of slot,
	points ...maths.Vec,
) {
	path := make([][3]float64, len(points))
	for at, point := range points {
		path[at] = [3]float64{point.X, point.Y, point.Z}
	}
	assembly.add(mechanismSolid{Kind: "tube", Radius: radius, Path: path},
		maths.Local(), of)
}

// engineSlots are the matters an engine's fittings wear, shared by every
// engine of a craft; each nozzle has a matter of its own.
type engineSlots struct {
	nozzle, jacket, iron, duct slot
}

// rocketEngine hangs one engine with the middle of its exit at a place,
// pointing down, its pump turned outward to the angle given.
func (assembly *instrumentAssembly) rocketEngine(engine *rocketEngine,
	exit maths.Vec, turn float64, hidden bool, of engineSlots,
) {
	// what stands above the throat is left out where a skin would hide it,
	// and on an engine that has next to nothing there
	hidden = hidden || engine.Length-engine.Bell < engine.Bell*stubShare
	out, throat := engine.Exit*spaceHalf, engine.Throat*spaceHalf
	wall := out * bellWall
	at := maths.NewSubspace(exit, maths.Identity, spaceOne)
	assembly.add(roundProfile{turnedProfile{
		points: bellProfile(out, throat, engine.Bell, wall)}}, at, of.nozzle)
	full := assembly.fine.around >= spacecraftSides
	low := engine.Bell * engine.Jacket
	if engine.Jacket < spaceOne && engine.Flutes > spaceZero && full {
		assembly.add(flutedBell{exit: out, throat: throat + wall,
			length: engine.Bell, low: low, high: engine.Bell,
			flutes: engine.Flutes}, at, of.jacket)
		bands := []float64{engine.Jacket, (engine.Jacket + spaceOne) * spaceHalf}
		if engine.Manifold {
			bands = bands[spaceOne:] // the manifold stands where the first would
		}
		for _, share := range bands {
			height := engine.Bell * share
			radius := bellRadius(out, throat+wall, engine.Bell, height)
			assembly.add(ringProfile(radius*(spaceOne+fluteDepth), height,
				wall), at, of.iron)
		}
	}
	if hidden {
		if engine.Manifold && full {
			radius := bellRadius(out, throat+wall, engine.Bell, low)
			assembly.add(ringProfile(radius+out*ductRings, low, out*ductRings*1.3), at, of.duct)
		}
		return
	}
	// the chamber: a swelling above the throat and a domed injector head
	room := engine.Length - engine.Bell
	swell := math.Min(throat*chamberSwell, out)
	assembly.add(domed(throat+wall, swell, engine.Bell, engine.Bell+room*0.75), at, of.duct)
	if !full {
		return
	}
	// place is a point by the engine: outward, up and sideways.
	away := maths.V(math.Cos(turn), spaceZero, -math.Sin(turn))
	side := maths.V(-away.Z, spaceZero, away.X)
	place := func(outward, up, aside float64) maths.Vec {
		return exit.Add(away.Scale(outward)).Add(side.Scale(aside)).
			Add(maths.V(spaceZero, up, spaceZero))
	}
	top := engine.Length
	// the gimbal block and the struts that carry thrust into the stage
	assembly.rod(place(spaceZero, engine.Bell+room*0.75, spaceZero),
		place(spaceZero, top, spaceZero), swell*0.45, of.iron)
	for quarter := range 4 {
		corner := fullTurn * (float64(quarter) + spaceHalf) / 4
		assembly.rod(place(swell*math.Cos(corner), engine.Bell+room*0.55,
			swell*math.Sin(corner)), place(out*0.55*math.Cos(corner), top,
			out*0.55*math.Sin(corner)), out*strutGirth, of.iron)
	}
	duct := out * ductRings
	if engine.Manifold {
		radius := bellRadius(out, throat+wall, engine.Bell, low)
		assembly.add(ringProfile(radius+duct, low, duct*1.3), at, of.duct)
	}
	if !engine.Pumps {
		return
	}
	// the turbopump stands beside the chamber, its shaft upright
	stand := swell + out*0.22
	foot, head := engine.Bell+room*0.05, engine.Bell+room*0.8
	girth := out * 0.2
	for _, piece := range [][3]float64{{foot, foot + (head-foot)*0.3, 0.75},
		{foot + (head-foot)*0.3, foot + (head-foot)*0.7, 1},
		{foot + (head-foot)*0.7, head, 0.65}} {
		assembly.rod(place(stand, piece[0], spaceZero),
			place(stand, piece[1], spaceZero), girth*piece[2], of.iron)
	}
	// propellant ducts down into the pump, and pump to injector
	assembly.pipe(duct, of.duct, place(stand*0.7, top, out*0.45),
		place(stand, head+(top-head)*spaceHalf, out*0.15), place(stand, head, spaceZero))
	assembly.pipe(duct, of.duct, place(spaceZero, top, -out*0.55),
		place(stand*0.45, head+(top-head)*spaceHalf, -out*0.42),
		place(stand*0.9, foot+(head-foot)*spaceHalf, -girth))
	assembly.pipe(duct*0.8, of.duct, place(stand, foot+(head-foot)*spaceHalf, girth),
		place(swell, engine.Bell+room*0.65, swell*0.9),
		place(spaceZero, engine.Bell+room*0.6, swell*0.7))
	if engine.Manifold {
		radius := bellRadius(out, throat+wall, engine.Bell, low)
		assembly.pipe(duct*1.3, of.duct, place(stand, foot, spaceZero),
			place((radius+stand)*spaceHalf+duct, (foot+low)*spaceHalf, duct),
			place(radius+duct, low, spaceZero))
	}
}

// stubShare is how little of an engine above its throat, against its
// bell, is too little to draw.
const stubShare = 0.15 // picked

// domed is a vessel about the axis: it opens from a neck at its foot into
// a round shoulder, runs straight and closes in a dome.
func domed(neck, swell, foot, head float64) roundProfile {
	rise := math.Min(swell*0.7, (head-foot)*spaceHalf)
	const steps = 36 // picked: a quarter turn in this many shows no flats
	points := [][2]float64{{spaceZero, foot}}
	for step := range steps + spaceOne {
		turn := math.Pi / 2 * float64(step) / steps
		points = append(points, [2]float64{neck + (swell-neck)*math.Sin(turn),
			foot + rise*(spaceOne-math.Cos(turn))})
	}
	for step := range steps + spaceOne {
		turn := math.Pi / 2 * float64(step) / steps
		points = append(points, [2]float64{swell * math.Cos(turn),
			head - rise + rise*math.Sin(turn)})
	}
	points[len(points)-spaceOne][0] = spaceZero
	return roundProfile{turnedProfile{points: points}}
}

// spacecraftSides is the fewest sides round a craft at which its small
// fittings are drawn at all: coarser cuts keep the silhouette only.
const spacecraftSides = 48 // picked: the quick view's cut

// The solids an engine's bell is in a mechanism's file, as a museum's
// engine is: the nozzle itself, and the jacket of cooling tubes round it.
// Radius is the exit's, Bore the throat's and Length the bell's; the exit
// faces +z, the solid's middle half way along. A jacket's Taper is the
// share of the bell, from the exit, that it leaves bare.
const (
	solidBell       = "bell"
	solidBellJacket = "bell-jacket"
	exhibitFlutes   = 44 // picked: cooling tubes round an exhibit's jacket
)

// validBell is whether a bell's or a jacket's sizes can be built.
func (solid mechanismSolid) validBell() bool {
	jacket := solid.Kind == solidBellJacket
	return sound(solid.Radius) && sound(solid.Length) && sound(solid.Bore) &&
		solid.Bore < solid.Radius && solid.Size == [3]float64{} && solid.SweepDeg == 0 &&
		(!jacket && solid.Taper == 0 || jacket && solid.Taper > 0 && solid.Taper < 1)
}

// bell is a mechanism's bell or jacket in its own space.
func (solid mechanismSolid) bell(fine cut) surface {
	wall := solid.Radius * bellWall
	var shape form = roundProfile{turnedProfile{
		points: bellProfile(solid.Radius, solid.Bore, solid.Length, wall)}}
	if solid.Kind == solidBellJacket {
		shape = flutedBell{exit: solid.Radius, throat: solid.Bore + wall,
			length: solid.Length, low: solid.Length * solid.Taper,
			high: solid.Length, flutes: exhibitFlutes}
	}
	// built exit at nought and throat up +y; turned so the exit faces +z
	return shape.skin(fine).placed(maths.NewSubspace(maths.V(0, 0, solid.Length/2),
		maths.Rotation(maths.XAxis, -math.Pi/2), 1))
}
