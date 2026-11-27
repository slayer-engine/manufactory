package primates

import (
	"fmt"
	"math"
	"slices"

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

func faceEyeSockets() [2]socket {
	row := func(y float64) int {
		return int(math.Round(headRows * (y - headBase) / (humanHeight - headBase)))
	}
	bottom, top := row(1.542), row(1.582)
	return [2]socket{
		{7, 39, bottom, top, humanAround, 1},
		{humanAround - 39, humanAround - 7, bottom, top, humanAround, -1},
	}
}

type lidAperture struct{ upper, lower float64 }

func lidContour(across float64) lidAperture {
	span := math.Sqrt(math.Max(0, 1-across*across))
	line := eyeHeight + lidSlant*across
	return lidAperture{
		upper: line + .0045*span*(1-.28*across),
		lower: line - .00305*span*(1+.17*across),
	}
}

func (orbit eyeOrbit) lidPosition(angle float64) maths.Vec {
	sine, cosine := math.Sincos(angle)
	contour := lidContour(orbit.side.sign * cosine)
	y := contour.upper
	if sine < 0 {
		y = contour.lower
	}
	point := maths.V(orbit.centre.X+lidHalfWidth*cosine, y, 0)
	point.Z = orbit.lidDepth(point)
	return point
}

// Follow the globe envelope, allowing for the moving corneal dome. Beyond
// the globe the margin recedes into the canthi with a finite slope.
func (orbit eyeOrbit) lidDepth(point maths.Vec) float64 {
	delta := point.Sub(orbit.centre)
	radius := math.Hypot(delta.X, delta.Y/globeHeight)
	envelopeRadius := globeRadius + cornealBulge
	sphere := math.Sqrt(math.Max(.0034*.0034, envelopeRadius*envelopeRadius-radius*radius))
	across := (delta.X * orbit.side.sign) / lidHalfWidth
	corner := .0044 - .0011*math.Max(-1, math.Min(1, across))
	return orbit.centre.Z + mix(sphere, corner, maths.Smooth(.0118, .0136, radius)) + .00027
}

func (orbit eyeOrbit) lidBand(root, edge maths.Vec, share float64) maths.Vec {
	point := mixPoint(root, edge, share)
	ring := headSection(point.Y)
	x := math.Abs(point.X)
	cosine := math.Sqrt(math.Max(0, 1-(x/ring.w)*(x/ring.w)))
	wall := faceDepth(ring, x, cosine)
	wrap := maths.Smooth(0, 1, share)
	shell := orbit.lidDepth(point)
	point.Z = mix(wall, shell, wrap)
	// The upper crease is inside the outer wall. The small tarsal roll
	// tapers to the corner and to both boundaries of the eyelid band.
	level, across := point.Y-eyeHeight, point.X-orbit.centre.X
	crease := .0014 * bell((level-.0098)/.0025)
	roll := .0011*bell((level-.0060)/.004) + .0007*bell((level+.0050)/.0035)
	point.Z += math.Sin(math.Pi*wrap) * bell(across/.015) * (roll - crease)
	// Keep the flesh in front of the globe wherever the two projections
	// overlap. The contribution vanishes before reaching the socket rim.
	radius := math.Hypot(across, level/globeHeight)
	cover := 1 - maths.Smooth(.0118, .015, radius)
	point.Z += cover * math.Max(0, shell-point.Z)
	return point
}

func (orbit eyeOrbit) lids(model *humanMesh, rim []int) {
	const rows = 15
	edges := make([]maths.Vec, len(rim))
	for i, index := range rim {
		delta := model.vertices[index].point.Sub(orbit.centre)
		angle := math.Atan2(delta.Y/.020, delta.X/.025)
		edges[i] = orbit.lidPosition(angle)
	}
	previous := rim
	for row := 1; row <= rows; row++ {
		share := float64(row) / rows
		next := make([]int, len(rim))
		for i, index := range rim {
			point := edges[i]
			if row < rows {
				point = orbit.lidBand(model.vertices[index].point, point, share)
			}
			next[i] = model.point(point, fixedWeight("head"))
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
			next[i] = model.point(point, fixedWeight("head"))
		}
		model.connect(previous, next)
		previous = next
	}
	model.cap(previous, model.point(orbit.centre.Add(
		maths.ZAxis.Scale(-.014)), fixedWeight("head")))
}

// EyeAim gives a turn in radians relative to the head. Positive yaw looks
// toward +X, positive pitch toward +Y. Iris is a linear RGB reflectance.
// An all-zero Iris picks the native brown.
type EyeAim struct {
	Yaw, Pitch float64
	Iris       maths.Light
}

// Gaze gives independent turns for the anatomical left and right eyes.
type Gaze struct{ Left, Right EyeAim }

func (aim EyeAim) check() error {
	if !between(aim.Yaw, -.40, .40) || !between(aim.Pitch, -.28, .28) {
		return fmt.Errorf("eye aim outside authored yaw or pitch range")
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
		// Sculpt the corneal dome and a slight flattening of the globe's
		// vertical axis. Keep the canonical chart on the moving eye.
		cornea := cornealBulge * maths.Smooth(.82, 1, chart.Z)
		point := orbit.centre.Add(maths.V(normal.X, globeHeight*normal.Y, normal.Z).
			Scale(globeRadius + cornea))
		return model.add(humanVertex{point: globe.head.Apply(globe.spec.point(point)), chart: chart})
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
	return model.ocularSurface(globe.aim.Iris)
}

func (model *humanMesh) ocularSurface(iris maths.Light) (thing.Thing, error) {
	points, chart := make([]maths.Vec, len(model.vertices)), make([]maths.Vec, len(model.vertices))
	for i, vertex := range model.vertices {
		points[i], chart[i] = vertex.point, vertex.chart
	}
	shape, err := mesh.NewWithRestPoints(points, chart, model.faces,
		geometry.AreaNormals(points, model.faces), true)
	if err != nil {
		return thing.Thing{}, err
	}
	if iris == (maths.Light{}) {
		iris = maths.RGB(.19, .096, .047)
	}
	return thing.Thing{Shape: shape, Material: &thing.Material{
		Name: "adult human eye", Texture: eyePaint{iris: iris},
		Gloss: .14, Index: 1.376, Satin: .12,
	}}, nil
}

type eyePaint struct{ iris maths.Light }

func (paint eyePaint) At(chart maths.Vec) maths.Light {
	radius := math.Hypot(chart.X, chart.Y)
	angle := math.Atan2(chart.Y, chart.X)
	sclera := maths.RGB(.75, .69, .62)
	if chart.Z <= 0 {
		return sclera
	}
	// Off-white sclera has sparse radial vascular colour around the iris.
	line := angle + .081*math.Sin(19*radius+6*angle) + .039*math.Sin(44*radius-18*angle)
	vessels := math.Pow(.5+.5*math.Cos(23*line), 19) * maths.Smooth(.5, .87, radius)
	sclera = sclera.Times(maths.RGB(1, 1-.14*vessels, 1-.10*vessels))
	fibres := .65 + .22*math.Sin(61*angle+8*radius) + .13*math.Sin(107*angle-20*radius)
	collarette := 1 + .23*bell((radius-.26-.011*math.Sin(19*angle))/.033)
	limbus := 1 - .50*maths.Smooth(.406, .476, radius)
	iris := paint.iris.Scale((.65 + .52*fibres) * collarette * limbus)
	pupil := maths.RGB(.006, .005, .006)
	pupilEdge := maths.Smooth(.151, .169, radius)
	iris = pupil.Scale(1 - pupilEdge).Add(iris.Scale(pupilEdge))
	margin := maths.Smooth(.458, .485, radius)
	return iris.Scale(1 - margin).Add(sclera.Scale(margin))
}
