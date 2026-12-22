package birds

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// A wing folded on a standing bird shows little of its arm: the coverts
// close over it in a shell of small tiles against the flank, and the flight
// feathers step out from under the shell's back edge. The shell is a flat
// closed form laid along the trunk by the trunk's own proportions, and the
// coverts are laid on it as on any skin.

// birdShellPoint is one section of the shell, in the trunk's shares: where
// it lies along it, how far below the spine and out from the middle its own
// middle is, and its half height and half thickness, of the trunk's depth
// and half width.
type birdShellPoint struct{ along, down, out, high, thick float64 }

// birdShell is the shell from its back edge to the bend of the wing; picked
// by eye from perched birds seen from the side and behind.
var birdShell = []birdShellPoint{
	{-.02, .30, .55, .16, .10},
	{.14, .32, .74, .30, .20},
	{.34, .36, .90, .40, .27},
	{.56, .39, .98, .44, .30},
	{.76, .40, .97, .41, .30},
	{.92, .40, .86, .31, .25},
	{1.00, .40, .74, .19, .16},
	{1.04, .40, .66, .06, .06},
}

const (
	birdShellRings     = 64
	birdShellSides     = 48
	birdTailCovertSlim = .55
	birdSecondaryStep  = .36 // how far the outermost secondary drops
	birdPrimaryStep    = .10
	birdPrimaryDrop    = .07 // the tips lie down along the tail
)

// birdUnderShell is whether a feather of group is hidden by the shell on a
// folded wing, whose tiles stand for it.
func birdUnderShell(group string) bool {
	switch group {
	case birdGreater, birdMedian, birdLesser, birdAlula, birdScapular:
		return true
	}
	return false
}

// birdFoldStep is what a folded flight feather's way gains so that the
// secondaries step down one behind another and are not one plate.
func birdFoldStep(feather birdFeather) maths.Vec {
	switch feather.group {
	case birdSecondary:
		return maths.V(0, birdSecondaryStep*(feather.share-.75), 0)
	case birdPrimary:
		return maths.V(0, birdPrimaryStep*(feather.share-.5)-birdPrimaryDrop, 0)
	}
	return maths.Vec{}
}

// foldCoat lays the coverts of both folded wings over their shells.
func (dress *birdDresser) foldCoat(frames []skeleton.Frame) {
	body := dress.body
	m := body.measures
	trunk, _ := body.bones.Find("synsacrum")
	contour := m.contour * m.length
	wing := body.colour("wing")
	last := len(birdShell) - 1
	for n, side := range birdSides {
		rows := make([][]maths.Vec, birdShellRings)
		for i := range rows {
			place := float64(i) / (birdShellRings - 1) * float64(last)
			j := min(int(place), last-1)
			t := place - float64(j)
			p, a, b, q := birdShell[max(j-1, 0)], birdShell[j],
				birdShell[j+1], birdShell[min(j+2, last)]
			ease := func(of func(birdShellPoint) float64) float64 {
				return birdCurve(of(p), of(a), of(b), of(q), t)
			}
			along := ease(func(s birdShellPoint) float64 { return s.along })
			down := ease(func(s birdShellPoint) float64 { return s.down })
			out := ease(func(s birdShellPoint) float64 { return s.out })
			high := ease(func(s birdShellPoint) float64 { return s.high })
			thick := ease(func(s birdShellPoint) float64 { return s.thick })
			rows[i] = make([]maths.Vec, birdShellSides)
			for k := range rows[i] {
				angle := 2 * math.Pi * float64(k) / birdShellSides
				up, off := math.Sin(angle), math.Cos(angle)
				// the top leans in over the back, as a wing lies
				rows[i][k] = frames[trunk].Apply(body.at(along,
					down-high*up, side.sign*(out+thick*off-
						.34*math.Max(0, up)*math.Max(0, up))))
			}
		}
		hide := newBirdHide(rows)
		under, to := body.colour("belly"), birdShellRings-5.0
		if body.feathered() {
			under, to = wing.Scale(.6), birdShellRings-3
		}
		dress.under = append(dress.under, birdUnder{hide, under})
		dress.cover(hide, birdCoat{from: 1, to: to,
			row: 300 + 100*n, stand: .085, rise: .0006,
			long: func(ring, _ float64) float64 {
				return contour * birdWay(1.55, .36, ring/birdShellRings*1.15)
			}, colour: func(ring, k float64) maths.Light {
				warm := .5 + .5*dress.chance(int(ring), int(k), 40+n)
				return wing.Scale(.8 + .8*warm)
			}, fringe: func(_, _ float64) maths.Light {
				return wing.Scale(3.2)
			}, edge: .15})
	}
}
