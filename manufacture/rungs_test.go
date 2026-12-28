// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"
)

// TestEveryRungASaysIsMade is the contract of RungsOf: each rung it names
// for a plant is made, from a seed, without refusal.
//
//	tests: RungsOf, MakeWithComplexity
//	behaviour: each mangrove can be made at every rung it lists
//	ft:id=manufacture.rungs.every_rung_a_says_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestEveryRungASaysIsMade(t *testing.T) {
	for _, name := range mangroveKinds {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, rung := range RungsOf(row) {
			if _, err := MakeWithComplexity(row, sow(1), rung); err != nil {
				t.Errorf("%s says %s and cannot make it: %v", name, rung,
					err)
			}
		}
	}
}

// TestAPlantSaysAllFourRungs checks the mangroves give the hull, clumps,
// quick and demo, coarse to fine.
//
//	tests: RungsOf, Complexities
//	behaviour: avicennia lists all the complexities as its rungs
//	ft:id=manufacture.rungs.a_plant_says_all_four_rungs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAPlantSaysAllFourRungs(t *testing.T) {
	row, err := testKind("avicennia-marina")
	if err != nil {
		t.Fatal(err)
	}
	if got := RungsOf(row); !slices.Equal(got, Complexities()) {
		t.Errorf("rungs %v, want %v", got, Complexities())
	}
}

// TestRungsAreOnlyKnownComplexities is the anti-test: no kind names a
// rung that Complexities does not, and every kind has quick.
//
//	tests: KindNames, KindNamed, RungsOf, Complexities
//	behaviour: every kind lists quick among its rungs, and only known complexities
//	ft:id=manufacture.rungs.rungs_are_only_known_complexities
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestRungsAreOnlyKnownComplexities(t *testing.T) {
	for _, name := range KindNames() {
		row, err := KindNamed(name)
		if err != nil {
			t.Fatal(err)
		}
		rungs := RungsOf(row)
		if !slices.Contains(rungs, "quick") {
			t.Errorf("%s says %v, with no quick", name, rungs)
		}
		for _, rung := range rungs {
			if !slices.Contains(Complexities(), rung) {
				t.Errorf("%s says %q, which is no complexity", name, rung)
			}
		}
	}
}

// TestAKindThatSaysNothingHasQuickAlone is the anti-test of a kind with a
// madeAt and no word on its rungs: it is not given a rung it may refuse.
//
//	tests: KindNamed, RungsOf
//	behaviour: a tower, which lists no rungs, has quick alone
//	ft:id=manufacture.rungs.a_kind_that_says_nothing_has_quick_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-21
func TestAKindThatSaysNothingHasQuickAlone(t *testing.T) {
	row, err := KindNamed("tower")
	if err != nil {
		t.Fatal(err)
	}
	if got := RungsOf(row); !slices.Equal(got, []string{"quick"}) {
		t.Errorf("rungs %v, want quick alone", got)
	}
}
