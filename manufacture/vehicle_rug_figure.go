package manufacture

import (
	"fmt"
	"math"
)

// The figure of a medallion rug, in the manner of the workshop rugs of Persia:
// a lobed medallion with a pendant at each end, a quarter of it again in each
// corner of the field, a trellis of flowers between them, and round it all a
// border of flowers on a vine with a narrower one to each side. It is one
// quarter drawn four times over, as it is on a loom.

// vehicleMedallion is a rug's medallion, and how the rug is worn.
type vehicleMedallion struct {
	// Size is how much of the field the medallion takes up, across and along.
	Size [2]float64 `yaml:"size"`
	// Corner is how big the piece in each corner is, of the medallion.
	Corner float64 `yaml:"corner"`
	// Kilim is the flat woven band past the pile at each end, in metres.
	Kilim float64 `yaml:"kilim"`
	// Worn are the places feet have trodden, each [x, z, radius, share]: the
	// share of the pile that is gone in the middle of it.
	Worn [][4]float64 `yaml:"worn"`
}

// What each of a medallion rug's colours is for, in the order they are given.
const (
	rugField  = iota // the ground of the field
	rugBorder        // the ground of the border
	rugLine          // the pale lines, the kilim and the fringe
	rugHeart         // the ground of the medallion
	rugCorner        // the ground of the corners
	rugRose          // flowers
	rugGold          // flowers, and their hearts
	rugStem          // stems, and the cord along the sides
	rugColours
)

// The border's bands, each from the edge in, as shares of its width: a plain
// stripe, a line, a narrow band, a line, the vine, a line, a narrow band.
const (
	bandStripe = .05
	bandLine   = .08
	bandOuter  = .22
	bandIn     = .25
	bandVine   = .78
	bandOut    = .81
	bandInner  = .95
)

// The proportions of the figure, picked by eye from printed plates.
const (
	vinePitch   = .62  // from flower to flower, of the border's width
	vineFlower  = .215 // a flower's radius, of the same
	vineSwing   = .13  // how far the vine swings, of the same
	toothPitch  = .15  // of a narrow band's teeth, of the same
	flowerLobes = 8.   // petals to a flower
	lobeDeep    = .12  // how far a medallion's edge goes in between two lobes
	lobeRound   = .6   // how round a lobe is: one is a wave, less is fuller
	trellis     = .155 // metres from flower to flower in the field
	stemWide    = .55  // half a stem's width, in knots
)

// soundMedallion says what is wrong with a rug's medallion.
func (r vehicleRug) soundMedallion() error {
	made := *r.Medallion
	for _, share := range [...]float64{made.Size[0], made.Size[1]} {
		if !(share > .1 && share <= 1) {
			return fmt.Errorf("a rug's medallion is a tenth of its field to " +
				"all of it, across and along")
		}
	}
	if !(made.Corner >= 0 && made.Corner <= 1.2) ||
		!(made.Kilim >= 0 && made.Kilim < .2) {
		return fmt.Errorf("a rug's corners are up to 1.2 of its medallion, " +
			"and its kilim is under 0.2 m")
	}
	if len(r.Colours) != rugColours || !(r.Border > 0) {
		return fmt.Errorf("a medallion rug wants a border and %d colours: "+
			"field, border, line, medallion, corners, rose, gold, stem",
			rugColours)
	}
	for _, one := range made.Worn {
		if !(one[2] > 0) || !(one[3] >= 0 && one[3] <= .8) {
			return fmt.Errorf("a worn place is [x, z, radius, share], and at " +
				"most 0.8 of the pile is gone")
		}
	}
	return nil
}

// scallop is how far out a medallion's edge is at an angle, of its reach.
func scallop(angle, lobes float64) float64 {
	return 1 - lobeDeep +
		lobeDeep*math.Pow(math.Abs(math.Cos(lobes/2*angle)), lobeRound)
}

// blossom is the colour of a flower at a place from its middle, in shares of its
// radius, and whether the place is in it.
func blossom(x, z float64, petals int) (int, bool) {
	out := math.Hypot(x, z)
	lobe := .82 + .18*math.Cos(flowerLobes*math.Atan2(x, z))
	switch {
	case out > lobe:
		return 0, false
	case out > .80*lobe:
		return rugLine, true
	case out > .42*lobe:
		return petals, true
	case out > .26*lobe:
		return rugLine, true
	}
	return rugGold, true
}

// figured is the colour of the knot at a place.
func (r vehicleRug) figured(x, z, wide, long float64) int {
	x, z = math.Abs(x), math.Abs(z)
	if min(wide/2-x, long/2-z) < r.Border {
		return r.bordered(x, z, wide/2, long/2)
	}
	return r.fielded(x, z, wide/2-r.Border, long/2-r.Border)
}

// bordered is the border's colour: along is the way it runs at a place.
func (r vehicleRug) bordered(x, z, wide, long float64) int {
	edge, along, half := wide-x, z, long
	if long-z < edge {
		edge, along, half = long-z, x, wide
	}
	teeth := func(one, other int, low, high float64) int {
		share := (edge/r.Border - low) / (high - low)
		pitch := r.Border * toothPitch
		if math.Abs(along/pitch-math.Round(along/pitch))*2 < share {
			return one
		}
		return other
	}
	switch at := edge / r.Border; {
	case at < bandStripe:
		return rugStem
	case at < bandLine:
		return rugLine
	case at < bandOuter:
		return teeth(rugGold, rugRose, bandLine, bandOuter)
	case at < bandIn:
		return rugLine
	case at < bandVine:
		middle := r.Border * (bandIn + bandVine) / 2
		return r.vine(along, edge-middle, half-middle)
	case at < bandOut:
		return rugLine
	case at < bandInner:
		return teeth(rugCorner, rugStem, bandOut, bandInner)
	}
	return rugLine
}

// vine is the main band: flowers on a stem that swings between them, with one
// in each corner. Off is how far a place is from the band's middle.
func (r vehicleRug) vine(along, off, half float64) int {
	pitch := half / math.Max(1, math.Round(half/(r.Border*vinePitch)))
	which := math.Round(along / pitch)
	from := along - which*pitch
	petals := rugRose
	if math.Mod(math.Abs(which), 2) == 1 {
		petals = rugCorner
	}
	size := r.Border * vineFlower
	if colour, in := blossom(from/size, off/size, petals); in {
		return colour
	}
	swing := r.Border * vineSwing * math.Sin(math.Pi*along/pitch)
	if math.Abs(off-swing) < stemWide*r.Knot*1.3 {
		return rugStem
	}
	// a leaf at each swing, on the side the stem leaves empty
	leaf := math.Hypot((math.Abs(from)-pitch/2)/(.13*r.Border),
		(off+.8*swing)/(.075*r.Border))
	if leaf < 1 {
		return rugGold
	}
	return rugBorder
}

// fielded is the colour inside the border, wide and long being half the field.
func (r vehicleRug) fielded(x, z, wide, long float64) int {
	made := *r.Medallion
	reach := [2]float64{wide * made.Size[0], long * made.Size[1]}
	if colour, in := r.medallion(x, z, reach, rugHeart, rugField); in {
		return colour
	}
	if colour, in := r.pendant(x, z, reach); in {
		return colour
	}
	corner := [2]float64{reach[0] * made.Corner, reach[1] * made.Corner}
	if made.Corner > 0 {
		if colour, in := r.medallion(wide-x, long-z, corner, rugCorner,
			rugHeart); in {
			return colour
		}
	}
	return r.scattered(x, z)
}

// medallion is a lobed round with lines at its edge, a ring of flowers, and
// another round within. Reach is its half width and half length.
func (r vehicleRug) medallion(x, z float64, reach [2]float64, ground,
	within int) (int, bool) {
	const lobes, ring, inner = 16., .71, .46
	out, angle := math.Hypot(x/reach[0], z/reach[1]), math.Atan2(x/reach[0], z/reach[1])
	at := out / scallop(angle, lobes)
	switch {
	case at >= 1:
		return 0, false
	case at > .955:
		return rugLine, true
	case at > .91:
		return rugGold, true
	case at > .885:
		return rugStem, true
	}
	short := min(reach[0], reach[1])
	step := 2 * math.Pi / lobes
	near := math.Round(angle/step) * step
	sin, cos := math.Sincos(near)
	petals := rugRose
	if math.Mod(math.Abs(math.Round(angle/step)), 2) == 1 {
		petals = rugLine
	}
	size := .115 * short
	if colour, in := blossom((x-ring*reach[0]*sin)/size,
		(z-ring*reach[1]*cos)/size, petals); in {
		return colour, true
	}
	if math.Abs(out-ring)*short < stemWide*r.Knot {
		return rugStem, true
	}
	star := out / (inner * scallop(angle, lobes/2))
	switch {
	case star >= 1:
		return ground, true
	case star > .93:
		return rugLine, true
	case star > .85:
		return rugGold, true
	}
	heart := .24 * short
	if colour, in := blossom(x/heart, z/heart, rugRose); in {
		return colour, true
	}
	return within, true
}

// pendant is the small lobed piece that hangs from each end of the medallion,
// and the bud under it.
func (r vehicleRug) pendant(x, z float64, reach [2]float64) (int, bool) {
	const wide, tall, away, bud = .22, .15, 1.13, 1.33
	px, pz := x/(wide*reach[0]), (z-away*reach[1])/(tall*reach[1])
	at := math.Hypot(px, pz) / scallop(math.Atan2(px, pz), flowerLobes)
	switch {
	case at < .55:
		return rugRose, true
	case at < .82:
		return rugHeart, true
	case at < 1:
		return rugLine, true
	}
	if math.Abs(x)/(.07*reach[0])+math.Abs(z-bud*reach[1])/(.07*reach[1]) < 1 {
		return rugGold, true
	}
	return 0, false
}

// scattered is the ground of the field: small flowers on a slanting trellis of
// curled stems, with a leaf half way along each.
func (r vehicleRug) scattered(x, z float64) int {
	const size = .028 // metres, a small flower's radius
	// flowers stand where both of these are whole
	one, other := (x+z)/trellis, (x-z)/trellis
	i, j := math.Round(one), math.Round(other)
	fx := x - (i+j)/2*trellis
	fz := z - (i-j)/2*trellis
	petals := [...]int{rugCorner, rugLine, rugGold}[(int(i)%3+int(math.Abs(j))+3)%3]
	if colour, in := blossom(fx/size, fz/size, petals); in {
		return colour
	}
	for _, way := range [2][2]float64{{one, other}, {other, one}} {
		curl := .10 * math.Sin(2*math.Pi*way[1])
		off := math.Abs(way[0]-math.Round(way[0])-curl) * trellis / math.Sqrt2
		if off < stemWide*r.Knot {
			return rugStem
		}
		along := math.Abs(math.Abs(way[1]-math.Round(way[1])) - .5)
		if along < .09 && off < .013*(1-along/.09)+.004 {
			return rugStem
		}
	}
	return rugField
}
