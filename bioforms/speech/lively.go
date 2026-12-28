package speech

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// What a face does besides its sounds. A mouth that talks in a face that does
// nothing is a puppet's.

// accent is a syllable that the face goes with: when, and how much.
type accent struct{ at, much float64 }

// stresses are the syllables of each phrase that carry its sense: those said hard,
// long or loud, the first of them first, and never two so near each other that
// the brows would flutter. Every phrase has one.
func (take *Take) stresses() []accent {
	const (
		apart, least = .6, .75 // seconds between two, and what earns one
		light        = .55     // of the whole, for the least of them
		early        = .05     // seconds that brows are before the voice
	)
	var all []accent
	for number, phrase := range take.phrases {
		var some []accent
		for _, one := range take.spans {
			if one.shape.Vowel && one.from >= phrase.from && one.to <= phrase.to+1e-6 {
				some = append(some, accent{at: one.from - early, much: take.carries(one)})
			}
		}
		slices.SortStableFunc(some, func(a, b accent) int {
			return int(math.Copysign(1, b.much-a.much))
		})
		var kept []accent
		for i, one := range some {
			near := slices.ContainsFunc(kept, func(other accent) bool {
				return math.Abs(other.at-one.at) < apart
			})
			if i == 0 || one.much >= least && !near {
				own := noise.Hash2(29, int64(number), int64(i))
				kept = append(kept, accent{one.at, light + (1-light)*own})
			}
		}
		all = append(all, kept...)
	}
	slices.SortFunc(all, func(a, b accent) int { return int(math.Copysign(1, a.at-b.at)) })
	return all
}

// carries is how much a vowel is leant on.
func (take *Take) carries(one span) float64 {
	const short, long = .10, .40 // seconds
	level, _, known := take.line.voice((one.from+one.to)/2, one.long()/2+.01)
	if !known {
		level = .5
	}
	return one.stress + .5*maths.Smooth(short, long, one.long()) + .4*level
}

// blinking is when the eyes shut: in the pauses, where people blink and nobody
// sees it, and now and then besides, for nobody goes long without.
func (take *Take) blinking() []float64 {
	const (
		after       = .06     // seconds after a phrase
		soon        = 1.1     // that two blinks are apart, at the least
		first, most = 3.2, 5. // and between which times the next one comes
	)
	var all []float64
	last := -first / 2
	fill := func(until float64) {
		for {
			next := last + first + (most-first)*noise.Hash2(31, int64(len(all)), 0)
			if next > until-soon {
				return
			}
			last = take.between(next)
			all = append(all, last)
		}
	}
	for i, one := range take.phrases {
		fill(one.to)
		ends := i+1 == len(take.phrases) || take.phrases[i+1].from-one.to >= pause
		if ends && one.to+after-last >= soon {
			last = one.to + after
			all = append(all, last)
		}
	}
	fill(take.line.Long)
	return all
}

// between is the end of a word near a time, or the time itself in a silence.
func (take *Take) between(at float64) float64 {
	for _, word := range take.line.Words {
		if at >= word.From && at < word.To {
			return word.To
		}
	}
	return at
}

// lively is how far the voice itself takes the controls that go with it.
func (take *Take) lively(at float64) map[string]float64 {
	made := map[string]float64{}
	goes := func(amounts map[string]float64, much float64) {
		for control, amount := range amounts {
			made[control] = max(made[control], much*amount)
		}
	}
	lives := take.table.Lives
	goes(lives.Stress, take.Stress(at))
	goes(lives.Loud, take.loud(at))
	const rises, falls = .22, .7 // seconds
	begins, blink := 0.0, 0.0
	for _, one := range take.phrases {
		begins = max(begins, bump(at-one.from, rises, falls))
	}
	const shuts, opens = .08, .17 // seconds
	for _, one := range take.blinks {
		blink = max(blink, bump(at-one, shuts, opens))
	}
	goes(lives.Begins, begins)
	goes(lives.Blink, blink)
	return made
}

// Stress is how much the syllable at a moment carries, nought to one. A head that
// nods and a hand that beats go by it.
func (take *Take) Stress(at float64) float64 {
	const rises, falls = .15, .38 // seconds
	made := 0.0
	for _, one := range take.accents {
		made = max(made, one.much*bump(at-one.at, rises, falls))
	}
	return made
}

// loud is how loud the voice is about a moment, slowly, and nought in a pause.
func (take *Take) loud(at float64) float64 {
	const over, talk = .25, .5 // seconds either way, and a voice nobody measured
	level, _, known := take.line.voice(at, over)
	if known {
		return level
	}
	for _, one := range take.phrases {
		level = max(level, talk*maths.Smooth(one.from-over, one.from+over, at)*
			(1-maths.Smooth(one.to-over, one.to+over, at)))
	}
	return level
}

// Breath is how full the lungs are at a moment, nought to one: filled before a
// phrase, spent along it, and going slowly in and out in a silence. A chest and
// shoulders go by it.
func (take *Take) Breath(at float64) float64 {
	const (
		spends, least = .13, .15 // of the lungs in a second, and what stays
		eases         = .9       // seconds until they breathe quietly again
	)
	idle := func(from float64) float64 {
		const middle, swings, slow = .38, .08, 4.2 // and seconds to one breath
		return middle - swings*math.Cos(2*math.Pi*(at-from)/slow)
	}
	left, spent := idle(0), 0.0
	for _, one := range take.phrases {
		if at < one.inhales {
			break
		}
		if one.inhales == one.from && spent == 0 {
			// it began with no time to breathe: with what there was
			left = max(left, .7)
		}
		full := 1.0
		if one.inhales == one.from {
			full = left
		}
		if at < one.from {
			return left + (1-left)*maths.Smooth(one.inhales, one.from, at)
		}
		spent = max(least, full-spends*(min(at, one.to)-one.from))
		left = spent
		if at > one.to {
			share := maths.Smooth(0, eases, at-one.to)
			left = spent + share*(idle(one.to)-spent)
		}
	}
	return left
}

// bump goes from nought to one in so many seconds, and back in so many more. At
// is how far from its top it is.
func bump(at, rises, falls float64) float64 {
	if at < 0 {
		return maths.Smooth(-rises, 0, at)
	}
	return 1 - maths.Smooth(0, falls, at)
}
