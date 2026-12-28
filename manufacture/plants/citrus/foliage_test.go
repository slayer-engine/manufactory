// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package citrus

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/mesh"
)

// leafy is the upper skin of all of a tree's leaves where they hang: as they are
// put there, or cut one by one, each to its own shape.
func leafy(made *tree, shared bool) skin {
	var all skin
	if !shared {
		for i, one := range made.leaves {
			var under skin
			one.blade(made.row.Leaf, i).lay(&all, &under)
		}
		return all
	}
	cut, hung := made.forms()
	for _, one := range hung {
		upper, _ := cut[one.form].laid(made.row.Leaf, one.form)
		first := len(all.corners)
		for i, at := range upper.corners {
			all.put(one.at.Out(at), upper.flat[i])
		}
		for _, face := range upper.faces {
			all.sew(first+face[0], first+face[1], first+face[2])
		}
	}
	return all
}

// TestAFewFormsMakeAllTheLeaves
//
//	tests: tree.forms, tree.foliage, leaf.hangs
//	behaviour: every leaf hangs where it grew, as long as it grew, with its face
//	the same way, and no corner of it is more than a fifth of its length from
//	where its own shape would have it; and the tree has a tenth as many skins as
//	leaves, or fewer
//	ft:id=manufacture.plants.citrus.foliage.a_few_forms
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFewFormsMakeAllTheLeaves(t *testing.T) {
	made := grown(t, lemon(t), 2)
	own, shared := leafy(made, false), leafy(made, true)
	if len(own.corners) != len(shared.corners) {
		t.Fatalf("%d corners and %d", len(own.corners), len(shared.corners))
	}
	each := len(own.corners) / len(made.leaves)
	worst, mean := 0.0, 0.0
	for i, at := range own.corners {
		off := at.Sub(shared.corners[i]).Len() / made.leaves[i/each].long
		worst, mean = max(worst, off), mean+off/float64(len(own.corners))
	}
	things, err := made.foliage()
	if err != nil {
		t.Fatal(err)
	}
	skins := map[*mesh.Mesh]bool{}
	for _, one := range things {
		skins[one.Shape.(*mesh.Mesh)] = true
	}
	t.Logf("%d leaves of %d skins; a corner is %.3f of a leaf off, and %.3f "+
		"at the most", len(made.leaves), len(skins), mean, worst)
	if len(things) != 2*len(made.leaves) || len(skins)*5 > len(made.leaves) {
		t.Errorf("%d things of %d skins for %d leaves", len(things),
			len(skins), len(made.leaves))
	}
	if worst > .2 || mean > .03 {
		t.Errorf("a corner is %.3f of a leaf off, and %.3f at the most",
			mean, worst)
	}
}

// TestOneFormForAllIsSeen
//
//	tests: leaf.unlike
//	behaviour: a limp new leaf is further from a flat old one than from itself
//	or from its like
//	anti-test of: TestAFewFormsMakeAllTheLeaves
//	ft:id=manufacture.plants.citrus.foliage.unlike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestOneFormForAllIsSeen(t *testing.T) {
	flat, limp := flatLeaf(), flatLeaf()
	limp.recurve, limp.fold = 40*math.Pi/180, 30*math.Pi/180
	like := limp
	like.long, like.wide = 2*limp.long, 2*limp.wide
	if limp.unlike(like) > 1e-9 || limp.unlike(flat) < .05 {
		t.Errorf("a limp leaf is %.3f from its like and %.3f from a flat one",
			limp.unlike(like), limp.unlike(flat))
	}
}
