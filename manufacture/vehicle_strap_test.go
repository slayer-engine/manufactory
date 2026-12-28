// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// tuftedBack is a buttoned cushion half a metre wide.
func tuftedBack() cushion {
	plush := .75
	return vehiclePartSpec{Size: [3]float64{.53, .84, .17}, Seed: 50,
		Upholstery: &vehicleUpholstery{Buttons: [2]int{5, 7}, Button: .016, Plush: &plush}}.cushion()
}

// TestAStrapLiesOnItsCushion
//
//	tests: vehicleStrap.rings, vehicleStrap.webbed, vehicleStrap.check
//	behaviour: over a buttoned back a strap is never a millimetre into the
//	leather, touches it at least every 12 centimetres, and dips between the puffs,
//	bridging the pits its buttons are in. Its
//	skin and its stitches are closed. Anti-test: a tuck deeper than the cushion,
//	and a strap on a cushion that is not padded, are refused
//	ft:id=manufacture.vehicle_strap.lies
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStrapLiesOnItsCushion(t *testing.T) {
	back := tuftedBack()
	strap := vehicleStrap{Line: [][2]float64{{.138, .3}, {.142, .12}, {.105, -.24}},
		Wide: .045, Sewn: .052}
	if err := strap.check(back); err != nil {
		t.Fatal(err)
	}
	rings := strap.rings(back)
	low, high, since := math.Inf(1), math.Inf(-1), 0.0
	for _, ring := range rings {
		// how near the leather comes to any part of its width
		off := math.Inf(1)
		for k := range strapAcross {
			at := ring.at.Add(ring.side.Scale(strap.offset(k)))
			off = min(off, at.Z-back.laid(at.X, at.Y).Z)
		}
		since += strapStep
		if off < .003 {
			since = 0
		}
		if off < -.001 || since > .12 {
			t.Fatalf("at %.3f %.3f it is %.4f off the leather, %.3f since it touched",
				ring.at.X, ring.at.Y, off, since)
		}
		if math.Abs(ring.at.Y) < .1 {
			low, high = min(low, ring.at.Z), max(high, ring.at.Z)
		}
	}
	if high-low < .001 {
		t.Errorf("it dips by only %.4f", high-low)
	}
	for _, skin := range []surface{strap.webbed(rings, 0).form().surface,
		strap.stitches(rings[:14], .003).form().surface} {
		if open := unpairedEdges(skin); open != 0 {
			t.Errorf("%d edges are open", open)
		}
	}
	strap.Tuck[0] = .2
	if strap.check(back) == nil {
		t.Error("a tuck went through the cushion")
	}
	strap.Tuck[0], back.cover.Plush = 0, nil
	if strap.check(back) == nil {
		t.Error("a strap lay on a cushion with no padding")
	}
}

// TestAThrowIsFlatOnTopAndFoldsAsItHangs
//
//	tests: hung.place, hung.draped, vehicleThrow.check
//	behaviour: a blanket over an arm is flat along its top and folds by over a
//	centimetre at its lower hem. Its skin is closed, and a band of it lies on its
//	outside all the way. Anti-test: a band wider than the cloth is refused
//	ft:id=manufacture.vehicle_throw.folds
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAThrowIsFlatOnTopAndFoldsAsItHangs(t *testing.T) {
	throw := vehicleThrow{Over: [][2]float64{{-.07, -.2}, {-.06, 0}, {0, .05}, {.06, 0}, {.07, -.36}},
		Wide: .32, Thick: .013, Folds: .03}
	if err := throw.check(); err != nil {
		t.Fatal(err)
	}
	cloth := throw.hang(81)
	spread := func(i int) float64 {
		low, high := math.Inf(1), math.Inf(-1)
		for z := -.16; z <= .16; z += .004 {
			at, _ := cloth.place(i, z)
			off := at.X
			if i == cloth.top {
				off = at.Y
			}
			low, high = min(low, off), max(high, off)
		}
		return high - low
	}
	if top := spread(cloth.top); top > 1e-9 {
		t.Errorf("its top is not flat, by %.4f", top)
	}
	if hem := spread(len(cloth.line) - 1); hem < .01 {
		t.Errorf("its hem folds by only %.4f", hem)
	}
	band := throw
	band.Band = &[2]float64{-.05, -.02}
	for _, one := range []vehicleThrow{throw, band} {
		if open := unpairedEdges(one.hang(81).draped().form().surface); open != 0 {
			t.Errorf("%d edges are open", open)
		}
	}
	band.Band = &[2]float64{-.05, .3}
	if band.check() == nil {
		t.Error("a band was wider than its cloth")
	}
}

// TestWhatTheClothGuideShowsIsBuilt
//
//	tests: assess.ThrowExample, vehiclePartSpec.checkThrow, cushion.strapped
//	behaviour: the belt and blanket the guide gives an author to copy are made as
//	they stand. Anti-test: folds as deep as an arm is long are refused
//	ft:id=manufacture.vehicle_throw.guide_builds
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatTheClothGuideShowsIsBuilt(t *testing.T) {
	if err := exampleMade(t, massess.ThrowExample); err != nil {
		t.Error(err)
	}
	if exampleMade(t, massess.ThrowExample, "folds: 0.03", "folds: 0.8") == nil {
		t.Error("a blanket had folds of 0.8")
	}
}

// TestARodGoesRoundWhereTheSkinTurnsAway
//
//	tests: bentSkin.rodded, bentSkin.under
//	behaviour: a rod round a loop drawn on the front of a dome is one closed bar,
//	and its middle lies on the dome all the way. Anti-test: a line beside the
//	dome gives no rod
//	ft:id=manufacture.vehicle_rod.on_the_skin
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARodGoesRoundWhereTheSkinTurnsAway(t *testing.T) {
	ball := dome(1)
	// a dome faces z; seen from the rear its x and y are the view's
	one := vehicleTrace{Rod: .02, vehicleView: vehicleView{View: "rear", Loop: true, Curve: true,
		Line: [][2]float64{{.7, 0}, {0, .7}, {-.7, 0}, {0, -.7}}}}
	rod := ball.rodded(one).form().surface
	if open := unpairedEdges(rod); open != 0 || len(rod) == 0 {
		t.Fatalf("%d faces with %d open edges", len(rod), open)
	}
	for _, face := range rod {
		middle := face[0].Add(face[1]).Add(face[2]).Scale(1. / 3)
		at, _, found := ball.under(one.cutter().over(ball.surface),
			[2]float64{middle.X, middle.Y})
		if !found || middle.Sub(at).Len() > .06 {
			t.Fatalf("the rod is off the dome at %v", middle)
		}
	}
	one.Line = [][2]float64{{3, 3}, {4, 3}, {4, 4}}
	if len(ball.rodded(one).skin) != 0 {
		t.Error("a rod lay on nothing")
	}
}
