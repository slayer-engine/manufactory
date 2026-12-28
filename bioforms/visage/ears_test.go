// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// earGoes is how far out from the head the top of the left ear and its lobe go
// when a number goes from one value to another, in millimetres.
func earGoes(t *testing.T, name string, from, to float64) (top, lobe float64) {
	t.Helper()
	before := withNumbers(t, map[string]float64{name: from}).Landmarks()
	after := withNumbers(t, map[string]float64{name: to}).Landmarks()
	return after["left-ear-top"].X - before["left-ear-top"].X,
		after["left-ear-lobe"].X - before["left-ear-lobe"].X
}

// TestAnEarsTopStandsOutByItself
//
//	tests: topMove, shaper.shapeEars
//	behaviour: the number takes the top of the ear out nearly all the way it
//	  says, and in when it is less than nought, and leaves the lobe
//	ft:id=bioforms.visage.an_ears_top_stands_out_by_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnEarsTopStandsOutByItself(t *testing.T) {
	for _, more := range []float64{5, -2} { // millimetres
		top, lobe := earGoes(t, "ear-top-out", 0, more)
		if share := top / more; share < .75 || share > 1 {
			t.Errorf("asked for %g mm more, the top goes %.2f", more, top)
		}
		if lobe > .1 || lobe < -.1 {
			t.Errorf("the lobe goes with it, %.2f mm", lobe)
		}
	}
}

// TestAWholeEarTakesItsLobe
//
//	tests: earStand.shaped
//	behaviour: the number for the whole ear takes its lobe out too, so that
//	  the ruler tells the one number from the other
//	anti-test of: TestAnEarsTopStandsOutByItself
//	ft:id=bioforms.visage.a_whole_ear_takes_its_lobe
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWholeEarTakesItsLobe(t *testing.T) {
	// the lobe's mark is its lowest place, and between these it is one place
	const from, to = 24, 30
	if top, lobe := earGoes(t, "ear-out", from, to); top < 1 || lobe < 1 {
		t.Errorf("the top goes %.2f mm and the lobe %.2f", top, lobe)
	}
}

// earRingsOf is which ring of an ear each place of a fine skin is of, and
// nought for a place of the head.
func earRingsOf(t *testing.T) []maths.Vec {
	t.Helper()
	rings, err := Over(Fine, func(spot Spot) maths.Vec {
		if spot.Part != "ear" {
			return maths.Vec{}
		}
		return maths.V(float64(spot.Ring), 0, 0)
	})
	if err != nil {
		t.Fatal(err)
	}
	return rings
}

// showsThrough counts the places in the furrow of the left ear that have the
// head, or the ear's own back, outside them as seen from the side.
func showsThrough(skin Skin, rings []maths.Vec) int {
	const furrow, near = 7, .6 // the ring, and how much of a ring either side
	var behind [][3]int
	for _, face := range skin.Faces {
		ring := rings[face[0]].X + rings[face[1]].X + rings[face[2]].X
		if ring < 3*firstEarRing && skin.Points[face[0]].X > 0 {
			behind = append(behind, face)
		}
	}
	count := 0
	for i, at := range skin.Points {
		if at.X < 0 || rings[i].X < furrow-near || rings[i].X > furrow+near {
			continue
		}
		for _, face := range behind {
			if outside(skin.Points[face[0]], skin.Points[face[1]],
				skin.Points[face[2]], at) {
				count++
				break
			}
		}
	}
	return count
}

// outside is whether a face lies over a place on the head's left, straight
// out to the side.
func outside(a, b, c, at maths.Vec) bool {
	flat := func(from, to maths.Vec) float64 {
		return (to.Y-from.Y)*(at.Z-from.Z) - (to.Z-from.Z)*(at.Y-from.Y)
	}
	u, v, w := flat(b, c), flat(c, a), flat(a, b)
	if min(u, v, w) < 0 && max(u, v, w) > 0 || u+v+w == 0 {
		return false
	}
	return (u*a.X+v*b.X+w*c.X)/(u+v+w) > at.X
}

// TestNothingShowsThroughAnEar
//
//	tests: New, topMove
//	behaviour: the furrow under the rim is never so deep that what is behind
//	  the ear comes out through it, on usual ears, close ones, and ones whose
//	  tops lie as near the head, or stand as far from it, as they may
//	ft:id=bioforms.visage.nothing_shows_through_an_ear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNothingShowsThroughAnEar(t *testing.T) {
	rings := earRingsOf(t)
	for name, who := range map[string]Person{
		"a usual woman": {}, "a usual man": {Man: 1},
		"close": {Numbers: map[string]float64{"ear-out": 13}},
		"pressed": {Numbers: map[string]float64{"ear-out": 13,
			"ear-top-out": -2}},
		"standing": {Numbers: map[string]float64{"ear-top-out": 15}},
	} {
		if count := showsThrough(fineSkin(t, who), rings); count > 0 {
			t.Errorf("%s: something is over %d places of the ear", name, count)
		}
	}
}

// TestAnEarThatIsTooDeepIsFound
//
//	tests: showsThrough
//	behaviour: a furrow pressed in by two millimetres, as deep as it was made
//	  at first, has the back of the ear over it
//	anti-test of: TestNothingShowsThroughAnEar
//	ft:id=bioforms.visage.an_ear_that_is_too_deep_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAnEarThatIsTooDeepIsFound(t *testing.T) {
	const pressed = 2 // millimetres
	rings, skin := earRingsOf(t), fineSkin(t, Person{})
	for i := range skin.Points {
		if rings[i].X > 6 && rings[i].X < 8 {
			skin.Points[i].X -= pressed
		}
	}
	if showsThrough(skin, rings) == 0 {
		t.Error("nothing was found over it")
	}
}
