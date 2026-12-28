package sailing

import "math"

// An arm is one half of a long line of a boat, from where it turns, which is the
// deepest place of the hull or the widest of the deck, out to one end. It rises
// from nought, is level where it begins, and only ever bends one way: it is a
// parabola with a steeper power laid on it, or an hyperbola that straightens as
// it goes. Two arms that begin with the same bend make one fair line.
type arm struct {
	bend float64 // the second slope where it begins, one over metres
	far  float64 // how long it is
	// extra and power are what is laid on the parabola, all of it at the end.
	extra, power float64
	// straight is how far out it begins to straighten, or nought.
	straight float64
}

// How an arm is found.
const (
	armSteps = 70 // halvings, past any need
	// armSharp and armFlat are the most and least an arm may straighten, in
	// shares of its length. Sharper than this it is a straight line with all of
	// its turn where it begins, and the hull has a crease across her there.
	armSharp, armFlat = .10, 200
)

// bent is how high an hyperbola with a bend of one is, straightening so far out.
func bent(x, straight float64) float64 {
	return x * x / (math.Sqrt(1+x*x/(straight*straight)) + 1)
}

// armThrough is the arm that is so high near, and so high at its far end.
func armThrough(near, rise, far, total, power float64) arm {
	if total/rise >= far*far/(near*near) {
		// more than a parabola: the rest is the steep power, which must leave
		// the parabola something to do at the near place
		const most = .6
		least := math.Log(most*rise/total) / math.Log(near/far)
		power = max(power, least)
		share := math.Pow(near/far, power)
		bend := 2 * (rise - total*share) / (near*near - far*far*share)
		return arm{bend: bend, far: far, extra: total - bend*far*far/2,
			power: power}
	}
	low, high := armSharp*far, armFlat*far
	for range armSteps {
		middle := math.Sqrt(low * high)
		if bent(far, middle)/bent(near, middle) < total/rise {
			low = middle
		} else {
			high = middle
		}
	}
	return arm{bend: rise / bent(near, low), far: far, straight: low}
}

// armBent is the arm that begins with a bend, and is so high at its far end.
func armBent(bend, far, total, power float64) arm {
	if extra := total - bend*far*far/2; extra >= 0 {
		return arm{bend: bend, far: far, extra: extra, power: power}
	}
	low, high := armSharp*far, armFlat*far
	for range armSteps {
		middle := math.Sqrt(low * high)
		if bend*bent(far, middle) < total {
			low = middle
		} else {
			high = middle
		}
	}
	return arm{bend: bend, far: far, straight: low}
}

// at is how high the arm is, so far out.
func (one arm) at(x float64) float64 {
	x = max(x, 0)
	if one.straight > 0 {
		return one.bend * bent(x, one.straight)
	}
	rise := one.bend * x * x / 2
	if one.extra != 0 {
		rise += one.extra * math.Pow(x/one.far, one.power)
	}
	return rise
}

// eased goes from nought to one as a share does, with no jump in its slope or
// its bend at either end.
func eased(share float64) float64 {
	t := min(max(share, 0), 1)
	return t * t * t * (t*(t*6-15) + 10)
}

// over is a value where it is over nought and nought where it is under, rounded
// for so far either side so that neither its slope nor its bend jumps.
func over(value, round float64) float64 {
	switch {
	case value <= -round:
		return 0
	case value >= round:
		return value
	}
	up := value + round
	return up * up * up * (3*round - value) / (16 * round * round * round)
}

// tipped is the rounding of a bow's tip: one at the very end and nought from the
// end of the rounding on, a quarter of an oval between.
func tipped(from, long float64) float64 {
	const squarer = 2.5 // the oval's power: over two, so that its bend begins at nought
	left := 1 - min(max(from/long, 0), 1)
	return 1 - math.Pow(1-math.Pow(left, squarer), 1/squarer)
}

// mixed is a value so far of the way from one to another.
func mixed(from, to, share float64) float64 { return from + (to-from)*share }
