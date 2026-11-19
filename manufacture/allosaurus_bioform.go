package manufacture

import (
	"fmt"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
	"math"
)

// AllosaurusStudy builds an authored animal. Body skin deforms as one closed
// surface; limb and jaw pieces overlap, so the whole animal is not one mesh.
func AllosaurusStudy(seconds float64, at maths.Subspace) ([]thing.Thing, error) {
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return nil, fmt.Errorf("allosaurus: non-finite time")
	}
	root := maths.NewSubspace(maths.V(seconds*(.56/1.2), 0, 0), maths.Identity, 1).Within(at)
	hide := &thing.Material{Name: "invented neutral hide", Colour: maths.RGB(.24, .26, .18), Gloss: .07, Satin: .48}
	horn := &thing.Material{Name: "invented dark claws", Colour: maths.RGB(.08, .065, .045), Gloss: .12}
	eye := &thing.Material{Name: "eye", Colour: maths.RGB(.012, .01, .008), Gloss: .3}
	skin, err := allosaurusBody(seconds)
	if err != nil {
		return nil, err
	}
	out := []thing.Thing{{Shape: skin, Material: hide, Motion: thing.Still(root)}}
	add := func(centers []maths.Vec, radii [][2]float64, mat *thing.Material, head bool) error {
		var rings [][]maths.Vec
		for i, p := range centers {
			axis := centers[min(i+1, len(centers)-1)].Sub(centers[max(i-1, 0)]).Unit()
			u := axis.Cross(maths.V(0, 0, 1))
			if u.Len() < 1e-9 {
				u = axis.Cross(maths.Up)
			}
			u = u.Unit()
			v := axis.Cross(u).Unit()
			rings = append(rings, sealRing(p, u.Scale(radii[i][0]), v.Scale(radii[i][1]), func(q maths.Vec) maths.Vec {
				if head {
					return allosaurusDeform(q, seconds)
				}
				return q
			}))
		}
		piece, e := sealPiece(rings, mat, root)
		if e != nil {
			return e
		}
		out = append(out, piece)
		return nil
	}
	dot := func(p maths.Vec, r float64, mat *thing.Material) {
		p = allosaurusDeform(p, seconds)
		out = append(out, thing.Thing{Shape: shape.Sphere{Radius: r}, Material: mat, Motion: thing.Still(maths.NewSubspace(p, maths.Identity, 1).Within(root))})
	}
	if err := add([]maths.Vec{maths.V(2.03, 2.10, 0), maths.V(2.42, 2.06, 0), maths.V(2.88, 2.09, 0), maths.V(3.15, 2.17, 0)}, [][2]float64{{.10, .15}, {.14, .19}, {.12, .15}, {.035, .04}}, hide, true); err != nil {
		return nil, err
	}
	for _, side := range []float64{-1, 1} {
		hip, knee, ankle, heel := allosaurusLeg(seconds, side)
		mid := hip.Add(knee.Sub(hip).Scale(.48))
		shin := knee.Add(ankle.Sub(knee).Scale(.52))
		inside := hip.Add(maths.V(-.1, .14, -side*.09))
		if err := add([]maths.Vec{inside, hip, mid, knee, shin, ankle, heel}, [][2]float64{{.28, .25}, {.31, .24}, {.27, .22}, {.155, .14}, {.12, .105}, {.09, .085}, {.10, .09}}, hide, false); err != nil {
			return nil, err
		}
		for toe := -1; toe <= 1; toe++ {
			p := maths.V(heel.X, heel.Y, side*.36+float64(toe)*.13)
			q := p.Add(maths.V(.43, 0, float64(toe)*.06))
			tip := q.Add(maths.V(.16, -.025, float64(toe)*.02))
			if err := add([]maths.Vec{p, p.Add(q.Sub(p).Scale(.5)), q}, [][2]float64{{.095, .085}, {.07, .06}, {.045, .04}}, hide, false); err != nil {
				return nil, err
			}
			if err := add([]maths.Vec{q, tip}, [][2]float64{{.045, .04}, {.006, .006}}, horn, false); err != nil {
				return nil, err
			}
		}
		sh := maths.V(1, 1.75, side*.38)
		el := maths.V(.93, 1.40, side*.48)
		wr := maths.V(1.16, 1.22, side*.44)
		if err := add([]maths.Vec{sh, el, wr}, [][2]float64{{.15, .13}, {.10, .09}, {.065, .055}}, hide, false); err != nil {
			return nil, err
		}
		for finger := -1; finger <= 1; finger++ {
			p := wr.Add(maths.V(0, float64(finger)*.065, 0))
			q := p.Add(maths.V(.20, -.11, -side*.025))
			if err := add([]maths.Vec{p, q, q.Add(maths.V(.07, -.07, 0))}, [][2]float64{{.04, .04}, {.022, .022}, {.006, .006}}, horn, false); err != nil {
				return nil, err
			}
		}
		dot(maths.V(2.25, 2.48, side*.255), .04, eye)
		if err := add([]maths.Vec{maths.V(2.16, 2.57, side*.22), maths.V(2.26, 2.69, side*.22)}, [][2]float64{{.075, .065}, {.012, .012}}, hide, true); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// The tail bends laterally and head pitches relative to the trunk. These are
// invented controls, not inferred joint ranges or biological kinematics.
func allosaurusDeform(p maths.Vec, seconds float64) maths.Vec {
	s := math.Sin(math.Pi * seconds)
	if p.X < -.4 {
		w := math.Min(1, (-.4-p.X)/3.8)
		p.Z += .32 * s * w * w
	}
	if p.X > 1.0 {
		w := math.Min(1, (p.X-1)/1.2)
		a := .07 * s * w
		dx, dy := p.X-1, p.Y-1.95
		p.X = 1 + dx*math.Cos(a) - dy*math.Sin(a)
		p.Y = 1.95 + dx*math.Sin(a) + dy*math.Cos(a)
	}
	return p
}
func allosaurusBody(seconds float64) (*mesh.Mesh, error) {
	table := [][4]float64{{-4.2, 1.56, .02, .02}, {-3.7, 1.61, .09, .08}, {-3, 1.66, .20, .15}, {-2.2, 1.72, .33, .25}, {-1.5, 1.79, .47, .34}, {-.8, 1.85, .60, .45}, {-.2, 1.88, .67, .49}, {.5, 1.91, .63, .47}, {1.05, 1.95, .49, .38}, {1.4, 2.06, .33, .26}, {1.75, 2.23, .26, .22}, {2.05, 2.34, .29, .23}, {2.30, 2.39, .39, .26}, {2.65, 2.37, .35, .25}, {2.95, 2.30, .26, .19}, {3.18, 2.25, .10, .10}, {3.2, 2.24, .02, .02}}
	const around = 32
	var rest, posed []maths.Vec
	var tri [][3]int
	for i := 0; i < len(table)-1; i++ {
		for k := 0; k < 4; k++ {
			t := float64(k) / 4
			a, b := table[i], table[i+1]
			x := a[0] + (b[0]-a[0])*t
			y := a[1] + (b[1]-a[1])*t
			ry := alfaHermite(table[max(i-1, 0)][2], a[2], b[2], table[min(i+2, len(table)-1)][2], t)
			rz := alfaHermite(table[max(i-1, 0)][3], a[3], b[3], table[min(i+2, len(table)-1)][3], t)
			for j := 0; j < around; j++ {
				theta := 2 * math.Pi * float64(j) / around
				p := maths.V(x, y+ry*math.Cos(theta), rz*math.Sin(theta))
				rest = append(rest, p)
				posed = append(posed, allosaurusDeform(p, seconds))
			}
		}
	}
	end := table[len(table)-1]
	for j := 0; j < around; j++ {
		theta := 2 * math.Pi * float64(j) / around
		p := maths.V(end[0], end[1]+end[2]*math.Cos(theta), end[3]*math.Sin(theta))
		rest = append(rest, p)
		posed = append(posed, allosaurusDeform(p, seconds))
	}
	rows := len(rest) / around
	for i := 0; i < rows-1; i++ {
		for j := 0; j < around; j++ {
			a := i*around + j
			b := i*around + (j+1)%around
			c := b + around
			d := a + around
			tri = append(tri, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	for _, row := range []int{0, rows - 1} {
		x, y := table[0][0], table[0][1]
		if row > 0 {
			x, y = end[0], end[1]
		}
		p := maths.V(x, y, 0)
		n := len(rest)
		rest = append(rest, p)
		posed = append(posed, allosaurusDeform(p, seconds))
		for j := 0; j < around; j++ {
			k := (j + 1) % around
			if row == 0 {
				tri = append(tri, [3]int{n, k, j})
			} else {
				tri = append(tri, [3]int{n, row*around + j, row*around + k})
			}
		}
	}
	v := 0.0
	for _, f := range tri {
		v += posed[f[0]].Dot(posed[f[1]].Cross(posed[f[2]]))
	}
	if v < 0 {
		for i := range tri {
			tri[i][1], tri[i][2] = tri[i][2], tri[i][1]
		}
	}
	return mesh.NewWithRestPoints(posed, rest, tri, sealSmoothNormals(posed, tri), true)
}
func allosaurusLeg(seconds, side float64) (maths.Vec, maths.Vec, maths.Vec, maths.Vec) {
	phase := math.Mod(seconds/2, 1)
	if phase < 0 {
		phase++
	}
	if side > 0 {
		phase = math.Mod(phase+.5, 1)
	}
	x, lift := 0.0, 0.0
	if phase < .6 {
		x = .28 - .56*phase/.6
	} else {
		u := (phase - .6) / .4
		x = -.28 + .56*u
		lift = .20 * math.Sin(math.Pi*u)
	}
	hip := maths.V(0, 1.65, side*.36)
	ankle := maths.V(x, .40+lift, side*.36)
	heel := maths.V(x, .095+lift, side*.36)
	dx, dy := ankle.X-hip.X, ankle.Y-hip.Y
	d := math.Hypot(dx, dy)
	upper, lower := .88, .73
	a := (upper*upper - lower*lower + d*d) / (2 * d)
	h := math.Sqrt(math.Max(0, upper*upper-a*a))
	knee := maths.V(hip.X+a*dx/d-h*dy/d, hip.Y+a*dy/d+h*dx/d, hip.Z)
	return hip, knee, ankle, heel
}
