package drape

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// How cloth that has got through itself is let out again. The rule is
// Volino and Magnenat-Thalmann's (2006): where a side goes through a
// triangle, move it the way that makes the line they cross along shorter.
// The numbers are picked.
const (
	untied   = .0016 // metres a side is pushed at a step, at the most
	untiedAt = .4    // how sure the way must be before it is pushed so far
	snagLook = .75   // of a triangle's side: how far off a crossing is looked for
)

// snag is a side of cloth through a triangle of cloth.
type snag struct {
	hinge, tile int32
	at          maths.Vec
	part        float64 // how far along the side it is
	way         maths.Vec
	// deep is how far the side must go along way, where the two are of
	// different layers and it is known which is over which.
	deep float64
}

// snags is every place cloth goes through cloth. out is each point's way
// out, which only layers want.
func (made *fabric) snags(grain float64, out []maths.Vec) []snag {
	find := newFinder(made.at, len(made.tiles), func(i int) [3]int32 { return made.tiles[i].at },
		max(1.5*grain, .012), snagLook*grain)
	parts := make([][]snag, (len(made.hinges)+batch-1)/batch)
	batched(len(made.hinges), func(from, to int) {
		var found []snag
		for i := from; i < to; i++ {
			found = made.snagged(int32(i), find, out, found)
		}
		parts[from/batch] = found
	})
	var all []snag
	for _, found := range parts {
		all = append(all, found...)
	}
	return all
}

// snagged adds one side's snags.
func (made *fabric) snagged(index int32, find *finder, out []maths.Vec, found []snag) []snag {
	one := &made.hinges[index]
	a, b := made.at[one.at[0]], made.at[one.at[1]]
	seen := len(found)
	for _, item := range find.near(a.Add(b).Scale(.5)) {
		tile := &made.tiles[item]
		if tile.has(one.at[0]) || tile.has(one.at[1]) {
			continue
		}
		p, q, r := made.at[tile.at[0]], made.at[tile.at[1]], made.at[tile.at[2]]
		at, _, met := passes(a, b, p, q, r)
		if !met || twice(found[seen:], item) {
			continue
		}
		caught := snag{hinge: index, tile: item, at: at, part: at.Sub(a).Len() / b.Sub(a).Len()}
		across := q.Sub(p).Cross(r.Sub(p)).Unit()
		if made.layer[tile.at[0]] == made.layer[one.at[0]] {
			caught.way = made.wayOut(one, across)
		} else if caught.way, caught.deep = made.wayBack(one, tile, across, out); caught.deep == 0 {
			continue
		}
		found = append(found, caught)
	}
	return found
}

// wayBack is the way a side goes back to its own side of another layer's
// triangle, and how far its farther end has to. It is nought where the two
// do not face alike, as at a fold, and it cannot be told which is over.
func (made *fabric) wayBack(one *hinge, tile *tile, across maths.Vec, out []maths.Vec) (maths.Vec, float64) {
	a, b := one.at[0], one.at[1]
	if out[a].Add(out[b]).Dot(across) < 2*facesAs {
		return maths.Vec{}, 0
	}
	if made.layer[tile.at[0]] > made.layer[a] {
		across = across.Neg() // the side is under it
	}
	past := min(made.at[a].Sub(made.at[tile.at[0]]).Dot(across), made.at[b].Sub(made.at[tile.at[0]]).Dot(across))
	return across, made.thick[a] + made.thick[tile.at[0]] + airGap - past
}

// twice is whether a triangle is among some snags already: a finder may
// give one again.
func twice(found []snag, tile int32) bool {
	for _, one := range found {
		if one.tile == tile {
			return true
		}
	}
	return false
}

// wayOut is the way a side through a triangle should go, by how the two
// triangles beside it lie across the one it is through. It is nought where
// they lie straight through, and is told there by its neighbours.
func (made *fabric) wayOut(one *hinge, across maths.Vec) maths.Vec {
	a := made.at[one.at[0]]
	along := made.at[one.at[1]].Sub(a).Unit()
	steep := along.Dot(across)
	if math.Abs(steep) < .05 {
		steep = math.Copysign(.05, steep)
	}
	var way maths.Vec
	for _, corner := range one.at[2:] {
		to := made.at[corner].Sub(a)
		into := to.Sub(along.Scale(to.Dot(along)))
		line := across.Cross(along.Cross(to))
		if line.Len() == 0 {
			continue
		}
		line = line.Unit()
		if line.Dot(into) < 0 {
			line = line.Neg()
		}
		way = way.Add(line).Sub(across.Scale(2 * along.Dot(line) / steep))
	}
	return way
}

// untie is the push that lets each snag out, and which points are in one: a
// point on the wrong side of its own cloth must not be held there.
func (made *fabric) untie(all []snag) (pushes []touch, tangled []bool) {
	tangled = make([]bool, len(made.at))
	for _, one := range all {
		side, tile := &made.hinges[one.hinge], &made.tiles[one.tile]
		if one.deep > 0 {
			pushes = append(pushes, made.pushed(one, one.way, min(one.deep, eased)))
			continue
		}
		for _, id := range side.at {
			tangled[id] = true
		}
		for _, id := range tile.at {
			tangled[id] = true
		}
		if sure := one.way.Len(); sure > 1e-3 {
			pushes = append(pushes, made.pushed(one, one.way.Scale(1/sure), untied*sure/math.Hypot(sure, untiedAt)))
		}
	}
	return pushes, tangled
}

// pushed is a push on a snag's side, and against its triangle, some way.
func (made *fabric) pushed(one snag, way maths.Vec, by float64) touch {
	side, tile := &made.hinges[one.hinge], &made.tiles[one.tile]
	_, share := onFace(one.at, made.at[tile.at[0]], made.at[tile.at[1]], made.at[tile.at[2]])
	hard := firm * (made.area[side.at[0]] + made.area[side.at[1]]) / 2
	return touch{at: [5]int32{side.at[0], tile.at[0], tile.at[1], tile.at[2], side.at[1]},
		share: [5]float64{1 - one.part, -share[0], -share[1], -share[2], one.part},
		out:   way, hard: hard, push: hard * by}
}

// Tangles is every place where a sheet goes through itself.
func (sheet *Sheet) Tangles() []Through {
	made := newFabric([]*Sheet{sheet})
	longest := 0.0
	for _, one := range made.hinges {
		longest = max(longest, made.at[one.at[0]].Sub(made.at[one.at[1]]).Len())
	}
	owner := make([]int, 0, len(made.tiles))
	for i, panel := range sheet.Panels {
		for range panel.Faces {
			owner = append(owner, i)
		}
	}
	var found []Through
	for _, one := range made.snags(longest, nil) { // of one layer
		side, tile := &made.hinges[one.hinge], &made.tiles[one.tile]
		_, deep, _ := passes(made.at[side.at[0]], made.at[side.at[1]],
			made.at[tile.at[0]], made.at[tile.at[1]], made.at[tile.at[2]])
		found = append(found, Through{At: one.at, Deep: deep, Panel: owner[one.tile]})
	}
	return found
}
