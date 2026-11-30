package manufacture

import (
	"strings"
	"testing"

	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/primates"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/crocodylians"
	"github.com/janearc/slayer/manufacture/animals/vertebrates/reptiles/pliosaurs"
)

// TestKindOwnerNamesTheFamilyPackage checks that every adult human kind
// says the primates package built it, and that the answer is the package's
// own import path.
func TestKindOwnerNamesTheFamilyPackage(t *testing.T) {
	want := packagePath[primates.Human]()
	if !strings.HasSuffix(want, "/mammals/primates") {
		t.Fatalf("primates path %q", want)
	}
	seen := 0
	for _, name := range KindNames() {
		if !strings.HasPrefix(name, "adult-human-") && !strings.HasPrefix(name, "adult-chest-") {
			continue
		}
		seen++
		if got, ok := KindOwner(name); !ok || got != want {
			t.Errorf("%s: owner %q, %v; want %q", name, got, ok, want)
		}
	}
	if seen == 0 {
		t.Fatal("the table has no adult human kind")
	}
}

// TestPackageOfFuncIsTheDeclaringPackage checks the owner of the packages
// that offer functions and no types.
func TestPackageOfFuncIsTheDeclaringPackage(t *testing.T) {
	if got := packageOfFunc(pliosaurs.NewComposite); !strings.HasSuffix(got, "/reptiles/pliosaurs") {
		t.Errorf("pliosaurs: %q", got)
	}
	if got := packageOfFunc(crocodylians.NewCrocodylian); !strings.HasSuffix(got, "/reptiles/crocodylians") {
		t.Errorf("crocodylians: %q", got)
	}
}

// TestAnimalKindsNameTheirFamily checks that a kind made from an animal
// book says the package of its family, species by species.
func TestAnimalKindsNameTheirFamily(t *testing.T) {
	must := func(row Kind, err error) Kind {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	orca := must(defaultWhaleProfiles.NewOrca("", ""))
	squid := must(defaultSquidProfiles.NewSquidKind("humboldt-squid", 0))
	pliosaur := must(defaultReptileProfiles.NewPliosaur(""))
	croc := must(defaultReptileProfiles.NewPurussaurus())
	hatz := must(defaultReptileProfiles.NewHatzegopteryx(""))
	seal := must(defaultPinnipedProfiles.NewHarborSeal())
	for _, test := range []struct {
		name   string
		row    Kind
		suffix string
	}{
		{"orca", orca, "/mammals/whales"},
		{"humboldt-squid", squid, "/molluscs/squid"},
		{"pliosaur", pliosaur, "/reptiles/pliosaurs"},
		{"purussaurus", croc, "/reptiles/crocodylians"},
		{"hatzegopteryx", hatz, "/reptiles/pterosaurs"},
		{"harbor-seal", seal, "/mammals/pinnipeds"},
	} {
		if got := test.row.Owner(); !strings.HasSuffix(got, test.suffix) {
			t.Errorf("%s: owner %q, want a path ending %q", test.name, got, test.suffix)
		}
	}
}
