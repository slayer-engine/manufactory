// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package canids

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/walking"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// twoDogs is a book of two dogs that walk: one ahead and one after her.
const twoDogs = `profiles:
  - kind: first
    of: miniature-pinscher-black
    walks:
      seed: 3
      from: {at: [0, 0, 0], speed: 0.95}
      legs: [{for: 2, speed: 0.95}, {for: 1.5, speed: 0.95, turn: 50}, {for: 6, speed: 0}]
      acts: [{act: sit, at: 5, for: 3}, {act: look, at: 6, turn: 40}]
      temper: {looks: 10, listens: 12}
  - kind: second
    of: miniature-pinscher-red
    walks:
      seed: 8
      after: {who: first, by: 0.25, gap: 0.42, beside: 0.06}
      temper: {step: 1.06, looks: 14, listens: 18, wags: 8}
`

// TestADogWalksItsWay
//
//	tests: Book.Walk, Specimen.Walker, Walker.Made, Specimen.Faults
//	behaviour: a dog walks her way in one skin that stays on the ground, with no fault in her or her follower
//	ft:id=canids.walker.walks_its_way
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADogWalksItsWay(t *testing.T) {
	book, err := Read("two.yaml", []byte(twoDogs))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first", "second"} {
		picked, err := book.New(name, Standing)
		if err != nil {
			t.Fatal(err)
		}
		faults, err := picked.Faults()
		if err != nil {
			t.Fatal(err)
		}
		for _, fault := range faults {
			t.Errorf("%s: %s from %.2f to %.2f s: %s", name, fault.Code,
				fault.From, fault.Until, fault.Said)
		}
	}
	picked, err := book.New("first", Standing)
	if err != nil {
		t.Fatal(err)
	}
	dog, err := picked.Far().Walker(evenly(.5))
	if err != nil {
		t.Fatal(err)
	}
	var faces [][3]int
	for _, at := range []time.Duration{0, 1300 * time.Millisecond, 7 * time.Second} {
		parts, box, err := dog.Made(at)
		if err != nil {
			t.Fatal(err)
		}
		skin := parts[0].Shape.(*mesh.Mesh)
		if faces != nil && !slices.Equal(faces, skin.Faces()) {
			t.Errorf("at %v her skin is another one", at)
		}
		faces = skin.Faces()
		stands := geometry.Transformed(skin.Bounds(), parts[0].At(0))
		// going, a paw rolls onto its claws and its pads come up a little
		if stands.Min.Y < -.001 || stands.Min.Y > .004 {
			t.Errorf("at %v her skin's lowest is %.4f m", at, stands.Min.Y)
		}
		// the hairs she sits on go into the floor, which bends no hair
		if box.Min.Y < -.012 {
			t.Errorf("at %v something of hers is %.4f m down", at, box.Min.Y)
		}
	}
}

// carefulDog is a book of one dog going slowly, one foot at a time, over what
// lies on the way: a coaming, onto it and off, and the edge of a dais, up it and
// down again.
const carefulDog = `profiles:
  - kind: slow
    of: BREED
    walks:
      seed: 5
      from: {at: [0, 0, 0], speed: 0.12}
      legs: [{for: 32, speed: 0.12}]
      acts: [{act: careful, at: 0, for: 32}]
      steps:
        - {name: on, from: [0.9, 0, 1], to: [0.9, 0, -1], toward: 0, high: 0.11}
        - {name: off, from: [1.09, 0, 1], to: [1.09, 0, -1], toward: 180, high: 0.11}
        - {name: up, from: [2, 0, 1], to: [2, 0, -1], toward: 0, high: 0.11}
        - {name: down, from: [2.9, 0, 1], to: [2.9, 0, -1], toward: 180, high: 0.11}
`

// deepSill is the same coaming told as a sill, which nothing may stand on.
const deepSill = `      sills: [{name: deep, from: [1, 0, 1], to: [1, 0, -1], high: 0.11, deep: 0.19}]
`

// TestADogGoesOverACoamingWithCare
//
//	tests: Book.Walk, Specimen.Faults, walking.Walk.Aloft
//	behaviour: each breed crosses a coaming and a dais one foot at a time, with no short leg and nothing in them
//	ft:id=canids.walker.over_a_coaming
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogGoesOverACoamingWithCare(t *testing.T) {
	for _, breed := range []string{"miniature-pinscher-black",
		"miniature-pinscher-red"} {
		walk, faults := goesOver(t, strings.Replace(carefulDog, "BREED", breed, 1))
		for _, fault := range faults {
			t.Errorf("%s: %s at %.2f s: %s", breed, fault.Code, fault.Most,
				fault.Said)
		}
		if most := walk.Aloft(1, 31); most != 1 {
			t.Errorf("%s: %d feet are up at once", breed, most)
		}
	}
}

// TestACoamingIsNoSill is the anti-test: told as one sill, the coaming is too
// deep to be gone over.
//
//	tests: Book.Walk, Specimen.Faults
//	behaviour: told that nothing may stand on the coaming, a dog cannot go over it, and that is said
//	anti-test of: TestADogGoesOverACoamingWithCare
//	ft:id=canids.walker.too_deep_a_sill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACoamingIsNoSill(t *testing.T) {
	raw := strings.Replace(carefulDog, "BREED", "miniature-pinscher-red", 1)
	raw, _, _ = strings.Cut(raw, "      steps:\n")
	if _, faults := goesOver(t, raw+deepSill); len(faults) == 0 {
		t.Error("a sill .19 deep is gone over, and nothing is said")
	}
}

// goesOver is the way of the one dog of a book, and all that is wrong with it.
func goesOver(t *testing.T, raw string) (*walking.Walk, []walking.Fault) {
	t.Helper()
	book, err := Read("slow.yaml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	walk, err := book.Walk("slow")
	if err != nil {
		t.Fatal(err)
	}
	faults, err := walk.Faults()
	if err != nil {
		t.Fatal(err)
	}
	into, err := walk.Solids()
	if err != nil {
		t.Fatal(err)
	}
	return walk, append(faults, into...)
}

// holesIn is how many of the looks at a skin from both sides, before and behind
// meet the back of it first, which is a hole, and how many meet it at all.
func holesIn(skin *mesh.Mesh) (holes, met int) {
	const grain = .005 // of the dog's height
	for _, out := range []maths.Vec{maths.V(0, 0, 1), maths.V(0, 0, -1),
		maths.V(1, 0, 0), maths.V(-1, 0, 0)} {
		right := maths.V(0, 1, 0).Cross(out)
		for x := -1.2; x < 1.2; x += grain {
			for y := 0.; y < 1.7; y += grain {
				from := out.Scale(3).Add(right.Scale(x)).Add(maths.V(0, y, 0))
				hit, does := skin.Meet(maths.NewRay(from, out.Scale(-1)), 0,
					math.Inf(1))
				if !does {
					continue
				}
				met++
				a, b, c := skin.Corners(hit.Face())
				if b.Sub(a).Cross(c.Sub(a)).Dot(out) < 0 {
					holes++
				}
			}
		}
	}
	return holes, met
}

// TestADogsSkinHasNoHolesAsHeStoopsOrRuns: an elbow slides a long way over the
// ribs, and skin that did not know of it was left showing its back.
//
//	tests: Walker.Made, muscle.Hide.On, muscle.Body.Hide
//	behaviour: stooped to sniff, and going, hardly one look in two thousand meets the back of a dog's skin
//	ft:id=canids.walker.no_holes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADogsSkinHasNoHolesAsHeStoopsOrRuns(t *testing.T) {
	book, err := Read("stoops.yaml", []byte(strings.Replace(twoDogs,
		"act: sit", "act: sniff", 1)))
	if err != nil {
		t.Fatal(err)
	}
	picked, err := book.New("first", Standing)
	if err != nil {
		t.Fatal(err)
	}
	dog, err := picked.Far().Walker(evenly(.5))
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Duration{1300 * time.Millisecond, 6500 * time.Millisecond} {
		parts, _, err := dog.Made(at)
		if err != nil {
			t.Fatal(err)
		}
		if holes, met := holesIn(part(t, parts, "skin")); met < 1e4 || holes > met/2000 {
			t.Errorf("at %v, %d of %d looks meet the back of the skin", at, holes, met)
		}
	}
}

// TestLidsShutOverTheEye
//
//	tests: eyeRow.lidded, body.eyes
//	behaviour: lids narrow at every stage to a line when shut, and when open are just the lids of the row
//	ft:id=canids.eye.lids_shut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLidsShutOverTheEye(t *testing.T) {
	picked, err := dogs(t).New("miniature-pinscher-black", Standing)
	if err != nil {
		t.Fatal(err)
	}
	row := picked.dog.Breed.Eye
	if row.lidded(0) != row {
		t.Error("an open eye is not the row's")
	}
	last := row.Tall + 1
	for stage := range lidStages + 1 {
		made := row.lidded(float64(stage) / lidStages)
		if made.Tall >= last || made.At != row.At {
			t.Errorf("at stage %d it opens %.1f, and %.1f before", stage,
				made.Tall, last)
		}
		last = made.Tall
	}
	if last != lidsShut {
		t.Errorf("shut, it opens by %.2f degrees", last)
	}
}

// TestDogsThatCannotWalkAreRefused is the anti-test: rows that cannot be read
// as dogs on a way.
//
//	tests: Read, Book.addAnimal, Book.walks, Book.Walk
//	behaviour: walking dogs with a bad species, name, leader or act are refused, and a posed dog has no way
//	anti-test of: TestADogWalksItsWay
//	ft:id=canids.walker.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestDogsThatCannotWalkAreRefused(t *testing.T) {
	for _, change := range [][3]string{
		{"of: miniature-pinscher-red", "of: unicorn", "no species"},
		{"kind: first", "kind: \"\"", "needs a kind"},
		{"    of: miniature-pinscher-red", "    of: miniature-pinscher-red\n" +
			"    patches: [{name: a, at: [0, 0, 0], size: [1, 1, 1], soft: 1, colour: [0, 0, 0]}]",
			"its marks from"},
		{"who: first", "who: third", "no dog of this book"},
		{"who: first", "who: second", "who goes after it"},
		{"act: sit", "act: moonwalk", "no act"},
		{"seed: 3", "seed: 3\n      after: {who: second}", "one of them"},
	} {
		raw := strings.Replace(twoDogs, change[0], change[1], 1)
		if _, err := Read("two.yaml", []byte(raw)); err == nil ||
			!strings.Contains(err.Error(), change[2]) {
			t.Errorf("%s: %v", change[1], err)
		}
	}
	if _, err := dogs(t).Walk("miniature-pinscher-black"); err == nil {
		t.Error("a dog in a pose has a way")
	}
	picked, err := dogs(t).New("miniature-pinscher-black", Standing)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := picked.Walker(evenly(.5)); err == nil {
		t.Error("a dog in a pose was made to walk")
	}
}
