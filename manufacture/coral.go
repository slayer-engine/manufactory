package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// CoralSpec controls an authored branching colony in metres. Levels counts
// branching generations, not age. Dimensions describe the first branch and its base.
type CoralSpec struct {
	Height, Radius measure.Length
	Levels         int
}

// DefaultCoral gives a small branching colony for close review.
func DefaultCoral() CoralSpec {
	return CoralSpec{Height: measure.Metres(.14), Radius: measure.Metres(.020), Levels: 4}
}

// Coral constructs a seeded Manufactory recipe. Its geometry is an authored
// branching study, not a species identification or a biological growth model.
func Coral(spec CoralSpec) (Kind, error) {
	height, radius := spec.Height.InMetres(), spec.Radius.InMetres()
	if !positive(height) || height < .05 || height > 3 ||
		!positive(radius) || radius < .003 || radius > height*.3 ||
		spec.Levels < 1 || spec.Levels > 4 {
		return kind{}, fmt.Errorf("manufacture: coral needs height 0.05–3 m, radius 0.003 m to 30%% of height, and 1–4 branching levels")
	}
	return kind{name: "branching-coral", how: coralMaker{spec}}, nil
}

type coralMaker struct{ spec CoralSpec }

func (maker coralMaker) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	colony := good{dressed: looks{body: &thing.Material{
		Name: "branching coral", Colour: maths.RGB(.49, .32, .22),
		Texture: coralTexture{seed: from.number},
	}}}
	err := maker.grow(&colony, from, maths.V(0, 0, 0), maths.Up,
		maker.spec.Height.InMetres(), maker.spec.Radius.InMetres(), 0, 1)
	if err != nil {
		return good{}, err
	}
	return colony, nil
}

// grow keeps branch geometry bounded by the requested recursion depth.
func (maker coralMaker) grow(colony *good, from seed, start, direction maths.Vec,
	length, radius float64, level, index int,
) error {
	placement, err := spaceAlong(start, direction.Scale(length))
	if err != nil {
		return err
	}
	branch := coralBranch{length: length, radius: radius, seed: from.number + uint64(index)}
	colony.parts = append(colony.parts, part{shape: branch, space: placement, fine: cut{around: 20}, of: body})
	if level == maker.spec.Levels {
		return nil
	}
	tip := start.Add(direction.Scale(length * .88))
	turn := 2 * math.Pi * from.draw(level, index, 2)
	for child := 0; child < 3; child++ {
		angle := turn + 2*math.Pi*float64(child)/3
		fork := maths.V(math.Cos(angle), .35, math.Sin(angle))
		next := direction.Scale(.72).Add(fork.Scale(.58)).Unit()
		if err := maker.grow(colony, from, tip, next,
			length*(.65+.1*from.draw(level, index, child)), radius*.7,
			level+1, index*3+child); err != nil {
			return err
		}
	}
	return nil
}

type coralBranch struct {
	length, radius float64
	seed           uint64
}

// skin closes one curved, tapered branch. Intersecting branches are separate
// closed pieces, so the joining region is an approximation.
func (branch coralBranch) skin(_ cut) surface {
	const rows, sides = 12, 20
	rings := make([][]maths.Vec, rows+1)
	for row := range rings {
		t := float64(row) / rows
		r := branch.radius * (1 - .48*t)
		if row == rows {
			r *= .16
		}
		rings[row] = make([]maths.Vec, sides)
		for side := range rings[row] {
			a := 2 * math.Pi * float64(side) / sides
			rough := noise.Gradient(branch.seed, 4*math.Cos(a), 7*t, 4*math.Sin(a))
			w := r * (1 + .13*rough)
			bend := .055 * branch.length * t * t
			rings[row][side] = maths.V(bend+w*math.Cos(a), branch.length*t, -w*math.Sin(a))
		}
	}
	return (alfaLoft{rings: rings}).skin(cut{})
}

func (branch coralBranch) normals(skin surface) [][3]maths.Vec {
	return creased(skin)
}

// coralTexture suggests small corallite-scale mottling without claiming
// geometry for individual polyps. Coordinates are metres in colony space.
type coralTexture struct{ seed uint64 }

func (texture coralTexture) At(point maths.Vec) maths.Light {
	large := noise.Gradient(texture.seed+1, point.X*22, point.Y*22, point.Z*22)
	fine := noise.Gradient(texture.seed+2, point.X*180, point.Y*180, point.Z*180)
	return maths.RGB(.49, .32, .22).Scale(1 + .16*large + .12*fine)
}
