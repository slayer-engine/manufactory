package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// ButtonRadius is half a button's width, in metres.
const ButtonRadius = .016

// The button's mesh: spokes round it, its own lift off the cloth, how high
// the anchor stands, and half the width of the anchor's strokes.
const (
	spokes  = 128
	seated  = .0026
	relief  = .0011
	stroke  = .0006
	rings   = 44
	threads = 48
)

// profile is the button's height at shares of its radius: a dome, a
// groove, and a raised rim rolling back under.
var profile = [][2]float64{
	{0, .0074}, {.25, .0071}, {.50, .0061}, {.70, .0046}, {.80, .0036},
	{.86, .0052}, {.92, .0056}, {.98, .0044}, {1, .0024}, {.92, .0004}, {.55, 0}, {0, 0},
}

// faced is the profile's share of radius and height, t from 0 to 1.
func faced(t float64) (share, height float64) {
	at := t * float64(len(profile)-1)
	k := min(int(at), len(profile)-2)
	f := at - float64(k)
	return profile[k][0] + (profile[k+1][0]-profile[k][0])*f,
		profile[k][1] + (profile[k+1][1]-profile[k][1])*f
}

// anchor is how much of the anchor's relief is at a place on the face, in
// metres from the middle: ring, shank, stock, arms and flukes.
func anchor(x, y float64) float64 {
	line := func(ax, ay, bx, by float64) float64 {
		return beside(maths.V(x, y, 0), maths.V(ax, ay, 0), maths.V(bx, by, 0))
	}
	away := math.Abs(math.Hypot(x, y-.0074) - .0017)
	away = min(away, line(0, .0058, 0, -.0078), line(-.0042, .0036, .0042, .0036))
	if y < -.001 {
		away = min(away, math.Abs(math.Hypot(x, y+.0008)-.0070))
	}
	side := math.Abs(x)
	tip := func(bx, by float64) float64 {
		return beside(maths.V(side, y, 0), maths.V(.0070, -.0010, 0), maths.V(bx, by, 0))
	}
	away = min(away, tip(.0048, -.0030), tip(.0084, -.0040))
	return ease(1.7*stroke, .7*stroke, away)
}

// lathe turns rings of places about an axis: place gives the t'th of them
// at a spoke's angle. The first and last must be on the axis or meet.
func lathe(count int, place func(t, angle float64) maths.Vec, material *thing.Material) (thing.Thing, error) {
	var points []maths.Vec
	var faces [][3]int
	points = append(points, place(0, 0))
	for ring := 1; ring < count; ring++ {
		for k := range spokes {
			points = append(points, place(float64(ring)/float64(count), 2*math.Pi*float64(k)/spokes))
		}
	}
	points = append(points, place(1, 0))
	last := len(points) - 1
	at := func(ring, k int) int { return 1 + (ring-1)*spokes + k%spokes }
	for k := range spokes {
		faces = append(faces, [3]int{0, at(1, k), at(1, k+1)})
		faces = append(faces, [3]int{last, at(count-1, k+1), at(count-1, k)})
		for ring := 1; ring < count-1; ring++ {
			faces = append(faces, [3]int{at(ring, k), at(ring+1, k), at(ring+1, k+1)},
				[3]int{at(ring, k), at(ring+1, k+1), at(ring, k+1)})
		}
	}
	return skinned(points, faces, material)
}

// button is a brass button and the thread that holds it, standing on the
// cloth at a place, out being the way it faces.
func button(at, out maths.Vec, brass, thread *thing.Material) ([]thing.Thing, error) {
	up := maths.YAxis.Sub(out.Scale(out.Y)).Unit()
	right := up.Cross(out)
	stand := func(x, y, z float64) maths.Vec {
		return at.Add(right.Scale(x)).Add(up.Scale(y)).Add(out.Scale(z))
	}
	face, err := lathe(rings, func(t, angle float64) maths.Vec {
		share, height := faced(t)
		sine, cosine := math.Sincos(angle)
		x, y := share*ButtonRadius*cosine, share*ButtonRadius*sine
		if t < .42 {
			height += relief * anchor(x, y)
		}
		return stand(x, y, height+seated)
	}, brass)
	if err != nil {
		return nil, err
	}
	// the thread is wound under the button, so its turns show at the edge
	wound, err := lathe(threads, func(t, angle float64) maths.Vec {
		turn := math.Sin(math.Pi * t)
		wide := .0052 + .0013*turn*turn + .0004*math.Sin(14*angle+40*t)
		sine, cosine := math.Sincos(angle)
		if t == 0 || t == 1 {
			wide = 0
		}
		return stand(wide*cosine, wide*sine, seated+.0003-t*(seated+.0009))
	}, thread)
	return []thing.Thing{face, wound}, err
}
