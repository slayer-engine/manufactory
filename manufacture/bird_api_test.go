// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	birds "github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/dinosaurs/theropods/birds"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"testing"
)

var birdRead = func() *birds.Book {
	book, err := birds.Read("birds.yaml", birdRaw)
	if err != nil {
		panic(err)
	}
	return book
}()
var birdStances = []string{birds.Standing, birds.Gliding, birds.Bones, birds.Outlined}

func birdThings(key, stance string, from seed, at maths.Subspace) ([]thing.Thing, maths.Box, error) {
	bird, err := birdRead.New(key, stance)
	if err != nil {
		return nil, maths.Box{}, err
	}
	return bird.Build(from, at)
}

// TestBirdSpeciesAreNotRegistryAliases
//
//	tests: table, KindNamed
//	behaviour: no bird species and stance is registered as a bird- kind name
//	ft:id=manufacture.bird_api.bird_species_are_not_registry_aliases
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBirdSpeciesAreNotRegistryAliases(t *testing.T) {
	rows := table()
	for _, key := range birdRead.Species() {
		for _, stance := range birdStances {
			if _, ok := rows["bird-"+key+"-"+stance]; ok {
				t.Errorf("registered old alias bird-%s-%s", key, stance)
			}
		}
	}
	if _, err := KindNamed("bird-grey-heron-standing"); err == nil {
		t.Fatal("old bird kind still resolves")
	}
}

// TestEveryBirdIsMadeInEveryStance
//
//	tests: ReadBirdProfiles, BirdProfiles.NewBird, maker.made
//	behaviour: every bird species in every stance is made with some parts and an extent
//	ft:id=manufacture.bird_api.every_bird_is_made_in_every_stance
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryBirdIsMadeInEveryStance(t *testing.T) {
	t.Parallel()
	book, err := ReadBirdProfiles("birds.yaml", birdRaw)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range birdRead.Species() {
		for _, stance := range birdStances {
			row, err := book.NewBird(key, stance)
			if err != nil {
				t.Fatal(err)
			}
			made, err := row.how.made(sow(7))
			if err != nil {
				t.Fatalf("%s %s: %v", key, stance, err)
			}
			if len(made.native) == 0 || made.extent == nil {
				t.Errorf("%s %s: nothing made", key, stance)
			}
		}
	}
}

// TestAnUnsownBirdIsRefused
//
//	tests: birdKind.made
//	behaviour: a heron cannot be made from a seed never sown
//	ft:id=manufacture.bird_api.an_unsown_bird_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAnUnsownBirdIsRefused(t *testing.T) {
	if _, err := (birdKind{species: "grey-heron"}).made(seed{}); err == nil {
		t.Error("a bird was made from a seed never sown")
	}
}
