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
	againstPart := spec.mediumPart(point)
	partExtent := maths.Smooth(-.029, -.004, point.Z) * maths.Smooth(1.600, 1.646, point.Y)
	nearPart := 1 - maths.Smooth(.00030, .00155, math.Abs(againstPart))
	covered := edge.coverage(root.population) * (1 - .32*partExtent*nearPart)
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

	anchor := root.locks.BlendTarget(point, .0048)
	lock := noise.Gradient(spec.Seed+34, 32*anchor.X, 32*anchor.Y, 32*anchor.Z)
	side := math.Copysign(1, againstPart)
	crown := min(1, max(0, site.ChartNormal.Y)) * high
	behind := maths.Smooth(.002, .071, -point.Z) * (1 - .48*partExtent)
	nearLine := partExtent * (1 - maths.Smooth(.0012, .017, math.Abs(againstPart)))
	reach := mediumReach{side: side, crown: crown, behind: behind, inside: inside,
		grain: grain, lock: lock, nearLine: nearLine}
	taper := hair.ShaftTaper{Start: .84 + .017*lock, TipShare: .48}
	if root.population == scalpMargin {
		radius *= .78
		reach.trim = .16
		taper = hair.ShaftTaper{Start: .73, TipShare: .34}
	} else if root.population == scalpLoose {
		radius *= .72
		reach.trim = -.07
		taper = hair.ShaftTaper{}
	}

	release, end := spec.mediumTargets(point, anchor, reach)
	flow, guide, length := spec.mediumArc(site, release, end, reach)
	return hair.Strand{
		Coverage: covered, Flow: flow, Radius: radius, Length: length,
		Guide: guide, Taper: taper, SkinFollow: .55 + .21*behind,
	}
}

type mediumReach struct {
	side, crown, behind, inside float64
	grain, lock, trim, nearLine float64
}

// mediumTargets lays out the end of the scalp sweep and the end of the
// hanging lock. In front, hair moves outward then behind the temples.
// At the occiput it continues down the back alongside adjacent locks.
func (spec ScalpHair) mediumTargets(point, anchor maths.Vec, shape mediumReach) (maths.Vec, maths.Vec) {
	group := anchor.Sub(point)
	nape := shape.behind * (1 - shape.crown)
	length := mix(mix(spec.SideLength, spec.NapeLength, nape), spec.Length, shape.crown)
	length *= (.82 + .18*shape.inside) * (1 - shape.trim)
	sideX := shape.side * (.086 + .012*shape.crown + .005*shape.lock)
	turn := math.Copysign(.008*shape.crown, point.X+.008)
	if spec.CounterClockwise {
		turn = -turn
	}
	backX := point.X*.90 + .005*shape.side + .46*group.X + turn
	release := maths.V(
		mix(sideX, backX, shape.behind),
		point.Y-.011-.27*length+.004*shape.lock+.002*shape.grain,
		mix(.37*point.Z-.023, min(-.074, point.Z-.010), shape.behind)+.56*group.Z,
	)
	cut := 1.529 - .31*length - .012*nape
	drop := mix(release.Y-.40*length, cut, .64) + .012*shape.lock + .004*shape.grain
	drop = min(release.Y-.020, drop)
	tuck := .005 + .006*shape.lock
	backDepth := -.072 - .20*(drop-1.481)
	end := maths.V(
		mix(sideX-shape.side*tuck, backX*.93, shape.behind)+.64*group.X,
		drop,
		mix(release.Z-.010, backDepth, shape.behind)+.44*group.Z+.003*shape.grain,
	)
	return release, end
}

// mediumArc maps the authored offsets into a physical follicle frame.
// It makes the base cubic leave the surface smoothly, then gives the
// second cubic the same join tangent and independently shaped ends.
func (spec ScalpHair) mediumArc(site hair.Site, release, end maths.Vec, shape mediumReach) (maths.Vec, hair.Guide, float64) {
	point, normal := site.Chart, site.Normal
	first := release.Sub(point)
	direction := first.Add(maths.V(.025*shape.side*(1-shape.behind)*(1-.75*shape.nearLine),
		.028*shape.crown, -.012-.023*shape.nearLine))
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
	rear := site.ChartVector(maths.V(0, 0, -1)).Dot(transverse)
	lift := .006 + .007*shape.crown + .003*shape.lock - .008*shape.trim
	lead := maths.V((.24-.079*shape.nearLine)*join.X, lift,
		.12*join.Z+.018*shape.nearLine*rear)
	bend := maths.V(.73*join.X, .55*join.Y+.010+.010*shape.crown+.006*shape.lock, .78*join.Z)
	tail := last.Scale(.73).Add(join.Scale(.27))
	tail.Y += .005 + .003*shape.lock
	const split = .55
	start := join.Add(join.Sub(bend).Scale((1 - split) / split))
	length := max(lead.Len(), bend.Len(), join.Len(), start.Len(), tail.Len(), last.Len()) + .0002
	unit := 1 / length
	width := .053 * spec.Curl * (.45 + .55*shape.inside)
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

// mediumPart turns laterally from the forehead before losing the line
// in the crown. Its offsets are small on the scale of the style.
func (spec ScalpHair) mediumPart(point maths.Vec) float64 {
	stagger := noise.Gradient(spec.Seed+27, 92*point.Z, .61, 0)
	bend := .006 * math.Sin(54*(point.Z+.012))
	return spec.partDistance(point) - bend - .0027*stagger
}
