package manufacture

import (
	"reflect"
	"testing"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

func TestWalrusSetKindPreservesApprovedSpecimen(t *testing.T) {
	kind, err := KindNamed("walrus-fresh-5")
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(kind, Sow(17), "quick")
	if err != nil {
		t.Fatal(err)
	}
	actual, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	original, err := WalrusFresh5(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(actual) != len(original) || made.PartCount() != len(original) || len(actual) < 100 {
		t.Fatalf("parts: made %d, direct %d, inventory %d", len(actual), len(original), made.PartCount())
	}
	for i := range original {
		if !reflect.DeepEqual(actual[i].Shape, original[i].Shape) || !reflect.DeepEqual(actual[i].Material, original[i].Material) || actual[i].At(0) != original[i].At(0) {
			t.Fatalf("native geometry, appearance or local placement changed at part %d", i)
		}
	}
	skin, ok := actual[0].Shape.(*shape.Mesh)
	if !ok || !skin.Closed() || len(skin.Vertices) != 17868 || len(skin.Faces) != 35732 {
		t.Fatalf("approved skin topology changed: %#v", skin)
	}
	if actual[0].Material.Name != "walrus skin" || actual[0].Material.Colour != maths.RGB(.28, .16, .115) || actual[0].Material.Gloss != .13 || actual[0].Material.Satin != .59 {
		t.Fatal("approved walrus material changed")
	}
	expectedFaces := 0
	for _, part := range original {
		if solid, ok := part.Shape.(*shape.Mesh); ok {
			expectedFaces += len(solid.Faces)
		}
	}
	if made.faces() != expectedFaces || expectedFaces <= len(skin.Faces) {
		t.Fatalf("stored faces: got %d want %d", made.faces(), expectedFaces)
	}
	extent := made.Bounds()
	for i, p := range actual {
		b := transformed(p.Shape.Bounds(), p.At(0))
		if b.Min.X < extent.Min.X || b.Min.Y < extent.Min.Y || b.Min.Z < extent.Min.Z || b.Max.X > extent.Max.X || b.Max.Y > extent.Max.Y || b.Max.Z > extent.Max.Z {
			t.Fatalf("part %d outside extent", i)
		}
	}
	place := maths.NewSubspace(maths.V(4, 5, 6), maths.Rotation(maths.Up, .4), 1)
	placed, err := made.Things(place)
	if err != nil {
		t.Fatal(err)
	}
	for i := range original {
		if placed[i].At(0) != original[i].At(0).Within(place) {
			t.Fatalf("part %d misplaced", i)
		}
	}
	if _, err = made.Things(maths.Subspace{Scale: -1}); err == nil {
		t.Fatal("accepted invalid placement")
	}
	pair, err := gather(made, made)
	if err != nil {
		t.Fatal(err)
	}
	pair, err = pair.placed(place)
	if err != nil {
		t.Fatal(err)
	}
	paired, err := pair.Things(maths.Local())
	if err != nil || len(paired) != 2*len(original) || paired[0].At(0) != place || paired[len(original)].At(0) != place {
		t.Fatalf("gathered specimen: %v", err)
	}
}
