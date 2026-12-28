// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"
)

// TestWhaleControlsFollowConstructor
//
//	tests: WhaleControls, ReadWhaleProfiles, WhaleProfiles.NewWhale
//	behaviour: every listed whale pose and representation builds, and posed bones are refused
//	ft:id=manufacture.whale_controls.whale_controls_follow_constructor
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestWhaleControlsFollowConstructor(t *testing.T) {
	controls := WhaleControls()
	book, err := ReadWhaleProfiles("whale", whaleProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	for _, pose := range controls.Poses {
		if _, err := book.NewWhale("orca", pose, ""); err != nil {
			t.Fatal(pose, err)
		}
	}
	for _, representation := range controls.Representations {
		if _, err := book.NewWhale("orca", "", representation); err != nil {
			t.Fatal(representation, err)
		}
	}
	if controls.DefaultPose != "swim" || controls.DefaultRepresentation != "skin" ||
		!controls.BonesRequireOmittedPose {
		t.Fatal(controls)
	}
	if _, err := book.NewWhale("orca", "swim", "bones"); err == nil {
		t.Fatal("accepted incompatible pose and representation")
	}
	if !slices.Contains(controls.Representations, "bones") {
		t.Fatal(controls)
	}
}

// TestWhaleControlsAreIndependent
//
//	tests: WhaleControls
//	behaviour: changing the returned whale controls does not change later ones
//	ft:id=manufacture.whale_controls.whale_controls_are_independent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestWhaleControlsAreIndependent(t *testing.T) {
	first := WhaleControls()
	first.Poses[0] = "impossible"
	if slices.Contains(WhaleControls().Poses, "impossible") {
		t.Fatal("shared metadata")
	}
}
