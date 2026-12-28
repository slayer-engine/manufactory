package muscle

import (
	"errors"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// Hide is a skin cut once, from a body at rest, and moved from pose to pose.
// Its corners and its faces are the same ones in every pose, so that what is
// rooted in it stays where it grew, and moving it costs a small part of
// cutting it: each corner knows the few muscles that shape it.
type Hide struct {
	Skin
	holds          []hold
	flesh, hollows int // how many the body had
}

// Hide is the body's skin on cells of the size given, ready to be moved. The
// body is to stand as its bones were drawn, and to have no folds.
func (flesh *Body) Hide(cell float64) (*Hide, error) {
	for _, one := range flesh.muscles {
		if one.fold {
			return nil, errors.New("a hide is cut from a body with no folds")
		}
	}
	skin, err := flesh.Skin(cell)
	if err != nil {
		return nil, err
	}
	made := &Hide{Skin: skin, holds: make([]hold, len(skin.Points)),
		flesh: len(flesh.muscles), hollows: len(flesh.hollows)}
	each(len(made.holds), func(i int) {
		made.holds[i] = flesh.hold(skin.Points[i])
		made.holds[i].out = skin.Normals[i]
	})
	// a cut is off the field by a share of a cell: set down as every pose is,
	// the hide does not jump at its first step
	made.Skin, err = made.On(flesh)
	return made, err
}

// ErrHide is a body that is not the one a hide was cut from.
var ErrHide = errors.New("muscle: the hide is of another body")

// On is the hide on the same body in another pose: every corner is carried by
// its bones, and then brought to where the posed muscles have their skin.
func (made *Hide) On(posed *Body) (Skin, error) {
	if len(posed.muscles) != made.flesh || len(posed.hollows) != made.hollows {
		return Skin{}, ErrHide
	}
	moved := Skin{Points: make([]maths.Vec, len(made.Points)),
		Normals: make([]maths.Vec, len(made.Points)),
		Rest:    made.Rest, Faces: made.Faces}
	each(len(made.holds), func(i int) {
		moved.Points[i], moved.Normals[i] = posed.carry(made.Rest[i],
			&made.holds[i])
	})
	return moved, nil
}

// carry is where a corner has gone, and which way it faces there.
func (flesh *Body) carry(rest maths.Vec, held *hold) (at, way maths.Vec) {
	// two steps leave a dog's skin a tenth of a millimetre off; a step no
	// longer than this keeps a corner in a crease from flying out of it
	const steps, longest = 2, .03
	for i, bone := range held.bones {
		frame := flesh.Stood.motions[bone].Frame
		at = at.Add(frame.Apply(rest).Scale(held.shares[i]))
		way = way.Add(frame.Direction(held.out).Scale(held.shares[i]))
	}
	way = way.Unit()
	for range steps {
		off := flesh.near(at, held)
		at = at.Sub(way.Scale(math.Max(-longest, math.Min(longest, off))))
	}
	at.Y = math.Max(at.Y, 0) // what is sat on is flat on the ground
	return at, flesh.facing(at, way, held)
}

// near is Field by the muscles and hollows a corner goes by, and no others.
func (flesh *Body) near(p maths.Vec, held *hold) float64 {
	out := far
	for i := 0; i < len(held.muscles); {
		row := flesh.muscles[held.muscles[i]].row
		over, pair := flesh.muscles[held.muscles[i]].over, far
		for ; i < len(held.muscles) &&
			flesh.muscles[held.muscles[i]].row == row; i++ {
			one := &flesh.muscles[held.muscles[i]]
			// one too far off to melt in is passed by, as in Field
			if p.Sub(one.middle).Len()-one.reach <= math.Min(out, far/2)+over {
				pair = geometry.SmoothMin(pair, one.distance(p), over)
			}
		}
		out = geometry.SmoothMin(out, pair, over)
	}
	for _, i := range held.hollows {
		one := &flesh.hollows[i]
		out = -geometry.SmoothMin(-out, one.distance(p), one.over)
	}
	return math.Max(out, -p.Y) // the feet are flat on the ground
}

// facing is the way the skin faces at a corner, or the way it was carried
// where the field there has none.
func (flesh *Body) facing(p, carried maths.Vec, held *hold) maths.Vec {
	const step = .0015
	x, y, z := maths.V(step, 0, 0), maths.V(0, step, 0), maths.V(0, 0, step)
	way := maths.V(flesh.near(p.Add(x), held)-flesh.near(p.Sub(x), held),
		flesh.near(p.Add(y), held)-flesh.near(p.Sub(y), held),
		flesh.near(p.Add(z), held)-flesh.near(p.Sub(z), held)).Unit()
	if way.Dot(carried) <= 0 {
		return carried
	}
	return way
}
