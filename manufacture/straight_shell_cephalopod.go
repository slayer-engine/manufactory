package manufacture

import (
	"fmt"
	"math"
	"sync"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
	"github.com/janearc/slayer/kernel/mesh"
	"github.com/janearc/slayer/kernel/scene/shape"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/kernel/scene/voxel"
	"github.com/janearc/slayer/manufactory/manufacture/animals/molluscs"
	"github.com/janearc/slayer/manufactory/manufacture/geometry"
)

const straightShellMouth = .36

var straightShellRest = sync.OnceValues(buildStraightShell)
var straightCrownRest = sync.OnceValues(buildStraightCrown)

// NewStraightShellCephalopod constructs an illustrative straight-shell animal.
// Length is tip to arm tip in metres. The shell tapers toward -X and
// the voxel-contoured arm crown faces +X. Phase is in radians.
func NewStraightShellCephalopod(length, phase float64, paintSeed uint64) ([]thing.Thing, error) {
	return NewSingingStraightShell(length, phase, paintSeed, 0)
}

// NewSingingStraightShell poses the cached arm crown around its moving rest
// stroke. Negative articulation gathers the distal arms; positive opens them.
func NewSingingStraightShell(length, phase float64, paintSeed uint64, articulation float64) ([]thing.Thing, error) {
	if !(articulation >= -1 && articulation <= 1) {
		return nil, fmt.Errorf("straight-shell cephalopod: articulation outside [-1,1]")
	}
	if !(length >= .10 && length <= 100) || !maths.V(phase, 0, 0).Finite() || math.Abs(phase) > 1e5 {
		return nil, fmt.Errorf("straight-shell cephalopod: invalid length or phase")
	}
	shell, err := straightShellRest()
	if err != nil {
		return nil, err
	}
	crown, err := straightCrownRest()
	if err != nil {
		return nil, err
	}
	shellLook := &thing.Material{Name: "straight-shell cephalopod, banded shell",
		Colour: maths.RGB(.55, .41, .26), Texture: straightShellCoat{seed: paintSeed}, Gloss: .20, Satin: .44}
	fleshLook := &thing.Material{Name: "straight-shell cephalopod, painted voxel arms",
		Colour: maths.RGB(.24, .10, .065), Texture: straightCrownCoat{seed: paintSeed, length: length},
		Gloss: .12, Satin: .48}
	body, err := molluscs.NewMollusc(molluscs.Spec{Rest: crown, Scale: length, Skin: fleshLook,
		Pose: func(point maths.Vec) maths.Vec {
			posed := straightCrownPose(point, phase)
			if articulation != 0 {
				stretch := 1 + .22*articulation*maths.Smooth(.405, .495, point.X)
				posed.Y *= stretch
				posed.Z *= stretch
			}
			return posed.Scale(length)
		}})
	if err != nil {
		return nil, err
	}
	eye := &thing.Material{Name: "straight-shell cephalopod eye", Colour: maths.RGB(.013, .016, .017), Gloss: .35}
	parts := []thing.Thing{
		{Shape: shell, Material: shellLook, Motion: thing.Still(maths.NewSubspace(maths.Vec{}, maths.Identity, length))},
		body.Body(),
	}
	for _, side := range []float64{-1, 1} {
		centre := body.Nearest(maths.V(.387, .022, side*.059))
		parts = append(parts, thing.Thing{Shape: shape.Sphere{Radius: .008 * length}, Material: eye,
			Motion: thing.Still(maths.NewSubspace(centre, maths.Identity, 1))})
	}
	return parts, nil
}

// straightShellRadius returns the ribbed cone radius at normalized shell station share.
func straightShellRadius(share float64) float64 {
	return (.003 + .078*math.Pow(share, .91)) * (1 + .016*math.Sin(28*math.Pi*share))
}

// buildStraightShell lofts the exterior and the recessed interior lip in
// one closed shell. The soft body sits partly inside that aperture.
func buildStraightShell() (*mesh.Mesh, error) {
	const rings, sides = 42, 48
	points := []maths.Vec{}
	addRing := func(x, radius float64) {
		for index := range sides {
			angle := 2 * math.Pi * float64(index) / sides
			points = append(points, maths.V(x, radius*math.Cos(angle), radius*math.Sin(angle)))
		}
	}
	for index := range rings + 1 {
		share := float64(index) / rings
		addRing(-.50+(straightShellMouth+.50)*share, straightShellRadius(share))
	}
	addRing(straightShellMouth-.002, .070)
	addRing(.314, .064)
	addRing(.262, .053)
	last := len(points)/sides - 1
	tip, recess := len(points), len(points)+1
	points = append(points, maths.V(-.501, 0, 0), maths.V(.255, 0, 0))
	var faces [][3]int
	for index := range sides {
		next := (index + 1) % sides
		faces = append(faces, [3]int{tip, next, index}, [3]int{recess, last*sides + index, last*sides + next})
		for row := range last {
			a, b := row*sides+index, row*sides+next
			faces = append(faces, [3]int{a, b, b + sides}, [3]int{a, b + sides, a + sides})
		}
	}
	return mesh.New(points, faces, geometry.SmoothNormals(points, faces), true)
}

type straightShellCoat struct{ seed uint64 }

// At returns the striped shell coat colour at rest-space point.
func (coat straightShellCoat) At(point maths.Vec) maths.Light {
	run := max(0, min(1, (point.X+.50)/(straightShellMouth+.50)))
	radius := math.Hypot(point.Y, point.Z)
	if point.X > .25 && radius < .93*straightShellRadius(run) {
		return maths.RGB(.18, .125, .085)
	}
	angle := math.Atan2(point.Z, point.Y)
	n := noise.Gradient(coat.seed, 17*point.X, 33*point.Y, 33*point.Z)
	stagger := .13*math.Sin(3*angle+5*run) + .075*n
	stripe := maths.Smooth(.14, .63, math.Sin(2*math.Pi*(9*run+stagger)))
	chalk, umber := maths.RGB(.68, .56, .37), maths.RGB(.25, .14, .082)
	tone := .90 + .18*noise.Stirred(coat.seed+31) + .064*n
	return chalk.Scale((1 - stripe) * tone).Add(umber.Scale(stripe * tone))
}

// buildStraightCrown contours the soft head and eight-arm crown voxel surface into a mesh.
func buildStraightCrown() (*shape.Mesh, error) {
	const pitch = .0055
	const arms = 8
	centre := maths.V(.415, 0, 0)
	grid, err := voxel.New(maths.V(42, 44, 44), pitch)
	if err != nil {
		return nil, err
	}
	field := func(local maths.Vec) (float64, voxel.Voxel) {
		point := local.Add(centre)
		q := maths.V((point.X-.368)/.052, point.Y/.056, point.Z/.061)
		d := .052 * (q.Len() - 1)
		for index := range arms {
			start, end := .375, .482+.015*math.Sin(float64(index)*2.1)
			share := max(0, min(1, (point.X-start)/(end-start)))
			bearing := 2*math.Pi*float64(index)/arms + .22*share
			fan := .036 + .047*share
			centreY, centreZ := fan*math.Cos(bearing), fan*math.Sin(bearing)
			thickness := .016 - .009*share
			arm := max(math.Hypot(point.Y-centreY, point.Z-centreZ)-thickness, start-point.X, point.X-end)
			d = geometry.SmoothMin(d, arm, .009)
		}
		return d, 1
	}
	parts, err := grid.FieldSurface(field, 0)
	if err != nil {
		return nil, err
	}
	if len(parts) != 1 {
		return nil, fmt.Errorf("straight-shell cephalopod: no single voxel crown contour")
	}
	crown, ok := parts[0].Mesh.(*shape.Mesh)
	if !ok {
		return nil, fmt.Errorf("straight-shell cephalopod: voxel crown is not a triangle mesh")
	}
	points := make([]maths.Vec, len(crown.Vertices))
	for index, point := range crown.Vertices {
		points[index] = point.Add(centre)
	}
	return shape.NewMesh(points, crown.Faces, crown.Normals, true)
}

// straightCrownPose animates the soft crown arms with a travelling wave at phase.
func straightCrownPose(point maths.Vec, phase float64) maths.Vec {
	tip := maths.Smooth(.375, .497, point.X)
	bearing := math.Atan2(point.Z, point.Y)
	wave := phase + bearing - 2.4*tip
	breathe := 1 + tip*(.10*math.Sin(phase)+.045*math.Cos(wave))
	point.Y = point.Y*breathe + .014*tip*math.Sin(wave)
	point.Z = point.Z*breathe + .010*tip*math.Cos(wave)
	return point
}

type straightCrownCoat struct {
	seed   uint64
	length float64
}

// At returns the mottled soft-crown colour at rest-space point.
func (coat straightCrownCoat) At(point maths.Vec) maths.Light {
	rest := point.Scale(1 / coat.length)
	n := noise.Gradient(coat.seed+57, 43*rest.X, 64*rest.Y, 64*rest.Z)
	return maths.RGB(.25+.046*n, .108+.024*n, .066+.019*n)
}
