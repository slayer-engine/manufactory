package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"gopkg.in/yaml.v3"
)

// vehicleQuilt is a pattern sewn through a cover into thin foam.
type vehicleQuilt struct {
	// Pattern is diamond, hexagon or fork: a field of small marks with
	// three arms each.
	Pattern string `yaml:"pattern"`
	// Size is how wide one diamond or hexagon is, or how far one fork is
	// from the next, in metres.
	Size float64 `yaml:"size"`
	// Aspect is how tall one is for its width. Left out it is one.
	Aspect float64 `yaml:"aspect,omitempty"`
	// Dimple is how far the cover dips along the lines, in metres.
	Dimple float64 `yaml:"dimple,omitempty"`
	// Thread is what it is sewn with.
	Thread *threadLook `yaml:"thread,omitempty"`
}

// vehicleTopstitch is a double row of stitches, along the edges or either
// side of a seam.
type vehicleTopstitch struct {
	// Edge is how far in from the outline the outer row lies, in metres.
	// Nought is no rows along the edges.
	Edge float64 `yaml:"edge,omitempty"`
	// Seams are straight joins across the face, each [x, y, x, y] from one
	// end to the other, where one is the edge and minus one the other edge.
	Seams [][4]float64 `yaml:"seams,omitempty"`
	// Apart is how far one row is from the other, in metres.
	Apart float64 `yaml:"apart,omitempty"`
	// Thread is what it is sewn with. Left out it is the quilt's.
	Thread *threadLook `yaml:"thread,omitempty"`
}

// threadLook is a thread: the name of a finish, or a colour of its own.
type threadLook struct {
	finish string
	colour *[3]float64
}

// sewnLine is a line on a cover's unbent face. The dip in the cover and the
// stitches are both read from it.
type sewnLine struct {
	path  [][2]float64
	deep  float64 // the cover dips along it, in metres
	broad float64 // how fast it rises again on either side, in metres
	pitch float64 // from one stitch to the next, or nought for a bare seam
	look  threadLook
	whole bool // one thread lies along all of it
}

// sewnPiece is one straight piece of a line.
type sewnPiece struct {
	from, to    [2]float64
	deep, broad float64
}

// sewing is all the lines on a cover, with the pieces near any place kept
// by square so that they are quick to find.
type sewing struct {
	lines  []sewnLine
	pieces []sewnPiece
	square float64
	near   map[[2]int][]int32
}

// A stitch and its dip, in metres, picked by eye from car seats.
const (
	stitchPitch  = .0046  // from one stitch to the next
	stitchShare  = .72    // of the pitch, that thread shows for
	stitchThick  = .00045 // the radius of the thread
	stitchLift   = .30    // of the radius, that its middle lies over the cover
	stitchDive   = 1.2    // of the radius, that its ends lie under it
	stitchMost   = 40_000 // on one cushion
	quiltDimple  = .0025  // how far a cover dips that does not say
	quiltLow     = .020   // the smallest pattern that can be sewn
	quiltHigh    = .400   // and the largest
	quiltBroad   = .20    // of a pattern's size, that its dip is broad
	quiltMargin  = .012   // kept clear along the edge
	quiltMarks   = 20_000 // on one cushion
	creaseWide   = .0040  // the sharp bottom of a dip
	dipReach     = 3.0    // of how broad a dip is, where it has gone
	forkArm      = .34    // of a pattern's size, that one arm is long
	forkRow      = .866   // of its size, from one row to the next
	forkLean     = 80.0   // degrees round from starboard, of the first arm
	forkThick    = .00055 // the radius of its thread
	forkBow      = .13    // of an arm's length, that its middle bends aside
	forkBends    = 6      // straight pieces that the dip under an arm is of
	rowApart     = .008   // between the two rows, left out
	rowDeep      = .0012  // the dip along a row
	rowBroad     = .0030
	rowClear     = .006  // kept clear of pattern past a row
	seamDeep     = .0035 // the fold where two covers are joined
	seamBroad    = .0040
	outlineSteps = 480
	// halvings of a mark, to find where it meets the outline to a micron
	outlineHalvings = 16
	squareLow       = .02 // the side of a square the pieces are kept by
	squareMany      = 200 // squares across a large cushion
	threadName      = "waxed thread"
)

// UnmarshalYAML reads a finish's name, or a colour as three numbers.
func (look *threadLook) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return node.Decode(&look.finish)
	}
	look.colour = new([3]float64)
	return node.Decode(look.colour)
}

// check refuses a thread of no known finish and no true colour.
func (look *threadLook) check() error {
	if look == nil {
		return nil
	}
	if look.colour == nil {
		if _, known := vehicleMaterials[look.finish]; !known || look.finish == "" {
			return fmt.Errorf("no finish is called %q for a thread", look.finish)
		}
		return nil
	}
	for _, channel := range look.colour {
		if !(channel >= 0 && channel <= 1) {
			return fmt.Errorf("a thread's colour is linear, from 0 to 1")
		}
	}
	return nil
}

// orElse is the thread, or another where there is none.
func (look *threadLook) orElse(other threadLook) threadLook {
	if look == nil {
		return other
	}
	return *look
}

// slot is the finish a thread or a piping is drawn in, before any colour of
// its own: plain is the one for a look that names none.
func (look threadLook) slot(plain slot) slot {
	if look.finish == "" {
		return plain
	}
	return vehicleMaterials[look.finish]
}

// dyed is a material in the look's own colour, if it has one.
func (look threadLook) dyed(made *thing.Material) *thing.Material {
	if look.colour == nil {
		return made
	}
	c, cut := *look.colour, *made
	cut.Name = fmt.Sprintf("%s, %.3f %.3f %.3f", made.Name, c[0], c[1], c[2])
	cut.Colour = maths.RGB(c[0], c[1], c[2])
	return &cut
}

// check refuses a quilt that cannot be sewn on a cushion.
func (quilt vehicleQuilt) check(made cushion) error {
	switch quilt.Pattern {
	case "diamond", "hexagon", "fork":
	default:
		return fmt.Errorf("a quilt's pattern is diamond, hexagon or fork")
	}
	switch {
	case !(quilt.Size >= quiltLow && quilt.Size <= quiltHigh):
		return fmt.Errorf("a quilt's size is from %g to %g m",
			quiltLow, quiltHigh)
	case !(quilt.aspect() >= .4 && quilt.aspect() <= 3):
		return fmt.Errorf("a quilt's aspect is from 0.4 to 3")
	case !(quilt.Dimple >= 0 && quilt.Dimple <= min(.012, made.deep/4)):
		return fmt.Errorf("a dimple is at most 12 mm, and a quarter of the depth")
	case made.wide*made.tall/(quilt.Size*quilt.Size*quilt.aspect()) > quiltMarks:
		return fmt.Errorf("the quilt is too fine for a cushion this large")
	}
	return quilt.Thread.check()
}

// aspect is how tall one of the pattern is for its width.
func (quilt vehicleQuilt) aspect() float64 {
	if quilt.Aspect == 0 {
		return 1
	}
	return quilt.Aspect
}

// check refuses rows that cannot be sewn on a cushion.
func (rows vehicleTopstitch) check(made cushion) error {
	apart, narrow := rows.apart(), min(made.wide, made.tall)
	switch {
	case rows.Edge == 0 && len(rows.Seams) == 0:
		return fmt.Errorf("a topstitch needs an edge, seams or both")
	case !(rows.Edge >= 0 && apart >= .003 && rows.Edge+apart <= narrow/4):
		return fmt.Errorf("the rows are 3 mm apart or more, and in the outer " +
			"quarter of the cushion")
	case len(rows.Seams) > 12:
		return fmt.Errorf("a cushion has at most 12 seams")
	}
	for _, seam := range rows.Seams {
		if !vehicleValues(seam[:], 1) ||
			math.Hypot(seam[2]-seam[0], seam[3]-seam[1]) < .05 {
			return fmt.Errorf("a seam is [x, y, x, y], each from -1 to 1")
		}
	}
	return rows.Thread.check()
}

// apart is how far one row is from the other.
func (rows vehicleTopstitch) apart() float64 {
	if rows.Apart == 0 {
		return rowApart
	}
	return rows.Apart
}

// checkStitches refuses a cushion with more stitches than can be drawn.
func (made cushion) checkStitches() error {
	count := 0.
	for _, line := range made.lines() {
		if line.pitch > 0 {
			count += pathLong(line.path) / line.pitch
		}
	}
	if count > stitchMost {
		return fmt.Errorf("%.0f stitches is more than %d", count, stitchMost)
	}
	return nil
}

// lines are all the lines sewn on the cover: this is the one list that the
// dips and the stitches are made from.
func (made cushion) lines() []sewnLine {
	var rows []sewnLine
	var quilted threadLook
	if quilt := made.cover.Quilt; quilt != nil {
		quilted = quilt.Thread.orElse(quilted)
	}
	if made.cover.Topstitch != nil {
		rows = made.cover.Topstitch.lines(made, quilted)
	}
	if made.cover.Quilt == nil {
		return rows
	}
	return append(made.cover.Quilt.lines(made, quilted), rows...)
}

// lines are the pattern's, over as much of the face as is kept for it.
func (quilt vehicleQuilt) lines(made cushion, look threadLook) []sewnLine {
	margin, clear := quiltMargin, 0.
	if rows := made.cover.Topstitch; rows != nil {
		clear = rows.apart()/2 + rowClear
		if rows.Edge > 0 {
			margin = rows.Edge + rows.apart() + rowClear
		}
	}
	reach := [2]float64{made.wide/2 - margin, made.tall/2 - margin}
	line := sewnLine{deep: quilt.Dimple, broad: quiltBroad * quilt.Size,
		pitch: stitchPitch, look: look}
	if quilt.Dimple == 0 {
		line.deep = min(quiltDimple, made.deep/4)
	}
	line.whole = quilt.Pattern == "fork"
	var all []sewnLine
	for _, mark := range quilt.marks(made, reach) {
		mark = made.rounded(mark, reach)
		if pathLong(mark[:]) < stitchPitch || made.nearSeam(mark, clear) {
			continue
		}
		line.path = [][2]float64{mark[0], mark[1]}
		if line.whole {
			line.path = bowed(mark)
		}
		all = append(all, line)
	}
	return all
}

// rounded is a mark cut off where it passes the outline of what is kept for
// the pattern, which is as round at its corners as the cushion. One with both
// ends outside comes back with no length.
func (made cushion) rounded(mark [2][2]float64, reach [2]float64) [2][2]float64 {
	inside := func(p [2]float64) bool {
		return made.level(p[0]/reach[0], p[1]/reach[1]) <= 1
	}
	from, to := inside(mark[0]), inside(mark[1])
	if from && to {
		return mark
	}
	if !from && !to {
		return [2][2]float64{mark[0], mark[0]}
	}
	in, out := mark[0], mark[1]
	if to {
		in, out = out, in
	}
	keep := in
	for range outlineHalvings {
		middle := [2]float64{(in[0] + out[0]) / 2, (in[1] + out[1]) / 2}
		if inside(middle) {
			in = middle
		} else {
			out = middle
		}
	}
	return [2][2]float64{keep, in}
}

// bowed is the way a fork's arm lies, from the middle of the mark to its
// tip: a little to one side of straight, and the same side for all three.
func bowed(mark [2][2]float64) [][2]float64 {
	wayX, wayY := mark[1][0]-mark[0][0], mark[1][1]-mark[0][1]
	path := make([][2]float64, forkBends+1)
	for i := range path {
		at := float64(i) / forkBends
		aside := forkBow * 4 * at * (1 - at)
		path[i] = [2]float64{mark[0][0] + at*wayX - aside*wayY,
			mark[0][1] + at*wayY + aside*wayX}
	}
	return path
}

// marks are the pattern's straight pieces, cut off at its reach.
func (quilt vehicleQuilt) marks(made cushion, reach [2]float64) [][2][2]float64 {
	var all [][2][2]float64
	wide, tall := quilt.Size, quilt.Size*quilt.aspect()
	over := func(rows, columns float64, each func(i, j int)) {
		most := [2]int{int(reach[0]/columns) + 2, int(reach[1]/rows) + 2}
		for j := -most[1]; j <= most[1]; j++ {
			for i := -most[0]; i <= most[0]; i++ {
				each(i, j)
			}
		}
	}
	add := func(x, y, toX, toY float64) {
		if cut, kept := clipped([2][2]float64{{x, y}, {toX, toY}}, reach); kept {
			all = append(all, cut)
		}
	}
	switch quilt.Pattern {
	case "diamond":
		over(tall/2, wide/2, func(i, j int) {
			if (i+j)&1 != 0 {
				return
			}
			x, y := float64(i)*wide/2, float64(j)*tall/2
			add(x, y, x+wide/2, y+tall/2)
			add(x, y, x+wide/2, y-tall/2)
		})
	case "hexagon":
		// a hexagon stands on a corner; each draws the three sides to its
		// right, and its neighbours draw the others
		corner := tall / math.Sqrt(3)
		over(1.5*corner, wide, func(i, j int) {
			x := (float64(i) + float64(j&1)/2) * wide
			y := float64(j) * 1.5 * corner
			add(x, y+corner, x+wide/2, y+corner/2)
			add(x+wide/2, y+corner/2, x+wide/2, y-corner/2)
			add(x+wide/2, y-corner/2, x, y-corner)
		})
	case "fork":
		over(forkRow*tall, wide, func(i, j int) {
			x := (float64(i) + float64(j&1)/2) * wide
			y := float64(j) * forkRow * tall
			arm := forkArm * max(wide, tall)
			if made.level((math.Abs(x)+arm)/reach[0], (math.Abs(y)+arm)/reach[1]) > 1 {
				return // a mark is whole or it is not there
			}
			for turn := range 3 {
				sine, cosine := math.Sincos((forkLean + 120*float64(turn)) *
					maths.Degree)
				add(x, y, x+forkArm*wide*cosine, y+forkArm*tall*sine)
			}
		})
	}
	return all
}

// clipped is a straight piece cut off at a box about the middle, and whether
// enough is left of it to sew.
func clipped(piece [2][2]float64, reach [2]float64) ([2][2]float64, bool) {
	first, last := 0., 1.
	for axis := range 2 {
		from, way := piece[0][axis], piece[1][axis]-piece[0][axis]
		for _, side := range [2]float64{-1, 1} {
			// how far outside this edge it starts, and how fast it goes out
			out, going := side*from-reach[axis], side*way
			switch {
			case going > 0:
				last = min(last, -out/going)
			case going < 0:
				first = max(first, -out/going)
			case out > 0:
				return piece, false
			}
		}
	}
	at := func(share float64) [2]float64 {
		return [2]float64{lerp(piece[0][0], piece[1][0], share),
			lerp(piece[0][1], piece[1][1], share)}
	}
	cut := [2][2]float64{at(first), at(last)}
	return cut, last > first && pathLong(cut[:]) > stitchPitch
}

// nearSeam is whether a mark comes within a distance of a topstitched seam.
func (made cushion) nearSeam(mark [2][2]float64, clear float64) bool {
	if made.cover.Topstitch == nil {
		return false
	}
	middle := [2]float64{(mark[0][0] + mark[1][0]) / 2, (mark[0][1] + mark[1][1]) / 2}
	for _, seam := range made.cover.Topstitch.Seams {
		from, to := made.seamEnds(seam)
		for _, p := range [][2]float64{mark[0], middle, mark[1]} {
			if offPiece(p, from, to) < clear {
				return true
			}
		}
	}
	return false
}

// seamEnds are a seam's two ends in metres.
func (made cushion) seamEnds(seam [4]float64) (from, to [2]float64) {
	return [2]float64{seam[0] * made.wide / 2, seam[1] * made.tall / 2},
		[2]float64{seam[2] * made.wide / 2, seam[3] * made.tall / 2}
}

// lines are the double rows, and the bare seams that some lie either side of.
func (rows vehicleTopstitch) lines(made cushion, quilted threadLook) []sewnLine {
	var all []sewnLine
	row := sewnLine{deep: rowDeep, broad: rowBroad, pitch: stitchPitch,
		look: rows.Thread.orElse(quilted)}
	if rows.Edge > 0 {
		for _, in := range [2]float64{rows.Edge, rows.Edge + rows.apart()} {
			row.path = made.outline(in)
			all = append(all, row)
		}
	}
	for _, seam := range rows.Seams {
		from, to := made.seamEnds(seam)
		all = append(all, sewnLine{path: [][2]float64{from, to},
			deep: min(seamDeep, made.deep/4), broad: seamBroad})
		long := pathLong([][2]float64{from, to})
		offX := -(to[1] - from[1]) / long * rows.apart() / 2
		offY := (to[0] - from[0]) / long * rows.apart() / 2
		for _, side := range [2]float64{-1, 1} {
			row.path = [][2]float64{{from[0] + side*offX, from[1] + side*offY},
				{to[0] + side*offX, to[1] + side*offY}}
			all = append(all, row)
		}
	}
	return all
}

// outline is the cushion's own, brought in by a distance, once round.
func (made cushion) outline(in float64) [][2]float64 {
	path := make([][2]float64, outlineSteps+1)
	for i := range path {
		sine, cosine := math.Sincos(fullTurn * float64(i%outlineSteps) / outlineSteps)
		out := 1 / made.level(cosine, sine)
		path[i] = [2]float64{cosine * out * (made.wide/2 - in),
			sine * out * (made.tall/2 - in)}
	}
	return path
}

// pathLong is how long a path is.
func pathLong(path [][2]float64) float64 {
	long := 0.
	for i := 1; i < len(path); i++ {
		long += math.Hypot(path[i][0]-path[i-1][0], path[i][1]-path[i-1][1])
	}
	return long
}

// offPiece is how far a place is from a straight piece.
func offPiece(p, from, to [2]float64) float64 {
	wayX, wayY := to[0]-from[0], to[1]-from[1]
	x, y := p[0]-from[0], p[1]-from[1]
	share := clamp((x*wayX+y*wayY)/(wayX*wayX+wayY*wayY), 0, 1)
	return math.Hypot(x-share*wayX, y-share*wayY)
}

// sewn is the cushion with its lines laid out and ready to be asked for.
func (made cushion) sewn() cushion {
	lines := made.lines()
	if len(lines) == 0 {
		return made
	}
	made.sewing = &sewing{lines: lines, near: map[[2]int][]int32{},
		square: max(squareLow, max(made.wide, made.tall)/squareMany)}
	for _, line := range lines {
		for i := 1; i < len(line.path); i++ {
			made.sewing.add(sewnPiece{from: line.path[i-1], to: line.path[i],
				deep: line.deep, broad: line.broad})
		}
	}
	return made
}

// add keeps a piece in every square its dip can reach.
func (sewn *sewing) add(piece sewnPiece) {
	number := int32(len(sewn.pieces))
	sewn.pieces = append(sewn.pieces, piece)
	reach := dipReach * max(piece.broad, creaseWide)
	square := func(at float64) int { return int(math.Floor(at / sewn.square)) }
	lowX := square(min(piece.from[0], piece.to[0]) - reach)
	lowY := square(min(piece.from[1], piece.to[1]) - reach)
	highX := square(max(piece.from[0], piece.to[0]) + reach)
	highY := square(max(piece.from[1], piece.to[1]) + reach)
	for i := lowX; i <= highX; i++ {
		for j := lowY; j <= highY; j++ {
			at := [2]int{i, j}
			sewn.near[at] = append(sewn.near[at], number)
		}
	}
}

// dipped is how far the thread has drawn a cover in at a place, in metres.
func (made cushion) dipped(x, y float64) float64 {
	if made.sewing == nil {
		return 0
	}
	at := [2]int{int(math.Floor(x / made.sewing.square)),
		int(math.Floor(y / made.sewing.square))}
	deep := 0.
	for _, number := range made.sewing.near[at] {
		piece := &made.sewing.pieces[number]
		deep = max(deep, piece.pull(offPiece([2]float64{x, y}, piece.from, piece.to)))
	}
	return deep
}

// pull is how deep a piece's dip is at a distance: a sharp bottom in a broad
// soft hollow, all of it gone by its reach.
func (piece sewnPiece) pull(off float64) float64 {
	reach := dipReach * max(piece.broad, creaseWide)
	if off >= reach {
		return 0
	}
	gone := 1 - off*off/(reach*reach)
	sharp := off / creaseWide
	return piece.deep * gone * gone *
		(math.Exp(-off/piece.broad) + math.Exp(-sharp*sharp)) / 2
}

// stitches are the ends of each stitch along a line: a whole number of them,
// evenly spaced, with half a gap at either end, or one from end to end.
func (line sewnLine) stitches() [][2][2]float64 {
	if line.whole {
		return [][2][2]float64{{line.path[0], line.path[len(line.path)-1]}}
	}
	long := pathLong(line.path)
	count := max(1, int(math.Round(long/line.pitch)))
	each := long / float64(count)
	made := make([][2][2]float64, 0, count)
	piece, before := 1, 0. // the piece a place is on, and how far it starts
	place := func(along float64) [2]float64 {
		size := pathLong(line.path[piece-1 : piece+1])
		for along > before+size && piece < len(line.path)-1 {
			before += size
			piece++
			size = pathLong(line.path[piece-1 : piece+1])
		}
		share := (along - before) / size
		from, to := line.path[piece-1], line.path[piece]
		return [2]float64{lerp(from[0], to[0], share), lerp(from[1], to[1], share)}
	}
	for i := range count {
		middle, half := (float64(i)+.5)*each, stitchShare*each/2
		from := place(middle - half)
		made = append(made, [2][2]float64{from, place(middle + half)})
	}
	return made
}
