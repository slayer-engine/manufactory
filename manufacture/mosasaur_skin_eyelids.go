package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// eyelids builds the upper and lower eyelid pieces when blinking or squinting.
func (maker skinMaker) eyelids() []skinPiece {
	if (maker.eyeBlink == 0 && maker.eyeSquint == 0) || !maker.wants(MosasaurSkinEyes, MosasaurSkinHead) {
		return nil
	}
	var pieces []skinPiece
	for _, side := range []float64{-1, 1} {
		for _, lid := range []float64{-1, 1} {
			pieces = append(pieces, skinPiece{solid: skinEyelid(side, lid, maker.eyeBlink, maker.eyeSquint),
				bind: maker.orbitalBind(maker.head), closed: true, material: skinSkullMaterial})
		}
	}
	return pieces
}

// orbitalBind enlarges the lid and socket in rest space before head motion.
// The seated apex stays fixed. Beyond the bony rim the displacement tapers
// into the surrounding skull.
func (maker skinMaker) orbitalBind(bind func(maths.Vec) maths.Vec) func(maths.Vec) maths.Vec {
	scale := maker.options.EyeScale
	if scale <= 1 {
		return bind
	}
	apex := skinEyeCentre(1).Add(skinEyeOut(1).Scale(skinEyeSink))
	return func(p maths.Vec) maths.Vec {
		if math.Abs(p.X-apex.X) >= .12 {
			return bind(p)
		}
		pivot := maths.V(apex.X, apex.Y, math.Copysign(apex.Z, p.Z))
		offset := p.Sub(pivot)
		weight := 1 - maths.Smooth(.080, .120, offset.Len())
		return bind(p.Add(offset.Scale((scale - 1) * weight)))
	}
}

// skinEyelid follows the cornea as a thin shell. Each outer edge sits
// behind the bony orbit. The lid edges travel different distances to meet
// just below the pupil, while squint preserves a slit.
func skinEyelid(side, lid, blink, squint float64) skinSolid {
	const columns, rows = 40, 16
	const width, root = 1.48, 1.67
	const layerSize = (columns + 1) * (rows + 1)
	normal := skinEyeOut(side)
	forward := maths.XAxis.Sub(normal.Scale(normal.X)).Unit()
	up := normal.Cross(forward).Scale(side)
	frame := skinFrame{origin: skinEyeCentre(side), ex: forward, ey: up, ez: normal}

	solid := skinSolid{points: make([]maths.Vec, 0, 2*layerSize)}
	for depth := range 2 {
		for row := range rows + 1 {
			reach := float64(row) / rows
			// Keep both surfaces outside the rotating eyeball, including the
			// short chord between successive samples.
			radius := skinEyeRadius + .0014
			if depth == 0 {
				radius += .0026 + .0016*math.Sin(math.Pi*reach)
			}
			for column := range columns + 1 {
				sweep := width * (2*float64(column)/columns - 1)
				across, arc := math.Sincos(sweep)
				edge := skinEyelidEdge(lid, across, blink, squint)
				lift := edge + (root*lid-edge)*reach
				tall, front := math.Sincos(lift)
				point := maths.V(across, arc*tall, arc*front).Scale(radius)
				solid.points = append(solid.points, frame.at(point))
			}
		}
	}

	quad := func(a, b, c, d int) {
		solid.faces = append(solid.faces, [3]int{a, b, c}, [3]int{a, c, d})
	}
	for layer := range 2 {
		for row := range rows {
			for col := range columns {
				a := layer*layerSize + row*(columns+1) + col
				b := a + columns + 1
				quad(a, a+1, b+1, b)
			}
		}
	}
	for row := range rows {
		for _, col := range []int{0, columns} {
			a := row*(columns+1) + col
			b := a + columns + 1
			quad(a, b, b+layerSize, a+layerSize)
		}
	}
	for _, row := range []int{0, rows} {
		for col := range columns {
			a := row*(columns+1) + col
			quad(a, a+1, a+1+layerSize, a+layerSize)
		}
	}
	return solid
}

// skinEyelidEdge returns the lid margin elevation angle across the eye for blink and squint.
func skinEyelidEdge(lid, across, blink, squint float64) float64 {
	corner := across * across
	seam := -.24 + .18*corner
	if lid > 0 {
		open := .85 - .20*corner
		tense := .10 - .10*corner
		return seam + (open+(tense-open)*squint-seam)*(1-blink)
	}
	open := -.81 + .23*corner
	tense := -.29 + .08*corner
	return seam + (open+(tense-open)*squint-seam)*(1-blink)
}
