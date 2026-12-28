// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"slices"
	"testing"
)

// familyCases are one species a scene names with each family word.
var familyCases = map[string]string{"fish": "pacific-sardine",
	"bird": "grey-heron", "pinniped": "walrus", "seasonal": "valley-oak",
	"conifer": "spruce", "cactus": "saguaro", "cereal": "zea-mays",
	"theropod": "allosaurus", "squid": "humboldt-squid", "whale": "orca",
	"reptile": "hatzegopteryx", "snake": "python-sebae",
	"sauropod": "diplodocus-carnegii", "fern": "fern",
	"kelp": "macrocystis-pyrifera", "bovid": "nilgai",
	"canid": "miniature-pinscher-black", "citrus": "citrus-limon"}

// TestAFamilyAndASpeciesFindTheEntry
//
//	tests: Registry.Find, Entry.Names
//	behaviour: each family and species pair finds its entry, and a heron is found by binomial too
//	ft:id=registry.family.a_family_and_a_species_find_the_entry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestAFamilyAndASpeciesFindTheEntry(t *testing.T) {
	found := defaultRegistry(t)
	for family, species := range familyCases {
		entry, err := found.Find(family, species)
		if err != nil || entry.Names().Short != species {
			t.Errorf("%s %s = %v, %v", family, species, entry, err)
		}
	}
	byScience, err := found.Find("bird", "Ardea cinerea")
	if err != nil || byScience.Names().Short != "grey-heron" {
		t.Fatalf("a bird by its binomial = %v, %v", byScience, err)
	}
}

// TestEveryFamilyWordHasACase
//
//	tests: Families
//	behaviour: the families held are exactly those the cases list
//	ft:id=registry.family.every_family_word_has_a_case
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestEveryFamilyWordHasACase(t *testing.T) {
	words := Families()
	got := make([]string, 0, len(familyCases))
	for word := range familyCases {
		got = append(got, word)
	}
	slices.Sort(got)
	if !slices.Equal(words, got) {
		t.Fatalf("families %v, cases %v", words, got)
	}
}

// TestAScenesBookPathIntoManufactoryIsKnown
//
//	tests: IsBookPath
//	behaviour: builtin and manufactory paths are book paths, and lookalike or outside paths are not
//	ft:id=registry.family.a_scenes_book_path_into_manufactory_is_known
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestAScenesBookPathIntoManufactoryIsKnown(t *testing.T) {
	into := []string{"@builtin", "../manufactory/manufacture/plants/x.yaml",
		"../../manufacture/animals/fish.yaml", "manufactory/a.yaml"}
	for _, file := range into {
		if !IsBookPath(file) {
			t.Errorf("%q is manufactory's and was not known", file)
		}
	}
	outside := []string{"", "hatz-glide.yaml", "../../models/animals/hatz.yaml",
		"my-manufacturers.yaml", "unmanufactured/a.yaml"}
	for _, file := range outside {
		if IsBookPath(file) {
			t.Errorf("%q is not manufactory's and was refused", file)
		}
	}
}

// TestAFamilyRefusesWhatIsNotItsOwn
//
//	tests: Registry.Find, InFamily
//	behaviour: a heron is no fish, and unknown names and a dragon family are not found
//	ft:id=registry.family.a_family_refuses_what_is_not_its_own
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestAFamilyRefusesWhatIsNotItsOwn(t *testing.T) {
	found := defaultRegistry(t)
	if _, err := found.Find("fish", "grey-heron"); err == nil {
		t.Error("a heron was found as a fish")
	}
	if _, err := found.Find("fish", "no-such-fish"); err == nil {
		t.Error("an unknown name was found")
	}
	if _, err := found.Find("dragon", "smaug"); err == nil {
		t.Error("a family the registry does not hold was found")
	}
	if InFamily("dragon") || !InFamily("fish") {
		t.Error("InFamily disagrees with the families held")
	}
}
