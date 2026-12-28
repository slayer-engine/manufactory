package finish

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// The stitches. A line of them is sunk at each end and proud in the middle.
const (
	stitchPitch = .0033 // metres from one to the next
	stitchLong  = .0026
	stitchWide  = .00034 // half its width
	stitchHigh  = .00046 // how far it stands out of the cloth
	stitchDeep  = .0002  // how far its ends are in it
)

// ochre is the thread of work clothes, where nobody says another; picked.
var ochre = textiles.Colour{.50, .27, .07}

// trim puts on everything the pattern lists.
func (made *finisher) trim() error {
	sewn := &skin{}
	for _, one := range made.sheet.Cut.Garment.Trim {
		var err error
		switch {
		case len(one.Topstitch) > 0:
			err = made.topstitch(sewn, one)
		case len(one.Rib) > 0:
			err = made.rib(one)
		case len(one.Fray) > 0:
			err = made.fray(one)
		case one.Patch != "" || one.Tape != "" || one.Tack != "" || one.Zip != "" || one.Button != "" || one.Buckle != "" || one.Rivet != "":
			err = made.placed(sewn, one)
		case len(one.Hem) > 0: // it was turned when the cloth was thickened
		default:
			err = fmt.Errorf("%w: a trimming that says nothing", ErrFinish)
		}
		if err != nil {
			return err
		}
	}
	if len(sewn.faces) == 0 {
		return nil
	}
	colour := ochre
	for _, one := range made.sheet.Cut.Garment.Trim {
		if len(one.Topstitch) > 0 && one.Colour != nil {
			colour = *one.Colour
			break
		}
	}
	if made.look.Thread != nil {
		colour = *made.look.Thread
	}
	done, err := sewn.thing(&thing.Material{Name: made.sheet.Cut.Garment.Name + " thread", Colour: light(colour),
		Gloss: .05, Index: 1.5, Satin: .6})
	made.made = append(made.made, done)
	return err
}

// topstitch runs lines of stitches beside some edges.
func (made *finisher) topstitch(sewn *skin, one pattern.Trim) error {
	sewn.heavy = one.Heavy
	defer func() { sewn.heavy = false }()
	for _, whole := range one.Topstitch {
		ends := made.sheet.Cut.Ends(whole)
		if len(ends) == 0 {
			return fmt.Errorf("%w: stitches along %q, and there is no such edge", ErrFinish, whole)
		}
		for _, hand := range []int{pattern.Both, pattern.Left, pattern.Right} {
			end, ok := ends[hand]
			for row := 0; ok && row < max(one.Rows, 1); row++ {
				in := one.In + float64(row)*one.Apart
				made.maps[end.Panel].stitch(sewn, inset(made.line(end), made.maps[end.Panel].rim, in))
			}
		}
	}
	return nil
}

// inset is a line moved in from the edge of a piece.
func inset(line, rim []pattern.Flat, in float64) []pattern.Flat {
	moved := func(side float64) []pattern.Flat {
		made := make([]pattern.Flat, len(line))
		for k := range line {
			a, b := line[max(k-1, 0)], line[min(k+1, len(line)-1)]
			x, y := b[0]-a[0], b[1]-a[1]
			long := math.Hypot(x, y)
			made[k] = pattern.Flat{line[k][0] - side*in*y/long, line[k][1] + side*in*x/long}
		}
		return made
	}
	made := moved(1)
	half := len(made) / 2
	middle := pattern.Flat{(made[half-1][0] + made[half][0]) / 2, (made[half-1][1] + made[half][1]) / 2}
	if !pattern.Inside(rim, middle) {
		return moved(-1)
	}
	return made
}

// stitch sews along a line on the flat, wherever it is on the piece.
func (one *chart) stitch(sewn *skin, line []pattern.Flat) {
	size := sewn.size()
	gone, next := 0.0, size*stitchPitch/2
	for k := range len(line) - 1 {
		a, b := line[k], line[k+1]
		long := math.Hypot(b[0]-a[0], b[1]-a[1])
		for ; next < gone+long; next += size * stitchPitch {
			x, y := (b[0]-a[0])/long, (b[1]-a[1])/long
			middle := pattern.Flat{a[0] + x*(next-gone), a[1] + y*(next-gone)}
			half := size * stitchLong / 2
			from, first := one.find(pattern.Flat{middle[0] - x*half, middle[1] - y*half})
			to, second := one.find(pattern.Flat{middle[0] + x*half, middle[1] + y*half})
			if first && second {
				sewn.stitch(from, to)
			}
		}
		gone += long
	}
}

// thickThread is how much bigger a stitch in thick thread is. Picked.
const thickThread = 1.5

// size is how much bigger than usual the stitches now being sewn are.
func (one *skin) size() float64 {
	if one.heavy {
		return thickThread
	}
	return 1
}

// tack is a bar tack at a place: stitches side by side across a short bar.
func (made *finisher) tack(sewn *skin, one pattern.Trim, panel int, at pattern.Flat, flip float64) error {
	if len(one.Size) < 2 {
		return fmt.Errorf("%w: a bar tack wants how long and how wide it is", ErrFinish)
	}
	const close = .00062 // metres from one stitch to the next
	sine, cosine := math.Sincos(flip * one.Turn * math.Pi / 180)
	place := func(along, across float64) pattern.Flat {
		return pattern.Flat{at[0] + along*cosine - across*sine, at[1] + along*sine + across*cosine}
	}
	for x := -one.Size[0] / 2; x <= one.Size[0]/2; x += close {
		from, first := made.maps[panel].find(place(x, -one.Size[1]/2))
		to, second := made.maps[panel].find(place(x, one.Size[1]/2))
		if !first || !second {
			return fmt.Errorf("%w: it is off the edge", ErrFinish)
		}
		for _, end := range []*spot{&from, &to} {
			end.at = end.at.Add(end.out.Scale(one.In)) // over what it holds down
		}
		sewn.stitch(from, to)
	}
	return nil
}

// stitch is one stitch between two places.
func (one *skin) stitch(from, to spot) {
	stitchWide, stitchHigh := one.size()*stitchWide, one.size()*stitchHigh
	along := to.at.Sub(from.at)
	if along.Len() < stitchLong/8 {
		return
	}
	out := from.out.Add(to.out).Unit()
	aside := along.Unit().Cross(out).Unit()
	rest := maths.Vec{}
	first := one.add(from.at.Sub(from.out.Scale(stitchDeep)), rest, from.out)
	last := one.add(to.at.Sub(to.out.Scale(stitchDeep)), rest, to.out)
	var ring [2][4]int
	for end, share := range [2]float64{.22, .78} {
		middle := from.at.Add(along.Scale(share)).Add(out.Scale((stitchHigh - stitchDeep) / 2))
		for k, way := range [4]maths.Vec{out, aside, out.Neg(), aside.Neg()} {
			wide := stitchWide
			if k%2 == 0 {
				wide = (stitchHigh + stitchDeep) / 2
			}
			ring[end][k] = one.add(middle.Add(way.Scale(wide)), rest, way)
		}
	}
	for k := range 4 {
		a, b, c, d := ring[0][k], ring[0][(k+1)%4], ring[1][(k+1)%4], ring[1][k]
		one.faces = append(one.faces, [3]int{first, b, a}, [3]int{a, b, c}, [3]int{a, c, d}, [3]int{last, d, c})
	}
}

// placed puts a thing at each place it is listed, on every hand its piece is
// cut for.
func (made *finisher) placed(sewn *skin, one pattern.Trim) error {
	found := false
	for i, panel := range made.sheet.Cut.Panels {
		if panel.Name != one.On || !one.For(panel.Hand) {
			continue
		}
		found = true
		places := one.At
		if one.Tape != "" {
			places = [][2]pattern.Sum{{"0", "0"}}
		}
		for _, sums := range places {
			at, err := pattern.Place(sums, made.names)
			if err != nil {
				return err
			}
			flips := []float64{1}
			if panel.Hand == pattern.Both && at[0] != 0 && one.Hand == "" {
				flips = append(flips, -1)
			}
			for _, flip := range flips {
				if err := made.put(sewn, one, i, pattern.Flat{flip * at[0], at[1]}, flip); err != nil {
					return fmt.Errorf("on %s at %.3v: %w", one.On, at, err)
				}
			}
		}
	}
	if !found {
		return fmt.Errorf("%w: a trimming on %q, and there is no such piece", ErrFinish, one.On)
	}
	return nil
}

// put puts one thing at one place.
func (made *finisher) put(sewn *skin, one pattern.Trim, panel int, at pattern.Flat, flip float64) error {
	switch {
	case one.Patch != "":
		return made.patch(sewn, one, panel, at, flip)
	case one.Tape != "":
		return made.tape(one, panel)
	case one.Tack != "":
		return made.tack(sewn, one, panel, at, flip)
	case one.Zip != "":
		return made.zip(one, panel, at)
	}
	here, ok := made.maps[panel].find(at)
	if !ok {
		return fmt.Errorf("%w: it is off the edge", ErrFinish)
	}
	sine, cosine := math.Sincos(flip * one.Turn * math.Pi / 180)
	right, up := here.right, here.up
	here.right, here.up = right.Scale(cosine).Add(up.Scale(sine)), up.Scale(cosine).Sub(right.Scale(sine))
	return made.metal(one, here)
}
