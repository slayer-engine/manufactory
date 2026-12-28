// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package canids

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/scrith/maths"
)

// TestADogAsleepLiesDownIntoItsBed
//
//	tests: Breed.sunk, bodyOf
//	behaviour: asleep, a dog has its eyes shut and lies curled and low on the bed, nose near its breast
//	ft:id=canids.sleep.lies_down
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestADogAsleepLiesDownIntoItsBed(t *testing.T) {
	book := dogs(t)
	for _, name := range book.Species() {
		dog := book.dogs[name]
		if len(dog.Breed.Asleep) < 2 {
			t.Errorf("%s has %d ways to sleep", name, len(dog.Breed.Asleep))
		}
		for pose := range dog.Breed.Asleep {
			flesh, err := bodyOf(dog, pose)
			if err != nil {
				t.Fatal(err)
			}
			if flesh.profile.Eye.Tall != lidsShut {
				t.Errorf("%s %s: eyes open by %g", name, pose, flesh.profile.Eye.Tall)
			}
			head, err := flesh.Stood.On("head", true)
			if err != nil {
				t.Fatal(err)
			}
			ribs, err := flesh.Stood.On("trunk", true)
			if err != nil {
				t.Fatal(err)
			}
			nose := head.Frame.Apply(maths.V(.71, 1.21, 0))
			breast := ribs.Frame.Apply(maths.V(0, .75, 0))
			if nose.Y < .02 || nose.Y > .34 || nose.Sub(breast).Len() > .62 {
				t.Errorf("%s %s: the nose is %.2f up and %.2f from the breast", name, pose,
					nose.Y, nose.Sub(breast).Len())
			}
			// a flat of hide a hand across where the ribs press the bed
			under := maths.V(breast.X, 0, breast.Z)
			for _, off := range []maths.Vec{{}, maths.V(.05, 0, 0), maths.V(-.05, 0, 0)} {
				if in := flesh.Field(under.Add(off).Add(maths.V(0, .002, 0))); in > 0 {
					t.Errorf("%s %s: no hide on the bed under the ribs, %.3f", name, pose, in)
				}
			}
			picked, err := book.New(name, pose)
			if err != nil {
				t.Fatal(err)
			}
			_, box, err := picked.Far().Build(evenly(.5))
			if err != nil {
				t.Fatal(err)
			}
			tall := dog.Shoulder.at(.5)
			sunk, _ := dog.Breed.sunk(pose) // a claw or an ear on the under side goes in as far
			if box.Max.Y > .62*tall || box.Max.X-box.Min.X > 1.25*tall ||
				box.Max.Z-box.Min.Z > 1.15*tall || math.Abs(box.Min.Y) > 1.1*sunk*tall {
				t.Errorf("%s %s is not curled: %v", name, pose, box)
			}
			t.Logf("%s %s: from (%.3f, %.3f, %.3f) to (%.3f, %.3f, %.3f) m", name, pose,
				box.Min.X, box.Min.Y, box.Min.Z, box.Max.X, box.Max.Y, box.Max.Z)
		}
	}
}

// TestAWakingDogIsNotAsleep
//
//	tests: Breed.asleep, Breed.sunk, Read
//	behaviour: standing dogs have open eyes, and a book with a bad sleeping pose or fold row is refused
//	anti-test of: TestADogAsleepLiesDownIntoItsBed
//	ft:id=canids.sleep.waking
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWakingDogIsNotAsleep(t *testing.T) {
	book := dogs(t)
	for _, name := range book.Species() {
		flesh, err := bodyOf(book.dogs[name], Standing)
		if err != nil {
			t.Fatal(err)
		}
		if flesh.profile.Eye.Tall <= lidsShut {
			t.Errorf("%s sleeps on its feet", name)
		}
	}
	file, raw := Embedded()
	for name, change := range map[string][2]string{
		"in no pose":    {"dozing: {sunk", "flying: {sunk"},
		"on no side":    {"curled-left: curled", "curled-left: flying"},
		"sunk":          {"sunk: 0.100", "sunk: 0.9"},
		"afloat":        {"dozing: {sunk: 0.080}", "dozing: {sunk: -0.1}"},
		"folded thin":   {"folds:\n            - {on: trunk,", "folds:\n            - {on: trunk, over: 0, from: [0, 1, 0], to: [0, 2, 0]}\n            - {on: trunk,"},
		"folded double": {"folds:\n            - {on: trunk,", "folds:\n            - {on: trunk, paired: true,"}} {
		book := strings.Replace(string(raw), change[0], change[1], 1)
		if book == string(raw) {
			t.Fatalf("%s: the book has no %q", name, change[0])
		}
		if _, err := Read(file, []byte(book)); err == nil {
			t.Errorf("a dog asleep %s was read", name)
		}
	}
}

// outline is how far the flesh reaches from a middle, seen from above, on each
// of the headings given in degrees round it.
func outline(flesh *body, middle maths.Vec, headings []float64) []float64 {
	out := make([]float64, 0, len(headings))
	for _, heading := range headings {
		sin, cos := math.Sincos(heading * math.Pi / 180)
		reach := 0.
		for far := .9; far > 0 && reach == 0; far -= .01 {
			for up := .01; up < 1.1; up += .03 {
				if flesh.Field(maths.V(middle.X+far*cos, up, middle.Z+far*sin)) < 0 {
					reach = far
					break
				}
			}
		}
		out = append(out, reach)
	}
	return out
}

// backs is the three quarters of the way round a dog that are not its head's:
// headings from a middle under the ribs, which it also gives.
func backs(flesh *body) (maths.Vec, []float64, error) {
	ribs, err := flesh.Stood.On("trunk", true)
	if err != nil {
		return maths.Vec{}, nil, err
	}
	head, err := flesh.Stood.On("head", true)
	if err != nil {
		return maths.Vec{}, nil, err
	}
	middle := ribs.Frame.Apply(maths.V(.08, .71, 0))
	skull := head.Frame.Apply(maths.V(.36, 1.28, 0)).Sub(middle)
	toward := math.Atan2(skull.Z, skull.X) * 180 / math.Pi
	headings := []float64{}
	for off := 45.; off <= 315; off += 15 {
		headings = append(headings, toward+off)
	}
	return middle, headings, nil
}

// TestACurledDogIsOneRoundThing
//
//	tests: bodyOf, sleepRow
//	behaviour: seen from above, a curled dog is round to within a sixth, with no leg or hip standing out
//	ft:id=canids.sleep.one_round_thing
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestACurledDogIsOneRoundThing(t *testing.T) {
	book := dogs(t)
	for _, name := range book.Species() {
		for _, pose := range []string{"curled", "curled-left"} {
			flesh, err := bodyOf(book.dogs[name], pose)
			if err != nil {
				t.Fatal(err)
			}
			middle, headings, err := backs(flesh)
			if err != nil {
				t.Fatal(err)
			}
			reach := outline(flesh, middle, headings)
			least, most := slices.Min(reach), slices.Max(reach)
			if (most-least)/(most+least) > 1./6 {
				t.Errorf("%s %s reaches %.2f to %.2f from its middle: %.2f", name, pose, least, most, reach)
			}
			t.Logf("%s %s: %.2f to %.2f", name, pose, least, most)
		}
	}
}

// TestAStandingDogIsNotRound is the anti-test: the same measure tells a dog on
// its feet from a curled one.
//
//	tests: outline
//	behaviour: the outline of a standing dog from above is not one distance from its middle
//	anti-test of: TestACurledDogIsOneRoundThing
//	ft:id=canids.sleep.standing_is_not_round
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAStandingDogIsNotRound(t *testing.T) {
	flesh, err := bodyOf(dogs(t).dogs["miniature-pinscher-black"], Standing)
	if err != nil {
		t.Fatal(err)
	}
	middle, headings, err := backs(flesh)
	if err != nil {
		t.Fatal(err)
	}
	reach := outline(flesh, middle, headings)
	if least, most := slices.Min(reach), slices.Max(reach); (most-least)/(most+least) < 1./3 {
		t.Errorf("a standing dog is round: %.2f", reach)
	}
}

// TestATurnedOverPoseIsItsMirror
//
//	tests: Breed.overturned
//	behaviour: the curl on the other side is the same curl left for right, folds and all, and not the same curl
//	ft:id=canids.sleep.turned_over
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=the-second-half-is-its-own
//	added: 2026-12-22
func TestATurnedOverPoseIsItsMirror(t *testing.T) {
	dog := dogs(t).dogs["miniature-pinscher-black"]
	one, err := bodyOf(dog, "curled")
	if err != nil {
		t.Fatal(err)
	}
	other, err := bodyOf(dog, "curled-left")
	if err != nil {
		t.Fatal(err)
	}
	const melts = 1e-3 // a pair melts right before left, so turned over it is not to the last digit
	differ := 0.
	for x := -.8; x < .8; x += .09 {
		for z := -1.3; z < 1.3; z += .09 {
			p := maths.V(x, .12, z)
			here := one.Field(p)
			if there := other.Field(muscle.Across(p)); math.Abs(here-there) > melts {
				t.Fatalf("at %v one is %.6f off and the other %.6f", p, here, there)
			}
			differ = math.Max(differ, math.Abs(here-other.Field(p)))
		}
	}
	if differ < .05 {
		t.Errorf("both curls lie on one side: they differ by %.3f", differ)
	}
}
