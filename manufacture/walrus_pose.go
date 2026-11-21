package manufacture

import (
	"errors"
	"fmt"

	"github.com/janearc/slayer/maths"
)

// walrusPose is a posture of the living animal, made by turning joints of
// the skeleton laid out at rest.
type walrusPose int

const (
	// walrusLying is the rest pose: lying on land, belly on the ground,
	// hind flippers turned forward under the body.
	walrusLying walrusPose = iota
	// walrusHauledOut is propped up on the fore flippers with the chest
	// lifted and the head raised, hind flippers forward under the body.
	walrusHauledOut
	// walrusSwimming is the body straight, the head in line with it, the
	// fore flippers laid back along the sides and the hind flippers
	// trailing behind, swept to one side in the stroke.
	walrusSwimming
)

// errWalrusAnkle is a pose that turns an ankle past what it can turn.
var errWalrusAnkle = errors.New("walrus: the pose turns an ankle past its reach")

// walrusPoseTurns is the joint turns that make the pose from rest. Angles
// are chosen; the side axis is z, the vertical y.
func walrusPoseTurns(body *skeleton, pose walrusPose) ([]jointTurn, error) {
	switch pose {
	case walrusHauledOut:
		return walrusHauledOutTurns(body)
	case walrusSwimming:
		return walrusSwimmingTurns(body)
	}
	return nil, nil
}

// walrusHauledOutTurns lifts the chest about the joint behind the last
// rib, raises the neck and levels the head, then swings each upper arm
// down until the fore flipper rests on the ground again.
func walrusHauledOutTurns(body *skeleton) ([]jointTurn, error) {
	side := maths.V(0, 0, 1)
	turns := []jointTurn{
		{bone: "thoracic 13", axis: side, angle: .12},
		{bone: "cervical 7", axis: side, angle: .18},
		{bone: "cervical 3", axis: side, angle: .10},
		{bone: "skull", axis: side, angle: -.12},
	}
	var err error
	for _, name := range []string{"left", "right"} {
		turns, err = walrusRestOnGround(body, turns, "humerus "+name,
			"metacarpal 3 "+name)
		if err != nil {
			return nil, err
		}
	}
	return turns, nil
}

// walrusSwimmingTurns lowers the head into line, lays the fore flippers
// back along the body, trails the hind flippers behind and bends the
// loins and the hind flippers to one side, as in a stroke.
func walrusSwimmingTurns(body *skeleton) ([]jointTurn, error) {
	up, side := maths.V(0, 1, 0), maths.V(0, 0, 1)
	turns := []jointTurn{
		{bone: "cervical 7", axis: side, angle: -.30},
		{bone: "skull", axis: side, angle: .18},
		{bone: "lumbar 3", axis: up, angle: .08},
		{bone: "sacral 1", axis: up, angle: .10},
	}
	var err error
	for _, aim := range walrusSwimmingAims() {
		turns, err = body.aim(turns, aim.bone, aim.axis)
		if err != nil {
			return nil, err
		}
	}
	return turns, nil
}

// walrusSwimmingAims is the bones the swimming pose points, in order, and
// the way each is pointed: fore flippers back along the flanks, thighs and
// shanks back, the soles trailing straight on from the shanks.
func walrusSwimmingAims() []jointTurn {
	var aims []jointTurn
	for _, side := range []float64{-1, 1} {
		name := walrusSideName(side)
		aims = append(aims,
			jointTurn{bone: "humerus " + name, axis: maths.V(-.8, -.45, side*.35)},
			jointTurn{bone: "radius " + name, axis: maths.V(-.9, -.15, side*.40)},
			jointTurn{bone: "scapholunar " + name, axis: maths.V(-1, -.05, side*.15)},
			jointTurn{bone: "femur " + name, axis: maths.V(-.6, -.3, side*.5)},
			jointTurn{bone: "tibia " + name, axis: maths.V(-1, -.1, side*.25)},
			jointTurn{bone: "astragalus " + name, axis: maths.V(-1, -.02, side*.08)})
	}
	return aims
}

// walrusRestOnGround turns the bone named about the side axis through its
// joint until the joint at the base of the ray named lies on the ground,
// found by halving the angle between a lift and a drop.
func walrusRestOnGround(body *skeleton, turns []jointTurn, bone,
	ray string) ([]jointTurn, error) {
	const (
		steps       = 30
		clear       = .05
		widest      = .9
		groundLevel = walrusFloor + clear
	)
	height := func(angle float64) (float64, error) {
		tried := append(append([]jointTurn{}, turns...),
			jointTurn{bone: bone, axis: maths.V(0, 0, 1), angle: angle})
		motions, err := body.posed(tried)
		if err != nil {
			return 0, err
		}
		at, _ := body.motion(motions, ray)
		return at.Out(body.bones[body.index[ray]].joint).Y - groundLevel, nil
	}
	low, high := -widest, widest
	lowAbove, err := height(low)
	if err != nil {
		return nil, err
	}
	for i := 0; i < steps; i++ {
		middle := (low + high) / 2
		above, err := height(middle)
		if err != nil {
			return nil, err
		}
		if (above > 0) == (lowAbove > 0) {
			low, lowAbove = middle, above
		} else {
			high = middle
		}
	}
	return append(turns, jointTurn{bone: bone, axis: maths.V(0, 0, 1),
		angle: (low + high) / 2}), nil
}

// walrusPosedTurns is the skeleton's motions under the turns, refused when
// either ankle is turned past walrusAnkleForward.
func walrusPosedTurns(body *skeleton, turns []jointTurn) ([]maths.Subspace, error) {
	motions, err := body.posed(turns)
	if err != nil {
		return nil, err
	}
	for _, side := range []string{"left", "right"} {
		turn, err := walrusAnkleTurn(body, motions, side)
		if err != nil {
			return nil, err
		}
		if turn > walrusAnkleForward {
			return nil, fmt.Errorf("%w: %s %.2f rad", errWalrusAnkle, side, turn)
		}
	}
	return motions, nil
}

// walrusSkinReach is the reach of each bone that holds the hide: the
// column, the ribs and the breastbone, the skull and the jaw at full reach;
// the bones of the limbs, which lie inside the body wall until the
// flipper, at a short one, so that only the skin near them follows them.
// Chosen.
func walrusSkinReach(body *skeleton) map[string]float64 {
	const (
		axial = 1.
		limb  = .45
		ray   = .7
	)
	reaches := map[string]float64{}
	for _, piece := range body.bones {
		if _, ok := piece.form.(spanned); !ok {
			continue
		}
		reaches[piece.name] = walrusReachOf(piece.name, axial, limb, ray)
	}
	return reaches
}

// walrusReachOf is the reach for the bone of that name: axial bones at
// full reach, the palm, sole and digit bones at ray, the other limb bones
// at limb.
func walrusReachOf(name string, axial, limb, ray float64) float64 {
	for _, prefix := range []string{"cervical", "thoracic", "lumbar", "sacral",
		"caudal", "rib", "sternebra", "skull", "mandible"} {
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			return axial
		}
	}
	for _, prefix := range []string{"metacarpal", "metatarsal", "fore phalanx",
		"hind phalanx"} {
		if len(name) >= len(prefix) && name[:len(prefix)] == prefix {
			return ray
		}
	}
	return limb
}

// middle is the skull's axis, condyle to snout.
func (skull walrusCranium) middle() []maths.Vec {
	return []maths.Vec{skull.frame.at(0, 0, 0), skull.frame.at(1, 0, 0)}
}

// middle is the jaw's line, joint to chin.
func (jaw walrusMandible) middle() []maths.Vec {
	return []maths.Vec{jaw.frame.at(.22, 0, .10), jaw.frame.at(.72, 0, .17)}
}
