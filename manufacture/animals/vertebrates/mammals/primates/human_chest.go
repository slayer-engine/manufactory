package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

type tissueMotion struct {
	gravity, shoulder float64
	side              int
}

func (anatomy humanAnatomy) chest(angle, y float64) (maths.Vec, maths.Vec, tissueMotion) {
	wall, chart := anatomy.torso.wall(angle, y)
	if y < 1.022 || y > 1.36 {
		return wall, chart, tissueMotion{}
	}
	if anatomy.spec.Anatomy == MaleAnatomy {
		if y < 1.055 {
			return wall, chart, tissueMotion{}
		}
		return anatomy.pectoral(wall, chart, angle)
	}
	angle = math.Remainder(angle, 2*math.Pi)
	wall, motion := anatomy.breastWall(wall, chart, angle)
	side, _, sign := anatomy.torso.side(chart.X)
	cx, cy := anatomy.torso.landmarks(side)
	front := maths.Smooth(-.15, .67, math.Cos(angle))
	height := anatomy.areolarHeight(side, chart, cx, cy, sign, front)
	if height > 0 {
		// Place areolar relief relative to the local tissue, including the
		// rounded pole, rather than to an analytical chest-wall normal.
		const step = .0002
		angleBefore, angleAfter := anatomy.breastAt(angle-step, y), anatomy.breastAt(angle+step, y)
		lower, upper := anatomy.breastAt(angle, y-step), anatomy.breastAt(angle, y+step)
		normal := angleAfter.Sub(angleBefore).Cross(upper.Sub(lower)).Unit()
		wall = wall.Add(normal.Scale(height))
	}
	return wall, chart, motion
}

func (anatomy humanAnatomy) breastAt(angle, y float64) maths.Vec {
	wall, chart := anatomy.torso.wall(angle, y)
	point, _ := anatomy.breastWall(wall, chart, angle)
	return point
}

func (anatomy humanAnatomy) breastWall(wall, chart maths.Vec, angle float64) (maths.Vec, tissueMotion) {
	sine, cosine := math.Sincos(angle)
	front := maths.Smooth(-.04, .69, cosine)
	window := front * maths.Smooth(1.022, 1.073, chart.Y) *
		(1 - maths.Smooth(1.307, 1.36, chart.Y))
	left := anatomy.breastField(anatomy.torso.Left, chart.X, chart.Y)
	right := anatomy.breastField(anatomy.torso.Right, -chart.X, chart.Y)
	// The two footprints can overlap on the supporting wall. Apply their
	// combined thickness along its curved transverse section.
	normal := maths.V(.37*sine, 0, .92*cosine+.08).Unit()
	wall = wall.Add(normal.Scale(window * (left.projection + right.projection)))
	sternalBed := .0042 * bell(chart.X/.040) * bell((chart.Y-1.184)/.066)
	wall.Z -= window * sternalBed
	motion := tissueMotion{gravity: window * (left.gravity + right.gravity)}
	// Each axillary tail follows the arm on its side, with zero influence
	// at the sternum. The gravity response above is shared across the chest.
	if chart.X >= 0 {
		motion.shoulder = window * left.shoulder
	} else {
		motion.side = 1
		motion.shoulder = window * right.shoulder
	}
	return wall, motion
}

type breastField struct{ projection, gravity, shoulder float64 }

// The attached meridian starts below the inferior turn, rounds through the
// loaded pole and tapers above it into the thoracic fascia. Each station is
// 18 mm apart before the specimen's local scale is applied.
var breastMeridian = [...]float64{
	0, 0, .018, .107, .357, .665, .895, .995,
	.980, .852, .662, .473, .304, .161, .065, .013, 0, 0,
}

func breastDepth(height float64) float64 {
	row := (height + .126) / .018
	index := int(math.Floor(row))
	share := row - float64(index)
	square := share * share
	cube := share * square
	other := 1 - share
	weights := [4]float64{
		other * other * other / 6,
		(4 - 6*square + 3*cube) / 6,
		(1 + 3*share + 3*square - 3*cube) / 6,
		cube / 6,
	}
	depth := 0.0
	for i, weight := range weights {
		station := max(0, min(len(breastMeridian)-1, index+i-1))
		depth += weight * breastMeridian[station]
	}
	return depth
}

func (anatomy humanAnatomy) breastField(side Side, x, y float64) breastField {
	cx, cy := anatomy.torso.landmarks(side)
	load := side.Projection * (.104 + .227*anatomy.torso.Compliance) *
		anatomy.torso.Gravity * (1 + .20*(anatomy.torso.AgeYears-38)/42)
	load = math.Min(load, .026)
	// Move the loaded peak within the wall chart, retaining the same Y
	// coordinates. Toward each side the return curves upward around the root.
	dy := y - (cy + .006 - .66*load)
	dx := x - cx - .013*maths.Smooth(-.018, .081, dy)
	width := side.Width * mix(1.055, 1.31, maths.Smooth(-.031, .044, dx))
	width *= mix(1, 1.16, maths.Smooth(-.028, .074, dy))
	across := dx / width
	arch := .016 * (1 - bell(across/.65)) * (1 - maths.Smooth(.008, .062, dy))
	vertical := .82 + 2.1*side.Projection + 1.15*side.Width
	cross := math.Pow(math.Max(0, 1-across*across), 2.35)
	pole := breastDepth((dy-arch)/vertical) * cross
	// A thinner superior bed supports the medial wall and carries the
	// lateral axillary tail. It contributes little below the return.
	fascia := bell((x-cx-.014)/(1.28*side.Width)) * bell((y-cy-.037)/.086) *
		maths.Smooth(-.048, .023, dy)
	tail := bell((x-cx-.057)/(.76*side.Width)) * bell((y-cy-.067)/.055)
	return breastField{
		projection: side.Projection * (1.00*pole + .125*fascia + .061*tail),
		gravity:    .73 * load * pole * (1 - .58*maths.Smooth(-.022, .067, dy)),
		shoulder:   .0105 * tail * maths.Smooth(.060, .144, x),
	}
}

// pectoral carries the clavicular and sternocostal heads over the rib cage,
// then narrows the lateral mass toward its upper-arm attachment.
func (anatomy humanAnatomy) pectoral(wall, chart maths.Vec, angle float64) (maths.Vec, maths.Vec, tissueMotion) {
	side, _, sign := anatomy.torso.side(chart.X)
	x, y := math.Abs(chart.X), chart.Y
	cx, cy := anatomy.torso.landmarks(side)
	sine, cosine := math.Sincos(angle)
	front := maths.Smooth(-.10, .76, cosine)
	root := front * maths.Smooth(.009, .043, x) * (1 - maths.Smooth(1.328, 1.359, y))
	abdominalEdge := cy - .037 + .21*(x-cx)
	sternoCostal := maths.Smooth(abdominalEdge, abdominalEdge+.034, y) *
		(1 - maths.Smooth(1.248, 1.319, y)) * bell((x-cx)/(.77*side.Width))
	clavicular := bell((x-cx-.013)/(.89*side.Width)) * bell((y-(1.312-.26*x))/.041)
	axillaryFold := bell((x-.141)/.028) * bell((y-1.249-.23*(x-.141))/.046)
	projection := side.Projection * (.40*sternoCostal + .17*clavicular + .24*axillaryFold) * root
	normal := maths.V(.51*sine, 0, .92*cosine+.08).Unit()
	relief := anatomy.areolarHeight(side, chart, cx, cy, sign, front)
	wall = wall.Add(normal.Scale(projection + relief))
	index := 0
	if sign < 0 {
		index = 1
	}
	return wall, chart, tissueMotion{shoulder: .013 * root * axillaryFold, side: index}
}

func (anatomy humanAnatomy) areolarHeight(side Side, chart maths.Vec, cx, cy, sign, front float64) float64 {
	u := (math.Abs(chart.X) - cx) / side.AreolaRadius
	v := (chart.Y - cy + .008) / (.93 * side.AreolaRadius)
	radius := math.Hypot(u, v)
	if radius >= 1.75 || front == 0 {
		return 0
	}
	papilla, tubercle := anatomy.torso.relief(side, u, v, sign)
	return front * (1 - maths.Smooth(1.43, 1.75, radius)) *
		(.0016*bell(radius/.77) + side.PapillaProjection*papilla + .00063*tubercle)
}

func (human *Human) moveTissue(pose *skeleton.SkinPose, points []maths.Vec) {
	thorax, _ := pose.Frame("thorax")
	down := maths.YAxis.Neg()
	gravity := down.Sub(thorax.Direction(down))
	var pull [2]maths.Vec
	for i, side := range humanSides {
		frame, _ := pose.Frame(side.name("upper-arm"))
		site := proportionSite{part: armPart, attachment: 1, side: side.sign}
		shoulder := human.spec.measure(side.shoulder(), site)
		elbow := human.spec.measure(side.elbow(), site)
		line := elbow.Sub(shoulder).Unit()
		from := thorax.Direction(line)
		to := frame.Direction(line)
		// Cap travel independently of rotation magnitude and follow the ribs.
		pull[i] = to.Sub(from).Scale(.70)
	}
	scale := human.spec.Stature / humanHeight
	for i, motion := range human.tissue {
		if motion.gravity != 0 || motion.shoulder != 0 {
			offset := gravity.Scale(motion.gravity).Add(pull[motion.side].Scale(motion.shoulder))
			points[i] = points[i].Add(offset.Scale(scale))
		}
	}
}
