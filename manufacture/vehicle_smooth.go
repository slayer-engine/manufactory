package manufacture

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// How finely a smooth vehicle part is cut. All are picked so that no two
// neighbouring faces of a skin turn more than about three degrees.
const (
	smoothSides   = 120 // round a body: three degrees a side
	smoothStep    = 2.5 // degrees of turn from one ring to the next
	smoothNose    = 30  // places round one side of a foil's nose
	smoothAft     = 12  // places from a foil's widest to its tail
	smoothQuarter = 32  // places round a quarter of a duct's corner
	smoothTail    = .08 // the share of its width a foil's tail keeps
	// smoothCreaseAt is the cosine of 31 degrees: sharper is an edge, and
	// a twelve sided rod is shaded round.
	smoothCreaseAt = .857
)

// bentForm is a form shaded as the curve its faces stand for.
type bentForm interface {
	rounded
	bent()
}

// bentSkin is a skin already made, with the normal at each corner.
type bentSkin struct {
	surface
	corners [][3]maths.Vec
}

// skin returns the triangles already built.
func (made bentSkin) skin(cut) surface { return made.surface }

// normals is a copy of the corner normals, which placing turns in place.
func (made bentSkin) normals(surface) [][3]maths.Vec {
	return slices.Clone(made.corners)
}

// bent marks the form as shaded by its curve.
func (bentSkin) bent() {}

// bentShape shades another form smooth wherever its faces turn gently.
type bentShape struct{ form }

// normals smooths every edge under 31 degrees and keeps the rest.
func (bentShape) normals(skin surface) [][3]maths.Vec {
	return geometry.CreasedAt(skin, smoothCreaseAt)
}

// bent marks the form as shaded by its curve.
func (bentShape) bent() {}

// ownMesh is a part's own skin as a mesh: smooth where the part is bent,
// and flat otherwise.
func (one part) ownMesh() (*mesh.Mesh, error) {
	skin := one.shape.skin(one.fine)
	if round, is := one.shape.(bentForm); is {
		return skin.shaded(round.normals(skin))
	}
	return skin.shaded(nil)
}

// sheet is a loft's rings, and the normal at each corner of each of the
// quads between them.
type sheet struct {
	rings [][]maths.Vec
	// at is each ring's station, plus how far on to the next.
	at     []float64
	crease []bool
	// quads[k][i] is the quad from ring k side i to ring k+1 side i+1.
	quads   [][]maths.Vec
	middles []maths.Vec // of each ring
}

// newSheet measures the quads of a loft, their normals facing out from
// the middle of each ring.
func newSheet(rings [][]maths.Vec, at []float64, crease []bool) sheet {
	made := sheet{rings: rings, at: at, crease: crease}
	for _, ring := range rings {
		made.middles = append(made.middles, ringMiddle(ring))
	}
	outward := 0.0
	for k := 0; k+1 < len(rings); k++ {
		low, high := rings[k], rings[k+1]
		middle := made.middles[k]
		row := make([]maths.Vec, len(low))
		for i := range low {
			next := (i + 1) % len(low)
			row[i] = high[next].Sub(low[i]).Cross(high[i].Sub(low[next]))
			outward += row[i].Dot(low[i].Sub(middle))
		}
		made.quads = append(made.quads, row)
	}
	if outward < 0 {
		for _, row := range made.quads {
			for i := range row {
				row[i] = row[i].Neg()
			}
		}
	}
	return made
}

// ringMiddle is the middle of a ring's box, which a crowd of points at
// one end of a foil does not move.
func ringMiddle(ring []maths.Vec) maths.Vec {
	box := maths.NewBox(ring[0], ring[0])
	for _, p := range ring[1:] {
		box = enclosing(box, maths.NewBox(p, p))
	}
	return box.Min.Add(box.Max).Scale(.5)
}

// normal is the normal of quad k, i at its corner on ring j and side v:
// the mean of the quads meeting there that no edge parts from it.
func (made sheet) normal(k, i, j, v int) maths.Vec {
	sides := len(made.rings[0])
	own := made.quads[k][i].Unit()
	rows := []int{k}
	if j == k && k > 0 && !made.crease[k] {
		rows = append(rows, k-1)
	}
	if j == k+1 && j < len(made.quads) && !made.crease[j] {
		rows = append(rows, j)
	}
	var sum maths.Vec
	for _, row := range rows {
		for _, side := range []int{(v - 1 + sides) % sides, v % sides} {
			one := made.quads[row][side]
			if one.Len() > 0 && one.Unit().Dot(own) >= smoothCreaseAt {
				sum = sum.Add(one)
			}
		}
	}
	if sum.Len() == 0 {
		return made.rings[j][v%sides].Sub(made.middles[j]).Unit()
	}
	return sum.Unit()
}

// quad is the four corners of quad k, i and their normals.
func (made sheet) quad(k, i int) (points, normals [4]maths.Vec) {
	for c, corner := range [4][2]int{{k, i}, {k, i + 1},
		{k + 1, i + 1}, {k + 1, i}} {
		points[c] = made.rings[corner[0]][corner[1]%len(made.rings[0])]
		normals[c] = made.normal(k, i, corner[0], corner[1])
	}
	return points, normals
}

// shell gathers triangles with their corner normals.
type shell struct {
	skin    surface
	normals [][3]maths.Vec
}

// quad adds a quad's two triangles, dropping one with no area. Normals
// of nought are the face's own, filled in when the shell is closed.
func (made *shell) quad(p, n [4]maths.Vec) {
	for _, pick := range [2][3]int{{0, 1, 2}, {0, 2, 3}} {
		one := face{p[pick[0]], p[pick[1]], p[pick[2]]}
		across := one[1].Sub(one[0]).Cross(one[2].Sub(one[0]))
		if across.Len() <= 1e-14 {
			continue
		}
		made.skin = append(made.skin, one)
		made.normals = append(made.normals,
			[3]maths.Vec{n[pick[0]], n[pick[1]], n[pick[2]]})
	}
}

// flat adds a quad shaded by its own face.
func (made *shell) flat(a, b, c, d maths.Vec) {
	made.quad([4]maths.Vec{a, b, c, d}, [4]maths.Vec{})
}

// form turns the shell to face out and gives it as a form.
func (made shell) form() bentSkin {
	inside := geometry.Volume(made.skin) < 0
	for i := range made.skin {
		n := &made.normals[i]
		if inside {
			made.skin[i][1], made.skin[i][2] = made.skin[i][2], made.skin[i][1]
			n[1], n[2] = n[2], n[1]
		}
		if n[0] == (maths.Vec{}) {
			own := made.skin[i].normal()
			*n = [3]maths.Vec{own, own, own}
		}
	}
	return bentSkin{surface: made.skin, corners: made.normals}
}

// walls joins consecutive rings, leaving the end sections open.
func (made sheet) walls() shell {
	var out shell
	sides := len(made.rings[0])
	for k := range made.quads {
		for i := range sides {
			out.quad(made.quad(k, i))
		}
	}
	return out
}

// closed is a sheet as a solid, with a flat cap at each end.
func (made sheet) closed() bentSkin {
	out := made.walls()
	sides := len(made.rings[0])
	first, last := made.rings[0], made.rings[len(made.rings)-1]
	if plated(first) != nil || plated(last) != nil {
		out.end(first, -1)
		out.end(last, 1)
		return out.form()
	}
	// a side of each in turn, which is the order the records hold
	one, other := geometry.Middle(first), geometry.Middle(last)
	for i := range sides {
		next := (i + 1) % sides
		out.flat(one, first[next], first[i], one)
		out.flat(other, last[i], last[next], other)
	}
	return out.form()
}

// end closes a loft with a flat end, way along its axis: with its plate, or by
// a fan from the middle of the ring where it has none.
func (made *shell) end(ring []maths.Vec, way int) {
	plate := plated(ring)
	if plate == nil {
		middle := geometry.Middle(ring)
		for i := range ring {
			plate = append(plate, [3]maths.Vec{middle,
				ring[(i+1)%len(ring)], ring[i]})
		}
	}
	for _, one := range plate {
		a, b, c := one[0], one[1], one[2]
		if way > 0 {
			b, c = c, b
		}
		made.flat(a, b, c, a)
	}
}

// plated is the flat end of a hoop or a crescent, cut to the ring's own
// outline, or nil where every corner is seen from the middle and a fan does.
func plated(ring []maths.Vec) [][3]maths.Vec {
	middle, sides := geometry.Middle(ring), len(ring)
	if seesAll(middle, ring) {
		return nil
	}
	var outline [][2]float64
	for i, p := range ring {
		if p.Sub(ring[(i+1)%sides]).Len() > weldNear {
			outline = append(outline, [2]float64{p.X, p.Y})
		}
	}
	pieces, err := geometry.Pierced(outline, nil)
	if err != nil {
		return nil
	}
	plate := make([][3]maths.Vec, 0, len(pieces))
	for _, one := range pieces {
		at := func(i int) maths.Vec {
			return maths.V(one[i][0], one[i][1], middle.Z)
		}
		plate = append(plate, [3]maths.Vec{at(0), at(2), at(1)})
	}
	return plate
}

// seesAll is whether a ring runs one way round a point, so that nothing of
// it hides any more of it.
func seesAll(middle maths.Vec, ring []maths.Vec) bool {
	const least = 1e-12 // square metres: a side toward the point is neither way
	left, right := false, false
	for i, p := range ring {
		turn := p.Sub(middle).Cross(ring[(i+1)%len(ring)].Sub(middle)).Z
		left, right = left || turn > least, right || turn < -least
	}
	return left != right
}

// ellipseRing is a body's cross section, its places set so that the
// surface turns by the same angle from each side to the next.
func ellipseRing(wide, high, up, along float64, sides int) []maths.Vec {
	ring := make([]maths.Vec, sides)
	for i := range ring {
		sine, cosine := math.Sincos(fullTurn * float64(i) / float64(sides))
		reach := math.Hypot(wide*cosine, high*sine)
		ring[i] = maths.V(wide*wide*cosine/reach,
			up+high*high*sine/reach, along)
	}
	return ring
}

// bodySides is how many sides a smooth body has: what count asks, or
// enough, made up to a number its plate seams fall on.
func bodySides(count int, panels *vehiclePanels) int {
	const quarters = 4 // a cutaway halves a ring and then halves it
	base := quarters
	if panels != nil {
		for base%panels.Around != 0 {
			base += quarters
		}
	}
	if count == 0 {
		count = smoothSides
	}
	return base * ((count + base - 1) / base)
}

// lofted runs a curve through a part's sections, whose first number is
// their place, and makes a ring at every sample of it.
func lofted(rows [][]float64, shape geometry.Shaping,
	ring func(geometry.Sample) []maths.Vec) sheet {
	return loftedAt(rows, shape, func(curve geometry.Curve) []geometry.Sample {
		return curve.Samples(smoothStep, shape.Lengths)
	}, ring)
}

// loftedAt is lofted with the samples picked from the curve by the caller.
func loftedAt(rows [][]float64, shape geometry.Shaping,
	pick func(geometry.Curve) []geometry.Sample,
	ring func(geometry.Sample) []maths.Vec) sheet {
	at := make([]float64, len(rows))
	values := make([][]float64, len(rows))
	for i, row := range rows {
		at[i], values[i] = row[0], row[1:]
	}
	var rings [][]maths.Vec
	var stations []float64
	var crease []bool
	curve := geometry.NewCurve(at, values, shape)
	for _, one := range pick(curve) {
		rings = append(rings, ring(one))
		stations = append(stations, one.Station)
		crease = append(crease, one.Crease)
	}
	return newSheet(rings, stations, crease)
}

// bodySheet is a body's loft: half width, keel and deck, curved along z.
func bodySheet(spec vehiclePartSpec) sheet {
	if len(spec.Rails) > 0 {
		return spec.skin()
	}
	sides := bodySides(spec.Count, spec.Panels)
	shape := geometry.Shaping{Marked: spec.Crease,
		Lengths: []int{0, 1, 2}, Dome: true}
	ends := spec.ends()
	return loftedAt(spec.Sections, shape,
		func(curve geometry.Curve) []geometry.Sample {
			return spec.bodySamples(curve, shape.Lengths)
		}, func(s geometry.Sample) []maths.Vec {
			return spec.bodyRing(s, ends, sides)
		})
}

// foilSheet is a wing's loft, its leading and trailing edges each curved
// out along the span.
func foilSheet(spec vehiclePartSpec, hand float64) sheet {
	rows := make([][]float64, len(spec.Sections))
	for i, s := range spec.Sections {
		rows[i] = []float64{s[0], s[1], s[2], s[2] + s[3], s[4]}
	}
	shape := geometry.Shaping{Marked: spec.Crease, Lengths: []int{0, 1, 2}}
	return lofted(rows, shape, func(s geometry.Sample) []maths.Vec {
		height, nose, tail, thick := s.Values[0], s.Values[1],
			s.Values[2], s.Values[3]
		var ring []maths.Vec
		for _, p := range roundFoil(tail-nose, thick) {
			ring = append(ring, maths.V(hand*s.Param, height+p[1], nose+p[0]))
		}
		return ring
	})
}

// roundFoil is the rounded foil section cut finely: the nose by equal
// turns of its ellipse, then evenly aft, down one side and back.
func roundFoil(chord, thick float64) [][2]float64 {
	long, half := alfaRound*chord, thick/2
	var down [][2]float64
	for step := 1; step <= smoothNose; step++ {
		sine, cosine := math.Sincos(math.Pi / 2 * float64(step) / smoothNose)
		reach := math.Hypot(long*cosine, half*sine)
		down = append(down, [2]float64{
			long - long*long*cosine/reach, half * half * sine / reach})
	}
	for step := 1; step <= smoothAft; step++ {
		share := alfaRound + (1-alfaRound)*float64(step)/smoothAft
		down = append(down, [2]float64{
			chord * share, alfaHalf(share, thick, smoothTail)})
	}
	loop := append([][2]float64{{0, 0}}, down...)
	for i := len(down) - 1; i >= 0; i-- {
		loop = append(loop, [2]float64{down[i][0], -down[i][1]})
	}
	return loop
}

// smoothTub is a cockpit tub with its sections curved through, and its
// walls shaded as that curve.
func smoothTub(spec vehiclePartSpec) form {
	at := make([]float64, len(spec.Sections))
	values := make([][]float64, len(spec.Sections))
	for i, row := range spec.Sections {
		at[i], values[i] = row[0], row[1:]
	}
	shape := geometry.Shaping{Marked: spec.Crease,
		Lengths: []int{0, 1, 2, 3, 4}}
	var rows [][]float64
	curve := geometry.NewCurve(at, values, shape)
	for _, s := range curve.Samples(smoothStep, shape.Lengths) {
		rows = append(rows, append([]float64{s.Param}, s.Values...))
	}
	return bentShape{vehicleTub{sections: rows}}
}

// The columns of a duct's curve, after its place along it. The last two
// are how far its cant and rake move its rim, which set how finely it is
// cut where it twists.
const (
	ductX = iota
	ductY
	ductWide
	ductHigh
	ductCorner
	ductWall
	ductSlope
	ductCant
	ductOval
	ductTwist
	ductRake
)

// ductRow is one duct section as a row of the curve.
func ductRow(s vehicleDuctSection) []float64 {
	oval := 0.0
	if s.corner >= min(s.halfWidth, s.halfHeight)-1e-6 {
		oval = 1
	}
	return []float64{s.z, s.x, s.y, s.halfWidth, s.halfHeight, s.corner,
		s.wall, s.slope, s.cant, oval, s.cant * s.halfWidth,
		s.slope * s.halfHeight}
}

// ductRing is a duct's wall, inset from its outside: a rounded rectangle
// blended toward an ellipse by oval.
func ductRing(v []float64, along, inset float64) []maths.Vec {
	wide, high, corner := v[ductWide], v[ductHigh], v[ductCorner]
	sinCant, cosCant := math.Sincos(v[ductCant])
	var ring []maths.Vec
	for quadrant, sign := range [][2]float64{{1, 1}, {-1, 1}, {-1, -1},
		{1, -1}} {
		for step := range smoothQuarter + 1 {
			angle := (float64(quadrant) +
				float64(step)/smoothQuarter) * math.Pi / 2
			sine, cosine := math.Sincos(angle)
			dx := sign[0]*(wide-corner) + (corner-inset)*cosine
			dy := sign[1]*(high-corner) + (corner-inset)*sine
			dx += v[ductOval] * ((wide-inset)*cosine - dx)
			dy += v[ductOval] * ((high-inset)*sine - dy)
			rx, ry := dx*cosCant-dy*sinCant, dx*sinCant+dy*cosCant
			ring = append(ring, maths.V(v[ductX]+rx, v[ductY]+ry,
				along+ry*v[ductSlope]))
		}
	}
	return welded(ring)
}

// weldNear is how close two neighbours of a ring are the same place: far
// under anything drawn, and far over a rounding.
const weldNear = 1e-6

// welded is a ring whose neighbours are the same place or clearly not. A
// sliver between two that are nearly so has no area to draw, and left out
// would leave the skin open there.
func welded(ring []maths.Vec) []maths.Vec {
	last := len(ring) - 1
	for i := 1; i <= last; i++ {
		if ring[i].Sub(ring[i-1]).Len() < weldNear {
			ring[i] = ring[i-1]
		}
	}
	for i := last; i > 0 && ring[i].Sub(ring[0]).Len() < weldNear; i-- {
		ring[i] = ring[0]
	}
	return ring
}

// ductSheets are a duct's outer and inner walls.
func ductSheets(loft vehicleDuctLoft, marked []int) (outer, inner sheet) {
	rows := make([][]float64, len(loft.sections))
	for i, s := range loft.sections {
		rows[i] = ductRow(s)
	}
	shape := geometry.Shaping{Marked: marked, Lengths: []int{
		ductX, ductY, ductWide, ductHigh, ductTwist, ductRake}}
	outer = lofted(rows, shape, func(s geometry.Sample) []maths.Vec {
		return ductRing(s.Values, s.Param, 0)
	})
	inner = lofted(rows, shape, func(s geometry.Sample) []maths.Vec {
		return ductRing(s.Values, s.Param, s.Values[ductWall])
	})
	return outer, inner
}

// smoothDuct closes a duct's two walls at their rims, open at each end.
func smoothDuct(loft vehicleDuctLoft, marked []int) form {
	outer, inner := ductSheets(loft, marked)
	var out shell
	sides := len(outer.rings[0])
	for k := range outer.quads {
		for i := range sides {
			out.quad(outer.quad(k, i))
			p, n := inner.quad(k, i)
			out.quad([4]maths.Vec{p[1], p[0], p[3], p[2]}, [4]maths.Vec{
				n[1].Neg(), n[0].Neg(), n[3].Neg(), n[2].Neg()})
		}
	}
	end := len(outer.rings) - 1
	for i := range sides {
		next := (i + 1) % sides
		a, b := outer.rings[0], inner.rings[0]
		out.flat(a[next], a[i], b[i], b[next])
		a, b = outer.rings[end], inner.rings[end]
		out.flat(a[i], a[next], b[next], b[i])
	}
	return out.form()
}
