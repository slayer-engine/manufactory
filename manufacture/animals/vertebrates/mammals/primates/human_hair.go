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

// ScalpHair describes a short swept scalp groom. Length is the scale of
// its longest guide, and Radius its widest shaft radius, both in metres.
// Density is candidate shafts per square metre. Zero uses the reference
// budget. Part shifts the part sideways. Curl varies the shaft wave.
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
	layers := make([]hair.Layer, 0, 4)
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
		spec.Length = .058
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
	clumps := hair.Clumps{Seed: noise.Mix(spec.Seed), Spacing: .017}
	layer := func(kind scalpPopulation, seed uint64, density float64, segments, sides int) hair.Layer {
		return hair.Layer{
			Seed: seed, Density: density * spec.Density, Segments: segments, Sides: sides,
			Material: spec.Material, FaceFilter: scalpFace, SkinGap: .00026,
			Profile: func(site hair.Site) hair.Strand { return spec.strand(site, kind, clumps) },
		}
	}
	return []hair.Layer{
		layer(scalpMain, spec.Seed, 1, 7, 4),
		layer(scalpFringe, noise.Mix(spec.Seed^0x7363616c702d6564), .30, 4, 3),
		layer(scalpLoose, noise.Mix(spec.Seed^0x686169722d746970), .016, 7, 3),
	}, nil
}

type scalpPopulation uint8

const (
	scalpMain scalpPopulation = iota
	scalpFringe
	scalpLoose
)

func scalpFace(points [3]maths.Vec) bool {
	return max(points[0].Y, points[1].Y, points[2].Y) >= 1.512
}

// edge gives clearance inside the frontal, temporal and nape line. The
// wider pre-auricular transition rounds the hairline before each ear.
func (line Hairline) edge(point maths.Vec, grain float64) (distance, ear float64) {
	angle := math.Atan2(point.X, point.Z-.010)
	fromFront := math.Abs(angle)
	forward := math.Cos(angle)
	forehead := maths.Smooth(0, .88, forward)
	back := maths.Smooth(.04, .94, -forward)
	recess := bell((fromFront - .80) / .39)
	peak := bell(angle / .18)
	temple := bell((fromFront - 1.18) / .33)
	boundary := 1.589 + (.032+line.FrontRise)*forehead -
		(.046-line.NapeRise)*back + line.TempleRecession*recess -
		line.Peak*peak + line.Asymmetry*math.Sin(angle) + .006*temple
	ear = maths.Smooth(.80, 1.20, math.Hypot((fromFront-1.65)/.23, (point.Y-1.552)/.036))
	return point.Y - boundary + .0035*grain, ear
}

func (spec ScalpHair) strand(site hair.Site, population scalpPopulation, clumps hair.Clumps) hair.Strand {
	p := site.Chart
	grain := noise.Gradient(spec.Seed, 391*p.X, 391*p.Y, 391*p.Z)
	distance, ear := spec.Line.edge(p, grain)
	inner := maths.Smooth(0, .019, distance)
	high := maths.Smooth(1.586, 1.668, p.Y)
	part := spec.partDistance(p)
	partWeight := maths.Smooth(-.027, .016, p.Z) * maths.Smooth(1.598, 1.649, p.Y)
	closeToPart := 1 - maths.Smooth(.0005, .0016, math.Abs(part))
	coverage := maths.Smooth(-.0014, .0042, distance) * ear *
		(1 - .09*partWeight*closeToPart) * (.84 + .16*high) * (.95 + .05*grain)
	if population == scalpFringe {
		coverage = maths.Smooth(-.0045, .001, distance) *
			(1 - maths.Smooth(.004, .012, distance)) * ear
	} else if population == scalpLoose {
		coverage *= maths.Smooth(.16, .60, high) * inner
	}
	if coverage <= 0 {
		return hair.Strand{}
	}

	authored := spec.flow(site, high, part, partWeight)
	flow := site.ChartFlow(authored).Unit()
	anchor := clumps.Target(p)
	lock := noise.Gradient(spec.Seed+39, 39*anchor.X, 39*anchor.Y, 39*anchor.Z)
	length := spec.Length * (.54 + .46*high) * (.72 + .28*inner) * (.87 + .055*grain + .075*lock)
	radius := spec.Radius * (.69 + .23*inner + .08*grain)
	// Retain a little separation at each root. Only the free length
	// turns toward the shared target, and the roots stay independent.
	transverse := site.ChartNormal.Cross(authored).Unit()
	pull := anchor.Sub(p).Dot(transverse) / length
	pull = max(-.16, min(.16, .76*pull)) * (.62 + .38*inner)
	guide := spec.shaftGuide(high, grain, lock, pull, population)
	switch population {
	case scalpFringe:
		length *= .37
		radius *= .53
	case scalpLoose:
		radius *= .68
	}
	return hair.Strand{Coverage: min(1, coverage), Flow: flow, Length: length, Radius: radius, Guide: guide}
}

func (spec ScalpHair) partDistance(point maths.Vec) float64 {
	bend := .011 * maths.Smooth(-.035, .080, point.Z)
	irregular := noise.Gradient(spec.Seed+11, point.Z*111, 0, 0)
	line := spec.Part + bend + .004*math.Sin(36*(point.Z+.018)) + .0032*irregular
	return point.X - line
}

func (spec ScalpHair) shaftGuide(high, grain, lock, pull float64, population scalpPopulation) hair.Guide {
	wave := (.035 + .10*spec.Curl) * grain
	lift := .19 + .16*high + .045*grain
	switch population {
	case scalpFringe:
		return hair.Guide{
			Lead: maths.V(.21, .09, .025*grain),
			Bend: maths.V(.58, .06, .27*pull+wave),
			Tip:  maths.V(.91, -.09, .41*pull+.035*grain),
		}
	case scalpLoose:
		return hair.Guide{
			Lead: maths.V(.19, lift+.06, .021*grain),
			Bend: maths.V(.56, .34+.16*high, .095*grain),
			Tip:  maths.V(.81, .16+.18*high, .16*grain),
		}
	default:
		return hair.Guide{
			Lead: maths.V(.19, lift, .016*grain+.10*pull),
			Bend: maths.V(.61, .27+.16*high+.075*lock+.025*grain, .75*pull+wave),
			Tip:  maths.V(.92, -.12+.17*high+.056*lock+.043*grain, pull+.040*grain),
		}
	}
}
