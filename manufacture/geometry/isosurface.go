package geometry

import (
	"math"
	"runtime"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

const (
	// isoBlock is how many cells a side the blocks have that are sampled
	// together, or passed over when the surface cannot reach them.
	isoBlock = 8
	// isoCorners is a block's corners along a side.
	isoCorners = isoBlock + 1
	// isoNear keeps a crossing this share of its edge from either end, so
	// that no triangle is left without area.
	isoNear = .04
)

// isoCorner is a corner of the grid: where it is, the field there, and
// its number among all the grid's corners.
type isoCorner struct {
	at    maths.Vec
	value float64
	index int
}

// Isosurface is the closed skin where a field is nought, inside the box
// from low to high, cut into cells of a size. The field is below nought
// inside, changes no faster than distance does, and is above nought on
// the box's faces. It must be safe to call from several goroutines. Each
// cell is split into six tetrahedra, so the skin never tears and every
// edge is shared by two faces. The same field gives the same skin.
func Isosurface[F Triangle](field func(maths.Vec) float64,
	low, high maths.Vec, cell float64) []F {
	count := func(a, b float64) int { return int(math.Ceil((b-a)/cell)) + 1 }
	nx, ny, nz := count(low.X, high.X), count(low.Y, high.Y),
		count(low.Z, high.Z)
	at := func(x, y, z int) maths.Vec {
		return low.Add(maths.V(float64(x)*cell, float64(y)*cell,
			float64(z)*cell))
	}
	var blocks [][3]int
	for x := 0; x < nx; x += isoBlock {
		for y := 0; y < ny; y += isoBlock {
			for z := 0; z < nz; z += isoBlock {
				blocks = append(blocks, [3]int{x, y, z})
			}
		}
	}
	// each block the surface may reach is sampled whole, by many hands
	values := make([][]float64, len(blocks))
	half := cell * isoBlock / 2
	reach := cell * isoBlock * math.Sqrt(3) * .75
	sample := func(n int) {
		b := blocks[n]
		if math.Abs(field(at(b[0], b[1], b[2]).
			Add(maths.V(half, half, half)))) > reach {
			return
		}
		got := make([]float64, 0, isoCorners*isoCorners*isoCorners)
		for x := range isoCorners {
			for y := range isoCorners {
				for z := range isoCorners {
					got = append(got, field(at(b[0]+x, b[1]+y, b[2]+z)))
				}
			}
		}
		values[n] = got
	}
	hands := max(1, runtime.GOMAXPROCS(0)/2)
	var group sync.WaitGroup
	for hand := range hands {
		group.Go(func() {
			for n := hand; n < len(blocks); n += hands {
				sample(n)
			}
		})
	}
	group.Wait()
	edges := map[[2]int]maths.Vec{}
	cross := func(a, b isoCorner) maths.Vec {
		if a.index > b.index {
			a, b = b, a
		}
		key := [2]int{a.index, b.index}
		p, ok := edges[key]
		if !ok {
			t := a.value / (a.value - b.value)
			t = math.Min(math.Max(t, isoNear), 1-isoNear)
			p = a.at.Add(b.at.Sub(a.at).Scale(t))
			edges[key] = p
		}
		return p
	}
	var skin []F
	// emit turns the face away from the inside corners it was cut from.
	emit := func(a, b, c, out maths.Vec) {
		if b.Sub(a).Cross(c.Sub(a)).Dot(out) < 0 {
			b, c = c, b
		}
		skin = append(skin, F{a, b, c})
	}
	tetra := func(v [4]isoCorner) {
		var in, out [4]isoCorner
		ins, outs := 0, 0
		var within, without maths.Vec
		for _, p := range v {
			if p.value < 0 {
				in[ins], ins = p, ins+1
				within = within.Add(p.at)
			} else {
				out[outs], outs = p, outs+1
				without = without.Add(p.at)
			}
		}
		if ins == 0 || outs == 0 {
			return
		}
		away := without.Scale(1 / float64(outs)).
			Sub(within.Scale(1 / float64(ins)))
		switch ins {
		case 1:
			emit(cross(in[0], out[0]), cross(in[0], out[1]),
				cross(in[0], out[2]), away)
		case 3:
			emit(cross(out[0], in[0]), cross(out[0], in[1]),
				cross(out[0], in[2]), away)
		default:
			ac, ad := cross(in[0], out[0]), cross(in[0], out[1])
			bc, bd := cross(in[1], out[0]), cross(in[1], out[1])
			emit(ac, ad, bd, away)
			emit(ac, bd, bc, away)
		}
	}
	// the corners of a cube, and the six tetrahedra round its diagonal
	split := [6][4]int{{0, 1, 3, 7}, {0, 3, 2, 7}, {0, 2, 6, 7},
		{0, 6, 4, 7}, {0, 4, 5, 7}, {0, 5, 1, 7}}
	wide := isoBlock*((ny+isoBlock-1)/isoBlock) + 1
	deep := isoBlock*((nz+isoBlock-1)/isoBlock) + 1
	for n, b := range blocks {
		if values[n] == nil {
			continue
		}
		corner := func(x, y, z int) isoCorner {
			return isoCorner{at: at(b[0]+x, b[1]+y, b[2]+z),
				value: values[n][(x*isoCorners+y)*isoCorners+z],
				index: ((b[0]+x)*wide+b[1]+y)*deep + b[2] + z}
		}
		for x := range isoBlock {
			for y := range isoBlock {
				for z := range isoBlock {
					var cube [8]isoCorner
					crossing := false
					for i := range cube {
						cube[i] = corner(x+i&1, y+i>>1&1, z+i>>2&1)
						if (cube[i].value < 0) != (cube[0].value < 0) {
							crossing = true
						}
					}
					if !crossing {
						continue
					}
					for _, t := range split {
						tetra([4]isoCorner{cube[t[0]], cube[t[1]],
							cube[t[2]], cube[t[3]]})
					}
				}
			}
		}
	}
	return skin
}
