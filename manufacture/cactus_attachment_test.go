// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"
)

// The whole base ring fits inside even the deepest pleat. Checking the minimum
// trunk radius is stronger than testing only a few radial directions.
//
//	tests: cactus_attachment
//	behaviour: saguaro arm caps remain buried inside the pleated trunk
//	ft:id=manufacture.cactus_attachment.saguaro_arm_caps_remain_buried_inside_the_pleated_trunk
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestSaguaroArmCapsRemainBuriedInsideThePleatedTrunk(test *testing.T) {
	plant := defaultSaguaro()
	root := plant.value("root-radius-share")
	arm := plant.value("arm-radius-share")
	trough := 1 - 2*plant.value("pleat-depth")
	if !(math.Hypot(root, arm) < trough) {
		test.Fatal("an arm cap can protrude through a pleat trough", root, arm, trough)
	}
	if err := plant.recipe.Validate(); err != nil {
		test.Fatal(err)
	}
}
