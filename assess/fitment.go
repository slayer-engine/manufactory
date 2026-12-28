package assess

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeFitmentGap is a flat face laid on a curved thing: it touches along a
// line, and its square corners hang over air.
const CodeFitmentGap = "fitment-gap"

// The limits of the fitment check.
const (
	// flatSamples is how many places on a face are asked about.
	flatSamples = 200
	// flatShare is the least share of its part a face may be. A round part
	// is all small faces, and none of them is a foot.
	flatShare = .05
	// flatWithin is how far, in degrees, faces may turn and be one flat.
	flatWithin = 5.0
	// overShare is how much of the face must have the curved thing under
	// it. A wing across a fuselage has only its middle over it.
	overShare = .6
	// touchShare is how much of the face must touch, for it to be laid on it.
	touchShare = .05
	// seatShare is how much of any one face against the skin seats a part: a
	// lamp set back in its hole has its whole back there, and air round it.
	seatShare = .9
	// cradleReach is how close, in shares of a face's size, the sides of a
	// hole are to what is set in it.
	cradleReach = .5
	// hangShare is how much of the face must be in the air.
	hangShare = .1
	// hangLeast is the widest gap allowed, as a share of the face's size.
	hangLeast = .02
	// leanMost is how steeply a face may stand to the skin and be laid on
	// it, as a slope. A strut planted by its end leans more.
	leanMost = .4
	// cornerShare is how much of the widest gap must be left at a corner.
	cornerShare = .7
	// sinkMore is how far under the skin an edge is put, in metres.
	sinkMore = .02
	// nearHost is how far off, in shares of a face's size, a curved thing is
	// still under it. A flat across a round thing as wide as itself stands a
	// third of its size off at the ends; past that the thing has ended.
	nearHost = .33
)

// FitmentCriterion asks of every flat face that lies on a curved part
// whether its edges come down to the skin, or hang over air.
func FitmentCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.fitment",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			parts := solidsOf(subject)
			if none := unread(subject, parts); none != nil {
				return none, nil
			}
			return fitment(parts), nil
		})
}

// fitment is each part whose flat hangs over a curved one, once for each
// name.
func fitment(parts []*solid) []sassess.Finding {
	var found copies
	for _, guest := range parts {
		if guest.part.Glass || guest.part.Meant || guest.part.Works {
			continue
		}
		if worst := guest.worstOver(parts, parts); worst != nil &&
			!guest.held(worst.host, parts) {
			found.add(guest, worst.host, worst.finding(guest.ref.Path,
				worst.host.ref.Path))
		}
	}
	return found.told()
}

// worstOver is a part's worst flat over any of some hosts, or nil. Glass holds
// nothing up: what is under a canopy is in it and not set down on it.
func (one *solid) worstOver(hosts, all []*solid) *hanging {
	var worst *hanging
	for _, host := range hosts {
		if host == one || !host.part.Curved || host.part.Glass ||
			bulk([]*solid{host}) <= bulk([]*solid{one}) ||
			apart(host.box, one.box) > gapLeast {
			continue
		}
		if one.seated(host) || one.cradled(host) {
			continue
		}
		for _, face := range one.flats() {
			if made := face.over(one, host, all); made != nil &&
				(worst == nil || made.widest > worst.widest) {
				worst = made
			}
		}
	}
	return worst
}

// flat is one flat face of a part: places on it, and the way it looks.
type flat struct {
	places  []maths.Vec
	corners []maths.Vec // the four that stand furthest out
	facing  maths.Vec
	size    float64 // the longer way across, in metres
}

// flats are the faces of a part big enough to be laid on something.
func (one *solid) flats() []flat {
	if one.laid == nil {
		one.laid = append(flatFaces(one.part.Faces), flatFields(one.part.Fields)...)
		if one.laid == nil {
			one.laid = []flat{}
		}
	}
	return one.laid
}

// flatKey is a plane, near enough for two triangles of one face to agree.
type flatKey struct{ x, y, z, off int }

// flatOff puts the rounding of a plane off the whole numbers, where the faces
// of a box drawn square to the axes would fall to either side.
const flatOff = .0137

// flatFaces gathers triangles that lie in one plane and share corners.
func flatFaces(faces [][3]maths.Vec) []flat {
	if len(faces) == 0 {
		return nil
	}
	box := boxed(faces)
	thick := box.Max.Sub(box.Min).Len() / 200
	turn := flatWithin * math.Pi / 180
	round := func(v, by float64) int { return int(math.Round(v/by + flatOff)) }
	type corner struct {
		plane flatKey
		at    maths.Vec
	}
	root := make([]int, len(faces))
	find := func(i int) int {
		for root[i] != i {
			root[i] = root[root[i]]
			i = root[i]
		}
		return i
	}
	first := map[corner]int{}
	total := 0.0
	for i, face := range faces {
		root[i] = i
		size := area(face)
		if size == 0 {
			continue
		}
		total += size
		way := face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Unit()
		key := flatKey{round(way.X, turn), round(way.Y, turn),
			round(way.Z, turn), round(way.Dot(face[0]), thick)}
		for _, p := range face {
			weldedAt := maths.V(math.Round(p.X/weld), math.Round(p.Y/weld),
				math.Round(p.Z/weld))
			if other, met := first[corner{key, weldedAt}]; met {
				root[find(i)] = find(other)
			} else {
				first[corner{key, weldedAt}] = i
			}
		}
	}
	groups := map[int][][3]maths.Vec{}
	sizes := map[int]float64{}
	for i, face := range faces {
		groups[find(i)] = append(groups[find(i)], face)
		sizes[find(i)] += area(face)
	}
	var made []flat
	for i := range faces { // in the faces' own order, for the same words twice
		if root[i] != i || sizes[i] == 0 || sizes[i] < flatShare*total {
			continue
		}
		group := groups[i]
		way := maths.Vec{}
		var points []maths.Vec
		for _, face := range group {
			way = way.Add(face[1].Sub(face[0]).Cross(face[2].Sub(face[0])))
			points = append(points, face[:]...)
		}
		made = append(made, flatOf(spread(group, flatSamples), points,
			way.Unit()))
	}
	return made
}

// fieldRays is how many places each way a solid with no triangles is looked
// at from, on each of its six sides.
const fieldRays = 20

// flatFields finds the flat sides of solids known by their distance, each
// looked for square to the solid's own axes.
func flatFields(fields []Field) []flat {
	var made []flat
	for _, field := range fields {
		box := field.Shape.Bounds()
		size := box.Max.Sub(box.Min)
		axes := [3]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis}
		spans := [3]float64{size.X, size.Y, size.Z}
		for k, axis := range axes {
			u, v := axes[(k+1)%3], axes[(k+2)%3]
			for _, way := range [2]maths.Vec{axis, axis.Scale(-1)} {
				wide := [2]float64{spans[(k+1)%3], spans[(k+2)%3]}
				if side, ok := flatSide(field, way, u, v, wide, spans[k]); ok {
					made = append(made, side)
				}
			}
		}
	}
	return made
}

// flatSide is a solid's outermost flat on one side of it, if it has one.
func flatSide(field Field, way, u, v maths.Vec, wide [2]float64,
	deep float64) (flat, bool) {
	box := field.Shape.Bounds()
	middle := middle(box).Add(way.Scale(deep / 2))
	least := max(wide[0], wide[1], deep) * 1e-4
	var depths []float64
	var places []maths.Vec
	for i := range fieldRays {
		for j := range fieldRays {
			at := middle.
				Add(u.Scale(wide[0] * ((float64(i)+.5)/fieldRays - .5))).
				Add(v.Scale(wide[1] * ((float64(j)+.5)/fieldRays - .5)))
			for down := 0.0; down < deep; {
				far := field.Shape.Distance(at.Sub(way.Scale(down)))
				if far < least {
					depths = append(depths, down)
					places = append(places, at.Sub(way.Scale(down)))
					break
				}
				down += max(least, far*marchShare)
			}
		}
	}
	if len(places) == 0 {
		return flat{}, false
	}
	top := slices.Min(depths)
	var level []maths.Vec
	for i, place := range places {
		if depths[i]-top < deep/100 {
			level = append(level, field.At.Out(place))
		}
	}
	if len(level) < fieldRays*fieldRays/4 {
		return flat{}, false
	}
	return flatOf(level, level, field.At.Orientation.Out(way)), true
}

// flatOf is a flat from places on it and the corners of its pieces.
func flatOf(places, points []maths.Vec, facing maths.Vec) flat {
	centre := maths.Vec{}
	for _, p := range places {
		centre = centre.Add(p.Scale(1 / float64(len(places))))
	}
	furthest := func(from maths.Vec, along maths.Vec) maths.Vec {
		best, far := points[0], math.Inf(-1)
		for _, p := range points {
			out := p.Sub(from)
			reach := out.Len()
			if along != (maths.Vec{}) {
				reach = out.Dot(along)
			}
			if reach > far {
				best, far = p, reach
			}
		}
		return best
	}
	one := furthest(centre, maths.Vec{})
	two := furthest(one, maths.Vec{})
	made := flat{places: places, facing: facing, size: one.Sub(two).Len()}
	if made.size == 0 {
		return made
	}
	square := facing.Cross(one.Sub(two)).Unit()
	for _, p := range []maths.Vec{one, two, furthest(centre, square),
		furthest(centre, square.Scale(-1))} {
		made.corners = append(made.corners, p.Add(centre.Sub(p).Scale(.02)))
	}
	return made
}

// hanging is a flat that lies on a curved part and does not fit it.
type hanging struct {
	host    *solid
	widest  float64   // the widest gap, in metres
	at      maths.Vec // where
	share   float64   // of the face, in the air
	corners []maths.Vec
	gaps    []float64 // under each of those corners
	facing  maths.Vec
	rise    float64 // how far the host comes up through the face once sunk
	thick   float64 // how thick the part is, that way
}

// over is how a face lies on a host, or nil if it fits, or is not laid on it.
func (face flat) over(guest, host *solid, parts []*solid) *hanging {
	if face.size == 0 {
		return nil
	}
	reach := nearHost * face.size
	touches, hangs, beneath := 0, 0, 0
	made := hanging{host: host, facing: face.facing}
	var near, far maths.Vec
	deepest := 0.0
	for _, p := range face.places {
		gap, met := host.gap(p, face.facing, reach)
		if !met {
			continue
		}
		beneath++
		switch {
		case gap <= gapLeast:
			touches++
			near = near.Add(p)
			deepest = max(deepest, -gap)
		case !bridged(p, face.facing, gap, guest, host, parts):
			hangs++
			far = far.Add(p)
			if gap > made.widest {
				made.widest, made.at = gap, p
			}
		}
	}
	count := float64(len(face.places))
	made.share = float64(hangs) / count
	if float64(touches) < touchShare*count || float64(beneath) < overShare*count ||
		made.share < hangShare {
		return nil
	}
	for _, p := range face.corners {
		gap, met := host.gap(p, face.facing, reach)
		if !met || gap <= gapLeast ||
			bridged(p, face.facing, gap, guest, host, parts) {
			continue
		}
		if gap > made.widest {
			made.widest, made.at = gap, p
		}
		made.corners = append(made.corners, p)
		made.gaps = append(made.gaps, gap)
	}
	if made.widest < max(gapLeast, hangLeast*face.size) ||
		len(made.gaps) == 0 ||
		slices.Max(made.gaps) < cornerShare*made.widest {
		return nil
	}
	// from the middle of what touches to the middle of what hangs
	away := far.Scale(1 / float64(hangs)).Sub(near.Scale(1 / float64(touches))).Len()
	if away > face.size/4 && made.widest > 2*leanMost*away {
		return nil
	}
	made.rise = made.widest + sinkMore + deepest
	size := guest.box.Max.Sub(guest.box.Min)
	made.thick = math.Abs(size.Dot(maths.V(math.Abs(face.facing.X),
		math.Abs(face.facing.Y), math.Abs(face.facing.Z))))
	return &made
}

// seated is whether one whole face of a part is against a host's skin, or
// under it.
func (one *solid) seated(host *solid) bool {
	return slices.ContainsFunc(one.flats(), func(face flat) bool {
		against := 0
		for _, p := range face.places {
			if gap, met := host.gap(p, face.facing, face.size); met &&
				gap <= gapLeast {
				against++
			}
		}
		return float64(against) >= seatShare*float64(len(face.places))
	})
}

// cradled is whether a host is on two opposite sides of a part, close by: it is
// set in a hole, and the air round it is its clearance.
func (one *solid) cradled(host *solid) bool {
	var beside []maths.Vec
	for _, face := range one.flats() {
		meets := 0
		for _, p := range face.places {
			if _, met := host.gap(p, face.facing, cradleReach*face.size); met {
				meets++
			}
		}
		if meets*2 < len(face.places) {
			continue
		}
		if slices.ContainsFunc(beside, func(way maths.Vec) bool {
			return way.Dot(face.facing) < -.7
		}) {
			return true
		}
		beside = append(beside, face.facing)
	}
	return false
}

// held is whether a part is held by something larger than it that is not the
// host: then it is not set down on the host, whatever it touches.
func (one *solid) held(host *solid, parts []*solid) bool {
	return slices.ContainsFunc(parts, func(other *solid) bool {
		return other != one && other != host && !other.part.Glass &&
			bulk([]*solid{other}) > bulk([]*solid{one}) &&
			touches(one, other, gapLeast)
	})
}

// gap is how far from a place a part's skin is, one way: under nought for a
// place already in the part. It is not met when nothing lies that way.
func (one *solid) gap(from, way maths.Vec, reach float64) (float64, bool) {
	if one.walled(from) {
		back, met := one.leaves(from, way.Scale(-1), reach)
		return -back, met
	}
	best, met := math.Inf(1), false
	if one.skin != nil {
		best = one.skin.first(from, way)
		met = best < reach
	}
	for _, field := range one.part.Fields {
		for down := 0.0; down < min(best, reach); {
			far := field.distance(from.Add(way.Scale(down)))
			if far < marchNear {
				best, met = down, true
				break
			}
			down += max(marchLeast, far*marchShare)
		}
	}
	return best, met
}

// leaves is how far a place inside a part is from its skin, one way.
func (one *solid) leaves(from, way maths.Vec, reach float64) (float64, bool) {
	best := 0.0
	if one.skin != nil {
		if far := one.skin.first(from, way); !math.IsInf(far, 1) {
			best = far
		}
	}
	for _, field := range one.part.Fields {
		down := 0.0
		for down < reach {
			far := field.distance(from.Add(way.Scale(down)))
			if far >= 0 {
				break
			}
			down += max(marchLeast, -far*marchShare)
		}
		best = max(best, down)
	}
	return best, true
}

// first is how far the first face met is, or infinitely far.
func (node *tree) first(from, way maths.Vec) float64 {
	inverse := maths.V(1/way.X, 1/way.Y, 1/way.Z)
	if !node.box.Meets(maths.Ray{At: from, Dir: way}, inverse, 0,
		math.MaxFloat64) {
		return math.Inf(1)
	}
	best := math.Inf(1)
	for _, face := range node.open().faces {
		if far, _, met := meet(from, way, face); met {
			best = min(best, far)
		}
	}
	for _, kid := range node.kids {
		best = min(best, kid.first(from, way))
	}
	return best
}

// bridged is whether some other part fills the gap under a place, as a
// saddle, a foot or a skirt does.
func bridged(at, way maths.Vec, gap float64, guest, host *solid,
	parts []*solid) bool {
	half := at.Add(way.Scale(gap / 2))
	return slices.ContainsFunc(parts, func(other *solid) bool {
		return other != guest && other != host && holds(other.box, half) &&
			other.within(half)
	})
}

// finding is a face that does not fit: the tale of it, then what to do.
func (one *hanging) finding(guest, host string) sassess.Finding {
	side, sink := sideWords(one.facing), one.widest+sinkMore
	hint := fmt.Sprintf("A flat floor was once laid on a round hull. It "+
		"touched along the middle, and its corners hung in the air. The "+
		"same has happened here. To sink it, move %s %.2f m %s: its corners "+
		"are then under the skin of %s", guest, sink, wayWords(one.facing), host)
	if one.rise > one.thick {
		hint += fmt.Sprintf(", but the skin comes %.2f m up inside it, and the "+
			"part that touches is %.2f m thick. That put the hull through the "+
			"floor. What worked was to leave it where it was and cut", one.rise,
			one.thick)
	} else {
		hint += ". That is enough. If it must stay where it is, cut"
	}
	hint += fmt.Sprintf(" its %s to the curve of %s, or to put a saddle under "+
		"it: a body with a flat top, whose foot goes %.2f m into %s.", side,
		host, sinkMore, host)
	return sassess.Finding{Code: CodeFitmentGap,
		Severity: sassess.SeverityWarning, PartPath: guest,
		Region: regionOf(maths.NewBox(one.at, one.at)),
		Measurement: sassess.Measurement{Quantity: "gap", Unit: "m",
			Measured: one.widest, Limit: gapLeast},
		Message: one.trouble(guest, host),
		Hint:    hint}
}

// cornersWord counts square corners.
func cornersWord(count int) string {
	if count == 1 {
		return "1 square corner meets nothing,"
	}
	return fmt.Sprintf("%d square corners meet nothing,", count)
}

// placeWords is a place as a recipe has it.
func placeWords(p maths.Vec) string {
	return fmt.Sprintf("[%.2f, %.2f, %.2f]", p.X, p.Y, p.Z)
}

// sideWords names a face by the way it looks.
func sideWords(way maths.Vec) string { return sixWays(way, 0) }

// wayWords names a move by the way it goes.
func wayWords(way maths.Vec) string { return sixWays(way, 1) }

// sixWays is the word for the nearest of the six directions.
func sixWays(way maths.Vec, kind int) string {
	words := []struct {
		way  maths.Vec
		word [2]string
	}{
		{maths.V(0, -1, 0), [2]string{"underside", "down (-y)"}},
		{maths.V(0, 1, 0), [2]string{"top", "up (+y)"}},
		{maths.V(1, 0, 0), [2]string{"right side", "right (+x)"}},
		{maths.V(-1, 0, 0), [2]string{"left side", "left (-x)"}},
		{maths.V(0, 0, -1), [2]string{"front", "forward (-z)"}},
		{maths.V(0, 0, 1), [2]string{"back", "aft (+z)"}},
	}
	best := words[0]
	for _, one := range words[1:] {
		if one.way.Dot(way) > best.way.Dot(way) {
			best = one
		}
	}
	return best.word[kind]
}

// trouble says how a face fails to fit.
func (one *hanging) trouble(guest, host string) string {
	var where []string
	for i, p := range one.corners {
		where = append(where, fmt.Sprintf("%s, %.3f m of air",
			placeWords(p), one.gaps[i]))
	}
	return fmt.Sprintf("the flat %s of %s touches the curve of %s in some "+
		"places and hangs over air in others: %.0f%% of it is in the air, "+
		"and %s at %s", sideWords(one.facing), guest, host, 100*one.share,
		cornersWord(len(one.corners)), strings.Join(where, "; "))
}
