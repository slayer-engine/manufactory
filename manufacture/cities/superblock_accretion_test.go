// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import (
	"math"
	"testing"
)

// accretionSeeds is how many seeds the accretion's tests draw from.
const accretionSeeds = 6

// berthSeed is a seed that grown over keeps berths on, as the roofs of
// the picture's parcel have always done.
const berthSeed = 6

// TestAccretionOfAValueIsTheValue
//
//	tests: AccretionOf
//	behaviour: an accretion given as a value from 0 to 1 comes out as that value
//	ft:id=manufacture.superblock_accretion.accretion_of_a_value_is_the_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAccretionOfAValueIsTheValue(t *testing.T) {
	for _, value := range []float64{0, 0.25, halfGrown, 1} {
		got, err := AccretionOf(Accretion{Value: value}, 3)
		if err != nil || got != value {
			t.Errorf("accretion %v came out %v, %v", value, got, err)
		}
	}
}

// TestAccretionOfADrawnOneIsTheSeedsAndTheBlocks
//
//	tests: AccretionOf
//	behaviour: a drawn accretion is from 0 to 1, repeats by seed and is the one the grown block has
//	ft:id=manufacture.superblock_accretion.accretion_of_a_drawn_one_is_the_seeds_and_the_blocks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAccretionOfADrawnOneIsTheSeedsAndTheBlocks(t *testing.T) {
	for seed := range Seed(accretionSeeds) {
		first, err := AccretionOf(Accretion{Drawn: true}, seed)
		if err != nil {
			t.Fatal(err)
		}
		again, _ := AccretionOf(Accretion{Drawn: true}, seed)
		ask := kowloon()
		ask.Accretion = Accretion{Drawn: true}
		block := growSuperblock(t, ask, seed)
		if first < 0 || first > 1 || first != again ||
			first != block.Accretion {
			t.Errorf("seed %d: drawn %v then %v, and the block grown at %v",
				seed, first, again, block.Accretion)
		}
	}
}

// TestAccretionOfWhatIsOutsideNoughtToOneIsRefused
//
//	tests: AccretionOf
//	behaviour: an accretion of -0.1, 1.1, NaN or infinity is an error
//	ft:id=manufacture.superblock_accretion.accretion_of_what_is_outside_nought_to_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAccretionOfWhatIsOutsideNoughtToOneIsRefused(t *testing.T) {
	for _, value := range []float64{-0.1, 1.1, math.NaN(), math.Inf(1)} {
		if got, err := AccretionOf(Accretion{Value: value}, 1); err == nil {
			t.Errorf("accretion %v was taken as %v", value, got)
		}
	}
}

// TestAPlannedBlockKeepsNoBerthForAPartAndAGrownOverOneDoes
//
//	tests: NewSuperblock
//	behaviour: a block at accretion 0 keeps no berth, while the grown-over block tried keeps some
//	ft:id=manufacture.superblock_accretion.a_planned_block_keeps_no_berth_for_a_part_and_a_grown_over_one_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAPlannedBlockKeepsNoBerthForAPartAndAGrownOverOneDoes(t *testing.T) {
	for seed := range Seed(accretionSeeds) {
		ask := kowloon().at(0)
		ask.Berths = true
		if got := len(growSuperblock(t, ask, seed).Berths); got != 0 {
			t.Errorf("seed %d: a planned block keeps %d berths", seed, got)
		}
	}
	grown := kowloon()
	grown.Berths = true
	if len(growSuperblock(t, grown, berthSeed).Berths) == 0 {
		t.Error("a block grown over keeps no berth for a part")
	}
}
