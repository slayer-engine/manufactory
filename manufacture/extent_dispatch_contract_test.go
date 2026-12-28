// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies"
)

var errDispatchExtent = errors.New("specialized extent refusal")
var errDispatchSight = errors.New("specialized sight refusal")

type dispatchSpecialist struct{ madeCalls, extentCalls, sightCalls *int }

func (row dispatchSpecialist) made(seed) (good, error) { (*row.madeCalls)++; return good{}, nil }
func (row dispatchSpecialist) extent(seed) (maths.Box, error) {
	(*row.extentCalls)++
	return maths.Box{}, errDispatchExtent
}
func (row dispatchSpecialist) seen(seed, maths.Subspace, strategies.Eye) (strategies.Seen, error) {
	(*row.sightCalls)++
	return strategies.Seen{}, errDispatchSight
}

type dispatchBoundOnly struct{ madeCalls, extentCalls *int }

func (row dispatchBoundOnly) made(seed) (good, error) { (*row.madeCalls)++; return good{}, nil }
func (row dispatchBoundOnly) extent(seed) (maths.Box, error) {
	(*row.extentCalls)++
	return maths.Box{}, errDispatchExtent
}

// TestExtentDispatchPreservesSpecializedMethodsAndErrorOrder
//
//	tests: extentOf, seenOf
//	behaviour: missing maker and unsown seed are refused first, then a kind's own errors come through
//	ft:id=manufacture.extent_dispatch_contract.extent_dispatch_preserves_specialized_methods_and_error_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestExtentDispatchPreservesSpecializedMethodsAndErrorOrder(t *testing.T) {
	made, extent, sight := 0, 0, 0
	row := kind{name: "specialized", how: dispatchSpecialist{&made, &extent, &sight}}
	if _, err := extentOf(row, seed{}); !errors.Is(err, errGood) {
		t.Fatalf("unsown extent: %v", err)
	}
	if _, err := seenOf(row, seed{}, maths.Local(), strategies.Eye{}); !errors.Is(err, errGood) {
		t.Fatalf("unsown sight: %v", err)
	}
	if _, err := extentOf(kind{}, seed{}); !errors.Is(err, errKind) {
		t.Fatalf("missing maker precedence: %v", err)
	}
	if made != 0 || extent != 0 || sight != 0 {
		t.Fatal("unsown/missing recipe was invoked")
	}
	if _, err := extentOf(row, sow(1)); !errors.Is(err, errDispatchExtent) {
		t.Fatalf("lost specialized extent: %v", err)
	}
	// A specialized sight owns its own eye handling; dispatch must not add an
	// earlier check that would replace its distinct refusal.
	if _, err := seenOf(row, sow(1), maths.Local(), strategies.Eye{}); !errors.Is(err, errDispatchSight) {
		t.Fatalf("lost specialized sight: %v", err)
	}
	if made != 0 || extent != 1 || sight != 1 {
		t.Fatalf("calls made=%d extent=%d sight=%d", made, extent, sight)
	}
}

// TestDefaultSightChecksEyeBeforeSpecializedExtent
//
//	tests: seenOf
//	behaviour: a blind eye is refused before the extent is asked, then the extent's own error shows
//	ft:id=manufacture.extent_dispatch_contract.default_sight_checks_eye_before_specialized_extent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestDefaultSightChecksEyeBeforeSpecializedExtent(t *testing.T) {
	made, extent := 0, 0
	row := kind{name: "bound-only", how: dispatchBoundOnly{&made, &extent}}
	if _, err := seenOf(row, sow(1), maths.Local(), strategies.Eye{}); !errors.Is(err, strategies.ErrEye) {
		t.Fatalf("blind eye: %v", err)
	}
	if made != 0 || extent != 0 {
		t.Fatal("blind eye evaluated the recipe")
	}
	if _, err := seenOf(row, sow(1), maths.Local(), lookingDown()); !errors.Is(err, errDispatchExtent) {
		t.Fatalf("lost extent refusal: %v", err)
	}
	if made != 0 || extent != 1 {
		t.Fatalf("calls made=%d extent=%d", made, extent)
	}
}

// A pointer had the same value-receiver object methods before dispatch was
// centralized. It remains explicitly declared, with the same refusals.
//
//	tests: declaredGreedy, makerExtent
//	behaviour: a can and a pointer to it are both declared greedy and refuse an unsown seed alike
//	ft:id=manufacture.extent_dispatch_contract.declared_greedy_pointer_keeps_value_behavior
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestDeclaredGreedyPointerKeepsValueBehavior(t *testing.T) {
	value, pointer := can{}, &can{}
	if !declaredGreedy(value) || !declaredGreedy(pointer) {
		t.Fatal("value or pointer lost its declaration")
	}
	_, valueErr := makerExtent(value, seed{})
	_, pointerErr := makerExtent(pointer, seed{})
	if !errors.Is(valueErr, geometry.ErrCut) || !errors.Is(pointerErr, geometry.ErrCut) || valueErr.Error() != pointerErr.Error() {
		t.Fatalf("unsown value=%v pointer=%v", valueErr, pointerErr)
	}
}
