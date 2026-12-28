package manufacture

import (
	"time"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The porcupine's lamps are lit by level, and each kind's curve runs
// through four authored lights: off, dim, mid and bright.
const (
	// porcupineOffTo is the level up to which a lamp is off. It is above
	// the pattern's faint red, green and blue grid.
	porcupineOffTo = 0.04
	// porcupineDimAt, porcupineMidAt and porcupineBrightAt are where the
	// curve reaches each light. Their middles with the point before are
	// 0.08, 0.42 and 0.76, where the four levels used to change.
	porcupineDimAt    = 0.12
	porcupineMidAt    = 0.72
	porcupineBrightAt = 0.80
	// porcupineLoop is how long the contact pattern takes to come round.
	// Picked 2026-12-22.
	porcupineLoop = 8 * time.Second
)

// porcupineLights is one kind's body colour and glow at each of the four
// authored lights.
type porcupineLights struct {
	colour, glow [4]maths.Light
}

// curve is the lights as points on a curve of level.
func (lights porcupineLights) curve() lightrig.Curve {
	levels := [4]float64{porcupineOffTo, porcupineDimAt, porcupineMidAt,
		porcupineBrightAt}
	curve := make(lightrig.Curve, len(levels))
	for index, level := range levels {
		curve[index] = lightrig.Point{Level: level,
			Colour: lights.colour[index], Glow: lights.glow[index]}
	}
	return curve
}

// porcupineSteps is four lights that rise evenly from a base colour by a
// step, with a glow that rises evenly from the dim one and a faint off.
func porcupineSteps(base, step, off, glow maths.Light) porcupineLights {
	var lights porcupineLights
	for level := range lights.colour {
		lights.colour[level] = base.Add(step.Scale(float64(level)))
		lights.glow[level] = glow.Scale(float64(level))
	}
	lights.glow[0] = off
	return lights
}

// porcupineKinds is the four kinds of lamp, red, green, blue and white,
// with a reach for the three colours and one for the white.
func porcupineKinds(prefix string, lights [4]porcupineLights,
	colourSize, whiteSize float64) []lightrig.Kind {
	kinds := make([]lightrig.Kind, len(lights))
	for index, name := range []string{"r", "g", "b", "w"} {
		kinds[index] = lightrig.Kind{Name: prefix + "-" + name,
			Size: colourSize, Curve: lights[index].curve()}
	}
	kinds[len(kinds)-1].Size = whiteSize
	return kinds
}

// porcupineChannels names a panel's four lamps.
func porcupineChannels() []string {
	return []string{"red", "green", "blue", "white"}
}

// lampBatches makes one empty mesh batch for each kind of lamp on a
// board, painted and lit from its table.
func lampBatches(board *lightrig.Board) []*meshBatch {
	kinds := board.Rig().Kinds()
	batches := make([]*meshBatch, len(kinds))
	for index, kind := range kinds {
		batches[index] = &meshBatch{mat: &thing.Material{
			Name: kind.Name, Colour: kind.Curve[0].Colour,
			Texture: board.Paint(index), Shine: board.Shine(index),
		}}
	}
	return batches
}
