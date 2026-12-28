package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// A lifting section extends [span, height, nose, chord, thickness] with
// signed camber as a fraction of chord and incidence in degrees. The
// original five values alone still select the rounded vehicle section.
const liftingColumns = 7

// lifting reports whether this foil uses the blade section.
func (spec vehiclePartSpec) lifting() bool {
	return spec.Shape == "foil" && len(spec.Sections) > 0 && len(spec.Sections[0]) == liftingColumns
}

// liftingBounds uses the actual loft so intermediate turns and the
// displaced leading edge count towards the vehicle's extent.
func (item vehiclePart) liftingBounds() (maths.Box, error) {
	spec := item.spec
	if len(spec.Sections) < 2 || len(spec.Sections) > 48 || spec.Panels != nil {
		return maths.Box{}, fmt.Errorf("cambered foil needs 2–48 sections without panels")
	}
	if err := spec.checkCrease(); err != nil {
		return maths.Box{}, err
	}
	for i, r := range spec.Sections {
		if len(r) != liftingColumns || !vehicleValues(r, 10000) || !vehicleDims(r[3], r[4]) ||
			r[4] > r[3] || math.Abs(r[5]) > .2 || math.Abs(r[6]) > 90 ||
			(i > 0 && r[0] <= spec.Sections[i-1][0]) {
			return maths.Box{}, fmt.Errorf("invalid cambered foil section %d: need increasing span, positive chord and thickness, |camber| <= 0.2 and |incidence| <= 90", i+1)
		}
	}
	return railBounds(item.liftingSheet(1)), nil
}

// liftingSheet places the same bowed sections as a turbine blade, here
// with the span along X and the nose towards negative Z.
func (item vehiclePart) liftingSheet(hand float64) sheet {
	spec := item.spec
	shape := geometry.Shaping{Marked: spec.Crease, Lengths: []int{0, 1, 2, 3}}
	return loftedAt(spec.Sections, shape, func(curve geometry.Curve) []geometry.Sample {
		if !item.straight {
			return liftingSamples(curve, shape.Lengths)
		}
		samples := make([]geometry.Sample, len(spec.Sections))
		for i, row := range spec.Sections {
			samples[i] = geometry.Sample{Param: row[0], Station: float64(i), Values: row[1:], Crease: true}
		}
		return samples
	}, func(s geometry.Sample) []maths.Vec {
		v := s.Values
		ring := bowedRing(foilPoints, 0, v[3], v[2], v[4])
		frame := foilFrame(hand*s.Param, v)
		for i, p := range ring {
			ring[i] = frame.Out(maths.V(0, p.X, p.Z+v[2]/4))
		}
		return ring
	})
}

// foilFrame turns a section about its quarter chord. Positive incidence
// raises the nose. Reflection across the centreline leaves this turn alone.
func foilFrame(span float64, v []float64) maths.Subspace {
	pivot := maths.V(span, v[0], v[1]+v[2]/4)
	return maths.NewSubspace(pivot, maths.Rotation(maths.XAxis, v[5]*maths.Degree), 1)
}

// liftingSamples also cuts a straight taper when its sections twist or
// bow by different amounts. Curvature of the plan alone misses both.
func liftingSamples(curve geometry.Curve, lengths []int) []geometry.Sample {
	base := curve.Samples(smoothStep, lengths)
	out := []geometry.Sample{base[0]}
	for i, b := range base[1:] {
		a := base[i]
		turn := math.Abs(b.Values[5] - a.Values[5])
		bow := math.Abs(b.Values[4] - a.Values[4])
		steps := int(math.Ceil(max(turn/smoothStep, bow/.01)))
		for j := 1; j < steps; j++ {
			out = append(out, curve.At(a.Param+(b.Param-a.Param)*float64(j)/float64(steps)))
		}
		out = append(out, b)
	}
	return out
}

// foilSkin closes each end between matching upper and lower points.
// A fan from the centre can cross the underside of a cambered section.
func (made sheet) foilSkin() bentSkin {
	out := made.walls()
	first, last := made.rings[0], made.rings[len(made.rings)-1]
	n := len(first)
	for i := range n / 2 {
		a, b := (n-i)%n, n-i-1
		out.flat(first[i+1], first[i], first[a], first[b])
		out.flat(last[i], last[i+1], last[b], last[a])
	}
	return out.form()
}
