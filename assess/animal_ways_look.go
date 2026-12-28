package assess

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// groundWays are what was found on a floor.
type groundWays struct {
	through []wayThrough
	holes   []pawHole
}

// look finds the ways through to a drop, and the holes for a paw.
func (g *ground) look() groundWays {
	drop := g.drops()
	stood := g.stood()
	reached := make([]uint8, len(g.top))
	for layer := range g.layers - 1 {
		g.wander(layer, stood, drop, reached)
	}
	return groundWays{through: g.through(reached), holes: g.holes(stood, drop)}
}

// drops are the cells where an animal's head and then the rest of it would go
// down: further than it stands high, and not in a crack.
func (g *ground) drops() []bool {
	least := float32(-g.animal.Withers)
	off := g.off(func(at int) bool { return g.top[at] >= least })
	made, head := make([]bool, len(g.top)), g.cells(g.animal.Skull)/2
	for at := range made {
		made[at] = g.top[at] < least && float64(off[at]) >= head
	}
	return made
}

// cells is a length in cells.
func (g *ground) cells(long float64) float64 { return long / g.pitch }

// stood are the cells where an animal may be found: flat floor with nothing on
// it nearer than half its hips, in pieces it could turn about on. A grating is
// floor too, if its holes are no wider than a head.
func (g *ground) stood() []bool {
	low := uint32(1)<<int(g.animal.Withers/groundBand) - 1
	flat := g.off(func(at int) bool {
		return math.Abs(float64(g.top[at])) <= groundFlat
	})
	head := g.cells(g.animal.Skull) / 2
	off := g.off(func(at int) bool {
		return g.full[at]&low != 0 || float64(flat[at]) >= head
	})
	hips, made := g.cells(g.animal.Hips)/2, make([]bool, len(g.top))
	least := int(groundRoom / (g.pitch * g.pitch))
	for _, patch := range g.patches(func(at int) bool {
		return float64(off[at]) >= hips
	}) {
		if len(patch) < least {
			continue
		}
		for _, at := range patch {
			made[at] = true
		}
	}
	return made
}

// roaming is one height's worth of where a head can go: the room there is at
// each cell in half cells, the tightest place on the widest way to it, how many
// cells that way is, and the cells still to go on from, by their room.
type roaming struct {
	room, best []uint8
	steps      []uint8
	queue      [groundOpen + 1][]int
}

// come takes a head to a cell by a way with so much room, so many steps long,
// if it was not there before by a wider one.
func (one *roaming) come(at int, room uint8, steps, most int) {
	room = min(room, one.room[at])
	if steps <= most && room > one.best[at] {
		one.best[at], one.steps[at] = room, uint8(steps)
		one.queue[room] = append(one.queue[room], at)
	}
}

// wander lets a head go from wherever an animal may stand to wherever it fits
// near by, at one height, and keeps at each drop it comes to the tightest
// place on the widest way there, in half cells.
func (g *ground) wander(layer int, stood, drop []bool, reached []uint8) {
	one := roaming{room: g.room(layer), best: make([]uint8, len(g.top)),
		steps: make([]uint8, len(g.top))}
	most := min(math.MaxUint8, int(g.cells(groundReach)))
	for at, is := range stood {
		if is {
			one.come(at, groundOpen, 0, most)
		}
	}
	least := int(g.cells(g.animal.Skull))
	for room := groundOpen; room >= least; room-- {
		for n := 0; n < len(one.queue[room]); n++ {
			at := one.queue[room][n]
			switch {
			case int(one.best[at]) != room: // it was come to by a wider way
			case drop[at]:
				reached[at] = max(reached[at], uint8(room))
			default:
				steps := int(one.steps[at]) + 1
				g.beside(at, func(next int) {
					one.come(next, uint8(room), steps, most)
				})
			}
		}
	}
}

// room is how much room a head has in each cell at one height, in half cells.
func (g *ground) room(layer int) []uint8 {
	head := uint32(3) << layer // a head is two layers high
	made := make([]uint8, len(g.top))
	for at, off := range g.off(func(at int) bool {
		return g.full[at]&head != 0
	}) {
		made[at] = uint8(min(groundOpen, 2*off))
	}
	return made
}

// through gathers the drops that were come to into places.
func (g *ground) through(reached []uint8) []wayThrough {
	tile := func(at int) [2]int {
		p := g.place(at).Sub(g.low)
		return [2]int{int(p.X / groundTile), int(p.Z / groundTile)}
	}
	tiles := map[[2]int][]int{}
	var order [][2]int
	for at, room := range reached {
		if room == 0 {
			continue
		}
		key := tile(at)
		if tiles[key] == nil {
			order = append(order, key)
		}
		tiles[key] = append(tiles[key], at)
	}
	var made []wayThrough
	for _, key := range order {
		cells := together(tiles, key)
		if len(cells) >= groundLeast {
			made = append(made, g.placed(cells, reached))
		}
	}
	return made
}

// together takes a tile and all that touch it, one after another, out of some
// tiles, and gives their cells.
func together(tiles map[[2]int][]int, first [2]int) []int {
	var cells []int
	queue := [][2]int{first}
	for n := 0; n < len(queue); n++ {
		one := queue[n]
		here, found := tiles[one]
		if !found {
			continue
		}
		delete(tiles, one)
		cells = append(cells, here...)
		for i := one[0] - 1; i <= one[0]+1; i++ {
			for k := one[1] - 1; k <= one[1]+1; k++ {
				queue = append(queue, [2]int{i, k})
			}
		}
	}
	return cells
}

// placed is one place where a drop is come to, told by its widest cell nearest
// the middle.
func (g *ground) placed(cells []int, reached []uint8) wayThrough {
	var sum maths.Vec
	widest := uint8(0)
	for _, at := range cells {
		sum = sum.Add(g.place(at))
		widest = max(widest, reached[at])
	}
	centre, best := sum.Scale(1/float64(len(cells))), -1
	for _, at := range cells {
		if reached[at] == widest && (best < 0 || g.place(at).Sub(centre).Len() <
			g.place(best).Sub(centre).Len()) {
			best = at
		}
	}
	one := wayThrough{at: g.place(best), open: widest == groundOpen,
		gap:  float64(widest-1) * g.pitch,
		long: float64(len(cells)) * g.pitch}
	if down := float64(-g.top[best]); !math.IsInf(down, 1) {
		one.drop = down
	}
	return one
}

// holes are where a paw goes down through a floor and the rest does not: sunk
// pieces no part of a drop, near where an animal may stand.
func (g *ground) holes(stood, drop []bool) []pawHole {
	sunk := func(at int) bool { return g.top[at] < -groundSunk }
	off := g.off(func(at int) bool { return !sunk(at) })
	near := g.off(func(at int) bool { return stood[at] })
	hips := g.cells(g.animal.Hips)
	var made []pawHole
	for _, patch := range g.patches(sunk) {
		if slices.ContainsFunc(patch, func(at int) bool { return drop[at] }) {
			continue
		}
		deep := slices.MaxFunc(patch, func(a, b int) int {
			return int(2*off[a]) - int(2*off[b])
		})
		wide := (2*float64(off[deep]) - 1) * g.pitch
		if wide >= g.animal.Paw-g.pitch/2 && wide <= groundHole &&
			float64(near[deep]) <= hips {
			made = append(made, pawHole{at: g.place(deep), wide: wide})
		}
	}
	return made
}
