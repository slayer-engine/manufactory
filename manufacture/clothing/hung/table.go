package hung

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// loops are where a chain laid on a table goes, in metres on its top: x aside
// and z ahead, from the middle of the two places that hold it. It goes out to
// one side, round in a loop that crosses itself, by in front of the glasses,
// and back to the other arm. Picked by eye.
var loops = [][2]float64{{.118, .024}, {.160, .070}, {.176, .126}, {.156, .180}, {.104, .204}, {.058, .178}, {.074, .138},
	{.124, .142}, {.150, .196}, {.110, .244}, {.036, .238}, {-.030, .196}, {-.088, .200}, {-.134, .158}, {-.116, .094},
	{-.146, .036}, {-.112, -.020}}

// How a chain lies on a table, in metres where it is not said. All picked.
const (
	loopStep  = .002 // from one place on the string to the next
	loopSteep = .42  // how much it may climb for each metre it goes
	loopApart = .024 // places nearer than this along it are the one strand
	loopTries = 24
	loopTurn  = .30 // radians a heart may be turned as it lies, either way
	heartDeep = .43 // how high a tipped heart's middle is, as a share of its width
)

// LaidParts is a chain on a table at nought, with nobody in it, held by its
// two ends: in loose loops, over itself where it crosses.
func LaidParts(row *Chain, ends [2]End) []Part {
	rings, tops := row.ringed(ends)
	return append(rings, row.strung(row.loose(tops), row.lying)...)
}

// loose is the string on the table: the loops, made larger or smaller until
// they are as long as it is.
func (row *Chain) loose(tops [2]maths.Vec) []maths.Vec {
	const steps, smallest, largest = 16, .5, 1.6
	middle := tops[0].Add(tops[1]).Scale(.5)
	aside := tops[0].Sub(tops[1])
	aside.Y = 0
	aside = aside.Unit()
	ahead := aside.Cross(maths.YAxis)
	flat := func(at maths.Vec) maths.Vec { return maths.V(at.X, 0, at.Z) }
	laid := func(size float64) *run {
		// the glasses are in the middle, and the loops grow from there
		const heart = .085
		line := []maths.Vec{flat(tops[0])}
		for _, one := range loops {
			line = append(line, flat(middle).Add(aside.Scale(size*one[0])).Add(ahead.Scale(heart+size*(one[1]-heart))))
		}
		return newRun(solid.Curved(append(line, flat(tops[1])), steps))
	}
	from, to := smallest, largest
	for range loopTries {
		if size := (from + to) / 2; laid(size).whole < row.Long*millimetre {
			from = size
		} else {
			to = size
		}
	}
	along := laid(from)
	path := make([]maths.Vec, int(along.whole/loopStep)+1)
	for k := range path {
		path[k], _ = along.at(along.whole * float64(k) / float64(len(path)-1))
	}
	row.over(path, tops)
	return path
}

// over lifts a string off the table by what it is strung with, and over
// itself wherever it comes back to where it has been.
func (row *Chain) over(path []maths.Vec, tops [2]maths.Vec) {
	thick := row.Pearl.Wide * millimetre / 2
	last := len(path) - 1
	for k := range path {
		path[k].Y = thick
	}
	path[0], path[last] = tops[0], tops[1]
	climb := func() {
		for k := 1; k <= last; k++ {
			path[k].Y = max(path[k].Y, path[k-1].Y-loopSteep*loopStep)
		}
		for k := last - 1; k >= 0; k-- {
			path[k].Y = max(path[k].Y, path[k+1].Y-loopSteep*loopStep)
		}
	}
	climb()
	apart := int(loopApart / loopStep)
	for k := range path {
		for before := range max(k-apart, 0) {
			far := math.Hypot(path[k].X-path[before].X, path[k].Z-path[before].Z)
			if far < 2*thick {
				path[k].Y = max(path[k].Y, path[before].Y+math.Sqrt(4*thick*thick-far*far))
			}
		}
	}
	climb()
}

// lying is a heart on its back on the table, turned a little on the string.
func (row *Chain) lying(at, way maths.Vec, _ float64, number int) maths.Subspace {
	at.Y = max(at.Y, heartDeep*row.Hearts.Wide*millimetre)
	side := way.Cross(maths.YAxis).Unit()
	face := side.Cross(way).Unit()
	sine, cosine := math.Sincos(loopTurn * (2*math.Mod(float64(number)*golden+.37, 1) - 1))
	turned := maths.Orientation{X: side.Scale(cosine).Sub(face.Scale(sine)), Y: way, Z: face.Scale(cosine).Add(side.Scale(sine))}
	return maths.NewSubspace(at, turned, 1)
}

// Laid is a chain of the wardrobe on a table, held by glasses that lie there,
// to draw.
func Laid(name string, ends [2]End) ([]thing.Thing, error) {
	row, err := Named(name)
	if err != nil {
		return nil, err
	}
	if row.Chain == nil {
		return nil, fmt.Errorf("%w: %s is no chain for glasses", ErrHung, name)
	}
	return drawn(name, LaidParts(row.Chain, ends))
}
