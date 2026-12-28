package footwear

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"

	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// emptied is a pair of the wardrobe with no feet in it, off a form's.
func emptied(test *testing.T, name, build string) *Pair {
	test.Helper()
	body, err := form.New(build, form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	pair, err := Off(name, body)
	if err != nil {
		test.Fatal(err)
	}
	return pair
}

// part is a shoe's first part of a name.
func partOf(test *testing.T, shoe *Shoe, name string) Part {
	test.Helper()
	for _, part := range shoe.Parts() {
		if part.Name == name {
			return part
		}
	}
	test.Fatalf("%s has no %s", shoe.Row.Name, name)
	return Part{}
}

// TestEveryKindOfShoeIsWholeOnTheSlightForm
//
//	tests: Off, Shoe.Things
//	behaviour: cycling shoes, clogs, flip-flops, runners and lifters close on the slight form
//	added: 2026-12-27
func TestEveryKindOfShoeIsWholeOnTheSlightForm(test *testing.T) {
	checkWhole(test, "slight")
}

// TestEveryKindOfShoeIsWholeOnTheMiddlingForm
//
//	tests: Off, Shoe.Things
//	behaviour: cycling shoes, clogs, flip-flops, runners and lifters close on the middling form
//	added: 2026-12-27
func TestEveryKindOfShoeIsWholeOnTheMiddlingForm(test *testing.T) {
	checkWhole(test, "middling")
}

// checkWhole fits all pairs to the same standing body.
func checkWhole(test *testing.T, build string) {
	test.Helper()
	body, err := form.New(build, form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	for _, name := range []string{"cycling-shoes", "pink-clogs", "coral-flip-flops", "racing-runners",
		"lifting-shoes"} {
		pair, err := Off(name, body)
		if err != nil {
			test.Fatal(err)
		}
		for _, shoe := range pair {
			things, err := shoe.Things()
			if err != nil {
				test.Errorf("on the %s form: %v", build, err)
			}
			for _, one := range things {
				if !one.Shape.(*mesh.Mesh).Closed() {
					test.Errorf("on the %s form %s is open", build, one.Material.Name)
				}
			}
		}
	}
}

// through is how many holes there are right through a closed piece, by
// Euler's count of its corners, sides and faces.
func through(shape *solid.Shape) int {
	places := map[maths.Vec]bool{}
	for _, at := range shape.Points {
		places[at] = true
	}
	return (2 - (len(places) - len(shape.Faces)/2)) / 2
}

// between is how many places of some lines are between a shoe's two stays.
func between(shoe *Shoe, lines ...[]maths.Vec) (count int) {
	for _, line := range lines {
		for _, at := range line {
			if math.Abs(at.X-shoe.foot.at(shoe.foot.middle, at.Y)) < stayMiddle-stayHalf {
				count++
			}
		}
	}
	return count
}

// TestThreadKeepsToTheStays
//
//	tests: Shoe.stayThreads
//	behaviour: each stay has a thread of its own, and none of either is in the gap between the two
//	added: 2026-12-24
func TestThreadKeepsToTheStays(test *testing.T) {
	const least = 12 // places along one stay
	for _, name := range []string{"star-low", "lifting-shoes"} {
		shoe := emptied(test, name, "middling")[0]
		lines := shoe.stayThreads(shoe.Row.Stitch.In * millimetre)
		if len(lines) != 2 || len(lines[0]) < least || len(lines[1]) < least {
			test.Fatalf("%s has not a thread to each stay: %d lines", name, len(lines))
		}
		if count := between(shoe, lines...); count != 0 {
			test.Errorf("%s: %d places of its thread are between the stays", name, count)
		}
	}
}

// TestTheEdgeRoundTheLacesCrossesTheGap
//
//	tests: Shoe.stayEdge
//	behaviour: the one line round both stays, which a piping lies on, does go over the gap
//	anti-test of: TestThreadKeepsToTheStays
//	added: 2026-12-24
func TestTheEdgeRoundTheLacesCrossesTheGap(test *testing.T) {
	shoe := emptied(test, "lifting-shoes", "middling")[0]
	if between(shoe, shoe.stayEdge(shoe.Row.Stitch.In*millimetre)) == 0 {
		test.Error("the edge does not go from one stay to the other")
	}
}

// TestAClogsHolesGoThrough
//
//	tests: Shoe.opened, Shoe.Holes
//	behaviour: nearly every vent of a clog's top, and hole of a runner's knit, goes right through
//	added: 2026-12-24
func TestAClogsHolesGoThrough(test *testing.T) {
	const most = .85
	for name, least := range map[string]int{"pink-clogs": 14, "racing-runners": 150} {
		shoe := emptied(test, name, "middling")[0]
		want, found := shoe.Holes(shoe.Row.Open), through(partOf(test, shoe, "upper").Shape)
		if want < least || float64(found) < most*float64(want) {
			test.Errorf("%d holes go through the %s of %d", found, name, want)
		}
	}
}

// TestAClogWithNoHolesHasNone
//
//	tests: Shoe.opened
//	behaviour: the same clog with none asked for is one piece with nothing through it
//	anti-test of: TestAClogsHolesGoThrough
//	added: 2026-12-24
func TestAClogWithNoHolesHasNone(test *testing.T) {
	shoe := emptied(test, "pink-clogs", "middling")[0]
	shoe.Row.Open, shoe.Row.Charms = nil, nil
	if found := through(partOf(test, shoe, "upper").Shape); found != 0 {
		test.Errorf("a whole clog has %d holes", found)
	}
}

// TestAFlaredSoleComesToAPointBehind
//
//	tests: Shoe.soles, Shoe.flared
//	behaviour: a flare takes a trainer's sole two centimetres farther behind the heel, and narrow at the end
//	added: 2026-12-24
func TestAFlaredSoleComesToAPointBehind(test *testing.T) {
	const farther, end, narrow = .020, .010, .6
	reach := func(flare float64) (back, wide float64) {
		shoe := emptied(test, "trainers", "middling")[0]
		shoe.Row.Sole.Flare = flare
		back = math.Inf(1)
		points := partOf(test, shoe, "sole").Shape.Points
		for _, at := range points {
			_, along, _ := shoe.foot.flat(at)
			back = min(back, along)
		}
		low, high := math.Inf(1), math.Inf(-1)
		for _, at := range points {
			if across, along, _ := shoe.foot.flat(at); along < back+end {
				low, high = min(low, across), max(high, across)
			}
		}
		return back, high - low
	}
	back, wide := reach(26)
	usual, round := reach(0)
	if usual-back < farther || wide > narrow*round {
		test.Errorf("it goes %.3f m farther back, and is %.3f m wide there where a round one is %.3f", usual-back, wide, round)
	}
}

// TestAnOddPairDoNotMatch
//
//	tests: Shoe.material
//	behaviour: a stuff with a colour for the right shoe is two colours, and one without is one
//	added: 2026-12-24
func TestAnOddPairDoNotMatch(test *testing.T) {
	for name, odd := range map[string]bool{"odd": true, "matching": false} {
		var colours [2]maths.Light
		for k, shoe := range emptied(test, "trainers", "middling") {
			sole := shoe.Row.Sole.Stuff
			if odd {
				sole.Right = &[3]float64{.58, .82, .02}
			}
			stuff, err := shoe.material(Part{Name: "sole", Stuff: sole})
			if err != nil {
				test.Fatal(err)
			}
			colours[k] = stuff.Colour
		}
		if (colours[0] != colours[1]) != odd {
			test.Errorf("the soles of a pair that is %s are %v", name, colours)
		}
	}
}

// TestAShellFadesFromRedToWhite
//
//	tests: Fade.at, faded.Within
//	behaviour: the cycling shoe is red at the toe, purple in the middle and white at the heel
//	added: 2026-12-24
func TestAShellFadesFromRedToWhite(test *testing.T) {
	shoe := emptied(test, "cycling-shoes", "middling")[0]
	stuff, err := shoe.material(Part{Name: "upper", Stuff: shoe.Row.Upper})
	if err != nil {
		test.Fatal(err)
	}
	at := func(share float64) maths.Light { return stuff.Texture.At(maths.V(0, share*shoe.foot.long, 0)) }
	toe, middle, heel := at(.95), at(.56), at(.03)
	if toe.R < 5*toe.B || middle.B < middle.R || middle.G > .1 || heel.G < .7 {
		test.Errorf("the toe is %v, the middle %v and the heel %v", toe, middle, heel)
	}
}

// TestAFadeOfOneColourIsRefused
//
//	tests: Row.Check
//	behaviour: a fade with nothing to go to, and a charm with no hole, are refused
//	anti-test of: TestAShellFadesFromRedToWhite
//	added: 2026-12-24
func TestAFadeOfOneColourIsRefused(test *testing.T) {
	row, err := Named("cycling-shoes")
	if err != nil {
		test.Fatal(err)
	}
	row.Upper.Fade = &Fade{Stops: row.Upper.Fade.Stops[:1]}
	if row.Check() == nil {
		test.Error("a fade of one colour is let be")
	}
	clogs, err := Named("pink-clogs")
	if err != nil {
		test.Fatal(err)
	}
	clogs.Open = nil
	if clogs.Check() == nil {
		test.Error("a charm with no hole to go in is let be")
	}
}
