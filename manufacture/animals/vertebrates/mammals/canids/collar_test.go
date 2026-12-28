// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package canids

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/scrith/mesh"
)

// purple is a collar a small dog can wear.
func purple() *collarRow {
	return &collarRow{On: "neck-high", At: place{.262, 1.085, 0},
		Way: place{.6, .8, 0}, Wide: .052, Thick: .0086, Loose: .013,
		Leather: place{.085, .020, .165}, Thread: place{.3, .22, .4},
		Plate: .105, Aside: 62, Ring: .04, Vial: [2]float64{.076, .0125},
		Clear: 20, Reach: 62, Damp: .05, Bounce: .5}
}

// TestACollarLiesOnTheCoatAndNotThroughIt
//
//	tests: Dog.collar, collarRow.strapOn, strap.at
//	behaviour: a collar lies off the skin but for the fold of a lowered throat, stays close and is shut shapes
//	ft:id=canids.collar.lies_on_the_coat
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACollarLiesOnTheCoatAndNotThroughIt(t *testing.T) {
	dog := dogs(t).dogs["miniature-pinscher-black"]
	dog.Collar = purple()
	if err := dog.checked(); err != nil {
		t.Fatal(err)
	}
	for name, turns := range map[string][]muscle.Turn{"up": nil,
		"down":   {{Joint: "neck-low", Swing: -60}, {Joint: "neck-high", Swing: -30}},
		"turned": {{Joint: "neck-high", Turn: 25}, {Joint: "head", Turn: 30, Roll: 20}}} {
		stood, err := muscle.Stand(dog.Breed.Bones, turns)
		if err != nil {
			t.Fatal(err)
		}
		posed, err := muscle.Lay(stood, dog.flesh(nil), dog.Breed.Hollows)
		if err != nil {
			t.Fatal(err)
		}
		parts, err := dog.collar(posed, still())
		if err != nil {
			t.Fatal(err)
		}
		if len(parts) != 4 {
			t.Fatalf("%d parts", len(parts))
		}
		leather := parts[0].Shape.(*mesh.Mesh).Points()
		most, under := 0., 0
		for _, p := range leather {
			off := posed.Field(p)
			most = math.Max(most, off)
			if off < .001 {
				under++
			}
		}
		folded := 0
		if name == "down" {
			folded = len(leather) / 5
		}
		if under > folded || most > 1./12 {
			t.Errorf("%s, %d of %d places on the leather are in the skin, and "+
				"it is up to %.4f off it", name, under, len(leather), most)
		}
		for _, part := range parts {
			if !part.Shape.(*mesh.Mesh).Closed() {
				t.Errorf("%s, the %s is not shut", name, part.Material.Name)
			}
		}
	}
}

// TestACollarThatCannotBeWornIsRefused is the anti-test.
//
//	tests: collarRow.checked, Dog.collar
//	behaviour: a collar with no width, way through or bone is refused, and a dog with none wears nothing
//	anti-test of: TestACollarLiesOnTheCoatAndNotThroughIt
//	ft:id=canids.collar.refusals
//	ft:role=correctness
//	ft:inputs=fixture:profiles.yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACollarThatCannotBeWornIsRefused(t *testing.T) {
	thin, aimless := purple(), purple()
	thin.Wide, aimless.Way = 0, place{}
	for _, row := range []*collarRow{thin, aimless} {
		if row.checked() == nil {
			t.Errorf("%+v was worn", row)
		}
	}
	dog := dogs(t).dogs["miniature-pinscher-black"]
	stood, err := muscle.Stand(dog.Breed.Bones, nil)
	if err != nil {
		t.Fatal(err)
	}
	posed, err := muscle.Lay(stood, dog.flesh(nil), dog.Breed.Hollows)
	if err != nil {
		t.Fatal(err)
	}
	if parts, err := dog.collar(posed, still()); err != nil || parts != nil {
		t.Errorf("a dog with no collar wears %d parts: %v", len(parts), err)
	}
	dog.Collar = purple()
	dog.Collar.On = "wing"
	if _, err := dog.collar(posed, still()); err == nil {
		t.Error("a collar went on a bone the dog has not got")
	}
}
