package manufacture

import "testing"

// TestKindOwnerOfAKindWithNoFamily checks that a kind of manufacture's own
// says manufacture, which is the package that declares its row.
func TestKindOwnerOfAKindWithNoFamily(t *testing.T) {
	got, ok := KindOwner("log")
	if !ok || got != packagePath[kind]() {
		t.Fatalf("log: owner %q, %v", got, ok)
	}
}

// TestZeroKindHasNoOwner is the anti-test of the owner of a kind: a kind
// with no row names no package.
func TestZeroKindHasNoOwner(t *testing.T) {
	if got := (Kind{}).Owner(); got != "" {
		t.Fatalf("zero kind owner %q", got)
	}
}

// TestKindOwnerRefusesWhatIsNotInTheTable is the anti-test: a name the table
// does not hold has no owner, and is not given manufacture's by default.
func TestKindOwnerRefusesWhatIsNotInTheTable(t *testing.T) {
	if got, ok := KindOwner("no-such-kind"); ok || got != "" {
		t.Fatalf("no-such-kind: owner %q, %v", got, ok)
	}
}

// TestEveryKindHasAnOwner checks that the table never answers with an empty
// path, which an unnamed maker type would give.
func TestEveryKindHasAnOwner(t *testing.T) {
	for _, name := range KindNames() {
		if got, ok := KindOwner(name); !ok || got == "" {
			t.Errorf("%s: owner %q, %v", name, got, ok)
		}
	}
}
