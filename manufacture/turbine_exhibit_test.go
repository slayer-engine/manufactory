// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	yaml "gopkg.in/yaml.v3"
)

// TestTurbineExhibitBuildsTheChosenRows
//
//	tests: TurbineExhibit.Mechanism, TurbineExhibit.checkPose
//	behaviour: a turbine pose with a floating blade or missing vane fails, as does having no rotor stages
//	ft:id=manufacture.turbine_exhibit.turbine_exhibit_builds_the_chosen_rows
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestTurbineExhibitBuildsTheChosenRows(t *testing.T) {
	trial := TurbineExhibit{RotorBlades: []int{11, 15}, StatorVanes: []int{9, 13}, RowSpacingMM: 170, Finish: "copper"}
	native, err := trial.Mechanism()
	if err != nil {
		t.Fatal(err)
	}
	var displaced mechanismSpec
	if err := yaml.Unmarshal(native, &displaced); err != nil {
		t.Fatal(err)
	}
	displaced.Parts[0].Parts[1].Parts[1].At[1] = 0.218
	broken, err := yaml.Marshal(displaced)
	if err != nil {
		t.Fatal(err)
	}
	if err := trial.checkPose(broken); err == nil {
		t.Fatal("accepted a blade floating outside its hub")
	}
	trial.StatorVanes[1]++
	if err := trial.checkPose(native); err == nil {
		t.Fatal("missing stator vane passed inspection")
	}
	trial.RotorBlades = nil
	if _, err := trial.Mechanism(); err == nil {
		t.Fatal("accepted a model with no rotor stages")
	}
}
