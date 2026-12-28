package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// How a pair stands with nobody in it, in metres and radians. All picked, to
// show the side of one and the bottom of the other to whoever looks along -z.
const (
	offAside  = .165 // each from the middle
	offTurned = .60  // how far the standing one's toe is turned to the eye
	offAway   = .22  // and how far the fallen one's is turned from it
	offStep   = math.Pi / 180
)

// Off is a pair with no feet in it, made on somebody's.
func Off(name string, body *measure.Body) (*Pair, error) {
	made, err := PairFor(name, body)
	if err != nil {
		return nil, err
	}
	for _, shoe := range made {
		shoe.Empty = true
	}
	return made, nil
}

// Standing are both shoes to draw off the feet, side by side with their toes
// to the eye, as they are put down by a door.
func (pair *Pair) Standing() ([]thing.Thing, error) {
	const beside, out = .066, .13 // each from the middle, and how far its toe is turned out
	sine, cosine := math.Sincos(out)
	left, err := pair[0].shown(maths.V(sine, 0, cosine), 0, pair[0].Pitch(), beside)
	if err != nil {
		return nil, err
	}
	right, err := pair[1].shown(maths.V(-sine, 0, cosine), 0, pair[1].Pitch(), -beside)
	return append(left, right...), err
}

// Shown are both shoes to draw off the feet: the left standing, and the right
// tipped over on its side as it would come to rest, with its sole to the eye.
func (pair *Pair) Shown() ([]thing.Thing, error) {
	sine, cosine := math.Sincos(offTurned)
	left, err := pair[0].shown(maths.V(-cosine, 0, sine), 0, pair[0].Pitch(), -offAside)
	if err != nil {
		return nil, err
	}
	sine, cosine = math.Sincos(offAway)
	along := maths.V(-cosine, 0, -sine)
	roll, pitch := pair[1].rested(along)
	right, err := pair[1].shown(along, roll, pitch, offAside)
	return append(left, right...), err
}

// turned is a shoe's three ways once its toe points a level way, it is rolled
// over that and its toe is pitched up: across, along, and up.
func turned(along maths.Vec, roll, pitch float64) [3]maths.Vec {
	sine, cosine := math.Sincos(roll)
	up := maths.YAxis.Scale(cosine).Add(along.Cross(maths.YAxis).Scale(sine))
	tip := maths.About(along.Cross(maths.YAxis), pitch)
	turn := func(way maths.Vec) maths.Vec {
		return tip.X.Scale(way.X).Add(tip.Y.Scale(way.Y)).Add(tip.Z.Scale(way.Z))
	}
	return [3]maths.Vec{turn(along.Cross(up)), turn(along), turn(up)}
}

// skinned is every point of the shoe that could touch the ground, in the
// foot's own ways, and the middle of them.
func (shoe *Shoe) skinned() (all []maths.Vec, middle maths.Vec) {
	put := func(at maths.Vec) {
		across, along, up := shoe.foot.flat(at)
		all = append(all, maths.V(across, along, up))
	}
	for _, part := range shoe.Parts() {
		for _, at := range part.Shape.Points {
			if len(part.Each) == 0 {
				put(at)
				middle = middle.Add(all[len(all)-1])
			}
		}
	}
	middle = middle.Scale(1 / float64(len(all)))
	for _, part := range shoe.Parts() {
		if part.Name != "stud" {
			continue // a stitch or a vent never stands out past the sole
		}
		for _, place := range part.Each {
			for _, at := range part.Shape.Points {
				put(place.Out(at))
			}
		}
	}
	return all, middle
}

// rested is how a shoe lies on its side: the roll and the pitch, near lying
// flat, that have its middle lowest.
func (shoe *Shoe) rested(along maths.Vec) (roll, pitch float64) {
	const rounds, near = 3, 25
	all, middle := shoe.skinned()
	high := func(roll, pitch float64) float64 {
		ways := turned(along, roll, pitch)
		row := maths.V(ways[0].Y, ways[1].Y, ways[2].Y)
		low := math.Inf(1)
		for _, at := range all {
			low = min(low, at.Dot(row))
		}
		return middle.Dot(row) - low
	}
	lowest := func(from float64, of func(float64) float64) float64 {
		best := from
		for step := -near; step <= near; step++ {
			if one := from + float64(step)*offStep; of(one) < of(best) {
				best = one
			}
		}
		return best
	}
	roll = math.Pi / 2
	for range rounds {
		roll = lowest(roll, func(one float64) float64 { return high(one, pitch) })
		pitch = lowest(pitch, func(one float64) float64 { return high(roll, one) })
	}
	return roll, pitch
}

// shown is one shoe to draw, turned and put on the ground so far aside.
func (shoe *Shoe) shown(along maths.Vec, roll, pitch, aside float64) ([]thing.Thing, error) {
	things, err := shoe.Things()
	if err != nil {
		return nil, err
	}
	ways := turned(along, roll, pitch)
	all, middle := shoe.skinned()
	row := maths.V(ways[0].Y, ways[1].Y, ways[2].Y)
	low := math.Inf(1)
	for _, at := range all {
		low = min(low, at.Dot(row))
	}
	// where an axis of the world goes, by way of the foot's own three
	image := func(axis maths.Vec) maths.Vec {
		return ways[0].Scale(axis.Dot(shoe.foot.across)).Add(ways[1].Scale(axis.Dot(shoe.foot.along))).
			Add(ways[2].Scale(axis.Y))
	}
	turn := maths.Orientation{X: image(maths.XAxis), Y: image(maths.YAxis), Z: image(maths.ZAxis)}
	goes := func(way maths.Vec) maths.Vec {
		return turn.X.Scale(way.X).Add(turn.Y.Scale(way.Y)).Add(turn.Z.Scale(way.Z))
	}
	heart := goes(shoe.foot.place(middle.X, middle.Y, middle.Z))
	base := goes(shoe.foot.heel).Y + low
	space := maths.NewSubspace(maths.V(aside-heart.X, -base, -heart.Z), turn, 1)
	for i, one := range things {
		things[i].Motion = thing.Still(one.At(0).Within(space))
	}
	return things, nil
}
