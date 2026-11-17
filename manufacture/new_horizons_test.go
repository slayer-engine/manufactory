package manufacture

import "testing"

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
