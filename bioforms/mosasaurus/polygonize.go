package mosasaurus

import "github.com/janearc/slayer/maths"

// polygonizeMosasaurField is generic marching-tetrahedra infrastructure, adapted for a 12 m domain.
func polygonizeMosasaurField(field func(maths.Vec) float64, step float64, nx, ny, nz int) implicitSurface {
	coord := func(i, j, k int) maths.Vec {
		z0 := -2.55
		if step == .10 {
			z0 = -2.5
		}
		return maths.V(-7.4+float64(i)*step, -2.85+float64(j)*step, z0+float64(k)*step)
	}
	id := func(i, j, k int) int { return i + nx*(j+ny*k) }
	vals := make([]float64, nx*ny*nz)
	xyz := make([]maths.Vec, len(vals))
	for k := 0; k < nz; k++ {
		for j := 0; j < ny; j++ {
			for i := 0; i < nx; i++ {
				v := id(i, j, k)
				xyz[v] = coord(i, j, k)
				vals[v] = field(xyz[v])
			}
		}
	}
	out := implicitSurface{}
	edges := make(map[uint64]int)
	cut := func(a, b int) int {
		if a > b {
			a, b = b, a
		}
		key := uint64(a)<<32 | uint64(b)
		if i, ok := edges[key]; ok {
			return i
		}
		t := vals[a] / (vals[a] - vals[b])
		p := xyz[a].Add(xyz[b].Sub(xyz[a]).Scale(t))
		i := len(out.points)
		out.points = append(out.points, p)
		edges[key] = i
		return i
	}
	add := func(a, b, c int, away maths.Vec) {
		p, q, r := out.points[a], out.points[b], out.points[c]
		if q.Sub(p).Cross(r.Sub(p)).Dot(away) < 0 {
			b, c = c, b
		}
		out.faces = append(out.faces, [3]int{a, b, c})
	}
	tets := [6][4]int{{0, 1, 3, 7}, {0, 3, 2, 7}, {0, 2, 6, 7}, {0, 6, 4, 7}, {0, 4, 5, 7}, {0, 5, 1, 7}}
	for k := 0; k < nz-1; k++ {
		for j := 0; j < ny-1; j++ {
			for i := 0; i < nx-1; i++ {
				corners := [8]int{id(i, j, k), id(i+1, j, k), id(i, j+1, k), id(i+1, j+1, k), id(i, j, k+1), id(i+1, j, k+1), id(i, j+1, k+1), id(i+1, j+1, k+1)}
				for _, tet := range tets {
					inside := make([]int, 0, 4)
					outside := make([]int, 0, 4)
					for _, t := range tet {
						v := corners[t]
						if vals[v] < 0 {
							inside = append(inside, v)
						} else {
							outside = append(outside, v)
						}
					}
					if len(inside) == 0 || len(inside) == 4 {
						continue
					}
					incentre, outcentre := maths.Vec{}, maths.Vec{}
					for _, v := range inside {
						incentre = incentre.Add(xyz[v])
					}
					for _, v := range outside {
						outcentre = outcentre.Add(xyz[v])
					}
					away := outcentre.Scale(1 / float64(len(outside))).Sub(incentre.Scale(1 / float64(len(inside))))
					if len(inside) == 1 {
						a := inside[0]
						add(cut(a, outside[0]), cut(a, outside[1]), cut(a, outside[2]), away)
					} else if len(inside) == 3 {
						a := outside[0]
						add(cut(a, inside[0]), cut(a, inside[1]), cut(a, inside[2]), away)
					} else {
						a, b := inside[0], inside[1]
						c, d := outside[0], outside[1]
						ac, ad, bc, bd := cut(a, c), cut(a, d), cut(b, c), cut(b, d)
						add(ac, bc, bd, away)
						add(ac, bd, ad, away)
					}
				}
			}
		}
	}
	return out
}
