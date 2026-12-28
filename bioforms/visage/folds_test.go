// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// grin is a wide smile that reaches the eyes.
var grin = map[string]float64{"smile": .7, "cheeks-up": .8, "lids-tight": .35, "lip-up": .4}

// doing is a head whose face does some things on both sides.
func doing(t *testing.T, head *Head, actions map[string]float64) *Head {
	t.Helper()
	made, err := head.Express(Expression{Actions: actions})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// cheekFold is how deep the deepest fold is over one corner of the mouth, under
// a straight line laid over it, in millimetres.
func cheekFold(t *testing.T, head *Head, side string) float64 {
	t.Helper()
	const reach, count, over = 5, 32, 36 // millimetres, up from the corner
	skin, err := head.Skin(Fine)
	if err != nil {
		t.Fatal(err)
	}
	corner, deep := head.Landmarks()[side+"mouth-corner"], 0.0
	for _, aside := range [...]float64{0, 2, 4, 6} {
		line := standing(skin, corner.X+aside, corner.Y+over, count)
		for i := reach; i < count-reach; i++ {
			deep = max(deep, (line[i-reach]+line[i+reach])/2-line[i])
		}
	}
	return deep
}

// TestACheekFoldsInASmile
//
//	tests: Head.foldCheeks, fold.high, Head.Skin
//	behaviour: a grin folds the skin between the cheek and the mouth, on a
//	  woman, a man and somebody whose cheeks have slid
//	ft:id=bioforms.visage.a_cheek_folds_in_a_smile
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACheekFoldsInASmile(t *testing.T) {
	const least = .6 // millimetres deeper than at rest
	for name, head := range map[string]*Head{
		"a woman": somebody(t, 7, 0), "a man": somebody(t, 8, 1),
		"somebody older": withNumbers(t, map[string]float64{"age-cheeks": .8}),
	} {
		rest := cheekFold(t, head, "left-")
		smiling := cheekFold(t, doing(t, head, grin), "left-")
		if smiling-rest < least {
			t.Errorf("%s: the fold is %.2f mm deep, and %.2f at rest", name, smiling, rest)
		}
	}
}

// TestNoOtherFaceFoldsTheCheek
//
//	tests: Head.folding, Head.drawn
//	behaviour: at rest, and with the lips put out or drawn down or the jaw
//	  dropped, there is no such fold; the second one, outside the corner, comes
//	  only of the widest smile; and a smile on one side folds that side alone
//	anti-test of: TestACheekFoldsInASmile
//	ft:id=bioforms.visage.no_other_face_folds_the_cheek
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoOtherFaceFoldsTheCheek(t *testing.T) {
	done, err := theMuscles()
	if err != nil {
		t.Fatal(err)
	}
	head, none := somebody(t, 7, 0), [2]float64{}
	for _, action := range []string{"pucker", "corners-down", "jaw-open", "brow-down", "eyes-shut"} {
		if much, some := doing(t, head, map[string]float64{action: 1}).folding(done); some {
			t.Errorf("%s folds the cheek: %v", action, much)
		}
	}
	outer := func(smile float64) [2]float64 {
		much, _ := doing(t, head, map[string]float64{"smile": smile}).folding(done)
		return much[1][left]
	}
	if outer(.5) != none || outer(1) == none {
		t.Errorf("the second fold is %v at half a smile and %v at a whole", outer(.5), outer(1))
	}
	one, err := head.Express(Expression{Left: map[string]float64{"smile": .8}})
	if err != nil {
		t.Fatal(err)
	}
	if much, _ := one.folding(done); much[0][left] == none || much[0][right] != none {
		t.Errorf("a smile on the left folds %v", much[0])
	}
}

// TestAFoldIsNotCutOff
//
//	tests: fold.high, hump, findCheeks
//	behaviour: at the edge of the skin that may fold, a fold has come to nothing,
//	  so that no row of points stands up there
//	ft:id=bioforms.visage.a_fold_is_not_cut_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFoldIsNotCutOff(t *testing.T) {
	const most = 1e-3 // millimetres; one that was cut off stood up .025
	done, err := theMuscles()
	if err != nil {
		t.Fatal(err)
	}
	found, err := findCheeks(Fine)
	if err != nil {
		t.Fatal(err)
	}
	edges := 0
	for _, here := range edgeOf(found) {
		here.X = math.Abs(here.X)
		if here.Y < -70 && here.X < 40 || here.X < 20 {
			continue // the lip and the nose, whose own folds these run into
		}
		edges++
		for _, name := range done.folds {
			high := done.Folds[name].high(here, [2]float64{1, 1})
			if math.Abs(high) > most {
				t.Errorf("%s stands %g mm at the edge %v", name, high, here)
			}
		}
	}
	if edges == 0 {
		t.Error("the skin that folds has no edge")
	}
}

// edgeOf is where the points of a patch are that have a neighbour outside it.
func edgeOf(part *patch) []maths.Vec {
	number := map[int]int{}
	for i, point := range part.points {
		number[point] = i
	}
	var made []maths.Vec
	for _, face := range part.faces {
		for i, corner := range face {
			at, in := number[corner]
			if _, next := number[face[(i+1)%3]]; in && !next {
				made = append(made, part.at[at])
			}
		}
	}
	return made
}

// TestACheekStandsUpInASmile
//
//	tests: Head.Express, Head.Skin
//	behaviour: in a grin the front of the cheek comes ahead by some millimetres,
//	  and the most of it under the outer half of the eye
//	ft:id=bioforms.visage.a_cheek_stands_up_in_a_smile
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACheekStandsUpInASmile(t *testing.T) {
	const least, most = 2.5, 9 // millimetres
	for _, head := range []*Head{somebody(t, 7, 0), somebody(t, 8, 1)} {
		smiling := doing(t, head, grin)
		marks := head.Landmarks()
		lid, corner := marks["left-lower-lid"], marks["left-mouth-corner"]
		ahead, where := 0.0, maths.Vec{}
		for i, at := range head.net {
			if at.X < corner.X-6 || at.Y > lid.Y-8 || at.Y < corner.Y+10 {
				continue
			}
			if by := smiling.net[i].Z - at.Z; by > ahead {
				ahead, where = by, smiling.net[i]
			}
		}
		if ahead < least || ahead > most {
			t.Errorf("the cheek comes %.1f mm ahead", ahead)
		}
		if eye := marks["left-eye-centre"].X; where.X < eye || where.X > eye+22 {
			t.Errorf("the cheek is fullest at %v, and the eye's middle is at %.1f", where, eye)
		}
	}
}

// TestALipThinsInASmile
//
//	tests: Head.Express
//	behaviour: a grin draws the upper lip thinner and lays its groove flat
//	ft:id=bioforms.visage.a_lip_thins_in_a_smile
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALipThinsInASmile(t *testing.T) {
	const thinner, flatter = .85, .7 // of what they are at rest
	measures := func(head *Head) (thick, groove float64) {
		shaper := head.book.shaper
		places := shaper.probe.At(head.net)
		at := func(name string) maths.Vec { return places[2*shaper.number[name]+left] }
		return at("peak").Y - at("line-top").Y, at("groove-side").Z - at("groove").Z
	}
	for _, head := range []*Head{somebody(t, 7, 0), somebody(t, 8, 1)} {
		thick, groove := measures(head)
		thin, flat := measures(doing(t, head, grin))
		if thin > thinner*thick {
			t.Errorf("the lip is %.1f mm in a grin, and %.1f at rest", thin, thick)
		}
		if flat > flatter*groove {
			t.Errorf("the groove is %.2f mm in a grin, and %.2f at rest", flat, groove)
		}
	}
}
