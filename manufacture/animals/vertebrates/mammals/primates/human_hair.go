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
	clumps := hair.Clumps{Seed: noise.Mix(spec.Seed), Spacing: .014}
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
// pre-auricular shelf and pinna notch break up the lateral outline.
func (line Hairline) edge(point maths.Vec, grain float64) (distance, ear float64) {
	angle := math.Atan2(point.X, point.Z-.010)
	fromFront := math.Abs(angle)
	forward := math.Cos(angle)
	forehead := maths.Smooth(0, .88, forward)
	back := maths.Smooth(.04, .94, -forward)
	recess := bell((fromFront - .80) / .39)
	peak := bell(angle / .18)
	sideburn := bell((fromFront - 1.23) / .26)
	boundary := 1.589 + (.032+line.FrontRise)*forehead -
		(.046-line.NapeRise)*back + line.TempleRecession*recess -
		line.Peak*peak + line.Asymmetry*math.Sin(angle) - .008*sideburn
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
	partWeight := maths.Smooth(-.034, .002, p.Z) * maths.Smooth(1.596, 1.647, p.Y)
	closeToPart := 1 - maths.Smooth(.00065, .0025, math.Abs(part))
	coverage := maths.Smooth(-.0014, .0042, distance) * ear *
		(1 - .25*partWeight*closeToPart) * (.84 + .16*high) * (.95 + .05*grain)
	if population == scalpFringe {
		coverage = maths.Smooth(-.0045, .001, distance) *
			(1 - maths.Smooth(.004, .012, distance)) * ear
	} else if population == scalpLoose {
		coverage *= maths.Smooth(.16, .60, high) * inner
	}
	if coverage <= 0 {
		return hair.Strand{}
	}

	flow := site.ChartFlow(spec.flow(p, high, part, partWeight)).Unit()
	length := spec.Length * (.54 + .46*high) * (.72 + .28*inner) * (.92 + .08*grain)
	radius := spec.Radius * (.69 + .23*inner + .08*grain)
	transverse := site.Normal.Cross(flow).Unit()
	// Retain a little separation at each root. Only the free length
	// turns toward the shared target, and the roots stay independent.
	delta := clumps.Target(p).Sub(p)
	pull := site.ChartFlow(delta).Dot(transverse) / length
	pull = max(-.13, min(.13, .56*pull)) * (.62 + .38*inner)
	guide := spec.shaftGuide(high, grain, pull, population)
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

func (spec ScalpHair) flow(point maths.Vec, high, part, partWeight float64) maths.Vec {
	// The part affects the upper front of the scalp. Near its centre
	// most shafts lead backward and gradually drift apart. At the sides
	// and around the nape the shafts lie down and back.
	split := math.Tanh(part / .017)
	side := math.Tanh(point.X / .026)
	low := maths.V(.28*side, -.91, -.55)
	top := maths.V(.22+.66*split*partWeight+.19*side*(1-partWeight), -.06, -.97)
	flow := mixPoint(low, top, high)

	delta := maths.V(point.X-.016-spec.Part*.24, 0, point.Z+.033)
	hand := 1.
	if spec.CounterClockwise {
		hand = -1
	}
	swirl := maths.V(-hand*delta.Z+.44*delta.X, -.024, hand*delta.X+.44*delta.Z)
	weight := .74 * high * bell(delta.Len()/.039) * maths.Smooth(.002, .012, delta.Len())
	return flow.Add(swirl.Unit().Scale(weight))
}

func (spec ScalpHair) shaftGuide(high, grain, pull float64, population scalpPopulation) hair.Guide {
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
			Bend: maths.V(.61, .25+.17*high+.04*grain, .65*pull+wave),
			Tip:  maths.V(.92, -.14+.17*high+.075*grain, pull+.053*grain),
		}
	}
}
