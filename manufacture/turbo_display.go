package manufacture

import "github.com/slayer-engine/scrith/maths"

// A display turbocharger's proportions, shares of its own wheel's radius:
// the reach is what the engines already leave room for, 1.28.
const (
	coverReach  = 1.28 // a volute's reach over its wheel
	coldBore    = .70  // the inlet, just over the inducer
	hotBore     = .66  // the outlet, just over the exducer
	housingDeep = .98  // a housing's width, to the port stations
	coldHose    = .30  // the compressor's outlet pipe
	hotPipe     = .34  // the turbine's inlet pipe
	wheelDeep   = .62  // the compressor wheel's length, within its snail
	heatedDeep  = .56  // the turbine wheel's length
)

// turboDisplay is where one turbocharger's two wheels stand, their radii,
// and where its compressor's outlet and turbine's inlet must reach.
type turboDisplay struct {
	cold, hot           maths.Vec
	compressor, turbine float64
	coldMouth, hotMouth maths.Vec
	// gate is which quarter of the compressor the wastegate sits in, -1
	// or 1 across and up, or nought for inboard and above.
	gate maths.Vec
}

// roundFrom shades smooth every part added since there were start parts.
func (a *gadgetAssembly) roundFrom(start int) {
	for i := start; i < len(a.object.parts); i++ {
		a.object.parts[i].shape = bentShape{a.object.parts[i].shape}
	}
}

// recordSides cuts a flat-shaded part finely enough that no flat shows.
const recordSides = 96

// finely cuts every part added since there were start parts that finely:
// the turned parts whose profiles are records keep their flat shading.
func (a *gadgetAssembly) finely(start int) {
	for i := start; i < len(a.object.parts); i++ {
		a.object.parts[i].fine.around = recordSides
	}
}

// turboHousings draws both snails, the bearing housing between them and
// the wastegate that bleeds gas past the turbine.
func (a *gadgetAssembly) turboHousings(set turboDisplay, cover slot) {
	c, h := set.compressor, set.turbine
	cold := newVolute(coverReach*c, coldBore*c, housingDeep*c).
		toward(set.coldMouth.Sub(set.cold), coldHose*c)
	a.add(bentShape{cold}, gadgetAt(set.cold.X, set.cold.Y, set.cold.Z),
		cover)
	hot := newVolute(coverReach*h, hotBore*h, housingDeep*h)
	hot.flip = -1
	a.add(bentShape{hot.toward(set.hotMouth.Sub(set.hot), hotPipe*h)},
		gadgetAt(set.hot.X, set.hot.Y, set.hot.Z), gadgetExhaust)
	start := len(a.object.parts)
	a.bearingHousing(set)
	if set.gate == (maths.Vec{}) {
		set.gate = maths.V(-cold.turn, 1, 0)
	}
	a.wastegate(set)
	a.roundFrom(start)
}

// bearingHousing joins the two snails: a waisted casting with a flange to
// each and an oil feed on top.
func (a *gadgetAssembly) bearingHousing(set turboDisplay) {
	c, h := set.compressor, set.turbine
	from := set.cold.Z + .15*c
	to := set.hot.Z - .15*h
	girth, half := .5*min(c, h), (to-from)/2
	middle := maths.V(set.cold.X, set.cold.Y, (from+to)/2)
	a.axialAt(middle, gadgetBlack, [2]float64{0, -half},
		[2]float64{1.3 * girth, -half}, [2]float64{1.3 * girth, -.6 * half},
		[2]float64{.75 * girth, -.6 * half},
		[2]float64{.75 * girth, .6 * half},
		[2]float64{1.3 * girth, .6 * half}, [2]float64{1.3 * girth, half},
		[2]float64{0, half})
	a.rod(middle, middle.Add(maths.V(0, 1.2*girth, 0)), .3*girth,
		gadgetHardware)
}

// wastegate is the actuator can on the compressor's shoulder and the rod
// it works the turbine's flap with.
func (a *gadgetAssembly) wastegate(set turboDisplay) {
	c, h := set.compressor, set.turbine
	across, up := set.gate.X, set.gate.Y
	can := set.cold.Add(maths.V(across*.78*c, up*.90*c, .30*c))
	// its rims are chamfered at 45 degrees, so they read as edges
	a.axialAt(can, gadgetHardware, [2]float64{0, -.20 * c},
		[2]float64{.18 * c, -.20 * c}, [2]float64{.27 * c, -.11 * c},
		[2]float64{.27 * c, .11 * c}, [2]float64{.18 * c, .20 * c},
		[2]float64{0, .20 * c})
	lever := set.hot.Add(maths.V(across*.62*h, up*.72*h, 0))
	a.rod(can, lever, .045*c, gadgetHardware)
}

// compressorWheelAt adds a compressor wheel with its eye forward.
func (a *gadgetAssembly) compressorWheelAt(at maths.Vec, r float64,
	role slot) {
	a.add(newCompressorWheel(r, wheelDeep*r),
		gadgetAt(at.X, at.Y, at.Z), role)
}

// turbineWheelAt adds a turbine wheel with its exducer aft.
func (a *gadgetAssembly) turbineWheelAt(at maths.Vec, r float64,
	role slot) {
	a.add(newTurbineWheel(r, heatedDeep*r),
		gadgetAt(at.X, at.Y, at.Z), role)
}
