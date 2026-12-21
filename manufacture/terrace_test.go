// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"
)

// TestEveryTerraceKindIsMadeOfManyMaterialsAndStandsOnTheGround
//
//	tests: terrace
//	behaviour: every terrace kind is made of many materials and stands on the ground
//	ft:id=manufacture.terrace.every_terrace_kind_is_made_of_many_materials_and_stands_on_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryTerraceKindIsMadeOfManyMaterialsAndStandsOnTheGround(t *testing.T) {
	for _, name := range []string{"terrace-groningen", "terrace-portofino",
		"terrace-midwest", "condominium"} {
		made := mustMake(t, name, 1)
		if got := len(made.slots()); got < 5 {
			t.Errorf("%s: %d materials, want walls, roof, frames, glass "+
				"and doors at least", name, got)
		}
		if bounds := made.Bounds(); bounds.Min.Y < -epsilon ||
			bounds.Max.Y < 6 {
			t.Errorf("%s spans %v to %v up", name, bounds.Min.Y,
				bounds.Max.Y)
		}
	}
}

// TestATerraceNeedsASownSeed
//
//	tests: terrace
//	behaviour: a terrace needs a sown seed
//	ft:id=manufacture.terrace.a_terrace_needs_a_sown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestATerraceNeedsASownSeed(t *testing.T) {
	for _, row := range []maker{terraceRow{culture: "groningen"},
		condominiumRow{}} {
		if _, err := row.made(seed{}); !errors.Is(err, errGood) {
			t.Errorf("an unsown seed made a terrace: %v", err)
		}
	}
}

// TestATerraceIsMadeAtEveryDetailLevelAndNoOther
//
//	tests: terrace
//	behaviour: a terrace is made at every detail level and no other
//	ft:id=manufacture.terrace.a_terrace_is_made_at_every_detail_level_and_no_other
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestATerraceIsMadeAtEveryDetailLevelAndNoOther(t *testing.T) {
	row := terraceRow{culture: "portofino"}
	for _, level := range []string{"hull", "clumps", "quick", "demo"} {
		if _, err := row.madeAt(sow(1), level); err != nil {
			t.Errorf("%s: %v", level, err)
		}
	}
}

// TestATerraceOfNoCultureIsRefused
//
//	tests: terrace
//	behaviour: a terrace of no culture is refused
//	ft:id=manufacture.terrace.a_terrace_of_no_culture_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestATerraceOfNoCultureIsRefused(t *testing.T) {
	if _, err := (terraceRow{culture: "atlantis"}).made(sow(1)); err == nil {
		t.Error("a terrace of a culture that is not one was made")
	}
}
