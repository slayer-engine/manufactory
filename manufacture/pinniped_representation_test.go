// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"
)

// TestPinnipedRepresentationValidatesOptions
//
//	tests: ReadPinnipedProfiles, PinnipedProfiles.NewPinnipedRepresentation
//	behaviour: only listed species, pose and representation combinations are accepted, and a nil book is refused
//	ft:id=manufacture.pinniped_representation.pinniped_representation_validates_options
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestPinnipedRepresentationValidatesOptions(t *testing.T) {
	book, err := ReadPinnipedProfiles("pinnipeds.yaml", pinnipedProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		species, pose, representation string
		valid                         bool
	}{
		{"harbor-seal", "", "bones", true},
		{"walrus", "", "bones", true},
		{"walrus", "", "volumes", true},
		{"walrus", "lying", "volumes", true},
		{"walrus", "swimming", "skin", true},
		{"harbor-seal", "swimming", "bones", false},
		{"walrus", "swimming", "bones", false},
		{"walrus", "swimming", "volumes", false},
		{"hawaiian-monk-seal", "", "bones", false},
		{"harbor-seal", "", "volumes", false},
		{"walrus", "", "unknown", false},
		{"absent", "", "bones", false},
	} {
		t.Run(tc.species+"/"+tc.pose+"/"+tc.representation, func(t *testing.T) {
			_, err := book.NewPinnipedRepresentation(tc.species, tc.pose, tc.representation)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v: %v", tc.valid, err)
			}
		})
	}
	if _, err := (*PinnipedProfiles)(nil).NewPinnipedRepresentation("walrus", "", "bones"); err == nil {
		t.Fatal("accepted nil book")
	}
}

// TestPinnipedRepresentationRefusesUnknownSpecies
//
//	tests: PinnipedProfiles.NewPinnipedRepresentation
//	behaviour: unknown species name returns an error instead of a representation kind
//	anti-test of: TestPinnipedRepresentationsUseTheirOwnAnatomy
//	added: 2026-12-20
//
//	ft:id=manufacture.pinniped_representation.pinniped_representation_refuses_unknown_species
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestPinnipedRepresentationRefusesUnknownSpecies(t *testing.T) {
	book, err := ReadPinnipedProfiles("book.yaml", pinnipedProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewPinnipedRepresentation("not-a-pinniped", "", "bones"); err == nil {
		t.Fatal("expected error for unknown pinniped species")
	}
}
