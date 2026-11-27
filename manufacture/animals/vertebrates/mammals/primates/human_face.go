package primates

import (
	"math"

	"github.com/janearc/slayer/maths"
)

func orbitalRelief(x, y float64) float64 {
	width := (x - eyeHalfSpacing) / .024
	socket := -.0022 * bell(width) * bell((y-eyeHeight)/.014)
	browLine := 1.580 + .003*bell((x-.037)/.020)
	brow := .0048 * bell((x-.027)/.028) * bell((y-browLine)/.012)
	lower := .0018 * bell(width) * bell((y-1.549+.17*(x-eyeHalfSpacing))/.0075)
	return socket + brow + lower
}

func noseRelief(x, y float64) float64 {
	// The dorsal ridge narrows from the root into the cartilage of the tip.
	// Blend its lower end into the tip and columella instead of extending
	// the ridge down through the philtrum.
	dorsumWidth := mix(.016, .010, 1-maths.Smooth(1.537, 1.581, y))
	dorsum := .0125 * bell(x/dorsumWidth) * bell((y-1.548)/.029)
	dorsum *= maths.Smooth(1.522, 1.537, y)
	tip := .0157 * bell(x/.0125) * bell((y-1.536)/.0095)
	ala := .0076 * bell((x-.0125)/.0070) * bell((y-1.530+.10*(x-.0125))/.0064)
	septum := .0043 * bell(x/.0051) * bell((y-1.528)/.0068)
	philtrum := .0014 * bell((x-.0044)/.0028) * bell((y-1.522)/.0056)
	return dorsum + tip + ala + septum + philtrum
}

// Move the nasal floor into the nose along its sloped underside. The
// paired recesses have a finite depth and leave the columella between them.
func nasalRecess(point maths.Vec) maths.Vec {
	x := math.Abs(point.X) - .0095
	y := point.Y - 1.526 + .17*x
	distance := math.Hypot(x/.0053, y/.0033)
	if distance < 1 {
		recess := (1 - maths.Smooth(.10, 1, distance)) * maths.Smooth(.077, .087, point.Z)
		point.Y += .00115 * recess
		point.Z -= .0026 * recess
	}
	return point
}

const mouthHalfWidth = .025

type lipContour struct {
	line, upper, lower, span float64
}

func lipsAt(x float64) lipContour {
	across := x / mouthHalfWidth
	span := math.Max(0, 1-across*across)
	line := 1.5138 + .0007*bell((x-.0065)/.0048) - .0015*math.Pow(across, 4)
	upper := span * (.0035 + .0020*bell((x-.0065)/.005))
	lower := span * (.0055 + .0010*bell(x/.011))
	return lipContour{line: line, upper: upper, lower: lower, span: span}
}

func mouthRelief(x, y float64) float64 {
	lips := lipsAt(x)
	offset := y - lips.line
	upper := .0039 * bell((offset-.53*lips.upper)/(.0018+.40*lips.upper))
	lower := .0048 * bell((offset+.53*lips.lower)/(.0021+.42*lips.lower))
	seam := .0019 * bell(offset/.0013)
	alveolar := .0048 * bell(x/.029) * bell((y-1.517)/.013)
	chin := .0034 * bell(x/.026) * bell((y-1.497)/.010)
	groove := .0016 * bell(x/.022) * bell((y-1.503)/.0055)
	return lips.span*(upper+lower-seam) + alveolar + chin - groove
}

func (lips lipContour) pigment(y float64) float64 {
	offset := y - lips.line
	upper := 1 - maths.Smooth(lips.upper-.0008, lips.upper+.0008, offset)
	lower := maths.Smooth(-lips.lower-.0008, -lips.lower+.0008, offset)
	return upper * lower * maths.Smooth(0, .26, lips.span)
}
