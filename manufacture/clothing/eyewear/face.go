package eyewear

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Face is somebody's head as their glasses need to know it, looking along z
// with y up and their left the side of greater x: as they are at rest,
// before any pose.
type Face struct {
	Skin  []maths.Vec
	Faces [][3]int
	// Pupils are the fronts of the two eyes, the left first.
	Pupils [2]maths.Vec
	// Bridge is on the nose between the eyes, and Ears where the top of
	// each ear leaves the head, the left first. Seen finds them on a head
	// that has no marks of its own.
	Bridge maths.Vec
	Ears   [2]maths.Vec
}

// signs are the wearer's left and right, along x.
var signs = [2]float64{1, -1}

// How far round the pupils a head goes, in metres.
const (
	headBelow  = .095
	headAbove  = .090
	headBehind = .175
)

// Head is the skin glasses can touch.
func (face Face) Head() *solid.Skin {
	eyes := face.Pupils[0].Add(face.Pupils[1]).Scale(.5)
	return solid.NewSkin(face.Skin, face.Faces, func(at maths.Vec) bool {
		return at.Y > eyes.Y-headBelow && at.Y < eyes.Y+headAbove && at.Z > eyes.Z-headBehind &&
			math.Abs(at.X-eyes.X) < .12
	})
}

// Where an ear is looked for, in metres from the pupils.
const (
	earStep  = .0025
	earLow   = -.030 // under them
	earHigh  = .034  // and over, where there is no ear
	earNear  = -.055 // behind them
	earFar   = -.140
	earStand = .0035 // how far out it jumps in a step down onto an ear
	sideFar  = .30
)

// Seen finds the bridge and the ears of a head from its shape: the nose is
// the skin farthest ahead between the pupils, and an ear is what stands out
// from the side of the head.
func Seen(skin []maths.Vec, faces [][3]int, pupils [2]maths.Vec) (Face, error) {
	made := Face{Skin: skin, Faces: faces, Pupils: pupils}
	head := made.Head()
	eyes := pupils[0].Add(pupils[1]).Scale(.5)
	bridge, met := head.Meets(eyes.Add(maths.V(0, -.002, sideFar)), maths.V(0, 0, -1))
	if !met {
		return made, fmt.Errorf("%w: there is no nose between the pupils", ErrEyewear)
	}
	made.Bridge = bridge
	for k, sign := range signs {
		at, found := earOf(head, eyes, sign)
		if !found {
			return made, fmt.Errorf("%w: nothing stands out from the head for an ear", ErrEyewear)
		}
		made.Ears[k] = at
	}
	return made, nil
}

// earOf is where the top of one ear leaves the head: over the highest places
// that stand out from the side of it.
func earOf(head *solid.Skin, eyes maths.Vec, sign float64) (maths.Vec, bool) {
	side := func(y, z float64) (float64, bool) {
		at, met := head.Meets(maths.V(eyes.X+sign*sideFar, eyes.Y+y, eyes.Z+z), maths.V(-sign, 0, 0))
		return sign * (at.X - eyes.X), met
	}
	best := math.Inf(-1)
	var places []maths.Vec
	for z := earFar; z < earNear; z += earStep {
		bare, met := side(earHigh, z)
		if !met {
			continue
		}
		for y := earHigh - earStep; y > earLow; y -= earStep {
			out, met := side(y, z)
			if !met || out < bare+earStand {
				// a head slopes out as it comes down, and does not jump
				bare = out
				continue
			}
			if y > best+earStep/2 {
				best, places = y, nil
			}
			if y > best-earStep/2 {
				places = append(places, maths.V(eyes.X+sign*bare, eyes.Y+y, eyes.Z+z))
			}
			break
		}
	}
	if len(places) == 0 {
		return maths.Vec{}, false
	}
	slices.SortFunc(places, func(a, b maths.Vec) int {
		if a.Z < b.Z {
			return -1
		}
		return 1
	})
	return places[len(places)/2], true
}
