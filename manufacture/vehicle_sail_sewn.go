package manufacture

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// How a sail is laid out in faces and what is sewn to it, in metres unless
// it says otherwise.
const (
	sailColumns   = 72 // pieces from luff to leech
	sailRows      = 5  // pieces up one cloth
	sailTones     = 3  // how many bolts the cloths were cut from
	sailTone      = .025
	sailSeam      = .032 // the lap of one cloth on the next
	sailTape      = .11  // the doubled cloth along an edge
	sailLap       = .0012
	sailDoubled   = .88 // the light a doubled cloth sends back, of a single's
	sailLayers    = 4   // the cloths in a corner patch
	sailTurns     = 18  // pieces round a corner patch
	sailPocket    = .085
	sailBatten3d  = .009 // how far a batten stands out
	sailYarn      = .011
	sailYarnStep  = .18 // the longest straight piece of a yarn
	sailPatchStep = .15 // and of a corner patch, outward
	sailInset     = .02 // a batten stops this short of the leech
	sailTaper     = 12  // how fast a pocket closes over the end of its batten
	sailLetter    = .12 // the longest piece of a letter, so that it bends
	sailSides     = 8   // sides of the rope
	slideLong     = .075
	slideThick    = .016
	boardThick    = .006
	markLift      = .0035
)

// sailPile is faces on their way to being a mesh, each corner with its
// normal.
type sailPile struct {
	corners, normals []maths.Vec
	faces            [][3]int
}

// sailSpot is a place on the cloth: how far aft, and how far up.
type sailSpot struct{ s, v float64 }

// way is square to a face, twice its area long.
func (pile *sailPile) way(face [3]int) maths.Vec {
	p, q, r := pile.corners[face[0]], pile.corners[face[1]],
		pile.corners[face[2]]
	return q.Sub(p).Cross(r.Sub(p))
}

// grid joins rows of corners already in the pile, from a first one on, and
// turns them all to look the way their normals do. A face of no area is left
// out: where a seam runs off the edge of the cloth there are some.
func (pile *sailPile) grid(first, rows, columns int) {
	from, facing := len(pile.faces), 0.0
	for j := range rows {
		for i := range columns {
			a := first + j*(columns+1) + i
			c := a + columns + 1
			for _, face := range [][3]int{{a, a + 1, c + 1}, {a, c + 1, c}} {
				way := pile.way(face)
				if way.Len() < 1e-9 {
					continue
				}
				facing += way.Dot(pile.normals[a])
				pile.faces = append(pile.faces, face)
			}
		}
	}
	if facing < 0 {
		for i, face := range pile.faces[from:] {
			pile.faces[from+i] = [3]int{face[0], face[2], face[1]}
		}
	}
}

// sailSheet is cloth that things are laid on: where it is, and the way out
// of its lee side.
type sailSheet interface {
	at(s, v float64) maths.Vec
	facing(s, v float64) maths.Vec
}

// laid adds a patch of cloth to one side of the sail: rows and columns of
// places, each so far off the middle of the sheet.
func (pile *sailPile) laid(made sailSheet, side float64, rows, columns int,
	where func(row, column float64) (spot sailSpot, off float64)) {
	first := len(pile.corners)
	for j := range rows + 1 {
		for i := range columns + 1 {
			spot, off := where(float64(j)/float64(rows),
				float64(i)/float64(columns))
			out := made.facing(spot.s, spot.v).Scale(side)
			pile.corners = append(pile.corners,
				made.at(spot.s, spot.v).Add(out.Scale(off)))
			pile.normals = append(pile.normals, out)
		}
	}
	pile.grid(first, rows, columns)
}

// both lays the same thing on both sides.
func (made sailShape) both(pile *sailPile, rows, columns int,
	where func(row, column float64) (sailSpot, float64)) {
	for _, side := range []float64{1, -1} {
		pile.laid(made, side, rows, columns, where)
	}
}

// risen is where a number that rises along a line passes a value, from 0 to
// 1, or the end it never reaches.
func risen(value float64, of func(float64) float64) float64 {
	low, high := 0.0, 1.0
	if of(low) >= value {
		return low
	}
	if of(high) <= value {
		return high
	}
	for range sailHalvings {
		middle := (low + high) / 2
		if of(middle) < value {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2
}

// sailField is a part of the sail whose seams run one way: over is a place
// so far along a seam, and so far across the seams.
type sailField struct {
	over func(along, across float64) sailSpot
	// least and most are the numbers of the seams at its ends.
	least, most float64
}

// fields are the parts a sail's cloths are laid in: one, or two either side
// of a mitre.
func (made sailShape) fields() []sailField {
	bottom := made.foot
	if made.Cut == "mitre" {
		bottom = made.mitred
	}
	fields := []sailField{{over: func(along, across float64) sailSpot {
		low := bottom(along)
		return sailSpot{along, low + (1-low)*across}
	}}}
	if made.Cut == "mitre" {
		fields = append(fields, sailField{
			over: func(along, across float64) sailSpot {
				s := 1 - across
				low := made.foot(s)
				return sailSpot{s, low + (made.mitred(s)-low)*along*.9999}
			}})
	}
	for i := range fields {
		one := &fields[i]
		one.least, one.most = math.Inf(1), math.Inf(-1)
		for step := range sailColumns + 1 {
			along := float64(step) / sailColumns
			low, high := one.over(along, 0), one.over(along, 1)
			one.least = min(one.least, made.seamed(low.s, low.v))
			one.most = max(one.most, made.seamed(high.s, high.v))
		}
	}
	return fields
}

// seam is the place on a seam of a number, so far along it.
func (made sailShape) seam(field sailField, number, along float64) sailSpot {
	return field.over(along, risen(number, func(across float64) float64 {
		spot := field.over(along, across)
		return made.seamed(spot.s, spot.v)
	}))
}

// panels lays the cloths, each in one of a few tones, and the laps of the
// seams between them.
func (made sailShape) panels(seed uint64) (tones []sailPile, seams sailPile) {
	tones = make([]sailPile, sailTones)
	if made.Cut == "moulded" {
		tones = tones[:1]
	}
	for _, field := range made.fields() {
		first := int(math.Floor(field.least))
		for number := first; float64(number) < field.most; number++ {
			tone := int(noise.Hash2(seed, int64(number), 3) *
				float64(len(tones)))
			made.both(&tones[tone], sailRows, sailColumns,
				func(row, column float64) (sailSpot, float64) {
					return made.seam(field, float64(number)+row, column),
						sailThick / 2
				})
			lap := sailSeam / made.Panel
			made.both(&seams, 1, sailColumns,
				func(row, column float64) (sailSpot, float64) {
					return made.seam(field, float64(number)+(row-.5)*lap,
						column), sailThick/2 + sailLap
				})
		}
	}
	return tones, seams
}

// tapes lays the doubled cloth along the luff, the leech and the foot.
func (made sailShape) tapes(pile *sailPile) {
	const off = sailThick/2 + 1.6*sailLap
	many := int(made.tall/made.Panel)*2 + 8
	narrow := func(v float64) float64 { return min(sailTape/made.wide(v), .5) }
	made.both(pile, many, 1, func(row, column float64) (sailSpot, float64) {
		return sailSpot{column * narrow(row), row}, off
	})
	made.both(pile, many, 1, func(row, column float64) (sailSpot, float64) {
		return sailSpot{1 - column*narrow(row), row}, off
	})
	made.both(pile, 1, sailColumns,
		func(row, column float64) (sailSpot, float64) {
			return sailSpot{column, made.foot(column) +
				row*sailTape/made.high(column)}, off
		})
}

// patches lays the doubled cloths in the corners, the largest undermost.
func (made sailShape) patches(pile *sailPile) {
	peak := made.flatOf(made.peak)
	corners := made.quarters(peak[0] > made.Patch)
	for layer := range sailLayers {
		reach := made.Patch * float64(sailLayers-layer) / sailLayers
		off := sailThick/2 + sailLap*(2.8+.6*float64(layer))
		// as fine as the cloth under it, or that comes through its belly
		rows := max(6, int(math.Ceil(reach/sailPatchStep)))
		for _, corner := range corners {
			made.both(pile, rows, max(sailTurns, 2*rows),
				func(row, column float64) (sailSpot, float64) {
					p := swung(corner, row*reach, column)
					s, v := made.unflat(p)
					return sailSpot{s, v}, off
				})
		}
		if peak[0] <= made.Patch {
			made.both(pile, rows, 4, func(row, column float64) (sailSpot, float64) {
				return sailSpot{column, 1 - row*reach/made.tall}, off
			})
		}
	}
}

// quarters are the corners a patch goes in, each with a place on the edge
// either side of it, a patch's reach away, so that a patch on a hollow leech
// does not stand out over it. A square head has two of its own.
func (made sailShape) quarters(square bool) [][3][2]float64 {
	reach := func(long float64) float64 { return min(made.Patch/long, .5) }
	aft, up, after := reach(made.wide(0)), reach(made.tall), reach(made.high(1))
	corner := func(s, v, sideS, sideV, otherS, otherV float64) [3][2]float64 {
		return [3][2]float64{made.flat(s, v), made.flat(sideS, sideV),
			made.flat(otherS, otherV)}
	}
	all := [][3][2]float64{corner(0, 0, aft, made.foot(aft), 0, up),
		corner(1, 0, 1-aft, made.foot(1-aft), 1, after)}
	if square {
		over := reach(made.wide(1))
		all = append(all, corner(0, 1, 0, 1-up, over, 1),
			corner(1, 1, 1, 1-after, 1-over, 1))
	}
	return all
}

// swung is a place so far out from a corner, a share of the way round from
// one of its sides to the other.
func swung(corner [3][2]float64, far, share float64) [2]float64 {
	way := func(to [2]float64) float64 {
		return math.Atan2(to[1]-corner[0][1], to[0]-corner[0][0])
	}
	from := way(corner[1])
	turn := math.Remainder(way(corner[2])-from, 2*math.Pi)
	sine, cosine := math.Sincos(from + turn*share)
	return [2]float64{corner[0][0] + far*cosine, corner[0][1] + far*sine}
}

// pockets lays the battens in their pockets, square to the leech as the
// seams are, from the leech in.
func (made sailShape) pockets(pile *sailPile) {
	field := made.fields()[0]
	for _, batten := range made.Battens {
		number := made.seamed(1, batten.Up)
		wide := made.wide(batten.Up)
		first, long := 1-sailInset/wide, 1.0
		if batten.Long > 0 {
			long = min(1, batten.Long/wide)
		}
		made.both(pile, 6, sailColumns,
			func(row, column float64) (sailSpot, float64) {
				spot := made.seam(field, number+
					(row-.5)*sailPocket/made.Panel, first*(1-long*column))
				closed := min(1, sailTaper*min(column, 1-column))
				return spot, sailThick/2 + sailLap*2 + sailBatten3d*
					math.Sqrt(math.Sin(math.Pi*row)*closed)
			})
	}
}

// fibres lays the yarns of a moulded sail, bowed from the clew and the tack
// to the head, and from the tack to the clew.
func (made sailShape) fibres(pile *sailPile) {
	// a yarn starts and stops a little short of the corners, where all of
	// them would be in one place
	const least, most, near = .012, .985, .002
	// The longest runs over half as far again as the luff. A step longer than
	// the cloth's own faces would cut under the belly and come and go.
	steps := int(math.Ceil(1.6 * made.tall / sailYarnStep))
	run := func(line func(t float64) sailSpot) {
		made.both(pile, steps, 1, func(row, column float64) (sailSpot, float64) {
			t := least + row*(most-least)
			spot, before, after := line(t), line(t-near), line(t+near)
			p, q := made.flat(before.s, before.v), made.flat(after.s, after.v)
			x, y := q[0]-p[0], q[1]-p[1]
			// square to the way it runs, so that it is as wide all along
			half := (column - .5) * sailYarn / math.Hypot(x, y)
			at := made.flat(spot.s, spot.v)
			s, v := made.unflat([2]float64{at[0] - y*half, at[1] + x*half})
			return sailSpot{s, v}, sailThick/2 + sailLap*1.7
		})
	}
	for i := range made.Yarns {
		share := (float64(i) + .5) / float64(made.Yarns)
		bow := func(t float64) float64 { return share * math.Sin(math.Pi*t) }
		run(func(t float64) sailSpot { return sailSpot{1 - bow(t), t} })
		run(func(t float64) sailSpot { return sailSpot{bow(t), t} })
		run(func(t float64) sailSpot {
			return sailSpot{t, made.foot(t) + .02 + .45*bow(t)}
		})
	}
}

// piped is a rope through places, with its ends open.
func (pile *sailPile) piped(places []maths.Vec, radius float64) {
	first := len(pile.corners)
	last := len(places) - 1
	for i, place := range places {
		way := places[min(i+1, last)].Sub(places[max(i-1, 0)]).Unit()
		one := way.Cross(maths.V(.48, .13, .87)).Unit()
		other := way.Cross(one)
		for side := range sailSides + 1 {
			sine, cosine := math.Sincos(2 * math.Pi *
				float64(side%sailSides) / sailSides)
			out := one.Scale(cosine).Add(other.Scale(sine))
			pile.corners = append(pile.corners, place.Add(out.Scale(radius)))
			pile.normals = append(pile.normals, out)
		}
	}
	pile.grid(first, last, sailSides)
}

// roped is the rope sewn along the luff and the foot.
func (made sailShape) roped(pile *sailPile) {
	many := int(made.tall/made.Panel) * 4
	var luff, foot []maths.Vec
	for i := range many + 1 {
		luff = append(luff, made.at(0, float64(i)/float64(many)))
	}
	for i := range sailColumns + 1 {
		s := float64(i) / sailColumns
		foot = append(foot, made.at(s, made.foot(s)))
	}
	pile.piped(luff, made.Rope)
	pile.piped(foot, made.Rope)
}

// slid is the slides that hold the luff to its track or its stay.
func (made sailShape) slid(pile *sailPile) {
	for up := made.Slides / 2; up < made.tall-.1; up += made.Slides {
		v, half := up/made.tall, slideLong/2/made.tall
		out := made.along.Scale(-made.Rope)
		pile.piped([]maths.Vec{made.at(0, v-half).Add(out),
			made.at(0, v+half).Add(out)}, slideThick)
	}
}

// letters lays a mark on one side, so that it reads from there. The port one
// is set lower, as the racing rules ask, so that one does not show through
// the other.
func (made sailShape) letters(pile *sailPile, mark sailMark, side float64) error {
	loops, err := typeOutliner{}.Outline(mark.Words, "go-bold", mark.High)
	if err != nil {
		return fmt.Errorf("a sail's mark %q: %w", mark.Words, err)
	}
	out := made.lee.Scale(side)
	aft := 1.0
	if made.up.Cross(out).Dot(made.along) < 0 {
		aft = -1
	}
	var edges [][2][2]float64
	right := 0.0
	for _, loop := range loops {
		for i, p := range loop {
			q := loop[(i+1)%len(loop)]
			edges = append(edges, [2][2]float64{{p.X, p.Y}, {q.X, q.Y}})
			right = max(right, p.X)
		}
	}
	middle := made.flat(mark.At[0], mark.At[1])
	if out.X < 0 {
		middle[1] -= mark.High * 1.25
	}
	for _, piece := range trapezia(edges) {
		pieces := max(1, int(math.Ceil((piece.high[1]-piece.high[0])/sailLetter)))
		pile.laid(made, side, 1, pieces,
			func(row, column float64) (sailSpot, float64) {
				y := piece.y[0] + (piece.y[1]-piece.y[0])*row
				left := piece.low[0] + (piece.high[0]-piece.low[0])*row
				end := piece.low[1] + (piece.high[1]-piece.low[1])*row
				x := left + (end-left)*column - right/2
				s, v := made.unflat([2]float64{middle[0] + aft*x,
					middle[1] + y - mark.High/2})
				return sailSpot{s, v}, sailThick/2 + markLift
			})
	}
	return nil
}

// trapezium is a piece of a letter between two heights: its left and right
// at the lower one and at the higher.
type trapezium struct{ y, low, high [2]float64 }

// trapezia cuts closed outlines into pieces with level tops and bottoms, at
// every corner's height and often enough between to bend with the cloth.
func trapezia(edges [][2][2]float64) []trapezium {
	var levels []float64
	for _, edge := range edges {
		levels = append(levels, edge[0][1])
	}
	slices.Sort(levels)
	var made []trapezium
	for i := 1; i < len(levels); i++ {
		if levels[i]-levels[i-1] < 1e-5 {
			levels[i] = levels[i-1]
			continue
		}
		pieces := math.Ceil((levels[i] - levels[i-1]) / sailLetter)
		for step := range int(pieces) {
			low := levels[i-1] + (levels[i]-levels[i-1])*float64(step)/pieces
			high := levels[i-1] + (levels[i]-levels[i-1])*float64(step+1)/pieces
			made = append(made, inked(edges, low, high)...)
		}
	}
	return made
}

// inked is what lies inside the outlines between two heights with no
// corner between them: every second gap between the edges that cross.
func inked(edges [][2][2]float64, low, high float64) []trapezium {
	var over [][2]float64
	for _, edge := range edges {
		p, q := edge[0], edge[1]
		if p[1] > q[1] {
			p, q = q, p
		}
		middle := (low + high) / 2
		if p[1] >= middle || q[1] <= middle {
			continue
		}
		at := func(y float64) float64 {
			return p[0] + (q[0]-p[0])*(y-p[1])/(q[1]-p[1])
		}
		over = append(over, [2]float64{at(low), at(high)})
	}
	slices.SortFunc(over, func(a, b [2]float64) int {
		if a[0]+a[1] < b[0]+b[1] {
			return -1
		}
		return 1
	})
	var made []trapezium
	for i := 1; i < len(over); i += 2 {
		made = append(made, trapezium{y: [2]float64{low, high},
			low:  [2]float64{over[i-1][0], over[i][0]},
			high: [2]float64{over[i-1][1], over[i][1]}})
	}
	return made
}

// sailLook is the look of cloth in a colour. A renderer may keep one look to
// a name, so the name says the colour.
func (made vehicleSail) sailLook(what string, light, gloss float64,
	seed uint64) thing.Material {
	c := made.Cloth
	colour := maths.RGB(min(1, c[0]*light), min(1, c[1]*light),
		min(1, c[2]*light))
	// cotton is crumpled all over; a moulded sheet is smooth, and any
	// unevenness in it would break up the horizon it mirrors like gravel
	var crumple *thing.Crinkle
	through := colour
	if made.Cut != "moulded" {
		crumple = &thing.Crinkle{Size: .09, Slope: .035,
			Seed: uint32(seed%1000 + 3)}
	}
	if made.Flown != nil {
		// lighter than cotton: it lifts in wide soft waves, and any closer or
		// steeper than this it looks like crumpled paper
		crumple = &thing.Crinkle{Size: 1.3, Slope: .022,
			Seed: uint32(seed%1000 + 3)}
		// light that has gone through thin cloth has met its colour twice
		through = maths.RGB(colour.R*colour.R, colour.G*colour.G,
			colour.B*colour.B)
	}
	return thing.Material{Name: fmt.Sprintf("%s, %.4f %.4f %.4f, %.2f", what,
		colour.R, colour.G, colour.B, made.Lit), Colour: colour,
		Glow: through.Scale(made.Lit), Gloss: gloss, Index: 1.5, Satin: .55,
		Crinkle: crumple}
}

// sailBronze is the metal of the slides, and sailAlloy of the headboard.
var (
	sailBronze = thing.Material{Name: "sail bronze",
		Colour: maths.RGB(.30, .17, .07), Gloss: .6, Index: 1.5, Satin: .4}
	sailAlloy = thing.Material{Name: "headboard alloy",
		Colour: maths.RGB(.42, .43, .45), Gloss: .6, Index: 1.5, Satin: .4}
)

// sailSewer turns piles of faces into meshes of a build, and keeps the first
// thing that went wrong.
type sailSewer struct {
	build   *showcaseBuild
	trouble error
}

// put makes a pile of faces a mesh in a material. One with nothing in it is
// nothing.
func (to *sailSewer) put(pile sailPile, of thing.Material) {
	if to.trouble != nil || len(pile.faces) == 0 {
		return
	}
	shape, err := mesh.New(pile.corners, pile.faces, pile.normals, true)
	if err != nil {
		to.trouble = fmt.Errorf("a sail's %s: %w", of.Name, err)
		return
	}
	to.build.object.native = append(to.build.object.native,
		thing.Thing{Shape: shape, Motion: thing.Still(maths.Local()),
			Material: &of})
}

// sail builds the sail: its cloths, then everything that is sewn to them.
func (spec vehiclePartSpec) sail(b *showcaseBuild) error {
	if spec.Sail.Flown != nil {
		return spec.flown(b)
	}
	made, err := spec.Sail.shape()
	if err != nil {
		return err
	}
	to := sailSewer{build: b}
	put := to.put
	gloss := .12
	if made.Cut == "moulded" {
		gloss = .2
	}
	tones, double := made.panels(spec.Seed)
	for i, tone := range tones {
		put(tone, made.sailLook("sailcloth", 1-sailTone*float64(i), gloss,
			spec.Seed))
	}
	made.tapes(&double)
	if made.Patch > 0 {
		made.patches(&double)
	}
	put(double, made.sailLook("doubled sailcloth", sailDoubled, gloss,
		spec.Seed))
	made.fitted(put, spec.Seed)
	if err := made.marked(put); err != nil {
		return err
	}
	return to.trouble
}

// fitted puts on the battens, the rope, the slides and the headboard.
func (made sailShape) fitted(put func(sailPile, thing.Material), seed uint64) {
	var pockets, yarns, rope, slides, board sailPile
	made.pockets(&pockets)
	put(pockets, made.sailLook("batten pocket", .94, .12, seed))
	if made.Yarns > 0 {
		made.fibres(&yarns)
		put(yarns, made.sailLook("sail yarn", .35, .4, seed))
	}
	if made.Rope > 0 {
		made.roped(&rope)
		put(rope, made.sailLook("bolt rope", .72, .05, seed))
	}
	if made.Slides > 0 {
		made.slid(&slides)
		put(slides, sailBronze)
	}
	if made.Board > 0 {
		made.both(&board, 4, 2, func(row, column float64) (sailSpot, float64) {
			return sailSpot{column, 1 - row*made.Board/made.tall}, boardThick
		})
		put(board, sailAlloy)
	}
}

// marked sews on the words.
func (made sailShape) marked(put func(sailPile, thing.Material)) error {
	for _, mark := range made.Marks {
		var pile sailPile
		for _, side := range []float64{1, -1} {
			if err := made.letters(&pile, mark, side); err != nil {
				return err
			}
		}
		c := mark.Colour
		put(pile, thing.Material{Name: fmt.Sprintf("sail mark, %.4f %.4f %.4f",
			c[0], c[1], c[2]), Colour: maths.RGB(c[0], c[1], c[2]),
			Gloss: .1, Index: 1.5, Satin: .6})
	}
	return nil
}
