package visage

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// When the brows go up, the skin between them and the hair is gathered, and
// folds in lines across the forehead. The net is too coarse for a line, so they
// are drawn on the divided skin, as deep as the net under them has closed up:
// whatever gathers a forehead creases it, and a face at rest has none.

// How a forehead creases. Rows are the grid's, which are some twelve
// millimetres apart there; the rest is millimetres.
const (
	browRow, hairRow = 5, 1 // what is gathered is the skin between these
	templeColumn     = 8
	// creaseWide is half of how wide a crease is, in rows, and foldOut the
	// share of its depth by which the skin between two stands out.
	creaseWide, foldOut = .17, .3
	// deepest is a crease of the usual skin, and older what age adds to it.
	deepest, older = .8, .6
	// Skin that is gathered by less than smoothTo stays smooth, and one that is
	// gathered by creasedBy creases as deep as it will.
	smoothTo, creasedBy = 1.5, 7.5
)

// creaseRows are where the lines lie: closest over the brows, where the most
// skin is gathered.
var creaseRows = [...]float64{4.35, 3.5, 2.7, 2}

// foreheads are the skin between the crown and the brows, by its row and column.
var foreheads patches

// onGrid is a spot's row and column. The crown is over the first row, and what is
// inside a feature's rings is far from the forehead.
func onGrid(spot Spot) maths.Vec {
	switch spot.Part {
	case "":
		return maths.V(float64(spot.Row), float64(spot.Column), 0)
	case "crown":
		return maths.Vec{}
	}
	return maths.V(rowCount, 0, 0)
}

// findForehead finds the points between the crown and the brows, and round to
// the temples on both sides.
func findForehead(levels int) (*patch, error) {
	places, err := Over(levels, onGrid)
	if err != nil {
		return nil, err
	}
	return newPatch(levels, places, func(point int) bool {
		row, column := places[point].X, places[point].Y
		return row > hairRow && row < browRow && math.Abs(column) < templeColumn
	})
}

// gathered is by how much the skin over each column of the brows has closed up
// since the face was at rest, in millimetres, from the right temple to the left.
func (head *Head) gathered() (all [2*templeColumn + 1]float64, most float64) {
	frame := head.book.shaper.mould.frame
	rise := func(row, column int) float64 {
		point := frame.at(row, column)
		return head.net[point].Y - head.still.net[point].Y
	}
	for i := range all {
		column := i - templeColumn
		all[i] = rise(browRow, column) - rise(hairRow, column)
		most = max(most, all[i])
	}
	return all, most
}

// crease folds the forehead of a skin so finely divided, if what the face does
// gathers it.
func (head *Head) crease(points []maths.Vec, levels int) error {
	gathered, most := head.gathered()
	if levels < Fine || most <= smoothTo {
		return nil
	}
	found, err := foreheads.of(levels, findForehead)
	if err != nil {
		return err
	}
	deep, own := head.creased()
	found.raise(points, func(at maths.Vec) float64 {
		row, column := at.X, at.Y
		from := min(int(math.Floor(column))+templeColumn, len(gathered)-2)
		here := mix(gathered[from], gathered[from+1], column+templeColumn-float64(from))
		return deep * maths.Smooth(smoothTo, creasedBy, here) * folded(row, column, own)
	})
	return nil
}

// creased is how deep this person's forehead creases, and a number of their own
// that their lines are drawn by, for nobody's are anybody else's.
func (head *Head) creased() (deep, own float64) {
	const byBrow, byFace = .31, .17 // turns of the lines to a millimetre
	all := head.values[left]
	return deepest + older*all["age-brow"],
		byBrow*all["brow-height"] + byFace*all["face-width"]
}

// folded is how far out the creased skin stands at a place of the grid, from
// one deep in a crease to a little over nought between two. No line is ruled:
// each wanders, comes and goes, and ends where it likes.
func folded(row, column, own float64) float64 {
	const (
		wanders, slowly = .16, .37 // rows, and turns to a column
		comes, goes     = .85, .6  // the share it has, and gains or loses
		ends, fades     = 5.2, 2.4 // columns from the middle
		upper, lower    = .8, .4   // rows, at the hair and at the brows
	)
	made := foldOut
	for i, at := range creaseRows {
		line := own + 3.3*float64(i)
		at += wanders * noise.Gradient(1, slowly*column, line, .5)
		strong := comes + goes*noise.Gradient(2, slowly*column, line, .5)
		strong = max(0, min(1, strong)) * (1 - maths.Smooth(ends, ends+fades,
			math.Abs(column)-noise.Gradient(3, line, math.Copysign(.5, column), .5)))
		off := (row - at) / creaseWide
		made -= (1 + foldOut) * strong * math.Exp(-off*off)
	}
	return made * maths.Smooth(hairRow, hairRow+upper, row) *
		(1 - maths.Smooth(browRow-lower, browRow, row)) *
		(1 - maths.Smooth(ends, templeColumn, math.Abs(column)))
}
