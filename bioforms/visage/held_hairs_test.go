// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The held thing of these tests is a straight stem 80 mm long, 12 mm wide and 6 mm
// thick, moved aside by so many millimetres.
func straightStem(aside float64, hairs *Hairs) *Held {
	held := &Held{Hairs: hairs}
	for _, out := range []float64{0, .02, .04, .06, .08} {
		held.Sections = append(held.Sections, HeldSection{Middle: maths.V(.001*aside, 0, out),
			Side: maths.XAxis, Wide: .006, High: .003})
	}
	return held
}

// hairRoom is the room the hairs of these tests want.
const hairRoom = .0001

// upright is a hair that stands beside or through the stem, so many millimetres
// across it and so far out along it.
func upright(across, out float64) []maths.Vec {
	return []maths.Vec{maths.V(.001*across, .020, .001*out), maths.V(.001*across, .004, .001*out),
		maths.V(.001*across, -.004, .001*out), maths.V(.001*across, -.020, .001*out)}
}

// laid is where a hair goes past the held thing, and whether it is there.
func laid(held *Held, hair []maths.Vec) ([]maths.Vec, bool) {
	round, grown := held.Strand(hair[0])
	made := []maths.Vec{hair[0]}
	for _, to := range hair[1:] {
		made = append(made, round(made[len(made)-1], to, hairRoom))
	}
	return made, grown
}

// lookedThrough is what is known of some hairs after the stem has gone aside from
// nought by so many millimetres.
func lookedThrough(hairs [][]maths.Vec, asides ...float64) *Hairs {
	seen := NewHairs()
	for _, aside := range asides {
		for _, hair := range hairs {
			laid(straightStem(aside, seen), hair)
		}
		seen.Next()
	}
	seen.Settle()
	return seen
}

// TestHairsThatAStemGoesThroughAreLeftOut has a stem go aside 4 mm: it goes through
// the hair in front of it, and not the ones well beside it.
func TestHairsThatAStemGoesThroughAreLeftOut(t *testing.T) {
	through, beside, far := upright(3, 60), upright(12, 60), upright(60, 60)
	seen := lookedThrough([][]maths.Vec{through, beside, far}, 0, 2, 4)
	if _, grown := laid(straightStem(0, seen), through); grown {
		t.Error("the hair the stem goes through is still there")
	}
	for _, hair := range [][]maths.Vec{beside, far} {
		if _, grown := laid(straightStem(0, seen), hair); !grown {
			t.Errorf("a hair %v beside the stem is gone", hair[0])
		}
	}
}

// TestHairsPassedBetweenTwoLooksAreLeftOut has a stem jump from one side of a hair to
// the other between one look and the next, near to it in neither.
func TestHairsPassedBetweenTwoLooksAreLeftOut(t *testing.T) {
	hair := upright(10, 60)
	if _, grown := laid(straightStem(0, lookedThrough([][]maths.Vec{hair}, 0, 20)), hair); grown {
		t.Error("the hair the stem went past is still there")
	}
}

// TestHairsByTheLipsAreNotJudged keeps a hair that goes through the stem near the end
// that lips have, and lays it as before.
func TestHairsByTheLipsAreNotJudged(t *testing.T) {
	hair := upright(3, 15)
	seen := lookedThrough([][]maths.Vec{hair}, 0, 2, 4)
	now, grown := laid(straightStem(0, seen), hair)
	if !grown {
		t.Fatal("a hair by the lips is gone")
	}
	before, _ := laid(straightStem(0, nil), hair)
	for i := range now {
		if now[i] != before[i] {
			t.Errorf("joint %d lies at %v for %v", i, now[i], before[i])
		}
	}
}

// TestPlacesBroughtOutMoveNoFurtherThanTheyMust goes all round and across a stem and
// a bowl in small steps, no nearer their middles than a hair may lie, and finds no
// place that jumps when it is brought out, and none left inside.
func TestPlacesBroughtOutMoveNoFurtherThanTheyMust(t *testing.T) {
	const step, most = .0001, .001
	bowl := HeldRound{Foot: maths.V(0, -.04, .1), Top: maths.V(0, 0, .1), Thick: .02}
	held := straightStem(0, nil)
	for name, one := range map[string]struct {
		near   func(maths.Vec) heldNear
		middle maths.Vec
	}{
		"stem": {func(p maths.Vec) heldNear { return held.nearStem(p, hairRoom) }, maths.V(0, 0, .06)},
		"bowl": {func(p maths.Vec) heldNear { return bowl.near(p, hairRoom) }, maths.V(0, -.02, .1)},
	} {
		for high := -.03; high < .03; high += .0013 {
			var was heldNear
			for aside := -.03; aside < .03; aside += step {
				now := one.near(one.middle.Add(maths.V(aside, high, 0)))
				if now.share > hairLeast && was.share > hairLeast && now.out.Sub(was.out).Len() > most {
					t.Fatalf("%s: a place %v off goes from %v to %v", name, now.off, was.out, now.out)
				}
				if share := one.near(now.out).share; share < 1-1e-9 {
					t.Fatalf("%s: a place %v off is left inside, %v out", name, now.off, share)
				}
				was = now
			}
		}
	}
}

// TestAPlaceAtTheVeryMiddleIsLeft is the anti-test: with no way out to choose, a place
// is not moved, and is said to be at the middle.
func TestAPlaceAtTheVeryMiddleIsLeft(t *testing.T) {
	near := straightStem(0, nil).nearStem(maths.V(0, 0, .06), hairRoom)
	if near.share != 0 || near.out != maths.V(0, 0, .06) || math.IsNaN(near.out.X) {
		t.Errorf("the middle of the stem went to %v, %v out", near.out, near.share)
	}
}

// TestTheStemEndsAtItsLastSection
//
//	tests: Held.nearStem, Held.past, Held.sectionAt, Held.beside
//	behaviour: hair at either end meets the stem, but just beyond it the same hair passes freely
//	ft:id=bioforms.visage.stem_ends_at_last_section
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestTheStemEndsAtItsLastSection(t *testing.T) {
	held := straightStem(0, nil)
	for _, end := range []struct{ at, beyond float64 }{{0, -.00001}, {.08, .08001}} {
		point := maths.V(0, .001, end.at)
		before := maths.V(0, .01, end.at)
		at := held.beside(point)
		if at.out != end.at || held.nearStem(point, 0).share >= 1 || held.past(before, point, 0).Y != at.high {
			t.Errorf("missing stem at %v", point)
		}
		point.Z = end.beyond
		near := held.nearStem(point, 0)
		if !math.IsInf(near.share, 1) || near.out != point || held.past(before, point, 0) != point {
			t.Errorf("stem moved hair beyond its end at %v", point)
		}
	}
}
