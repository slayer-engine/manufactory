// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// withNumbers is a usual woman's head with some numbers of its own.
func withNumbers(t *testing.T, numbers map[string]float64) *Head {
	t.Helper()
	head, err := New(Person{Numbers: numbers})
	if err != nil {
		t.Fatal(err)
	}
	return head
}

// sharpest is how many degrees a head's skin turns within two millimetres,
// where it turns most among the places that are in.
func sharpest(t *testing.T, head *Head, in func(maths.Vec) bool) float64 {
	t.Helper()
	const near = 2 // millimetres
	skin, err := head.Skin(Fine)
	if err != nil {
		t.Fatal(err)
	}
	normals := make([]maths.Vec, len(skin.Points))
	for _, face := range skin.Faces {
		from := skin.Points[face[0]]
		area := skin.Points[face[1]].Sub(from).Cross(skin.Points[face[2]].Sub(from))
		for _, corner := range face {
			normals[corner] = normals[corner].Add(area)
		}
	}
	var some []int
	for i, point := range skin.Points {
		if in(point) {
			some = append(some, i)
		}
	}
	least := 1.0 // the cosine of the most
	for i, first := range some {
		for _, second := range some[:i] {
			if skin.Points[first].Sub(skin.Points[second]).Len() < near {
				least = min(least, normals[first].Unit().Dot(normals[second].Unit()))
			}
		}
	}
	return math.Acos(max(-1, least)) / maths.Degree
}

// overTheTip is whether a place is on the middle line of a head's nose, from
// its tip up to its ridge.
func overTheTip(head *Head) func(maths.Vec) bool {
	const beside, above, behind = .8, 9, 14 // millimetres
	tip := head.Landmarks()["nose-tip"]
	return func(at maths.Vec) bool {
		return math.Abs(at.X) < beside && at.Y > tip.Y && at.Y < tip.Y+above &&
			at.Z > tip.Z-behind
	}
}

// TestATurnedUpNoseStaysRound
//
//	tests: shaper.turn, New
//	behaviour: the end of a nose turned up bends little more sharply over its
//	  top than a usual one, is turned by the degrees asked for, and is as long
//	  and stands out as far as it did
//	ft:id=bioforms.visage.a_turned_up_nose_stays_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATurnedUpNoseStaysRound(t *testing.T) {
	// the places moved straight up, as they were once, bend three times as
	// sharply and not one and a third
	const degrees, more = 25, 1.5
	usual := withNumbers(t, map[string]float64{"tip-turn": 0})
	turned := withNumbers(t, map[string]float64{"tip-turn": degrees})
	before, after := sharpest(t, usual, overTheTip(usual)),
		sharpest(t, turned, overTheTip(turned))
	if after > more*before {
		t.Errorf("turned up it bends %.1f degrees in two millimetres, and before %.1f",
			after, before)
	}
	book := usual.book
	at := func(head *Head, name string) maths.Vec {
		number := book.shaper.number[name]
		return book.shaper.rest[2*number].Add(*head.gone.handle(number, left))
	}
	line := func(head *Head) (float64, float64) {
		way := at(head, "tip").Sub(at(head, "nose-base"))
		return math.Atan2(way.Y, way.Z) / maths.Degree, way.Len()
	}
	firstAngle, firstLong := line(usual)
	angle, long := line(turned)
	if math.Abs(angle-firstAngle-degrees) > .1 {
		t.Errorf("asked to turn %d degrees it turned %.2f", degrees, angle-firstAngle)
	}
	if math.Abs(long-firstLong) > .02 {
		t.Errorf("it stood out %.2f mm and now %.2f", firstLong, long)
	}
}

// TestATurnNeedsPlacesThereAre
//
//	tests: shaper.spellTurns, Control.over
//	behaviour: a turn about or of a place there is not is refused, and a
//	  control with no turn, or under its usual value, turns nothing
//	anti-test of: TestATurnedUpNoseStaysRound
//	ft:id=bioforms.visage.a_turn_needs_places_there_are
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestATurnNeedsPlacesThereAre(t *testing.T) {
	made, err := theBook()
	if err != nil {
		t.Fatal(err)
	}
	some := map[string]float64{"tip": 1}
	for name, wrong := range map[string]*turns{
		"about nothing":  {About: "trunk", Takes: some},
		"of nothing":     {About: "nose-base", Takes: map[string]float64{"trunk": 1}},
		"with no leader": {About: "nose-base", Follows: map[string]map[string]float64{"tip": {"trunk": 1}}},
		"with no one":    {About: "nose-base", Follows: map[string]map[string]float64{"trunk": {"tip": 1}}},
	} {
		if err := made.shaper.spellTurns(wrong); err == nil {
			t.Errorf("a turn %s was taken", name)
		}
	}
	if over := made.Controls["tip-turn"].over(-9); over != 0 {
		t.Errorf("a droop turns up %g degrees", over)
	}
	if over := made.Controls["nose-line"].over(3); over != 0 {
		t.Errorf("a straight move turns %g degrees", over)
	}
}

// TestAboveTheTipIsItsOwnNumber
//
//	tests: New
//	behaviour: above-tip fills the ridge just over the tip, and leaves the tip
//	  and the bridge be, where nose-line moves the bridge most
//	ft:id=bioforms.visage.above_the_tip_is_its_own_number
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAboveTheTipIsItsOwnNumber(t *testing.T) {
	usual := withNumbers(t, map[string]float64{"nose-line": 0})
	went := func(name, handle string) float64 {
		moved := withNumbers(t, map[string]float64{"nose-line": 0, name: 2})
		number := usual.book.shaper.number[handle]
		return moved.gone.handle(number, left).Z - usual.gone.handle(number, left).Z
	}
	if ridge := went("above-tip", "ridge"); ridge < 1.6 {
		t.Errorf("two millimetres of fullness is %.2f", ridge)
	}
	for _, still := range []string{"tip", "bridge"} {
		if far := went("above-tip", still); math.Abs(far) > .4 {
			t.Errorf("above-tip took the %s %.2f mm", still, far)
		}
	}
	if went("nose-line", "bridge") < went("nose-line", "ridge") {
		t.Error("nose-line fills the ridge more than the bridge, as above-tip does")
	}
}

// TestANewNumberGivesNobodyAnotherFace
//
//	tests: Draw, chances
//	behaviour: a person made up from a seed is drawn by the names of the
//	  numbers, so that the book may be added to; no two names draw alike
//	ft:id=bioforms.visage.a_new_number_gives_nobody_another_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestANewNumberGivesNobodyAnotherFace(t *testing.T) {
	made, err := theBook()
	if err != nil {
		t.Fatal(err)
	}
	before, err := Draw(4, Person{Man: 1})
	if err != nil {
		t.Fatal(err)
	}
	// the same book with a number before all the others
	more := *made
	first := *made.Controls["tip-turn"]
	first.Name = "aaa"
	more.Controls = map[string]*Control{"aaa": &first}
	for name, one := range made.Controls {
		more.Controls[name] = one
	}
	more.names = append([]string{"aaa"}, made.names...)
	after := more.draw(4, Person{Man: 1})
	for name, value := range before.Numbers {
		if after.Numbers[name] != value {
			t.Errorf("%s was %g and is %g", name, value, after.Numbers[name])
		}
	}
	seen := map[uint64]string{}
	for _, name := range more.names {
		for step := range uint64(2) {
			if other, twice := seen[chances(name)+step]; twice {
				t.Errorf("%s and %s draw alike", name, other)
			}
			seen[chances(name)+step] = name
		}
	}
}
