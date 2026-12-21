//go:build draw

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// one number in, a whole thing out: every kind, from forty seeds,
// makes a thing slayer's mesh takes, already in its own looks.
//
//	tests: kinds_draw
//	behaviour: every kind makes a sound thing from any seed
//	ft:id=manufacture.kinds_draw.every_kind_makes_a_sound_thing_from_any_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestEveryKindMakesASoundThingFromAnySeed(t *testing.T) {
	for _, name := range solids {
		for number := range uint64(40) {
			made := mustMake(t, name, number)
			things, err := made.things(maths.Subspace{})
			if err != nil {
				t.Fatalf("%s, seed %d: %v", name, number, err)
			}
			if len(things) == 0 || things[0].Material == nil {
				t.Fatalf("%s, seed %d: %d things", name, number,
					len(things))
			}
		}
	}
}
