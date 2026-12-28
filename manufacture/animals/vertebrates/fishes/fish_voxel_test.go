// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package fishes

import (
	"math"
	"slices"
	"testing"
	"time"
)

// TestFishVoxelSkinKeepsThePhenotypeAndSharedRestPose
//
//	tests: Recipe.voxelBodies, fishBody.posed, fishPart.meshed, Recipe.BuildAt
//	behaviour: voxel fish keep outline and paint by seed, bend closed, and schools share their meshes
//	ft:id=manufacture.fish_voxel.fish_voxel_skin_keeps_the_phenotype_and_shared_rest_pose
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestFishVoxelSkinKeepsThePhenotypeAndSharedRestPose(t *testing.T) {
	book, err := ReadFishProfiles("fish.yaml", Embedded())
	if err != nil {
		t.Fatal(err)
	}
	for _, species := range []struct {
		name   string
		seed   uint64
		school int
	}{
		{"mediterranean-chromis", 410, 21},
		{"pacific-sardine", 530, 18},
		{"california-yellowtail", 213, 0},
	} {
		t.Run(species.name, func(t *testing.T) {
			row, err := book.NewFish(species.name, FishOptions{School: species.school, VoxelSculpt: true})
			if err != nil {
				t.Fatal(err)
			}
			seed := sow(species.seed)
			count := 1
			if species.school > 0 {
				count = planFish(species.name, seed).whole("school-variants")
			}
			initial, err := row.voxelBodies(seed, count)
			if err != nil {
				t.Fatal(err)
			}
			replay, err := row.voxelBodies(seed, count)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(initial, replay) {
				t.Fatal("identical seed rebuilt its contoured bodies")
			}
			for _, body := range initial {
				posed, err := body.posed(body.strokeAt(body.plan.figure("amplitude"), 0), species.school == 0)
				if err != nil {
					t.Fatal(err)
				}
				next, err := body.posed(body.strokeAt(body.plan.figure("amplitude"), 127*time.Millisecond), species.school == 0)
				if err != nil {
					t.Fatal(err)
				}
				skin := body.voxelSkin
				if !slices.Equal(posed[0].rest, next[0].rest) || slices.Equal(posed[0].points, next[0].points) {
					t.Fatal("the tail stroke changed the saved skin or failed to deform it")
				}
				mesh, err := posed[0].meshed(true)
				if err != nil || !mesh.Closed() {
					t.Fatalf("posed skin is not closed: %v", err)
				}
				var advance, trail, depth float64
				advance, trail = skin.points[0].X, skin.points[0].X
				for _, point := range skin.points {
					advance, trail = max(advance, point.X), min(trail, point.X)
					depth = max(depth, 2*math.Abs(point.Y))
				}
				if (advance-trail)/body.outline.length < .92*body.outline.tailAt ||
					depth/body.outline.depth < .95 || depth/body.outline.depth > 1.06 {
					t.Fatalf("contour lost the silhouette: length %.4f, depth %.4f", advance-trail, depth)
				}
				if body.looks()["body"].Texture == nil || len(posed) < 4 || len(posed[0].faces) > 24000 {
					t.Fatal("paint, articulated fins, or the voxel face budget failed")
				}
			}
			rest := initial[0].outline.surface(.41, .31)
			painted := initial[0].voxelSkin.paint.At(rest)
			if painted != replay[0].voxelSkin.paint.At(rest) {
				t.Fatal("rest-space paint is not repeatable")
			}
			different, err := row.voxelBodies(sow(species.seed+7), count)
			if err != nil {
				t.Fatal(err)
			}
			if painted == different[0].voxelSkin.paint.At(rest) {
				t.Fatal("individual paint did not vary with its seed")
			}
			if species.school > 0 {
				made, err := row.BuildAt(sow(species.seed+7), 210*time.Millisecond)
				if err != nil {
					t.Fatal(err)
				}
				group := made.Groups[0].Mesh
				for _, member := range group.Members() {
					if member.Mesh != group.Member(0).Mesh {
						t.Fatal("school member did not share the variant mesh")
					}
				}
			}
		})
	}
}
