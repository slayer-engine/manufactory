package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

type limbSection struct {
	at, width, depth, bend float64
	centre                 maths.Vec
}

type limbSweep struct {
	rim      []int
	stations []limbSection
	site     proportionSite
	across   func(bend float64) maths.Vec
	forward  func(bend float64) maths.Vec
	detail   func(point maths.Vec, at, sine, cosine float64) maths.Vec
	weight   func(at float64, point maths.Vec, root jointWeights) jointWeights
	blendEnd float64
	rows     int
}

func (model *humanMesh) sweep(limb limbSweep) []int {
	first := limb.stations[0]
	angles := model.angles(limb.rim, model.centre(limb.rim), limb.across(first.bend),
		limb.forward(first.bend), first.width, first.depth)
	offsets := make([]maths.Vec, len(limb.rim))
	for i, index := range limb.rim {
		offsets[i] = model.vertices[index].point.Sub(limb.point(first, angles.near[i]))
	}
	previous := limb.rim
	for row := 1; row <= limb.rows; row++ {
		at := float64(row) / float64(limb.rows)
		ring := limbSectionAt(limb.stations, at)
		round := maths.Smooth(0, .52, at)
		carry := 1 - maths.Smooth(0, limb.blendEnd, at)
		site := limb.site
		site.attachment = 1 - carry
		next := make([]int, len(previous))
		for i, index := range limb.rim {
			point := limb.point(ring, angles.angle(i, round)).Add(offsets[i].Scale(carry))
			root := model.vertices[index].weights
			next[i] = model.limbPoint(point, limb.weight(at, point, root), site)
		}
		model.connect(previous, next)
		previous = next
	}
	return turnRim(previous, angles.front)
}

func (limb limbSweep) point(ring limbSection, angle float64) maths.Vec {
	sine, cosine := math.Sincos(angle)
	point := ring.centre.Add(limb.across(ring.bend).Scale(ring.width * sine)).
		Add(limb.forward(ring.bend).Scale(ring.depth * cosine))
	return limb.detail(point, ring.at, sine, cosine)
}

func hermite(start, end, from, to, share float64) float64 {
	square := share * share
	cube := share * square
	return (2*cube-3*square+1)*start + (cube-2*square+share)*from +
		(-2*cube+3*square)*end + (cube-square)*to
}

func limbSectionAt(stations []limbSection, at float64) limbSection {
	index := 0
	for index < len(stations)-2 && at > stations[index+1].at {
		index++
	}
	start, end := stations[index], stations[index+1]
	before := stations[max(0, index-1)]
	after := stations[min(len(stations)-1, index+2)]
	span := end.at - start.at
	share := (at - start.at) / span
	value := func(first, left, right, last float64) float64 {
		from := span * (right - first) / (end.at - before.at)
		to := span * (last - left) / (after.at - start.at)
		return hermite(left, right, from, to, share)
	}
	return limbSection{at: at, width: value(before.width, start.width, end.width, after.width),
		depth: value(before.depth, start.depth, end.depth, after.depth),
		bend:  value(before.bend, start.bend, end.bend, after.bend),
		centre: maths.V(value(before.centre.X, start.centre.X, end.centre.X, after.centre.X),
			value(before.centre.Y, start.centre.Y, end.centre.Y, after.centre.Y),
			value(before.centre.Z, start.centre.Z, end.centre.Z, after.centre.Z))}
}

func (anatomy humanAnatomy) arm(model *humanMesh, side humanSide, boundary skinBoundary) {
	stations := []limbSection{
		{0, .057, .055, 0, model.centre(boundary.rim)},
		{.11, .048, .048, .83, side.at(.220, 1.305, -.011)},
		{.24, .044, .044, 1.40, side.at(.226, 1.222, -.015)},
		{.37, .035, .036, 1.45, side.at(.226, 1.129, -.021)},
		{.48, .029, .029, 1.40, side.elbow()},
		{.56, .033, .035, 1.44, side.at(.239, 1.012, -.018)},
		{.70, .027, .030, 1.49, side.at(.248, .932, -.009)},
		{.87, .017, .024, 1.53, side.wrist()},
		{.93, .018, .036, 1.55, side.at(.255, .783, -.002)},
		{1, .014, .040, math.Pi / 2, side.at(.260, .742, 0)},
	}
	end := model.connectedSweep(limbSweep{
		stations: stations, rows: 106, blendEnd: .235,
		site: proportionSite{part: armPart, side: side.sign},
		across: func(bend float64) maths.Vec {
			return maths.V(-math.Sin(bend), -side.sign*math.Cos(bend), 0)
		},
		forward: func(float64) maths.Vec { return maths.ZAxis },
		detail:  side.armDetail, weight: side.armWeight,
	}, boundary, .078)
	model.fan(end, side.handDigits())
}

func (side humanSide) armDetail(point maths.Vec, at, sine, cosine float64) maths.Vec {
	point.Z += .006 * bell((at-.29)/.12) * maths.Smooth(.14, .9, cosine)
	point.Z -= .005 * bell((at-.48)/.035) * maths.Smooth(.22, .96, -cosine)
	// The thenar eminence meets a higher, more anterior thumb root.
	thumb := maths.Smooth(.53, .94, cosine) * maths.Smooth(.88, 1, at)
	point.Y += .034 * thumb
	point.X -= side.sign * .011 * thumb
	point.Z += .006 * thumb
	return point
}

func (side humanSide) armWeight(at float64, point maths.Vec, root jointWeights) jointWeights {
	switch {
	case at < .24:
		return jointWeights{"thorax", side.name("upper-arm"),
			mix(root.share, 1, maths.Smooth(0, .24, at))}
	case point.Y > .933:
		return jointWeights{side.name("upper-arm"), side.name("forearm"),
			1 - maths.Smooth(1.017, 1.104, point.Y)}
	default:
		return jointWeights{side.name("forearm"), side.name("hand"),
			1 - maths.Smooth(.795, .854, point.Y)}
	}
}

func (anatomy humanAnatomy) leg(model *humanMesh, side humanSide, rim []int) {
	stations := []limbSection{
		{0, .087, .090, 0, side.at(.089, .787, -.010)},
		{.10, .081, .090, 0, side.at(.092, .720, -.015)},
		{.23, .070, .076, 0, side.at(.094, .629, -.015)},
		{.37, .052, .057, 0, side.at(.091, .530, .003)},
		{.48, .043, .043, 0, side.knee()},
		{.57, .044, .052, 0, side.at(.090, .375, -.024)},
		{.65, .048, .052, 0, side.at(.093, .303, -.025)},
		{.76, .034, .039, 0, side.at(.099, .193, -.013)},
		{.84, .027, .030, .04, side.at(.098, .104, -.007)},
		{.89, .034, .044, .55, side.at(.098, .059, .002)},
		{.93, .039, .038, 1.18, side.at(.098, .037, .044)},
		{.97, .043, .027, 1.51, side.at(.098, .025, .082)},
		{1, .047, .018, math.Pi / 2, side.at(.098, .023, .119)},
	}
	end := model.sweep(limbSweep{
		rim: rim, stations: stations, rows: 126, blendEnd: .16,
		site:   proportionSite{part: legPart, side: side.sign},
		across: func(float64) maths.Vec { return maths.XAxis.Neg() },
		forward: func(bend float64) maths.Vec {
			return maths.V(0, math.Sin(bend), math.Cos(bend))
		},
		detail: func(point maths.Vec, at, sine, cosine float64) maths.Vec {
			return anatomy.perineum(side.legDetail(point, at, sine, cosine))
		},
		weight: side.legWeight,
	})
	model.fan(turnRim(end, len(end)/4), side.footDigits())
}

func (side humanSide) legDetail(point maths.Vec, at, sine, cosine float64) maths.Vec {
	point.Z += .0095 * bell((at-.482)/.039) * bell(sine/.59) * maths.Smooth(.19, .90, cosine)
	point.Z -= .0065 * bell((at-.632)/.074) * maths.Smooth(.25, .91, -cosine)
	point.X -= side.sign * .0064 * bell((at-.565)/.070) * maths.Smooth(.40, .95, side.sign*sine)
	point.Y += .010 * bell((at-.946)/.030) * maths.Smooth(.20, .88, sine*side.sign) *
		maths.Smooth(.22, .90, -cosine)
	point.Y = math.Max(0, point.Y)
	return point
}

func (side humanSide) legWeight(at float64, point maths.Vec, root jointWeights) jointWeights {
	switch {
	case at < .20:
		return jointWeights{"pelvis", side.name("thigh"),
			mix(root.share, 1, maths.Smooth(0, .20, at))}
	case at < .72:
		return jointWeights{side.name("thigh"), side.name("shin"),
			1 - maths.Smooth(.398, .502, point.Y)}
	default:
		return jointWeights{side.name("shin"), side.name("foot"), maths.Smooth(.82, .947, at)}
	}
}
