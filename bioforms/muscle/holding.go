package muscle

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// hold is what one corner of a hide goes by: the muscles and the hollows near
// enough to shape the skin there, how much each bone carries it, and the way
// out it was cut with.
type hold struct {
	muscles, hollows []int32
	bones            []int32
	shares           []float64
	out              maths.Vec
}

// How a corner is held; chosen by looking at a dog's elbow and flank, and by
// counting the skin turned inside out as he runs and sniffs.
const (
	// holdNear is how far past the nearest a bone that is not joined to it
	// still has a say: gone before the gap between two legs, so that neither
	// drags the other's skin.
	holdNear = .035
	// holdJoint is how far two joined bones share the skin about their joint,
	// in lengths of the shorter: a swinging thigh wants room to pull the flank
	// along, or its whole way is taken up in a crease.
	holdJoint = .2
	// holdKin is how many joints up its line a bone is still joined to
	// another: a thigh pulls the loin's skin past the rump's.
	holdKin = 2
	// holdRoom is how much further than its melt a muscle may be and still be
	// asked about. An elbow slides that far over the ribs, and skin that has
	// never heard of the muscle it goes under is left showing its back.
	holdRoom = .20
	// holdLeast is a share too small to keep.
	holdLeast = 5e-3
)

// hold is what a place on the skin goes by.
func (flesh *Body) hold(p maths.Vec) hold {
	made := hold{}
	away := map[int32]float64{} // each bone's flesh, at its nearest
	least := far
	for i, one := range flesh.muscles {
		off := one.distance(p)
		least = math.Min(least, off)
		if off < one.over+holdRoom {
			made.muscles = append(made.muscles, int32(i))
		}
		if had, known := away[int32(one.bone)]; !known || off < had {
			away[int32(one.bone)] = off
		}
	}
	for i, one := range flesh.hollows {
		if one.distance(p) < one.over+holdRoom {
			made.hollows = append(made.hollows, int32(i))
		}
	}
	made.bones, made.shares = flesh.carriers(away, least)
	return made
}

// carriers is the bones that carry a place, in their order, and the share of
// each, from how far off the flesh of every bone is and the least of those.
func (flesh *Body) carriers(away map[int32]float64, least float64) ([]int32,
	[]float64,
) {
	var bones []int32
	var shares []float64
	whole := 0.
	for bone := range int32(flesh.Stood.bones.Len()) {
		off, has := away[bone]
		if !has {
			continue
		}
		share := falling(off-least, flesh.band(bone, away, least))
		if share < holdLeast {
			continue
		}
		whole += share
		bones, shares = append(bones, bone), append(shares, share)
	}
	for i := range shares {
		shares[i] /= whole
	}
	return bones, shares
}

// falling is a share that is all at nought past and dies away over a band.
func falling(past, band float64) float64 {
	return math.Exp(-past * past / (band * band))
}

// band is how far past the nearest bones a bone has a say, the mean of what it
// has beside each of them, by how near they are: it does not jump where one
// bone stops being the nearest and another starts.
func (flesh *Body) band(bone int32, away map[int32]float64,
	least float64,
) float64 {
	sum, whole := 0., 0.
	for other := range int32(flesh.Stood.bones.Len()) {
		off, has := away[other]
		if !has || other == bone {
			continue
		}
		share := falling(off-least, holdNear)
		sum += share * flesh.shared(int(bone), int(other))
		whole += share
	}
	if whole == 0 {
		return holdNear
	}
	return sum / whole
}

// shared is how far two bones share the skin between them.
func (flesh *Body) shared(one, other int) float64 {
	if !flesh.above(one, other) && !flesh.above(other, one) {
		return holdNear
	}
	bones := flesh.Stood.bones
	shorter := min(bones.Bone(one).Length(), bones.Bone(other).Length())
	return max(holdNear, holdJoint*shorter)
}

// above is whether a bone is one of the few that another hangs from.
func (flesh *Body) above(one, other int) bool {
	for range holdKin {
		if other = flesh.Stood.bones.Bone(other).Parent(); other < 0 {
			return false
		}
		if other == one {
			return true
		}
	}
	return false
}
