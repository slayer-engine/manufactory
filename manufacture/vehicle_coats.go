package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A boat's bottom is painted to a line, and so is the boot top above it. The
// line is drawn on the side view, and the skin below it is given its own
// coat, cut exactly on the line: nothing is laid on, so nothing stands proud.

// vehicleCoat is the paint on a body's skin below a line.
type vehicleCoat struct {
	// Below is the line, [along, up], bow to stern. It runs level past its
	// ends.
	Below  [][2]float64 `yaml:"below"`
	Colour [3]float64   `yaml:"colour"`
	// Gloss is how much of a mirror it is, nought to one.
	Gloss float64 `yaml:"gloss,omitempty"`
}

const coatsMost = 6 // bands of paint on one body

// checkCoats refuses coats on what is not a curved body, a line that turns
// back, and a colour that is none.
func (spec vehiclePartSpec) checkCoats() error {
	if len(spec.Coats) == 0 {
		return nil
	}
	if spec.Shape != "body" || spec.Faceted || spec.Panels != nil ||
		spec.Colour != nil && spec.Finish != boatCarbon ||
		len(spec.Coats) > coatsMost {
		return fmt.Errorf("coats, up to %d, are for a curved body without "+
			"panels or a colour of its own: paint is what is above them",
			coatsMost)
	}
	for i, coat := range spec.Coats {
		if len(coat.Below) < 1 || !(coat.Gloss >= 0 && coat.Gloss <= 1) {
			return fmt.Errorf("coat %d needs below, a line of [along, up], "+
				"and a gloss from 0 to 1", i+1)
		}
		for k, p := range coat.Below {
			if !vehicleValues(p[:], 10000) ||
				k > 0 && p[0]-coat.Below[k-1][0] < railNear {
				return fmt.Errorf("coat %d: point %d of its line is not aft "+
					"of the one before", i+1, k+1)
			}
		}
		for _, channel := range coat.Colour {
			if !(channel >= 0 && channel <= 1) {
				return fmt.Errorf("coat %d: a colour is three shares", i+1)
			}
		}
	}
	return nil
}

// line is how high the coat comes, so far along: a smooth curve through its
// points.
func (coat vehicleCoat) line() func(z float64) float64 {
	if len(coat.Below) == 1 {
		return func(float64) float64 { return coat.Below[0][1] }
	}
	at := make([]float64, len(coat.Below))
	rows := make([][]float64, len(coat.Below))
	for i, p := range coat.Below {
		at[i], rows[i] = p[0], []float64{p[1]}
	}
	curve := geometry.NewCurve(at, rows, geometry.Shaping{Even: true})
	return func(z float64) float64 {
		z = min(max(z, at[0]), at[len(at)-1])
		return curve.At(z).Values[0]
	}
}

// parted cuts a skin along a line, into what is above it and what is below.
func (made bentSkin) parted(line func(float64) float64) (above,
	below bentSkin) {
	for i, one := range made.surface {
		var over [3]float64
		for k, p := range one {
			over[k] = p.Y - line(p.Z)
			if math.Abs(over[k]) < viewNear {
				over[k] = 0
			}
		}
		above.kept(one, made.corners[i], over)
		below.kept(one, made.corners[i],
			[3]float64{-over[0], -over[1], -over[2]})
	}
	return above, below
}

// kept adds the part of a face where a number at its corners is over nought.
func (made *bentSkin) kept(one face, normals [3]maths.Vec, over [3]float64) {
	var ring, out []maths.Vec
	for k := range one {
		next := (k + 1) % len(one)
		if over[k] >= 0 {
			ring, out = append(ring, one[k]), append(out, normals[k])
		}
		if over[k]*over[next] >= 0 {
			continue
		}
		// from the corner above to the one below, so that the face on the
		// other side of this edge cuts it at the very same place
		high, low := k, next
		if over[k] < 0 {
			high, low = next, k
		}
		share := over[high] / (over[high] - over[low])
		ring = append(ring, one[high].Add(one[low].Sub(one[high]).Scale(share)))
		out = append(out, normals[high].Add(
			normals[low].Sub(normals[high]).Scale(share)).Unit())
	}
	for k := 2; k < len(ring); k++ {
		piece := face{ring[0], ring[k-1], ring[k]}
		if piece.hasArea() {
			made.surface = append(made.surface, piece)
			made.corners = append(made.corners,
				[3]maths.Vec{out[0], out[k-1], out[k]})
		}
	}
}

// coated draws a body's skin in its paint and its coats, the highest first.
func (item vehiclePart) coated(b *showcaseBuild, made bentSkin) {
	for i, coat := range item.spec.Coats {
		above, below := made.parted(coat.line())
		item.painted(b, above, i-1)
		made = below
	}
	item.painted(b, made, len(item.spec.Coats)-1)
}

// painted draws a piece of a body's skin in one of its coats; before the
// first it is the body's own finish.
func (item vehiclePart) painted(b *showcaseBuild, made bentSkin, coat int) {
	if len(made.surface) == 0 || b.trouble != nil {
		return
	}
	if coat < 0 {
		b.add(made, maths.Local(), item.finish)
		return
	}
	shape, err := made.surface.shaded(made.corners)
	if err != nil {
		b.trouble = fmt.Errorf("coat %d: %w", coat+1, err)
		return
	}
	one := item.spec.Coats[coat]
	b.object.native = append(b.object.native, thing.Thing{Shape: shape,
		Motion: thing.Still(maths.Local()), Material: &thing.Material{
			Name: fmt.Sprintf("coat, %.4f %.4f %.4f", one.Colour[0],
				one.Colour[1], one.Colour[2]),
			Colour: maths.RGB(one.Colour[0], one.Colour[1], one.Colour[2]),
			Gloss:  one.Gloss, Index: 1.5}})
}
