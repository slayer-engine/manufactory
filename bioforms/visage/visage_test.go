// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// somebody is a head made up from a seed.
func somebody(t *testing.T, seed uint64, man float64) *Head {
	t.Helper()
	who, err := Draw(seed, Person{Man: man})
	if err != nil {
		t.Fatal(err)
	}
	head, err := New(who)
	if err != nil {
		t.Fatal(err)
	}
	return head
}

// farthest is how far apart two skins are where they are farthest.
func farthest(first, second []maths.Vec) float64 {
	far := 0.0
	for i, point := range first {
		far = max(far, point.Sub(second[i]).Len())
	}
	return far
}

// TestAHeadMeasuresWhatWasAsked
//
//	tests: New, Head.Landmarks
//	behaviour: a ruler laid on the finished skin reads what was asked for,
//	  whatever else about the head was asked for as well
//	ft:id=bioforms.visage.a_head_measures_what_was_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHeadMeasuresWhatWasAsked(t *testing.T) {
	made, err := theBook()
	if err != nil {
		t.Fatal(err)
	}
	for seed := range uint64(6) {
		who, err := Draw(seed+1, Person{Man: float64(seed % 2)})
		if err != nil {
			t.Fatal(err)
		}
		who.Left, who.Right = nil, nil
		head, err := New(who)
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range made.direct {
			// a feature that leans is as wide as both its sides
			got := (made.reading(one.Measure, head.gone, left) +
				made.reading(one.Measure, head.gone, right)) / 2
			// a nose that leans is a hair longer than it was asked to be
			if want := who.Numbers[one.Name]; math.Abs(got-want) > .05 {
				t.Errorf("seed %d: %s is %.3f and not %.3f", seed+1, one.Name,
					got, want)
			}
		}
	}
}

// TestNobodyHasSuchANumber
//
//	tests: New
//	behaviour: a number out of its range, a control there is not and a survey
//	  there is not are refused
//	anti-test of: TestAHeadMeasuresWhatWasAsked
//	ft:id=bioforms.visage.nobody_has_such_a_number
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNobodyHasSuchANumber(t *testing.T) {
	for _, who := range []Person{
		{Numbers: map[string]float64{"nose-length": 200}},
		{Numbers: map[string]float64{"nose-length": math.NaN()}},
		{Numbers: map[string]float64{"horns": 2}},
		{Left: map[string]float64{"ear-out": -40}},
		{Man: 1.5}, {Survey: "atlantis"},
	} {
		if _, err := New(who); err == nil {
			t.Errorf("%+v was made", who)
		}
	}
}

// TestAHeadIsOneClosedSkin
//
//	tests: Head.Skin, Head.Express
//	behaviour: a head has two faces to every edge, mouth and nostrils and
//	  ears and all, and the same points and faces whatever it does
//	ft:id=bioforms.visage.a_head_is_one_closed_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHeadIsOneClosedSkin(t *testing.T) {
	head := somebody(t, 4, .5)
	rest, err := head.Skin(Coarse)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[[2]int]int{}
	for _, face := range rest.Faces {
		for corner := range face {
			seen[[2]int{face[corner], face[(corner+1)%3]}]++
		}
	}
	for ends, times := range seen {
		if times != 1 || seen[[2]int{ends[1], ends[0]}] != 1 {
			t.Fatalf("edge %v is not between two faces", ends)
		}
	}
	doing, err := head.Express(Expression{Actions: map[string]float64{"smile": 1}})
	if err != nil {
		t.Fatal(err)
	}
	moved, err := doing.Skin(Coarse)
	if err != nil {
		t.Fatal(err)
	}
	if len(moved.Points) != len(rest.Points) ||
		len(moved.Faces) != len(rest.Faces) {
		t.Error("a smile made the skin anew")
	}
}

// TestAUsualFaceIsAlikeOnBothSides
//
//	tests: New, Head.Skin
//	behaviour: a head with no sides of its own is its own mirror, and one
//	  made up from a seed is not
//	ft:id=bioforms.visage.a_usual_face_is_alike_on_both_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAUsualFaceIsAlikeOnBothSides(t *testing.T) {
	usual, err := New(Person{Man: 1})
	if err != nil {
		t.Fatal(err)
	}
	lean := func(head *Head) float64 {
		marks, far := head.Landmarks(), 0.0
		for name := range sideMarks {
			far = max(far, marks["left-"+name].
				Sub(flipped(marks["right-"+name])).Len())
		}
		return far
	}
	if far := lean(usual); far > 1e-6 {
		t.Errorf("a usual face leans by %g mm", far)
	}
	if far := lean(somebody(t, 4, 1)); far < .2 {
		t.Errorf("a made up face leans by only %g mm", far)
	}
}

// TestAFaceComesBackToRest
//
//	tests: Head.Express
//	behaviour: doing nothing is the face at rest to the last bit, whatever it
//	  did before, and a small smile is a small move
//	ft:id=bioforms.visage.a_face_comes_back_to_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFaceComesBackToRest(t *testing.T) {
	head := somebody(t, 9, 0)
	at := func(amount float64) *Head {
		doing, err := head.Express(Expression{Actions: map[string]float64{
			"smile": amount, "jaw-open": amount, "eyes-shut": amount,
			"brow-inner-up": amount}})
		if err != nil {
			t.Fatal(err)
		}
		return doing
	}
	back, err := at(1).Express(Expression{})
	if err != nil {
		t.Fatal(err)
	}
	if far := farthest(back.net, head.net); far > 1e-9 {
		t.Errorf("the face is %g mm from its rest", far)
	}
	if far := farthest(at(.001).net, head.net); far > .1 {
		t.Errorf("a thousandth of a move goes %g mm", far)
	}
}

// TestNoActionTearsAFace
//
//	tests: bedOf, bed.slid, Head.Express
//	behaviour: each action by itself moves some of the skin, and none of it
//	  farther than a face's muscles do, on a woman, a man and somebody made up
//	ft:id=bioforms.visage.no_action_tears_a_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoActionTearsAFace(t *testing.T) {
	const most, jaw = 14, 65 // millimetres; a shut lid goes farthest
	all, err := Actions()
	if err != nil {
		t.Fatal(err)
	}
	for _, head := range []*Head{somebody(t, 7, 0), somebody(t, 8, 1)} {
		for _, action := range all {
			doing, err := head.Express(Expression{
				Actions: map[string]float64{action.Name: 1}})
			if err != nil {
				t.Fatal(err)
			}
			if action.Tongue != nil {
				continue // it moves no skin, and has a test of its own
			}
			far, limit := farthest(head.net, doing.net), float64(most)
			if action.Jaw > 0 {
				limit = jaw
			}
			if far < 1 || far > limit {
				t.Errorf("%s goes %.1f mm", action.Name, far)
			}
		}
	}
}

// TestNoFaceDoesThat
//
//	tests: Head.Express
//	behaviour: an action there is not, more than all of one, and an eye turned
//	  round are refused
//	anti-test of: TestAFaceComesBackToRest
//	ft:id=bioforms.visage.no_face_does_that
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestNoFaceDoesThat(t *testing.T) {
	head := somebody(t, 2, 1)
	for _, face := range []Expression{
		{Actions: map[string]float64{"ears-flap": 1}},
		{Actions: map[string]float64{"smile": 2}},
		{Left: map[string]float64{"smile": -1}},
		{Look: [2]float64{80, 0}},
	} {
		if _, err := head.Express(face); err == nil {
			t.Errorf("%+v was done", face)
		}
	}
}

// TestAShutEyeIsShut
//
//	tests: Head.Express
//	behaviour: with the eyes shut the two lids' edges meet, and the lid never
//	  goes into the eye on its way
//	ft:id=bioforms.visage.a_shut_eye_is_shut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAShutEyeIsShut(t *testing.T) {
	head := somebody(t, 5, .5)
	for _, amount := range []float64{0, .3, .6, 1} {
		doing, err := head.Express(Expression{
			Actions: map[string]float64{"eyes-shut": amount}})
		if err != nil {
			t.Fatal(err)
		}
		marks := doing.Landmarks()
		// between the lids' inner edges, at each place across the eye
		gap, lid := 0.0, doing.eyes[left]
		for _, at := range lid.Margin[:len(lid.Margin)/2] {
			gap = max(gap, at[1]-lid.lowerAt(at[0]))
		}
		if amount == 1 && gap > .1 || amount == 0 && gap < 5 {
			t.Errorf("at %g the lids are %.2f mm apart", amount, gap)
		}
		eye := doing.Eyes()[left]
		upper := marks["left-upper-lid"].Sub(eye.Middle).Len()
		if upper < eye.Radius {
			t.Errorf("at %g the lid is %.2f mm inside the eye", amount,
				eye.Radius-upper)
		}
	}
}

// TestAUsualEyeDoesNotStare
//
//	tests: New
//	behaviour: at rest the upper lid covers a millimetre or two of the iris
//	  and the lower lid touches it, whether woman, man or halfway
//	ft:id=bioforms.visage.a_usual_eye_does_not_stare
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAUsualEyeDoesNotStare(t *testing.T) {
	const iris = 5.9 // millimetres, from the pupil's middle to its edge
	for _, man := range []float64{0, .5, 1} {
		head, err := New(Person{Man: man})
		if err != nil {
			t.Fatal(err)
		}
		// the lids' inner edges, up from the middle of the eye
		upper, lower := 0.0, 0.0
		for _, at := range head.eyes[left].Margin {
			upper, lower = max(upper, at[1]), min(lower, at[1])
		}
		if covered := iris - upper; covered < 1 || covered > 2.2 {
			t.Errorf("at %g the upper lid covers %.2f mm of the iris", man, covered)
		}
		if under := -lower - iris; math.Abs(under) > .5 {
			t.Errorf("at %g the lower lid is %.2f mm under the iris", man, under)
		}
	}
}

// TestTheJawTakesTheTeeth
//
//	tests: Head.Mouth, Head.Express
//	behaviour: an open jaw takes the lower teeth and the chin down together,
//	  and leaves the upper teeth where they were
//	ft:id=bioforms.visage.the_jaw_takes_the_teeth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheJawTakesTheTeeth(t *testing.T) {
	head := somebody(t, 3, 1)
	open, err := head.Express(Expression{
		Actions: map[string]float64{"jaw-open": .5}})
	if err != nil {
		t.Fatal(err)
	}
	before, err := head.Mouth()
	if err != nil {
		t.Fatal(err)
	}
	after, err := open.Mouth()
	if err != nil {
		t.Fatal(err)
	}
	if far := farthest(before[0].Points, after[0].Points); far > 1e-9 {
		t.Errorf("the upper teeth went %g mm", far)
	}
	down := before[1].Points[0].Y - after[1].Points[0].Y
	chin := head.Landmarks()["chin-front"].Y - open.Landmarks()["chin-front"].Y
	if down < 10 || math.Abs(down-chin) > 6 {
		t.Errorf("the lower teeth went %.1f mm down and the chin %.1f", down, chin)
	}
}
