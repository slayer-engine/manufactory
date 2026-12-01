package manufacture

import "github.com/janearc/slayer/maths"

type washingtonMonument struct{}

// The National Register nomination gives a 500 ft shaft, 55 ft 1½ in
// wide at the base and 34 ft 5½ in at the shoulders. The top stands
// 555 ft 5⅛ in above the entrance floor.
func (washingtonMonument) made(seed) (good, error) {
	const (
		baseWidth     = 16.8021
		shoulderWidth = 10.5029
		shoulder      = 152.4
		tip           = 169.294675
		marbleLine    = 45.72
	)
	object := good{dressed: looks{
		0: plain("early warm marble", .708, .674, .617),
		1: plain("upper pale marble", .793, .780, .744),
		2: plain("weathered pyramidion marble", .727, .725, .697),
	}}
	ring := func(y, width float64) []maths.Vec {
		half := width / 2
		return []maths.Vec{
			maths.V(-half, y, -half), maths.V(half, y, -half),
			maths.V(half, y, half), maths.V(-half, y, half),
		}
	}
	band := baseWidth + (shoulderWidth-baseWidth)*marbleLine/shoulder
	base, seam, top := ring(0, baseWidth), ring(marbleLine, band), ring(shoulder, shoulderWidth)
	object.parts = append(object.parts,
		part{shape: alfaLoft{[][]maths.Vec{base, seam}}, space: maths.Local(), of: 0},
		part{shape: alfaLoft{[][]maths.Vec{seam, top}}, space: maths.Local(), of: 1},
	)
	var crown surface
	point := maths.V(0, tip, 0)
	for i, corner := range top {
		crown = append(crown, face{corner, point, top[(i+1)%len(top)]})
	}
	object.parts = append(object.parts, part{shape: gardenSkin(crown), space: maths.Local(), of: 2})
	return object, nil
}
