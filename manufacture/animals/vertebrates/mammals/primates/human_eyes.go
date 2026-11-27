package primates

import (
	"fmt"
	"math"
	"slices"

	"github.com/janearc/slayer/bioforms/ocular"
	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

const (
	// Globe radius follows the adult CT study cited in the model notes.
	globeRadius  = .0121
	cornealBulge = .00105
	globeHeight  = .979

	eyeHeight      = 1.561
	eyeDepth       = .0625
	eyeHalfSpacing = .0315

	// The medial and lateral canthi continue beyond the scleral edge.
	lidHalfWidth = .0136
	lidSlant     = .00105
)

type eyeOrbit struct {
	centre maths.Vec
	side   humanSide
}

func (side humanSide) orbit() eyeOrbit {
	return eyeOrbit{side: side, centre: side.at(eyeHalfSpacing, eyeHeight, eyeDepth)}
}

func faceEyeSockets(stations []float64) [2]socket {
	row := func(height float64) int {
		i, _ := slices.BinarySearch(stations, height)
		if stations[i]-height > height-stations[i-1] {
			return i - 1
		}
		return i
	}
	bottom, top := row(1.542), row(1.582)
	return [2]socket{
		{7, 39, bottom, top, humanAround, 1},
		{humanAround - 39, humanAround - 7, bottom, top, humanAround, -1},
	}
}

type lidAperture struct{ upper, lower float64 }

func lidContour(across float64) lidAperture {
	span := math.Max(0, 1-across*across)
	line := eyeHeight + lidSlant*across
	// The upper arch peaks slightly medial to the pupil. The lower
	// margin reaches its lowest point slightly toward the temple.
	return lidAperture{
		upper: line + .00465*math.Sqrt(span)*(1-.45*across),
		lower: line - .00485*math.Pow(span, .72)*(1+.31*across),
	}
}

func (orbit eyeOrbit) lidPosition(angle float64) maths.Vec {
	sine, cosine := math.Sincos(angle)
	contour := lidContour(orbit.side.sign * cosine)
	y := contour.upper
	if sine < 0 {
		y = contour.lower
	}
	return eyelidSkin(orbit.centre.X+lidHalfWidth*cosine, y)
}

func eyelidSkin(x, y float64) maths.Vec {
	ring := headSection(y)
	position := x / ring.w
	cosine := math.Sqrt(math.Max(0, 1-position*position))
	return maths.V(x, y, faceDepth(ring, math.Abs(x), cosine))
}

// Orbital depth belongs to the face chart, including beyond the eyelid
// patch. The lid and cheek share the same slope regardless of tessellation.
func orbitalDepth(wall, x, y float64) float64 {
	across, height := x-eyeHalfSpacing, y-eyeHeight
	radius := math.Hypot(across, height/globeHeight)
	if radius >= .029 {
		return wall
	}
	// The broad support carries tissue beyond the lid margins into the
	// cheek and brow. The margins themselves sit closer to the globe.
	reach := radius / .0146
	cover := eyeDepth + globeRadius + cornealBulge + .00065 - .0074*reach*reach
	span := 1 - maths.Smooth(.008, .0128, math.Abs(across))
	contour := lidContour(across / lidHalfWidth)
	crease := .0009 * bell((y-contour.upper-.0048)/.00245)
	roll := .00038 * bell((y-contour.lower+.0025)/.0025)
	cover += span * (roll - crease)
	// Round the join to the facial wall and taper the orbital work away.
	const transition = .0032
	join := math.Max(0, transition-math.Abs(wall-cover)) / transition
	depth := math.Max(wall, cover) + .25*transition*join*join
	marginDistance := math.Min(math.Abs(y-contour.upper), math.Abs(y-contour.lower))
	fit := (1 - maths.Smooth(.00045, .0061, marginDistance)) * (1 - maths.Smooth(.014, .0205, radius))
	depth = mix(depth, lidMarginDepth(radius, across), fit)
	return mix(wall, depth, 1-maths.Smooth(.016, .029, radius))
}

func lidMarginDepth(radius, across float64) float64 {
	// Bound the entire turning globe by its largest radius. The margin
	// rests just anterior to that envelope. A tangent carries the lid
	// toward the canthi without the steep slope at the sphere's rim.
	const outerGlobe = globeRadius + cornealBulge
	const tangentRadius = .0115
	projected := math.Min(radius, tangentRadius)
	front := math.Sqrt(outerGlobe*outerGlobe - projected*projected)
	tangent := front - (radius-projected)*projected/front
	depth := eyeDepth + .00065 + tangent
	canthus := eyeDepth + mix(.0066, .0038, maths.Smooth(-lidHalfWidth, lidHalfWidth, across))
	const joinWidth = .0012
	join := math.Max(0, joinWidth-math.Abs(depth-canthus)) / joinWidth
	return math.Max(depth, canthus) + .25*joinWidth*join*join
}

func (orbit eyeOrbit) lids(model *humanMesh, rim []int) {
	const rows = 15
	edges := make([]maths.Vec, len(rim))
	for i, index := range rim {
		delta := model.vertices[index].chart.Sub(orbit.centre)
		angle := math.Atan2(delta.Y/.020, delta.X/.025)
		edges[i] = orbit.lidPosition(angle)
	}
	previous := rim
	for row := 1; row <= rows; row++ {
		share := float64(row) / rows
		next := make([]int, len(rim))
		for i, index := range rim {
			chart := edges[i]
			if row < rows {
				point := mixPoint(model.vertices[index].chart, chart, share)
				chart = eyelidSkin(point.X, point.Y)
			}
			next[i] = model.headVertex(chart, fixedWeight("head"))
		}
		model.connect(previous, next)
		previous = next
	}
	orbit.lining(model, previous, edges)
}

func (orbit eyeOrbit) lining(model *humanMesh, rim []int, edges []maths.Vec) {
	previous := rim
	for _, layer := range [...]struct{ width, height, advance, depth float64 }{
		{1.013, 1.045, 1, -.00085},
		{1.066, 1.37, .63, -.0016},
		{1.096, 1.60, .31, -.0050},
	} {
		next := make([]int, len(rim))
		for i, edge := range edges {
			delta := edge.Sub(orbit.centre)
			point := orbit.centre.Add(maths.V(
				delta.X*layer.width, delta.Y*layer.height,
				layer.depth+layer.advance*delta.Z,
			))
			next[i] = model.headVertex(point, fixedWeight("head"))
		}
		model.connect(previous, next)
		previous = next
	}
	model.cap(previous, model.headVertex(orbit.centre.Add(
		maths.ZAxis.Scale(-.014)), fixedWeight("head")))
}

// EyeAim gives a turn in radians relative to the head. Positive yaw looks
// toward +X, positive pitch toward +Y. Appearance supplies a complete
// ocular texture. Without it, a nonzero Iris gives the base linear RGB
// reflectance, and the zero Iris picks the native brown.
type EyeAim struct {
	Yaw, Pitch float64
	Iris       maths.Light
	Appearance *ocular.Surface
}

// Gaze gives independent turns for the anatomical left and right eyes.
type Gaze struct{ Left, Right EyeAim }

func (aim EyeAim) check() error {
	if !between(aim.Yaw, -.40, .40) || !between(aim.Pitch, -.28, .28) {
		return fmt.Errorf("eye aim outside authored yaw or pitch range")
	}
	if aim.Appearance != nil {
		return nil
	}
	iris := aim.Iris
	if !between(iris.R, 0, 1) || !between(iris.G, 0, 1) || !between(iris.B, 0, 1) {
		return fmt.Errorf("eye iris needs linear reflectance in [0, 1]")
	}
	return nil
}

// Eyes returns the left and right ocular surfaces in the same posed space as
// Surface. Aim turns each globe's corneal relief and optical markings.
func (pose *HumanPose) Eyes(gaze Gaze) ([2]thing.Thing, error) {
	var eyes [2]thing.Thing
	head, _ := pose.Frame("head")
	for i, aim := range [...]EyeAim{gaze.Left, gaze.Right} {
		side := humanSides[i]
		if err := aim.check(); err != nil {
			return [2]thing.Thing{}, fmt.Errorf("adult human %s eye: %w", side.prefix, err)
		}
		eye, err := side.orbit().globe(eyeGlobe{spec: pose.human.spec, head: head, aim: aim})
		if err != nil {
			return [2]thing.Thing{}, fmt.Errorf("adult human %s eye: %w", side.prefix, err)
		}
		eyes[i] = eye
	}
	return eyes, nil
}

type eyeGlobe struct {
	spec HumanSpec
	head skeleton.Frame
	aim  EyeAim
}

func (orbit eyeOrbit) globe(globe eyeGlobe) (thing.Thing, error) {
	const around, bands = 64, 48
	var model humanMesh
	yaw := maths.Rotation(maths.YAxis, globe.aim.Yaw)
	pitch := maths.Rotation(maths.XAxis, -globe.aim.Pitch)
	add := func(normal maths.Vec) int {
		chart := pitch.In(yaw.In(normal))
		// The dome is steeper than the globe at its centre and joins it
		// with a shared tangent. Both turn with the eye's rest chart.
		const domeStart = .77
		approach := math.Max(0, (chart.Z-domeStart)/(1-domeStart))
		cornea := cornealBulge * approach * approach
		point := orbit.centre.Add(maths.V(normal.X, globeHeight*normal.Y, normal.Z).
			Scale(globeRadius + cornea))
		return model.add(humanVertex{
			point: globe.head.Apply(globe.spec.point(headPosition(point))),
			chart: chart.Scale(globeRadius),
		})
	}
	var previous []int
	for row := 1; row < bands; row++ {
		rim := make([]int, around)
		circle, height := math.Sincos(math.Pi * float64(row) / bands)
		for column := range rim {
			sine, cosine := math.Sincos(2 * math.Pi * float64(column) / around)
			rim[column] = add(maths.V(circle*sine, -height, circle*cosine))
		}
		if row == 1 {
			lower := slices.Clone(rim)
			slices.Reverse(lower)
			model.cap(lower, add(maths.YAxis.Neg()))
		} else {
			model.connect(previous, rim)
		}
		previous = rim
	}
	model.cap(previous, add(maths.YAxis))
	appearance := globe.aim.Appearance
	if appearance == nil {
		seed := uint64(1)
		if orbit.side.sign < 0 {
			seed = 2
		}
		spec := ocular.Human(ocular.HumanIris{Seed: seed})
		if tint := globe.aim.Iris; tint != (maths.Light{}) {
			spec.Palette.Stroma, spec.Palette.Inner = tint, tint
		}
		var err error
		appearance, err = ocular.NewSurface(spec)
		if err != nil {
			return thing.Thing{}, err
		}
	}
	return model.ocularSurface(appearance)
}

func (model *humanMesh) ocularSurface(appearance *ocular.Surface) (thing.Thing, error) {
	points, chart := make([]maths.Vec, len(model.vertices)), make([]maths.Vec, len(model.vertices))
	for i, vertex := range model.vertices {
		points[i], chart[i] = vertex.point, vertex.chart
	}
	shape, err := mesh.NewWithRestPoints(points, chart, model.faces,
		geometry.AreaNormals(points, model.faces), true)
	if err != nil {
		return thing.Thing{}, err
	}
	return thing.Thing{Shape: shape, Material: &thing.Material{
		Name: "adult human eye", Texture: appearance,
		Gloss: .86, Index: 1.337, Satin: .25,
	}}, nil
}
