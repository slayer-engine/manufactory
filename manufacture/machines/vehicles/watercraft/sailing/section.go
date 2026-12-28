package sailing

import "math"

// A section is half of a slice across the hull, from the deck's edge down to the
// middle of her bottom. It is an oval whose two powers say how hard she turns at
// the bilge; the powers change along her as smoothly as she does. Where she has a
// keel the oval turns into it by a curve that has the slope and the bend of each
// where it meets them.

// fineness is how many places a section is cut in: round the oval, round the
// turn into the keel, and down the keel.
type fineness struct{ oval, turn, keel int }

// The two finenesses: one to add volumes up with, one to draw with.
var (
	coarse = fineness{40, 10, 14}
	fine   = fineness{200, 60, 80}
)

const (
	// ovalBlunt is the share of the half breadth over which the middle of the
	// bottom is rounded, so that a slack section has no crease down its keel.
	ovalBlunt = .10
	// fallMost brings the tumblehome's own curve to one at its fullest.
	fallMost = 6.75
	// keelLeast is the least a keel may stand out and be drawn, in metres.
	keelLeast = 1e-3
)

// Section is half a slice at a place along her, the deck's edge first.
func (hull *Hull) Section(along float64) []Point {
	return hull.section(along, fine)
}

// section is half a slice, cut so finely.
func (hull *Hull) section(along float64, cut fineness) []Point {
	bottom := hull.Bottom(along)
	half := hull.canoeCut(along, bottom, cut.oval)
	foot := bottom - hull.keel.under(hull, along)
	if bottom-foot < keelLeast {
		return half
	}
	return hull.keeled(half, along, bottom, foot, cut)
}

// Breadth is how far out her side is at a place along her and a height, or
// nought where she is not there.
func (hull *Hull) Breadth(along, up float64) float64 {
	half := hull.section(along, fine)
	for i := 1; i < len(half); i++ {
		high, low := half[i-1], half[i]
		if high.Up >= up && low.Up < up {
			return mixed(high.Out, low.Out, (high.Up-up)/(high.Up-low.Up))
		}
	}
	return 0
}

// canoe is the oval alone, finely cut.
func (hull *Hull) canoe(along, bottom float64) []Point {
	return hull.canoeCut(along, bottom, fine.oval)
}

// powers are the two of the oval at a place along her: across the bottom and up
// the side. They go from amidships to the ends' own in one easy step.
func (hull *Hull) powers(along float64) (across, up float64) {
	shape, hard := hull.class.Shape, hull.Of(Bilge)
	end, far := shape.Forward, hull.widest-hull.bow
	if along > hull.widest {
		end, far = shape.Aft, hull.stern-hull.widest
	}
	share := eased(math.Abs(along-hull.widest) / far)
	power := func(i int) float64 {
		return mixed(mixed(shape.Slack[i], shape.Hard[i], hard), end[i], share)
	}
	return power(0), power(1)
}

// canoeCut is the oval in so many pieces, the closer together the nearer they
// are to the deck, where an oval of a high power runs straight.
func (hull *Hull) canoeCut(along, bottom float64, many int) []Point {
	deck, sheer := hull.Deck(along), hull.Sheer(along)
	across, up := hull.powers(along)
	falls := hull.class.Shape.Tumblehome * hull.Of(Beam) / 2 *
		(deck / hull.wide) * (deck / hull.wide)
	blunt := math.Pow(ovalBlunt, across)
	whole := math.Pow(1+ovalBlunt*ovalBlunt, across/2) - blunt
	half := make([]Point, many+1)
	for i := range half {
		share := float64(i) / float64(many)
		sine, cosine := math.Sincos(math.Pi / 2 * share * share)
		down := math.Pow(sine*sine, 1/up)
		out := math.Pow(cosine*cosine*whole+blunt, 2/across) -
			ovalBlunt*ovalBlunt
		half[i] = Point{
			Out: deck*math.Sqrt(max(0, out)) +
				falls*fallMost*down*(1-down)*(1-down),
			Up: sheer - down*(sheer-bottom)}
	}
	half[many] = Point{0, bottom}
	return half
}

// keeled is a section with its keel: the oval as far as the turn, the turn, and
// the keel down to its foot.
func (hull *Hull) keeled(half []Point, along, bottom, foot float64,
	cut fineness) []Point {
	keel := &hull.keel
	deep := bottom - foot
	turn := min(keel.Fillet*deep, keel.FilletMost*hull.Of(Beam)/2)
	top := bottom - turn
	thick := func(up float64) float64 {
		return keel.thickness(along, up, bottom, foot)
	}
	start, slope, bend := meets(half, thick(top)+turn)
	made := make([]Point, 0, len(half)+cut.turn+cut.keel)
	for _, p := range half {
		if p.Out <= start.Out {
			break
		}
		made = append(made, p)
	}
	const small = .002 // metres: what the keel's slope is measured over
	ends := Point{thick(top), top}
	leans := unit(Point{thick(top-small) - thick(top+small), -2 * small})
	made = append(made, turned(start, slope, bend, ends, leans, cut.turn)...)
	for i := 1; i <= cut.keel; i++ {
		up := top - (top-foot)*math.Sin(math.Pi/2*float64(i)/
			float64(cut.keel))
		made = append(made, Point{thick(up), up})
	}
	made[len(made)-1] = Point{0, foot}
	return made
}

// unit is a way of length one.
func unit(way Point) Point {
	long := math.Hypot(way.Out, way.Up)
	return Point{way.Out / long, way.Up / long}
}

// meets is the place on an oval that is so far out, on its under side, with its
// way there and how it bends.
func meets(half []Point, out float64) (at, way Point, bend float64) {
	i := len(half) - 2
	for i > 2 && half[i-1].Out < out {
		i--
	}
	// half[i] is inside, or the last there is, and half[i-1] outside
	share := min(max((half[i-1].Out-out)/(half[i-1].Out-half[i].Out), 0), 1)
	at = Point{mixed(half[i-1].Out, half[i].Out, share),
		mixed(half[i-1].Up, half[i].Up, share)}
	way = unit(Point{half[i].Out - half[i-1].Out, half[i].Up - half[i-1].Up})
	corner := func(k int) float64 {
		k = min(max(k, 1), len(half)-2)
		return turning(half[k-1], half[k], half[k+1])
	}
	return at, way, mixed(corner(i-1), corner(i), share)
}

// turning is how a line bends at the middle one of three places: one over the
// radius of the circle through them, over nought to the left.
func turning(a, b, c Point) float64 {
	in, out := Point{b.Out - a.Out, b.Up - a.Up}, Point{c.Out - b.Out, c.Up - b.Up}
	cross := in.Out*out.Up - in.Up*out.Out
	sides := math.Hypot(in.Out, in.Up) * math.Hypot(out.Out, out.Up) *
		math.Hypot(c.Out-a.Out, c.Up-a.Up)
	if sides == 0 {
		return 0
	}
	return 2 * cross / sides
}

// turned is the curve from one place, way and bend to another place and way,
// where it is straight: the lowest polynomial that can be all of that.
func turned(from, way Point, bend float64, to, end Point, many int) []Point {
	long := math.Hypot(to.Out-from.Out, to.Up-from.Up)
	line := func(p0, v0, a0, p1, v1 float64) func(float64) float64 {
		gap := p1 - p0 - v0 - a0/2
		speed, force := v1-v0-a0, -a0
		third := 10*gap - 4*speed + force/2
		fourth := -15*gap + 7*speed - force
		fifth := 6*gap - 3*speed + force/2
		return func(t float64) float64 {
			return p0 + t*(v0+t*(a0/2+t*(third+t*(fourth+t*fifth))))
		}
	}
	push := bend * long * long
	out := line(from.Out, way.Out*long, -way.Up*push, to.Out, end.Out*long)
	up := line(from.Up, way.Up*long, way.Out*push, to.Up, end.Up*long)
	made := make([]Point, many+1)
	for i := range made {
		share := float64(i) / float64(many)
		made[i] = Point{out(share), up(share)}
	}
	return made
}
