package larder

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// What is knocked together out of boards: cases, crates, bins, egg racks. And
// the stores book.

const (
	// Sawn keeps a board's faces flat up to its bevels: the cosine of 26
	// degrees.
	Sawn = 0.9
	// bevel is what is off a board's edges, in metres.
	bevel = .0016
)

// boarding is one board on its way into a skin: its first corner there, and
// its middle.
type boarding struct {
	skin   *Skin
	first  int
	middle maths.Vec
}

// board adds a sawn board between two corners, its edges taken off.
func (skin *Skin) board(low, high maths.Vec) {
	of := boarding{skin, len(skin.Corners), low.Add(high).Scale(.5)}
	ends := [2][3]float64{{low.X, low.Y, low.Z}, {high.X, high.Y, high.Z}}
	for corner := range 8 {
		for face := range 3 {
			var at [3]float64
			for axis := range at {
				side := corner >> axis & 1
				at[axis] = ends[side][axis]
				if axis != face {
					at[axis] += bevel * float64(1-2*side)
				}
			}
			skin.Corners = append(skin.Corners, maths.V(at[0], at[1], at[2]))
		}
	}
	for face := range 3 {
		a, b := 1<<((face+1)%3), 1<<((face+2)%3)
		for side := range 2 {
			on := side << face
			of.quad(face, on, on|a, on|a|b, on|b)
			of.edge((face+1)%3, (face+2)%3, side*a, 1<<face)
			of.edge((face+1)%3, (face+2)%3, side*a+b, 1<<face)
		}
	}
	for corner := range 8 {
		of.face(3*corner, 3*corner+1, 3*corner+2)
	}
	skin.Paint = slices.Clone(skin.Corners)
}

// quad is one flat side: four of the board's corners as that side has them.
func (of boarding) quad(side, a, b, c, d int) {
	of.face(3*a+side, 3*b+side, 3*c+side)
	of.face(3*a+side, 3*c+side, 3*d+side)
}

// edge is the bevel between two sides, from a corner to the next one along.
func (of boarding) edge(one, other, corner, along int) {
	next := corner | along
	of.face(3*corner+one, 3*next+one, 3*next+other)
	of.face(3*corner+one, 3*next+other, 3*corner+other)
}

// face adds a face, turned to look out of the board.
func (of boarding) face(a, b, c int) {
	face := [3]int{of.first + a, of.first + b, of.first + c}
	if of.skin.across(face).Dot(of.skin.Corners[face[0]].Sub(of.middle)) < 0 {
		face[1], face[2] = face[2], face[1]
	}
	of.skin.Faces = append(of.skin.Faces, face)
}

// joinery is a box as it is being knocked together: the boards that run
// across it, those that run back and those that stand, and its nails.
type joinery struct {
	long, short, upright, nails Skin
	drawn                       *chance
}

// joined starts a box. The seed says how its boards were sawn.
func (on *bench) joined() *joinery {
	return &joinery{drawn: &chance{seed: on.seed, of: 3}}
}

// sawn is a board's corners, a hair short of where they ought to be.
func (job *joinery) sawn(low, high maths.Vec) (maths.Vec, maths.Vec) {
	const short = .0012
	off := func() maths.Vec {
		return maths.V(job.drawn.next(), job.drawn.next(),
			job.drawn.next()).Scale(short)
	}
	return low.Add(off()), high.Sub(off())
}

// nail is a flat head on what faces a way, along z or up.
func (job *joinery) nail(at maths.Vec, up bool) {
	const head, proud = .0036, .0009
	job.nails.Wrap(6, 18, false, 0, func(u, v float64) maths.Vec {
		p := globe(u, v)
		if up {
			return at.Add(maths.V(head*p.X, proud*p.Y, head*p.Z))
		}
		return at.Add(maths.V(head*p.X, head*p.Z, proud*p.Y))
	})
}

// chest is a box's walls: half its width and depth, how high they are, their
// thickness, and how many boards high with what gap between.
type chest struct {
	wide, deep, high, thick, gap float64
	rows                         int
}

// each is from one board's foot to the next.
func (box chest) each() float64 {
	return (box.high + box.gap) / float64(box.rows)
}

// walls puts up the four sides, nailed through the front and the back.
func (job *joinery) walls(box chest) {
	const in = .4 // of the thickness, a nail from the end
	w, d, t := box.wide, box.deep, box.thick
	for row := range box.rows {
		low := float64(row) * box.each()
		high := low + box.each() - box.gap
		for _, hand := range []float64{-1, 1} {
			z, x := hand*(d-t/2), hand*(w-t/2)
			job.long.board(job.sawn(maths.V(-w, low, z-t/2),
				maths.V(w, high, z+t/2)))
			job.short.board(job.sawn(maths.V(x-t/2, low, t-d),
				maths.V(x+t/2, high, d-t)))
			for _, up := range []float64{.25, .75} {
				at := low + up*(high-low)
				job.nail(maths.V(w-in*t, at, hand*(d-nailIn)), false)
				job.nail(maths.V(in*t-w, at, hand*(d-nailIn)), false)
			}
		}
	}
}

// nailIn is how far in a nail's middle is from where a face ought to be: a
// face may be a hair short of it. In metres.
const nailIn = .0008

// nailedDown puts a nail at both ends of each of a lid's boards.
func (job *joinery) nailedDown(w, d, high float64) {
	const in, boards = .006, 4
	for i := range boards {
		z := d * (2*float64(i) + 1 - boards) / boards
		job.nail(maths.V(in-w, high-nailIn, z), true)
		job.nail(maths.V(w-in, high-nailIn, z), true)
	}
}

// decked lays boards from side to side of a box, from one height to another.
// There are an even number, so that one ends at its middle, as the grain does.
func (skin *Skin) decked(job *joinery, w, d, low, high, gap float64) {
	const boards = 4
	each := 2 * d / boards
	for i := range boards {
		from := -d + float64(i)*each
		skin.board(job.sawn(maths.V(-w, low, from),
			maths.V(w, high, from+each-gap)))
	}
}

// deal is pale sawn wood in boards so wide. Its colour is picked.
func deal(name string, along, across maths.Vec, board float64,
	seed uint64) *thing.Material {
	const seam = .0008
	made := wooden(name, [3]float64{.47, .315, .155}, along, across, seed)
	wood := made.Texture.(weathering.Timber)
	wood.Board, wood.Seam = board, seam
	made.Texture, made.Gloss = wood, .10
	return made
}

// finished puts a box's boards on the bench. What is stencilled on its front
// is on the boards that run across it.
func (on *bench) finished(job *joinery, name string, wide float64,
	marks func(of *thing.Material)) {
	east, up, south := maths.V(1, 0, 0), maths.V(0, 1, 0), maths.V(0, 0, 1)
	long := deal(name+" boards", east, up, wide, on.seed)
	if marks != nil {
		marks(long)
	}
	on.put(&job.long, Sawn, long)
	on.put(&job.short, Sawn, deal(name+" ends", south, up, wide, on.seed+1))
	if len(job.upright.Faces) > 0 {
		on.put(&job.upright, Sawn, deal(name+" battens", up, east, .3,
			on.seed+2))
	}
	on.put(&job.nails, Round, &thing.Material{Name: "nail",
		Colour: maths.RGB(.10, .075, .055), Gloss: .5, Index: 1.8, Satin: .5})
}

// packed is a deal case, battened at its ends, with rope to lift it by.
func (ware Ware) packed(on *bench, form wareForm) {
	const thick, batten, wide, gap = .014, .012, .044, .0012
	w, d, high := form.Size[0]-batten, form.Size[1], form.high()
	job := on.joined()
	box := chest{wide: w, deep: d, high: high - thick, thick: thick,
		gap: gap, rows: 2}
	job.walls(box)
	job.long.decked(job, w-thick, d-thick, 0, thick, gap)
	for _, x := range []float64{-w - batten/2, w + batten/2} {
		for _, z := range []float64{-d + wide/2, d - wide/2} {
			job.upright.board(job.sawn(maths.V(x-batten/2, 0, z-wide/2),
				maths.V(x+batten/2, high, z+wide/2)))
		}
	}
	on.becket(w, high)
	if !ware.Open {
		job.nailedDown(w, d, high)
	}
	on.finished(job, "case", box.each(), func(of *thing.Material) {
		on.stencil(of, ware.Side, onFront(high/2, d, 1.7*w, .62*high, thick))
	})
	if ware.Open {
		const full = .66 // and a little over
		on.filledIf(ware, box, full*high)
		return
	}
	lid := &Skin{}
	lid.decked(job, w, d, high-thick, high, gap)
	cover := deal("case lid", maths.V(1, 0, 0), maths.V(0, 0, 1), d/2,
		on.seed+3)
	on.stencil(cover, ware.Top, fromOver(high, 1.6*w, 1.6*d, thick))
	on.put(lid, Sawn, cover)
}

// filledIf fills an open box, where the file says with what.
func (on *bench) filledIf(ware Ware, box chest, level float64) {
	if ware.Holds == "" {
		return
	}
	on.filled(ware.Holds, Plan{box.wide - box.thick, box.deep - box.thick,
		2 * planLeft}, 2*box.thick, level)
}

// becket is a loop of rope at each end of a case.
func (on *bench) becket(wide, high float64) {
	const apart, drop, rope, pieces = .058, .050, .0055, 16
	skin := &Skin{}
	for _, hand := range []float64{-1, 1} {
		var line []maths.Vec
		for i := range pieces + 1 {
			sine, cosine := math.Sincos(math.Pi * float64(i) / pieces)
			line = append(line, maths.V(hand*(wide+rope*(1+.6*sine)),
				.78*high-drop*sine, apart*cosine))
		}
		skin.Cord(line, rope, 12, hand, nil)
	}
	on.put(skin, Edged, twined("case rope", paleTwine))
}

// crate is slats on four posts, with a paper label across its front. Its posts
// stand over its rim, so that another on them does not press the fruit.
func (ware Ware) crate(on *bench, form wareForm) {
	const thick, post, gap, over = .009, .022, .020, .025
	w, d, high := form.Size[0], form.Size[1], form.high()-over
	job := on.joined()
	box := chest{wide: w, deep: d, high: high, thick: thick, gap: gap,
		rows: 3}
	job.walls(box)
	job.long.decked(job, w-thick, d-thick, 0, thick, gap/2)
	for _, x := range []float64{-1, 1} {
		for _, z := range []float64{-1, 1} {
			at := maths.V(x*(w-thick-post/2), 0, z*(d-thick-post/2))
			half := maths.V(post/2, 0, post/2)
			job.upright.board(at.Sub(half),
				at.Add(half).Add(maths.V(0, high+over, 0)))
		}
	}
	on.finished(job, "crate", box.each(), nil)
	on.filled(ware.Holds, Plan{w - 2*thick, d - 2*thick, .006}, thick,
		.80*high)
	if ware.Side == nil {
		return
	}
	const off, share, tall = .0013, .62, .70
	paper := &Skin{}
	flat := func(u, v float64) maths.Vec { return maths.V(u, v, 0) }
	paper.Sheet(1, 1, func(u, v float64) maths.Vec {
		return maths.V(share*w*(2*u-1), high*(.5+tall*(v-.5)), d+off)
	}, flat)
	on.label(paper, ware.Side, 2*share*w, tall*high, false)
}

// bin is a stores bin with a lid on iron straps, shut or stood open.
func (ware Ware) bin(on *bench, form wareForm) {
	const thick, gap, cover, lip = .018, .0010, .016, .014
	w, d, high := form.Size[0], form.Size[1], form.high()
	job := on.joined()
	box := chest{wide: w, deep: d, high: high - cover, thick: thick,
		gap: gap, rows: 4}
	job.walls(box)
	job.long.decked(job, w-thick, d-thick, 0, thick, gap)
	on.finished(job, "bin", box.each(), func(of *thing.Material) {
		on.stencil(of, ware.Side, onFront(.56*high, d, 1.5*w, .42*high,
			thick))
	})
	lid, straps := &Skin{}, &Skin{}
	lid.board(maths.V(-w-lip, high-cover, -d), maths.V(w+lip, high, d+lip))
	for _, x := range []float64{-.6 * w, .6 * w} {
		const half, iron = .016, .003
		straps.board(maths.V(x-half, high-iron/2, -d),
			maths.V(x+half, high+iron, .5*d))
	}
	if ware.Open {
		hinge := maths.V(0, high-cover, -d)
		lid.stoodUp(hinge)
		straps.stoodUp(hinge)
		on.filledIf(ware, box, .78*high)
	}
	wood := deal("bin lid", maths.V(1, 0, 0), maths.V(0, 0, 1), 2*d,
		on.seed+3)
	on.stencil(wood, ware.Top, fromOver(high, 1.5*w, 1.4*d, cover))
	on.put(lid, Sawn, wood)
	on.put(straps, Sawn, blackIron())
}

// stoodUp turns a skin a quarter back about a hinge along x. Its paint stays
// where it was, and so do its grain and its words.
func (skin *Skin) stoodUp(hinge maths.Vec) {
	for i, at := range skin.Corners {
		off := at.Sub(hinge)
		skin.Corners[i] = hinge.Add(maths.V(off.X, off.Z, -off.Y))
	}
}

// card is a printed face, stood up: a gauge's dial, or a slate.
func (ware Ware) card(on *bench, form wareForm) {
	const edge = .0004
	plan, high := form.plan(), form.high()
	face, side := &Skin{}, &Skin{}
	face.Loft(plan, [][2]float64{{edge, high}, {2 * edge, high}}, true, nil)
	face.FromAbove(plan, 0)
	side.Loft(plan, [][2]float64{{edge, 0}, {0, edge}, {0, high - edge},
		{edge, high}}, false, nil)
	for _, skin := range []*Skin{face, side} {
		for i, at := range skin.Corners { // its foot was to the front
			skin.Corners[i] = maths.V(at.X, -at.Z, at.Y)
		}
	}
	on.label(face, ware.Top, 2*plan.Wide, 2*plan.Deep, false)
	on.put(side, Edged, &thing.Material{Name: "card edge",
		Colour: maths.RGB(.10, .095, .085), Gloss: .1, Index: 1.4})
}

// eggRack is a board of eggs between two cleats, which the next one stands on.
func (ware Ware) eggRack(on *bench, form wareForm) {
	const board, cleat, sunk = .012, .012, .008
	w, d, high := form.Size[0], form.Size[1], form.high()
	job, skin := on.joined(), &Skin{}
	skin.board(maths.V(-w+cleat, 0, -d), maths.V(w-cleat, board, d))
	for _, x := range []float64{-w, w - cleat} {
		skin.board(job.sawn(maths.V(x, 0, -d), maths.V(x+cleat, high, d)))
	}
	on.put(skin, Sawn, deal("egg rack", maths.V(1, 0, 0), maths.V(0, 0, 1),
		.3, on.seed))
	on.pieces(ware.Holds, FlatCell(sunk, sunk+2*high,
		Plan{w - 1.5*cleat, d, 2 * planLeft}))
}

// ledger is the stores book lying open, written on both its pages.
func (ware Ware) ledger(on *bench, form wareForm) {
	const cover, over, fall, sag, rows, across = .004, .006, .018, .20, 2, 60
	w, d, thick := form.Size[0], form.Size[1], form.high()
	leather := &Skin{}
	leather.board(maths.V(-w-over, 0, -d-over), maths.V(w+over, cover, d+over))
	on.put(leather, Sawn, &thing.Material{Name: "ledger cover",
		Colour: maths.RGB(.13, .030, .016), Gloss: .35, Index: 1.5, Satin: .5,
		Crinkle: &thing.Crinkle{Size: .003, Slope: .10, Seed: 8}})
	high := func(x float64) float64 { // the pages dip into the spine
		off := math.Abs(x)
		return cover + (thick-cover)*(1-.9*math.Exp(-off/fall))*
			(1-sag*off/w)
	}
	chart := func(u, v float64) maths.Vec { return maths.V(u, v, 0) }
	page := &Skin{}
	page.Sheet(rows, across, func(u, v float64) maths.Vec {
		x := w * (2*u - 1)
		return maths.V(x, high(x), d*(1-2*v))
	}, chart)
	on.label(page, ware.Top, 2*w, 2*d, false)
	edges := &Skin{}
	for _, hand := range []float64{-1, 1} {
		edges.Sheet(1, across, func(u, v float64) maths.Vec {
			x := hand * w * (2*u - 1)
			return maths.V(x, cover+v*(high(x)-cover), hand*d)
		}, chart)
		edges.Sheet(1, 1, func(u, v float64) maths.Vec {
			return maths.V(hand*w, cover+v*(high(w)-cover), hand*d*(1-2*u))
		}, chart)
	}
	on.put(edges, Edged, &thing.Material{Name: "page edges",
		Colour: maths.RGB(.56, .47, .31), Gloss: .05, Index: 1.4})
}
