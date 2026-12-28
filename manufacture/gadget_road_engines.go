package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// A closed plate with an open centre, extruded along +Z. Both outlines
// have the same number of samples and circulate in the same direction.
type engineRingPlate struct {
	outside, inside []maths.Vec
	thickness       float64
}

// skin builds the faces of an engine plate from its inner and outer outlines.
func (plate engineRingPlate) skin(cut) surface {
	var skin surface
	back := maths.ZAxis.Scale(plate.thickness)
	for i, outer := range plate.outside {
		j := (i + 1) % len(plate.outside)
		next, inner, nextInner := plate.outside[j], plate.inside[i], plate.inside[j]
		skin = geometry.Quad(skin, outer, next, next.Add(back), outer.Add(back))
		skin = geometry.Quad(skin, inner, inner.Add(back), nextInner.Add(back), nextInner)
		skin = geometry.Quad(skin, outer, inner, nextInner, next)
		skin = geometry.Quad(skin, outer.Add(back), next.Add(back), nextInner.Add(back), inner.Add(back))
	}
	if geometry.Volume(skin) < 0 {
		for i := range skin {
			skin[i][1], skin[i][2] = skin[i][2], skin[i][1]
		}
	}
	return skin
}

// normals keeps the sharp profile edges of the plate visible.
func (plate engineRingPlate) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

const engineOutlinePoints = 72

// engineOutline samples an engine contour at uniformly spaced directions.
func engineOutline(at func(angle float64) maths.Vec) []maths.Vec {
	points := make([]maths.Vec, engineOutlinePoints)
	for i := range points {
		points[i] = at(2 * math.Pi * float64(i) / float64(len(points)))
	}
	return points
}

// engineCircle returns a circular contour at the requested radius.
func engineCircle(radius float64) []maths.Vec {
	return engineOutline(func(angle float64) maths.Vec {
		return maths.V(radius*math.Cos(angle), radius*math.Sin(angle), 0)
	})
}

// engineRoundedCase samples the rounded rectangular casing profile.
func engineRoundedCase(x, y float64) []maths.Vec {
	return engineOutline(func(angle float64) maths.Vec {
		sin, cos := math.Sincos(angle)
		scale := 1 / math.Sqrt(math.Hypot(cos*cos, sin*sin))
		return maths.V(scale*x*cos, scale*y*sin, 0)
	})
}

// engineAxial orients a component frame along the engine display axis.
func engineAxial(at maths.Vec) maths.Subspace {
	return maths.NewSubspace(at, maths.Rotation(maths.XAxis, math.Pi/2), 1)
}

// roadStand builds the support frame used beneath a road engine display.
func (a *engineModuleBuild) roadStand(width, height, depth float64) {
	a.feet(width, height, depth)
	for _, station := range []float64{-.26 * depth, .26 * depth} {
		a.casing(gadgetAt(0, .60*height, station), gadgetBlack,
			width, .57*height, .064, .012)
	}
}

// The rounded junction fills the outside of a bend between two pipes.
func (a *engineModuleBuild) displayElbow(at maths.Vec, radius float64, material slot) {
	profile := make([][2]float64, 9)
	for i := range profile {
		angle := math.Pi * float64(i) / float64(len(profile)-1)
		profile[i] = [2]float64{radius * math.Sin(angle), -radius * math.Cos(angle)}
	}
	profile[len(profile)-1][0] = 0
	a.turned(gadgetAt(at.X, at.Y, at.Z), material, profile...)
}

// The road engines' turbo, shares of its given radius: both wheels, where
// they stand along the shaft, and where the two pipes reach.
const (
	roadColdWheel = .74
	roadHotWheel  = .70
	roadColdAft   = -.40
	roadHotAft    = .55
	roadOutletX   = .75  // the compressor's outlet, out
	roadOutletY   = 1.05 // and up, to the charge pipe
	roadInletX    = -.32 // the turbine's inlet, inboard
	roadInletY    = .70  // and up, to the manifold's elbow
)

// displayTurbo is the whole turbocharger the four road-engine displays
// share, about a point on its shaft.
func (a *engineModuleBuild) displayTurbo(at maths.Vec, radius float64) {
	r := radius
	set := turboDisplay{cold: at.Add(maths.V(0, 0, roadColdAft*r)),
		hot:        at.Add(maths.V(0, 0, roadHotAft*r)),
		compressor: roadColdWheel * r, turbine: roadHotWheel * r,
		hotMouth: at.Add(maths.V(roadInletX*r, roadInletY*r, roadHotAft*r)),
		// the wastegate is outboard and below, clear of the manifold
		gate: maths.V(1, -1, 0)}
	set.coldMouth = set.cold.Add(maths.V(roadOutletX*r, roadOutletY*r, 0))
	a.turboHousings(set, gadgetCasting)
	a.compressorWheelAt(set.cold, set.compressor, gadgetHardware)
	a.turbineWheelAt(set.hot, set.turbine, gadgetFin)
}

type roadInline struct {
	cylinders, turbos int
	pitch             float64
	cover, block      maths.Light
}

// buildRB26 lays out the six-cylinder RB26 display.
func buildRB26(a *engineModuleBuild) {
	roadInline{6, 2, .123, maths.RGB(.59, .057, .043), maths.RGB(.22, .235, .255)}.build(a)
}

// buildSR20 lays out the four-cylinder SR20 display.
func buildSR20(a *engineModuleBuild) {
	roadInline{4, 1, .119, maths.RGB(.085, .106, .119), maths.RGB(.36, .385, .403)}.build(a)
}

// build assembles the configured inline engine and its external fittings.
func (spec roadInline) build(a *engineModuleBuild) {
	span := spec.pitch * float64(spec.cylinders)
	front, rear := -.5*span, .5*span
	a.tint(gadgetCover, spec.cover)
	a.tint(gadgetCasting, spec.block)
	a.module("stand", "", maths.Local(), maths.V(0, -.30, .11))
	a.roadStand(.52, .095, span+.10)
	a.module("sump", "", gadgetAt(0, .176, 0), maths.V(0, -.14, 0))
	a.casing(gadgetAt(0, .079, .01), gadgetBlack, .302, .103, span*.92, .036)

	a.module("block", "", gadgetAt(0, .37, 0), maths.Vec{})
	plane := maths.Rotation(maths.XAxis, -math.Pi/2)
	liner := engineRingPlate{engineRoundedCase(.137, .5*spec.pitch-.0008), engineCircle(.048), .255}
	for cylinder := range spec.cylinders {
		z := front + (float64(cylinder)+.5)*spec.pitch
		a.add(liner, maths.NewSubspace(maths.V(0, .195, z), plane, 1), gadgetCasting)
	}
	for _, side := range []float64{-1, 1} {
		a.casing(gadgetAt(side*.129, .166, 0), gadgetCasting, .037, .058, span*.93, .011)
	}

	a.module("rotating-assembly", "", gadgetAt(0, .232, 0), maths.V(-.55, .11, 0))
	a.module("crankshaft", "rotating-assembly", gadgetAt(0, .232, 0), maths.Vec{})
	a.axial(.232, gadgetHardware, j58Ring(0, .023, front-.07, front+.018)...)
	a.axial(.232, gadgetHardware, j58Ring(0, .029, rear-.019, rear+.068)...)
	for cylinder := range spec.cylinders {
		z := front + (float64(cylinder)+.5)*spec.pitch
		phase := fullTurn * float64(cylinder) / float64(spec.cylinders)
		pin := maths.V(.023*math.Sin(phase), .232+.023*math.Cos(phase), z)
		wrist := maths.V(0, .354+.023*math.Cos(phase), z)
		a.use("crankshaft")
		end := z - spec.pitch*.50
		a.axial(.232, gadgetHardware, j58Ring(0, .025, end-.027, end+.029)...)
		for _, side := range []float64{-1, 1} {
			station := z + side*.033
			axis := maths.V(0, .232, station)
			web := maths.V(pin.X, pin.Y, station)
			a.rod(axis, web, .025, gadgetFin)
		}
		a.turned(engineAxial(pin), gadgetHardware, j58Ring(0, .018, -.031, .031)...)
		a.module(fmt.Sprintf("rod-%d", cylinder+1), "rotating-assembly",
			engineAxial(pin), maths.V(-.11, .08, 0))
		a.rod(pin, wrist, .011, gadgetHardware)
		a.turned(engineAxial(pin), gadgetFin, j58Ring(.018, .027, -.014, .014)...)
		a.turned(engineAxial(wrist), gadgetHardware, j58Ring(0, .010, -.027, .027)...)
		a.module(fmt.Sprintf("piston-%d", cylinder+1), "rotating-assembly",
			gadgetAt(0, wrist.Y, z), maths.V(-.12, .255, 0))
		piston := gadgetAt(0, wrist.Y-.021, z)
		a.turned(piston, gadgetHardware, [2]float64{0, 0}, [2]float64{.044, 0},
			[2]float64{.045, .053}, [2]float64{.040, .059}, [2]float64{0, .061})
		for _, height := range []float64{.038, .045} {
			a.turned(piston, gadgetFin, j58Ring(.044, .046, height, height+.002)...)
		}
	}

	a.module("head", "", gadgetAt(0, .45, 0), maths.V(.04, .24, 0))
	a.casing(gadgetAt(0, .45, 0), gadgetHardware, .316, .118, span+.013, .028)
	a.module("camshafts", "head", gadgetAt(0, .57, 0), maths.V(0, .088, 0))
	for _, x := range []float64{-.073, .073} {
		a.rod(maths.V(x, .574, front+.018), maths.V(x, .574, rear-.018), .013, gadgetBlade)
		for c := range spec.cylinders {
			z := front + (float64(c)+.5)*spec.pitch
			a.turned(engineAxial(maths.V(x, .578, z)), gadgetFin, j58Ring(0, .025, -.015, .015)...)
		}
	}
	a.module("cam-cover", "head", gadgetAt(0, .57, 0), maths.V(0, .23, 0))
	for _, x := range []float64{-.073, .073} {
		a.casing(gadgetAt(x, .552, 0), gadgetCover, .143, .094, span+.008, .022)
		for c := range spec.cylinders {
			z := front + (float64(c)+.5)*spec.pitch
			a.rod(maths.V(x, .637, z), maths.V(x, .653, z), .009, gadgetHardware)
		}
	}

	a.module("front-drive", "", gadgetAt(0, .34, front), maths.V(0, .035, -.26))
	a.casing(gadgetAt(0, .213, front-.019), gadgetFin, .263, .338, .048, .028)
	a.axial(.232, gadgetBlade, j58Ring(0, .059, front-.105, front-.042)...)
	a.module("flywheel", "", gadgetAt(0, .232, rear), maths.V(0, .08, .28))
	a.axial(.232, gadgetHardware, j58Ring(.026, .137, rear+.038, rear+.061)...)
	a.axial(.232, gadgetFin, j58Ring(.123, .143, rear+.039, rear+.057)...)

	a.module("intake", "", gadgetAt(-.159, .52, 0), maths.V(-.28, .015, .11))
	var inlets []maths.Vec
	for c := range spec.cylinders {
		z := front + (float64(c)+.5)*spec.pitch
		inlets = append(inlets, maths.V(-.145, .507, z))
	}
	a.manifold(gadgetHardware, manifoldShape{ports: inlets,
		leave: maths.V(-1, 0, 0), runner: .023, body: .048, mouth: .04,
		trunk: []maths.Vec{maths.V(-.25, .515, front+span-.03),
			maths.V(-.25, .515, front), maths.V(-.25, .515, front-.075)}})

	a.module("exhaust", "", gadgetAt(.158, .497, 0), maths.V(.24, -.01, -.03))
	for turbo := range spec.turbos {
		station := front + span*(float64(turbo)+.5)/float64(spec.turbos)
		var ports []maths.Vec
		for c := range spec.cylinders {
			if c*spec.turbos/spec.cylinders == turbo {
				z := front + (float64(c)+.5)*spec.pitch
				ports = append(ports, maths.V(.15, .496, z))
			}
		}
		a.gathered(ports, maths.V(.252, .343, station), .075)
	}
	for turbo := range spec.turbos {
		z := front + span*(float64(turbo)+.5)/float64(spec.turbos)
		at := maths.V(.252, .343, z)
		a.module(fmt.Sprintf("turbo-%d", turbo+1), "exhaust", engineAxial(at), maths.V(.18, -.03, 0))
		a.displayTurbo(at, .075)
	}
}

// gathered is the exhaust manifold from a road engine's ports down into a
// turbocharger of a radius at a place. A single port takes a plain pipe.
func (a *engineModuleBuild) gathered(ports []maths.Vec, turbo maths.Vec,
	radius float64) {
	mouth := turbo.Add(maths.V(roadInletX*radius, roadInletY*radius,
		roadHotAft*radius))
	above := mouth.Add(maths.V(0, .05, 0))
	if len(ports) == 1 {
		a.displayPipe(.019, gadgetExhaust, ports[0],
			ports[0].Add(maths.V(.035, -.028, 0)),
			mouth.Add(maths.V(0, .025, 0)), mouth)
		return
	}
	a.manifold(gadgetExhaust, manifoldShape{ports: ports,
		leave: maths.V(1, 0, 0), runner: .019, body: .031,
		mouth: hotPipe * roadHotWheel * radius * 1.2, gather: true,
		trunk: []maths.Vec{above, mouth}})
}
