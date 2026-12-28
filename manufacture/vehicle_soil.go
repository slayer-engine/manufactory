package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Soil is what a potted thing stands in: a round bed of crumbs of three sizes,
// with chips of bark and a few white grains in it, and nowhere flat. Its place
// is the middle of its top, which is where a plant's own nought goes.

// How soil lies, in metres; picked by eye of potting soil that was watered a
// day ago.
const (
	soilCell   = .0028 // from one corner of the skin to the next
	soilRolls  = .0045 // how high its broad unevenness is
	soilRoll   = 9.    // rolls to a metre
	soilStands = .42   // how high a crumb stands, of its size
	soilSinks  = .0040 // how far the whole is let down, so its mean is nought
	soilRound  = .60   // of a crumb's cell is crumb
	soilRings  = 220   // the most rings one may be cut into
)

// soilCrumbs are the sizes of its crumbs, big to small.
var soilCrumbs = [3]float64{.017, .0075, .0036}

// soilColour is damp potting soil, for a part that says no colour.
var soilColour = [3]float64{.034, .021, .013}

// checkSoil reads size as the bed's radius and how deep it goes.
func (spec vehiclePartSpec) checkSoil() (maths.Box, error) {
	wide, deep := spec.Size[0], spec.Size[1]
	if !vehicleDims(wide, deep) || wide < .02 || wide > soilRings*soilCell ||
		deep > 2 {
		return maths.Box{}, fmt.Errorf("soil requires size [radius, depth, 0], "+
			"its radius from 0.02 to %.2f and its depth to 2", soilRings*soilCell)
	}
	high := soilRolls + soilCrumbs[0]*soilStands
	return maths.NewBox(maths.V(-wide, -deep, -wide),
		maths.V(wide, high, wide)), nil
}

// soilAt is how high the soil stands at a place.
func soilAt(seed uint64, x, z float64) float64 {
	high := soilRolls * noise.Fractal(seed, x*soilRoll, 0, z*soilRoll, 2)
	crumb := 0.0
	for i, size := range soilCrumbs {
		near := noise.Cellular(seed+uint64(i)+1, x/size, 0, z/size).First
		over := max(0, 1-near*near/(soilRound*soilRound))
		crumb = max(crumb, soilStands*size*math.Sqrt(over))
	}
	return high + crumb - soilSinks
}

// soilPlace is the corner of a ring and a side.
func (spec vehiclePartSpec) soilPlace(ring, rings, side, sides int) maths.Vec {
	out := spec.Size[0] * float64(ring) / float64(rings)
	sin, cos := math.Sincos(2 * math.Pi * float64(side) / float64(sides))
	x, z := out*cos, out*sin
	return maths.V(x, soilAt(spec.Seed, x, z), z)
}

// soil draws the bed: its uneven top and a plain side down to its foot.
func (spec vehiclePartSpec) soil(b *showcaseBuild) error {
	wide := spec.Size[0]
	rings := int(math.Ceil(wide / soilCell))
	sides := 3 * rings
	corners := []maths.Vec{spec.soilPlace(0, rings, 0, sides)}
	for ring := 1; ring <= rings; ring++ {
		for side := range sides {
			corners = append(corners, spec.soilPlace(ring, rings, side, sides))
		}
	}
	for side := range sides {
		rim := corners[1+(rings-1)*sides+side]
		corners = append(corners, maths.V(rim.X, -spec.Size[1], rim.Z))
	}
	skin, err := mesh.New(corners, soilFaces(rings+1, sides),
		geometry.SmoothNormals(corners, soilFaces(rings+1, sides)), true)
	if err != nil {
		return fmt.Errorf("soil: %w", err)
	}
	colour := soilColour
	if spec.Colour != nil {
		colour = *spec.Colour
	}
	look := thing.Material{Name: "potting soil", Colour: maths.RGB(colour[0],
		colour[1], colour[2])}
	look.Texture = soilPaint{base: look.Colour, seed: spec.Seed}
	b.object.native = append(b.object.native, thing.Thing{Shape: skin,
		Motion: thing.Still(maths.Local()), Material: &look})
	return nil
}

// soilFaces sews a middle corner and rings of corners round it, each facing up
// and then out.
func soilFaces(rings, sides int) [][3]int {
	var faces [][3]int
	for side := range sides {
		next := (side + 1) % sides
		faces = append(faces, [3]int{0, 1 + next, 1 + side})
		for ring := range rings - 1 {
			low, high := 1+ring*sides, 1+(ring+1)*sides
			faces = append(faces, [3]int{low + side, low + next, high + side},
				[3]int{low + next, high + next, high + side})
		}
	}
	return faces
}

// soilPaint colours soil: darker where it is low and damp, with bark chips and
// a few white grains among the crumbs.
type soilPaint struct {
	base maths.Light
	seed uint64
}

// What is in soil besides soil; picked.
const (
	soilChip      = .011 // metres from one chip of bark to the next
	soilChips     = .16  // of those places have one
	soilGrain     = .0062
	soilGrains    = .035
	soilGrainPale = .42 // the white grains' grey
	soilVaries    = .55 // how much lighter or darker its crumbs are
)

// At is the soil's colour at a place, seen from no distance.
func (paint soilPaint) At(point maths.Vec) maths.Light {
	return paint.Within(point, 0)
}

// Within is the colour under a pixel footprint metres wide.
func (paint soilPaint) Within(point maths.Vec, footprint float64) maths.Light {
	patch := noise.Fractal(paint.seed+7, point.X*140, 0, point.Z*140, 3)
	low := min(max(point.Y/soilCrumbs[0]/soilStands+.8, .45), 1.25)
	colour := paint.base.Scale((1 + soilVaries*patch) * low)
	if footprint > soilChip {
		return colour
	}
	chip := noise.Cellular(paint.seed+8, point.X/soilChip, 0,
		point.Z/(soilChip*.55))
	if chip.First < .33 && noise.Fractal(paint.seed+9, point.X*31, 0,
		point.Z*31, 1) > .5-soilChips*2 {
		return paint.base.Scale(2.1).Add(maths.RGB(.030, .012, .004))
	}
	grain := noise.Cellular(paint.seed+10, point.X/soilGrain, 0,
		point.Z/soilGrain)
	if grain.First < .30 && noise.Fractal(paint.seed+11, point.X*83, 0,
		point.Z*83, 1) > .5-soilGrains*3 {
		return maths.Grey(soilGrainPale)
	}
	return colour
}
