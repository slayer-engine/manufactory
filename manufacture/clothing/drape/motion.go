package drape

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// How clothes are taken from one frame of a film to the next. Picked.
const (
	turnsAFrame = 2 // places between two frames the wearer is taken through
	stepsATurn  = 4 // steps the cloth takes at each
	stepsToDraw = 3 // and once its triangles are cut in four, to be drawn
)

// Motion is somebody's clothes while they move. What is carried on from
// frame to frame is a size of triangle larger than what is drawn.
type Motion struct {
	body   *measure.Body
	skin   []maths.Vec
	sheets []*Sheet
	grain  float64
	// speed is how far each sheet's points go in a step, so that a skirt
	// swings on when the wearer stops.
	speed [][]maths.Vec
}

// Moving is somebody dressed and ready to move, as their body stands posed.
func Moving(body *measure.Body, cuts []*pattern.Cut, fine Fineness) (*Motion, error) {
	turns := len(fine.Fall)
	if turns < 2 {
		return nil, fmt.Errorf("%w: moving clothes want two sizes of triangle, and there is %d", ErrDrape, turns)
	}
	fine.Fall = fine.Fall[:turns-1]
	worn, err := Dress(body, cuts, fine, nil)
	if err != nil {
		return nil, err
	}
	made := &Motion{body: body, skin: body.Posed, sheets: worn, grain: fine.Grain}
	for range turns - 2 {
		made.grain /= 2
	}
	for _, sheet := range worn {
		made.speed = append(made.speed, make([]maths.Vec, len(sheet.Points)))
	}
	return made, nil
}

// Next takes the clothes on to the next frame, the wearer's skin having gone
// to another place, and is the sheets to draw. The frames must come in order.
func (made *Motion) Next(skin []maths.Vec) ([]*Sheet, error) {
	if len(skin) != len(made.skin) {
		return nil, fmt.Errorf("%w: a skin of %d points, not the %d it was", ErrDrape, len(skin), len(made.skin))
	}
	first := made.skin
	var shell *Shell
	for turn := range turnsAFrame {
		now := between(first, skin, float64(turn+1)/turnsAFrame)
		was := places(made.sheets)
		follow(made.sheets, made.skin, now, made.body.Faces)
		shell = fieldOf(made.body, now)
		swung(made.sheets, shell, made.grain, made.speed)
		for i, sheet := range made.sheets {
			for id, at := range sheet.Points {
				made.speed[i][id] = at.Sub(was[i][id]).Scale(1. / stepsATurn)
			}
		}
		made.skin = now
	}
	drawn := finer(made.sheets)
	fall(drawn, shell, made.grain/2, hanging, stepsToDraw)
	lifted(drawn, shell)
	return drawn, nil
}

// between is a skin a share of the way from one place to another.
func between(from, to []maths.Vec, share float64) []maths.Vec {
	made := make([]maths.Vec, len(from))
	for i, at := range from {
		made[i] = at.Add(to[i].Sub(at).Scale(share))
	}
	return made
}

// swung lets sheets go on with the speed they have.
func swung(sheets []*Sheet, shell *Shell, grain float64, speed [][]maths.Vec) {
	made := newFabric(sheets)
	made.grip, made.sag = rub, sagging(grain)
	for i, one := range speed {
		copy(made.moved[made.first[i]:], one)
	}
	work := newSolver(len(made.at))
	right, move := make([]maths.Vec, len(made.at)), make([]maths.Vec, len(made.at))
	for range stepsATurn {
		made.stepped(work, shell, grain, right, move, min(fallingBy, leapMost*grain))
	}
	made.keep()
}
