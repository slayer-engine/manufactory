package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// The authored sizes of the shell's panels, lamps and hardware, in metres
// unless said otherwise.
const (
	// shellInset is a panel's size against its cell, leaving dark seams.
	shellInset = 0.95
	// shellTube and shellWhite are the radii of a lamp's lit face.
	shellTube, shellWhite = 0.020, 0.014
	// shellDiscReach covers a lamp's disc past rounding.
	shellDiscReach = 1.01
	// shellTubeAlong is how far a colour lamp stands towards its corner,
	// as a share, and shellBoltAlong the same for its bolt.
	shellTubeAlong, shellBoltAlong = 0.46, 0.80
	// shellTubeIn, shellWhiteIn and shellBoltIn are how far each stands
	// off the plate.
	shellTubeIn, shellWhiteIn, shellBoltIn = 0.022, 0.020, 0.012
	// shellCage and shellWhiteCage are the radii of the rims behind the
	// lamps, shellCageBack how far behind, and shellBolt a bolt's radius.
	shellCage, shellWhiteCage = 0.027, 0.019
	shellCageBack, shellBolt  = 0.004, 0.010
	// shellSides and shellBoltSides are the sides of those discs.
	shellSides, shellBoltSides = 8, 6
	// shellUpright is how near the vertical a facing may be before the
	// panel's own up is taken from across.
	shellUpright = 0.92
)

// porcupinePanels collects the shell's panels: the hardware as batches,
// and each lamp with its place on the contact pattern.
type porcupinePanels struct {
	plate, bolt, cage meshBatch
	// scale is the size of the lamps and bolts against the authored ones.
	scale  float64
	lamps  []lightrig.Lamp
	places [][2]float64
}

// newPorcupinePanels is no panels, with the hardware's looks, for panels of a scale.
func newPorcupinePanels(scale float64) *porcupinePanels {
	look := func(name string, colour maths.Light, gloss float64) meshBatch {
		return meshBatch{mat: &thing.Material{Name: name, Colour: colour,
			Gloss: gloss}}
	}
	panels := &porcupinePanels{
		scale: scale,
		plate: look("pshell matte iron plate",
			maths.RGB(0.075, 0.078, 0.085), 0.02),
		bolt: look("pshell worn brass bolt",
			maths.RGB(0.38, 0.27, 0.12), 0.05),
		cage: look("pshell weathered cage rim",
			maths.RGB(0.30, 0.32, 0.35), 0.08),
	}
	bolt := panels.bolt.mat
	bolt.Metal, bolt.Gloss, bolt.Satin = brassMetal(), .8, .4
	bolt.Film = &thing.Film{Index: 1.5, Thickness: 1, Absorbs: [3]float64{.16, .27, .48}}
	return panels
}

// panelAxes is the across and up of a panel that faces inward.
func panelAxes(inward maths.Vec) (right, up maths.Vec) {
	vertical := maths.YAxis
	if math.Abs(inward.Dot(vertical)) > shellUpright {
		vertical = maths.XAxis
	}
	right = vertical.Cross(inward).Unit()
	return right, inward.Cross(right).Unit()
}

// stamp adds one triangular panel facing inward: its plate, three bolts,
// the rims, and four lamps at a place on the pattern.
func (panels *porcupinePanels) stamp(corners [3]maths.Vec, inward maths.Vec,
	u, v float64) {
	centre := corners[0].Add(corners[1]).Add(corners[2]).Scale(1.0 / 3.0)
	toward := func(corner maths.Vec, share, in float64) maths.Vec {
		return centre.Add(corner.Sub(centre).Scale(share)).
			Add(inward.Scale(in))
	}
	for k := range corners {
		corners[k] = toward(corners[k], shellInset, 0)
	}
	panels.plate.addTriN(corners[0], corners[1], corners[2], inward)
	right, up := panelAxes(inward)
	for k, corner := range corners {
		bolt := toward(corner, shellBoltAlong, shellBoltIn*panels.scale)
		panels.bolt.addDiscN(bolt, inward, right, up, shellBolt*panels.scale,
			shellBoltSides)
		panels.lamp(toward(corner, shellTubeAlong, shellTubeIn*panels.scale), inward,
			k, shellCage*panels.scale)
	}
	panels.lamp(centre.Add(inward.Scale(shellWhiteIn*panels.scale)), inward,
		lightrig.ContactChannels-1, shellWhiteCage*panels.scale)
	panels.places = append(panels.places, [2]float64{u, v})
}

// lamp notes one lamp of a kind and adds the rim behind it.
func (panels *porcupinePanels) lamp(at, inward maths.Vec, kind int,
	rim float64) {
	right, up := panelAxes(inward)
	back := at.Add(inward.Scale(-shellCageBack * panels.scale))
	panels.cage.addDiscN(back, inward, right, up, rim, shellSides)
	panels.lamps = append(panels.lamps,
		lightrig.Lamp{At: at, Facing: inward, Kind: kind})
}

// board is the stamped lamps as a rig, driven by the contact pattern.
func (panels *porcupinePanels) board() (*lightrig.Board, error) {
	kinds := porcupineKinds("pshell", porcupineShellLights(),
		shellTube*panels.scale*shellDiscReach, shellWhite*panels.scale*shellDiscReach)
	rig, err := lightrig.NewNamedList(kinds, panels.lamps,
		lightrig.CellNames{Rows: 1, Columns: len(panels.places),
			Channels: porcupineChannels()})
	if err != nil {
		return nil, err
	}
	return lightrig.NewBoard(rig, lightrig.Contacts{
		Cells: len(panels.places), Period: porcupineLoop,
		Place: func(panel int) (u, v float64) {
			return panels.places[panel][0], panels.places[panel][1]
		}})
}

// emitPanels adds the hardware and the lamps' meshes to the object.
func (b *showcaseBuild) emitPanels(panels *porcupinePanels) {
	board, err := panels.board()
	if err != nil {
		b.trouble = err
		return
	}
	batches := lampBatches(board)
	for _, lamp := range panels.lamps {
		radius := shellTube * panels.scale
		if lamp.Kind == lightrig.ContactChannels-1 {
			radius = shellWhite * panels.scale
		}
		right, up := panelAxes(lamp.Facing)
		batches[lamp.Kind].addDiscN(lamp.At, lamp.Facing, right, up, radius,
			shellSides)
	}
	b.emitBatches(append([]*meshBatch{&panels.plate, &panels.bolt,
		&panels.cage}, batches...)...)
}

// porcupineShellLights is the shell's authored lights, red, green, blue
// and white, a little under the flat array's.
func porcupineShellLights() [4]porcupineLights {
	return [4]porcupineLights{
		porcupineSteps(maths.RGB(0.16, 0.03, 0.02), maths.RGB(0.26, 0, 0),
			maths.RGB(0.012, 0.004, 0.004),
			maths.RGB(0.95*1.15, 0.08, 0.05)),
		porcupineSteps(maths.RGB(0.03, 0.16, 0.08), maths.RGB(0, 0.26, 0),
			maths.RGB(0.004, 0.015, 0.008),
			maths.RGB(0.06, 0.85*1.1, 0.25)),
		porcupineSteps(maths.RGB(0.03, 0.08, 0.18),
			maths.RGB(0, 0.12, 0.26), maths.RGB(0.006, 0.010, 0.026),
			maths.RGB(0.06, 0.35, 1.15)),
		{colour: [4]maths.Light{maths.RGB(0.12, 0.07, 0.03),
			maths.RGB(1.0, 0.50, 0.16), maths.RGB(1.0, 0.72, 0.34),
			maths.RGB(0.68, 0.88, 1.0)},
			glow: [4]maths.Light{maths.RGB(0.03, 0.014, 0.005),
				maths.RGB(0.70, 0.30, 0.08), maths.RGB(1.7, 1.05, 0.40),
				maths.RGB(2.4, 3.0, 4.0)}},
	}
}
