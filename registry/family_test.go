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
	"kelp": "macrocystis-pyrifera"}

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
