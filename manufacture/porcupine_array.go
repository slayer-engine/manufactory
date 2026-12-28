package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/manufactory/manufacture/weldment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// porcupineArraySpec specifies a flat tessellated array of alternating upright
// and inverted equilateral triangular Porcupine cells (rows * cols total cells).
type porcupineArraySpec struct {
	Rows  int
	Cols  int
	Side  float64 // triangle edge length in metres
	Phase float64 // the contact pattern's phase at time nought, in [0..1)
}

// The authored sizes of the array's panels and lamps, in metres unless
// said otherwise.
const (
	// porcupineInset is the dark seam left round each panel.
	porcupineInset = 0.006
	// porcupineEmitterZ is how far the colour lamps stand off the plate.
	porcupineEmitterZ = 0.014
	// porcupineEmitter is a colour lamp's half width.
	porcupineEmitter = 0.024
	// porcupineWhiteShare is the white lamp's size against a colour one.
	porcupineWhiteShare = 0.72
	// porcupineWhiteLift is how far the white lamp stands above them.
	porcupineWhiteLift = 0.002
	// porcupineCorner is how far a colour lamp stands from its panel's
	// centre towards its corner, as a share.
	porcupineCorner = 0.54
	// porcupineFoot and porcupineTip are a lamp triangle's base below and
	// point above its place, in half widths.
	porcupineFoot, porcupineTip = 0.7, 1.05
	// porcupineReach covers the farthest corner of a lamp's triangle,
	// which is the root of one and porcupineFoot squared, 1.221.
	porcupineReach = 1.23
)

// checkPorcupineArray validates a porcupine-array part and fills its defaults.
// Count is the row count and Crowding, rounded, is the column count; either
// left at zero takes a default. Errors name the bound that was exceeded.
func checkPorcupineArray(spec vehiclePartSpec) (porcupineArraySpec, error) {
	rows := spec.Count
	if rows == 0 {
		rows = 250
	}
	cols := int(math.Round(spec.Crowding))
	if cols == 0 {
		cols = 400
	}
	side := spec.Size[0]
	if side <= 0 {
		side = 0.28
	}
	if rows < 2 || cols < 2 {
		return porcupineArraySpec{}, fmt.Errorf("porcupine-array requires rows >= 2 and cols >= 2")
	}
	if rows*cols > 250_000 {
		return porcupineArraySpec{}, fmt.Errorf("porcupine-array %d cells exceeds 250,000 safety limit", rows*cols)
	}
	// Accept animation phase from spec.Start[0] (default 0).
	phase := spec.Start[0]
	return porcupineArraySpec{Rows: rows, Cols: cols, Side: side, Phase: phase}, nil
}

// meshBatch accumulates disconnected front-facing triangles into one GPU-ready
// shape.Mesh per material bucket so 100,000 cells (400,000 emitters) upload as
// a few compact BVH meshes instead of millions of individual Thing transforms.
type meshBatch struct {
	verts []maths.Vec
	norms []maths.Vec
	faces [][3]int
	mat   *thing.Material

	// frame, when there is one, takes the thick pipes, to be welded as metal
	frame *weldment.Frame
	metal int
}

// addTri appends one flat triangle a, b, c to the batch. Its normal is fixed
// at +Z for all three corners, so the caller must wind the corners to face it.
func (m *meshBatch) addTri(a, b, c maths.Vec) {
	m.addTriN(a, b, c, maths.V(0, 0, 1))
}

// addLamp appends the triangle of a flat lamp of a half width at a place.
func (m *meshBatch) addLamp(at maths.Vec, half float64) {
	foot := at.Y - half*porcupineFoot
	m.addTri(maths.V(at.X-half, foot, at.Z), maths.V(at.X+half, foot, at.Z),
		maths.V(at.X, at.Y+half*porcupineTip, at.Z))
}

// emitBatches adds every batch that has faces to the object as one mesh.
func (b *showcaseBuild) emitBatches(batches ...*meshBatch) {
	for _, batch := range batches {
		if len(batch.faces) == 0 {
			continue
		}
		mesh, err := shape.NewSurfaceMesh(batch.verts, batch.faces, batch.norms)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{
			Shape: mesh, Material: batch.mat, Motion: thing.Still(maths.Local()),
		})
	}
}

// height is the height of one of the array's triangles.
func (spec porcupineArraySpec) height() float64 {
	return spec.Side * math.Sqrt(3) / 2.0
}

// origin is the centre of the box round the first panel.
func (spec porcupineArraySpec) origin() maths.Vec {
	halfStep := spec.Side * 0.5
	totalW := float64(spec.Cols+1) * halfStep
	totalH := float64(spec.Rows) * spec.height()
	return maths.V(-totalW*0.5+halfStep, -totalH*0.5+spec.height()*0.5, 0)
}

// panel is the three corners of the panel at a row and column, upright
// where they add to an even number and inverted elsewhere.
func (spec porcupineArraySpec) panel(row, col int) [3]maths.Vec {
	h, halfStep := spec.height(), spec.Side*0.5
	centre := spec.origin().Add(maths.V(float64(col)*halfStep,
		float64(row)*h, 0))
	base, apex := -h*0.5+porcupineInset, h*0.5-porcupineInset
	if (row+col)%2 != 0 {
		base, apex = -base, -apex
	}
	wide := halfStep - porcupineInset
	return [3]maths.Vec{centre.Add(maths.V(-wide, base, 0)),
		centre.Add(maths.V(wide, base, 0)), centre.Add(maths.V(0, apex, 0))}
}

// panelLamps is where a panel's red, green, blue and white lamps stand
// from the centre of the box round it.
func (spec porcupineArraySpec) panelLamps(col int) [4]maths.Vec {
	corners := spec.panel(0, col)
	box := spec.origin().Add(maths.V(float64(col)*spec.Side*0.5, 0, 0))
	centre := corners[0].Add(corners[1]).Add(corners[2]).Scale(1.0 / 3.0)
	var lamps [4]maths.Vec
	for k, corner := range corners {
		at := centre.Add(corner.Sub(centre).Scale(porcupineCorner))
		lamps[k] = at.Add(maths.V(0, 0, porcupineEmitterZ)).Sub(box)
	}
	lamps[3] = centre.
		Add(maths.V(0, 0, porcupineEmitterZ+porcupineWhiteLift)).Sub(box)
	return lamps
}

// rig is the array's lamps, four to a panel.
func (spec porcupineArraySpec) rig() (*lightrig.Array, error) {
	white := porcupineEmitter * porcupineWhiteShare
	kinds := porcupineKinds("parray", porcupineArrayLights(),
		porcupineEmitter*porcupineReach, white*porcupineReach)
	even, odd := spec.panelLamps(0), spec.panelLamps(1)
	channels := make([]lightrig.Channel, lightrig.ContactChannels)
	for k, name := range porcupineChannels() {
		channels[k] = lightrig.Channel{Name: name, Kind: k,
			Even: even[k], Odd: odd[k]}
	}
	return lightrig.NewArray(lightrig.Grid{Rows: spec.Rows,
		Columns: spec.Cols, Origin: spec.origin(),
		Column: maths.V(spec.Side*0.5, 0, 0),
		Row:    maths.V(0, spec.height(), 0),
		Facing: maths.V(0, 0, 1)}, kinds, channels)
}

// board is the array's lamps driven by the contact pattern, started at
// the spec's phase.
func (spec porcupineArraySpec) board() (*lightrig.Board, error) {
	rig, err := spec.rig()
	if err != nil {
		return nil, err
	}
	return lightrig.NewBoard(rig, lightrig.Contacts{
		Cells: spec.Rows * spec.Cols, Start: spec.Phase,
		Period: porcupineLoop,
		Place: func(cell int) (u, v float64) {
			u = (float64(cell%spec.Cols) + 0.5) / float64(spec.Cols)
			v = (float64(cell/spec.Cols) + 0.5) / float64(spec.Rows)
			return u, v
		}})
}

// porcupineArray builds a flat tessellated wall of rows*cols alternating △/▽
// triangular Porcupine cells (default 250*400 = 100,000 cells, 400,000
// addressable emitters): one mesh for the plate and one for each kind of
// lamp, lit from the rig's table.
func (b *showcaseBuild) porcupineArray(spec porcupineArraySpec) {
	board, err := spec.board()
	if err != nil {
		b.trouble = err
		return
	}
	plate := &meshBatch{mat: &thing.Material{Name: "parray matte iron plate",
		Colour: maths.RGB(0.055, 0.060, 0.068), Gloss: 0.02}}
	for row := range spec.Rows {
		for col := range spec.Cols {
			corners := spec.panel(row, col)
			plate.addTri(corners[0], corners[1], corners[2])
		}
	}
	lamps := lampBatches(board)
	rig := board.Rig()
	for number := range rig.Len() {
		lamp := rig.Lamp(number)
		half := porcupineEmitter
		if lamp.Kind == lightrig.ContactChannels-1 {
			half *= porcupineWhiteShare
		}
		lamps[lamp.Kind].addLamp(lamp.At, half)
	}
	b.emitBatches(append([]*meshBatch{plate}, lamps...)...)
}

// porcupineArrayLights is the flat array's authored lights, red, green,
// blue and white.
func porcupineArrayLights() [4]porcupineLights {
	return [4]porcupineLights{
		porcupineSteps(maths.RGB(0.18, 0.03, 0.02), maths.RGB(0.26, 0, 0),
			maths.RGB(0.015, 0.004, 0.004),
			maths.RGB(0.95*1.15, 0.08, 0.05)),
		porcupineSteps(maths.RGB(0.03, 0.18, 0.08), maths.RGB(0, 0.26, 0),
			maths.RGB(0.004, 0.018, 0.008),
			maths.RGB(0.06, 0.85*1.1, 0.25)),
		porcupineSteps(maths.RGB(0.03, 0.08, 0.20),
			maths.RGB(0, 0.12, 0.26), maths.RGB(0.006, 0.010, 0.028),
			maths.RGB(0.06, 0.35, 1.15)),
		// Center tube: dim warm amber -> hot blue-white when bright.
		{colour: [4]maths.Light{maths.RGB(0.14, 0.08, 0.03),
			maths.RGB(1.0, 0.50, 0.16), maths.RGB(1.0, 0.72, 0.34),
			maths.RGB(0.68, 0.88, 1.0)},
			glow: [4]maths.Light{maths.RGB(0.04, 0.018, 0.006),
				maths.RGB(0.75, 0.32, 0.08), maths.RGB(1.8, 1.1, 0.42),
				maths.RGB(2.6, 3.2, 4.2)}},
	}
}
