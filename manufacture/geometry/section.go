package geometry

import "math"

// Section is the shape of a body's cross-section, inside the width and
// the height it is given. Each of Top, Bottom and Side is one scale: 1 is
// a sharp edge, 2 is round, and 4 and more is flat, with the turn pushed
// out to the shoulders.
type Section struct {
	Top, Bottom, Side float64
	// Waist is how high the widest place is, from the keel, nought, to
	// the deck, one.
	Waist float64
}

// Oval is the section that is an ellipse.
var Oval = Section{Top: 2, Bottom: 2, Side: 2, Waist: .5}

// Between is the section a share of the way from one to another.
func (one Section) Between(other Section, share float64) Section {
	mix := func(a, b float64) float64 { return a + (b-a)*share }
	return Section{Top: mix(one.Top, other.Top),
		Bottom: mix(one.Bottom, other.Bottom),
		Side:   mix(one.Side, other.Side), Waist: mix(one.Waist, other.Waist)}
}

// quarterSteps is how finely a quarter is walked to place its corners.
const quarterSteps = 512 // picked: far past the corners asked of it

// Ring is the section's places, a multiple of four, counted from the
// starboard waist over the deck to port and back under the keel. Each is
// across, from -1 to 1, and up, from 0 at the keel to 1 at the deck. The
// waists, the deck and the keel are always places, so an edge there is
// an edge of the skin.
func (one Section) Ring(places int) [][2]float64 {
	quarter := places / 4
	top, bottom := walk(one.Top, one.Side, quarter),
		walk(one.Bottom, one.Side, quarter)
	ring := make([][2]float64, 0, 4*quarter)
	add := func(across, up float64, over bool) {
		if over {
			up = one.Waist + (1-one.Waist)*up
		} else {
			up = one.Waist * (1 - up)
		}
		ring = append(ring, [2]float64{across, up})
	}
	for i := range quarter {
		add(top[i][0], top[i][1], true)
	}
	for i := range quarter {
		p := top[quarter-i]
		add(-p[0], p[1], true)
	}
	for i := range quarter {
		add(-bottom[i][0], bottom[i][1], false)
	}
	for i := range quarter {
		p := bottom[quarter-i]
		add(p[0], p[1], false)
	}
	return ring
}

// walk is a quarter of |x|^flat + |y|^side = 1, from (1, 0) to (0, 1), in
// so many steps. The steps are even in a mean of the turn and the length,
// so that a shoulder has corners enough and a flat is not one long face.
func walk(flat, side float64, steps int) [][2]float64 {
	fine := make([][2]float64, quarterSteps+1)
	for i := range fine {
		sine, cosine := math.Sincos(math.Pi / 2 * float64(i) / quarterSteps)
		fine[i] = [2]float64{math.Pow(math.Abs(cosine), 2/flat),
			math.Pow(sine, 2/side)}
	}
	fine[quarterSteps] = [2]float64{0, 1}
	long, turn := make([]float64, len(fine)), make([]float64, len(fine))
	last := 0.0
	for i := 1; i < len(fine); i++ {
		dx, dy := fine[i][0]-fine[i-1][0], fine[i][1]-fine[i-1][1]
		way := math.Atan2(dy, dx)
		long[i], turn[i] = long[i-1]+math.Hypot(dx, dy), turn[i-1]
		if i > 1 {
			turn[i] += math.Abs(way - last)
		}
		last = way
	}
	gone := func(i int) float64 {
		share := long[i] / long[quarterSteps]
		if whole := turn[quarterSteps]; whole > 1e-9 {
			share = (share + turn[i]/whole) / 2
		}
		return share
	}
	made := make([][2]float64, steps+1)
	made[0], made[steps] = fine[0], fine[quarterSteps]
	at := 1
	for step := 1; step < steps; step++ {
		want := float64(step) / float64(steps)
		for at < quarterSteps && gone(at) < want {
			at++
		}
		low, high := gone(at-1), gone(at)
		share := 1.0
		if high > low {
			share = (want - low) / (high - low)
		}
		made[step] = [2]float64{
			fine[at-1][0] + (fine[at][0]-fine[at-1][0])*share,
			fine[at-1][1] + (fine[at][1]-fine[at-1][1])*share}
	}
	return made
}
