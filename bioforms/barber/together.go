package barber

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// What a reading says of locks and curls: whether hairs go together, and how
// many times they go round.

// heads is the way a hair is going, so far along it in metres.
func (one strandSeen) heads(along float64) maths.Vec {
	count := len(one.places)
	next := max(0, min(count-1, int(along/one.long*float64(count))))
	from := one.root
	if next > 0 {
		from = one.places[next-1]
	}
	return one.places[next].Sub(from).Unit()
}

// togetherOf is how alike the long hairs run that grow side by side: the mean
// cosine between two of them, halfway down the shorter. It is near one where
// they keep to their locks, and near nought where each goes its own way.
func togetherOf(all []strandSeen) float64 {
	const near = .003 // metres of a cell their roots share
	last := map[[3]int]strandSeen{}
	sum, count := 0.0, 0
	for _, one := range all {
		if one.long < cropped {
			continue
		}
		at := one.root.Scale(1 / near)
		cell := [3]int{int(math.Floor(at.X)), int(math.Floor(at.Y)),
			int(math.Floor(at.Z))}
		if other, has := last[cell]; has {
			half := min(one.long, other.long) / 2
			sum += one.heads(half).Dot(other.heads(half))
			count++
		}
		last[cell] = one
	}
	return sum / float64(max(1, count))
}

// turnsOf is how many times the middle one of the long hairs goes round, by how
// much it bends from end to end. Hair that hangs over a head bends by a quarter.
func turnsOf(all []strandSeen) float64 {
	var turns []float64
	for _, one := range all {
		if one.long < cropped {
			continue
		}
		bent, from, going := 0.0, one.root, maths.Vec{}
		for i, place := range one.places {
			next := place.Sub(from).Unit()
			if i > 0 {
				bent += math.Acos(max(-1, min(1, going.Dot(next))))
			}
			from, going = place, next
		}
		turns = append(turns, bent/(2*math.Pi))
	}
	slices.Sort(turns)
	return partOf(turns, .5)
}
