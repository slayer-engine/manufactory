// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"os"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/registry/internal/namegen"
)

// TestTheZeroAnswerClaimsNothing
//
//	tests: Answer.Get
//	behaviour: a zero or not-applicable answer gives no value
//	ft:id=registry.anti.the_zero_answer_claims_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestTheZeroAnswerClaimsNothing(t *testing.T) {
	var answer Answer[int]
	if value, known := answer.Get(); known || value != 0 ||
		answer.State != Unknown {
		t.Fatalf("zero answer = %+v, known %v", answer, known)
	}
	if _, known := NotApplicableAnswer[int]().Get(); known {
		t.Fatal("a not applicable answer gave a value")
	}
}

// TestAnUnsureEntryIsNeverKept
//
//	tests: Select, Registry.Under, LivesAt
//	behaviour: selecting plants that live at the Tidal Basin keeps none while their ranges are unknown
//	ft:id=registry.anti.an_unsure_entry_is_never_kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestAnUnsureEntryIsNeverKept(t *testing.T) {
	found := defaultRegistry(t)
	got := Select(found.Under("plants"), LivesAt(tidalBasin, Present))
	if len(got.Kept) != 0 {
		t.Fatalf("kept %v on an unknown range", shortNames(got.Kept))
	}
}

// TestADroppedEntryIsNotCountedAsSetAside
//
//	tests: Select, Registry.Under, LivesAt, Flowering
//	behaviour: a dormant conifer is dropped, and all the others are counted as set aside
//	ft:id=registry.anti.a_dropped_entry_is_not_counted_as_set_aside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestADroppedEntryIsNotCountedAsSetAside(t *testing.T) {
	found := seasonRegistry(t)
	got := Select(found.Under("plants/conifers"),
		LivesAt(tidalBasin, Present), Flowering(tidalBasin, aprilFirst))
	every := Select(found.Under("plants/conifers"))
	dormant, _ := found.Named("picea-glauca")
	if dormant == nil || got.SetAside != len(every.Kept)-1 {
		t.Fatalf("set aside %d of %d; the dormant tree is dropped, not "+
			"unsure, and the range of the rest is unknown", got.SetAside,
			len(every.Kept))
	}
}

// TestUnderTakesWholeSegmentsOnly
//
//	tests: Select, Registry.Under
//	behaviour: a half segment matches nothing, end slashes are ignored and an empty path gives all
//	ft:id=registry.anti.under_takes_whole_segments_only
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestUnderTakesWholeSegmentsOnly(t *testing.T) {
	found := defaultRegistry(t)
	if got := Select(found.Under("plants/conif")); len(got.Kept) != 0 {
		t.Fatalf("a half a segment matched %v", shortNames(got.Kept))
	}
	// The A-12, the other fixed wings, the rotorcraft, the ekranoplan and
	// the ornithopter.
	const aircraft = 24
	if got := Select(found.Under("/machines/vehicles/aircraft/")); len(got.Kept) !=
		aircraft {
		t.Fatalf("slashes at the ends hid the aircraft: %v",
			shortNames(got.Kept))
	}
	if got := Select(found.Under("")); len(got.Kept) != len(nameRows) {
		t.Fatalf("the empty path gave %d of %d", len(got.Kept),
			len(nameRows))
	}
}

// TestEraOverlapNeedsSharedTime
//
//	tests: Era.Overlaps
//	behaviour: the Late Jurassic does not overlap the present, and the present overlaps itself
//	ft:id=registry.anti.era_overlap_needs_shared_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestEraOverlapNeedsSharedTime(t *testing.T) {
	jurassic := Era{Name: "Late Jurassic", Start: 163e6, End: 145e6}
	if jurassic.Overlaps(Present) || Present.Overlaps(jurassic) {
		t.Fatal("the Late Jurassic overlaps now")
	}
	if !Present.Overlaps(Present) {
		t.Fatal("now does not overlap now")
	}
}

// TestTheNameTableIsWhatTheListSays
//
//	tests: namegen.Parse, namegen.Generate
//	behaviour: names_gen.go is exactly what names.list generates
//	ft:id=registry.anti.the_name_table_is_what_the_list_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestTheNameTableIsWhatTheListSays(t *testing.T) {
	list, err := os.Open("names.list")
	if err != nil {
		t.Fatal(err)
	}
	defer list.Close()
	rows, err := namegen.Parse(list)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(nameRows) {
		t.Fatalf("names.list has %d rows, names_gen.go %d: run go "+
			"generate", len(rows), len(nameRows))
	}
	code, err := namegen.Generate(rows, "registry")
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile("names_gen.go")
	if err != nil || !slices.Equal(code, have) {
		t.Fatalf("names_gen.go is not what names.list generates (%v): "+
			"run go generate", err)
	}
}
