// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestTheBriarPipeIsAKindASetCanName
//
//	tests: briarPipe.made, briarPipe.extent, kindNamed
//	behaviour: briar-pipe is found by name and stays inside its said extent
//	ft:id=manufacture.briar_pipe.is_a_kind_a_set_can_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheBriarPipeIsAKindASetCanName(test *testing.T) {
	test.Parallel()
	row, err := KindNamed("briar-pipe")
	if err != nil {
		test.Fatal(err)
	}
	box, err := extentOf(row, sow(1))
	if err != nil {
		test.Fatal(err)
	}
	made, err := makeOf(row, sow(1))
	if err != nil {
		test.Fatal(err)
	}
	got := made.Bounds()
	if got.Min.Z < box.Min.Z || got.Max.Z > box.Max.Z || got.Min.Y < box.Min.Y ||
		got.Max.Y > box.Max.Y || got.Max.X > box.Max.X || got.Min.X < box.Min.X {
		test.Fatalf("made %+v leaves extent %+v", got, box)
	}
	if things, err := made.Things(maths.Local()); err != nil || len(things) < 8 {
		test.Fatalf("%d things, %v", len(things), err)
	}
}

// TestTheBriarPipeRefusesAnUnsownSeed
//
//	tests: briarPipe.extent, kindNamed
//	behaviour: an unsown seed gives no extent, and no near name finds the kind
//	anti-test of: TestTheBriarPipeIsAKindASetCanName
//	ft:id=manufacture.briar_pipe.refuses_an_unsown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheBriarPipeRefusesAnUnsownSeed(test *testing.T) {
	if _, err := (briarPipe{}).extent(seed{}); !errors.Is(err, errGood) {
		test.Errorf("an unsown seed gave %v", err)
	}
	if _, err := KindNamed("briar pipe"); !errors.Is(err, errKind) {
		test.Errorf("a wrong name gave %v", err)
	}
}
