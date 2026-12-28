// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
)

// TestEveryRowOpensAndACraftIsNoPart
//
//	tests: isVehicle, craft, Default
//	behaviour: every row of names.list opens, and a craft whose name begins
//	as a part's does is a vehicle while the parts beside it are not
//	ft:id=registry.craft.every_row_opens_and_a_craft_is_no_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestEveryRowOpensAndACraftIsNoPart(t *testing.T) {
	found, err := Default(nil)
	if err != nil {
		t.Fatalf("the registry does not open: %v", err)
	}
	for _, row := range nameRows {
		if _, known := found.Named(row.Short); !known {
			t.Errorf("%s has a row and no entry", row.Short)
		}
	}
	for _, name := range craft {
		if !slices.ContainsFunc(notVehicles, func(prefix string) bool {
			return strings.HasPrefix(name, prefix)
		}) {
			t.Errorf("%s does not begin as a part does and needs no excuse", name)
		}
		if !slices.Contains(manufacture.VehicleModels(), name) {
			t.Errorf("%s is a craft with no vehicle file", name)
		}
	}
	for _, part := range []string{"architeuthis-passage", "porcupine-cell"} {
		if _, known := found.Named(part); known || isVehicle(part) {
			t.Errorf("%s is a part and has an entry", part)
		}
	}
}

// TestARowNeitherCraftNorPartIsRefused
//
//	tests: entriesOf, vehicleEntries
//	behaviour: a row that names no vehicle, and a part given a row, are each
//	refused by name
//	ft:id=registry.craft.a_row_neither_craft_nor_part_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARowNeitherCraftNorPartIsRefused(t *testing.T) {
	for id, name := range map[string]string{
		"NoSuchCraft":         "no-such-craft",
		"ArchiteuthisPassage": "architeuthis-passage",
	} {
		makers, err := vehicleEntries()
		if err != nil {
			t.Fatal(err)
		}
		_, err = entriesOf([]nameRow{{ID: id, Short: name,
			Kind: "machines/vehicles/" + name}}, map[string]builtThing{}, makers)
		if err == nil || !strings.Contains(err.Error(), id) ||
			!strings.Contains(err.Error(), "neither") {
			t.Errorf("%s: %v; want a refusal that names it", name, err)
		}
	}
}
