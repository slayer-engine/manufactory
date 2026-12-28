package assess

import (
	"context"
	"fmt"
	"math"
	"slices"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// RoundPart is the Value of a subject's part for the roundness check: its
// triangles where they stand, and how each is shaded.
type RoundPart struct {
	Faces [][3]maths.Vec
	// Normals is the normal at each corner of each face, or nil where the
	// part is shaded flat.
	Normals [][3]maths.Vec
	Faceted bool // the flats are wanted
	// Square is whether its recipe gives it flat sides and tight corners,
	// so that a sharp turn from one side to the next is the corner itself.
	Square bool
	Shape  string
	Axis   maths.Vec // the way its sections follow one another
	// Creases are the planes its recipe asks to keep an edge in.
	Creases []CreasePlane
}

// CreasePlane is the plane of a section whose corner is meant: a point in
// it, and the way it faces.
type CreasePlane struct{ At, Facing maths.Vec }

// holds is whether an edge lies in the plane, to within a distance.
func (plane CreasePlane) holds(from, to maths.Vec, near float64) bool {
	return math.Abs(from.Sub(plane.At).Dot(plane.Facing)) < near &&
		math.Abs(to.Sub(plane.At).Dot(plane.Facing)) < near
}

// meant is whether an edge is one the recipe asked for.
func (part RoundPart) meant(from, to maths.Vec, near float64) bool {
	return slices.ContainsFunc(part.Creases, func(plane CreasePlane) bool {
		return plane.holds(from, to, near)
	})
}

// The limits of the check: turns in degrees, and a share of the part.
const (
	seenTurn    = 3.8 // flats shaded flat show past about this
	wantedTurn  = 3.75
	missShare   = 1.0 / 500 // of the part's size, an outline may miss by
	askTurn     = 29.9      // from here a shape may be meant
	meantTurn   = 44.9      // from here it is: eight sides or fewer
	leastTurn   = 1.5       // under this two faces are not looked at
	flatTurn    = 1.0       // under this two faces are one flat
	alikeTurn   = 2.0       // turns of one curve are within this of each other
	sameAxis    = .7        // and turn about much the same line
	sameShade   = 1.0       // corner normals this many degrees apart are one
	sharpCorner = 30.0      // a face turned this far is a cap or past a crease
	wideFlat    = 6         // a flat with more neighbours is an end, not a side
	mostSides   = 256       // a body's count may not pass this
	weld        = 1e-6      // metres within which two corners are one
	bandWide    = .006      // metres: a lip or a pane's edge is no thicker
	bandTurn    = 10.0      // and may turn this far from the next unseen
)

// RoundnessCriterion asks of every part whether what ought to be round
// is cut so coarsely that its flats can be seen.
func RoundnessCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.roundness",
		func(_ context.Context, subject sassess.Subject) ([]sassess.Finding, error) {
			return roundness(subject), nil
		})
}

// roundOf reads a part's value, from whichever suite made it. A Warp solid is
// none of them: it is a distance and has no flats, and is as round as it says
// until a renderer cuts it.
func roundOf(value any) (RoundPart, bool) {
	switch part := value.(type) {
	case RoundPart:
		return part, true
	case SeawornPart:
		if part.Rough {
			return RoundPart{}, false
		}
		made := RoundPart{Faceted: part.Faceted, Shape: part.Shape,
			Axis: part.Axis, Normals: part.Normals}
		for _, skin := range part.Skins {
			for _, f := range skin.Faces {
				made.Faces = append(made.Faces, [3]maths.Vec{
					skin.Points[f[0]], skin.Points[f[1]], skin.Points[f[2]]})
			}
		}
		return made, true
	}
	return RoundPart{}, false
}

// roundness is the worst flat that can be seen on each part.
func roundness(subject sassess.Subject) []sassess.Finding {
	var found []sassess.Finding
	for _, ref := range subject.Parts() {
		part, ok := roundOf(ref.Value)
		if !ok || part.Faceted || len(part.Faces) == 0 {
			continue
		}
		size := ref.Bounds.Max.Sub(ref.Bounds.Min).Len()
		worst, seen := worstFold(part, size*missShare)
		if seen {
			found = append(found, worst.finding(ref, part, size*missShare))
		}
	}
	return found
}

// fold is an edge where two faces turn.
type fold struct {
	faces  [2]int
	ends   [2]int // the welded corners it runs between
	turn   float64
	smooth bool
	miss   float64 // how far the outline stands off the curve
}

// skinGraph is a skin's faces joined across their shared edges.
type skinGraph struct {
	part    RoundPart
	points  []maths.Vec
	corners [][3]int
	normals []maths.Vec // of each face
	around  [][]int     // the faces at each corner
	folds   []fold
	beside  [][]int // the folds of each face
	flat    []int   // the flat each face is part of
	wide    map[int]map[int]bool
}

// root follows a face to the face that stands for its flat.
func (graph *skinGraph) root(face int) int {
	for graph.flat[face] != face {
		graph.flat[face] = graph.flat[graph.flat[face]]
		face = graph.flat[face]
	}
	return face
}

// welded numbers the corners, one number to a place.
func (graph *skinGraph) welded() {
	seen := map[[3]int64]int{}
	for _, face := range graph.part.Faces {
		var corners [3]int
		for k, p := range face {
			key := [3]int64{int64(math.Round(p.X / weld)),
				int64(math.Round(p.Y / weld)), int64(math.Round(p.Z / weld))}
			index, known := seen[key]
			if !known {
				index = len(graph.points)
				seen[key] = index
				graph.points = append(graph.points, p)
				graph.around = append(graph.around, nil)
			}
			corners[k] = index
			graph.around[index] = append(graph.around[index], len(graph.corners))
		}
		graph.corners = append(graph.corners, corners)
		across := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
		graph.normals = append(graph.normals, across.Unit())
	}
}

// joined finds every edge two faces share, one running it each way.
func (graph *skinGraph) joined() {
	type run struct{ face, edge int }
	open := map[[2]int]run{}
	graph.beside = make([][]int, len(graph.corners))
	graph.flat = make([]int, len(graph.corners))
	for i := range graph.flat {
		graph.flat[i] = i
	}
	for i, c := range graph.corners {
		if c[0] == c[1] || c[1] == c[2] || c[2] == c[0] {
			continue
		}
		for k := range c {
			from, to := c[k], c[(k+1)%3]
			if other, found := open[[2]int{to, from}]; found {
				delete(open, [2]int{to, from})
				graph.share(other.face, i, [2]int{from, to})
				continue
			}
			open[[2]int{from, to}] = run{i, k}
		}
	}
}

// share records the turn between two faces that share an edge.
func (graph *skinGraph) share(a, b int, ends [2]int) {
	turn := degreesBetween(graph.normals[a], graph.normals[b])
	if turn < flatTurn {
		graph.flat[graph.root(a)] = graph.root(b)
	}
	// an edge inside a flat is kept too: partner looks across it
	one := fold{faces: [2]int{a, b}, ends: ends, turn: turn,
		smooth: graph.smoothAt(a, b, ends, turn)}
	graph.beside[a] = append(graph.beside[a], len(graph.folds))
	graph.beside[b] = append(graph.beside[b], len(graph.folds))
	graph.folds = append(graph.folds, one)
}

// degreesBetween is the angle between two unit normals.
func degreesBetween(a, b maths.Vec) float64 {
	return math.Atan2(a.Cross(b).Len(), a.Dot(b)) * 180 / math.Pi
}

// smoothAt is whether two faces are shaded as one across their edge: the
// corner normals there lie on lines much closer than the faces turn. A
// corner a cap or a crease also meets is not asked, since averaging takes
// that face in for one side and not the other.
func (graph *skinGraph) smoothAt(a, b int, ends [2]int, turn float64) bool {
	if graph.part.Normals == nil {
		return false
	}
	within := math.Cos(max(sameShade, turn/2) * math.Pi / 180)
	asked := 0
	for _, end := range ends {
		if graph.cornered(end, a, b) {
			continue
		}
		asked++
		first, second := graph.normalAt(a, end), graph.normalAt(b, end)
		if math.Abs(first.Dot(second)) < within {
			return false
		}
	}
	if asked > 0 {
		return true
	}
	// flat shading gives both faces their own normals
	return !(graph.flatAlong(a, ends, turn) && graph.flatAlong(b, ends, turn))
}

// normalAt is the normal a face carries at a welded corner of its own.
func (graph *skinGraph) normalAt(face, end int) maths.Vec {
	k := slices.Index(graph.corners[face][:], end)
	return graph.part.Normals[face][k].Unit()
}

// cornered is whether a face turned sharply from both sides of an edge
// meets one of its corners.
func (graph *skinGraph) cornered(end, a, b int) bool {
	for _, face := range graph.around[end] {
		turned := min(degreesBetween(graph.normals[face], graph.normals[a]),
			degreesBetween(graph.normals[face], graph.normals[b]))
		if turned >= sharpCorner {
			return true
		}
	}
	return false
}

// flatAlong is whether a face carries its own normal at both ends of an
// edge, as one shaded flat does.
func (graph *skinGraph) flatAlong(face int, ends [2]int, turn float64) bool {
	within := math.Cos(min(sameShade, turn/4) * math.Pi / 180)
	for _, end := range ends {
		if math.Abs(graph.normalAt(face, end).Dot(graph.normals[face])) < within {
			return false
		}
	}
	return true
}

// sides counts each flat's neighbouring flats across a fold worth a look.
func (graph *skinGraph) sides() {
	graph.wide = map[int]map[int]bool{}
	for _, one := range graph.folds {
		a, b := graph.root(one.faces[0]), graph.root(one.faces[1])
		if a == b || one.turn < leastTurn {
			continue
		}
		for _, pair := range [2][2]int{{a, b}, {b, a}} {
			if graph.wide[pair[0]] == nil {
				graph.wide[pair[0]] = map[int]bool{}
			}
			graph.wide[pair[0]][pair[1]] = true
		}
	}
}

// across is the face on the other side of a fold from face.
func (one fold) across(face int) int {
	if one.faces[0] == face {
		return one.faces[1]
	}
	return one.faces[0]
}

// curves is whether the turn at a fold goes on at another: a flat on one
// side of it has another fold, alike and turning the same way.
func (graph *skinGraph) curves(at int) bool {
	one := graph.folds[at]
	for side, face := range one.faces {
		if len(graph.wide[graph.root(face)]) > wideFlat {
			continue
		}
		into := graph.normals[one.faces[1-side]].Cross(graph.normals[face])
		if graph.partner(at, face, into.Unit()) {
			return true
		}
	}
	return false
}

// partner looks from a face, over edges too slight to matter beside this
// one, for a fold that carries the turn on.
func (graph *skinGraph) partner(at, start int, into maths.Vec) bool {
	const reach = 6 // faces looked over: a split quad and its neighbour
	one := graph.folds[at]
	queue, seen := []int{start}, map[int]bool{start: true}
	for n := 0; n < len(queue) && n < reach; n++ {
		face := queue[n]
		for _, index := range graph.beside[face] {
			other := graph.folds[index]
			next := other.across(face)
			if index == at {
				continue
			}
			if other.turn < one.turn/3 {
				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
				continue
			}
			out := graph.normals[face].Cross(graph.normals[next]).Unit()
			if other.turn < meantTurn && out.Dot(into) > sameAxis &&
				other.turn <= one.turn*alikeTurn &&
				other.turn >= one.turn/alikeTurn {
				return true
			}
		}
	}
	return false
}

// height is how far a face reaches from the line of an edge.
func (graph *skinGraph) height(face int, ends [2]int) float64 {
	a, b := graph.points[ends[0]], graph.points[ends[1]]
	line := b.Sub(a).Unit()
	most := 0.0
	for _, c := range graph.corners[face] {
		out := graph.points[c].Sub(a)
		most = max(most, out.Sub(line.Scale(out.Dot(line))).Len())
	}
	return most
}

// looked is whether a turn is worth a look on a part: not so slight that it
// is a flat, nor so sharp that it is a corner. On a square part the turns
// that would only be asked about are its corners.
func (part RoundPart) looked(turn float64) bool {
	most := meantTurn
	if part.Square {
		most = askTurn
	}
	return turn >= leastTurn && turn < most
}

// band is whether a fold crosses the edge of a pane or a cut: a strip a few
// millimetres thick between two corners, where shading cannot be seen beside
// what it is the edge of. Its outline is judged still. Being narrow is not
// enough: a strip along a wing or round a rail is a flat that an eye sees,
// and has no corner at its ends.
func (graph *skinGraph) band(one fold) bool {
	thick := graph.points[one.ends[1]].Sub(graph.points[one.ends[0]]).Len()
	return one.turn < bandTurn && thick < bandWide &&
		graph.cornered(one.ends[0], one.faces[0], one.faces[1]) &&
		graph.cornered(one.ends[1], one.faces[0], one.faces[1])
}

// worstFold is the fold of a curve that shows most, and whether any does.
// One that is surely meant to be round comes before one to ask about.
func worstFold(part RoundPart, limit float64) (seenFold, bool) {
	graph := &skinGraph{part: part}
	graph.welded()
	graph.joined()
	graph.sides()
	var worst seenFold
	for at, one := range graph.folds {
		if !part.looked(one.turn) {
			continue
		}
		one.miss = min(graph.height(one.faces[0], one.ends),
			graph.height(one.faces[1], one.ends)) *
			one.turn * math.Pi / 180 / 8
		over := one.miss / limit
		if !one.smooth && !graph.band(one) {
			over = max(over, one.turn/seenTurn)
		}
		// a tenth of what an outline may miss by: in the plane, not by it
		if over <= 1 || part.meant(graph.points[one.ends[0]],
			graph.points[one.ends[1]], limit/10) || !graph.curves(at) {
			continue
		}
		made := seenFold{fold: one, over: over,
			from: graph.points[one.ends[0]], to: graph.points[one.ends[1]]}
		if worst.over == 0 || made.worse(worst) {
			worst = made
		}
	}
	return worst, worst.over > 0
}

// seenFold is a fold that shows, and where it is.
type seenFold struct {
	fold
	over     float64 // how many times past what can be seen
	from, to maths.Vec
}

// worse orders folds: under the turn that may be meant first, then by how
// far past sight each is.
func (one seenFold) worse(other seenFold) bool {
	sure, was := one.turn < askTurn, other.turn < askTurn
	if sure != was {
		return sure
	}
	return one.over > other.over
}

// wanted is the turn that would not be seen.
func (one seenFold) wanted(limit float64) float64 {
	turn := one.turn
	if one.miss > limit {
		turn = one.turn * math.Sqrt(limit/one.miss)
	}
	if !one.smooth {
		turn = min(turn, wantedTurn)
	}
	return turn
}

// finding says what a fold looks like, and what would round it.
func (one seenFold) finding(ref sassess.PartRef, part RoundPart,
	limit float64) sassess.Finding {
	severity := sassess.SeverityWarning
	if one.turn >= askTurn {
		severity = sassess.SeverityAdvisory
	}
	middle := one.from.Add(one.to).Scale(.5)
	line := one.to.Sub(one.from).Unit()
	round := part.Axis == (maths.Vec{}) || math.Abs(line.Dot(part.Axis)) > .5
	hint, message := one.alongHint(middle, limit)
	if round {
		hint, message = one.roundHint(part, limit)
	}
	measure := sassess.Measurement{Quantity: "turn", Unit: "deg",
		Measured: one.turn, Limit: seenTurn}
	if one.smooth {
		measure = sassess.Measurement{Quantity: "outline-miss", Unit: "m",
			Measured: one.miss, Limit: limit}
	}
	return sassess.Finding{Code: CodePartFaceted, Severity: severity,
		PartPath: ref.Path, Region: sassess.PointRegion(middle, .5),
		Measurement: measure, Message: ref.Path + " " + message, Hint: hint}
}

// smoothed is what shading a flat part smooth would leave to do: nothing, or
// so many sides or pieces for its outline alone.
func (one seenFold) smoothed(limit float64, more func(turn float64) string,
) string {
	if one.smooth {
		return ""
	}
	one.smooth = true
	if one.miss <= limit {
		return "It is shaded flat: shade it smooth, and that is enough " +
			"(in Go, roundOff or a creased mesh). Or keep it flat: "
	}
	return "It is shaded flat: shade it smooth (in Go, roundOff or a " +
		"creased mesh) and " + more(one.wanted(limit)) + ". Or keep it flat: "
}

// roundHint is the advice for flats round a part.
func (one seenFold) roundHint(part RoundPart,
	limit float64) (hint, message string) {
	sides := math.Round(360 / one.turn)
	want := min(mostSides, 4*math.Ceil(360/one.wanted(limit)/4-1e-9))
	use := fmt.Sprintf("Use %.0f", want)
	if part.Shape == "body" {
		use += fmt.Sprintf(" (set count: %.0f)", want)
	}
	message = fmt.Sprintf("shows %.0f sides", sides)
	if one.turn >= askTurn {
		return fmt.Sprintf("%.0f sides: is this meant to be round or "+
			"faceted? If round: %s. If faceted, write faceted: true.",
			sides, use), message
	}
	smooth := one.smoothed(limit, func(turn float64) string {
		return fmt.Sprintf("use %.0f", min(mostSides, 4*math.Ceil(360/turn/4-1e-9)))
	})
	return fmt.Sprintf("%.0f sides, turning evenly: this looks like it "+
		"should be round. %s%s, or write faceted: true if you want the "+
		"flats.", sides, smooth, use), message
}

// alongHint is the advice for flats along a part.
func (one seenFold) alongHint(at maths.Vec,
	limit float64) (hint, message string) {
	times := math.Ceil(one.turn / one.wanted(limit))
	message = fmt.Sprintf("turns %.0f degrees at a time along it", one.turn)
	smooth := one.smoothed(limit, func(turn float64) string {
		return fmt.Sprintf("put %.0f times the pieces", math.Ceil(one.turn/turn))
	})
	return fmt.Sprintf("turns of about %.0f degrees one after another along "+
		"it: this looks like a curve cut into flats. %sPut %.0f times the "+
		"pieces, with more sections along the curve near "+
		"[%.2f, %.2f, %.2f], or write faceted: true if you want the flats.",
		one.turn, smooth, times, at.X, at.Y, at.Z), message
}
