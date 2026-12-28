// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// pulledFaces are faces at their furthest, those the cuts are chosen on and others.
func pulledFaces() map[string]visage.Expression {
	faces := map[string]visage.Expression{"rest": {}}
	for _, name := range []string{"lids-up", "eyes-shut", "lids-tight", "brow-inner-up", "brow-down",
		"smile", "jaw-open", "funnel", "pucker", "stretch", "lip-up", "lower-lip-down", "corners-down",
		"lip-bite", "cheeks-in", "nose-wrinkle"} {
		faces[name] = visage.Expression{Actions: map[string]float64{name: 1}}
	}
	return faces
}

// oily is an adult who wears a visage, in weather, with oil on it.
func oily(t *testing.T) *Human {
	t.Helper()
	human, err := NewHuman(AdultMaleHuman().WithLivingEyes(LivingEyes{Wet: 1}).
		WithVisage(visage.Person{}).WithWeathering(Weathering{Seed: 5, Oil: 1, Age: .8}))
	if err != nil {
		t.Fatal(err)
	}
	return human
}

// TestASkinHasTheSameFacesInEveryPose
//
//	tests: HumanPose.fine, HumanPose.livingSurface, fineSkin.oilFilm
//	behaviour: whatever a face does, and however the head is turned, its skin
//	  and the oil on it are made, with the same faces between the same places
//	ft:id=manufacture.primates.living.a_skin_has_the_same_faces_in_every_pose
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestASkinHasTheSameFacesInEveryPose(t *testing.T) {
	human := oily(t)
	nod := skeleton.Pose{}.With("head", skeleton.NewTurn(maths.XAxis, -20*maths.Degree)).
		With("neck", skeleton.NewTurn(maths.YAxis, 15*maths.Degree))
	var first [2]*mesh.Mesh
	for name, face := range pulledFaces() {
		turned, err := WithFace(nod, face)
		if err != nil {
			t.Fatal(err)
		}
		posed, err := human.Pose(turned)
		if err != nil {
			t.Fatal(err)
		}
		began := time.Now()
		made, err := posed.livingSurface(nil)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		t.Logf("%s in %v", name, time.Since(began).Round(time.Millisecond))
		for i, one := range made {
			skin := one.Shape.(*mesh.Mesh)
			if first[i] == nil {
				first[i] = skin
				t.Logf("%s has %d faces", one.Material.Name, skin.FaceCount())
			}
			if len(skin.Points()) != len(first[i].Points()) || skin.FaceCount() != first[i].FaceCount() {
				t.Errorf("%s: %s has %d faces, for %d", name, one.Material.Name,
					skin.FaceCount(), first[i].FaceCount())
			}
		}
	}
}

// TestALidOrALipAtItsFurthestIsCutFineEnough
//
//	tests: skinCuts.choose
//	behaviour: with one action of the face at its furthest, no more than two
//	  edges of a thousand on the face are a quarter longer than is wanted
//	ft:id=manufacture.primates.living.a_lid_or_a_lip_is_cut_fine_enough
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALidOrALipAtItsFurthestIsCutFineEnough(t *testing.T) {
	const slack, most = 1.25, .002
	human := oily(t)
	for name, face := range pulledFaces() {
		turned, err := WithFace(skeleton.Pose{}, face)
		if err != nil {
			t.Fatal(err)
		}
		posed, err := human.Pose(turned)
		if err != nil {
			t.Fatal(err)
		}
		skin, err := posed.fine()
		if err != nil {
			t.Fatal(err)
		}
		edges, long := 0, 0
		var worst float64
		var where maths.Vec
		for _, one := range skin.faces {
			for corner := range one {
				a, b := one[corner], one[(corner+1)%3]
				chart := mixPoint(skin.chart[a], skin.chart[b], .5)
				wanted := edgeWanted(chart)
				if wanted > faceEdge {
					continue
				}
				edges++
				over := skin.points[a].Sub(skin.points[b]).Len() /
					(wanted * human.spec.weather.coarser(wanted))
				if over > slack {
					long++
				}
				if over > worst {
					worst, where = over, chart
				}
			}
		}
		share := float64(long) / float64(edges)
		t.Logf("%-16s %d edges, %.4f%% of them long, the worst %.2f times at %.4f %.4f %.4f",
			name, edges, 100*share, worst, where.X, where.Y, where.Z)
		if share > most {
			t.Errorf("%s leaves %.2f%% of the face's edges long", name, 100*share)
		}
	}
}

// TestASkinAtRestIsWhereItsPoseIs
//
//	tests: HumanPose.uncut, fineSkin.add
//	behaviour: cutting adds corners and preserves every original point in order, bit for bit
//	ft:id=manufacture.primates.living.a_skin_keeps_its_own_points
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestASkinAtRestIsWhereItsPoseIs(t *testing.T) {
	posed, err := oily(t).Pose(skeleton.Pose{})
	if err != nil {
		t.Fatal(err)
	}
	skin, err := posed.fine()
	if err != nil {
		t.Fatal(err)
	}
	if len(skin.points) <= len(posed.points) {
		t.Fatalf("%d corners for %d", len(skin.points), len(posed.points))
	}
	for i, point := range posed.points {
		if skin.points[i] != point {
			t.Fatalf("corner %d moved from %v to %v", i, point, skin.points[i])
		}
	}
}
