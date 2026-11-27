package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
)

type mediumTargets struct{ release, tip, heading maths.Vec }

type mediumGuides struct {
	field        *hair.SurfaceGuides
	main, margin []mediumTargets
}

func (spec ScalpHair) mediumGuideField(surface hair.Surface) (mediumGuides, error) {
	field, err := hair.NewSurfaceGuides(hair.GuideFieldSpec{
		Surface: surface,
		Seed:    noise.Mix(spec.Seed ^ 0x6d69646c6f636b),
		Spacing: .026,
		Region: func(point maths.Vec) int {
			if point.Y < 1.512 {
				return -1
			}
			edge := spec.Line.edge(point, spec.Seed)
			if edge.depth < -.012 || edge.ear < .12 {
				return -1
			}
			return mediumSide(spec.mediumPart(point))
		},
	})
	if err != nil {
		return mediumGuides{}, err
	}
	guides := mediumGuides{field: field}
	for _, anchor := range field.Anchors() {
		point := anchor.Point
		edge := spec.Line.edge(point, spec.Seed)
		inside := maths.Smooth(.002, .025, edge.depth)
		shape := spec.mediumShape(point, anchor.Normal, inside, 0)
		guides.main = append(guides.main, spec.mediumTargets(point, anchor.Normal, shape))
		shape.trim = .16
		guides.margin = append(guides.margin, spec.mediumTargets(point, anchor.Normal, shape))
	}
	return guides, nil
}

func (spec ScalpHair) mediumShape(point, normal maths.Vec, inside, grain float64) mediumReach {
	part := spec.mediumPart(point)
	extent := mediumPartExtent(point)
	high := maths.Smooth(1.580, 1.685, point.Y)
	return mediumReach{
		side: math.Copysign(1, part), inside: inside, grain: grain,
		crown:    min(1, max(0, normal.Y)) * high,
		behind:   maths.Smooth(.002, .071, -point.Z) * (1 - .48*extent),
		lock:     noise.Gradient(spec.Seed+34, 32*point.X, 32*point.Y, 32*point.Z),
		nearLine: extent * (1 - maths.Smooth(.0012, .017, math.Abs(part))),
	}
}

func mediumPartExtent(point maths.Vec) float64 {
	return maths.Smooth(-.029, -.004, point.Z) * maths.Smooth(1.600, 1.646, point.Y)
}

func mediumSide(part float64) int {
	if part < 0 {
		return 0
	}
	return 1
}

// blend gives neighboring strands shared release and end curves while
// varying the loose tips independently. Toward the nape, more of the
// local field remains so the part separator does not create a rear seam.
func (guides mediumGuides) blend(site hair.Site, shape mediumReach, local mediumTargets, population scalpPopulation) mediumTargets {
	if population == scalpLoose {
		return local
	}
	targets := guides.main
	if population == scalpMargin {
		targets = guides.margin
	}
	var release, tip, heading maths.Vec
	total := 0.
	for _, choice := range guides.field.Weights(site, mediumSide(shape.side)) {
		if choice.Share == 0 {
			continue
		}
		target := targets[choice.Anchor]
		release = release.Add(target.release.Scale(choice.Share))
		tip = tip.Add(target.tip.Scale(choice.Share))
		heading = heading.Add(target.heading.Scale(choice.Share))
		total += choice.Share
	}
	if total == 0 {
		return local
	}
	share := .76 - .38*shape.behind
	return mediumTargets{
		mixPoint(local.release, release, share),
		mixPoint(local.tip, tip, share),
		mixPoint(local.heading, heading, share).Unit(),
	}
}

// mediumHeading gives each guide an initial tangent in the chart. Close
// to the parted line growth follows the scalp towards the back before
// the guide bends out toward the temple.
func mediumHeading(point, normal, release maths.Vec, shape mediumReach) maths.Vec {
	toward := release.Sub(point)
	direction := toward.Add(maths.V(.025*shape.side*(1-shape.behind), .028*shape.crown, -.012))
	direction = direction.Sub(normal.Scale(direction.Dot(normal))).Unit()
	return mixPoint(direction, scalpCourse(normal), .66*shape.nearLine).Unit()
}
