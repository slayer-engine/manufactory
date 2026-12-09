package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/kernel/maths"
)

func TestMosasaurAimsTheScaledPosedEye(t *testing.T) {
	const headScale, eyeScale = 1.15, 1.12
	const forward, lift = .27, -.09
	pose := MosasaurSkinPose{HeadYaw: .17, HeadPitch: .065, Gape: .51}
	rig, err := mosasaurRestRig()
	if err != nil {
		t.Fatal(err)
	}
	skull := rig.posed(pose)[rig.skull]
	hinge := skull.Apply(maths.V(skinHingeX, skinHingeY, 0))
	for _, side := range []float64{-1, 1} {
		centre := skull.Apply(skinScaledEyeCentre(side, eyeScale))
		centre = hinge.Add(centre.Sub(hinge).Scale(headScale))
		bearing := maths.Rotation(maths.Up, side*forward).Out(skinEyeOut(side))
		bearing = maths.Rotation(bearing.Cross(maths.Up), lift).Out(bearing)
		target := centre.Add(skull.Direction(bearing).Scale(4))
		got := AimMosasaurEyes(pose, headScale, eyeScale, side, target)
		if math.Abs(got.GazeForward-forward) > 1e-9 || math.Abs(got.GazeLift-lift) > 1e-9 {
			t.Fatalf("side %g looks %.6f forward, %.6f up; want %.6f and %.6f",
				side, got.GazeForward, got.GazeLift, forward, lift)
		}
	}
}
