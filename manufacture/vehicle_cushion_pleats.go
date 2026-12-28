package manufacture

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A pleat is a fold too steep for a straight grid, which crosses it at a
// slant and leaves teeth. So a buttoned cover is cut along its pleats into
// one patch for each puff, whose own rows run beside them.
const (
	foldNear   = 1.4 // how much closer rows are at a pleat than on a crest
	foldFew    = 6   // rows from a pleat to a crest, at least
	turnCloser = 1.5 // times as many rows where an edge turns over
)

// facePlace is a place on the face, in buttons from the lower left corner.
type facePlace [2]float64

// facePatch is a net of places over one puff. Its first row may lie on the
// outline, and then so may its first column.
type facePatch struct {
	net         [][]facePlace
	row, column bool
}

// pleatWay carries a place along an edge and in from it to a place on the
// face, so that one rule makes the puffs on all four sides.
type pleatWay struct {
	many, other float64 // buttons along this edge, and along the next
	place       func(along, in float64) facePlace
}

// folded are places from nought to one, close together at both ends.
func folded(rows int) []float64 {
	made := make([]float64, 2*rows+1)
	for i := range made {
		far := float64(min(i, 2*rows-i)) / float64(rows)
		made[i] = math.Pow(far, foldNear) / 2
		if i > rows {
			made[i] = 1 - made[i]
		}
	}
	return made
}

// turnedRows are places from nought, on the outline, to one, at the outermost
// button: even round the turn of the edge, and close again at the end.
func (made cushion) turnedRows(long float64) []float64 {
	rows := max(2*foldFew, int(math.Ceil(turnCloser*foldNear*
		max(long, made.cover.padding().crown*made.deep)/pleatStep)))
	last := math.Acos(max(0, 1-long/made.turning()))
	places := make([]float64, rows+1)
	for i := range places {
		at := 1 - math.Pow(1-float64(i)/float64(rows), foldNear)
		places[i] = (1 - math.Cos(last*at)) / (1 - math.Cos(last))
	}
	places[rows] = 1
	return places
}

// outer is how far in the outline is at a place along an edge, in buttons.
func (made cushion) outer(way pleatWay, along float64) float64 {
	return (1 - made.widest(2*along/way.many-1)) / 2 * way.other
}

// ways are the four edges: bottom, top, left and right.
func (made cushion) ways() [4]pleatWay {
	across := float64(made.cover.Buttons[0])
	up := float64(made.cover.Buttons[1])
	return [4]pleatWay{
		{across, up, func(along, in float64) facePlace { return facePlace{along, in} }},
		{across, up, func(along, in float64) facePlace { return facePlace{along, up - in} }},
		{up, across, func(along, in float64) facePlace { return facePlace{in, along} }},
		{up, across, func(along, in float64) facePlace { return facePlace{across - in, along} }},
	}
}

// patches are the whole face, cut along its pleats.
func (made cushion) patches() []facePatch {
	across, up := made.cover.Buttons[0], made.cover.Buttons[1]
	stepU, stepV := made.wide/float64(across), made.tall/float64(up)
	side := math.Hypot(stepU, stepV) / 2
	rows := folded(max(foldFew, int(math.Ceil(foldNear*side/2/pleatStep))))
	edges := [2][]float64{made.turnedRows(stepV / 2), made.turnedRows(stepU / 2)}
	var all []facePatch
	for m := 2; m <= 2*across-2; m++ {
		for n := 2; n <= 2*up-2; n++ {
			if (m+n)%2 != 0 {
				all = append(all, wholePuff(float64(m)/2, float64(n)/2, rows))
			}
		}
	}
	for i, way := range made.ways() {
		for k := 1; k < int(way.many); k++ {
			all = append(all, made.edgePuff(way, float64(k), rows, edges[i/2]))
		}
	}
	for _, low := range [2]bool{true, false} {
		for _, left := range [2]bool{true, false} {
			all = append(all, made.cornerPuff(low, left, edges))
		}
	}
	return all
}

// wholePuff is the puff between four buttons, about its crest.
func wholePuff(u, v float64, rows []float64) facePatch {
	made := facePatch{}
	for _, s := range rows {
		var line []facePlace
		for _, t := range rows {
			line = append(line, facePlace{u - .5 + (s+t)/2, v + (s-t)/2})
		}
		made.net = append(made.net, line)
	}
	return made
}

// edgePuff is a puff that runs out to an edge, between two straight pleats:
// middle is how far along it is. Past its first buttons it narrows to a third.
func (made cushion) edgePuff(way pleatWay, middle float64,
	rows, edge []float64,
) facePatch {
	patch := facePatch{row: true}
	for _, in := range edge {
		var line []facePlace
		for _, s := range rows {
			along := middle - .5 + s
			line = append(line, way.place(along, lerp(made.outer(way, along), .5, in)))
		}
		patch.net = append(patch.net, line)
	}
	if way.other == 1 {
		return patch // the one row of buttons has a puff to either side
	}
	for _, t := range rows[1:] {
		var line []facePlace
		for _, s := range rows {
			line = append(line, way.place(middle+(s-.5)*(1-t), .5+t/2))
		}
		patch.net = append(patch.net, line)
	}
	return patch
}

// cornerPuff is the puff between a corner's button and the outline. Its four
// sides are the button's two straight pleats and the outline in two halves.
func (made cushion) cornerPuff(low, left bool, edges [2][]float64) facePatch {
	ways := made.ways()
	bottom, side := ways[0], ways[2]
	// the two halves meet midway between where the pleats come out
	share := (math.Pow(1-1/bottom.many, made.square) +
		1 - math.Pow(1-1/side.many, made.square)) / 2
	mitre := facePlace{(1 - math.Pow(share, 1/made.square)) / 2 * bottom.many,
		(1 - math.Pow(1-share, 1/made.square)) / 2 * side.many}
	foot, flank := made.outer(bottom, .5), made.outer(side, .5)
	patch := facePatch{row: true, column: true}
	for _, b := range edges[0] {
		var line []facePlace
		for _, a := range edges[1] {
			alongU, alongV := lerp(mitre[0], .5, a), lerp(mitre[1], .5, b)
			// a net between four curves: across, up, less the corners
			u := lerp(alongU, lerp(flank, .5, a), b) +
				lerp(made.outer(side, alongV), .5, a) -
				lerp(lerp(mitre[0], .5, a), lerp(flank, .5, a), b)
			v := lerp(made.outer(bottom, alongU), .5, b) +
				lerp(alongV, lerp(foot, .5, b), a) -
				lerp(lerp(mitre[1], foot, a), .5, b)
			if !left {
				u = bottom.many - u
			}
			if !low {
				v = side.many - v
			}
			line = append(line, facePlace{u, v})
		}
		patch.net = append(patch.net, line)
	}
	return patch
}

// pleated is a buttoned padded cover, closed: a patch for each puff, the
// band round them and the back.
func (made cushion) pleated() bentSkin {
	var skin shell
	for _, patch := range made.patches() {
		places := make([][]maths.Vec, len(patch.net))
		for i, line := range patch.net {
			for _, at := range line {
				places[i] = append(places[i], made.laid(
					(at[0]/float64(made.cover.Buttons[0])-.5)*made.wide,
					(at[1]/float64(made.cover.Buttons[1])-.5)*made.tall))
			}
		}
		skin.net(places)
		if patch.row {
			skin.hem(places[0])
		}
		if patch.column {
			var line []maths.Vec
			for _, row := range places {
				line = append(line, row[0])
			}
			skin.hem(line)
		}
	}
	return skin.form()
}

// hem adds the band under a run of the outline and the back behind it, turned
// to go round the middle the same way whichever way the run goes.
func (made *shell) hem(line []maths.Vec) {
	for i := 1; i < len(line); i++ {
		p, q := line[i-1], line[i]
		if p.X*q.Y-p.Y*q.X < 0 {
			p, q = q, p
		}
		footP, footQ := maths.V(p.X, p.Y, 0), maths.V(q.X, q.Y, 0)
		made.flat(footP, footQ, q, p)
		made.flat(footQ, footP, maths.Vec{}, maths.Vec{})
	}
}

// net adds a net of places facing plus z, each corner shaded by the net it is
// in and not by the next, so that a pleat between two nets stays a fold.
func (made *shell) net(places [][]maths.Vec) {
	rows, columns := len(places), len(places[0])
	hand := 0.
	for i := range rows - 1 {
		for j := range columns - 1 {
			p, q, r := places[i][j], places[i+1][j], places[i][j+1]
			hand += (q.X-p.X)*(r.Y-p.Y) - (q.Y-p.Y)*(r.X-p.X)
		}
	}
	hand = math.Copysign(1, hand)
	normals := make([][]maths.Vec, rows)
	for i := range rows {
		normals[i] = make([]maths.Vec, columns)
		for j := range columns {
			down := tangent(rows, i, func(k int) maths.Vec { return places[k][j] })
			over := tangent(columns, j, func(k int) maths.Vec { return places[i][k] })
			facing := down.Cross(over)
			if long := facing.Len(); long > 1e-9 {
				normals[i][j] = facing.Scale(hand / long)
			} else {
				// where a puff narrows to a point its last row is one place
				normals[i][j] = normals[i-1][j]
			}
		}
	}
	for i := range rows - 1 {
		for j := range columns - 1 {
			at := [4][2]int{{i, j}, {i + 1, j}, {i + 1, j + 1}, {i, j + 1}}
			if hand < 0 {
				at[1], at[3] = at[3], at[1]
			}
			var p, n [4]maths.Vec
			for k, one := range at {
				p[k], n[k] = places[one[0]][one[1]], normals[one[0]][one[1]]
			}
			made.quad(p, n)
		}
	}
}

// tangent is the unit way a line of places runs at one of them, by the curve
// through it and the two beside it. At an end it is carried on from there.
func tangent(many, at int, place func(int) maths.Vec) maths.Vec {
	middle := min(max(at, 1), many-2)
	first := place(middle).Sub(place(middle - 1))
	second := place(middle + 1).Sub(place(middle))
	a, b := first.Len(), second.Len()
	if a < 1e-12 || b < 1e-12 {
		return maths.Vec{}
	}
	wayA, wayB := first.Scale(1/a), second.Scale(1/b)
	bend := wayB.Sub(wayA).Scale(1 / (a + b))
	switch {
	case at < middle:
		return wayA.Sub(bend.Scale(a)).Unit()
	case at > middle:
		return wayB.Add(bend.Scale(b)).Unit()
	}
	return wayA.Add(bend.Scale(a)).Unit()
}
