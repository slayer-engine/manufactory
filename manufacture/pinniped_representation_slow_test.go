//go:build slow

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"bytes"
	"testing"
)

// TestPinnipedRepresentationsUseTheirOwnAnatomy
//
//	tests: ReadPinnipedProfiles, PinnipedProfiles.NewPinnipedRepresentation
//	behaviour: modifying thoracic/cervical anatomy changes the generated representation geometry
//	added: 2026-12-20
//
//	ft:id=manufacture.pinniped_representation.pinniped_representations_use_their_own_anatomy
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic;short-gated;build-tags:slow
//	ft:objective=none
func TestPinnipedRepresentationsUseTheirOwnAnatomy(t *testing.T) {
	old, err := ReadPinnipedProfiles("old.yaml", pinnipedProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	changed := bytes.Replace(pinnipedProfilesRaw, []byte("thoracic: 14"), []byte("thoracic: 15"), 1)
	changed = bytes.Replace(changed, []byte(`thoracic: {basis: read, source: "Pierce, Clack and Hutchinson 2011, Journal of Anatomy 219:502, PMC3196755", value: 14}`), []byte("thoracic: {basis: picked}"), 1)
	changed = bytes.Replace(changed, []byte("cervical: 7"), []byte("cervical: 8"), 1)
	newBook, err := ReadPinnipedProfiles("new.yaml", changed)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ species, representation string }{
		{"harbor-seal", "bones"}, {"walrus", "bones"}, {"walrus", "volumes"},
	} {
		t.Run(tc.species+"/"+tc.representation, func(t *testing.T) {
			first, err := old.NewPinnipedRepresentation(tc.species, "", tc.representation)
			if err != nil {
				t.Fatal(err)
			}
			second, err := newBook.NewPinnipedRepresentation(tc.species, "", tc.representation)
			if err != nil {
				t.Fatal(err)
			}
			if testing.Short() {
				_ = first
				_ = second
				return
			}
			one, err := Make(first, Sow(5))
			if err != nil {
				t.Fatal(err)
			}
			two, err := Make(second, Sow(5))
			if err != nil {
				t.Fatal(err)
			}
			if referenceDigest(t, one) == referenceDigest(t, two) {
				t.Fatal("anatomy edit changed no representation geometry")
			}
		})
	}
}
