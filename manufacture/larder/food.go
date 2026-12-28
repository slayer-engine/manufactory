package larder

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Bit is one row of what is in a vessel: so many pieces of one kind.
type Bit struct {
	// Kind is what a piece is: Kinds lists them. Nought is a lump.
	Kind string `yaml:"kind"`
	// Lay is how the pieces lie: Lays lists them. Nought is loose.
	Lay string `yaml:"lay"`
	// Count is how many there are in a jar of a third of a litre; a bigger or
	// a fuller one has more in proportion. Laid in a tin, piled in a crate,
	// racked or hung it is just so many.
	Count int `yaml:"count"`
	// Size is a piece in metres: across, long and thick.
	Size [3]float64 `yaml:"size"`
	// Bend is how far it is curved, and Rough how uneven its skin is. What
	// each means for a kind is the preserve guide's to say.
	Bend  float64 `yaml:"bend"`
	Rough float64 `yaml:"rough"`
	// Colour is its first colour; Second and Third are its kind's to use.
	Colour [3]float64  `yaml:"colour"`
	Second *[3]float64 `yaml:"second"`
	Third  *[3]float64 `yaml:"third"`
	// Stain is what has got on it, as red paste on a leaf, and Stained how
	// much of it is covered, from nought to one.
	Stain   [3]float64 `yaml:"stain"`
	Stained float64    `yaml:"stained"`
	// Lets is the share of light that comes through two millimetres of it:
	// a cherry glows, a walnut does not.
	Lets  [3]float64 `yaml:"lets"`
	Gloss *float64   `yaml:"gloss"`
	// Clear is an index of refraction, for a thing one sees through: air.
	Clear float64 `yaml:"clear"`
}

// piece is one piece as it is about to be made: half its size, what it was
// drawn with, and its number.
type piece struct {
	Bit
	half  maths.Vec
	drawn [3]float64
	seed  uint64
}

// kind is how a sort of piece is cut into a skin, and its shape.
type kind struct {
	rows, round int
	looped      bool
	shape       func(piece) Spot
}

// kinds are the sorts of piece. Their rows are enough that no flat shows in
// a jar that fills a picture.
var kinds = map[string]kind{
	"lump":   {20, 28, false, lump},
	"berry":  {44, 52, false, berry},
	"ball":   {28, 36, false, ball},
	"half":   {52, 48, false, half},
	"wedge":  {32, 44, false, wedge},
	"wheel":  {48, 72, false, wheel},
	"shred":  {26, 18, false, shred},
	"ring":   {72, 16, true, ring},
	"tube":   {24, 32, true, tube},
	"fillet": {96, 56, false, fillet},
	"belly":  {120, 60, false, belly},
	"roll":   {150, 24, false, roll},
	"chunk":  {48, 44, false, chunk},
	"fish":   {90, 44, false, fish},
	"leaf":   {120, 112, false, leafAlone},
	"flake":  {8, 10, false, lump},
	"bubble": {14, 20, false, ball},
	// what is not kept in glass; a sausage has a row to each side of a tie
	"ham":    {80, 64, false, ham},
	"flitch": {60, 72, false, flitch},
	"salami": {20 * salamiTies, 28, false, salami},
	"egg":    {24, 30, false, egg},
	"bulb":   {30, 32, false, bulb},
}

// cut is how finely a row's pieces are cut. A mustard seed is a ball as a
// plum is, and needs fewer flats for its outline to be as near a round one:
// within three hundredths of a millimetre.
func (bit Bit) cut() kind {
	const miss, fewest = .00003, 14
	made := kinds[bit.kind()]
	if bit.kind() != "ball" {
		return made
	}
	radius := max(bit.Size[0], bit.Size[1], bit.Size[2]) / 2
	round := int(math.Ceil(math.Pi * math.Sqrt(radius/(2*miss))))
	round = min(max(round, fewest), made.round)
	made.rows = made.rows * round / made.round
	made.round = round
	return made
}

// Kinds are the names of the sorts of piece.
func Kinds() []string { return slices.Sorted(maps.Keys(kinds)) }

// Check says what is wrong with a row.
func (bit Bit) Check() error {
	if _, known := kinds[bit.kind()]; !known {
		return fmt.Errorf("%w: a bit's kind %q is not one of %s", ErrLarder,
			bit.Kind, strings.Join(Kinds(), ", "))
	}
	if _, known := lays[bit.lay()]; !known {
		return fmt.Errorf("%w: a bit's lay %q is not one of %s", ErrLarder,
			bit.Lay, strings.Join(Lays(), ", "))
	}
	if (bit.kind() == "leaf") != (bit.lay() == "folded") {
		return fmt.Errorf("%w: a leaf lies folded, and nothing else does",
			ErrLarder)
	}
	const most = 600
	if bit.Count < 1 || bit.Count > most || !(min(bit.Size[0], bit.Size[1],
		bit.Size[2]) > 0) || !(max(bit.Size[0], bit.Size[1],
		bit.Size[2]) < 1) {
		return fmt.Errorf("%w: a row of bits is 1 to %d of a size [across, "+
			"long, thick] in metres", ErrLarder, most)
	}
	return bit.checkLight()
}

// checkLight refuses light that would be more than fell on it.
func (bit Bit) checkLight() error {
	for channel, let := range bit.Lets {
		if !(let >= 0 && let < 1) || !(bit.Colour[channel] >= 0 &&
			bit.Colour[channel] <= 1) {
			return fmt.Errorf("%w: a bit's colour and lets are shares from "+
				"nought to one", ErrLarder)
		}
	}
	if !(bit.Stained >= 0 && bit.Stained <= 1) || bit.Clear != 0 &&
		!(bit.Clear > 1 && bit.Clear < 2) {
		return fmt.Errorf("%w: stained is a share, and clear an index of "+
			"refraction from 1 to 2", ErrLarder)
	}
	return nil
}

// kind is the row's sort of piece.
func (bit Bit) kind() string {
	if bit.Kind == "" {
		return "lump"
	}
	return bit.Kind
}

// lay is how the row lies.
func (bit Bit) lay() string {
	if bit.Lay == "" {
		return "loose"
	}
	return bit.Lay
}

// one is the row's piece of a number, no two quite of a size.
func (bit Bit) one(seed uint64, number int) (piece, *chance) {
	drawn := &chance{seed: seed, of: int64(number)}
	const least, more = .44, .12 // half of it, give or take an eighth
	grown := least + more*drawn.next()
	made := piece{Bit: bit, seed: seed + uint64(number)*31,
		half: maths.V(bit.Size[0], bit.Size[1], bit.Size[2]).Scale(grown)}
	for i := range made.drawn {
		made.drawn[i] = drawn.either()
	}
	return made, drawn
}

// globe is a place on a ball of radius one: v from its foot to its top.
func globe(u, v float64) maths.Vec {
	up, across := math.Sincos(math.Pi * (v - .5))
	sine, cosine := math.Sincos(fullTurn * u)
	return maths.V(across*cosine, up, across*sine)
}

// squarer bends a share toward a square's: under one is squarer, over one is
// more pinched.
func squarer(share, power float64) float64 {
	return math.Copysign(math.Pow(math.Abs(share), power), share)
}

// uneven is slow noise over a ball, for a skin that is not quite smooth.
func uneven(seed uint64, at maths.Vec, fine float64) float64 {
	return noise.Fractal(seed, at.X*fine, at.Y*fine, at.Z*fine, 3)
}

// sized is a place of radius one at a piece's size.
func (one piece) sized(at maths.Vec) maths.Vec {
	return maths.V(at.X*one.half.X, at.Y*one.half.Y, at.Z*one.half.Z)
}

// lump is a cut piece: squarer than a ball, and bent across.
func lump(one piece) Spot {
	const square, fine = .72, 2.6
	return func(u, v float64) maths.Vec {
		at := globe(u, v)
		grown := 1 + one.Rough*uneven(one.seed, at, fine)
		x := squarer(at.X, square)
		p := one.sized(maths.V(x, squarer(at.Y, square),
			squarer(at.Z, square))).Scale(grown)
		p.Z += one.Bend * one.half.X * (x*x - .4)
		return p
	}
}

// ball is a cherry, an onion or a peppercorn. Bend is how deep the dimple is
// where its stalk was.
func ball(one piece) Spot {
	const wide, fine = .11, 1.8
	return func(u, v float64) maths.Vec {
		at := globe(u, v)
		dimple := one.Bend * math.Exp(-(1-at.Y)*(1-at.Y)/(wide*wide))
		return one.sized(at).Scale(1 - dimple +
			one.Rough*uneven(one.seed, at, fine))
	}
}

// berry is a blackberry: a ball of drupelets. Rough is how far they stand.
func berry(one piece) Spot {
	const each, drop = 3.3, .60
	return func(u, v float64) maths.Vec {
		at := globe(u, v)
		found := noise.Cellular(one.seed, at.X*each, at.Y*each, at.Z*each)
		share := min(found.First/drop, 1)
		return one.sized(at).Scale(1 - one.Rough +
			one.Rough*math.Sqrt(1-share*share))
	}
}

// half is half an apricot: a dome toward plus z, and the cut face behind it
// with the hollow the stone left. Bend is how deep that is.
func half(one piece) Spot {
	const rim, past, hollow = .55, 1.65, .46
	return func(u, v float64) maths.Vec {
		sine, cosine := math.Sincos(fullTurn * u)
		var out, up float64
		if v < rim {
			out, up = math.Sincos(v / rim * past)
		} else {
			left := (1 - v) / (1 - rim)
			out = left * math.Sin(past)
			up = math.Cos(past)
			if near := out / hollow; near < 1 {
				up += one.Bend * (1 - near*near) * (1 + one.Rough*
					uneven(one.seed, maths.V(cosine*near, sine*near, 0), 4))
			}
		}
		return one.sized(maths.V(out*cosine, out*sine, up-.4))
	}
}

// wedge is a slice out of a round fruit: skin outside, two cut sides, and the
// core cut away.
func wedge(one piece) Spot {
	const wide, core, middle = .42, .30, .66
	return func(u, v float64) maths.Vec {
		up, across := math.Sincos(math.Pi * (v - .5))
		across = math.Sqrt(across)
		out, side := 1.0, 4*u-1
		if u >= .5 {
			back := 2 * (u - .5)
			out = core + (1-core)*math.Abs(1-2*back)
			side = 1.0
			if back >= .5 {
				side = -1
			}
		}
		sine, cosine := math.Sincos(side * wide)
		grown := 1 + one.Rough*uneven(one.seed, maths.V(side, up, out), 2.2)
		return one.sized(maths.V(out*across*sine/math.Sin(wide), up,
			2*(out*across*cosine-middle))).Scale(grown)
	}
}

// drum is a disc's edge from the middle of one face, over the rim, to the
// middle of the other: how far out, how high, both of one, and whether it is
// on a face.
func drum(v, corner float64) (out, up float64, face bool) {
	const cut, turn = .56, .74 // where the face ends and the rim starts
	near := 2 * min(v, 1-v)
	hand := -1.0
	if v > .5 {
		hand = 1
	}
	switch {
	case near < cut:
		return near / cut * (1 - corner), hand, true
	case near < turn:
		sine, cosine := math.Sincos(math.Pi / 2 * (near - cut) / (turn - cut))
		return 1 - corner + corner*sine, hand * (1 - corner*(1-cosine)), false
	}
	return 1, hand * (1 - corner) * (1 - near) / (1 - turn), false
}

// wheel is a slice across a citrus fruit, its faces along z, the flesh a
// little sunk between the walls.
func wheel(one piece) Spot {
	const corner, sunk = .12, .5
	return func(u, v float64) maths.Vec {
		out, up, face := drum(v, corner)
		sine, cosine := math.Sincos(fullTurn * u)
		if face {
			up *= 1 - sunk*one.Rough*pulp(u, out)
		}
		bow := one.Bend * one.half.X * (cosine*cosine*out*out - .3)
		p := one.sized(maths.V(out*cosine, out*sine, up))
		p.Z += bow
		return p
	}
}

// pulp is how much of a citrus slice's flesh is at a place, and how little of
// its walls: nine cells, a pith and a middle.
func pulp(u, out float64) float64 {
	const cells, wall, middle, pith = 9, .10, .10, .86
	along := math.Abs(math.Mod(u*cells, 1) - .5) // a half is a wall
	side := maths.Smooth(0, wall, (.5-along)*(.3+out))
	return side * maths.Smooth(middle, middle+.06, out) *
		(1 - maths.Smooth(pith-.04, pith, out))
}

// shred is a strip of peel, or a stick: square at its edges, bent along its
// length, and turned a little.
func shred(one piece) Spot {
	const square, side, turned = .5, .35, .7
	return func(u, v float64) maths.Vec {
		at := globe(u, v)
		p := one.sized(maths.V(squarer(at.X, square), squarer(at.Y, square),
			squarer(at.Z, square)))
		p = p.Scale(1 + one.Rough*uneven(one.seed, at, 3))
		along := p.Y / one.half.Y
		sine, cosine := math.Sincos(turned * one.Bend * one.drawn[0] * along)
		p.X, p.Z = p.X*cosine-p.Z*sine, p.X*sine+p.Z*cosine
		p.X += side * one.Bend * one.drawn[1] * one.half.Y *
			math.Sin(2*along)
		return curled(p, one.Bend, one.half.Y)
	}
}

// curled bends a piece that lies along y through an angle, toward minus z,
// without making it longer.
func curled(at maths.Vec, angle, long float64) maths.Vec {
	const least = 1e-6
	if math.Abs(angle) < least {
		return at
	}
	radius := 2 * long / angle
	sine, cosine := math.Sincos(at.Y / radius)
	return maths.V(at.X, (radius+at.Z)*sine, (radius+at.Z)*cosine-radius)
}

// ring is a ring of onion, its hole along y.
func ring(one piece) Spot {
	return func(u, v float64) maths.Vec {
		up, off := math.Sincos(fullTurn * u)
		sine, cosine := math.Sincos(fullTurn * v)
		way := maths.V(cosine, 0, sine)
		out := one.half.X*(1+one.Rough*uneven(one.seed, way, 1.3)) -
			one.half.Z + one.half.Z*off
		return maths.V(out*cosine, one.half.Y*up*
			(1+one.Rough*uneven(one.seed+1, way, 1.7)), out*sine)
	}
}

// tube is a cut of scallion: hollow, along y, its ends cut at a slant. Bend is
// how steep the cut is.
func tube(one piece) Spot {
	const square = .3
	return func(u, v float64) maths.Vec {
		up, off := math.Sincos(fullTurn * v)
		sine, cosine := math.Sincos(fullTurn * u)
		out := one.half.X - one.half.Z + one.half.Z*squarer(off, square)
		round := 1 + one.Rough*uneven(one.seed, maths.V(cosine, 0, sine), 1.2)
		return maths.V(out*cosine*round, one.half.Y*squarer(up, square)+
			one.Bend*out*cosine, out*sine/round)
	}
}
