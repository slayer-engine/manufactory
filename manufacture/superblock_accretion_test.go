// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// TestASuperblocksAccretionIsAskedOrDrawnFromItsSeed
//
//	tests: SuperblockAccretion
//	behaviour: accretion is the value asked, or when drawn lies in 0 to 1 and repeats for a seed
//	ft:id=manufacture.superblock_accretion.a_superblocks_accretion_is_asked_or_drawn_from_its_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestASuperblocksAccretionIsAskedOrDrawnFromItsSeed(t *testing.T) {
	got, err := SuperblockAccretion(SuperblockAsk{Accretion: 0.5}, 9)
	if err != nil || got != 0.5 {
		t.Errorf("accretion half came out %v, %v", got, err)
	}
	drawn, err := SuperblockAccretion(SuperblockAsk{Drawn: true}, 9)
	again, _ := SuperblockAccretion(SuperblockAsk{Drawn: true}, 9)
	if err != nil || drawn < 0 || drawn > 1 || drawn != again {
		t.Errorf("a drawn accretion came out %v then %v, %v", drawn, again,
			err)
	}
}

// TestASuperblocksAccretionOutsideNoughtToOneIsRefused
//
//	tests: SuperblockAccretion
//	behaviour: asking a block for accretion of -1, 2 or NaN returns an error
//	ft:id=manufacture.superblock_accretion.a_superblocks_accretion_outside_nought_to_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestASuperblocksAccretionOutsideNoughtToOneIsRefused(t *testing.T) {
	for _, value := range []float64{-1, 2, math.NaN()} {
		if _, err := SuperblockAccretion(SuperblockAsk{Accretion: value},
			1); err == nil {
			t.Errorf("accretion %v was taken", value)
		}
	}
}
