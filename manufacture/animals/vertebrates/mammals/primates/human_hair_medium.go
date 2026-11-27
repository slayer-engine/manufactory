package primates

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

func (spec ScalpHair) mediumLayers() ([]hair.Layer, error) {
	if spec.Density == 0 {
		spec.Density = 370_000
	}
	if spec.Length == 0 {
		spec.Length = .234
	}
	if spec.SideLength == 0 {
		spec.SideLength = .171
	}
	if spec.NapeLength == 0 {
		spec.NapeLength = .110
	}
	if spec.Radius == 0 {
		spec.Radius = .000076
	}
	if spec.Wavelength == 0 {
		spec.Wavelength = .142
	}
	if spec.Material == nil || !between(spec.Density, 15_000, 850_000) ||
		!between(spec.Length, .12, .34) || !between(spec.SideLength, .09, .28) ||
		!between(spec.NapeLength, .05, .22) || !between(spec.Radius, .000015, .00015) ||
		!between(spec.Part, -.038, .038) || !between(spec.Wavelength, .07, .30) ||
		!between(spec.Curl, 0, 1) || !spec.Line.valid() {
		return nil, fmt.Errorf("adult human: medium hair requires a material and supported cut controls")
	}
	locks := hair.Clumps{Seed: noise.Mix(spec.Seed ^ 0x6d69646c6f636b), Spacing: .023}
	layer := func(population scalpPopulation, seed uint64, count float64, steps, sides int) hair.Layer {
		return hair.Layer{
			Seed: seed, Density: count * spec.Density, Segments: steps, Sides: sides,
			Material: spec.Material, FaceFilter: scalpFace, SkinGap: .00025,
			Profile: func(site hair.Site) hair.Strand {
				return spec.mediumStrand(mediumRoot{site: site, population: population, locks: locks})
			},
		}
	}
	return []hair.Layer{
		layer(scalpMain, spec.Seed, 1, 14, 4),
		layer(scalpMargin, noise.Mix(spec.Seed^0x66726f6e746c696e), .28, 8, 3),
		layer(scalpFringe, noise.Mix(spec.Seed^0x6d656469756d6564), .42, 4, 3),
		layer(scalpLoose, noise.Mix(spec.Seed^0x6d656469756d7469), .017, 14, 3),
	}, nil
}

type mediumRoot struct {
	site       hair.Site
	population scalpPopulation
	locks      hair.Clumps
}

func (spec ScalpHair) mediumStrand(root mediumRoot) hair.Strand {
	site := root.site
	point := site.Chart
	edge := spec.Line.edge(point, spec.Seed)
	inside := maths.Smooth(.002, .025, edge.depth)
	high := maths.Smooth(1.580, 1.685, point.Y)
	againstPart := spec.partDistance(point)
	partExtent := maths.Smooth(-.041, -.019, point.Z) * maths.Smooth(1.598, 1.651, point.Y)
	nearPart := 1 - maths.Smooth(.00065, .0029, math.Abs(againstPart))
	covered := edge.coverage(root.population) * (1 - .74*partExtent*nearPart)
	if root.population == scalpLoose {
		covered *= inside * high
	}
	if covered <= 0 {
		return hair.Strand{}
	}

	grain := noise.Gradient(spec.Seed+71, 311*point.X, 311*point.Y, 311*point.Z)
	radius := spec.Radius * (.66 + .26*inside + .08*grain)
	if root.population == scalpFringe {
		direction := spec.flow(site, high, againstPart, partExtent, .18*grain)
		return hair.Strand{
			Coverage: covered, Flow: site.ChartFlow(direction),
			Length: .0045 + .004*inside + .0019*grain, Radius: .49 * radius,
			Guide: spec.shaftGuide(.15, grain, 0, 0, scalpFringe), SkinFollow: .8,
		}
	}

	anchor := root.locks.BlendTarget(point, .0053)
	lock := noise.Gradient(spec.Seed+34, 32*anchor.X, 32*anchor.Y, 32*anchor.Z)
	side := math.Copysign(1, againstPart)
	crown := max(0, site.ChartNormal.Y) * high
	behind := maths.Smooth(.002, .071, -point.Z) * (1 - .48*partExtent)
	reach := mediumReach{side: side, crown: crown, behind: behind, inside: inside, grain: grain, lock: lock}
	if root.population == scalpMargin {
		radius *= .78
		reach.trim = .23
	} else if root.population == scalpLoose {
		radius *= .72
		reach.trim = -.09
	}

	release, end := spec.mediumTargets(point, anchor, reach)
	flow, guide, length := spec.mediumArc(site, release, end, reach)
	return hair.Strand{
		Coverage: covered, Flow: flow, Radius: radius, Length: length,
		Guide: guide, SkinFollow: .43 + .24*(1-crown),
	}
}

type mediumReach struct {
	side, crown, behind, inside float64
	grain, lock, trim           float64
}

// mediumTargets lays out the end of the scalp sweep and the end of the
// hanging lock. In front, hair moves outward then behind the temples.
// At the occiput it continues down the back alongside adjacent locks.
func (spec ScalpHair) mediumTargets(point, anchor maths.Vec, shape mediumReach) (maths.Vec, maths.Vec) {
	group := anchor.Sub(point)
	nape := shape.behind * (1 - shape.crown)
	length := mix(mix(spec.SideLength, spec.NapeLength, nape), spec.Length, shape.crown)
	length *= (.82 + .18*shape.inside) * (1 - shape.trim)
	sideX := shape.side * (.094 + .010*shape.crown + .0035*shape.lock)
	turn := math.Copysign(.008*shape.crown, point.X+.008)
	if spec.CounterClockwise {
		turn = -turn
	}
	backX := point.X*.88 + .007*shape.side + .25*group.X + turn
	release := maths.V(
		mix(sideX, backX, shape.behind),
		point.Y-.014-.29*length+.003*shape.grain,
		mix(.38*point.Z-.021, min(-.088, point.Z-.019), shape.behind)+.39*group.Z,
	)
	tuck := .011 + .005*shape.lock
	end := maths.V(
		mix(sideX-shape.side*tuck, backX*1.09, shape.behind)+.40*group.X,
		release.Y-.42*length+.008*shape.lock+.007*shape.grain,
		release.Z-.014+.36*group.Z+.005*shape.grain,
	)
	return release, end
}

// mediumArc maps the authored offsets into a physical follicle frame.
// It makes the base cubic leave the surface smoothly, then gives the
// second cubic the same join tangent and independently shaped ends.
func (spec ScalpHair) mediumArc(site hair.Site, release, end maths.Vec, shape mediumReach) (maths.Vec, hair.Guide, float64) {
	point, normal := site.Chart, site.Normal
	first := release.Sub(point)
	direction := first.Add(maths.V(.032*shape.side*(1-shape.behind), .031*shape.crown, -.012))
	flow := site.ChartFlow(direction)
	flow = flow.Sub(normal.Scale(flow.Dot(normal))).Unit()
	if flow == (maths.Vec{}) {
		away := site.ChartFlow(scalpCourse(site.ChartNormal))
		flow = away.Sub(normal.Scale(away.Dot(normal))).Unit()
	}
	transverse := normal.Cross(flow).Unit()
	local := func(target maths.Vec) maths.Vec {
		offset := site.ChartVector(target.Sub(point))
		return maths.V(offset.Dot(flow), offset.Dot(normal), offset.Dot(transverse))
	}
	join := local(release)
	join.X = max(.012, join.X)
	last := local(end)
	lead := maths.V(.24*join.X, .008+.013*shape.crown-.012*shape.trim, .12*join.Z)
	bend := maths.V(.73*join.X, .53*join.Y+.013+.013*shape.crown, .80*join.Z)
	tail := last.Scale(.73).Add(join.Scale(.27))
	tail.Y += .008 + .002*shape.grain
	const split = .55
	start := join.Add(join.Sub(bend).Scale((1 - split) / split))
	length := max(lead.Len(), bend.Len(), join.Len(), start.Len(), tail.Len(), last.Len()) + .0002
	unit := 1 / length
	width := .068 * spec.Curl * (.45 + .55*shape.inside)
	guide := hair.Guide{
		Lead: lead.Scale(unit), Bend: bend.Scale(unit), Tip: join.Scale(unit),
		Tail: hair.GuideTail{At: split, Bend: tail.Scale(unit), Tip: last.Scale(unit)},
		Wave: hair.GuideWave{
			Width: width, Height: .34 * width, Turns: min(2, length/spec.Wavelength),
			Phase: 1.7*shape.lock + .60*shape.grain,
		},
	}
	return flow, guide, length
}
