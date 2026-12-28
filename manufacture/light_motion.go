package manufacture

import (
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A light may be fixed to something that moves. It then goes with it, and is
// asked for at a time, as the thing is. A light that stays has no motion,
// and nothing is worked out for it that was not before.

// lightMotion is how a light moves: where it is and which way it shines
// before it is carried, and what carries it. The light's own at and toward
// are then where that has it at nought.
type lightMotion struct {
	at, toward maths.Vec
	by         thing.Motion
}

// within is the motion with all of it carried by another besides. A light
// that stays has none, and is only placed.
func (moves *lightMotion) within(by thing.Motion) *lightMotion {
	if moves == nil {
		return nil
	}
	return &lightMotion{at: moves.at, toward: moves.toward,
		by: thing.WithinMotion(moves.by, by)}
}

// carried is the light fixed to what moves, with any motion it has already
// inside that one.
func (one lit) carried(by thing.Motion) lit {
	if one.moves == nil {
		one.moves = &lightMotion{at: one.at, toward: one.toward, by: by}
	} else {
		one.moves = one.moves.within(by)
	}
	return one.when(0)
}

// when is the light where it is at a time. One that stays is as it was.
func (one lit) when(moment time.Duration) lit {
	if one.moves == nil {
		return one
	}
	space := one.moves.by.At(moment)
	one.at = space.Out(one.moves.at)
	one.toward = space.Orientation.Out(one.moves.toward)
	return one
}
