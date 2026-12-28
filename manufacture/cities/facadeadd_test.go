// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cities

import "testing"

// addedParts are the parts of what people add to a facade, by the names
// they are drawn with.
var addedParts = []string{"planter", "foliage", "bloom", "unit", "balcony",
	"handrail", "upright", "awning", "arm", "dish", "pipe", "cable", "pole",
	"line", "washing", "sign"}

// TestAtTheDemoLevelPeopleHaveAddedThingsToTheFacades
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: demo terraces of three cultures show every added part, all closed
//	ft:id=manufacture.facadeadd.at_the_demo_level_people_have_added_things_to_the_facades
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAtTheDemoLevelPeopleHaveAddedThingsToTheFacades(t *testing.T) {
	found := map[string]int{}
	for _, culture := range []string{"portofino", "groningen", "midwest"} {
		for seed := range Seed(detailSeeds) {
			for _, one := range terraceAt(t, culture, seed, "demo") {
				found[one.Mesh.Name]++
				if !closed(one.Mesh) {
					t.Fatalf("%s seed %d: %s is not closed", culture, seed,
						one.Mesh.Name)
				}
			}
		}
	}
	for _, part := range addedParts {
		if found[part] == 0 {
			t.Errorf("no %s over three cultures and %d seeds each", part,
				detailSeeds)
		}
	}
}

// TestBelowTheDemoLevelNothingHasBeenAdded
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: a hull or quick terrace has none of the added parts
//	ft:id=manufacture.facadeadd.below_the_demo_level_nothing_has_been_added
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestBelowTheDemoLevelNothingHasBeenAdded(t *testing.T) {
	for _, level := range []Detail{"hull", "quick"} {
		drawn := terraceAt(t, "portofino", 3, level)
		for _, part := range addedParts {
			if got := len(named(drawn, part)); got != 0 {
				t.Errorf("%d %s at %s", got, part, level)
			}
		}
	}
}

// TestAWallLampIsALightBesideADoorAndABalconyRailIsIron
//
//	tests: terraceAtDetail, Design.Rendered
//	behaviour: demo wall lamps give light at their set heat, and balcony handrails are iron
//	ft:id=manufacture.facadeadd.a_wall_lamp_is_a_light_beside_a_door_and_a_balcony_rail_is_iron
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAWallLampIsALightBesideADoorAndABalconyRailIsIron(t *testing.T) {
	lamps, rails := 0, 0
	for seed := range Seed(detailSeeds) {
		for _, one := range terraceAt(t, "portofino", seed, "demo") {
			if one.Lamp != nil && one.Material.Name == "cities wall lamp" {
				lamps++
				if !(one.Lamp.Luminance > 0 && one.Lamp.Heat == wallLampHeat) {
					t.Fatalf("a wall lamp %+v", one.Lamp)
				}
			}
			if one.Mesh.Name == "handrail" {
				rails++
				if one.Material.Name != "cities iron iron" {
					t.Fatalf("a rail of %q", one.Material.Name)
				}
			}
		}
	}
	if lamps == 0 || rails == 0 {
		t.Errorf("%d wall lamps and %d rails", lamps, rails)
	}
}
