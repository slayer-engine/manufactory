package primates

import (
	"math"

	"github.com/janearc/slayer/bioforms/hair"
	"github.com/janearc/slayer/maths"
)

// mediumCrownPins gathers the scalp sweep above each crown guide.
// Nearby follicles share its rise and converge gradually across the
// course. Their independent attachment and spread persist below it.
func (spec ScalpHair) mediumCrownPins(guides mediumGuides, site hair.Site, heading maths.Vec,
	edge scalpEdge, part float64,
) hair.GuidePins {
	point, normal := site.Chart, site.ChartNormal
	dome := maths.Smooth(1.630, 1.676, point.Y)
	dome *= maths.Smooth(.024, .038, math.Abs(part)) * maths.Smooth(.019, .030, edge.depth)
	if dome == 0 {
		return hair.GuidePins{}
	}

	first, second := guides.field.Weights(site, mediumSide(part)).Leaders()
	weight := dome * maths.Smooth(.022, .24, first.Share-second.Share)
	if weight < .01 {
		return hair.GuidePins{}
	}
	lock := guides.main[first.Anchor]
	course := heading.Sub(normal.Scale(heading.Dot(normal))).Unit()
	if course == (maths.Vec{}) {
		return hair.GuidePins{}
	}
	across := normal.Cross(course).Unit()
	converge := lock.root.Sub(point).Dot(across)
	converge = max(-.020, min(.020, converge))
	fullness := .5 + lock.lift/.0038
	pin := func(step, closeIn, lift, share float64) hair.GuidePin {
		target := point.Add(course.Scale(step)).
			Add(across.Scale(closeIn * converge)).
			Add(normal.Scale(.005))
		attachment, on, ok := guides.pins.Project(target, lift, share*weight)
		if !ok || on.Sub(target).Len() > .018 || part*spec.mediumPart(on) < 0 ||
			spec.Line.edge(on, spec.Seed).depth < .007 {
			return hair.GuidePin{}
		}
		return attachment
	}
	return hair.GuidePins{
		Lead: pin(.018, .32, .003+.010*fullness, .72),
		Bend: pin(.036, .66, .006+.023*fullness, .66),
	}
}
