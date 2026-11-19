package harborseal

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// Second is an independent section-table reconstruction, with flippers
// expressed as localized extensions of a single closed indexed skin.
func Second(yaw float64) (*mesh.Mesh, error) {
	if math.IsNaN(yaw) || math.IsInf(yaw, 0) || math.Abs(yaw) > math.Pi/2 {
		return nil, fmt.Errorf("second seal: invalid yaw")
	}
	const rings, sides = 96, 48
	type section struct{ x, vertical, wide, up float64 }
	// Positions and cross sections are designed proportions, in metres.
	profile := []section{{0, 0, 0, 0}, {.035, .055, .08, 0}, {.12, .12, .15, 0}, {.25, .23, .25, 0}, {.40, .30, .32, 0}, {.57, .31, .32, 0}, {.70, .28, .27, .01}, {.78, .235, .22, .025}, {.86, .19, .175, .035}, {.93, .14, .135, .03}, {.98, .095, .10, .015}, {1, 0, 0, .012}}
	dims := func(u float64) (float64, float64, float64) {
		for i := 1; i < len(profile); i++ {
			a, b := profile[i-1], profile[i]
			if u <= b.x {
				t := (u - a.x) / (b.x - a.x)
				t = t * t * (3 - 2*t)
				return a.vertical + (b.vertical-a.vertical)*t, a.wide + (b.wide-a.wide)*t, a.up + (b.up-a.up)*t
			}
		}
		return 0, 0, 0
	}
	build := func(bend float64) []maths.Vec {
		centres := make([]maths.Vec, rings+1)
		theta := make([]float64, rings+1)
		centres[rings] = maths.V(.9, 0, 0)
		turn := func(u float64) float64 { p := math.Max(0, math.Min(1, (.79-u)/.79)); return bend * p * p * (3 - 2*p) }
		for i := rings - 1; i >= 0; i-- {
			t := turn((float64(i) + .5) / rings)
			centres[i] = centres[i+1].Add(maths.V(-1.8/rings*math.Cos(t), 0, 1.8/rings*math.Sin(t)))
		}
		for i := range theta {
			theta[i] = turn(float64(i) / rings)
		}
		out := make([]maths.Vec, 0, 2+(rings-1)*sides)
		out = append(out, centres[0])
		for i := 1; i < rings; i++ {
			u := float64(i) / rings
			h, w, up := dims(u)
			// Angular concentration at either flank, longitudinal concentration
			// at the shoulder and the rear, creates fins in the closed shell.
			fore := math.Exp(-math.Pow((u-.69)/.085, 2))
			hind := math.Exp(-math.Pow((u-.09)/.065, 2))
			for j := 0; j < sides; j++ {
				a := 2 * math.Pi * float64(j) / sides
				cs, sn := math.Cos(a), math.Sin(a)
				flank := math.Pow(math.Abs(cs), 14)
				z := cs * (w + .25*fore*flank + .22*hind*flank)
				y := up + sn*h*(1-.75*fore*flank-.70*hind*flank)
				out = append(out, centres[i].Add(maths.V(math.Sin(theta[i])*z, y, math.Cos(theta[i])*z)))
			}
		}
		return append(out, centres[rings].Add(maths.V(0, .012, 0)))
	}
	points, rest := build(yaw), build(0)
	faces := make([][3]int, 0, 2*rings*sides)
	for j := 0; j < sides; j++ {
		faces = append(faces, [3]int{0, 1 + j, 1 + (j+1)%sides})
	}
	for i := 0; i < rings-2; i++ {
		for j := 0; j < sides; j++ {
			a := 1 + i*sides + j
			b := 1 + i*sides + (j+1)%sides
			faces = append(faces, [3]int{a, a + sides, b}, [3]int{b, a + sides, b + sides})
		}
	}
	end := len(points) - 1
	for j := 0; j < sides; j++ {
		faces = append(faces, [3]int{end - sides + (j+1)%sides, end - sides + j, end})
	}
	normals := make([]maths.Vec, len(points))
	for _, f := range faces {
		n := points[f[1]].Sub(points[f[0]]).Cross(points[f[2]].Sub(points[f[0]]))
		for _, k := range f {
			normals[k] = normals[k].Add(n)
		}
	}
	return mesh.NewWithRestPoints(points, rest, faces, normals, true)
}
