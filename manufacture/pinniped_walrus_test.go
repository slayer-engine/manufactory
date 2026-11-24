package manufacture

import (
	"bytes"
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// Exercise the complete external construction, including the field mesh,
// skin, face and tusks, and then independently build the default profile.
func TestPinnipedWalrusExternalSpecimen(t *testing.T) {
	raw := bytes.Replace(pinnipedProfilesRaw, []byte("thoracic: 14"), []byte("thoracic: 15"), 1)
	raw = bytes.Replace(raw, []byte(`thoracic: {basis: read, source: "Pierce, Clack and Hutchinson 2011, Journal of Anatomy 219:502, PMC3196755", value: 14}`), []byte("thoracic: {basis: picked}"), 1)
	custom, err := ReadPinnipedProfiles("custom.yaml", raw)
	if err != nil {
		t.Fatal(err)
	}
	standard, err := ReadPinnipedProfiles("default.yaml", pinnipedProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	globalSkull := walrusFrame.condyle
	var eyes [2]maths.Vec
	for index, book := range []*PinnipedProfiles{custom, standard} {
		kind, err := book.NewWalrus()
		if err != nil {
			t.Fatal(err)
		}
		profile := kind.how.(walrusFresh5Kind).profile
		rig, err := newWalrusRig(*profile)
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeWithComplexity(kind, Sow(5), "quick")
		if err != nil {
			t.Fatal(err)
		}
		parts, err := made.Things(maths.Local())
		if err != nil {
			t.Fatal(err)
		}
		if len(parts) != walrusPartIndex(1, walrusHeadPartCount) {
			t.Fatalf("specimen %d has %d parts", index, len(parts))
		}
		hide, faces, closed := testWalrusMesh(t, parts[walrusHidePart])
		if !closed || len(hide) == 0 || len(faces) == 0 {
			t.Fatalf("specimen %d has no closed hide", index)
		}
		for sideIndex, side := range []float64{-1, 1} {
			for _, part := range []int{walrusEyePart, walrusNostrilPart} {
				at := parts[walrusPartIndex(sideIndex, part)].At(0).Origin
				nearest := math.Inf(1)
				for _, vertex := range hide {
					nearest = math.Min(nearest, vertex.Sub(at).Len())
				}
				if nearest > .05 {
					t.Fatalf("specimen %d side %d part %d is %.3f m from hide", index, sideIndex, part, nearest)
				}
			}
			tusk, _, closed := testWalrusMesh(t, parts[walrusPartIndex(sideIndex, walrusTuskPart)])
			if !closed || len(tusk) < 2 {
				t.Fatal("missing closed tusk")
			}
			canine := rig.body.forms["tusk "+walrusSideName(side)].(walrusCanine)
			if delta := tusk[len(tusk)-2].Sub(canine.at(0)).Len(); delta > 1e-9 {
				t.Fatalf("tusk root is %.6g m from its own skeleton", delta)
			}
		}
		eyes[index] = parts[walrusPartIndex(0, walrusEyePart)].At(0).Origin
	}
	if eyes[0].Sub(eyes[1]).Len() < .05 {
		t.Fatal("changed profile did not move the face")
	}
	if walrusFrame.condyle != globalSkull {
		t.Fatal("external specimen changed the default skull")
	}
}
