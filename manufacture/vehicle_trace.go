package manufacture

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// How a line drawn on a view is cut and laid.
const (
	viewTurn  = 2.0 * math.Pi / 180 // radians from one piece of a curve to the next
	viewCurve = 24                  // pieces between two points of a curved line
	viewNear  = 1e-9                // metres: this near to a line is on it
	viewMost  = 128                 // the most points an outline is given
	viewWide  = .0045               // metres: a shut line left unsaid
)

// vehicleView is an outline as somebody drew it on one flat view of a
// body, in metres. It lies on the skin that is seen in that view.
type vehicleView struct {
	// View is side, where a point is [along, up]; front or rear, [out,
	// up]; top or under, [out, along].
	View string `yaml:"view"`
	// One of these: Outline is the corners in order; Oval is [middle,
	// middle, half its size across, half its size up]; Line is a line of
	// its own width, Wide.
	Outline [][2]float64 `yaml:"outline"`
	Oval    *[4]float64  `yaml:"oval"`
	Line    [][2]float64 `yaml:"line"`
	Wide    float64      `yaml:"wide"`
	// Loop joins a line's end to its beginning.
	Loop bool `yaml:"loop"`
	// Curve runs a smooth curve through the points; Round rounds the
	// corners by so many metres. Both together make a pane: its sides
	// curved, and its corners, which turn over 40 degrees, rounded.
	Curve bool    `yaml:"curve"`
	Round float64 `yaml:"round"`
	// Beyond leaves alone the skin nearer the middle of the body than
	// this: a wheel arch does not cut the floor.
	Beyond float64 `yaml:"beyond"`
	// Reach is how much further from who looks than the nearest skin in
	// the outline the rest may be, a metre when it is not said: a line on
	// the tail does not come out on the bonnet too.
	Reach float64 `yaml:"reach"`
}

// vehicleTrace is a piece of a body's skin inside an outline.
type vehicleTrace struct {
	// Part is the body, written above.
	Part        string `yaml:"part"`
	vehicleView `yaml:",inline"`
	// Out is how far outside the skin it lies, and less than nought is
	// within; Deep is how thick it is, inward.
	Out  float64 `yaml:"out"`
	Deep float64 `yaml:"deep"`
	// Rod is the radius of a rod bent along the line on the skin, in place of a
	// strip of the skin. It stays whole where the skin turns edge on.
	Rod float64 `yaml:"rod"`
}

// vehicleOpening is a hole in a body, its edge turned in.
type vehicleOpening struct {
	vehicleView `yaml:",inline"`
	Mirror      bool    `yaml:"mirror"`
	Lip         float64 `yaml:"lip"`
}

// viewAxes are the ways across and up a view, and toward who looks.
type viewAxes struct{ across, up, toward maths.Vec }

// vehicleViews are the views a line may be drawn on.
var vehicleViews = map[string]viewAxes{
	"side":  {maths.V(0, 0, 1), maths.V(0, 1, 0), maths.V(1, 0, 0)},
	"front": {maths.V(1, 0, 0), maths.V(0, 1, 0), maths.V(0, 0, -1)},
	"rear":  {maths.V(1, 0, 0), maths.V(0, 1, 0), maths.V(0, 0, 1)},
	"top":   {maths.V(1, 0, 0), maths.V(0, 0, 1), maths.V(0, 1, 0)},
	"under": {maths.V(1, 0, 0), maths.V(0, 0, 1), maths.V(0, -1, 0)},
}

// check refuses an outline that says too much or too little.
func (one vehicleView) check() error {
	if _, known := vehicleViews[one.View]; !known {
		return fmt.Errorf("view %q: one of side, front, rear, top and under",
			one.View)
	}
	said := 0
	for _, is := range []bool{one.Outline != nil, one.Oval != nil,
		one.Line != nil} {
		if is {
			said++
		}
	}
	points := append(append([][2]float64{}, one.Outline...), one.Line...)
	for _, p := range points {
		if !vehicleValues(p[:], 10000) {
			return errors.New("an outline's points are in metres")
		}
	}
	switch {
	case said != 1:
		return errors.New("give one of outline, oval and line")
	case one.Oval != nil && !(vehicleValues(one.Oval[:2], 10000) &&
		vehicleDims(one.Oval[2:]...)):
		return errors.New("oval is [middle, middle, half across, half up]")
	case one.Outline != nil && len(one.Outline) < 3 ||
		one.Line != nil && len(one.Line) < 2 || len(points) > viewMost:
		return fmt.Errorf("an outline has 3 to %d points, and a line 2",
			viewMost)
	case !vehicleValues([]float64{one.Wide, one.Round, one.Beyond,
		one.Reach}, 10000) || one.Wide < 0 || one.Round < 0 ||
		one.Beyond < 0 || one.Reach < 0:
		return errors.New("wide, round, beyond and reach are not under nought")
	case one.Line == nil && (one.Wide > 0 || one.Loop):
		return errors.New("wide and loop are for a line")
	}
	return nil
}

// loops are the closed lines the outline stands for: one, or for a line
// that joins itself, its two sides.
func (one vehicleView) loops() [][][2]float64 {
	if one.Oval != nil {
		var ring [][2]float64
		count := int(math.Ceil(fullTurn / viewTurn))
		for i := range count {
			sine, cosine := math.Sincos(fullTurn * float64(i) / float64(count))
			ring = append(ring, [2]float64{one.Oval[0] + one.Oval[2]*cosine,
				one.Oval[1] + one.Oval[3]*sine})
		}
		return [][][2]float64{ring}
	}
	points, closed := one.finely()
	if one.Line == nil {
		return [][][2]float64{points}
	}
	wide := one.Wide
	if wide == 0 {
		wide = viewWide
	}
	left, right := besideLine(points, wide/2, closed),
		besideLine(points, -wide/2, closed)
	if closed {
		return [][][2]float64{left, right}
	}
	for i := len(right) - 1; i >= 0; i-- {
		left = append(left, right[i])
	}
	return [][][2]float64{left}
}

// finely is the outline's or the line's points with its curves drawn, and
// whether it joins itself.
func (one vehicleView) finely() ([][2]float64, bool) {
	points, closed := one.Outline, true
	if one.Line != nil {
		points, closed = one.Line, one.Loop
	}
	switch {
	case one.Curve && one.Round > 0:
		points = panedLine(points, one.Round, closed)
	case one.Curve:
		points = curvedLine(points, closed)
	case one.Round > 0:
		points = roundedLine(points, one.Round, closed)
	}
	return points, closed
}

// lineAt is a point of a line, past its ends too: round again if it is
// closed, and otherwise straight on.
func lineAt(points [][2]float64, i int, closed bool) [2]float64 {
	n := len(points)
	switch {
	case closed:
		return points[(i%n+n)%n]
	case i < 0:
		return [2]float64{2*points[0][0] - points[1][0],
			2*points[0][1] - points[1][1]}
	case i >= n:
		return [2]float64{2*points[n-1][0] - points[n-2][0],
			2*points[n-1][1] - points[n-2][1]}
	}
	return points[i]
}

// viewCorner is the turn, in radians, past which a point of a curved line
// that is also rounded is a corner and not a bend.
const viewCorner = 40 * math.Pi / 180 // picked: a pane's side turns less

// turnAt is how sharply a line turns at a point.
func turnAt(points [][2]float64, i int, closed bool) float64 {
	a, p, b := lineAt(points, i-1, closed), lineAt(points, i, closed),
		lineAt(points, i+1, closed)
	in := maths.V(p[0]-a[0], p[1]-a[1], 0).Unit()
	out := maths.V(b[0]-p[0], b[1]-p[1], 0).Unit()
	return math.Acos(min(1, max(-1, in.Dot(out))))
}

// panedLine is a line whose sides are curved and whose corners are turned
// on a radius, as a window is: what is sharp enough is a corner, and the
// line curves from one to the next.
func panedLine(points [][2]float64, radius float64, closed bool) [][2]float64 {
	corner := func(i int) bool {
		return turnAt(points, i, closed) > viewCorner
	}
	spans := len(points)
	if !closed {
		spans--
	}
	var line [][2]float64
	for i := range spans {
		from, to := lineAt(points, i, closed), lineAt(points, i+1, closed)
		before, after := lineAt(points, i-1, closed), lineAt(points, i+2, closed)
		mirror := func(p, other [2]float64) [2]float64 {
			return [2]float64{2*p[0] - other[0], 2*p[1] - other[1]}
		}
		first, last := 0.0, 1.0
		long := math.Hypot(to[0]-from[0], to[1]-from[1])
		// how far a corner's turn reaches along this side, as a share of it
		reach := func(at int) float64 {
			const most = .45 // so that two corners never meet
			return min(most, radius*math.Tan(turnAt(points, at, closed)/2)/long)
		}
		if corner(i) {
			before, first = mirror(from, to), reach(i)
		}
		if corner(i + 1) {
			after, last = mirror(to, from), 1-reach(i+1)
		}
		on := func(share float64) [2]float64 {
			return [2]float64{
				geometry.CatmullRom(before[0], from[0], to[0], after[0], share),
				geometry.CatmullRom(before[1], from[1], to[1], after[1], share)}
		}
		if corner(i) {
			// from the side before to this one, pulled toward the corner
			end := on(first)
			start := end
			if len(line) > 0 {
				start = line[len(line)-1]
			}
			line = append(line, turnedCorner(start, from, end)...)
		}
		for step := range viewCurve {
			line = append(line, on(first+(last-first)*float64(step)/viewCurve))
		}
		if last < 1 || !closed && i == spans-1 {
			line = append(line, on(last))
		}
	}
	if closed && corner(0) {
		line = append(line, turnedCorner(line[len(line)-1], points[0], line[0])...)
	}
	return line
}

// turnedCorner is the bend from start to end about a corner, without
// either: a piece of a parabola, which leaves each side along it, cut so
// that it turns as much at every step.
func turnedCorner(start, corner, end [2]float64) [][2]float64 {
	in := maths.V(corner[0]-start[0], corner[1]-start[1], 0)
	out := maths.V(end[0]-corner[0], end[1]-corner[1], 0)
	whole := math.Acos(min(1, max(-1, in.Unit().Dot(out.Unit()))))
	pieces := int(math.Ceil(whole / viewTurn))
	var line [][2]float64
	for step := 1; step < pieces && start != end; step++ {
		turn := whole * float64(step) / float64(pieces)
		a, b := in.Len()*math.Sin(turn), out.Len()*math.Sin(whole-turn)
		share := a / (a + b)
		rest := 1 - share
		var p [2]float64
		for axis := range p {
			p[axis] = rest*rest*start[axis] + 2*rest*share*corner[axis] +
				share*share*end[axis]
		}
		line = append(line, p)
	}
	return line
}

// curvedLine is a smooth curve through points.
func curvedLine(points [][2]float64, closed bool) [][2]float64 {
	spans := len(points)
	if !closed {
		spans--
	}
	var line [][2]float64
	for i := range spans {
		for step := range viewCurve {
			var p [2]float64
			for axis := range p {
				p[axis] = geometry.CatmullRom(
					lineAt(points, i-1, closed)[axis],
					lineAt(points, i, closed)[axis],
					lineAt(points, i+1, closed)[axis],
					lineAt(points, i+2, closed)[axis],
					float64(step)/viewCurve)
			}
			line = append(line, p)
		}
	}
	if !closed {
		line = append(line, points[len(points)-1])
	}
	return line
}

// roundedLine is a line with its corners turned on a radius, or on as much
// of it as the sides beside a corner have room for.
func roundedLine(points [][2]float64, radius float64, closed bool) [][2]float64 {
	var line [][2]float64
	for i, p := range points {
		if !closed && (i == 0 || i == len(points)-1) {
			line = append(line, p)
			continue
		}
		before, after := lineAt(points, i-1, closed), lineAt(points, i+1, closed)
		in := maths.V(before[0]-p[0], before[1]-p[1], 0)
		out := maths.V(after[0]-p[0], after[1]-p[1], 0)
		turn := math.Pi - math.Acos(min(1, max(-1, in.Unit().Dot(out.Unit()))))
		if turn < viewTurn {
			line = append(line, p)
			continue
		}
		back := min(radius*math.Tan(turn/2), in.Len()/2, out.Len()/2)
		round := back / math.Tan(turn/2)
		toward := in.Unit().Add(out.Unit()).Unit()
		centre := maths.V(p[0], p[1], 0).
			Add(toward.Scale(round / math.Cos(turn/2)))
		first := maths.V(p[0], p[1], 0).Add(in.Unit().Scale(back)).Sub(centre)
		// the way the corner is turned: against the clock or with it
		way := math.Copysign(1, in.Neg().Cross(out).Z)
		pieces := int(math.Ceil(turn / viewTurn))
		for step := range pieces + 1 {
			sine, cosine := math.Sincos(way * turn * float64(step) /
				float64(pieces))
			line = append(line, [2]float64{
				centre.X + first.X*cosine - first.Y*sine,
				centre.Y + first.X*sine + first.Y*cosine})
		}
	}
	return line
}

// besideLine is a line moved to its left by so much, square at its ends.
func besideLine(points [][2]float64, by float64, closed bool) [][2]float64 {
	const sharpest = .35 // picked: the cosine at which a mitre stops growing
	moved := make([][2]float64, len(points))
	for i, p := range points {
		a, b := lineAt(points, i-1, closed), lineAt(points, i+1, closed)
		in := maths.V(p[0]-a[0], p[1]-a[1], 0).Unit()
		out := maths.V(b[0]-p[0], b[1]-p[1], 0).Unit()
		left := maths.ZAxis.Cross(in.Add(out)).Unit()
		far := by / max(sharpest, left.Dot(maths.ZAxis.Cross(in)))
		moved[i] = [2]float64{p[0] + left.X*far, p[1] + left.Y*far}
	}
	return moved
}

// viewCut is an outline ready to cut a skin: its sides as pairs of points.
type viewCut struct {
	viewAxes
	sides    [][2][2]float64
	low, top [2]float64
	beyond   float64
	reach    float64
	nearest  float64 // the least a corner's depth may be, by reach
}

// cutter is the outline as a cut.
func (one vehicleView) cutter() viewCut {
	made := viewCut{viewAxes: vehicleViews[one.View], beyond: one.Beyond,
		reach: one.Reach, nearest: math.Inf(-1),
		low: [2]float64{math.Inf(1), math.Inf(1)},
		top: [2]float64{math.Inf(-1), math.Inf(-1)}}
	for _, loop := range one.loops() {
		for i, p := range loop {
			made.sides = append(made.sides,
				[2][2]float64{p, loop[(i+1)%len(loop)]})
			for axis := range p {
				made.low[axis] = min(made.low[axis], p[axis])
				made.top[axis] = max(made.top[axis], p[axis])
			}
		}
	}
	return made
}

// flat is where a place is in the view.
func (cut viewCut) flat(p maths.Vec) [2]float64 {
	return [2]float64{p.Dot(cut.across), p.Dot(cut.up)}
}

// viewReach is a reach left unsaid: more than a screen or a side of a car is
// deep, and less than from its nose to its tail.
const viewReach = 1.0 // picked, in metres

// deep is how near who looks a piece of skin comes.
func (cut viewCut) deep(one face) float64 {
	return max(one[0].Dot(cut.toward), one[1].Dot(cut.toward),
		one[2].Dot(cut.toward))
}

// over is the cut kept to the skin nearest who looks, and what is within
// reach behind it.
func (cut viewCut) over(skin surface) viewCut {
	nearest := math.Inf(-1)
	for _, one := range skin {
		if cut.seen(one) {
			nearest = max(nearest, cut.deep(one))
		}
	}
	reach := cut.reach
	if reach == 0 {
		reach = viewReach
	}
	cut.nearest = nearest - reach
	return cut
}

// viewEdge is the least a piece of skin may face who looks, as a cosine. The
// lip of an opening is edge on, to the last place of a number, and is not skin
// to be cut again from the other side.
const viewEdge = 1e-6

// seen is whether a piece of skin faces who looks, and is where the
// outline could reach it.
func (cut viewCut) seen(one face) bool {
	low, high := cut.flat(one[0]), cut.flat(one[0])
	past := math.Inf(1)
	for _, p := range one {
		at := cut.flat(p)
		for axis := range at {
			low[axis] = min(low[axis], at[axis])
			high[axis] = max(high[axis], at[axis])
		}
		out := math.Abs(p.X)
		if cut.toward.X > 0 {
			out = p.X // from the side, only the side toward who looks
		}
		past = min(past, out)
	}
	across := one[1].Sub(one[0]).Cross(one[2].Sub(one[0]))
	return across.Dot(cut.toward) > viewEdge*across.Len() &&
		high[0] > cut.low[0] && low[0] < cut.top[0] &&
		high[1] > cut.low[1] && low[1] < cut.top[1] && past >= cut.beyond &&
		cut.deep(one) >= cut.nearest
}

// off is how far to the left of a side a place is, and nought on it.
func (cut viewCut) off(side [2][2]float64, p maths.Vec) float64 {
	at := cut.flat(p)
	x, y := side[1][0]-side[0][0], side[1][1]-side[0][1]
	far := (x*(at[1]-side[0][1]) - y*(at[0]-side[0][0])) / math.Hypot(x, y)
	if math.Abs(far) < viewNear {
		return 0
	}
	return far
}

// enters is whether a side goes through the inside of a flat piece.
func (cut viewCut) enters(side [2][2]float64, piece []cutCorner) bool {
	from, to := 0.0, 1.0
	area := 0.0
	first := cut.flat(piece[0].at)
	for i := 2; i < len(piece); i++ {
		a, b := cut.flat(piece[i-1].at), cut.flat(piece[i].at)
		area += (a[0]-first[0])*(b[1]-first[1]) - (a[1]-first[1])*(b[0]-first[0])
	}
	way := math.Copysign(1, area)
	for i := range piece {
		a, b := cut.flat(piece[i].at), cut.flat(piece[(i+1)%len(piece)].at)
		x, y := b[0]-a[0], b[1]-a[1]
		long := math.Hypot(x, y)
		if long < viewNear {
			continue
		}
		in := func(p [2]float64) float64 {
			return way * (x*(p[1]-a[1]) - y*(p[0]-a[0])) / long
		}
		start, end := in(side[0]), in(side[1])
		switch {
		case start <= viewNear && end <= viewNear:
			return false
		case start < 0:
			from = max(from, start/(start-end))
		case end < 0:
			to = min(to, start/(start-end))
		}
	}
	long := math.Hypot(side[1][0]-side[0][0], side[1][1]-side[0][1])
	return (to-from)*long > viewNear
}

// inside is whether a place is within the outline, by how many of its
// sides lie to one hand of it.
func (cut viewCut) inside(at [2]float64) bool {
	odd := false
	for _, side := range cut.sides {
		a, b := side[0], side[1]
		if (a[1] > at[1]) != (b[1] > at[1]) &&
			at[0] < a[0]+(at[1]-a[1])/(b[1]-a[1])*(b[0]-a[0]) {
			odd = !odd
		}
	}
	return odd
}

// split parts a flat piece of skin along the outline, and gives each part
// to keep with whether it is within.
func (cut viewCut) split(piece []cutCorner, from int,
	keep func(piece []cutCorner, within bool)) {
	for i := from; i < len(cut.sides); i++ {
		if !cut.enters(cut.sides[i], piece) {
			continue
		}
		left, right := parted(piece, func(p maths.Vec) float64 {
			return cut.off(cut.sides[i], p)
		})
		// it runs along the piece's edge, or the piece is a hair on the line
		if len(left) < 3 || len(right) < 3 || len(left)+len(right) == 2*len(piece) &&
			!slices.ContainsFunc(piece, func(one cutCorner) bool {
				return cut.off(cut.sides[i], one.at) != 0
			}) {
			continue
		}
		cut.split(left, i+1, keep)
		cut.split(right, i+1, keep)
		return
	}
	var middle [2]float64
	for _, one := range piece {
		at := cut.flat(one.at)
		middle[0] += at[0] / float64(len(piece))
		middle[1] += at[1] / float64(len(piece))
	}
	keep(cut.studded(piece), cut.inside(middle))
}

// rim is whether a piece's edge, from its place k to the next, is on the
// outline. It must lie along one of
// the outline's sides and have the outside of it just past it: where two
// sides are nearly in line, the far edge of the sliver between them lies
// along a side too, with more of the inside past it.
func (cut viewCut) rim(piece []cutCorner, k int) bool {
	const near = 1e-7 // metres: looser than the cut, for what it rounds
	// metres: just over the edge. Where a curve bends inward the line of one
	// side runs on past its end and leaves a sliver, thinner than a millionth.
	// To look past that is to take the sliver for the outside, and wall it twice.
	const past = 10 * viewNear
	p := cut.flat(piece[k].at)
	q := cut.flat(piece[(k+1)%len(piece)].at)
	x, y := q[0]-p[0], q[1]-p[1]
	wide := math.Hypot(x, y)
	if wide < viewNear {
		return false
	}
	middle := [2]float64{(p[0] + q[0]) / 2, (p[1] + q[1]) / 2}
	in := [2]float64{-y / wide, x / wide}
	most := 0.0 // how far in the piece goes, to the side it is on
	for _, one := range piece {
		at := cut.flat(one.at)
		far := (at[0]-p[0])*in[0] + (at[1]-p[1])*in[1]
		if math.Abs(far) > math.Abs(most) {
			most = far
		}
	}
	if most < 0 {
		in = [2]float64{-in[0], -in[1]}
	}
	if cut.inside([2]float64{middle[0] - past*in[0], middle[1] - past*in[1]}) {
		return false
	}
	for _, side := range cut.sides {
		x, y := side[1][0]-side[0][0], side[1][1]-side[0][1]
		long := math.Hypot(x, y)
		along := ((middle[0]-side[0][0])*x + (middle[1]-side[0][1])*y) / long
		off := func(at [2]float64) float64 {
			return math.Abs(x*(at[1]-side[0][1])-y*(at[0]-side[0][0])) / long
		}
		if along >= 0 && along <= long && off(p) <= near && off(q) <= near {
			return true
		}
	}
	return false
}

// corners is a face of a skin as a piece to be cut.
func (made bentSkin) piece(i int) []cutCorner {
	piece := make([]cutCorner, 3)
	for c := range piece {
		piece[c] = cutCorner{made.surface[i][c], made.corners[i][c].Unit()}
	}
	return piece
}

// wall adds a quad between two edges of a piece, wound against the piece it
// closes, so that a wall is never folded where the skin is nearly edge on.
func (made *shell) wall(a, b, c, d maths.Vec) {
	way := b.Sub(a).Cross(d.Sub(a)).Unit()
	made.quad([4]maths.Vec{a, b, c, d}, [4]maths.Vec{way, way, way, way})
}

// studded is a piece with every corner of the outline that lies on one of its
// edges made a place of it: a piece is split along a whole line, and only
// part of the edge that leaves may be the outline's.
func (cut viewCut) studded(piece []cutCorner) []cutCorner {
	const near = 1e-7 // metres: as rim has it
	made := make([]cutCorner, 0, len(piece))
	for k, here := range piece {
		next := piece[(k+1)%len(piece)]
		p, q := cut.flat(here.at), cut.flat(next.at)
		x, y := q[0]-p[0], q[1]-p[1]
		long := math.Hypot(x, y)
		var shares []float64
		for _, side := range cut.sides {
			dx, dy := side[0][0]-p[0], side[0][1]-p[1]
			along := (dx*x + dy*y) / long
			if along > near && along < long-near &&
				math.Abs(dx*y-dy*x)/long <= near {
				shares = append(shares, along/long)
			}
		}
		slices.Sort(shares)
		made = append(made, here)
		for _, share := range shares {
			made = append(made, cutCorner{panelMix(here.at, next.at, share),
				panelMix(here.normal, next.normal, share)})
		}
	}
	return made
}

// fan adds a flat piece, each place moved along its normal, facing out or,
// for the hidden side, in. It is cut from its first place, or, where that
// has two more in line with it, from its middle.
func (made *shell) fan(piece []cutCorner, by, way float64) {
	const least = 1e-14 // square metres: no face
	area := func(a, b, c cutCorner) float64 {
		return b.at.Sub(a.at).Cross(c.at.Sub(a.at)).Len()
	}
	from, first := piece[0], 2
	for i := 2; i < len(piece); i++ {
		if len(piece) > 3 && area(from, piece[i-1], piece[i]) <= least {
			var middle cutCorner
			for _, one := range piece {
				share := 1 / float64(len(piece))
				middle.at = middle.at.Add(one.at.Scale(share))
				middle.normal = middle.normal.Add(one.normal.Scale(share))
			}
			from, first = middle, 0
			break
		}
	}
	for i := first; i < len(piece); i++ {
		a, b, c := from, piece[(i+len(piece)-1)%len(piece)], piece[i]
		if area(a, b, c) <= least {
			continue
		}
		if way < 0 {
			b, c = c, b
		}
		var one face
		var normals [3]maths.Vec
		for k, corner := range []cutCorner{a, b, c} {
			one[k] = corner.at.Add(corner.normal.Scale(by))
			normals[k] = corner.normal.Scale(way)
		}
		made.skin = append(made.skin, one)
		made.normals = append(made.normals, normals)
	}
}

// How an outline is moved when it comes too near a corner of the skin.
const (
	viewShift = 1.3e-5 // metres: far under anything seen
	viewTries = 8
)

// folds is whether some edge is run twice the same way, so that the skin is
// not a mesh: an outline that passes a skin's corner by a millionth of a
// metre can leave a piece too small to be told from none.
func folds(made surface) bool {
	run := make(map[[2]maths.Vec]bool, 3*len(made))
	for _, one := range made {
		for c := range one {
			edge := [2]maths.Vec{one[c], one[(c+1)%3]}
			if run[edge] {
				return true
			}
			run[edge] = true
		}
	}
	return false
}

// moved is the outline shifted, across and up alike.
func (cut viewCut) moved(by float64) viewCut {
	sides := make([][2][2]float64, len(cut.sides))
	for i, side := range cut.sides {
		for end, p := range side {
			sides[i][end] = [2]float64{p[0] + by, p[1] + by}
		}
	}
	cut.sides = sides
	for axis := range cut.low {
		cut.low[axis] += by
		cut.top[axis] += by
	}
	return cut
}

// unfolded cuts with the outline where it is, or, where that folds, a hair
// to one side. An outline that crosses itself folds wherever it is put, and
// is left for the mesh to refuse.
func (cut viewCut) unfolded(with func(viewCut) shell) shell {
	made := with(cut)
	for try := 1; try < viewTries && folds(made.skin); try++ {
		made = with(cut.moved(viewShift * float64(try)))
	}
	return made
}

// opened is a skin with an outline cut out of it and the edge turned in.
func (made bentSkin) opened(cut viewCut, lip float64) bentSkin {
	out := cut.over(made.surface).unfolded(func(cut viewCut) shell { return made.holed(cut, lip) })
	return bentSkin{surface: out.skin, corners: out.normals}
}

// holed is that skin, the outline where it is.
func (made bentSkin) holed(cut viewCut, lip float64) shell {
	var out shell
	for i, one := range made.surface {
		if !cut.seen(one) {
			out.skin = append(out.skin, one)
			out.normals = append(out.normals, made.corners[i])
			continue
		}
		cut.split(made.piece(i), 0, func(piece []cutCorner, within bool) {
			if !within {
				out.fan(piece, 0, 1)
				return
			}
			for k, here := range piece {
				next := piece[(k+1)%len(piece)]
				if lip == 0 || !cut.rim(piece, k) {
					continue
				}
				back := cut.toward.Scale(-lip)
				out.wall(here.at, next.at, next.at.Add(back),
					here.at.Add(back))
			}
		})
	}
	return out
}

// traced is the skin inside an outline, as a piece of its own.
func (made bentSkin) traced(one vehicleTrace) shell {
	return one.cutter().over(made.surface).unfolded(func(cut viewCut) shell {
		return made.lifted(cut, one)
	})
}

// lifted is that piece, the outline where it is.
func (made bentSkin) lifted(cut viewCut, one vehicleTrace) shell {
	var out shell
	for i, skin := range made.surface {
		if !cut.seen(skin) {
			continue
		}
		cut.split(made.piece(i), 0, func(piece []cutCorner, within bool) {
			if !within {
				return
			}
			out.fan(piece, one.Out, 1)
			out.fan(piece, one.Out-one.Deep, -1)
			for k, here := range piece {
				next := piece[(k+1)%len(piece)]
				if !cut.rim(piece, k) {
					continue
				}
				at := func(corner cutCorner, by float64) maths.Vec {
					return corner.at.Add(corner.normal.Scale(by))
				}
				out.wall(at(next, one.Out), at(here, one.Out),
					at(here, one.Out-one.Deep), at(next, one.Out-one.Deep))
			}
		})
	}
	return out
}

// opening is a body's skin with all its openings cut.
func (spec vehiclePartSpec) opening(made bentSkin) bentSkin {
	for _, one := range spec.Openings {
		cut := one.cutter()
		made = made.opened(cut, one.Lip)
		if !one.Mirror {
			continue
		}
		made = made.mirrored().opened(cut, one.Lip).mirrored()
	}
	return made
}

// mirrored is a skin seen in a mirror, port for starboard.
func (made bentSkin) mirrored() bentSkin {
	flip := func(p maths.Vec) maths.Vec { return maths.V(-p.X, p.Y, p.Z) }
	out := bentSkin{surface: make(surface, len(made.surface)),
		corners: make([][3]maths.Vec, len(made.corners))}
	for i, one := range made.surface {
		n := made.corners[i]
		out.surface[i] = face{flip(one[0]), flip(one[2]), flip(one[1])}
		out.corners[i] = [3]maths.Vec{flip(n[0]), flip(n[2]), flip(n[1])}
	}
	return out
}

// checkOpenings refuses openings that cannot be cut.
func (spec vehiclePartSpec) checkOpenings() error {
	if len(spec.Openings) == 0 {
		return nil
	}
	if spec.Shape != "body" || spec.Faceted || spec.Panels != nil {
		return errors.New("openings are cut in a curved body without panels")
	}
	for i, one := range spec.Openings {
		if err := one.check(); err != nil {
			return fmt.Errorf("opening %d: %w", i+1, err)
		}
		if !vehicleValues([]float64{one.Lip}, 10000) || one.Lip < 0 {
			return fmt.Errorf("opening %d: lip is not under nought", i+1)
		}
	}
	return nil
}

// addTrace lays a traced piece on its body.
func (row *vehicleProfile) addTrace(spec vehiclePartSpec) error {
	finish, known := vehicleMaterials[spec.Finish]
	one := spec.Trace
	switch {
	case !known:
		return fmt.Errorf("unknown finish %q", spec.Finish)
	case one == nil:
		return errors.New("a trace is a piece of a body's skin: say which, " +
			"and its outline, with trace")
	case spec.On != nil || spec.Mount != "" ||
		spec.vehicleSocket != (vehicleSocket{}) || spec.Repeat > 1:
		return errors.New("trace says where the part is: leave out on, at, " +
			"turn-deg, mount and repeat")
	case one.Rod != 0 && (one.Line == nil || !vehicleDims(one.Rod)):
		return errors.New("a rod wants a line, and a radius over nought")
	case one.Rod == 0 && !vehicleDims(one.Deep) ||
		!vehicleValues([]float64{one.Out}, 10000):
		return errors.New("deep is over nought: how thick the piece is")
	}
	if err := one.check(); err != nil {
		return err
	}
	skin, frame, err := row.host(one.Part)
	if err != nil {
		return err
	}
	whole, kept := row.skins[one.Part]
	if !kept {
		whole = skin.closed()
		row.skins[one.Part] = whole
	}
	made := whole.traced(*one)
	if one.Rod > 0 {
		made = whole.rodded(*one)
	}
	if len(made.skin) == 0 {
		return fmt.Errorf("no skin of %s is seen inside the outline from "+
			"the %s", one.Part, one.View)
	}
	hands := []float64{1}
	if spec.Mirror {
		hands = append(hands, -1)
	}
	for _, hand := range hands {
		item := vehiclePart{spec: spec, finish: finish, hand: hand,
			straight: row.asAuthored}
		item.placePatch(made, frame, hand)
		row.bounds = enclosing(row.bounds,
			row.ride(&item, one.Part, item.patchBounds))
		row.parts = append(row.parts, item)
	}
	return nil
}

// cutRooms is where a body's openings let the eye in: as far through it
// as the skin they are cut in.
func (item vehiclePart) cutRooms() []maths.Box {
	var rooms []maths.Box
	for _, one := range item.spec.Openings {
		cut := one.cutter()
		most := cut.toward.X * cut.toward.X // a side opening stops at the middle
		reach := 10.0                       // metres: past any body with rails
		corner := func(across, up, deep float64) maths.Vec {
			return cut.across.Scale(across).Add(cut.up.Scale(up)).
				Add(cut.toward.Scale(deep))
		}
		low := -reach * (1 - most)
		box := maths.NewBox(corner(cut.low[0], cut.low[1], low),
			corner(cut.low[0], cut.low[1], low))
		for _, p := range []maths.Vec{corner(cut.top[0], cut.top[1], low),
			corner(cut.low[0], cut.low[1], reach),
			corner(cut.top[0], cut.top[1], reach)} {
			box = enclosing(box, maths.NewBox(p, p))
		}
		rooms = append(rooms, transformed(box, item.frame))
		if one.Mirror {
			box.Min.X, box.Max.X = -box.Max.X, -box.Min.X
			rooms = append(rooms, transformed(box, item.frame))
		}
	}
	return rooms
}
