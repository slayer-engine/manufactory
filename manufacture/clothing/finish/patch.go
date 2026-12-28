package finish

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// How a pocket lies on what it is sewn to.
const (
	patchGrain = .0065 // metres: the side of its triangles
	patchGape  = .0045 // how far an open top stands away
	patchIn    = .0032 // how far in its stitches are
	patchLip   = .015  // and how far down the hem of its open top is
	patchOff   = .0003 // what is left between the two cloths
)

// corners are a trimming's outline on the flat, about a place.
func (made *finisher) corners(one pattern.Trim, at pattern.Flat, flip float64) ([]pattern.Flat, error) {
	var corners []pattern.Flat
	for _, sums := range one.Outline {
		place, err := pattern.Place(sums, made.names)
		if err != nil {
			return nil, err
		}
		corners = append(corners, pattern.Flat{at[0] + flip*place[0], at[1] + place[1]})
	}
	return corners, nil
}

// patch sews a flat piece on top of another.
func (made *finisher) patch(sewn *skin, one pattern.Trim, panel int, at pattern.Flat, flip float64) error {
	corners, err := made.corners(one, at, flip)
	if err != nil {
		return err
	}
	if len(corners) < 3 {
		return fmt.Errorf("%w: patch %s has no outline", ErrFinish, one.Patch)
	}
	cloth := made.sheet.Cloths[panel]
	if one.Cloth != "" {
		if cloth, err = made.named(one.Cloth); err != nil {
			return err
		}
	}
	points, faces, rim, err := pattern.Fill(corners, patchGrain)
	if err != nil {
		return err
	}
	lip := []pattern.Flat{corners[len(corners)-1], corners[0]}
	put := make([]maths.Vec, len(points))
	for k, place := range points {
		here, ok := made.maps[panel].find(place)
		if !ok {
			return fmt.Errorf("%w: patch %s goes off the edge at %.3v", ErrFinish, one.Patch, place)
		}
		lift := cloth.Thick/2 + patchOff
		if one.Open {
			// away from the cloth at the open top, most in its middle
			down := pattern.ToLine(lip, place, false)
			side := pattern.ToLine(corners, place, false)
			lift += (patchGape + one.Sags) * math.Exp(-down/(.016+one.Sags)) * maths.Smooth(0, .035, side)
		}
		put[k] = here.at.Add(here.out.Scale(lift))
	}
	surface := &chart{flat: points, faces: faces, cells: map[[2]int][]int{}, rim: points[:rim]}
	middle, _ := made.maps[panel].find(points[len(points)-1])
	surface.lay(put, cloth.Thick, middle.out)
	surface.binned()
	name := made.sheet.Cut.Garment.Name + " " + one.Patch
	lay := made.lay(panel)
	if !one.Match {
		lay = made.lay(panel + clashing)
	}
	done, err := surface.slab(cloth.Thick).thing(made.material(cloth, name, [][]pattern.Flat{corners}, []pattern.Flat{lay}))
	if err != nil {
		return err
	}
	made.made = append(made.made, done)
	if one.Blind {
		return nil
	}
	sewn.heavy = one.Heavy
	defer func() { sewn.heavy = false }()
	for row := range max(one.Rows, 2) {
		surface.stitch(sewn, inset(corners, corners, (1+1.6*float64(row))*patchIn))
	}
	if err := made.divide(sewn, surface, one, at, flip); err != nil {
		return err
	}
	if one.Open {
		surface.stitch(sewn, inset(lip, corners, patchLip))
	}
	return nil
}

// divide sews a pocket down in lines from its mouth to its foot.
func (made *finisher) divide(sewn *skin, surface *chart, one pattern.Trim, at pattern.Flat, flip float64) error {
	const pair = .0022 // metres either side of the line, for its two rows
	low, high := surface.flat[0][1], surface.flat[0][1]
	for _, place := range surface.flat {
		low, high = min(low, place[1]), max(high, place[1])
	}
	for _, sum := range one.Divide {
		x, err := sum.Of(made.names)
		if err != nil {
			return err
		}
		for _, side := range [2]float64{pair, -pair} {
			line := evened([]pattern.Flat{{at[0] + flip*x + side, high}, {at[0] + flip*x + side, low}}, patchGrain)
			surface.stitch(sewn, line) // where the line is off the pocket it is not sewn
		}
	}
	return nil
}

// lay puts a chart's flat places in space, facing about as out does.
func (one *chart) lay(middle []maths.Vec, thick float64, out maths.Vec) {
	one.out = Outward(middle, one.faces)
	alike := 0.0
	for _, way := range one.out {
		alike += way.Dot(out)
	}
	if alike < 0 {
		turned := make([][3]int, len(one.faces))
		for i, face := range one.faces {
			turned[i] = [3]int{face[0], face[2], face[1]}
		}
		one.faces = turned
		for k := range one.out {
			one.out[k] = one.out[k].Neg()
		}
	}
	one.at = nil
	for k, at := range middle {
		one.at = append(one.at, at.Add(one.out[k].Scale(thick/2)))
	}
}

// slab is a chart's outer face given a thickness, its raw edge rolled round.
func (one *chart) slab(thick float64) *skin {
	made := &skin{}
	count := len(one.at)
	for _, side := range [2]float64{0, thick} {
		for k, at := range one.at {
			made.add(at.Sub(one.out[k].Scale(side)), flatly(one.flat[k], 0), one.out[k].Scale(1-2*side/thick))
		}
	}
	type side struct{ from, to int }
	uses, past := map[side]bool{}, map[int]maths.Vec{}
	for _, face := range one.faces {
		made.faces = append(made.faces, face, [3]int{count + face[0], count + face[2], count + face[1]})
		for k := range face {
			uses[side{face[k], face[(k+1)%3]}] = true
		}
	}
	var raw []side
	for _, face := range one.faces {
		for k := range face {
			a, b := face[k], face[(k+1)%3]
			if uses[side{b, a}] {
				continue
			}
			raw = append(raw, side{a, b})
			along := one.at[b].Sub(one.at[a])
			past[a] = past[a].Add(along.Cross(one.out[a]))
			past[b] = past[b].Add(along.Cross(one.out[b]))
		}
	}
	rolls := map[int]int{}
	roll := func(k int) int {
		if id, ok := rolls[k]; ok {
			return id
		}
		away := past[k].Unit()
		at := one.at[k].Sub(one.out[k].Scale(thick / 2)).Add(away.Scale(thick * rolled))
		rolls[k] = made.add(at, flatly(one.flat[k], 0), away)
		return rolls[k]
	}
	for _, step := range raw {
		a, b, c, d := step.from, step.to, roll(step.to), roll(step.from)
		made.faces = append(made.faces, [3]int{b, a, d}, [3]int{b, d, c},
			[3]int{c, d, count + a}, [3]int{c, count + a, count + b})
	}
	return made
}

// How a tape is drawn and hung.
const (
	tapeAcross = 6    // steps from side to side
	tapeStep   = .004 // metres to each step along it
	tapeLoop   = .009 // how far the middle of a loop hangs away
)

// tape lays a band of webbing along a line on a piece: flat, or fast at both
// ends and hanging between them.
func (made *finisher) tape(one pattern.Trim, panel int) error {
	line, err := made.corners(one, pattern.Flat{}, 1)
	if err != nil {
		return err
	}
	if len(line) < 2 || len(one.Size) == 0 {
		return fmt.Errorf("%w: tape %s wants a line and a width", ErrFinish, one.Tape)
	}
	cloth := made.sheet.Cloths[panel]
	run := evened(line, tapeStep)
	flat, steps := &chart{}, len(run)-1
	var put []maths.Vec
	for k, at := range run {
		a, b := run[max(k-1, 0)], run[min(k+1, steps)]
		long := math.Hypot(b[0]-a[0], b[1]-a[1])
		x, y := (b[0]-a[0])/long, (b[1]-a[1])/long
		here, ok := made.maps[panel].find(at)
		if !ok {
			return fmt.Errorf("%w: tape %s goes off the edge at %.3v", ErrFinish, one.Tape, at)
		}
		lift := cloth.Thick/2 + patchOff
		if one.Open {
			lift += tapeLoop * math.Pow(math.Sin(math.Pi*float64(k)/float64(steps)), .7)
		}
		aside := here.right.Scale(-y).Add(here.up.Scale(x))
		for m := range tapeAcross + 1 {
			off := (float64(m)/tapeAcross - .5) * one.Size[0]
			put = append(put, here.at.Add(here.out.Scale(lift)).Add(aside.Scale(off)))
			flat.flat = append(flat.flat, pattern.Flat{off, float64(k) * tapeStep})
		}
	}
	flat.grid(steps, tapeAcross)
	middle, _ := made.maps[panel].find(run[steps/2])
	flat.lay(put, cloth.Thick, middle.out)
	done, err := flat.slab(cloth.Thick).thing(made.material(cloth, made.sheet.Cut.Garment.Name+" "+one.Tape, nil, nil))
	made.made = append(made.made, done)
	return err
}

// evened is a line in even steps about so long.
func evened(line []pattern.Flat, step float64) []pattern.Flat {
	long := func(k int) float64 { return math.Hypot(line[k+1][0]-line[k][0], line[k+1][1]-line[k][1]) }
	whole := 0.0
	for k := range len(line) - 1 {
		whole += long(k)
	}
	count := max(int(math.Round(whole/step)), 2)
	var made []pattern.Flat
	gone, k := 0.0, 0
	for i := range count + 1 {
		want := whole * float64(i) / float64(count)
		for want > gone+long(k) && k < len(line)-2 {
			gone += long(k)
			k++
		}
		share := (want - gone) / long(k)
		made = append(made, pattern.Flat{line[k][0] + share*(line[k+1][0]-line[k][0]),
			line[k][1] + share*(line[k+1][1]-line[k][1])})
	}
	return made
}

// grid is the triangles of a strip of so many steps by so many across.
func (one *chart) grid(steps, across int) {
	wide := across + 1
	for k := range steps {
		for m := range across {
			a := k*wide + m
			one.faces = append(one.faces, [3]int{a, a + 1, a + wide + 1}, [3]int{a, a + wide + 1, a + wide})
		}
	}
}
