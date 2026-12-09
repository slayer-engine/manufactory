package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// AimMosasaurEyes aims the selected orbit at a point in the animal's body
// frame. It uses the posed skull and the same hinge scale as the eye mesh.
// The caller chooses the head turn, visible side, and target for each shot.
func AimMosasaurEyes(pose MosasaurSkinPose, headScale, eyeScale, side float64, target maths.Vec) MosasaurSkinPose {
	rig, err := mosasaurRestRig()
	if err != nil {
		return pose
	}
	side = math.Copysign(1, side)
	skull := rig.posed(pose)[rig.skull]
	orbit := skull.Apply(skinScaledEyeCentre(side, eyeScale))
	if headScale != 0 && headScale != 1 {
		hinge := skull.Apply(maths.V(skinHingeX, skinHingeY, 0))
		orbit = hinge.Add(orbit.Sub(hinge).Scale(headScale))
	}
	sight := target.Sub(orbit)
	if !sight.Finite() || sight.Len() < 1e-8 {
		return pose
	}
	axial := sight.Dot(skull.Direction(maths.XAxis))
	lift := sight.Dot(skull.Direction(maths.Up))
	lateral := sight.Dot(skull.Direction(maths.ZAxis)) * side
	rest := skinEyeOut(side)
	pose.GazeForward = max(-.36, min(.36, math.Atan2(axial, lateral)-math.Atan2(rest.X, side*rest.Z)))
	pose.GazeLift = max(-.18, min(.18, math.Atan2(lift, math.Hypot(axial, lateral))-math.Asin(rest.Y)))
	return pose
}
