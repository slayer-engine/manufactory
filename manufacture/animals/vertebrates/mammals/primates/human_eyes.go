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
	globeRadius = .0121

	eyeHeight      = 1.561
	eyeDepth       = .0625
	eyeHalfSpacing = .0315

	// The lid aperture is wider than the globe's exposed diameter because
	// the medial and lateral corners continue beyond the scleral edge.
	lidHalfWidth   = .0145
	upperLidHeight = .0053
	lowerLidHeight = .0036
	lidSlant       = .00135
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
		return int(math.Round(headRows * (y - humanHead[0].y) / (humanHeight - humanHead[0].y)))
	}
	bottom, top := row(1.542), row(1.582)
	return [2]socket{
		{7, 39, bottom, top, humanAround, 1},
		{humanAround - 39, humanAround - 7, bottom, top, humanAround, -1},
	}
}

func (orbit eyeOrbit) lidPosition(angle float64) maths.Vec {
	sine, cosine := math.Sincos(angle)
	width := lidHalfWidth * cosine
	height := lidSlant * orbit.side.sign * cosine
	height += upperLidHeight*math.Max(0, sine) + lowerLidHeight*math.Min(0, sine)
	// Use a wider effective radius here so each canthus has a rounded
	// flare behind the globe rather than terminating in a tangent spike.
	depth := math.Sqrt(math.Max(0, globeRadius*globeRadius-.64*width*width-height*height))
	return orbit.centre.Add(maths.V(width, height, depth+.00048))
}

func (orbit eyeOrbit) lidBand(root, edge maths.Vec, share float64) maths.Vec {
	point := mixPoint(root, edge, share)
	upper := maths.Smooth(eyeHeight, eyeHeight+.008, root.Y)
	crease := bell((share - .58) / .15)
	point.Z -= .0018 * upper * crease
	point.Z += .0010 * math.Sin(math.Pi*share) * (1 - .45*upper)
	delta := point.Sub(orbit.centre)
	squared := globeRadius*globeRadius - delta.X*delta.X - delta.Y*delta.Y
	if squared > 0 {
		// The flesh above and below the margin stays outside the globe.
		cover := orbit.centre.Z + math.Sqrt(squared) + .0012
		point.Z += math.Max(0, cover-point.Z) * maths.Smooth(0, .48, share)
	}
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
			point := orbit.lidBand(model.vertices[index].point, edges[i], share)
			next[i] = model.point(point, fixedWeight("head"))
		}
		model.connect(previous, next)
		previous = next
	}
	orbit.lining(model, previous, edges)
}

func (orbit eyeOrbit) lining(model *humanMesh, rim []int, edges []maths.Vec) {
	previous := rim
	for _, layer := range [...]struct{ width, height, z float64 }{
		{1.011, 1.10, .0020},
		{1.074, 1.58, -.0008},
		{1.097, 1.63, -.0050},
	} {
		next := make([]int, len(rim))
		for i, edge := range edges {
			delta := edge.Sub(orbit.centre)
			point := orbit.centre.Add(maths.V(
				delta.X*layer.width, delta.Y*layer.height,
				layer.z+.40*delta.Z,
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
		cornea := .00105 * maths.Smooth(.82, 1, chart.Z)
		point := orbit.centre.Add(maths.V(normal.X, .979*normal.Y, normal.Z).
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
