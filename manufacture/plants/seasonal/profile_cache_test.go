// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package seasonal

import (
	"math"
	"testing"
)

// TestPlantCellCacheDistinguishesSameNamedProfiles
//
//	tests: Profile.cell
//	behaviour: two profiles of one name with different leaf length get different foliage cells
//	ft:id=manufacture.profile_cache.plant_cell_cache_distinguishes_same_named_profiles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestPlantCellCacheDistinguishesSameNamedProfiles(t *testing.T) {
	first := plantProfiles["valley-oak"]
	second := first
	second.LeafLength *= 2
	first.Kind = "cache-reuse-example"
	second.Kind = first.Kind
	a, err := first.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a == b || a.bounds == b.bounds {
		t.Fatal("different foliage reused the same prototype")
	}
	var done = make(chan *plantCell, 2)
	for _, p := range []Profile{first, second} {
		go func(p Profile) { cell, _ := p.cell("quick", 0); done <- cell }(p)
	}
	x, y := <-done, <-done
	if x == nil || y == nil || x == y {
		t.Fatal("parallel profiles shared a prototype")
	}
}

// TestPlantCellsShareOnlyWithinBookAndByGeometry
//
//	tests: Read, Book.Get, Profile.cell
//	behaviour: a cell is shared across name and date changes, but not between two books
//	ft:id=manufacture.profile_cache.plant_cells_share_only_within_book_and_by_geometry
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestPlantCellsShareOnlyWithinBookAndByGeometry(t *testing.T) {
	firstBook, err := Read("first.yaml", raw, testPolicy)
	if err != nil {
		t.Fatal(err)
	}
	secondBook, err := Read("second.yaml", raw, testPolicy)
	if err != nil {
		t.Fatal(err)
	}
	profile, found := firstBook.Get("valley-oak")
	if !found {
		t.Fatal("missing valley oak")
	}
	altered := profile
	altered.Kind, altered.By, altered.Date = "different-name", "someone", "tomorrow"
	a, err := profile.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	b, err := altered.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("nongeometry metadata created a second cell")
	}
	other, found := secondBook.Get("valley-oak")
	if !found {
		t.Fatal("missing valley oak")
	}
	c, err := other.cell("quick", 0)
	if err != nil {
		t.Fatal(err)
	}
	if a == c {
		t.Fatal("separate profile books share a process-global cache")
	}
}

// TestPlantProfilesRejectNumbersThatCannotBeGrown
//
//	tests: Profile.valid, Profile.Plan, Profile.Attachments
//	behaviour: a huge scale or a vanishingly small cell spacing is refused
//	ft:id=manufacture.profile_cache.plant_profiles_reject_numbers_that_cannot_be_grown
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestPlantProfilesRejectNumbersThatCannotBeGrown(t *testing.T) {
	profile := plantProfiles["valley-oak"]
	profile.Scale.Maximum = 1e300
	if err := profile.valid(); err == nil {
		t.Fatal("huge profile accepted")
	}
	profile = plantProfiles["valley-oak"]
	plan, err := profile.Plan(sow(1))
	if err != nil {
		t.Fatal(err)
	}
	for _, spacing := range []float64{math.SmallestNonzeroFloat64, 1e-150} {
		profile.CellSpacing = spacing
		plant := profile
		if _, err := plant.Attachments(plan, "quick"); err == nil {
			t.Fatalf("spacing %g accepted", spacing)
		}
	}
}

// TestPlantBookSnapshotsPolicyAndRoots
//
//	tests: Read, Book.Get, Profile.valid, Profile.cell
//	behaviour: an incomplete policy is refused, and later changes to policy or roots leave the book alone
//	ft:id=manufacture.profile_cache.plant_book_snapshots_policy_and_roots
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestPlantBookSnapshotsPolicyAndRoots(t *testing.T) {
	for _, policy := range []*Policy{nil, {}, {Value: plantValue}, {Sow: sow}} {
		if _, err := Read("plants.yaml", raw, policy); err == nil {
			t.Fatal("accepted an incomplete policy")
		}
	}
	policy := &Policy{Value: plantValue, Sow: sow}
	book, err := Read("plants.yaml", raw, policy)
	if err != nil {
		t.Fatal(err)
	}
	first, ok := book.Get("avicennia-marina")
	if !ok || first.Roots == nil {
		t.Fatal("missing mangrove roots")
	}
	wantRadius := first.Roots.Radius
	first.Roots.Radius *= 2
	second, ok := book.Get("avicennia-marina")
	if !ok || second.Roots.Radius != wantRadius {
		t.Fatal("book shared a mutable roots pointer")
	}
	policy.Value = func(string) float64 { return -1 }
	policy.Sow = nil
	if err := second.valid(); err != nil {
		t.Fatalf("book policy changed: %v", err)
	}
	if _, err := second.cell("quick", 0); err != nil {
		t.Fatalf("book seed factory changed: %v", err)
	}
}
