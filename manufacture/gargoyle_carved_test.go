// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
)

// TestTheSpoutMarkerIsNamedAsTheWeatheringLooksForIt
//
//	tests: gargoyleCreature.marker
//	behaviour: the spout marker's material name is the one weathering looks for
//	ft:id=manufacture.gargoyle_carved.the_spout_marker_is_named_as_the_weathering_looks_for_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheSpoutMarkerIsNamedAsTheWeatheringLooksForIt(t *testing.T) {
	if spoutMaterial != weathering.SpoutMaterial {
		t.Errorf("the marker is %q, the weathering looks for %q",
			spoutMaterial, weathering.SpoutMaterial)
	}
}

// TestEveryGargoyleCarriesOneHiddenMarkerAtItsSpout
//
//	tests: Spouts
//	behaviour: each gargoyle kind has exactly one marker, hidden and placed at its spout
//	ft:id=manufacture.gargoyle_carved.every_gargoyle_carries_one_hidden_marker_at_its_spout
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryGargoyleCarriesOneHiddenMarkerAtItsSpout(t *testing.T) {
	for _, name := range gargoyleKindNames(t) {
		made := mustMake(t, name, 1)
		spouts, err := Spouts(name, 1)
		if err != nil {
			t.Fatal(err)
		}
		var markers int
		for _, piece := range made.native {
			if piece.Material.Name != spoutMaterial {
				continue
			}
			markers++
			if !piece.Hidden() {
				t.Errorf("%s: the marker is drawn", name)
			}
			if at := piece.At(0).Origin; at.Sub(spouts[0]).Len() > gargoyleTol {
				t.Errorf("%s: the marker is at %v, the spout at %v", name, at,
					spouts[0])
			}
		}
		if markers != 1 {
			t.Errorf("%s has %d markers, not one", name, markers)
		}
	}
}

// TestNoFaceOfACarvedCreatureIsWhollyInTheWall
//
//	tests: soupOfMesh, soup.reaches
//	behaviour: every face of every carved mesh reaches out in front of the wall
//	ft:id=manufacture.gargoyle_carved.no_face_of_a_carved_creature_is_wholly_in_the_wall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestNoFaceOfACarvedCreatureIsWhollyInTheWall(t *testing.T) {
	for _, name := range gargoyleKindNames(t) {
		for _, piece := range mustMake(t, name, 1).native {
			whole, is := piece.Shape.(*mesh.Mesh)
			if !is {
				continue
			}
			bare := soupOfMesh(whole)
			for _, face := range bare.faces {
				if !bare.reaches(face, maths.Local()) {
					t.Fatalf("%s: a face is wholly behind the wall", name)
				}
			}
		}
	}
}

// TestAGraniteGargoyleIsFlecksAndConcreteIsBoardMarkedBothFaceted
//
//	tests: gargoyleStones, gargoyleStone.look
//	behaviour: both stones are chisel-faceted, with board marks only on concrete and dusting on granite
//	ft:id=manufacture.gargoyle_carved.a_granite_gargoyle_is_flecks_and_concrete_is_board_marked_both_faceted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAGraniteGargoyleIsFlecksAndConcreteIsBoardMarkedBothFaceted(t *testing.T) {
	for name, stone := range gargoyleStones() {
		look := stone.look(name, 1, 1)
		if look.Crinkle == nil || !(look.Crinkle.Facet > 0) {
			t.Errorf("%s has no chisel facets", name)
		}
		_, boarded := look.Texture.(texture.Boarded)
		_, dusted := look.Texture.(texture.Dusted)
		if boarded != (name == "concrete") || dusted != (name == "granite") {
			t.Errorf("%s: boarded %v, dusted %v", name, boarded, dusted)
		}
	}
}

// TestAStoneAtAScaleKeepsItsLookInTheThingsOwnSpace
//
//	tests: gargoyleStones, gargoyleStone.look
//	behaviour: at a tenth of the size, concrete's board width is ten times as large in its own space
//	ft:id=manufacture.gargoyle_carved.a_stone_at_a_scale_keeps_its_look_in_the_things_own_space
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAStoneAtAScaleKeepsItsLookInTheThingsOwnSpace(t *testing.T) {
	stone := gargoyleStones()["concrete"]
	whole := stone.look("whole", 1, 1).Texture.(texture.Boarded)
	tenth := stone.look("tenth", 1, 0.1).Texture.(texture.Boarded)
	if math.Abs(tenth.Board-whole.Board*10) > gargoyleTol {
		t.Errorf("a tenth-size thing has boards %v, want %v", tenth.Board,
			whole.Board*10)
	}
}

// TestAWingFarFromTheBodyIsRaisedAndSweptBackAndOneNearItIsLeftAlone
//
//	tests: foldedWing
//	behaviour: points inside the wing hinge stay put, and a tip is raised, swept back and drawn in
//	ft:id=manufacture.gargoyle_carved.a_wing_far_from_the_body_is_raised_and_swept_back_and_one_near_it_is_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWingFarFromTheBodyIsRaisedAndSweptBackAndOneNearItIsLeftAlone(t *testing.T) {
	near := maths.V(0.3, 0.1, wingHinge-0.1)
	if foldedWing(near) != near {
		t.Errorf("a point inside the hinge moved to %v", foldedWing(near))
	}
	at := maths.V(0, 0, wingHinge)
	if got := foldedWing(at); got.Sub(at).Len() > gargoyleTol {
		t.Errorf("the hinge moved to %v: the wing is torn", got)
	}
	tip := foldedWing(maths.V(0, 0, 4))
	if !(tip.Y > 1) || !(tip.X < 0) || !(tip.Z < 4) || !(tip.Z > wingHinge) {
		t.Errorf("a wing tip is at %v: not raised, swept back and drawn in", tip)
	}
}

// TestBothWingsFoldAsMirrorsOfEachOther
//
//	tests: foldedWing
//	behaviour: points at equal reach on either wing fold to mirror images across z
//	ft:id=manufacture.gargoyle_carved.both_wings_fold_as_mirrors_of_each_other
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestBothWingsFoldAsMirrorsOfEachOther(t *testing.T) {
	for _, reach := range []float64{1, 2, 3.5} {
		left := foldedWing(maths.V(0.4, 0.05, -reach))
		right := foldedWing(maths.V(0.4, 0.05, reach))
		if math.Abs(left.X-right.X) > gargoyleTol ||
			math.Abs(left.Y-right.Y) > gargoyleTol ||
			math.Abs(left.Z+right.Z) > gargoyleTol {
			t.Errorf("at %v the wings are %v and %v", reach, left, right)
		}
	}
}

// TestTheFoldedHatzIsNarrowerThanTheStudyAndTheStudyIsNotChanged
//
//	tests: hatzGargoyleStudy
//	behaviour: the folded hatz is narrower and taller than at rest, and the rest pose is unchanged
//	ft:id=manufacture.gargoyle_carved.the_folded_hatz_is_narrower_than_the_study_and_the_study_is_not_changed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheFoldedHatzIsNarrowerThanTheStudyAndTheStudyIsNotChanged(t *testing.T) {
	rest, err := hatzGargoyleRest()
	if err != nil {
		t.Fatal(err)
	}
	before := rest[0].Shape.Bounds()
	folded, err := hatzGargoyleStudy()
	if err != nil || len(folded) != len(rest) {
		t.Fatalf("%d pieces, %v", len(folded), err)
	}
	after := folded[0].Shape.Bounds()
	if !(after.Max.Z < before.Max.Z) || !(after.Max.Y > before.Max.Y) {
		t.Errorf("span %v to %v, height %v to %v: not folded up",
			before.Max.Z, after.Max.Z, before.Max.Y, after.Max.Y)
	}
	if again := rest[0].Shape.Bounds(); again != before {
		t.Errorf("folding changed the study: %v to %v", before, again)
	}
}

// TestAFoldedSurfaceGetsAUnitNormalAtEveryCorner
//
//	tests: smoothed
//	behaviour: smoothing a flat triangle gives each corner a unit normal near plus z
//	ft:id=manufacture.gargoyle_carved.a_folded_surface_gets_a_unit_normal_at_every_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAFoldedSurfaceGetsAUnitNormalAtEveryCorner(t *testing.T) {
	corners := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
	normals := smoothed(corners, [][3]int{{0, 1, 2}})
	for index, normal := range normals {
		if math.Abs(normal.Len()-1) > gargoyleTol || normal.Z < 0.99 {
			t.Errorf("corner %d has normal %v", index, normal)
		}
	}
}

// TestASmallFeatureIsCarvedLargerAboutItsMiddleAndALargePieceIsNot
//
//	tests: coarsened
//	behaviour: a 0.05 sphere is scaled up about its own origin, and a 1 m one is left as it was
//	ft:id=manufacture.gargoyle_carved.a_small_feature_is_carved_larger_about_its_middle_and_a_large_piece_is_not
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestASmallFeatureIsCarvedLargerAboutItsMiddleAndALargePieceIsNot(t *testing.T) {
	place := maths.NewSubspace(maths.V(1, 2, 3), maths.Identity, 2)
	eye := coarsened(shape.Sphere{Radius: 0.05}, place)
	if math.Abs(eye.Scale-2*coarseGrowth) > gargoyleTol || eye.Origin != place.Origin {
		t.Errorf("an eye is at %v, scale %v", eye.Origin, eye.Scale)
	}
	body := coarsened(shape.Sphere{Radius: 1}, place)
	if body != place {
		t.Errorf("a body was changed to %+v", body)
	}
}

// TestAFeatureOfAPlaceWithNoScaleIsGrownFromOne
//
//	tests: coarsened
//	behaviour: a small feature in an unscaled place comes out at the growth factor itself
//	ft:id=manufacture.gargoyle_carved.a_feature_of_a_place_with_no_scale_is_grown_from_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAFeatureOfAPlaceWithNoScaleIsGrownFromOne(t *testing.T) {
	eye := coarsened(shape.Sphere{Radius: 0.05}, maths.Local())
	if math.Abs(eye.Scale-coarseGrowth) > gargoyleTol {
		t.Errorf("scale %v, want %v", eye.Scale, coarseGrowth)
	}
}

// TestTheSpoutMarkerIsASphereNotAMesh
//
//	tests: gargoyleCreature.marker
//	behaviour: the hidden spout marker is a ball, with no mesh to draw
//	ft:id=manufacture.gargoyle_carved.the_spout_marker_is_a_sphere_not_a_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheSpoutMarkerIsASphereNotAMesh(t *testing.T) {
	marker := gargoyleCreature{}.marker(maths.Local())
	if _, is := marker.Shape.(shape.Sphere); !is {
		t.Errorf("the marker is a %T", marker.Shape)
	}
}
