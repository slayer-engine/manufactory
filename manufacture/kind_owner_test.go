// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
)

// TestKindOwnerOfAKindWithNoFamily checks that a kind of manufacture's own
// says manufacture, which is the package that declares its row.
//
//	tests: kind_owner
//	behaviour: kind owner of a kind with no family
//	ft:id=manufacture.kind_owner.kind_owner_of_a_kind_with_no_family
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestKindOwnerOfAKindWithNoFamily(t *testing.T) {
	got, ok := KindOwner("log")
	if !ok || got != packagePath[kind]() {
		t.Fatalf("log: owner %q, %v", got, ok)
	}
}

// TestZeroKindHasNoOwner is the anti-test of the owner of a kind: a kind
// with no row names no package.
//
//	tests: kind_owner
//	behaviour: zero kind has no owner
//	ft:id=manufacture.kind_owner.zero_kind_has_no_owner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestZeroKindHasNoOwner(t *testing.T) {
	if got := (Kind{}).Owner(); got != "" {
		t.Fatalf("zero kind owner %q", got)
	}
}

// TestKindOwnerRefusesWhatIsNotInTheTable is the anti-test: a name the table
// does not hold has no owner, and is not given manufacture's by default.
//
//	tests: kind_owner
//	behaviour: kind owner refuses what is not in the table
//	ft:id=manufacture.kind_owner.kind_owner_refuses_what_is_not_in_the_table
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestKindOwnerRefusesWhatIsNotInTheTable(t *testing.T) {
	if got, ok := KindOwner("no-such-kind"); ok || got != "" {
		t.Fatalf("no-such-kind: owner %q, %v", got, ok)
	}
}

// ownedByManufacture is whether an animal or human kind answers with
// manufacture's own package path, which is the answer of a row that names
// no owner. An animal kind is built by its family's package, and a human
// kind, whose names begin adult, by the primates package.
func ownedByManufacture(name string, how maker) bool {
	built := familyOf(how) == "animal" || strings.HasPrefix(name, "adult-")
	return built && ownerOf(how) == packagePath[kind]()
}

// unownedAnimal is a row that names no owner, as a new family row would be
// before it was given one.
type unownedAnimal struct{}

// made makes nothing; the row is only asked whose it is.
func (unownedAnimal) made(seed) (good, error) { return good{}, nil }

// TestEveryKindHasAnOwner checks that the table never answers with an empty
// path, which an unnamed maker type would give, and that no animal or human
// kind answers with manufacture's own.
//
//	tests: kind_owner
//	behaviour: every kind has an owner
//	ft:id=manufacture.kind_owner.every_kind_has_an_owner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryKindHasAnOwner(t *testing.T) {
	rows, owners := table(), KindOwners()
	if len(owners) != len(rows) {
		t.Fatalf("%d owners for %d kinds", len(owners), len(rows))
	}
	for name, how := range rows {
		got := owners[name]
		if got == "" || got != ownerOf(how) {
			t.Errorf("%s: owner %q, want %q", name, got, ownerOf(how))
		}
		if ownedByManufacture(name, how) {
			t.Errorf("%s is built by a family package, not %s", name, got)
		}
	}
}

// TestKindOwnersReturnsAnIndependentMap
//
//	tests: kind_owner
//	behaviour: kind owners returns an independent map
//	ft:id=manufacture.kind_owner.kind_owners_returns_an_independent_map
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestKindOwnersReturnsAnIndependentMap(t *testing.T) {
	owners := KindOwners()
	owners["log"] = "changed"
	single, ok := KindOwner("log")
	if got := KindOwners()["log"]; !ok || got != single {
		t.Fatalf("log: owner %q, want %q", got, single)
	}
}

// TestAnAnimalWithNoOwnerAnswersManufacture is the anti-test of the check
// above: a human row with no owner is caught, and a kind of manufacture's
// own, which is rightly its own, is not.
//
//	tests: kind_owner
//	behaviour: an animal with no owner answers manufacture
//	ft:id=manufacture.kind_owner.an_animal_with_no_owner_answers_manufacture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestAnAnimalWithNoOwnerAnswersManufacture(t *testing.T) {
	if !ownedByManufacture("adult-torso-study", unownedAnimal{}) {
		t.Error("an adult kind with no owner was let through")
	}
	if ownedByManufacture("log", table()["log"]) {
		t.Error("a kind with no family was called an animal")
	}
}
