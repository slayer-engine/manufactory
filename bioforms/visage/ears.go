package visage

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The usual ear, by which another is scaled, and how it hangs on the head.
const (
	// earFront is how far ahead of its middle the ear meets the face, which
	// is where it turns when it stands out more.
	earFront = -15.5
	// earTurn is how many degrees further out the ear turns for its edge to
	// stand a millimetre further from the head.
	earTurn = 3.4
	// lobeTop is how far up the ear the lobe begins, below its middle.
	lobeTop = -13.0
	// lobeAges is how much longer an old lobe is than it was.
	lobeAges = .22
	// lobeClear is how far a lobe is held off the jaw for each millimetre
	// closer than usual that its ear lies to the head.
	lobeClear = .6
	// topFrom and topAll are how far up the ear its top begins to stand out
	// by itself, and where it does so in full.
	topFrom, topAll = -6.0, 24.0
	// topJoined and topFree are how far back along the ear its top is still
	// joined to the face, and where it is free of it.
	topJoined, topFree = -17.0, -4.0
)

// How much of the way each ring goes with the ear's top, from behind the rim in.
// When it stands further out the edge goes all of it and the bowl none. When it
// lies closer only the rim does, for under the rim there is the head.
var (
	topStands = [...]float64{.8, 1, 1, 1, .95, .75, .5, .15}
	topLies   = [...]float64{.6, 1, 1, .9, .2, 0, 0, 0}
)

// topMove is how far out a place of the usual ear goes when its top stands
// some millimetres further out, or lies closer.
func topMove(ring int, at place, more float64) float64 {
	step := ring - firstEarRing
	if step >= len(topStands) {
		return 0
	}
	share := topStands[step]
	if more < 0 {
		share = topLies[step]
	}
	return more * share * maths.Smooth(topFrom, topAll, at[1]) *
		maths.Smooth(topJoined, topFree, at[0])
}

// shapeEars works both ears out and adds them to the moves. An ear keeps its
// own shape and goes whole, but for its top, which may stand out by itself; the
// skin round its root is stretched to meet it.
func (made *shaper) shapeEars(all values, gone moves) {
	usual := made.mould.file.Ear
	first := 2 * len(made.handles)
	for i, one := range made.driven {
		if one.feature != "ear" {
			continue
		}
		mine := all[one.side]
		at := made.mould.earPlace(one.ring, one.index)
		own := earShaped(at, mine)
		own[2] += topMove(one.ring, at, mine["ear-top-out"])
		by := usual.shaped(mine).out(own).Sub(usual.out(at))
		if one.side == right {
			by = flipped(by)
		}
		gone[first+i] = by.Add(made.earRoot(gone, one.side))
	}
}

// earRoot is how far the head carries an ear: the mean of its root's moves.
func (made *shaper) earRoot(gone moves, side int) maths.Vec {
	roots := [...]string{"ear-root-top", "ear-root-front", "ear-root-low",
		"ear-root-back"}
	var sum maths.Vec
	for _, name := range roots {
		sum = sum.Add(*gone.handle(made.number[name], side))
	}
	return sum.Scale(1.0 / float64(len(roots)))
}

// shaped is how somebody's ear stands: turned about where it meets the face.
func (stand earStand) shaped(all map[string]float64) earStand {
	controls := theBookControls()
	made := stand
	made.Lean += all["ear-lean"]
	made.Out += earTurn * (all["ear-out"] - controls["ear-out"].Usual)
	front := place{earFront * all["ear-width"] / controls["ear-width"].Usual,
		0, 0}
	held := stand.out(place{earFront, 0, 0})
	made.At = vecPlace(made.At.vec().Add(held.Sub(made.out(front))))
	return made
}

// earShaped is a place of the usual ear as somebody else's, in the ear's own
// space.
func earShaped(at place, all map[string]float64) place {
	controls := theBookControls()
	at[0] *= all["ear-width"] / controls["ear-width"].Usual
	at[1] *= all["ear-length"] / controls["ear-length"].Usual
	low := maths.Smooth(0, 1, (lobeTop-at[1])/16)
	at[1] -= low * lobeAges * all["age-ears"] * 14
	at[2] += low * lobeClear * max(0, controls["ear-out"].Usual-all["ear-out"])
	// a joined lobe has no notch in front, and a free one has a deep one
	front := low * math.Exp(-math.Pow((at[0]+9)/6, 2))
	at[1] += 2.6 * front * all["ear-lobe"]
	at[0] += 1.4 * front * all["ear-lobe"]
	return at
}

// earPlace is a place of the ear's rings as the file has it, on the left.
func (made *mould) earPlace(ring, index int) place {
	return made.earRings[ring-1][index]
}

// reading is a ruler's reading on the mould, for places that are of the lids
// or the ears.
func (made *mould) reading(ruler *measure) float64 {
	eye := made.file.Eye
	half := len(eye.Margin) / 2
	middle := eye.Globe.At.vec()
	at := map[string]maths.Vec{
		eyeCentre:      middle,
		"outer-corner": middle.Add(eye.outer(0)),
		"inner-corner": middle.Add(eye.outer(half)),
	}
	return 2 * at[ruler.To].X
}
