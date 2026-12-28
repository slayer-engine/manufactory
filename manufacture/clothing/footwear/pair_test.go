package footwear

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// flowered is the flowered pair with no feet in it.
func flowered(test *testing.T) *Pair {
	test.Helper()
	body, err := form.New("middling", form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	pair, err := Off("flower-low", body)
	if err != nil {
		test.Fatal(err)
	}
	return pair
}

// toeOf is the share of a shoe's toe that is more green than red, and the
// share that is much more red than green, as its cloth is cut.
func toeOf(test *testing.T, shoe *Shoe) (green, red float64) {
	test.Helper()
	print, err := textiles.PrintNamed(shoe.Row.Cap.Print)
	if err != nil {
		test.Fatal(err)
	}
	const half, stride, much = .045, .003, 1.9
	lay := shoe.lay(Part{Name: "cap", Stuff: shoe.Row.Cap.Stuff})
	heart := shoe.unrolled(shoe.foot.place(shoe.foot.at(shoe.foot.middle, spineTo*shoe.foot.long), spineTo*shoe.foot.long, 0), true)
	count := 0.0
	for x := -half; x <= half; x += stride {
		for y := -half; y <= half; y += stride {
			ink := print.At(heart.X+x+lay[0], heart.Y+y+lay[1])
			count++
			if ink[1] > ink[0] {
				green++
			}
			if ink[0] > much*ink[1] {
				red++
			}
		}
	}
	return green / count, red / count
}

// TestTheFloweredPairAreNotTwins
//
//	tests: Off, Shoe.lay, Shoe.unrolled
//	behaviour: the left toe is mostly green and the right mostly pink, from one print
//	added: 2026-12-24
func TestTheFloweredPairAreNotTwins(test *testing.T) {
	const mostly = .5
	pair := flowered(test)
	if green, _ := toeOf(test, pair[0]); green < mostly {
		test.Errorf("only %.2f of the left toe is green", green)
	}
	if _, red := toeOf(test, pair[1]); red < mostly {
		test.Errorf("only %.2f of the right toe is pink", red)
	}
}

// TestTwoLeftShoesAreTwins
//
//	tests: Shoe.lay
//	behaviour: a right shoe that does not know it is one is cut from the left's place
//	anti-test of: TestTheFloweredPairAreNotTwins
//	added: 2026-12-24
func TestTwoLeftShoesAreTwins(test *testing.T) {
	pair := flowered(test)
	pair[1].Right = false
	left, _ := toeOf(test, pair[0])
	if right, _ := toeOf(test, pair[1]); math.Abs(left-right) > .02 {
		test.Errorf("two left shoes are %.2f and %.2f green", left, right)
	}
}

// TestAShoeTippedOverShowsItsSole
//
//	tests: Shoe.rested, turned
//	behaviour: a shoe on its side comes to rest with its sole to the eye, within a quarter turn
//	added: 2026-12-24
func TestAShoeTippedOverShowsItsSole(test *testing.T) {
	const faces = .8 // of the way out of the sole that is toward the eye
	along := maths.XAxis.Neg()
	roll, pitch := flowered(test)[1].rested(along)
	sole := turned(along, roll, pitch)[2].Neg()
	if sole.Z < faces || math.Abs(pitch) > math.Pi/8 {
		test.Errorf("it rests rolled %.2f and pitched %.2f, and its sole faces %.2f of the way", roll, pitch, sole.Z)
	}
}

// TestAShoeStandingUpHidesItsSole
//
//	tests: turned
//	behaviour: with no roll the sole faces the ground
//	anti-test of: TestAShoeTippedOverShowsItsSole
//	added: 2026-12-24
func TestAShoeStandingUpHidesItsSole(test *testing.T) {
	if sole := turned(maths.XAxis.Neg(), 0, 0)[2].Neg(); sole.Y > -.999 {
		test.Errorf("the sole of a standing shoe faces %v", sole)
	}
}
