package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/scrith/scene/thing"
)

// AfterburnerPlume constructs the volumetric exhaust halo and shock-cell core
// for any nozzle exit frame, half-widths (width, height), throttle/afterburn
// state, phase offset, and deterministic engine seed. Consumers attach the
// returned volumes to any aircraft or engine display when lit.
func AfterburnerPlume(at maths.Subspace, width, height float64,
	burn Afterburn, phase float64, engineSeed uint64) []thing.Volume {
	return displayExhaust(at, width, height, burn, phase, engineSeed)
}

// displayExhaust places two optical fields at one outlet. The aspect
// describes the picture in that outlet's frame, with +Y aft; the
// afterburn gives its length, cells and brightness, by the larger of
// the outlet's two radii; the seed is the engine's own, so that no two
// plumes of an aircraft move alike. Each caller asks only when it is
// lit.
func displayExhaust(at maths.Subspace, width, height float64,
	burn Afterburn, phase float64, engineSeed uint64) []thing.Volume {
	reach, length, cells, glow := burn.plume(math.Max(width, height))
	halo := medium.Afterburner{RadiusX: width, RadiusZ: height,
		Length: reach, Phase: phase, Seed: engineSeed}
	speed, turbulence := burn.motion(halo)
	halo.Speed, halo.Turbulence = speed, turbulence
	core := halo
	core.Core, core.Cells, core.Length = true, cells, length
	faint := thing.NewVolume(halo, &thing.Material{
		Name: "exhaust halo",
		Glow: maths.RGB(2.4, .50, .16).Scale(glow * afterburnSheath),
	})
	bright := thing.NewVolume(core, &thing.Material{
		Name: "shock cells", Glow: maths.RGB(4.1, 2.6, 4.6).Scale(glow),
	})
	faint.Motion, bright.Motion = thing.Still(at), thing.Still(at)
	return []thing.Volume{faint, bright}
}

// displayNozzle gives the emitter the same local origin and axis as the
// outlet geometry. These extents are visual parameters.
func (p jetProfile) displayNozzle() (at maths.Subspace, width, height float64) {
	frame := p.hierarchy(nil).Frame
	if p.name == "f119" {
		return gadgetAt(0, .992*p.length, 0).Within(frame), .53 * p.radius, .38 * p.radius
	}
	throat := .67 * p.radius
	if p.name == "yj93" {
		throat = .72 * p.radius
	}
	return gadgetAt(0, p.length, 0).Within(frame), throat * .87, throat * .87
}

// exhaustForDisplay adds the exhaust field at the display nozzle’s position and dimensions.
func (row jetDisplay) exhaustForDisplay(made *good, from seed) {
	at, width, height := row.profile.displayNozzle()
	made.volumes = displayExhaust(at, width, height,
		row.afterburn.reaching(afterburnJetReach), 0,
		plumeSeed(from, 0))
}

// displayFlame keeps the stock exhaust cue in the same frame as the nozzle.
func (size j58Sizes) displayFlame(frame maths.Subspace, phase float64,
	burn Afterburn, engineSeed uint64) []thing.Volume {
	at := gadgetAt(0, size.Length, 0).Within(frame)
	radius := size.Nozzle.Exit
	return displayExhaust(at, radius, radius, burn, phase, engineSeed)
}

// plumeRow is the row of a display's seed that each engine's plume seed
// is sprouted from: eighty-one, which no plant's growth draws from.
// Picked by the plume work, 2026-12-16.
const plumeRow = 81

// plumeSeed is the seed of the plume of the engine at an index of a
// display grown from a seed: its own, so that the engines of one
// aircraft move out of step, and the same each time the display is made.
func plumeSeed(from seed, engine int) uint64 {
	return from.sprout(plumeRow, engine).number
}
