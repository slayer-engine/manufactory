package barber

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// lock is some hairs that go together. The first of them to be cut leads it.
type lock struct {
	led bool
	// lead is where the first hair went, and spring how a curled lock winds.
	lead   trail
	spring *spring
	// chance is the lock's own, nought to one, aside how far it is turned to
	// either side, -1 to 1, and phase where its wave begins, in radians.
	chance, aside, phase float64
	// pressed is how flat it was slept on, nought to one.
	pressed float64
}

// lockKey is what hairs of one lock have in common: they grow near one place,
// on one side of the parting, and are cut together.
type lockKey struct {
	near         maths.Vec
	left, fringe bool
}

// lockOf is the lock a hair belongs to.
func (chair *chair) lockOf(one *root) *lock {
	cells := hair.Clumps{Seed: noise.Mix(chair.seed + drawLock),
		Spacing: chair.worn.Lock * mm}
	key := lockKey{near: cells.Target(one.site.Point), left: one.spot.left,
		fringe: one.spot.fringe}
	if known := chair.locks[key]; known != nil {
		return known
	}
	const slept = .05 // metres from the middle to where the pillow was
	made := &lock{
		chance:  drawAt(chair.seed+drawLock+1, key.near),
		aside:   2*drawAt(chair.seed+drawLock+2, key.near) - 1,
		phase:   2 * math.Pi * drawAt(chair.seed+drawLock+3, key.near),
		pressed: chair.worn.Pressed * maths.Smooth(0, slept, -key.near.X),
	}
	chair.locks[key] = made
	return made
}

// dressed is the places of one hair, a segment apart, once it has gone to its
// lock, waved, turned at its end and been put clear of the skin.
func (chair *chair) dressed(way *way, own trail, lock *lock, segments int) []maths.Vec {
	const together, apart = .10, .03 // a share of its length, and metres
	if !lock.led && !way.stray {
		lock.led, lock.lead = true, own
	}
	long, places := own.long(), make([]maths.Vec, segments)
	gathers := chair.gathers(long)
	for i := range places {
		share := float64(i+1) / float64(segments)
		place := own.place(long * share)
		if lock.led && !way.stray {
			// a hair that went another way altogether is not dragged back
			pull := lock.lead.place(long * share).Sub(place)
			gather := gathers * maths.Smooth(together, 1, share)
			place = place.Add(pull.Scale(gather * apart / max(apart, pull.Len())))
		}
		places[i] = place
	}
	chair.curl(way, lock, places, long)
	return places
}

// gathers is how closely a hair so long keeps to its lock. A crop stands by
// itself: pulled together, it leaves a net of bare lines over the scalp.
func (chair *chair) gathers(long float64) float64 {
	const alone, joins = .015, .06 // metres
	return chair.worn.Gather * maths.Smooth(alone, joins, long)
}

// curl waves the places of a hair, rolls its end, and puts each clear of the
// skin again.
func (chair *chair) curl(way *way, lock *lock, places []maths.Vec, long float64) {
	const skin, begins, grows = .0009, .012, .06 // metres
	texture := chair.texture
	wave := texture.Long * mm * (1 + texture.Loose*(lock.chance-.5))
	wide := texture.Wide * mm * chair.worn.Wave
	from, out := way.site.Point, way.site.Normal
	phase := lock.phase + .7*(way.draw(drawWave)-.5)
	for i, place := range places {
		along := long * float64(i+1) / float64(len(places))
		if off, away := chair.block.off(place); !math.IsInf(off, 1) {
			out = chair.outward(place, away)
		}
		aside := place.Sub(from).Cross(out).Unit()
		from = place
		sine, cosine := math.Sincos(2*math.Pi*along/wave + phase)
		swing := wide * maths.Smooth(begins, grows, along)
		place = place.Add(aside.Scale(swing * sine)).
			Add(out.Scale(.5 * swing * (1 + cosine)))
		place = place.Add(chair.rolled(along, lock, out, aside)).
			Add(chair.turned(place, along, long))
		if off, away := chair.block.off(place); off < skin {
			place = place.Add(away.Scale(min(skin-off, .8*along)))
		}
		places[i] = place
	}
}

// outward is the way a wave or a roll swings out at a place: off the skin over
// the skull, and level under it, where the skin turns under the jaw and out
// again to the shoulder and the hair does not.
func (chair *chair) outward(place, away maths.Vec) maths.Vec {
	level := place.Sub(chair.at.middle)
	level.Y = 0
	hangs := 1 - maths.Smooth(chair.Chin, chair.Eyes, place.Y)
	return mixed(away, level.Unit(), hangs).Unit()
}

// rolled is how far a round brush moves a place so far along a hair: out, and
// as it comes in again to the side.
func (chair *chair) rolled(along float64, lock *lock, out, aside maths.Vec) maths.Vec {
	const (
		barrel       = .17      // metres of hair to one turn of a round brush
		begins, ends = .05, .16 // metres from the root
		together     = .2       // how unlike neighbouring locks are rolled
		sideways     = .6       // how far aside it goes, for how far out
	)
	roll := chair.worn.Roll * mm * maths.Smooth(begins, ends, along)
	sine, cosine := math.Sincos(2*math.Pi*along/barrel + together*lock.phase)
	return out.Scale(roll * (.5 + .5*sine)).Add(aside.Scale(roll * sideways * cosine))
}

// turned is how far the curl of the ends, under or out, moves a place so far
// along a hair that is so long.
func (chair *chair) turned(place maths.Vec, along, long float64) maths.Vec {
	const (
		least, part = .05, .16 // metres of the end that curls, or a share
		reach       = .5       // how far it goes, for how much of it curls
		up          = .4       // how far it comes up, for how far it goes
	)
	turn := max(-1, min(1, chair.cut.Turn+chair.worn.Turn))
	tip := max(least, part*long)
	bent := maths.Smooth(max(0, long-tip), long, along)
	bent *= bent * min(1, long/(2*tip)) * reach * tip
	in := chair.at.middle.Sub(place)
	in.Y = 0
	return in.Unit().Scale(turn * bent).Add(maths.V(0, up*bent*math.Abs(turn), 0))
}
