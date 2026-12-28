package manufacture

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// jointPath is where a joint is through time: where the pose has it, unless
// keys move it, until a beat takes it.
type jointPath struct {
	base   float64
	keys   []pathKey
	smooth bool
	beat   *pathBeat
}

// pathKey is where a joint is at a key, in seconds.
type pathKey struct{ at, value float64 }

// pathBeat is a joint going to and fro about a middle. One that shakes goes
// to and fro about where the keys have it.
type pathBeat struct {
	hertz, phase, middle, half float64
	begins, grows              float64
	shakes                     bool
}

// beatOf is what a beat does to a joint or a reading one way, or nil if
// nothing.
func (clip vehicleClip) beatOf(beat vehicleBeat, way jointWay,
	port bool) *pathBeat {
	ends, phase := beat.Sweep, 0.0
	if beat.Twist != nil {
		// a joint goes fastest a quarter of a beat before it is farthest
		ends, phase = beat.Twist, math.Pi/2
	}
	switch {
	case way == jointSlides:
		ends, phase = beat.Slide, 0
	case way == jointReads && beat.Shakes != 0:
		ends = &[2]float64{-beat.Shakes, beat.Shakes}
	case way == jointReads:
		ends = beat.Reads
	}
	if ends == nil {
		return nil
	}
	rate, lead := beat.Rate, beat.Lead
	if beat.Follows != "" {
		leader, _ := sided(clip.Beats, beat.Follows, port)
		rate, lead = leader.Rate, lead+leader.Lead
	}
	begins, grows := clip.starts(beat, port)
	return &pathBeat{hertz: rate, phase: phase + lead*maths.Degree,
		middle: (ends[0] + ends[1]) / 2, half: (ends[1] - ends[0]) / 2,
		begins: begins, grows: grows, shakes: beat.Shakes != 0}
}

// eased is a share of the way that starts and ends gently.
func eased(share float64) float64 { return share * share * (3 - 2*share) }

// value is where the beat has the joint.
func (beat *pathBeat) value(seconds float64) float64 {
	return beat.middle +
		beat.half*math.Sin(fullTurn*beat.hertz*seconds+beat.phase)
}

// share is how much of the joint the beat has, from nought to one.
func (beat *pathBeat) share(seconds float64) float64 {
	switch {
	case seconds >= beat.begins+beat.grows:
		return 1
	case seconds <= beat.begins:
		return 0
	}
	return eased((seconds - beat.begins) / beat.grows)
}

// at is where the joint is at a time. It is always between two values that
// were checked, so it never leaves its range.
func (path jointPath) at(seconds float64) float64 {
	value := path.keyed(seconds)
	if path.beat == nil {
		return value
	}
	share := path.beat.share(seconds)
	if path.beat.shakes {
		return value + path.beat.value(seconds)*share
	}
	return value*(1-share) + path.beat.value(seconds)*share
}

// keyed is where the keys have the joint, held after the last.
func (path jointPath) keyed(seconds float64) float64 {
	if len(path.keys) == 0 {
		return path.base
	}
	next := slices.IndexFunc(path.keys, func(key pathKey) bool {
		return key.at > seconds
	})
	switch next {
	case 0: // before nought, where the first key is
		return path.keys[0].value
	case -1:
		return path.keys[len(path.keys)-1].value
	}
	from, to := path.keys[next-1], path.keys[next]
	share := (seconds - from.at) / (to.at - from.at)
	if path.smooth {
		share = eased(share)
	}
	return from.value*(1-share) + to.value*share
}

// span is the least and the most the joint is ever at.
func (path jointPath) span() (least, most float64) {
	least, most = path.base, path.base
	if len(path.keys) > 0 {
		least, most = path.keys[0].value, path.keys[0].value
	}
	for _, key := range path.keys {
		least, most = min(least, key.value), max(most, key.value)
	}
	beat := path.beat
	if beat == nil {
		return least, most
	}
	if beat.shakes {
		return least - beat.half, most + beat.half
	}
	low := beat.middle - math.Abs(beat.half)
	high := beat.middle + math.Abs(beat.half)
	if beat.begins+beat.grows == 0 {
		return low, high
	}
	return min(least, low), max(most, high)
}
