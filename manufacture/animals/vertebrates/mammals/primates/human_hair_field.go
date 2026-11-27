package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/maths"
)

func (spec ScalpHair) mediumTangentField(surface hair.Surface) (*hair.TangentField, error) {
	return hair.NewTangentField(hair.TangentFieldSpec{
		Surface: surface,
		Domain: func(point maths.Vec) int {
			if point.Y < 1.512 {
				return -1
			}
			edge := spec.Line.edge(point, spec.Seed)
			if edge.depth < -.006 || edge.ear < .08 {
				return -1
			}
			return mediumSide(spec.mediumPart(point))
		},
		Constraint: spec.mediumTangent,
	})
}

// mediumTangent seeds the part, hairline, temple and nape directions.
// The whorl is an explicit turning region with a small fixed core.
func (spec ScalpHair) mediumTangent(point, normal maths.Vec) (maths.Vec, float64) {
	part := spec.mediumPart(point)
	edge := spec.Line.edge(point, spec.Seed)
	side := math.Copysign(1, part)
	rear := scalpCourse(normal)
	tangent := func(direction maths.Vec) maths.Vec {
		return direction.Sub(normal.Scale(direction.Dot(normal))).Unit()
	}
	out := tangent(maths.V(side, 0, 0))
	down := tangent(maths.V(0, -1, 0))
	low := 1 - maths.Smooth(1.583, 1.649, point.Y)
	temple := maths.Smooth(.033, .069, math.Abs(point.X)) * low
	nape := maths.Smooth(.027, .084, -point.Z) * low
	away := .62 * maths.Smooth(.003, .049, math.Abs(part)) * (1 - .68*nape)
	direction := rear.Add(out.Scale(away)).Unit()
	direction = mixPoint(direction, down, min(.89, .70*temple+.68*nape)).Unit()

	before, after := point, point
	before.Z -= .003
	after.Z += .003
	slope := (spec.mediumPart(before) - spec.mediumPart(after)) / .006
	partTangent := tangent(maths.V(-slope, 0, -1))
	alongPart := mediumPartExtent(point) * (1 - maths.Smooth(.002, .016, math.Abs(part)))
	direction = mixPoint(direction, partTangent, .88*alongPart).Unit()

	whorl := maths.V(point.X-.023-.23*spec.Part, 0, point.Z+.044)
	radius := whorl.Len()
	if radius < .0028 && point.Y > 1.645 {
		return maths.Vec{}, 1
	}
	around := tangent(maths.V(whorl.Z, 0, -whorl.X))
	if spec.CounterClockwise {
		around = around.Neg()
	}
	spin := .94 * bell(radius/.031) * maths.Smooth(1.605, 1.656, point.Y) * (1 - alongPart)
	direction = mixPoint(direction, around, spin).Unit()
	hairline := 1 - maths.Smooth(.001, .023, edge.depth)
	weight := min(.96, .12+.71*alongPart+.54*hairline+.42*spin+.19*temple+.21*nape)
	return direction, weight
}

func (spec ScalpHair) fieldMediumStrand(root mediumRoot, covered, inside, grain, radius float64) hair.Strand {
	site := root.site
	shape := spec.mediumShape(site.Chart, site.ChartNormal, inside, grain)
	nape := shape.behind * (1 - shape.crown)
	length := mix(mix(spec.SideLength, spec.NapeLength, nape), spec.Length, shape.crown)
	length *= (.78 + .22*inside) * (1 + .055*grain + .038*shape.lock)
	contact := .043 + .052*shape.crown + .017*shape.nearLine
	lift := .0028 + .0031*shape.crown + .0014*shape.lock
	taper := hair.ShaftTaper{Start: .84 + .017*shape.lock, TipShare: .48}
	switch root.population {
	case scalpMargin:
		length *= mix(.40, .83, inside)
		radius *= .78
		taper = hair.ShaftTaper{Start: .73, TipShare: .34}
	case scalpFringe:
		length = .0045 + .004*inside + .0019*grain
		lift, contact = .0007, length
		radius *= .49
		taper = hair.ShaftTaper{}
	case scalpLoose:
		length *= 1.08
		contact *= .92
		lift *= 1.35
		radius *= .72
		taper = hair.ShaftTaper{}
	}
	lean := -shape.side * math.Tanh(spec.Part/.017)
	fall := maths.V(.085*shape.side*(1-shape.behind), -1,
		-.12+.20*spec.MediumSweep*lean*(1-shape.behind))
	course, err := root.field.Course(site, hair.SurfaceCourseSpec{
		Segments: root.steps, Contact: min(contact, length), Length: length, Lift: lift, Fall: fall,
	})
	if err != nil {
		return hair.Strand{Coverage: covered}
	}
	return hair.Strand{
		Coverage: covered, Flow: site.ChartFlow(scalpCourse(site.ChartNormal)),
		Length: length, Radius: radius, Taper: taper, Course: course,
	}
}
