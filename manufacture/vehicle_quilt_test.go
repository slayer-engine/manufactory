package manufacture

import (
	"math"
	"testing"
)

// TestAQuiltHasFolds: a loose quilt stands in folds and a tight one lies flat;
// both keep out of the bed, and keep the distance between their points.
//
// Anti-test: the same measure on a quilt with no slack finds no folds.
//
//	tests: vehicleBedding.fallen
//	behaviour: a loose quilt folds far more than a tight one, stays out of the bed and hardly stretches
//	added: 2026-12-22
func TestAQuiltHasFolds(t *testing.T) {
	q := vehicleBedding{Bed: [2]float64{2.15, 2.15}, Patches: [2]int{24, 20}, Patch: .083}
	folds := func(loose float64) (rough, stretch float64) {
		q.Loose = loose
		net := q.fallen(971)
		n := 0.0
		for j := 8; j < net.long-8; j++ {
			for i := 8; i < net.wide-8; i++ {
				p := net.at[j*net.wide+i]
				if p.Y < -quiltRound && math.Abs(p.X) < q.Bed[0]/2-.05 && math.Abs(p.Z) < q.Bed[1]/2-.05 {
					t.Fatalf("a point is %.3f m inside the bed", -p.Y)
				}
				rough += p.Y * p.Y
				stretch += math.Abs(net.at[j*net.wide+i+1].Sub(p).Len()/net.cell - 1)
				n++
			}
		}
		return math.Sqrt(rough / n), stretch / n
	}
	flat, _ := folds(0)
	loose, stretch := folds(.17)
	t.Logf("height: made %.4f m, slept in %.4f m; stretch %.3f", flat, loose, stretch)
	if loose < .015 || loose < 3*flat {
		t.Errorf("a loose quilt stands %.4f m and a made bed %.4f", loose, flat)
	}
	if stretch > .06 {
		t.Errorf("the cloth is stretched by %.3f", stretch)
	}
}

// insideFrame is the deepest any of a hanging quilt's cloth is inside the bedstead.
func insideFrame(frame [3]float64) float64 {
	const top, out = .172, .096
	q := vehicleBedding{Bed: [2]float64{2.15, 2.15}, Patches: [2]int{37, 27}, Patch: .083,
		Loose: .17, Shift: [2]float64{.13, .36}, Slept: .30, Wall: true, Frame: frame}
	deepest := 0.0
	for _, p := range q.fallen(971).at {
		deepest = max(deepest, min(-top-p.Y, q.Bed[0]/2+out-math.Abs(p.X), q.Bed[1]/2+out-math.Abs(p.Z)))
	}
	return deepest
}

// TestAQuiltHangsOutsideItsBedstead: cloth past the mattress goes over the rail.
//
// The friction of the rail holds a point a little back, so a hair is allowed.
//
//	tests: vehicleBedding.fallen
//	behaviour: cloth past the mattress goes over the bedstead's rail and not through it
//	added: 2026-12-22
func TestAQuiltHangsOutsideItsBedstead(t *testing.T) {
	if deep := insideFrame([3]float64{.172, .096, .612}); deep > .012 {
		t.Errorf("the cloth is %.4f m inside the bedstead", deep)
	}
}

// TestAQuiltWithNoBedsteadFallsStraight is the anti-test: told of no frame, the
// same cloth falls through where one would be.
//
//	tests: vehicleBedding.fallen
//	behaviour: told of no frame, the same quilt falls through where the bedstead would be
//	added: 2026-12-22
func TestAQuiltWithNoBedsteadFallsStraight(t *testing.T) {
	if deep := insideFrame([3]float64{}); deep < .05 {
		t.Errorf("the cloth is only %.4f m inside", deep)
	}
}

// poking is how much of a sheet stands over the quilt that lies on it.
func poking(knows bool) float64 {
	sheet := vehicleBedding{Bed: [2]float64{2.15, 2.15}, Patches: [2]int{24, 11}, Patch: .083,
		Loose: .12, Shift: [2]float64{0, -.3}}
	quilt := vehicleBedding{Bed: sheet.Bed, Patches: [2]int{24, 20}, Patch: .083, Loose: .17}
	high := sheet.heights(sheet.fallen(972))
	if knows {
		quilt.under = high
	}
	through, n := 0.0, 0.0
	for _, p := range quilt.fallen(971).at {
		if low := high.at(p.X, p.Z); low > -1 {
			n++
			if p.Y < low-sheetClear {
				through++
			}
		}
	}
	return through / n
}

// TestASheetStaysUnderItsQuilt: and the anti-test, that it would not by itself.
//
//	tests: vehicleBedding.fallen, vehicleBedding.heights
//	behaviour: a quilt told of its sheet stays on top of it, and one told of none does not
//	added: 2026-12-22
func TestASheetStaysUnderItsQuilt(t *testing.T) {
	if share := poking(true); share > .002 {
		t.Errorf("%.3f of the quilt is under the sheet", share)
	}
	if share := poking(false); share < .02 {
		t.Errorf("a quilt told of no sheet is under it in only %.3f of its places", share)
	}
}
