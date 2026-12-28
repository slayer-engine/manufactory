package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	pipeSides    = 12
	leadSides    = 8
	wingGlass    = 1.52 // the refractive index of window glass
	wingLeadTall = 1.25 // how tall the lead is for its width
	wingRimWide  = 1.9  // how wide the rim's lead is for the rest
)

// leadedWing draws a leaded wing: the glass, a mesh to a colour, the thin lead
// round every piece, and the veins and the rim in the part's own finish.
func (spec vehiclePartSpec) leadedWing(b *showcaseBuild, role slot,
	hand float64,
) error {
	made := spec.bladed(hand)
	var lead, bars shell
	glass := map[[3]int]*shell{}
	var order [][3]int
	for band := range made.Cuts {
		pieces := made.pieces(band)
		for _, piece := range pieces {
			key := shadeOf(piece.colour)
			if glass[key] == nil {
				glass[key] = &shell{}
				order = append(order, key)
			}
			made.pane(glass[key], piece)
		}
		made.leads(&lead, band, pieces)
	}
	for _, key := range order {
		look, err := made.stained(key)
		if err != nil {
			return err
		}
		if err := b.skinned(*glass[key], look); err != nil {
			return fmt.Errorf("wing glass: %w", err)
		}
	}
	if len(lead.skin) > 0 {
		if err := b.skinned(lead, leadLook()); err != nil {
			return fmt.Errorf("wing lead: %w", err)
		}
	}
	made.bars(&bars)
	if err := b.skinned(bars, b.object.dressed[role]); err != nil {
		return fmt.Errorf("wing veins: %w", err)
	}
	return nil
}

// leadLook is old lead, nearly black, with a soft shine where it is rubbed.
func leadLook() *thing.Material {
	return &thing.Material{Name: "dark lead", Colour: maths.RGB(.018, .016, .013),
		Gloss: .4, Index: 1.5, Satin: .5}
}

// skinned adds a shell of solids to a build in a look of its own.
func (b *showcaseBuild) skinned(made shell, look *thing.Material) error {
	whole := made.form()
	corners := make([]maths.Vec, 0, 3*len(whole.surface))
	normals := make([]maths.Vec, 0, 3*len(whole.surface))
	faces := make([][3]int, 0, len(whole.surface))
	for i, one := range whole.surface {
		faces = append(faces, [3]int{3 * i, 3*i + 1, 3*i + 2})
		for k := range 3 {
			corners = append(corners, one[k])
			normals = append(normals, whole.corners[i][k].Unit())
		}
	}
	skin, err := mesh.New(corners, faces, normals, true)
	if err != nil {
		return err
	}
	b.object.native = append(b.object.native, thing.Thing{Shape: skin,
		Motion: thing.Still(maths.Local()), Material: look})
	return nil
}

// shadeOf is a glass's colour in steps, evenly spaced to the eye.
func shadeOf(colour [3]float64) (key [3]int) {
	for i := range key {
		key[i] = int(math.Round(math.Sqrt(colour[i]) * wingShades))
	}
	return key
}

// stained is a glass that takes from light all but its own colour, so that it
// colours what is seen through it and the light it throws.
func (made blade) stained(key [3]int) (*thing.Material, error) {
	var share, takes [3]float64
	for i := range key {
		share[i] = max(float64(key[i]*key[i])/(wingShades*wingShades), leadedClear)
		takes[i] = -math.Log(min(share[i], 1)) / made.Thick
	}
	// the same colour in a thinner pane is a stronger glass
	tenths := int(math.Round(made.Thick * 1e4))
	name := fmt.Sprintf("stained glass %d-%d-%d, %d tenths", key[0], key[1], key[2], tenths)
	medium, err := thing.NewClearMedium(name, maths.RGB(takes[0], takes[1], takes[2]), 1)
	if err != nil {
		return nil, err
	}
	// two glasses of one index want a rank each, or a tracer cannot say which of
	// them a place is in
	const steps = wingShades + 1
	// a clear thing's own light is seen only in the share it does not let
	// through, so what is asked for is given over that share
	light := maths.Light{}
	if made.Glow > 0 {
		light = maths.RGB(share[0], share[1], share[2]).Scale(made.Glow / made.Milk)
	}
	return &thing.Material{Name: name, Colour: maths.RGB(share[0], share[1], share[2]),
		Glow: light, Gloss: 1, Index: wingGlass, Satin: .12, Through: 1 - made.Milk, Pane: true,
		Rank: 1 + ((tenths*steps+key[0])*steps+key[1])*steps + key[2], ClearMedium: medium}, nil
}

// inset is a cell with no hollows in it, less a margin inside every side.
func inset(cell [][2]float64, margin float64) [][2]float64 {
	turn := 0.0
	for i, p := range cell {
		q := cell[(i+1)%len(cell)]
		turn += p[0]*q[1] - q[0]*p[1]
	}
	hand := math.Copysign(1, turn)
	kept := cell
	for i, p := range cell {
		q := cell[(i+1)%len(cell)]
		long := math.Hypot(q[0]-p[0], q[1]-p[1])
		if long < 1e-9 || len(kept) < 3 {
			continue
		}
		x, y := -hand*(q[1]-p[1])/long, hand*(q[0]-p[0])/long
		kept = nearerThan(kept, [2]float64{p[0] + x, p[1] + y},
			[2]float64{p[0] - x, p[1] - y}, margin)
	}
	return kept
}

// finelyCut is a cell's outline cut finely enough to follow the wing.
func finelyCut(cell [][2]float64) [][2]float64 {
	var made [][2]float64
	for i, p := range cell {
		q := cell[(i+1)%len(cell)]
		long := math.Hypot(q[0]-p[0], q[1]-p[1])
		if long < 1e-5 {
			continue
		}
		steps := max(1, int(math.Ceil(long/wingFine)))
		for k := range steps {
			t := float64(k) / float64(steps)
			made = append(made, [2]float64{p[0] + t*(q[0]-p[0]), p[1] + t*(q[1]-p[1])})
		}
	}
	return made
}

// pane lays one piece of glass, a flat slab with its own small lean.
func (made blade) pane(into *shell, piece wingPiece) {
	cell := inset(piece.cell, made.Lead*wingGap)
	if len(cell) < 3 {
		return
	}
	line := finelyCut(cell)
	long, wide := made.size(piece.band)
	var heart [2]float64
	for _, p := range cell {
		heart[0], heart[1] = heart[0]+p[0]/float64(len(cell)), heart[1]+p[1]/float64(len(cell))
	}
	out := made.out(piece.band, heart[0]/long, heart[1]/wide)
	lean := func(k int) maths.Vec {
		draw := func(axis int) float64 {
			whole := noise.Hash2(made.seed+3, int64(piece.band*1000+piece.number), int64(axis))
			own := noise.Hash2(made.seed+5, int64(piece.band*1000+piece.number), int64(10*k+axis))
			return whole + .5*own - .75
		}
		return out.Add(maths.V(draw(0), 0, draw(1)).Scale(2 * wingWobble)).Unit()
	}
	at := func(p [2]float64, up float64) maths.Vec {
		return made.place(piece.band, p[0]/long, p[1]/wide).Add(out.Scale(up * made.Thick / 2))
	}
	top, low, mid := at(heart, 1), at(heart, -1), lean(999)
	for i, p := range line {
		q, next := line[(i+1)%len(line)], (i+1)%len(line)
		a, b, c, d := at(p, 1), at(q, 1), at(p, -1), at(q, -1)
		into.quad([4]maths.Vec{top, a, b, top}, [4]maths.Vec{mid, lean(i), lean(next), mid})
		into.quad([4]maths.Vec{low, d, c, low},
			[4]maths.Vec{mid.Neg(), lean(next).Neg(), lean(i).Neg(), mid.Neg()})
		into.flat(b, a, c, d)
	}
}

// leads lays the lead between a band's pieces. The band's own sides are veins,
// and its ends are the hinge and the rim.
func (made blade) leads(into *shell, band int, pieces []wingPiece) {
	long, wide := made.size(band)
	laid := map[[2]int]bool{}
	const near = 1e-6
	for _, piece := range pieces {
		for i, p := range piece.cell {
			q := piece.cell[(i+1)%len(piece.cell)]
			edge := (p[1] < near && q[1] < near) || (p[1] > wide-near && q[1] > wide-near) ||
				(p[0] < near && q[0] < near) || (p[0] > long-near && q[0] > long-near)
			key := [2]int{int(math.Round((p[0] + q[0]) * 5e3)), int(math.Round((p[1] + q[1]) * 5e3))}
			if edge || laid[key] || math.Hypot(p[0]-q[0], p[1]-q[1]) < 1e-3 {
				continue
			}
			laid[key] = true
			steps := max(2, int(math.Ceil(math.Hypot(p[0]-q[0], p[1]-q[1])/wingFine)))
			var line, up []maths.Vec
			for k := range steps + 1 {
				t := float64(k) / float64(steps)
				along, across := (p[0]+t*(q[0]-p[0]))/long, (p[1]+t*(q[1]-p[1]))/wide
				line = append(line, made.place(band, along, across))
				up = append(up, made.out(band, along, across))
			}
			// where three leads meet, no two may have an edge in one place
			half := made.Lead / 2 * (1 + 1e-4*float64(len(laid)))
			into.pipe(line, up, leadSides, func(float64) (float64, float64) {
				return half, half * wingLeadTall
			})
		}
	}
}

// bars are the long veins, thinning toward the margin, and the rim round their
// ends.
func (made blade) bars(into *shell) {
	for k, vein := range made.veins {
		band, side := min(k, len(made.veins)-2), 0.0
		if k == len(made.veins)-1 {
			side = 1
		}
		var line, up []maths.Vec
		steps := max(8, int(vein.long/wingFine))
		for i := range steps + 1 {
			t := float64(i) / float64(steps)
			line = append(line, made.place(band, t, side))
			up = append(up, made.out(band, t, side))
		}
		wide := made.Veins[k].Wide
		into.pipe(line, up, pipeSides, func(t float64) (float64, float64) {
			half := max(wide*(1-wingTaper*t), made.Lead) / 2
			return half, half * wingBarTall
		})
	}
	var line, up []maths.Vec
	const steps = 8
	for band := range made.Cuts {
		for i := range steps {
			line = append(line, made.place(band, 1, float64(i)/steps))
			up = append(up, made.out(band, .99, float64(i)/steps))
		}
	}
	last := len(made.Cuts) - 1
	line, up = append(line, made.place(last, 1, 1)), append(up, made.out(last, .99, 1))
	half := made.Lead * wingRimWide / 2
	into.pipe(line, up, pipeSides, func(float64) (float64, float64) { return half, half })
}

// pipe adds an oval bar along a line. up is the way its height goes at each
// place, and size gives half its width and half its height at a share of the
// way along.
func (made *shell) pipe(line, up []maths.Vec, sides int, size func(float64) (float64, float64)) {
	last := len(line) - 1
	if last < 1 {
		return
	}
	places, outs := make([][]maths.Vec, len(line)), make([][]maths.Vec, len(line))
	for k := range line {
		way := line[min(k+1, last)].Sub(line[max(k-1, 0)]).Unit()
		side := way.Cross(up[k]).Unit()
		over := side.Cross(way).Unit()
		wide, tall := size(float64(k) / float64(last))
		for i := range sides {
			s, c := math.Sincos(fullTurn * float64(i) / float64(sides))
			places[k] = append(places[k], line[k].Add(side.Scale(c*wide)).Add(over.Scale(s*tall)))
			outs[k] = append(outs[k], side.Scale(c/wide).Add(over.Scale(s/tall)).Unit())
		}
	}
	for k := range last {
		for i := range sides {
			j := (i + 1) % sides
			made.quad([4]maths.Vec{places[k][i], places[k+1][i], places[k+1][j], places[k][j]},
				[4]maths.Vec{outs[k][i], outs[k+1][i], outs[k+1][j], outs[k][j]})
		}
	}
	for i := range sides {
		j := (i + 1) % sides
		made.flat(line[0], places[0][i], places[0][j], line[0])
		made.flat(line[last], places[last][j], places[last][i], line[last])
	}
}
