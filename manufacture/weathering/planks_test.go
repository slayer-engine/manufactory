// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package weathering_test

import (
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
)

// mahogany is a deck's varnished colour. Picked 2026-12-22.
var mahogany = maths.RGB(.105, .040, .018)

// paces walks a deck two metres wide and ten long, off the seams' grid.
func paces(deck weathering.Planks, wide float64, wanted func(maths.Light) bool) int {
	count := 0
	for i := range walked {
		at := maths.V(float64(i%97)*.0211, 0, float64(i)*.0025)
		if wanted(deck.Within(at, wide)) {
			count++
		}
	}
	return count
}

func tarred(c maths.Light) bool { return c.R < .035 && c.B > .6*c.R }
func pale(c maths.Light) bool   { return c.G > .075 }

// TestTarLiesBetweenTheBoards
//
//	tests: Planks.Within
//	behaviour: up close, some places on a deck are the tar between two boards
//	ft:id=manufacture.weathering.tar_lies_between_the_boards
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTarLiesBetweenTheBoards(t *testing.T) {
	if tar := paces(weathering.Planks{Base: mahogany, Seed: 5}, 0, tarred); tar < walked/100 || tar > walked/5 {
		t.Fatalf("%d of %d places are tar, want between a hundredth and a fifth", tar, walked)
	}
}

// TestTarFadesWhereAPixelIsWiderThanIt
//
//	tests: Planks.Within
//	behaviour: under a pixel ten centimetres wide no place is tar
//	anti-test of: TestTarLiesBetweenTheBoards
//	ft:id=manufacture.weathering.tar_fades_where_a_pixel_is_wider_than_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTarFadesWhereAPixelIsWiderThanIt(t *testing.T) {
	if tar := paces(weathering.Planks{Base: mahogany, Seed: 5}, .1, tarred); tar != 0 {
		t.Fatalf("%d of %d places are still tar", tar, walked)
	}
}

// TestFeetWearTheVarnishOff
//
//	tests: Planks.Within
//	behaviour: a worn deck shows pale timber on a twentieth of it or more
//	ft:id=manufacture.weathering.feet_wear_the_varnish_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestFeetWearTheVarnishOff(t *testing.T) {
	if bare := paces(weathering.Planks{Base: mahogany, Seed: 5, Wear: 1}, 0, pale); bare < walked/20 {
		t.Fatalf("%d of %d places are bare timber", bare, walked)
	}
}

// TestANewDeckKeepsItsVarnish
//
//	tests: Planks.Within
//	behaviour: the same deck with no wear shows no pale timber
//	anti-test of: TestFeetWearTheVarnishOff
//	ft:id=manufacture.weathering.a_new_deck_keeps_its_varnish
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestANewDeckKeepsItsVarnish(t *testing.T) {
	if bare := paces(weathering.Planks{Base: mahogany, Seed: 5}, 0, pale); bare != 0 {
		t.Fatalf("%d of %d places are bare timber", bare, walked)
	}
}

// TestAdjoiningDecksShareTheirBoards
//
//	tests: Planks.At
//	behaviour: two pieces of one deck, placed apart, paint one place alike
//	ft:id=manufacture.weathering.adjoining_decks_share_their_boards
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAdjoiningDecksShareTheirBoards(t *testing.T) {
	place := maths.V(1.3, 0, -4.7)
	one := weathering.Planks{Base: mahogany, Seed: 5, Wear: .6}
	other := one
	other.Space = maths.NewSubspace(maths.V(1, 0, -4), maths.Identity, 1)
	one.Space = maths.Local()
	if a, b := one.At(place), other.At(maths.V(.3, 0, -.7)); a.R-b.R > 1e-9 || b.R-a.R > 1e-9 {
		t.Fatalf("the two pieces paint %v and %v", a, b)
	}
}

// TestAnotherSeedIsAnotherDeck
//
//	tests: Planks.At
//	behaviour: the same place with another seed is another colour
//	anti-test of: TestAdjoiningDecksShareTheirBoards
//	ft:id=manufacture.weathering.another_seed_is_another_deck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnotherSeedIsAnotherDeck(t *testing.T) {
	place := maths.V(1.3, 0, -4.7)
	if a, b := (weathering.Planks{Base: mahogany, Seed: 5}).At(place), (weathering.Planks{Base: mahogany, Seed: 6}).At(place); a == b {
		t.Fatalf("both decks are %v", a)
	}
}
