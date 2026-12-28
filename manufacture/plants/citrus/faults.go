package citrus

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// The faults a made tree has, by name. Each was in the first lemon tree the
// ship had: ribbons in rows round a pole, with lemons pinned on.
const (
	// FaultScales is leaves that all point one way, as a fish's scales do.
	FaultScales = "scales"
	// FaultArtichoke is leaves at a few heights, or in one thin shell: rows.
	FaultArtichoke = "artichoke"
	// FaultPinned is fruit that hangs from nothing.
	FaultPinned = "pinned-fruit"
	// FaultBare is leaves with no twig that reaches them: there is nothing
	// inside the head but air.
	FaultBare = "bare-inside"
)

// Stand is what an eye sees of any tree, however it was made: where its
// leaves are and which way they point, its wood as short rods, and the place
// each fruit hangs from. Foot is the middle of its trunk at the soil.
type Stand struct {
	Foot   maths.Vec
	Leaves []Pose
	Wood   [][2]maths.Vec
	Hung   []maths.Vec
}

// Pose is a leaf: where it leaves its twig, and which way it goes.
type Pose struct{ Base, Along maths.Vec }

// Fault is one fault: its name, what was measured, and what to do.
type Fault struct {
	Name     string
	Measured float64
	Limit    float64
	Says     string
	Do       string
}

// The limits of the faults, picked between what the ship's first tree measures
// and what a grown one does. The tests print both.
const (
	scalesMost    = .75  // how much alike leaves may point
	rowsLeast     = .55  // how much of the head's height has leaves in it
	pinnedMost    = .008 // metres from a fruit's stalk to wood
	bareMost      = .010 // metres from a leaf's foot to wood
	bareShare     = .10  // of leaves that may be further
	heightBins    = 40
	fewestToJudge = 12
)

// Faults are what is wrong with a tree, in the order of the names above.
func Faults(stand Stand) []Fault {
	var found []Fault
	if len(stand.Leaves) >= fewestToJudge {
		if alike := stand.alike(); alike > scalesMost {
			found = append(found, Fault{FaultScales, alike, scalesMost,
				"the leaves all point the same way, out and up or out and down",
				"set each leaf on a twig, a turn on from the last, and let " +
					"it twist to the light"})
		}
		if spread := stand.spread(); spread < rowsLeast {
			found = append(found, Fault{FaultArtichoke, spread, rowsLeast,
				"the leaves stand at a few heights only, in rows",
				"grow twigs of many lengths; do not repeat a leaf round an " +
					"axis"})
		}
	}
	if far := stand.pinned(); far > pinnedMost {
		found = append(found, Fault{FaultPinned, far, pinnedMost,
			"a fruit hangs from no twig",
			"start its stalk at a twig's end, and bend the twig under it"})
	}
	if share := stand.unborne(); share > bareShare {
		found = append(found, Fault{FaultBare, share, bareShare,
			"leaves float with no twig at their feet",
			"carry the wood out to every leaf, so that one sees branches " +
				"through the gaps"})
	}
	return found
}

// String is the fault as a line to read.
func (one Fault) String() string {
	return fmt.Sprintf("%s: %s (%.3g, limit %.3g). %s.", one.Name, one.Says,
		one.Measured, one.Limit, one.Do)
}

// alike is how nearly all the leaves point one way as seen from the trunk:
// one when each goes just as far out and up as every other, nought when they
// go every way.
func (stand Stand) alike() float64 {
	var sum maths.Vec
	for _, one := range stand.Leaves {
		out := one.Base.Sub(stand.Foot)
		out.Y = 0
		if out.Len() < 1e-9 {
			continue
		}
		out = out.Unit()
		side := maths.Up.Cross(out)
		way := one.Along.Unit()
		sum = sum.Add(maths.V(way.Dot(out), way.Y, way.Dot(side)))
	}
	return sum.Len() / float64(len(stand.Leaves))
}

// spread is the share of the head's height, cut in thin slices, that has a
// leaf's foot in it. Rows leave most slices empty.
func (stand Stand) spread() float64 {
	low, high := math.Inf(1), math.Inf(-1)
	for _, one := range stand.Leaves {
		low, high = min(low, one.Base.Y), max(high, one.Base.Y)
	}
	if high <= low {
		return 0
	}
	filled := map[int]bool{}
	for _, one := range stand.Leaves {
		filled[int((one.Base.Y-low)/(high-low)*(heightBins-1))] = true
	}
	return float64(len(filled)) / heightBins
}

// toWood is how far a place is from the nearest wood.
func (stand Stand) toWood(place maths.Vec) float64 {
	near := math.Inf(1)
	for _, rod := range stand.Wood {
		run := rod[1].Sub(rod[0])
		share := 0.0
		if long := run.Dot(run); long > 0 {
			share = min(max(place.Sub(rod[0]).Dot(run)/long, 0), 1)
		}
		near = min(near, place.Sub(rod[0].Add(run.Scale(share))).Len())
	}
	return near
}

// pinned is how far from any wood the worst hung fruit's stalk begins.
func (stand Stand) pinned() float64 {
	far := make([]float64, 0, len(stand.Hung)+1)
	far = append(far, 0)
	for _, at := range stand.Hung {
		far = append(far, stand.toWood(at))
	}
	return slices.Max(far)
}

// unborne is the share of leaves whose feet are on no wood.
func (stand Stand) unborne() float64 {
	loose := 0
	for _, one := range stand.Leaves {
		if stand.toWood(one.Base) > bareMost {
			loose++
		}
	}
	return float64(loose) / float64(max(1, len(stand.Leaves)))
}

// StandOf is what an eye sees of the tree of a row and a seed. Its fallen
// leaves are not on it, and are left out.
func StandOf(row Profile, seed uint64) (Stand, error) {
	made, err := grow(row, seed)
	if err != nil {
		return Stand{}, err
	}
	var stand Stand
	for _, one := range made.shoots {
		for i := 1; i < len(one.path); i++ {
			stand.Wood = append(stand.Wood,
				[2]maths.Vec{one.path[i-1], one.path[i]})
		}
	}
	for _, one := range made.leaves {
		if one.age != leafFallen {
			stand.Leaves = append(stand.Leaves, Pose{one.base, one.along})
		}
	}
	for _, one := range made.fruits {
		stand.Hung = append(stand.Hung, one.stalk[0])
	}
	return stand, nil
}
