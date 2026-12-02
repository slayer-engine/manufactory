package manufacture

import (
	"testing"
)

func TestTurbineExhibitBuildsTheChosenRows(t *testing.T) {
	trial := TurbineExhibit{RotorBlades: []int{11, 15}, StatorVanes: []int{9, 13}, RowSpacingMM: 170, Finish: "copper"}
	native, err := trial.Mechanism()
	if err != nil {
		t.Fatal(err)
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
