package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// The hide is bound to the skeleton: every point of it at rest is held by
// the bones near it and goes where they go in the pose. On top of a pose,
// yaw bends the loins side to side, shared over the lumbar and first
// sacral joints, and phase is the stroke of the flippers.
const (
	// walrusFlipperSwing is the angle a flipper swings through, in radians
	// at the top of the stroke. Chosen.
	walrusFlipperSwing = .30
)

// walrusBendJoints are the joints a yaw is shared over.
var walrusBendJoints = []string{"lumbar 1", "lumbar 2", "lumbar 3", "lumbar 4",
	"lumbar 5", "lumbar 6", "sacral 1"}

// walrusStrokeTurns is the bend of the loins by yaw and the stroke of the
// flippers at phase, as joint turns: the hind flippers sweep side to side
// at the ankle, the fore flippers at the shoulder.
func walrusStrokeTurns(yaw, phase float64) []jointTurn {
	up := maths.V(0, 1, 0)
	var turns []jointTurn
	share := yaw / float64(len(walrusBendJoints))
	for _, joint := range walrusBendJoints {
		turns = append(turns, jointTurn{bone: joint, axis: up, angle: share})
	}
	swing := walrusFlipperSwing * math.Sin(phase)
	for _, side := range []float64{-1, 1} {
		name := walrusSideName(side)
		turns = append(turns,
			jointTurn{bone: "astragalus " + name, axis: up, angle: swing},
			jointTurn{bone: "humerus " + name, axis: up, angle: side * swing})
	}
	return turns
}

// walrusSkin binds the hide to the skeleton in the pose, bent by yaw and
// stroked by phase. It gives back the function that carries a point of the
// rest hide to its place, and the motion of the skull, which carries every
// tusk, bristle, eye and nostril rigidly with the head.
func walrusSkin(pose walrusPose, yaw, phase float64) (func(maths.Vec) maths.Vec,
	func(maths.Vec) maths.Vec, error) {
	body := walrusRest
	turns, err := walrusPoseTurns(body, pose)
	if err != nil {
		return nil, nil, err
	}
	motions, err := walrusPosedTurns(body, append(turns, walrusStrokeTurns(yaw, phase)...))
	if err != nil {
		return nil, nil, err
	}
	drivers, err := body.skinDrivers(walrusSkinReach(body))
	if err != nil {
		return nil, nil, err
	}
	skull, err := body.motion(motions, "skull")
	if err != nil {
		return nil, nil, err
	}
	return skinBound(drivers, motions), skull.Out, nil
}
