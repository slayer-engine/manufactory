package larder

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Cell is the room inside a vessel, which all that is in it is pressed into.
type Cell struct {
	// Floor and Level are how high the foot is inside, and what it is
	// filled to.
	Floor, Level float64
	// Half is how far the walls are from the middle, across and deep.
	Half [2]float64
	// Dark is how far in from the wall one can see, where what is poured in
	// is cloudy. Nought is right through.
	Dark float64
	// wall is how far a place is from the wall, and the way to it.
	wall func(at maths.Vec) (room float64, out maths.Vec)
	flat bool
}

// How food gives where a wall is in its way, in metres.
const (
	pressGap  = .0004 // what is left between it and the wall
	pressSoft = .0015 // how thick it is once it is squashed, at most
)

// RoundCell is a turned vessel's room: its radius inside, by the height.
func RoundCell(floor, level float64, radius func(y float64) float64) Cell {
	mid := radius((floor + level) / 2)
	return Cell{Floor: floor, Level: level, Half: [2]float64{mid, mid},
		wall: func(at maths.Vec) (float64, maths.Vec) {
			off := math.Hypot(at.X, at.Z)
			if off == 0 {
				return radius(at.Y), maths.V(1, 0, 0)
			}
			return radius(at.Y) - off, maths.V(at.X/off, 0, at.Z/off)
		}}
}

// FlatCell is a tin's or a box's room, upright inside a plan.
func FlatCell(floor, level float64, plan Plan) Cell {
	return Cell{Floor: floor, Level: level, flat: true,
		Half: [2]float64{plan.Wide, plan.Deep}, wall: plan.room}
}

// hides is whether all of a skin is further in than one can see. A cloud goes
// down to the floor and up to a little under the level.
func (cell Cell) hides(corners []maths.Vec) bool {
	const under, sure = .0006, .0005
	if cell.Dark <= 0 {
		return false
	}
	for _, at := range corners {
		if room, _ := cell.wall(at); room < cell.Dark+sure ||
			at.Y < cell.Floor+sure || at.Y > cell.Level-under-sure {
			return false
		}
	}
	return true
}

// Press puts a place inside the room: what would be past a wall is squashed
// against it, in the order it was in, so that no two skins come together.
func (cell Cell) Press(at maths.Vec) maths.Vec {
	at.Y = cell.Floor + squashed(at.Y-cell.Floor)
	at.Y = cell.Level - squashed(cell.Level-at.Y)
	room, out := cell.wall(at)
	return at.Add(out.Scale(room - squashed(room)))
}

// squashed is the room something has when it would have had this much. It is
// never less than the gap, and always more for more.
func squashed(room float64) float64 {
	if room >= pressGap+pressSoft {
		return room
	}
	over := pressGap + pressSoft - room
	return pressGap + pressSoft/(1+over/pressSoft)
}

// chance is numbers drawn one after another for one piece, the same each time
// it is made.
type chance struct {
	seed uint64
	of   int64
	use  int64
}

// next is a number from nought to one.
func (drawn *chance) next() float64 {
	drawn.use++
	return noise.Hash2(drawn.seed, drawn.of, drawn.use)
}

// either is a number from minus one to one.
func (drawn *chance) either() float64 { return 2*drawn.next() - 1 }

// tumbled is a piece fallen any way up.
func (drawn *chance) tumbled() maths.Orientation {
	return maths.Rotation(maths.YAxis, fullTurn*drawn.next()).
		Then(maths.Rotation(maths.XAxis, math.Pi*drawn.either()/2)).
		Then(maths.Rotation(maths.ZAxis, math.Pi*drawn.either()/2))
}
