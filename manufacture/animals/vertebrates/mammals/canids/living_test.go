// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package canids

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// alive is the black dog, light enough to test, ready to be moved.
func alive(t *testing.T) *Living {
	t.Helper()
	picked, err := dogs(t).New("miniature-pinscher-black", Standing)
	if err != nil {
		t.Fatal(err)
	}
	made, err := picked.Far().Living(evenly(.5))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// taken is the dog in a pose of its book, set down where the world begins.
func taken(t *testing.T, dog *Living, pose string) []thing.Thing {
	t.Helper()
	turns := dog.dog.Breed.Poses[pose]
	down, err := dog.Down(turns)
	if err != nil {
		t.Fatal(err)
	}
	made, _, err := dog.In(turns, down, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// part is the first part of a name.
func part(t *testing.T, made []thing.Thing, name string) *mesh.Mesh {
	t.Helper()
	for _, one := range made {
		if one.Material.Name == name {
			return one.Shape.(*mesh.Mesh)
		}
	}
	t.Fatalf("no %s", name)
	return nil
}

// TestADogKeepsItsHairsAsItMoves
//
//	tests: Specimen.Living, Living.In, body.eyes
//	behaviour: a living dog keeps its faces, rest places and stiff parts from one pose to another
//	ft:id=canids.living.keeps_its_hairs
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADogKeepsItsHairsAsItMoves(t *testing.T) {
	dog := alive(t)
	first, next := taken(t, dog, Standing), taken(t, dog, "stepping")
	if len(first) != len(next) {
		t.Fatalf("%d parts standing and %d stepping", len(first), len(next))
	}
	for i := range first {
		was, is := first[i].Shape.(*mesh.Mesh), next[i].Shape.(*mesh.Mesh)
		if name := first[i].Material.Name; name != "skin" && name != "fur" || i > 1 {
			if was != is {
				t.Errorf("the %s was made again", name)
			}
			continue
		}
		if !slices.Equal(was.Faces(), is.Faces()) {
			t.Errorf("the %s has other faces", first[i].Material.Name)
		}
		before, after := was.Points(), is.Points()
		if slices.Equal(before, after) {
			t.Errorf("the %s did not move", first[i].Material.Name)
		}
		// what a corner is painted as is where it rests: look at one in many
		for at := 0; at < len(before); at += len(before)/50 + 1 {
			one, _ := was.NearestRestPoint(before[at])
			other, _ := is.NearestRestPoint(after[at])
			if !one.Near(other, 1e-6) {
				t.Errorf("a corner of the %s rests at %v and at %v",
					first[i].Material.Name, one, other)
			}
		}
	}
}

// TestAMovedDogIsTheDogOfThatPose: the hide moved to a pose is where the skin
// cut from that pose is. Where two parts press together, as a shin on a thigh,
// the cut skin goes round both and the hide goes in between, unseen: so the hide
// may be inside the flesh, but not off it, and must lie wherever the cut skin is.
//
//	tests: Living.In, Specimen.Build
//	behaviour: a dog's hide moved to a pose stays on the flesh of that pose and covers nearly all of its skin
//	ft:id=canids.living.is_the_dog_of_the_pose
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAMovedDogIsTheDogOfThatPose(t *testing.T) {
	dog := alive(t)
	// not sitting: there .066 of the cut skin is over a cell from the hide, and
	// .012 over three, where shin, thigh and flank press together (2026-12-23)
	for _, pose := range []string{Standing, "watching", "stepping"} {
		flesh, err := bodyOf(dog.dog, pose)
		if err != nil {
			t.Fatal(err)
		}
		const near = .007 // two millimetres of a dog of .29 m
		moved := part(t, taken(t, dog, pose), "skin")
		off, worst := 0, 0.
		for _, p := range moved.Points() {
			if away := flesh.Field(p); away > near {
				off++
				worst = math.Max(worst, away)
			}
		}
		if off > len(moved.Points())/100 {
			t.Errorf("%s: %d of %d corners are off the flesh, the worst by %.4f",
				pose, off, len(moved.Points()), worst)
		}
		cut, err := flesh.Skin(2 * skinCell)
		if err != nil {
			t.Fatal(err)
		}
		if bare := bareOf(t, cut.Points, moved, 2*skinCell); bare > .02 {
			t.Errorf("%s: %.3f of the flesh has no hide on it", pose, bare)
		}
	}
}

// bareOf is the share of some places, one in many of them looked at, that are
// further from a mesh than reach.
func bareOf(t *testing.T, places []maths.Vec, on *mesh.Mesh, reach float64) float64 {
	t.Helper()
	const many = 17
	bare, looked := 0, 0
	for i := 0; i < len(places); i += many {
		meet, found := on.SurfaceNear(places[i])
		if !found {
			t.Fatal("the mesh has no surface")
		}
		looked++
		if meet.Point.Sub(places[i]).Len() > reach {
			bare++
		}
	}
	return float64(bare) / float64(looked)
}

// TestADogOfAnotherSkeletonIsRefused is the anti-test: a joint it has not got
// cannot be turned.
//
//	tests: Living.In, Living.Down
//	behaviour: a turn of a joint the breed does not have is an error and no dog
//	anti-test of: TestADogKeepsItsHairsAsItMoves
//	ft:id=canids.living.no_such_joint
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADogOfAnotherSkeletonIsRefused(t *testing.T) {
	dog := alive(t)
	wing := []muscle.Turn{{Joint: "wing", Swing: 20}}
	if _, err := dog.Down(wing); err == nil {
		t.Error("a dog with a wing was set down")
	}
	if made, _, err := dog.In(wing, 0, maths.Local()); err == nil || made != nil {
		t.Error("a dog flew")
	}
}
