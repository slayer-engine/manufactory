package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A rod is bent along a line that was drawn on one view of a body, and lies on
// the skin under it: the frame of a screen, or a rail round a hatch. A traced
// strip is cut from the skin, and comes to nothing where the skin turns edge on
// to who looks; a rod goes on.

// How a rod is drawn, picked by eye.
const (
	rodSides  = 14
	rodSmooth = 3 // places to each side that its depth is evened over
)

// rodded is a rod along the outline's line.
func (made bentSkin) rodded(one vehicleTrace) shell {
	points, closed := one.finely()
	cut := one.cutter().over(made.surface)
	var line, up []maths.Vec
	for _, p := range points {
		at, out, found := made.under(cut, p)
		if !found {
			continue
		}
		line, up = append(line, at.Add(out.Scale(one.Out))), append(up, out)
	}
	if len(line) < 2 {
		return shell{}
	}
	line = evened(line, cut.toward, closed)
	if closed {
		// it goes a little past where it began, so that no two of its ends are in
		// one place
		line = append(line, line[0], line[0].Add(line[1]).Scale(.5))
		up = append(up, up[0], up[0])
	}
	var out shell
	out.pipe(line, up, rodSides, func(float64) (float64, float64) { return one.Rod, one.Rod })
	return out
}

// under is the place on the skin that a point of the view lies over, nearest who
// looks, and the way out of the skin there.
func (made bentSkin) under(cut viewCut, p [2]float64) (at, out maths.Vec, found bool) {
	nearest := cut.nearest
	for i, one := range made.surface {
		a, b, c := cut.flat(one[0]), cut.flat(one[1]), cut.flat(one[2])
		area := (b[0]-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(b[1]-a[1])
		if math.Abs(area) < 1e-14 {
			continue
		}
		v := ((p[0]-a[0])*(c[1]-a[1]) - (c[0]-a[0])*(p[1]-a[1])) / area
		w := ((b[0]-a[0])*(p[1]-a[1]) - (p[0]-a[0])*(b[1]-a[1])) / area
		if v < 0 || w < 0 || v+w > 1 {
			continue
		}
		place := one[0].Scale(1 - v - w).Add(one[1].Scale(v)).Add(one[2].Scale(w))
		if deep := place.Dot(cut.toward); deep > nearest {
			n := made.corners[i]
			nearest, at, found = deep, place, true
			out = n[0].Scale(1 - v - w).Add(n[1].Scale(v)).Add(n[2].Scale(w)).Unit()
		}
	}
	return at, out, found
}

// evened is a line with its depth toward who looks averaged along it, for the
// skin under it is of flat pieces.
func evened(line []maths.Vec, toward maths.Vec, closed bool) []maths.Vec {
	smooth := make([]maths.Vec, len(line))
	for i := range line {
		sum, count := 0.0, 0.0
		for k := i - rodSmooth; k <= i+rodSmooth; k++ {
			at := k
			if closed {
				at = (k + len(line)) % len(line)
			}
			if at < 0 || at >= len(line) {
				continue
			}
			sum, count = sum+line[at].Dot(toward), count+1
		}
		smooth[i] = line[i].Add(toward.Scale(sum/count - line[i].Dot(toward)))
	}
	return smooth
}
