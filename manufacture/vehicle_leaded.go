package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A leaded shade is a dome of coloured glass, each piece cut to its own shape
// and set in lead, after the table lamps of about 1900. The pieces are the
// cells about a scatter of points: five petals round a heart make a flower
// where they meet, and what is left between is ground glass that goes from the
// crown's colour to the rim's. The glass glows, lit from inside; the lead is
// one dark skin just under it that shows between.

type vehicleLeaded struct {
	// Flowers are how many go round the rim.
	Flowers int `yaml:"flowers"`
	// Petal, Heart and Leaf are the flowers' colours, as linear light.
	Petal [][3]float64 `yaml:"petal"`
	Heart [3]float64   `yaml:"heart"`
	Leaf  [3]float64   `yaml:"leaf"`
	// Ground runs from the crown to the rim.
	Ground [][3]float64 `yaml:"ground"`
}

const (
	leadWide   = .0022 // of lead between two pieces, metres
	leadUnder  = .0009
	leadedRows = 7 // of ground glass, crown to rim
)

// checkLeaded reads size as the shade's radius at the rim, its height, and its
// radius at the crown.
func (spec vehiclePartSpec) checkLeaded() (maths.Box, error) {
	l := spec.Leaded
	if l == nil || !vehicleDims(spec.Size[0], spec.Size[1], spec.Size[2]) || spec.Size[2] >= spec.Size[0] {
		return maths.Box{}, fmt.Errorf("leaded shade requires its glass and size [rim radius, height, crown radius]")
	}
	if l.Flowers < 3 || l.Flowers > 24 || len(l.Petal) == 0 || len(l.Ground) == 0 || !(spec.Glow >= 0) {
		return maths.Box{}, fmt.Errorf("leaded shade wants 3 to 24 flowers, a petal's colour and a ground's")
	}
	r := spec.Size[0] * 1.02
	return maths.NewBox(maths.V(-r, -.01, -r), maths.V(r, spec.Size[1]+.01, r)), nil
}

type glassPiece struct {
	at     [2]float64 // round the shade and down it, metres at the middle
	colour [3]float64
}

// leaded builds a lamp's shade of coloured glass, piece by piece.
func (spec vehiclePartSpec) leaded(b *showcaseBuild) error {
	l := *spec.Leaded
	rim, tall, crown := spec.Size[0], spec.Size[1], spec.Size[2]
	middle := .74 * rim
	round := 2 * math.Pi * middle
	down := math.Hypot(rim-crown, tall) * 1.08
	// a place on the shade: x round it, y down from the crown
	dome := func(p [2]float64, off float64) maths.Vec {
		t := math.Min(math.Max(p[1]/down, 0), 1)
		turn := t * math.Pi / 2 * .92
		r := crown + (rim-crown)*math.Sin(turn)/math.Sin(math.Pi/2*.92)
		y := tall * (math.Cos(turn) - math.Cos(math.Pi/2*.92)) / (1 - math.Cos(math.Pi/2*.92))
		s, c := math.Sincos(p[0] / middle)
		out := maths.V(c*tall, 0, s*tall).Add(maths.V(0, (rim-crown)*.8*(1-t)+.2*tall, 0)).Unit()
		return maths.V(c*r, y, s*r).Add(out.Scale(off))
	}
	draw := func(a, b int) float64 { return noise.Hash2(spec.Seed, int64(a), int64(b)) }
	var pieces []glassPiece
	apart := round / float64(l.Flowers)
	petal := math.Min(apart*.27, down*.17)
	free := func(p [2]float64, least float64) bool {
		for _, other := range pieces {
			x := math.Abs(p[0] - other.at[0])
			if math.Hypot(math.Min(x, round-x), p[1]-other.at[1]) < least {
				return false
			}
		}
		return true
	}
	for f := range l.Flowers {
		heart := [2]float64{(float64(f) + .5) * apart, down * (.70 + .10*float64(f%2) - .03*draw(f, 1))}
		pieces = append(pieces, glassPiece{heart, l.Heart})
		colour := l.Petal[f%len(l.Petal)]
		for k := range 5 {
			a := 2*math.Pi*(float64(k)+.6*draw(f, 2))/5 + .16*(draw(f, 10+k)-.5)
			shade := .72 + .5*draw(f, 20+k)
			pieces = append(pieces, glassPiece{
				[2]float64{heart[0] + petal*math.Cos(a), heart[1] + petal*math.Sin(a)},
				[3]float64{colour[0] * shade, colour[1] * shade, colour[2] * shade}})
		}
	}
	for f := range l.Flowers * 3 { // leaves about them
		p := [2]float64{(float64(f) + draw(f, 40)) * apart / 3, down * (.46 + .52*draw(f, 41))}
		if free(p, petal*.95) {
			shade := .6 + .7*draw(f, 42)
			pieces = append(pieces, glassPiece{p, [3]float64{l.Leaf[0] * shade, l.Leaf[1] * shade, l.Leaf[2] * shade}})
		}
	}
	for row := range leadedRows {
		t := (float64(row) + .5) / leadedRows
		many := l.Flowers * 3
		for k := range many {
			p := [2]float64{(float64(k) + .5*float64(row%2) + .35*(draw(row, 60+k)-.5)) * round / float64(many),
				down * (t + .3*(draw(row, 200+k)-.5)/leadedRows)}
			if !free(p, petal*.8) {
				continue
			}
			along := t * float64(len(l.Ground)-1)
			low := min(int(along), len(l.Ground)-1)
			high, mix := min(low+1, len(l.Ground)-1), along-float64(low)
			shade := .65 + .7*draw(row, 400+k)
			var c [3]float64
			for i := range 3 {
				c[i] = (l.Ground[low][i]*(1-mix) + l.Ground[high][i]*mix) * shade
			}
			pieces = append(pieces, glassPiece{p, c})
		}
	}
	glass := map[[3]int]*glassPile{}
	var order [][3]int
	for i, one := range pieces {
		cell := [][2]float64{{one.at[0] - round/4, 0}, {one.at[0] + round/4, 0},
			{one.at[0] + round/4, down}, {one.at[0] - round/4, down}}
		for j, other := range pieces {
			for _, turn := range []float64{-round, 0, round} {
				if i != j || turn != 0 {
					cell = nearerThan(cell, one.at, [2]float64{other.at[0] + turn, other.at[1]}, leadWide/2)
				}
			}
		}
		if len(cell) < 3 {
			continue
		}
		var key [3]int
		for k := range 3 { // a few dozen glasses, not one for every piece
			key[k] = int(math.Round(math.Sqrt(math.Max(one.colour[k], 0)) * 14))
		}
		if glass[key] == nil {
			glass[key] = &glassPile{}
			order = append(order, key)
		}
		glass[key].fan(cell, func(p [2]float64) maths.Vec { return dome(p, 0) })
	}
	for _, key := range order {
		shape, err := mesh.New(glass[key].corners, glass[key].faces, nil, true)
		if err != nil {
			return fmt.Errorf("leaded shade: %w", err)
		}
		light := maths.RGB(float64(key[0]*key[0])/196, float64(key[1]*key[1])/196, float64(key[2]*key[2])/196)
		b.object.native = append(b.object.native, thing.Thing{Shape: shape, Motion: thing.Still(maths.Local()),
			Material: &thing.Material{Name: fmt.Sprintf("lit art glass, %v", key), Colour: light.Scale(.5),
				Gloss: .7, Index: 1.52, Satin: .25, Glow: light.Scale(spec.Glow)}})
	}
	var lead glassPile
	const across, along = 96, 20
	for j := range along + 1 {
		for i := range across + 1 {
			lead.corners = append(lead.corners, dome([2]float64{float64(i%across) * round / across,
				float64(j) * down / along}, -leadUnder))
		}
	}
	for j := range along {
		for i := range across {
			a, c := j*(across+1)+i, (j+1)*(across+1)+i
			lead.faces = append(lead.faces, [3]int{a, a + 1, c}, [3]int{a + 1, c + 1, c})
		}
	}
	skin, err := mesh.New(lead.corners, lead.faces, nil, true)
	if err != nil {
		return fmt.Errorf("leaded shade: %w", err)
	}
	b.object.native = append(b.object.native, thing.Thing{Shape: skin, Motion: thing.Still(maths.Local()),
		Material: &thing.Material{Name: "dark lead", Colour: maths.RGB(.018, .016, .013), Gloss: .4, Index: 1.5, Satin: .5}})
	return nil
}

// nearerThan is the part of a shape nearer to one point than to another, less
// a margin along the line between them.
func nearerThan(shape [][2]float64, to, from [2]float64, margin float64) [][2]float64 {
	x, y := from[0]-to[0], from[1]-to[1]
	far := math.Hypot(x, y)
	if far == 0 {
		return shape
	}
	x, y = x/far, y/far
	limit := (to[0]+from[0])/2*x + (to[1]+from[1])/2*y - margin
	var kept [][2]float64
	for i, p := range shape {
		q := shape[(i+1)%len(shape)]
		a, b := p[0]*x+p[1]*y-limit, q[0]*x+q[1]*y-limit
		if a <= 0 {
			kept = append(kept, p)
		}
		if (a < 0 && b > 0) || (a > 0 && b < 0) {
			t := a / (a - b)
			kept = append(kept, [2]float64{p[0] + t*(q[0]-p[0]), p[1] + t*(q[1]-p[1])})
		}
	}
	return kept
}

type glassPile struct {
	corners []maths.Vec
	faces   [][3]int
}

// fan lays a flat piece on the dome, cut fine enough to bend with it.
func (pile *glassPile) fan(cell [][2]float64, on func([2]float64) maths.Vec) {
	var heart [2]float64
	for _, p := range cell {
		heart[0], heart[1] = heart[0]+p[0]/float64(len(cell)), heart[1]+p[1]/float64(len(cell))
	}
	const fine = 3
	for i, p := range cell {
		q := cell[(i+1)%len(cell)]
		if math.Hypot(q[0]-p[0], q[1]-p[1]) < 1e-6 {
			continue
		}
		first := len(pile.corners)
		for a := range fine + 1 {
			for c := range a + 1 {
				t, s := float64(a)/fine, 0.0
				if a > 0 {
					s = float64(c) / float64(a)
				}
				edge := [2]float64{p[0] + s*(q[0]-p[0]), p[1] + s*(q[1]-p[1])}
				pile.corners = append(pile.corners, on([2]float64{
					heart[0] + t*(edge[0]-heart[0]), heart[1] + t*(edge[1]-heart[1])}))
			}
		}
		for a := range fine {
			row, next := first+a*(a+1)/2, first+(a+1)*(a+2)/2
			for c := range a + 1 {
				pile.faces = append(pile.faces, [3]int{row + c, next + c + 1, next + c})
				if c < a {
					pile.faces = append(pile.faces, [3]int{row + c, row + c + 1, next + c + 1})
				}
			}
		}
	}
}
