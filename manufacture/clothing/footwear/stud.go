package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How studs are set, in metres. All picked.
const (
	studWalk  = .001   // the stride down the toe
	studLean  = .62    // radians down from level that a row's next is looked for
	studSunk  = .0004  // how far a stud's foot is let into the cap
	studSides = 28     // round one
	studNear  = 1.06   // of its width, nearer than which two are one too many
	studLoose = .045   // of the way to the next, that one may be out of its row
	studFoot  = .0012  // how far over the sole the last row stops
	studTurns = 2.3994 // radians, to no two alike
)

// Stud is one hard thing on a cap: the middle of its foot, and the way it
// stands, in space.
type Stud struct{ At, Out maths.Vec }

// Studs are where a cap's studs are: in rows that follow its edge, one after
// another down the toe to the sole, and each row beside the gaps of the last.
func (shoe *Shoe) Studs() []Stud {
	if shoe.Row.Cap == nil || shoe.Row.Cap.Studs == nil {
		return nil
	}
	return shoe.rows(shoe.Row.Cap.Studs)
}

// rows are the places of one kind of stud on the cap.
func (shoe *Shoe) rows(row *Studs) []Stud {
	field := shoe.grown(proud)
	apart, wide := row.Apart*millimetre, row.Wide*millimetre
	margin := wide / 2
	if shoe.Row.Piping != nil {
		margin += shoe.Row.Piping.Thick * millimetre / 2
	}
	low := (shoe.Row.Sole.Lip+row.Low)*millimetre + wide/2 + studFoot
	runs := shoe.runs(field, margin, low)
	var set []maths.Vec
	for k := 0; row.Rows == 0 || k < row.Rows; k++ {
		var line []maths.Vec
		for _, run := range runs {
			if at := int(math.Round(float64(k) * apart * .87 / studWalk)); at < len(run) {
				line = append(line, run[at])
			}
		}
		if len(line) == 0 {
			break
		}
		set = append(set, spaced(line, apart, float64(k%2)/2, wide*studNear, set)...)
	}
	loose := studLoose * apart
	if row.Kind == Holes { // punched by a machine
		loose = 0
	}
	var made []Stud
	for i, at := range set {
		sine, cosine := math.Sincos(studTurns * float64(i))
		at, out := settled(field, at.Add(maths.V(loose*sine, loose*cosine, 0)))
		aside := math.Abs(at.X - shoe.foot.at(shoe.foot.middle, at.Y))
		if out.Z >= row.Up && (row.Across == 0 || aside <= row.Across*millimetre/2) {
			made = append(made, Stud{At: shoe.foot.place(at.X, at.Y, at.Z), Out: shoe.way(out)})
		}
	}
	return made
}

// runs are lines down the toe from the cap's edge to the sole, side by side,
// a stride from each place to the next.
func (shoe *Shoe) runs(field func(maths.Vec) float64, margin, low float64) [][]maths.Vec {
	sine, cosine := math.Sincos(studLean)
	down := maths.V(0, cosine, -sine)
	var all [][]maths.Vec
	for _, at := range shoe.capEdge(margin) {
		var run []maths.Vec
		for far := 0.0; far < marchMost && at.Z > low; far += studWalk {
			run = append(run, at)
			out, _ := sloped(field, at)
			way := down.Sub(out.Scale(down.Dot(out)))
			if way.Len() < .05 {
				break
			}
			at, _ = settled(field, at.Add(way.Unit().Scale(studWalk)))
		}
		if len(run) > 0 {
			all = append(all, run)
		}
	}
	return all
}

// spaced are places so far apart along a line, out from its middle both ways,
// none nearer than a little to one that is there already.
func spaced(line []maths.Vec, apart, shift, near float64, there []maths.Vec) []maths.Vec {
	gone := make([]float64, len(line))
	for k := 1; k < len(line); k++ {
		gone[k] = gone[k-1] + line[k].Sub(line[k-1]).Len()
	}
	whole := gone[len(gone)-1]
	count := int(whole/2/apart) + 1
	var made []maths.Vec
	for n := -count; n <= count; n++ {
		want := whole/2 + (float64(n)+shift)*apart
		if want < 0 || want > whole {
			continue
		}
		k := 1
		for k < len(line)-1 && gone[k] < want {
			k++
		}
		at := line[0]
		if len(line) > 1 {
			share := (want - gone[k-1]) / max(gone[k]-gone[k-1], 1e-9)
			at = line[k-1].Add(line[k].Sub(line[k-1]).Scale(min(max(share, 0), 1)))
		}
		clear := true
		for _, other := range append(made, there...) {
			clear = clear && other.Sub(at).Len() >= near
		}
		if clear {
			made = append(made, at)
		}
	}
	return made
}

// coneLine is a cone's outline, blunt at its foot and its point.
func coneLine(half, high float64) [][2]float64 {
	return [][2]float64{{0, 0}, {half, 0}, {half, .10 * high}, {.93 * half, .14 * high},
		{.16 * half, .93 * high}, {.09 * half, .985 * high}, {0, high}}
}

// pyramid is a stud with a square foot, its point up y.
func pyramid(half, high float64) *solid.Shape {
	side := half / math.Sqrt2 // its corners as far out as a cone's rim
	places := []maths.Vec{{X: side, Z: side}, {X: side, Z: -side}, {X: -side, Z: -side}, {X: -side, Z: side}, {Y: high}}
	return solid.Cut(places, [][]int{{0, 1, 4}, {1, 2, 4}, {2, 3, 4}, {3, 0, 4}, {0, 1, 2, 3}})
}

// spiked are studs of both shapes and three heights, no two alike side by
// side: a part to each, and every place it is at.
func (shoe *Shoe) spiked(row *Studs, set []Stud) []Part {
	heights := [3]float64{1, .62, .80} // of the row's own. Picked.
	half, high := row.Wide*millimetre/2, row.High*millimetre
	var all []Part
	for k := range 2 * len(heights) {
		tall := high * heights[k%len(heights)]
		part := Part{Name: "stud", Stuff: row.Stuff, Shape: solid.Turned(coneLine(half, tall), studSides)}
		if k%2 == 1 {
			part.Shape = pyramid(half, tall)
		}
		for i := k; i < len(set); i += 2 * len(heights) {
			one := set[i]
			part.Each = append(part.Each, maths.NewSubspace(one.At.Sub(one.Out.Scale(studSunk)), maths.Upright(one.Out), 1))
		}
		if len(part.Each) > 0 {
			all = append(all, part)
		}
	}
	return all
}

// stones is how many sides each stone of a paved cap has.
const stones = 8

// paved is a cap set close with cut stones wherever no stud stands: hundreds
// of them, as one mesh.
func (shoe *Shoe) paved() Part {
	const tables = .10 // of a stone's half width, that its rim is over the leather
	row := shoe.Row.Cap.Paved
	half := row.Wide * millimetre / 2
	clear := half
	if shoe.Row.Cap.Studs != nil {
		clear += shoe.Row.Cap.Studs.Wide * millimetre / 2
	}
	stone := solid.Brilliant(stones)
	upright := maths.Orientation{X: maths.XAxis, Y: maths.ZAxis.Neg(), Z: maths.YAxis} // its table is up z
	var all []*solid.Shape
	studs := shoe.Studs()
	for k, one := range shoe.rows(row) {
		free := true
		for _, stud := range studs {
			free = free && stud.At.Sub(one.At).Len() > clear
		}
		if !free {
			continue
		}
		turn := maths.Upright(one.Out).Then(maths.About(maths.YAxis, studTurns*float64(k))).Then(upright)
		all = append(all, stone.Set(one.At.Add(one.Out.Scale(tables*half)), turn, half))
	}
	return Part{Name: "stones", Stuff: row.Stuff, Shape: solid.Together(all)}
}

// studded is what is set on the cap to draw: stones, and studs, which are a
// shape and every place it is at.
func (shoe *Shoe) studded() []Part {
	var all []Part
	if shoe.Row.Cap != nil && shoe.Row.Cap.Paved != nil {
		all = append(all, shoe.paved())
	}
	set := shoe.Studs()
	if len(set) == 0 {
		return all
	}
	row := shoe.Row.Cap.Studs
	if row.Kind == Spikes {
		return append(all, shoe.spiked(row, set)...)
	}
	half, high := row.Wide*millimetre/2, row.High*millimetre
	line, name, sunk := coneLine(half, high), "stud", studSunk
	if row.Kind == Holes {
		// a dark dot all but level with the leather, as a small hole is seen
		line, name, sunk = [][2]float64{{0, 0}, {half, 0}, {.96 * half, .7 * high}, {0, high}}, "vent", high/2
	}
	part := Part{Name: name, Stuff: row.Stuff, Shape: solid.Turned(line, studSides)}
	for _, one := range set {
		part.Each = append(part.Each, maths.NewSubspace(one.At.Sub(one.Out.Scale(sunk)), maths.Upright(one.Out), 1))
	}
	return append(all, part)
}
