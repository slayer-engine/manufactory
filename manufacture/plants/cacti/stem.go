// Package cacti makes the physical parts shared by columnar cacti.
package cacti

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// Stem is a pleated column with an optional quarter-circle bend, an upright
// run and a rounded cap. Dimensions are in metres. Curve, Cap and the number
// of sides supplied to Skin must be positive, and sides must be at least 3.
type Stem struct {
	Run, Radius, Bend, Depth float64
	Ribs, Curve, Cap         int
}

type station struct {
	at, along maths.Vec
	radius    float64
}

func (stem Stem) stations() []station {
	var rows []station
	if stem.Bend > 0 {
		for index := 0; index <= stem.Curve; index++ {
			angle := math.Pi * .5 * float64(index) / float64(stem.Curve)
			sine, cosine := math.Sincos(angle)
			at := maths.V(stem.Bend*sine, stem.Bend*(1-cosine), 0)
			rows = append(rows, station{at: at, along: maths.V(cosine, sine, 0), radius: stem.Radius})
		}
	} else {
		rows = append(rows, station{along: maths.YAxis, radius: stem.Radius})
	}
	shoulder := maths.V(stem.Bend, stem.Bend+stem.Run, 0)
	rows = append(rows, station{at: shoulder, along: maths.YAxis, radius: stem.Radius})
	for index := 1; index <= stem.Cap; index++ {
		angle := math.Pi * .5 * float64(index) / float64(stem.Cap)
		sine, cosine := math.Sincos(angle)
		if index == stem.Cap {
			sine, cosine = 1, 0
		}
		rows = append(rows, station{at: shoulder.Add(maths.YAxis.Scale(stem.Radius * sine)), along: maths.YAxis, radius: stem.Radius * cosine})
	}
	return rows
}

func (stem Stem) ring(row station, sides int) []maths.Vec {
	side := maths.V(row.along.Y, -row.along.X, 0)
	ring := make([]maths.Vec, sides)
	for index := range sides {
		angle := 2 * math.Pi * float64(index) / float64(sides)
		sine, cosine := math.Sincos(angle)
		rib := 1 - stem.Depth + stem.Depth*math.Cos(float64(stem.Ribs)*angle)
		radial := side.Scale(cosine).Sub(maths.ZAxis.Scale(sine))
		ring[index] = row.at.Add(radial.Scale(row.radius * rib))
	}
	return ring
}

// Skin sends a closed column to the caller's mesh builder. It emits a
// triangle for each base and tip face and a quad for each intervening panel.
func (stem Stem) Skin(sides int, triangle func(maths.Vec, maths.Vec, maths.Vec), quad func(maths.Vec, maths.Vec, maths.Vec, maths.Vec)) {
	rows := stem.stations()
	previous := stem.ring(rows[0], sides)
	for index := range sides {
		next := (index + 1) % sides
		triangle(rows[0].at, previous[next], previous[index])
	}
	for _, row := range rows[1:] {
		current := stem.ring(row, sides)
		for index := range previous {
			next := (index + 1) % len(previous)
			if row.radius == 0 {
				triangle(previous[index], previous[next], row.at)
			} else {
				quad(previous[index], previous[next], current[next], current[index])
			}
		}
		previous = current
	}
}

// Bounds includes the extent of spine tips, including when they are not drawn.
func (stem Stem) Bounds(spineLength float64) maths.Box {
	radius := stem.Radius + spineLength
	bottom := 0.0
	if stem.Bend > 0 {
		bottom = -radius
	}
	return maths.SegmentBox(maths.V(-radius, bottom, -radius), maths.V(stem.Bend+radius, stem.Bend+stem.Run+radius, radius), 0)
}
