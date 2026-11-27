package primates

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// HumanHair selects independently seeded scalp and body populations.
// A nil population leaves that surface bare.
type HumanHair struct {
	Scalp *ScalpHair
	Body  *BodyHair
}

// Hairline moves the reference cuts in the canonical human chart.
// Each value is in metres. Positive FrontRise and NapeRise expose
// more skin. TempleRecession raises the frontotemporal corners.
// Peak lowers the centre of the frontal line; Asymmetry raises one side.
type Hairline struct {
	FrontRise, NapeRise              float64
	TempleRecession, Peak, Asymmetry float64
}

// ScalpHair describes a short, swept scalp groom. Length and Radius
// describe the largest rendered shafts in metres. Density is candidate
// shafts per square metre. Zero uses the renderer's reference budget.
// Part moves the part sideways in the chart, and Curl varies the shaft wave.
type ScalpHair struct {
	Seed                    uint64
	Density, Length, Radius float64
	Line                    Hairline
	Part, Curl              float64
	CounterClockwise        bool
	Material                *thing.Material
}

// Groom grows selected populations on the measured rest geometry using
// the canonical anatomical chart. Use the same HumanPose's point order
// when posing the returned groom.
func (human *Human) Groom(style HumanHair) (*hair.Groom, error) {
	layers := make([]hair.Layer, 0, 3)
	if style.Scalp != nil {
		scalp, err := style.Scalp.layers()
		if err != nil {
			return nil, err
		}
		layers = append(layers, scalp...)
	}
	if style.Body != nil {
		body, err := style.Body.layer()
		if err != nil {
			return nil, err
		}
		layers = append(layers, body)
	}
	return hair.New(hair.Surface{Points: human.points, Chart: human.chart, Faces: human.faces}, layers)
}

func (spec ScalpHair) layers() ([]hair.Layer, error) {
	if spec.Density == 0 {
		spec.Density = 670_000
	}
	if spec.Length == 0 {
		spec.Length = .042
	}
	if spec.Radius == 0 {
		spec.Radius = .000069
	}
	line := spec.Line
	if spec.Material == nil || !between(spec.Density, 20_000, 1_300_000) ||
		!between(spec.Length, .005, .075) || !between(spec.Radius, .000015, .00015) ||
		!between(spec.Part, -.044, .044) || !between(spec.Curl, 0, 1) ||
		!between(line.FrontRise, -.018, .027) || !between(line.NapeRise, -.015, .025) ||
		!between(line.TempleRecession, 0, .032) || !between(line.Peak, 0, .018) ||
		!between(line.Asymmetry, -.012, .012) {
		return nil, fmt.Errorf("adult human: scalp hair requires a material and controls in the supported range")
	}
	terminal := hair.Layer{
		Seed: spec.Seed, Density: spec.Density, Segments: 5, Sides: 4,
		Material: spec.Material, FaceFilter: scalpFace,
		Profile: func(site hair.Site) hair.Strand { return spec.strand(site, false) },
	}
	fringe := hair.Layer{
		Seed: noise.Mix(spec.Seed ^ 0x7363616c702d6564), Density: .24 * spec.Density,
		Segments: 3, Sides: 3, Material: spec.Material, FaceFilter: scalpFace,
		Profile: func(site hair.Site) hair.Strand { return spec.strand(site, true) },
	}
	return []hair.Layer{terminal, fringe}, nil
}

func scalpFace(points [3]maths.Vec) bool {
	return max(points[0].Y, points[1].Y, points[2].Y) >= 1.512
}

// edge gives clearance inside the frontal, temporal and nape line. The
// pre-auricular point and pinna notch break up the lateral outline.
func (line Hairline) edge(point maths.Vec, grain float64) (distance, ear float64) {
	angle := math.Atan2(point.X, point.Z-.010)
	fromFront := math.Abs(angle)
	forward := math.Cos(angle)
	forehead := maths.Smooth(0, .88, forward)
	back := maths.Smooth(.04, .94, -forward)
	recess := bell((fromFront - .82) / .34)
	peak := bell(angle / .18)
	sideburn := bell((fromFront - 1.24) / .12)
	boundary := 1.589 + (.032+line.FrontRise)*forehead -
		(.046-line.NapeRise)*back + line.TempleRecession*recess -
		line.Peak*peak + line.Asymmetry*math.Sin(angle) - .020*sideburn
	ear = maths.Smooth(.80, 1.20, math.Hypot((fromFront-1.65)/.23, (point.Y-1.552)/.036))
	return point.Y - boundary + .0023*grain, ear
}

func (spec ScalpHair) strand(site hair.Site, fringe bool) hair.Strand {
	p := site.Chart
	grain := noise.Gradient(spec.Seed, 391*p.X, 391*p.Y, 391*p.Z)
	distance, ear := spec.Line.edge(p, grain)
	inner := maths.Smooth(0, .020, distance)
	high := maths.Smooth(1.576, 1.668, p.Y)
	front := maths.Smooth(-.044, .032, p.Z)
	part := p.X - spec.Part - .005*math.Sin(44*(p.Z+.017))
	partCoverage := maths.Smooth(.0009, .0045, math.Abs(part))
	partCoverage = 1 - (.68*front*high)*(1-partCoverage)
	coverage := maths.Smooth(-.001, .005, distance) * ear * partCoverage
	coverage *= (.80 + .20*high) * (.96 + .04*grain)
	if fringe {
		coverage = maths.Smooth(-.004, .0008, distance) *
			(1 - maths.Smooth(.003, .012, distance)) * ear * partCoverage
	}
	if coverage <= 0 {
		return hair.Strand{}
	}

	length := spec.Length * (.40 + .60*high) * (.52 + .48*inner) * (.91 + .09*grain)
	radius := spec.Radius * (.70 + .20*inner + .10*grain)
	if fringe {
		length *= .42
		radius *= .51
	}
	return hair.Strand{
		Coverage: min(1, coverage), Flow: site.ChartFlow(spec.flow(p, high, part)),
		Length: length, Radius: radius,
		RootLift: .28 + .10*high + .08*grain,
		TipLift:  -.18 - 6.0*length + .09*grain,
		Sweep:    .17*math.Tanh(part/.011) + .17*grain,
		Wave:     .08 + .29*spec.Curl + .09*grain,
	}
}

func (spec ScalpHair) flow(point maths.Vec, high, part float64) maths.Vec {
	// A side part sends the frontal hair away from the part while the
	// temporal and occipital regions lie down. The posterior whorl twists
	// that field only within a small crown patch.
	across := math.Tanh(part / .009)
	side := math.Tanh(point.X / .021)
	low := maths.V(.26*side, -.91, -.34)
	top := maths.V(.82*across, -.10, -.64)
	flow := mixPoint(low, top, high)
	delta := maths.V(point.X-.014-spec.Part*.28, 0, point.Z+.030)
	hand := 1.
	if spec.CounterClockwise {
		hand = -1
	}
	swirl := maths.V(-hand*delta.Z+.34*delta.X, -.014, hand*delta.X+.34*delta.Z)
	weight := .84 * high * bell(delta.Len()/.036)
	return mixPoint(flow, swirl.Unit(), weight)
}
