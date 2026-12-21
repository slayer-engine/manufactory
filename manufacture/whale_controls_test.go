package manufacture

import (
	"slices"
	"testing"
)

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

func TestWhaleControlsAreIndependent(t *testing.T) {
	first := WhaleControls()
	first.Poses[0] = "impossible"
	if slices.Contains(WhaleControls().Poses, "impossible") {
		t.Fatal("shared metadata")
	}
}
