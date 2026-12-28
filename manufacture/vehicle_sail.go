package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A sail is cloth held at its corners and filled with wind. It is written by
// its corners, where they are on the boat, and by the numbers a sailmaker
// uses: how deep, how twisted, how far the leech stands out.
//
// A place on it is a share of the way aft from the luff, and a share of the
// way up from the foot. Both skins, every seam, patch, batten and letter are
// laid on that one surface, so nothing can come adrift from it.

// vehicleSail is a sail's corners and its shape, in metres.
type vehicleSail struct {
	// Tack, Clew and Head are its corners. Peak is the after end of the
	// head, where there is one: a square top, or a jib with a cut-off clew.
	Tack [3]float64  `yaml:"tack"`
	Clew [3]float64  `yaml:"clew"`
	Head [3]float64  `yaml:"head"`
	Peak *[3]float64 `yaml:"peak,omitempty"`
	// Lee is the side it blows out to: port, starboard or ahead.
	Lee string `yaml:"lee"`
	// Draft is how deep it is at the foot, halfway up and at the head, as
	// shares of its width there; DraftAt is where, from the luff.
	Draft   [3]float64 `yaml:"draft"`
	DraftAt float64    `yaml:"draft-at,omitempty"`
	// TwistDeg is how far the upper leech falls off to leeward.
	TwistDeg float64 `yaml:"twist-deg,omitempty"`
	// Sag is how far the stay it is set on bows to leeward.
	Sag float64 `yaml:"sag,omitempty"`
	// Roach is how far the leech stands out past a straight line, and
	// under nought is hollow. FootRound is how far the foot hangs down.
	Roach     float64 `yaml:"roach,omitempty"`
	FootRound float64 `yaml:"foot-round,omitempty"`
	// Cut is cross, mitre or moulded; Panel is how wide a cloth is, and
	// SquareTo the edge the cloths run square to, leech or head.
	Cut      string  `yaml:"cut"`
	Panel    float64 `yaml:"panel,omitempty"`
	SquareTo string  `yaml:"square-to,omitempty"`
	// Yarns is how many lines of fibre leave each corner of a moulded one.
	Yarns   int          `yaml:"yarns,omitempty"`
	Battens []sailBatten `yaml:"battens,omitempty"`
	Marks   []sailMark   `yaml:"marks,omitempty"`
	// Slides is how far apart the luff is held; Rope is the radius of the
	// rope sewn round the luff and foot; Board is how tall the headboard is.
	Slides float64 `yaml:"slides,omitempty"`
	Rope   float64 `yaml:"rope,omitempty"`
	Board  float64 `yaml:"board,omitempty"`
	// Patch is how far the doubled cloth reaches from each corner.
	Patch float64 `yaml:"patch,omitempty"`
	// Cloth is its colour, as linear light. Lit is the share of that it
	// gives off itself, for sun coming through from behind: the graphics
	// card draws no light through a sheet.
	Cloth [3]float64 `yaml:"cloth"`
	Lit   float64    `yaml:"lit,omitempty"`
	// Flown makes it a spinnaker, set on no spar and no stay.
	Flown *vehicleFlown `yaml:"flown,omitempty"`
}

// sailWays are the sides a sail may blow out to.
var sailWays = map[string]maths.Vec{"port": maths.V(-1, 0, 0),
	"starboard": maths.V(1, 0, 0), "ahead": maths.V(0, 0, -1)}

// sailBatten is a batten: how far up the leech, and how long. A length of
// nought runs right across to the luff.
type sailBatten struct {
	Up   float64 `yaml:"up"`
	Long float64 `yaml:"long,omitempty"`
}

// sailMark is a word sewn on both sides, reading right from each: the middle
// of it, as shares aft and up, how tall a capital is, and its colour.
type sailMark struct {
	Words  string     `yaml:"words"`
	At     [2]float64 `yaml:"at"`
	High   float64    `yaml:"high"`
	Colour [3]float64 `yaml:"colour"`
}

// How a sail is cut and how it lies.
const (
	sailLeast   = .2   // metres: no side of a sail is shorter
	sailPoint   = .002 // the width of a head that comes to a point, of the foot
	sailDeepest = .3   // the deepest draft, of the width
	sailDraftAt = .42  // where the draft is when it is not said
	sailTwisted = 60   // the most twist, in degrees
	sailWild    = .25  // the most roach or foot round, of the side it is on
	sailCloth   = .9   // metres: a cloth's width when it is not said
	sailSquare  = .05  // a sail nearer than this to edge on has no lee side
	sailThick   = .002 // metres
	sailPuff    = .0045
	// How far the luff scallops between two slides, and how far aft that
	// reaches, in metres. Twice this throws a shadow like bites out of the
	// cloth where the sun comes along it.
	sailPucker   = .005
	sailGather   = .35
	sailCrease   = .004 // the height of the creases out of a corner
	sailCreases  = 14   // how closely they come, in radians to a radian
	sailCreased  = 2.2  // metres: how far they reach
	sailStep     = 1e-4 // the share a slope is measured over
	sailHalvings = 34   // how often a seam's place is halved to find it
	sailMargin   = .2   // metres round it, for its rope and slides
)

// sailShape is a sail ready to be asked where its cloth is.
type sailShape struct {
	vehicleSail
	tack, clew, head, peak maths.Vec
	// along, up and lee are the sail's own flat: aft from the luff, up the
	// luff, and square out of it to leeward.
	along, up, lee maths.Vec
	tall           float64
	// field is the way a seam's number counts, and mitre how far up the
	// luff a mitre seam from the clew meets it.
	field [2]float64
	mitre float64
}

// checkSail refuses a sail that could not be cut or set, and gives its box.
func (spec vehiclePartSpec) checkSail() (maths.Box, error) {
	if spec.Sail == nil || spec.Mirror {
		return maths.Box{}, fmt.Errorf("a sail requires its sail, with tack, " +
			"clew and head, and has no mirror: write each one out")
	}
	if spec.Sail.Flown != nil {
		made, err := spec.Sail.flies()
		if err != nil {
			return maths.Box{}, err
		}
		return made.box(), nil
	}
	made, err := spec.Sail.shape()
	if err != nil {
		return maths.Box{}, err
	}
	const across, up = 12, 40
	first := made.at(0, 0)
	box := maths.NewBox(first, first)
	for i := range across + 1 {
		for j := range up + 1 {
			p := made.at(float64(i)/across, float64(j)/up)
			box = enclosing(box, maths.NewBox(p, p))
		}
		low := made.at(float64(i)/across, made.foot(float64(i)/across))
		box = enclosing(box, maths.NewBox(low, low))
	}
	margin := maths.V(sailMargin, sailMargin, sailMargin)
	return maths.NewBox(box.Min.Sub(margin), box.Max.Add(margin)), nil
}

// checkNumbers refuses a sail by its numbers alone.
func (sail vehicleSail) checkNumbers() error {
	for _, corner := range [][3]float64{sail.Tack, sail.Clew, sail.Head} {
		if !vehicleValues(corner[:], 10000) {
			return fmt.Errorf("a sail's corners are in metres")
		}
	}
	for i, deep := range sail.Draft {
		if !(deep >= 0 && deep <= sailDeepest) {
			return fmt.Errorf("a sail %g of its width deep: draft is three "+
				"shares, foot, middle and head, and number %d is not from 0 "+
				"to %g", deep, i+1, sailDeepest)
		}
	}
	switch {
	case sail.DraftAt != 0 && !(sail.DraftAt >= .25 && sail.DraftAt <= .5):
		return fmt.Errorf("draft-at is a share of the way aft, .25 to .5")
	case !(math.Abs(sail.TwistDeg) <= sailTwisted):
		return fmt.Errorf("twist-deg is not over %d", sailTwisted)
	case sail.Cut != "cross" && sail.Cut != "mitre" && sail.Cut != "moulded":
		return fmt.Errorf("a sail's cut is cross, mitre or moulded: %q",
			sail.Cut)
	case sail.SquareTo != "" && sail.SquareTo != "leech" &&
		sail.SquareTo != "head":
		return fmt.Errorf("square-to is leech or head: %q", sail.SquareTo)
	case sail.Yarns < 0 || sail.Yarns > 64 ||
		sail.Yarns > 0 && sail.Cut != "moulded":
		return fmt.Errorf("yarns are for a moulded sail, up to 64")
	case !(sail.Lit >= 0 && sail.Lit <= 1):
		return fmt.Errorf("lit is a share, 0 to 1")
	}
	return sail.checkSewn()
}

// checkSewn refuses what is sewn to a sail where it would not lie on it.
func (sail vehicleSail) checkSewn() error {
	for _, size := range []float64{sail.Slides, sail.Rope, sail.Board,
		sail.Patch, sail.Panel} {
		if !vehicleValues([]float64{size}, 10000) || size < 0 {
			return fmt.Errorf("slides, rope, board, patch and panel are " +
				"metres, not under nought")
		}
	}
	for _, batten := range sail.Battens {
		if !(batten.Up > 0 && batten.Up < 1 && batten.Long >= 0) {
			return fmt.Errorf("a batten is up the leech by a share from 0 to 1")
		}
	}
	for _, mark := range sail.Marks {
		if mark.Words == "" || !vehicleDims(mark.High) ||
			!(mark.At[0] > 0 && mark.At[0] < 1 &&
				mark.At[1] > 0 && mark.At[1] < 1) {
			return fmt.Errorf("a mark needs words, a height, and at, the " +
				"shares aft and up of its middle")
		}
	}
	return nil
}

// shape works out a sail's flat from its corners.
func (sail vehicleSail) shape() (sailShape, error) {
	if err := sail.checkNumbers(); err != nil {
		return sailShape{}, err
	}
	made := sailShape{vehicleSail: sail, tack: vehicleVec(sail.Tack),
		clew: vehicleVec(sail.Clew), head: vehicleVec(sail.Head)}
	foot, luff := made.clew.Sub(made.tack), made.head.Sub(made.tack)
	made.tall = luff.Len()
	if made.tall < sailLeast || foot.Len() < sailLeast ||
		foot.Unit().Cross(luff.Unit()).Len() < sailLeast {
		return sailShape{}, fmt.Errorf("a sail's tack, clew and head stand " +
			"in one line, or on each other")
	}
	made.up = luff.Unit()
	made.along = foot.Sub(made.up.Scale(foot.Dot(made.up))).Unit()
	made.peak = made.head.Add(made.along.Scale(sailPoint * foot.Len()))
	if sail.Peak != nil {
		made.peak = vehicleVec(*sail.Peak)
	}
	if made.peak.Sub(made.head).Dot(made.along) <= 0 {
		return sailShape{}, fmt.Errorf("a sail's peak is aft of its head")
	}
	made.lee = made.along.Cross(made.up)
	return made, made.settle()
}

// settle turns the lee side the way it was asked for, fills in what was not
// said, and finds the way its seams count.
func (made *sailShape) settle() error {
	way, known := sailWays[made.Lee]
	if !known {
		return fmt.Errorf("a sail's lee is port, starboard or ahead: %q",
			made.Lee)
	}
	toward := made.lee.Dot(way)
	if math.Abs(toward) < sailSquare {
		return fmt.Errorf("a sail set edge on to its lee side, %s", made.Lee)
	}
	if toward < 0 {
		made.lee = made.lee.Neg()
	}
	if made.DraftAt == 0 {
		made.DraftAt = sailDraftAt
	}
	if made.Panel == 0 {
		made.Panel = sailCloth
	}
	if math.Abs(made.Roach) > sailWild*made.wide(0) ||
		math.Abs(made.FootRound) > sailWild*made.wide(0) {
		return fmt.Errorf("roach and foot-round are not over %g of the foot",
			sailWild)
	}
	clew, peak := made.flatOf(made.clew), made.flatOf(made.peak)
	from, to := clew, peak
	if made.SquareTo == "head" {
		from, to = peak, made.flatOf(made.head)
	}
	long := math.Hypot(to[0]-from[0], to[1]-from[1])
	made.field = [2]float64{(to[0] - from[0]) / long, (to[1] - from[1]) / long}
	made.mitre = made.bisected(clew, peak)
	return nil
}

// bisected is how far up the luff a seam that halves the clew's angle
// comes, as a share.
func (made sailShape) bisected(clew, peak [2]float64) float64 {
	foot := math.Atan2(-clew[1], -clew[0])
	leech := math.Atan2(peak[1]-clew[1], peak[0]-clew[0])
	if foot < 0 {
		foot += 2 * math.Pi
	}
	way := (foot + leech) / 2
	up := clew[1] - clew[0]*math.Tan(way)
	return min(max(up/made.tall, .12), .7)
}

// flatOf is where a place in the boat is on the sail's flat.
func (made sailShape) flatOf(p maths.Vec) [2]float64 {
	from := p.Sub(made.tack)
	return [2]float64{from.Dot(made.along), from.Dot(made.up)}
}

// wide is how far it is from luff to leech, so far up, on the flat.
func (made sailShape) wide(v float64) float64 {
	foot, head := made.flatOf(made.clew)[0], made.flatOf(made.peak)[0]
	return foot + (head-foot)*v
}

// high is how far it is from foot to head, so far aft, on the flat.
func (made sailShape) high(s float64) float64 {
	foot, head := made.flatOf(made.clew)[1], made.flatOf(made.peak)[1]
	return made.tall + s*(head-foot-made.tall)
}

// leech is how far aft the cloth goes at a height: one, and its roach. The
// round is fullest a little over halfway.
func (made sailShape) leech(v float64) float64 {
	v = min(max(v, 0), 1)
	return 1 + made.Roach*4*v*(1-v)*(.8+.4*v)/made.wide(v)
}

// foot is the lowest the cloth goes, so far aft: nought, and under it where
// the foot is round.
func (made sailShape) foot(s float64) float64 {
	s = min(max(s, 0), 1)
	return -made.FootRound * 4 * s * (1 - s) / made.high(s)
}

// flat is a place on the cloth laid flat, in metres aft and up.
func (made sailShape) flat(s, v float64) [2]float64 {
	u := s * made.leech(v)
	clew, peak := made.flatOf(made.clew), made.flatOf(made.peak)
	low := [2]float64{u * clew[0], u * clew[1]}
	high := [2]float64{u * peak[0], made.tall + u*(peak[1]-made.tall)}
	return [2]float64{low[0] + (high[0]-low[0])*v, low[1] + (high[1]-low[1])*v}
}

// unflat is the place on the cloth of a place on the flat, by steps that
// each take out what is left. A place a little off the cloth stays a little
// off it: brought back to the edge, two places would be one, and the patch
// they are corners of would fold.
func (made sailShape) unflat(p [2]float64) (s, v float64) {
	const loose = .05
	v = min(max(p[1]/made.tall, 0), 1)
	for range sailHalvings {
		s = p[0] / (made.wide(v) * made.leech(v))
		s = min(max(s, -loose), 1+loose)
		v += (p[1] - made.flat(s, v)[1]) / made.high(s)
		v = min(max(v, made.foot(s)-loose), 1)
	}
	return s, v
}

// deep is the draft at a height, through the three that were given.
func (made sailShape) deep(v float64) float64 {
	v = min(max(v, 0), 1)
	low, middle, high := made.Draft[0], made.Draft[1], made.Draft[2]
	return low*(1-v)*(1-2*v) + middle*4*v*(1-v) + high*v*(2*v-1)
}

// belly is the shape of one chord, from nought at the luff to one where it
// is deepest and nought at the leech, which it leaves flat.
func (made sailShape) belly(u float64) float64 {
	if u <= 0 || u >= 1 {
		return 0
	}
	after := (1 - made.DraftAt) / made.DraftAt
	curve := func(u float64) float64 { return u * math.Pow(1-u, after) }
	return curve(u) / curve(made.DraftAt)
}

// turned is how far a chord has twisted at a height, in radians. One with a
// peak has its twist from where its peak is, and may only fall off between.
func (made sailShape) turned(v float64) float64 {
	v = min(max(v, 0), 1)
	share := math.Pow(v, 1.2)
	if made.vehicleSail.Peak != nil {
		share = math.Sin(math.Pi * v)
	}
	return made.TwistDeg * maths.Degree * share
}

// at is where the cloth is.
func (made sailShape) at(s, v float64) maths.Vec {
	u := s * made.leech(v)
	low := made.tack.Add(made.clew.Sub(made.tack).Scale(u))
	high := made.head.Add(made.peak.Sub(made.head).Scale(u))
	place := low.Add(high.Sub(low).Scale(v))
	wide := made.wide(v)
	sine, cosine := math.Sincos(made.turned(v))
	place = place.Add(made.along.Scale(u * wide * (cosine - 1))).
		Add(made.lee.Scale(u * wide * sine))
	out := made.lee.Scale(cosine).Sub(made.along.Scale(sine))
	bowed := made.Sag * 4 * v * (1 - v) * (1 - min(u, 1))
	// the belly goes right out to the edge of the cloth, roach and all. It
	// bends sharply where it ends, and must not do that inside the leech
	return place.Add(out.Scale(made.deep(v)*wide*made.belly(s) + bowed +
		made.fretted(s, v)))
}

// fretted is the small unevenness of sewn cloth: each panel a little full
// between its seams, the luff scalloped between its slides, and creases out
// of the corners that carry the load.
func (made sailShape) fretted(s, v float64) float64 {
	if made.Cut == "moulded" {
		return 0
	}
	p := made.flat(s, v)
	number := made.seamed(s, v)
	off := made.Panel * sailPuff *
		math.Abs(math.Sin(math.Pi*(number-math.Floor(number))))
	if made.Cut == "mitre" {
		// the cloths either side do not match, so both lie flat at the seam
		off *= min(1, math.Abs(v-made.mitred(s))*made.high(s)/sailGather)
	}
	if made.Slides > 0 {
		off += sailPucker * (.5 + .5*math.Cos(2*math.Pi*p[1]/made.Slides)) *
			math.Exp(-math.Abs(p[0])/sailGather)
	}
	for _, corner := range [][2]float64{{0, 0}, made.flatOf(made.clew)} {
		off += rucked(p[0]-corner[0], p[1]-corner[1], sailCrease, sailCreased)
	}
	return off
}

// rucked is how far the creases out of a corner lift the cloth at a place
// so far from it. There are none right at the corner, where they would be
// too fine to lie on.
func rucked(x, y, high, reach float64) float64 {
	far, turn := math.Hypot(x, y)/reach, math.Atan2(y, x)
	return high * math.Sin(sailCreases*turn+3*math.Sin(4*turn)) *
		4 * far * far * math.Exp(2-4*far)
}

// mitred is the height of the mitre seam, so far aft.
func (made sailShape) mitred(s float64) float64 {
	return made.mitre * (1 - s)
}

// seamed is a place's number among the cloths: a whole number at each seam.
func (made sailShape) seamed(s, v float64) float64 {
	p, clew := made.flat(s, v), made.flatOf(made.clew)
	if made.Cut == "mitre" && v < made.mitred(s) {
		long := math.Hypot(clew[0], clew[1])
		return (clew[0]*(clew[0]-p[0]) + clew[1]*(clew[1]-p[1])) /
			(long * made.Panel)
	}
	return ((p[0]-clew[0])*made.field[0] + (p[1]-clew[1])*made.field[1]) /
		made.Panel
}

// facing is the way out of the lee side at a place.
func (made sailShape) facing(s, v float64) maths.Vec {
	s = min(max(s, sailStep), 1-sailStep)
	v = min(v, 1-sailStep)
	aft := made.at(s+sailStep, v).Sub(made.at(s-sailStep, v))
	up := made.at(s, v+sailStep).Sub(made.at(s, v-sailStep))
	out := aft.Unit().Cross(up.Unit())
	if out.Dot(made.lee) < 0 {
		out = out.Neg()
	}
	return out.Unit()
}
