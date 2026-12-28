// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"
)

// raised is somebody with both ends of both brows up by so much.
func raised(t *testing.T, who Person, inner, outer float64) *Head {
	t.Helper()
	head, err := New(who)
	if err != nil {
		t.Fatal(err)
	}
	made, err := head.Express(Expression{Actions: map[string]float64{
		"brow-inner-up": inner, "brow-outer-up": outer}})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// rises are how far a brow's inner end, its peak and its outer end have gone
// up since the face was at rest, on one side, in millimetres.
func rises(head *Head, side string) [3]float64 {
	var made [3]float64
	now, rest := head.Landmarks(), head.still.Landmarks()
	for i, place := range [...]string{"brow-inner", "brow-peak", "brow-outer"} {
		made[i] = now[side+place].Y - rest[side+place].Y
	}
	return made
}

// lines counts the creases down an upright line of the forehead, and says how
// deep the deepest is under a straight line laid over it, in millimetres.
func lines(t *testing.T, head *Head, across float64, levels int) (int, float64) {
	t.Helper()
	const over, count, reach = 66, 38, 3 // down from here, so many millimetres
	const least = .12                    // of a crease that is seen
	skin, err := head.Skin(levels)
	if err != nil {
		t.Fatal(err)
	}
	stands := standing(skin, across, over, count)
	deep := make([]float64, count)
	for i := reach; i < count-reach; i++ {
		deep[i] = (stands[i-reach]+stands[i+reach])/2 - stands[i]
	}
	seen, most := 0, 0.0
	for i := 1; i < count-1; i++ {
		if deep[i] > least && deep[i] >= deep[i-1] && deep[i] > deep[i+1] {
			seen, most = seen+1, max(most, deep[i])
		}
	}
	return seen, most
}

// TestBrowsGoUpAsFarAsPeoples
//
//	tests: Head.Express
//	behaviour: with both actions all the way, the whole brow of a woman or a
//	  man goes up seven to ten millimetres, as in surprise, and eight or more
//	  at its peak
//	ft:id=bioforms.visage.brows_go_up_as_far_as_peoples
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestBrowsGoUpAsFarAsPeoples(t *testing.T) {
	const least, peak, most = 7, 8, 10
	for name, who := range map[string]Person{"a woman": {}, "a man": {Man: 1},
		"old": {Man: 1, Numbers: map[string]float64{"age-brow": .8}}} {
		head := raised(t, who, 1, 1)
		for _, side := range [...]string{"left-", "right-"} {
			up := rises(head, side)
			for _, one := range up {
				if one < least || one > most {
					t.Errorf("%s: the %sbrow goes up %.1f", name, side, up)
				}
			}
			if up[1] < peak {
				t.Errorf("%s: the %sbrow's peak goes up %.1f", name, side, up[1])
			}
		}
	}
}

// TestOneEndOfABrowGoesUpAlone
//
//	tests: Head.Express
//	behaviour: each action lifts its own end of the brow, and leaves the other
//	  within a millimetre of rest
//	anti-test of: TestBrowsGoUpAsFarAsPeoples
//	ft:id=bioforms.visage.one_end_of_a_brow_goes_up_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestOneEndOfABrowGoesUpAlone(t *testing.T) {
	const own, others = 7, 1
	inner := rises(raised(t, Person{}, 1, 0), "left-")
	outer := rises(raised(t, Person{}, 0, 1), "left-")
	if inner[0] < own || math.Abs(inner[2]) > others {
		t.Errorf("brow-inner-up lifts it %.1f", inner)
	}
	if outer[2] < own || math.Abs(outer[0]) > others {
		t.Errorf("brow-outer-up lifts it %.1f", outer)
	}
}

// TestAForeheadCreasesAsTheBrowsGoUp
//
//	tests: Head.Skin
//	behaviour: raised brows fold the forehead over each of them in three lines
//	  or four, deeper the further they go and the older the skin
//	ft:id=bioforms.visage.a_forehead_creases_as_the_brows_go_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAForeheadCreasesAsTheBrowsGoUp(t *testing.T) {
	old := Person{Numbers: map[string]float64{"age-brow": .8}}
	for _, across := range [...]float64{-20, 20} {
		count, all := lines(t, raised(t, Person{}, 1, 1), across, Fine)
		if count < 3 || count > 4 || all < .4 || all > 1.6 {
			t.Errorf("at %g there are %d lines, %.2f mm deep", across, count, all)
		}
		if _, half := lines(t, raised(t, Person{}, .5, .5), across, Fine); half > .8*all {
			t.Errorf("at %g half as high creases %.2f, and all the way %.2f",
				across, half, all)
		}
		if _, more := lines(t, raised(t, old, 1, 1), across, Fine); more <= all {
			t.Errorf("at %g an old forehead creases %.2f, and a young one %.2f",
				across, more, all)
		}
	}
}

// TestASmoothForeheadStaysSmooth
//
//	tests: Head.Skin
//	behaviour: at rest, in a smile, in a frown and with brows a little up there
//	  is no line on the forehead, nor on a skin too coarse to hold one
//	anti-test of: TestAForeheadCreasesAsTheBrowsGoUp
//	ft:id=bioforms.visage.a_smooth_forehead_stays_smooth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestASmoothForeheadStaysSmooth(t *testing.T) {
	head, err := New(Person{})
	if err != nil {
		t.Fatal(err)
	}
	for _, doing := range []map[string]float64{nil, {"smile": 1, "cheeks-up": 1},
		{"brow-down": 1}, {"brow-inner-up": .15, "brow-outer-up": .15}} {
		face, err := head.Express(Expression{Actions: doing})
		if err != nil {
			t.Fatal(err)
		}
		if count, deep := lines(t, face, 20, Fine); count > 0 {
			t.Errorf("%v leaves %d lines, %.2f mm deep", doing, count, deep)
		}
	}
	if count, _ := lines(t, raised(t, Person{}, 1, 1), 20, Coarse); count > 0 {
		t.Errorf("a coarse skin has %d lines", count)
	}
}

// TestNoCreaseIsRuled
//
//	tests: folded
//	behaviour: the two halves of a forehead are not each other's mirror, and
//	  two people's lines are not the same
//	ft:id=bioforms.visage.no_crease_is_ruled
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoCreaseIsRuled(t *testing.T) {
	const unlike = .1 // of a crease's depth, somewhere on the forehead
	mirror, other := 0.0, 0.0
	for row := 1.5; row < 4.8; row += .1 {
		for column := .5; column < 6; column += .5 {
			here := folded(row, column, 23.4)
			mirror = max(mirror, math.Abs(here-folded(row, -column, 23.4)))
			other = max(other, math.Abs(here-folded(row, column, 25.1)))
		}
	}
	if mirror < unlike || other < unlike {
		t.Errorf("the halves differ by %.2f, and two people by %.2f", mirror, other)
	}
}
