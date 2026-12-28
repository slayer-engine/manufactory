// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"gopkg.in/yaml.v3"
)

// fishHistoricalRows maps old labels to constructors only inside tests.
func fishHistoricalRows(t *testing.T) map[string]maker {
	t.Helper()
	book, err := ReadFishProfiles("fish.yaml", fishRaw)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Species map[string]struct{ Schools []int }
	}
	if err := yaml.Unmarshal(fishRaw, &document); err != nil {
		t.Fatal(err)
	}
	rows := map[string]maker{}
	for name, species := range document.Species {
		for _, each := range []struct {
			suffix  string
			options FishOptions
		}{{"", FishOptions{}}, {"-glide", FishOptions{Glide: true}}, {"-bones", FishOptions{Bones: true}}} {
			row, err := book.NewFish(name, each.options)
			if err != nil {
				t.Fatal(err)
			}
			rows[name+each.suffix] = row.how
		}
		for _, count := range species.Schools {
			row, err := book.NewFish(name, FishOptions{School: count})
			if err != nil {
				t.Fatal(err)
			}
			rows[fmt.Sprintf("%s-school-%d", name, count)] = row.how
		}
	}
	return rows
}

// TestFishKindsAreMade holds every fish kind to being made from a seed,
// as surfaces in looks.
//
//	tests: maker.made
//	behaviour: every historical fish makes geometry at seed 7, with a material on each native surface
//	ft:id=manufacture.fish.fish_kinds_are_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishKindsAreMade(t *testing.T) {
	for name, row := range fishHistoricalRows(t) {
		made, err := row.made(sow(7))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(made.native) == 0 && len(made.groups) == 0 {
			t.Fatalf("%s made nothing", name)
		}
		for _, one := range made.native {
			if one.Material == nil {
				t.Fatalf("%s has a surface in no look", name)
			}
		}
	}
}

// TestFishSpeciesAreNotRegistryAliases
//
//	tests: table, KindNamed
//	behaviour: no old fish name is in the catalogue table, and the sardine school name no longer resolves
//	ft:id=manufacture.fish.fish_species_are_not_registry_aliases
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestFishSpeciesAreNotRegistryAliases(t *testing.T) {
	rows := table()
	for name := range fishHistoricalRows(t) {
		if _, ok := rows[name]; ok {
			t.Errorf("registered old fish alias %s", name)
		}
	}
	if _, err := KindNamed("pacific-sardine-school-500"); err == nil {
		t.Fatal("old fish kind still resolves")
	}
}

func fishStored(t *testing.T, count int) (int, int) {
	t.Helper()
	book, err := ReadFishProfiles("fish.yaml", fishRaw)
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.NewFish("pacific-sardine", FishOptions{School: count})
	if err != nil {
		t.Fatal(err)
	}
	made, err := Make(row, Sow(9))
	if err != nil {
		t.Fatal(err)
	}
	meshes := map[shape.Shape]bool{}
	for _, group := range made.groups {
		for _, member := range group.Members() {
			meshes[member.Mesh] = true
		}
	}
	return made.faces(), len(meshes)
}

// TestFishSchoolDoesNotGrowItsMeshes holds a school of ten times the fish
// to the same stored faces and the same shared meshes.
//
//	tests: FishProfiles.NewFish, Make
//	behaviour: 5000 fish store the same faces in the same count of meshes as 500
//	ft:id=manufacture.fish.fish_school_does_not_grow_its_meshes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishSchoolDoesNotGrowItsMeshes(t *testing.T) {
	few, fewMeshes := fishStored(t, 500)
	many, manyMeshes := fishStored(t, 5000)
	if few != many || fewMeshes != manyMeshes {
		t.Fatalf("500 fish store %d faces in %d meshes, 5000 store %d in "+
			"%d", few, fewMeshes, many, manyMeshes)
	}
}

// TestFishRefusesAnUnsownSeed
//
//	tests: fishRow.made
//	behaviour: an empty fish row with an unsown seed is an error
//	ft:id=manufacture.fish.fish_refuses_an_unsown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishRefusesAnUnsownSeed(t *testing.T) {
	if _, err := (fishRow{}).made(seed{}); err == nil {
		t.Fatal("a fish grew from an unsown seed")
	}
}

// TestFishSchoolStrokeKeepsPlacementsAndMovesTheFish
//
//	tests: FishProfiles.NewPacificSardine, Make, MakeAtTime
//	behaviour: 127 ms on, each fish stays at its place in the school while its mesh changes pose
//	ft:id=manufacture.fish.fish_school_stroke_keeps_placements_and_moves_the_fish
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestFishSchoolStrokeKeepsPlacementsAndMovesTheFish(t *testing.T) {
	book, err := ReadFishProfiles("fish.yaml", fishRaw)
	if err != nil {
		t.Fatal(err)
	}
	kind, err := book.NewPacificSardine(FishOptions{School: 16})
	if err != nil {
		t.Fatal(err)
	}
	from := Sow(530)
	start, err := Make(kind, from)
	if err != nil {
		t.Fatal(err)
	}
	sample := func(clock time.Duration) good {
		made, err := MakeAtTime(kind, from, "quick", clock)
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	zero, later := sample(0), sample(127*time.Millisecond)
	for slot, group := range start.groups {
		base := group.Members()
		replay, moved := zero.groups[slot].Members(), later.groups[slot].Members()
		if len(base) != len(moved) || len(base) != len(replay) {
			t.Fatal("the stroke changed the number of fish sharing a mesh")
		}
		for index, member := range base {
			if member.Space != moved[index].Space || member.Space != replay[index].Space {
				t.Fatal("the skeletal stroke moved the school placements")
			}
		}
		if !slices.Equal(base[0].Mesh.(*mesh.Mesh).Points(), replay[0].Mesh.(*mesh.Mesh).Points()) {
			t.Fatal("time zero changed the existing fish geometry")
		}
	}
	body := start.groups[0].Members()[0].Mesh.(*mesh.Mesh)
	swim := later.groups[0].Members()[0].Mesh.(*mesh.Mesh)
	if slices.Equal(body.Points(), swim.Points()) {
		t.Fatal("the fish did not change pose")
	}
}

// TestFishSchoolMotionMovesSharedInstancesDeterministically
//
//	tests: FishProfiles.NewPacificSardine, MakeAtTime
//	behaviour: formation motion moves fish the same way each time, keeping faces and tail stroke
//	ft:id=manufacture.fish.fish_school_motion_moves_shared_instances_deterministically
//	ft:role=correctness
//	ft:inputs=seeded-rng;fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestFishSchoolMotionMovesSharedInstancesDeterministically(t *testing.T) {
	book, err := ReadFishProfiles("fish.yaml", fishRaw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := book.NewPacificSardine(FishOptions{SchoolMotion: true}); err == nil {
		t.Fatal("accepted formation motion for a solo fish")
	}
	sample := func(motion bool, at time.Duration) good {
		t.Helper()
		row, err := book.NewPacificSardine(FishOptions{School: 21, SchoolMotion: motion})
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeAtTime(row, Sow(530), "quick", at)
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	const at = 1270 * time.Millisecond
	start := sample(false, 0)
	zero := sample(true, 0)
	fixed := sample(false, at)
	later := sample(true, at)
	replay := sample(true, at)
	if later.faces() != fixed.faces() || len(later.groups) != len(fixed.groups) {
		t.Fatal("formation motion changed the shared geometry budget")
	}
	for slot, group := range start.groups {
		base, moving := group.Members(), later.groups[slot].Members()
		if len(base) != len(moving) {
			t.Fatal("formation motion changed the number of instances")
		}
		for index, instance := range moving {
			if instance.Mesh != moving[0].Mesh || instance.Space == base[index].Space ||
				instance.Space != replay.groups[slot].Member(index).Space ||
				zero.groups[slot].Member(index).Space != base[index].Space {
				t.Fatalf("member %d of mesh %d failed reuse, animation, replay, or neutral placement", index, slot)
			}
		}
	}
	fixedBody := fixed.groups[0].Member(0).Mesh.(*mesh.Mesh)
	movingBody := later.groups[0].Member(0).Mesh.(*mesh.Mesh)
	if !slices.Equal(fixedBody.Points(), movingBody.Points()) {
		t.Fatal("formation motion changed the fish's own tail stroke")
	}
}
