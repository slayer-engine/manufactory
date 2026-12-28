// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/cities"
	"github.com/slayer-engine/scrith/maths"
)

// telescopeName is the kind a telescope on a roof is.
const telescopeName = "optical-observatory"

// telescopeScale is the share of its catalogue size a telescope is drawn
// at in these tests, as the condominium's culture gives it.
const telescopeScale = 0.4

// keepers are the condominiums of the seeds that keep a telescope, drawn
// at the demo level, each with the good made of what it draws before any
// telescope is stood on it.
type keeper struct {
	base   good
	design cities.Design
	from   seed
}

func keepers(t *testing.T) []keeper {
	t.Helper()
	const district = 256
	var found []keeper
	for index := range 24 {
		from := Sow(uint64(index * district))
		design, err := cities.CondominiumAt(cities.Seed(from.number), nil,
			"demo")
		if err != nil {
			t.Fatal(err)
		}
		if len(design.Mounts) == 0 {
			continue
		}
		drawn, err := design.Rendered("demo")
		if err != nil {
			t.Fatal(err)
		}
		base, err := goodOfRendered(drawn)
		if err != nil {
			t.Fatal(err)
		}
		found = append(found, keeper{base, design, from})
	}
	if len(found) == 0 {
		t.Fatal("no condominium of the seeds keeps a telescope")
	}
	return found
}

// TestEveryMountIsTheCataloguesObservatory
//
//	tests: kindNamed
//	behaviour: every mount a condominium keeps names a kind the catalogue has
//	ft:id=manufacture.condomounts.every_mount_is_the_catalogues_observatory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryMountIsTheCataloguesObservatory(t *testing.T) {
	for _, one := range keepers(t) {
		for _, mount := range one.design.Mounts {
			if _, err := kindNamed(mount.Kind); err != nil {
				t.Errorf("a mount of the kind %q: %v", mount.Kind, err)
			}
		}
	}
}

// TestACondominiumWithItsTelescopesIsAlwaysAMesh
//
//	tests: condominiumRow.madeAt, good.things, good.PartCount
//	behaviour: each condominium with mounts turns into things, and at least one gains telescope parts
//	ft:id=manufacture.condomounts.a_condominium_with_its_telescopes_is_always_a_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestACondominiumWithItsTelescopesIsAlwaysAMesh(t *testing.T) {
	drawn := 0
	for _, one := range keepers(t) {
		made, err := condominiumRow{}.madeAt(one.from, "demo")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := made.things(maths.Local()); err != nil {
			t.Errorf("seed %d: not a mesh: %v", one.from.number, err)
		}
		if made.PartCount() > one.base.PartCount() {
			drawn++
		}
	}
	if drawn == 0 {
		t.Error("no telescope was drawn on any condominium that keeps one")
	}
}

// TestSomeTelescopesAreDrawnAndSomeAreLeftOutWhereTheyWillNotMesh
//
//	tests: withMounts, good.PartCount
//	behaviour: of 60 places for a telescope, some add parts and some are left out, with no error
//	ft:id=manufacture.condomounts.some_telescopes_are_drawn_and_some_are_left_out_where_they_will_not_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestSomeTelescopesAreDrawnAndSomeAreLeftOutWhereTheyWillNotMesh(t *testing.T) {
	base := keepers(t)[0]
	drawn, left := 0, 0
	for index := range 60 {
		at := maths.V(float64(index)*0.37-30, 18+float64(index%7)*3.1,
			float64(index%13)*1.73-20)
		mount := cities.Mount{Kind: telescopeName,
			Place: maths.NewSubspace(at, maths.Identity, telescopeScale)}
		with, err := withMounts(base.base, []cities.Mount{mount}, base.from,
			"demo")
		if err != nil {
			t.Fatalf("place %d: %v", index, err)
		}
		if with.PartCount() > base.base.PartCount() {
			drawn++
		} else {
			left++
		}
	}
	if drawn == 0 || left == 0 {
		t.Errorf("%d telescopes drawn and %d left out, of 60 places", drawn,
			left)
	}
}

// TestAMountOfAKindThereIsNoneOfIsRefused
//
//	tests: withMounts
//	behaviour: a mount of no-such-kind is an error
//	ft:id=manufacture.condomounts.a_mount_of_a_kind_there_is_none_of_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAMountOfAKindThereIsNoneOfIsRefused(t *testing.T) {
	one := keepers(t)[0]
	nothing := []cities.Mount{{Kind: "no-such-kind", Place: maths.Local()}}
	if _, err := withMounts(one.base, nothing, one.from, "demo"); err == nil {
		t.Error("a mount of a kind that does not exist was made")
	}
}

// TestAGoodWithNoMountsIsReturnedAsItWas
//
//	tests: withMounts, good.PartCount
//	behaviour: a good given no mounts keeps its part count
//	ft:id=manufacture.condomounts.a_good_with_no_mounts_is_returned_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAGoodWithNoMountsIsReturnedAsItWas(t *testing.T) {
	one := keepers(t)[0]
	same, err := withMounts(one.base, nil, one.from, "demo")
	if err != nil || same.PartCount() != one.base.PartCount() {
		t.Errorf("a good with no mounts came back changed: %v", err)
	}
}
