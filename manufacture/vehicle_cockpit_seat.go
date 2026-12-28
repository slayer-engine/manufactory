package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The seats, in metres and degrees, from an ejection seat of the 1970s: half
// a metre wide, its head box as high as a helmet, its two rails behind.
const (
	seatRecline = 15.0
	seatDeep    = .42 // of the pan, front to back
	seatBack    = .60 // of the back cushion
	headTall    = .25
	headOver    = .62 // from the pan up to the head box, along the back
)

// ejectionSeat is a seat that leaves: a bucket with high sides and a firing
// handle on each, cushions, harness, a head box with the parachute in it and
// two prongs to break the glass, and the rails it goes up.
func ejectionSeat(work *cockpitWork, one cockpitCrew) {
	metal, black := enamel(cockpitColour{.055, .058, .06}), matt(cockpitBlack)
	cloth, web := matt(cockpitCloth), matt(cockpitWeb)
	// y goes up the back, and z forward is minus: the pan's own corner
	back := reclined(maths.V(one.eye.X, one.pan, one.back), -seatRecline)
	flat := reclined(maths.V(one.eye.X, one.pan, one.back), -6)
	// room over the head box, for a low roof
	head := min(headOver, one.eye.Y-one.pan-.10)

	work.block("seat", metal, flat, maths.V(0, -.075, -seatDeep/2),
		maths.V(.45, .15, seatDeep+.02), .02)
	for _, hand := range []float64{-1, 1} {
		// the bucket's sides, higher aft than forward
		work.block("seat", metal, flat, maths.V(hand*.222, .02, -seatDeep/2),
			maths.V(.035, .16, seatDeep), .012)
		work.block("seat", metal, back, maths.V(hand*.215, .26, .01),
			maths.V(.045, .52, .10), .015)
		// the firing handle: a yellow and black loop at the thigh
		var loop []maths.Vec
		for i := range 13 {
			sine, cosine := math.Sincos(math.Pi * float64(i) / 12)
			loop = append(loop, maths.V(hand*.222, .10+.055*sine,
				-seatDeep+.09-.05*cosine))
		}
		work.ribbon("seat-handles", matt(cockpitYellow), flat, maths.XAxis,
			.014, .014, loop...)
		work.block("seat-handle-bands", black, flat,
			maths.V(hand*.222, .155, -seatDeep+.09),
			maths.V(.017, .017, .022), .004)
		// the rails, from the floor to over the head box
		foot := one.floor - one.pan
		work.block("seat-rails", cockpitMatter{finish: "metal"}, back,
			maths.V(hand*.14, (head+headTall+foot)/2+.02, .125),
			maths.V(.045, head+headTall-foot-.04, .05), .008)
		// the prongs that go through the glass first
		work.block("seat", metal, back,
			maths.V(hand*.125, head+headTall+.012, .02),
			maths.V(.022, .055, .05), .008)
		// harness: over the shoulder, down the back, across the lap
		work.ribbon("harness", web, back, maths.ZAxis, .042, .006,
			maths.V(hand*.055, head+.01, .000), maths.V(hand*.075, head-.08, -.062),
			maths.V(hand*.085, .30, -.086), maths.V(hand*.075, .12, -.088),
			maths.V(hand*.035, .055, -.115))
		work.ribbon("harness", web, flat, maths.YAxis, .042, .006,
			maths.V(hand*.200, .06, -.06), maths.V(hand*.14, .085, -.12),
			maths.V(hand*.04, .080, -.16))
		work.ribbon("harness", web, flat, maths.YAxis, .042, .006,
			maths.V(hand*.150, .076, -.30), maths.V(hand*.075, .082, -.24),
			maths.V(hand*.02, .080, -.17))
		// side bolsters of the back
		work.block("seat-cushions", cloth, back, maths.V(hand*.165, .30, -.045),
			maths.V(.075, seatBack-.06, .085), .035)
	}
	work.block("seat", metal, back, maths.V(0, head/2, .055),
		maths.V(.40, head+.04, .09), .015)
	work.block("seat-cushions", cloth, back, maths.V(0, .31, -.030),
		maths.V(.29, seatBack, .080), .032)
	// two seams across the back cushion
	for _, y := range []float64{.20, .40} {
		work.block("harness", web, back, maths.V(0, y, -.0705),
			maths.V(.27, .006, .004), .0018)
	}
	work.block("seat-cushions", cloth, flat, maths.V(0, .035, -seatDeep/2-.01),
		maths.V(.39, .075, seatDeep-.02), .034)
	buckle := maths.V(0, .088, -.165)
	work.turned("seat-buckle", cockpitMatter{finish: "metal"},
		upended(buckle).Within(flat), [2]float64{.030, -.004},
		[2]float64{.030, .008}, [2]float64{.022, .013}, [2]float64{.010, .013})
	// the head box, wider at the top, and its pad
	work.block("seat", metal, back, maths.V(0, head+headTall*.36, .035),
		maths.V(.29, headTall*.80, .20), .025)
	work.block("seat", metal, back, maths.V(0, head+headTall*.80, .030),
		maths.V(.34, headTall*.42, .17), .025)
	work.block("seat-cushions", black, back, maths.V(0, head+headTall*.44, -.075),
		maths.V(.23, headTall*.66, .055), .024)
	// drogue tube on one side, sensor tube on the other
	work.ribbon("seat-rails", cockpitMatter{finish: "metal"}, back, maths.XAxis,
		.042, .042, maths.V(-.196, head-.10, .06), maths.V(-.196, head+headTall, .06))
	work.ribbon("seat-rails", cockpitMatter{finish: "metal"}, back, maths.XAxis,
		.028, .028, maths.V(.190, head-.02, .06), maths.V(.190, head+headTall+.03, .06))
}

// crewSeat is a seat that stays: a padded armchair on a pedestal, with a
// head rest and arms.
func crewSeat(work *cockpitWork, one cockpitCrew) {
	metal := cockpitMatter{finish: "gunmetal"}
	cloth, web := matt(cockpitCloth), matt(cockpitWeb)
	back := reclined(maths.V(one.eye.X, one.pan, one.back), -seatRecline)
	flat := reclined(maths.V(one.eye.X, one.pan, one.back), -5)
	head := min(headOver, one.eye.Y-one.pan-.10)
	work.block("seat", metal, back, maths.V(0, head/2, .045),
		maths.V(.42, head+.02, .05), .02)
	work.block("seat-cushions", cloth, back, maths.V(0, head/2, -.010),
		maths.V(.42, head-.02, .09), .04)
	work.block("seat-cushions", cloth, back, maths.V(0, head+.11, .010),
		maths.V(.27, .18, .085), .04)
	work.block("seat", metal, back, maths.V(0, head+.05, .045),
		maths.V(.12, .16, .03), .01)
	work.block("seat", metal, flat, maths.V(0, -.045, -seatDeep/2),
		maths.V(.45, .05, seatDeep+.02), .02)
	work.block("seat-cushions", cloth, flat, maths.V(0, .030, -seatDeep/2-.01),
		maths.V(.44, .11, seatDeep), .045)
	drop := one.pan - .06 - one.floor
	work.block("seat", metal, maths.NewSubspace(maths.V(one.eye.X, one.floor,
		one.back-seatDeep/2), maths.Identity, 1),
		maths.V(0, drop/2, 0), maths.V(.26, drop+.02, .28), .03)
	for _, hand := range []float64{-1, 1} {
		work.block("seat-cushions", matt(cockpitBlack), flat,
			maths.V(hand*.235, .20, -.17), maths.V(.05, .035, .28), .015)
		work.block("seat", metal, flat, maths.V(hand*.235, .10, -.03),
			maths.V(.022, .20, .04), .008)
		work.strap("harness", web, back, maths.XAxis, .045, .006,
			maths.V(hand*.07, head+.01, .05), maths.V(hand*.075, head+.012, .01),
			maths.V(hand*.085, head-.02, -.040), maths.V(hand*.09, head-.09, -.058),
			maths.V(hand*.09, .28, -.060), maths.V(hand*.06, .10, -.062))
	}
}
