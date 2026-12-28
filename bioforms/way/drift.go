package way

import (
	"math"

	"github.com/slayer-engine/scrith/maths/noise"
)

// How many waves a drift is made of, and how unlike their rates are. Chosen:
// three waves whose rates have no small whole numbers between them do not
// come round again in any walk or swim.
const (
	driftWaves  = 3
	driftSpread = .62 // each wave this much quicker than the last, and unlike
	DriftParts  = 16  // numbers kept for each thing that drifts
)

// Chance is a number from nought to one that belongs to a seed, to what
// drifts, and to a place in its list. A rig counts what drifts from nought.
func Chance(seed, what, place int) float64 {
	return noise.Hash(uint64(seed), int64(what*DriftParts+place))
}

// Drift is a smooth wandering between minus one and one at a second, about
// rate radians a second quick: the same for the same seed at any time asked.
// What sets one of an animal's small movements apart from another.
func Drift(seed, what int, rate, at float64) float64 {
	sum := 0.
	for wave := range driftWaves {
		quick := rate * (1 + driftSpread*(float64(wave)+Chance(seed, what, 2*wave)))
		sum += math.Sin(quick*at + 2*math.Pi*Chance(seed, what, 2*wave+1))
	}
	return sum / driftWaves
}

// Blinks is how an animal blinks by itself: once in each stretch of time, at a
// moment of its own.
type Blinks struct {
	Every float64 // seconds in a stretch
	For   float64 // seconds it stays shut
	Edge  float64 // seconds to shut, and to open
}

// Where in its stretch a blink may fall. Chosen.
const (
	blinkRoom = .8   // of the stretch, that the moment may fall in
	blinkHash = 4001 // sets blinks apart from what else a seed decides
)

// Shut is how far the eyes of the animal of a seed are shut at a second, nought
// to one.
func (how Blinks) Shut(seed int, at float64) float64 {
	stretch := math.Floor(at / how.Every)
	when := (stretch + (1-blinkRoom)/2 + blinkRoom*noise.Hash2(
		uint64(seed), blinkHash, int64(stretch))) * how.Every
	return Span{when, when + how.For}.During(at, how.Edge)
}
