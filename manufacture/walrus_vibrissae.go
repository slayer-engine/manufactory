package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

// The follicles of the muzzle pad sit in rows on a lattice, in the pad's
// own height and width, a stout bristle to each. "There can be 400 to 700
// vibrissae in 13 to 15 rows" (Kastelein, Stevens and Mosterd 1990,
// Aquatic Mammals, as quoted on Wikipedia's Walrus page): fourteen rows of
// twenty a side is 560 sites, of which those on the hide grow a bristle.
// The spacings are chosen to fill the pad.
const (
	// walrusFollicleRows is the number of rows down the pad.
	walrusFollicleRows = 14
	// walrusFollicleColumns is the number of follicles in a row.
	walrusFollicleColumns = 20
	// walrusFollicleTop is the height of the top row.
	walrusFollicleTop = .27
	// walrusFollicleRowStep is the distance between rows.
	walrusFollicleRowStep = .0158
	// walrusFollicleColumnStep is the distance between follicles in a row.
	walrusFollicleColumnStep = .0085
	// walrusFollicleInner is how far from the middle the first column sits.
	walrusFollicleInner = .012
	// walrusStrandSegments is the straight pieces in each bristle and
	// walrusStrandSides the flat faces round it.
	walrusStrandSegments = 6
	walrusStrandSides    = 6
	// walrusStrandRadius is the radius a bristle has at its base.
	walrusStrandRadius = .0016
)

// walrusFollicle is the height and the signed depth of the follicle at a
// row and column on one side of the pad. Odd rows are shifted half a step.
func walrusFollicle(row, column int, side float64) (y, z float64) {
	shift := .5 * float64(row%2)
	z = walrusFollicleInner + (float64(column)+shift)*walrusFollicleColumnStep
	return walrusFollicleTop - float64(row)*walrusFollicleRowStep, side * z
}

// walrusFollicleDistance is how far, across the pad, the point at height y
// and depth z lies from the nearest follicle.
func walrusFollicleDistance(y, z float64) float64 {
	row := math.Round((walrusFollicleTop - y) / walrusFollicleRowStep)
	row = math.Max(0, math.Min(walrusFollicleRows-1, row))
	shift := .5 * math.Mod(row, 2)
	column := math.Round((math.Abs(z)-walrusFollicleInner)/walrusFollicleColumnStep - shift)
	column = math.Max(0, math.Min(walrusFollicleColumns-1, column))
	nearY := walrusFollicleTop - row*walrusFollicleRowStep
	nearZ := walrusFollicleInner + (column+shift)*walrusFollicleColumnStep
	return math.Hypot(y-nearY, math.Abs(z)-nearZ)
}

// walrusAddStrand adds one closed six-sided bristle to the mesh being
// built. It starts a little below the hide, flares at its base, tapers and
// droops under its own weight.
func walrusAddStrand(vs []maths.Vec, fs [][3]int, root, grow maths.Vec, length float64,
	skin func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	const (
		buried       = .004
		droop        = .35
		thin, flare  = .35, 1.25
		sides, steps = walrusStrandSides, walrusStrandSegments
	)
	up := maths.V(0, 1, 0)
	across := up.Sub(grow.Scale(up.Dot(grow))).Unit()
	around := grow.Cross(across)
	first := len(vs)
	start := root.Sub(grow.Scale(buried))
	for i := 0; i <= steps; i++ {
		t := float64(i) / steps
		centre := start.Add(grow.Scale(length * t)).Add(maths.V(0, -droop*length*t*t, 0))
		radius := walrusStrandRadius * (thin + flare*(1-t)*(1-t))
		for j := 0; j < sides; j++ {
			angle := 2 * math.Pi * float64(j) / sides
			offset := across.Scale(radius * math.Cos(angle)).Add(around.Scale(radius * math.Sin(angle)))
			vs = append(vs, skin(centre.Add(offset)))
		}
	}
	for i := 0; i < steps; i++ {
		for j := 0; j < sides; j++ {
			a := first + i*sides + j
			b := first + i*sides + (j+1)%sides
			c := first + (i+1)*sides + (j+1)%sides
			d := first + (i+1)*sides + j
			fs = append(fs, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	rootMiddle := len(vs)
	vs = append(vs, skin(start))
	tipMiddle := len(vs)
	vs = append(vs, skin(start.Add(grow.Scale(length)).Add(maths.V(0, -droop*length, 0))))
	for j := 0; j < sides; j++ {
		k := (j + 1) % sides
		fs = append(fs, [3]int{rootMiddle, first + k, first + j},
			[3]int{tipMiddle, first + steps*sides + j, first + steps*sides + k})
	}
	return vs, fs
}

// walrusVibrissae is every bristle of one muzzle pad as one mesh: a stout
// strand rooted in each follicle on the lattice, found on the hide itself,
// growing forward and a little outward along the hide's own normal. The
// strands move with the head by skin.
func walrusVibrissae(side float64, field func(maths.Vec) float64,
	skin func(maths.Vec) maths.Vec) (*shape.Mesh, error) {
	const (
		shortest, spread  = .055, .06
		forward, sideways = .9, .5
		lower, padWidth   = .25, .22
	)
	var vs []maths.Vec
	var fs [][3]int
	for row := 0; row < walrusFollicleRows; row++ {
		for column := 0; column < walrusFollicleColumns; column++ {
			y, z := walrusFollicle(row, column, side)
			x, ok := walrusSurfaceX(field, y, z)
			if !ok {
				continue
			}
			root := maths.V(x, y, z)
			ahead := walrusFrame.axis.Scale(forward)
			grow := walrusGradient(field, root).Add(ahead).
				Add(maths.V(0, -lower, side*sideways*math.Abs(z)/padWidth)).Unit()
			length := shortest + spread*walrusHash(row, column, int(side), 5)
			vs, fs = walrusAddStrand(vs, fs, root, grow, length, skin)
		}
	}
	return shape.NewMesh(vs, fs, nil, false)
}
