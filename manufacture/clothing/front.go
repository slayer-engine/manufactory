package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The lapped left front: how far past the middle line it reaches onto the
// wearer's right, and onto his left, in radians.
const (
	lapOver = .50
	lapBack = .48
)

// fronts are the left front lapped over the right, and the two lapels.
func (made *tailor) fronts() error {
	lap := made.coat.Thickness * 1.15
	err := made.lay(draw(101, 49, func(u, v float64) maths.Vec {
		y := hemHeight + (vPoint-hemHeight)*v
		over := -lapOver * (1 - .93*ease(1.13, vPoint, y))
		return made.on(over+u*(lapBack-over), y, lap)
	}), made.coat.Thickness)
	if err != nil {
		return err
	}
	for _, sign := range [2]float64{1, -1} {
		lift := made.coat.Thickness
		if sign > 0 {
			lift += lap
		}
		if err := made.lay(made.lapel(sign, lift), made.coat.Thickness*1.1); err != nil {
			return err
		}
	}
	return nil
}

// lapelOutline is a lapel's width, in metres, at heights up it: broad,
// peaking, then notched in under the collar.
var lapelOutline = [][2]float64{
	{1.190, .004}, {1.220, .030}, {1.270, .066}, {1.325, .094}, {1.352, .103},
	{1.362, .092}, {1.370, .056}, {1.381, .058}, {1.405, .050},
}

// outlined is an outline's width at a height.
func outlined(outline [][2]float64, y float64) float64 {
	low := outline[0]
	for _, high := range outline[1:] {
		if y <= high[0] {
			share := min(max((y-low[0])/(high[0]-low[0]), 0), 1)
			return low[1] + (high[1]-low[1])*share
		}
		low = high
	}
	return low[1]
}

// lapel is one side's lapel, turned back along the V and standing a little
// off the coat towards its outer edge.
func (made *tailor) lapel(sign, lift float64) sheet {
	bottom, top := lapelOutline[0][0], lapelOutline[len(lapelOutline)-1][0]
	return draw(83, 33, func(u, v float64) maths.Vec {
		if sign < 0 {
			u = 1 - u
		}
		y := bottom + (top-bottom)*v
		inner := opening(y)
		if y < vPoint {
			inner = -sign * .03 * (vPoint - y) / (vPoint - bottom)
		}
		wide := outlined(lapelOutline, y) / made.table.at(inner, y)
		angle := sign * (inner + u*wide)
		roll := .006 * math.Sin(math.Pi*min(u*3, 1)) * ease(1.36, 1.28, y)
		return made.on(angle, y, lift+.001+.006*u+roll)
	})
}

// The collar: where it is sewn on, how far round it parts, and how high it
// stands at the back and at its points, in metres.
const (
	collarSeat  = 1.408
	collarOpen  = .60
	collarBack  = .108
	collarPoint = .048
)

// collar stands up round the back of the neck and lies open at the throat.
func (made *tailor) collar() error {
	need := support(made.body.trunk, made.coat.Clearance+made.coat.Thickness)
	neck := func(angle, y float64) float64 {
		level := int(math.Round((min(y, neckline) - hemHeight) / step))
		k := int(math.Round(angle/(2*math.Pi)*round)) % round
		return need.radius[min(level, levels-1)][k]
	}
	return made.lay(draw(37, 145, func(u, v float64) maths.Vec {
		angle := collarOpen + u*(2*math.Pi-2*collarOpen)
		back := ease(.55, -.6, math.Cos(angle))
		high := collarPoint + (collarBack-collarPoint)*back
		y := collarSeat + high*v
		seat := made.table.at(angle, collarSeat) + .006
		close := max(.096+.020*back, neck(angle, collarSeat+.06)+.036)
		share := ease(0, .75, v)
		radius := seat + (close-seat)*share + .016*v*v*v + .020*v*v*(1-back)
		sine, cosine := math.Sincos(angle)
		ripple := .003 * math.Sin(5*angle) * v
		return maths.V((radius+ripple)*sine, y, middleZ+(radius+ripple)*cosine)
	}), made.coat.Thickness*1.2)
}
