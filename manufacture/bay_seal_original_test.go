package manufacture_test

import (
	"reflect"
	"testing"

	"github.com/janearc/slayer/manufacture"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/named"
	"github.com/janearc/slayer/scene/thing"
)

func TestBaySealMatchesOriginalBayScene(t *testing.T) {
	scene, err := named.Get("seal-bay-study")
	if err != nil {
		t.Fatal(err)
	}
	built, err := scene.Build(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	original := built.World().Things
	kind, err := manufacture.KindNamed("bay-seal")
	if err != nil {
		t.Fatal(err)
	}
	specimen, err := manufacture.MakeWithComplexity(kind, manufacture.Sow(407), "quick")
	if err != nil {
		t.Fatal(err)
	}
	parts, err := specimen.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	originalSkin := original[0].Shape.(*mesh.Mesh)
	newSkin := parts[0].Shape.(*mesh.Mesh)
	if !reflect.DeepEqual(originalSkin.Points(), newSkin.Points()) || !reflect.DeepEqual(originalSkin.Faces(), newSkin.Faces()) {
		t.Fatal("skin differs from original bay scene")
	}
	oldCoat, newCoat := original[0].Material, parts[0].Material
	if oldCoat.Name != newCoat.Name || oldCoat.Colour != newCoat.Colour || oldCoat.Gloss != newCoat.Gloss || oldCoat.Satin != newCoat.Satin || oldCoat.Index != newCoat.Index {
		t.Fatal("coat settings differ from original bay scene")
	}
	for _, point := range []maths.Vec{maths.V(0, .2, 0), maths.V(-.4, .1, .12), maths.V(.81, .059, .02)} {
		if oldCoat.Texture.At(point) != newCoat.Texture.At(point) {
			t.Fatalf("paint differs from original at %v", point)
		}
	}
	counts := func(parts []*thing.Thing) map[string]int {
		m := map[string]int{}
		for _, p := range parts {
			m[p.Material.Name]++
		}
		return m
	}
	oldCounts := counts(original)
	actual := map[string]int{}
	for _, p := range parts {
		actual[p.Material.Name]++
	}
	for _, name := range []string{"wet dark harbor seal", "harbor seal eye", "wet muzzle whiskers"} {
		if oldCounts[name] != actual[name] {
			t.Fatalf("%s count original=%d specimen=%d", name, oldCounts[name], actual[name])
		}
	}
}
