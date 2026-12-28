// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package muscle

import "testing"

// numbered is the place among a body's bones of one by its whole name.
func numbered(t *testing.T, body *Body, name string) int {
	t.Helper()
	at, found := body.Stood.bones.Find(name)
	if !found {
		t.Fatalf("no bone %q", name)
	}
	return at
}

// TestJoinedBonesShareAWideBand: that a dog's skin then shows no hole is
// tested on a dog, canids.walker.no_holes.
//
//	tests: Body.shared, Body.above
//	behaviour: a leg and its trunk share a wider band of skin than strangers, whichever is asked first
//	ft:id=bioforms.muscle.joined_share_a_band
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestJoinedBonesShareAWideBand(t *testing.T) {
	body := laid(t)
	trunk, leg := numbered(t, body, "trunk"), numbered(t, body, "leg-right")
	band := body.shared(trunk, leg)
	if band <= holdNear || band != body.shared(leg, trunk) {
		t.Errorf("a leg and the trunk share %v, and the other way %v", band,
			body.shared(leg, trunk))
	}
}

// TestAPairOfLegsDoesNotShareSkin
//
//	tests: Body.shared, Body.above
//	behaviour: the two legs of a pair, though both hang from the trunk, share only the narrow band of strangers
//	anti-test of: TestJoinedBonesShareAWideBand
//	ft:id=bioforms.muscle.pairs_share_little
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPairOfLegsDoesNotShareSkin(t *testing.T) {
	body := laid(t)
	right, left := numbered(t, body, "leg-right"), numbered(t, body, "leg-left")
	if band := body.shared(right, left); band != holdNear {
		t.Errorf("two legs share %v", band)
	}
}
