package drape

import (
	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
)

// How cloth goes with a body that moves. All picked.
const (
	moveKeys  = 20  // places a pose is come to by
	moveSteps = 4   // steps the cloth takes at each
	clings    = .02 // metres from the skin within which cloth goes all the way with it
	lets      = .11 // and past which it stays where it is
	skinCell  = .06 // metres: the cells the skin is found by
	skinReach = .05 // and how far from a triangle it is looked for
)

// follow carries sheets with the skin as the wearer moves from one place to
// another: the skin's own points in both.
func follow(sheets []*Sheet, was, now []maths.Vec, faces [][3]int) {
	find := newFinder(was, len(faces), func(k int) [3]int32 {
		return [3]int32{int32(faces[k][0]), int32(faces[k][1]), int32(faces[k][2])}
	}, skinCell, skinReach)
	inward := wound(was, faces) < 0
	for _, sheet := range sheets {
		out := sheet.outward()
		for id := range out {
			if inward {
				out[id] = out[id].Neg()
			}
		}
		batched(len(sheet.Points), func(from, to int) {
			for id := from; id < to; id++ {
				sheet.Points[id] = carried(sheet.Points[id], out[id], find, was, now, faces)
			}
		})
	}
}

// wound is more than nought where a skin's triangles are drawn to face out,
// and less where they face in: it is six times what the skin holds.
func wound(skin []maths.Vec, faces [][3]int) float64 {
	held := 0.0
	for _, face := range faces {
		held += skin[face[0]].Dot(skin[face[1]].Cross(skin[face[2]]))
	}
	return held
}

// carried is a place on a cloth moved as the skin under it moved: with its
// nearest triangle's own turn, less the farther off it is. Skin that faces
// against the cloth is not under it: a sleeve goes with the arm, however
// near the ribs it hangs.
func carried(at, outward maths.Vec, find *finder, was, now []maths.Vec, faces [][3]int) maths.Vec {
	best, face, share := lets, -1, [3]float64{}
	for _, item := range find.near(at) {
		one := faces[item]
		a, b, c := was[one[0]], was[one[1]], was[one[2]]
		if b.Sub(a).Cross(c.Sub(a)).Dot(outward) < 0 {
			continue
		}
		spot, part := onFace(at, a, b, c)
		if far := at.Sub(spot).Len(); far < best || far == best && int(item) < face {
			best, face, share = far, int(item), part
		}
	}
	if face < 0 {
		return at
	}
	one := faces[face]
	place := func(skin []maths.Vec) (spot, along, aside, out maths.Vec) {
		a, b, c := skin[one[0]], skin[one[1]], skin[one[2]]
		spot = a.Scale(share[0]).Add(b.Scale(share[1])).Add(c.Scale(share[2]))
		along = b.Sub(a).Unit()
		out = b.Sub(a).Cross(c.Sub(a)).Unit()
		return spot, along, out.Cross(along), out
	}
	spot, along, aside, out := place(was)
	from := at.Sub(spot)
	x, y, z := from.Dot(along), from.Dot(aside), from.Dot(out)
	spot, along, aside, out = place(now)
	there := spot.Add(along.Scale(x)).Add(aside.Scale(y)).Add(out.Scale(z))
	hold := 1 - maths.Smooth(clings, lets, best)
	return at.Add(there.Sub(at).Scale(hold))
}

// sagging is how far a flat triangle of a side cuts inside a round limb, in
// metres: cloth of big triangles is held that much farther off.
func sagging(grain float64) float64 {
	const limb = .055 // metres: about the least round thing cloth goes over
	return grain * grain / (8 * limb)
}

// posed takes sheets with the wearer from how they stood to be dressed to
// how they stand, a little at a time, and falls them as it goes.
func posed(sheets []*Sheet, body *measure.Body, grain float64) {
	was := body.Between(0)
	for key := range moveKeys {
		now := body.Between(float64(key+1) / moveKeys)
		follow(sheets, was, now, body.Faces)
		fall(sheets, fieldOf(body, now), grain, moving, moveSteps)
		was = now
	}
}
