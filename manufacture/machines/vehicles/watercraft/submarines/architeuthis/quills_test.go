package architeuthis

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/lightrig"
)

// TestTheLesserQuillLetsGoAndRunsOn
//
//	tests: vine
//	behaviour: it lies on the great quill while it winds, never in it, and
//	ends to one side, pointing the same way
//	ft:id=manufacture.porcupine_quills.lets_go_and_runs_on
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheLesserQuillLetsGoAndRunsOn(t *testing.T) {
	for kind := range quillKinds {
		for share := vineFrom; share < vineLong; share += .005 {
			at := vine(share, kind)
			away := math.Hypot(at.X, at.Y) - quillAt(share)
			if away < .7*vineAt(share) {
				t.Fatalf("kind %d is %.1f mm into the great quill at %.2f", kind, 1000*(vineAt(share)-away), share)
			}
			if share < vineLets && away > vineAt(share) {
				t.Fatalf("kind %d stands %.1f mm off while it winds at %.2f", kind, 1000*(away-vineAt(share)), share)
			}
		}
		end := vine(vineLong, kind)
		if aside := math.Hypot(end.X, end.Y); math.Abs(aside-vineAside) > 1e-9 {
			t.Errorf("kind %d ends %.3f m to the side, want %.3f", kind, aside, vineAside)
		}
		if way := end.Sub(vine(vineLong-.03, kind)).Unit(); way.Z < .9999 {
			t.Errorf("kind %d ends pointing %v", kind, way)
		}
	}
}

// TestALightWithinIsALightWithout
//
//	tests: quillLamp
//	behaviour: every lamp of a panel stands on its own pair, the white on the
//	great quill and the colours on the lesser
//	ft:id=manufacture.porcupine_quills.lamps_on_their_own_pair
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALightWithinIsALightWithout(t *testing.T) {
	for kind := range quillKinds {
		for channel := range lightrig.ContactChannels {
			at, _ := quillLamp(channel, kind)
			aside := math.Hypot(at.X, at.Y)
			if white := channel == lightrig.ContactChannels-1; white && aside > 1e-9 || !white && aside < .06 {
				t.Errorf("kind %d, lamp %d is %.3f m off the great quill's middle", kind, channel, aside)
			}
		}
	}
}
