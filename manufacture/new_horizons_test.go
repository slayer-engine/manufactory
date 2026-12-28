// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// TestNewHorizonsRegisteredAndHasThreeSourcedParts
//
//	tests: kindNamed, makeOf, part.skin
//	behaviour: new-horizons makes three parts of 7764, 10192 and 4258 faces
//	ft:id=manufacture.new_horizons.new_horizons_registered_and_has_three_sourced_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestNewHorizonsRegisteredAndHasThreeSourcedParts(t *testing.T) {
	row, err := kindNamed("new-horizons")
	if err != nil {
		t.Fatal(err)
	}
	made, err := makeOf(row, sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if len(made.parts) != 3 {
		t.Fatalf("got %d parts", len(made.parts))
	}
	got := []int{7764, 10192, 4258}
	for i, p := range made.parts {
		if n := len(p.skin()); n != got[i] {
			t.Fatalf("part %d: %d faces, want %d", i, n, got[i])
		}
	}
}

// TestNewHorizonsVTADIsRegistered
//
//	tests: kindNamed, makeOf, part.skin
//	behaviour: new-horizons-vtad makes 12 parts holding 8260 faces
//	ft:id=manufacture.new_horizons.new_horizons_vtad_is_registered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-18
func TestNewHorizonsVTADIsRegistered(t *testing.T) {
	row, err := kindNamed("new-horizons-vtad")
	if err != nil {
		t.Fatal(err)
	}
	made, err := makeOf(row, sow(1))
	if err != nil {
		t.Fatal(err)
	}
	if len(made.parts) != 12 {
		t.Fatalf("%d parts", len(made.parts))
	}
	total := 0
	for _, p := range made.parts {
		total += len(p.skin())
	}
	if total != 8260 {
		t.Fatalf("%d faces", total)
	}
}
