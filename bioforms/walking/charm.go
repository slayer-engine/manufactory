package walking

import (
	"errors"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// Charm is what hangs from an animal's collar: a ring, and a little thing on the
// ring that is free to swing until it strikes it. Lengths are shares of the
// animal's height, and angles degrees.
type Charm struct {
	// On is the bone the collar goes with, and At where the ring hangs at rest.
	On string
	At [3]float64
	// Out is the way out from the neck there: it cannot swing into the animal.
	Out [3]float64
	// Ring is how long the ring hangs, and Long the thing on it.
	Ring, Long float64
	// Clear is how far the thing swings on its ring before it strikes it, and
	// Plate how far to the right it swings before it strikes the nameplate.
	Clear, Plate float64
	// Damp is how soon it comes to rest, as a spring's is, and Bounce how much
	// of its speed it keeps when it strikes.
	Damp, Bounce float64
}

// Checked is why a charm cannot hang, or nil.
func (charm Charm) Checked() error {
	if charm.On == "" || !(min(charm.Ring, charm.Long, charm.Clear,
		charm.Plate) > 0) {
		return errors.New("a charm needs what it is on, and a ring, long, " +
			"clear and plate over nought")
	}
	if !(charm.Damp >= 0 && charm.Bounce >= 0 && charm.Bounce < 1) ||
		vec(charm.Out).Len() == 0 {
		return errors.New("a charm needs a way out, damp from nought, and a " +
			"bounce from nought to under one")
	}
	return nil
}

// Hanging is the way a charm hangs at a moment, in the scene: the way its ring
// goes from the collar, and the way the thing on the ring goes from the ring,
// each one long.
type Hanging struct{ Ring, Thing maths.Vec }

// What a charm strikes.
const (
	StrikesRing  = "ring"
	StrikesPlate = "plate"
)

// Knock is a charm striking what it hangs by, for whoever must hear it.
type Knock struct {
	At    float64
	On    string // StrikesRing or StrikesPlate
	Place maths.Vec
	Hard  float64 // how fast the two meet, one being a shake
}

// gravity is what a hanging thing falls under, in metres a second squared.
const gravity = 9.81

// How a charm is worked out. Each is chosen.
const (
	charmSteps = 6      // steps to a row: its ring swings six times a second
	thingShare = 2. / 3 // of its length, where a stick swings from: worked out
	knockLeast = 1.2    // radians a second under which nothing is heard
	knockMost  = 45.    // and at which it is as loud as it gets
	knockApart = .035   // seconds between two that are heard apart
	inwardMost = -.10   // how far it may swing in: it lies on the fur
)

// swinging is one stick that hangs: which way it goes, one long, and how fast
// that changes.
type swinging struct{ way, rate maths.Vec }

// fall takes the stick a step on, under a pull in metres a second squared.
func (one *swinging) fall(pull maths.Vec, long, damp, step float64) {
	across := pull.Sub(one.way.Scale(pull.Dot(one.way)))
	slow := 2 * damp * math.Sqrt(gravity/long)
	one.rate = one.rate.Add(across.Scale(step / long)).
		Sub(one.rate.Scale(slow * step))
	one.way = one.way.Add(one.rate.Scale(step)).Unit()
	one.rate = one.rate.Sub(one.way.Scale(one.rate.Dot(one.way)))
}

// stopped keeps the stick from going past a wall: the way must keep at least
// so much along the wall's own way. It returns how fast it struck, and it comes
// back with a share of that.
func (one *swinging) stopped(wall maths.Vec, least, bounce float64) float64 {
	along := one.way.Dot(wall)
	if along >= least {
		return 0
	}
	flat := one.way.Sub(wall.Scale(along)).Unit()
	one.way = wall.Scale(least).
		Add(flat.Scale(math.Sqrt(math.Max(1-least*least, 0))))
	back := wall.Sub(one.way.Scale(wall.Dot(one.way))).Unit()
	speed := -one.rate.Dot(back)
	if speed <= 0 {
		return 0
	}
	one.rate = one.rate.Add(back.Scale((1 + bounce) * speed))
	return speed
}

// hang works out how the charm hangs at every row, and every time it strikes.
func (made *Walk) hang() error {
	charm := made.body.Charm
	if charm == nil {
		return nil
	}
	if err := charm.Checked(); err != nil {
		return err
	}
	ring := swinging{way: maths.V(0, -1, 0)}
	thing := ring
	var past [3]maths.Vec
	made.hangs = make([]Hanging, len(made.course.rows))
	for i := range made.course.rows {
		at, out, side, err := made.collar(way.Second(i))
		if err != nil {
			return err
		}
		past[0], past[1], past[2] = past[1], past[2], at
		if i > 1 {
			thrown := past[2].Add(past[0]).Sub(past[1].Scale(2)).
				Scale(1 / (way.TableStep * way.TableStep))
			made.swing(&ring, &thing, maths.V(0, -gravity, 0).Sub(thrown), out,
				side, way.Second(i), at)
		}
		made.hangs[i] = Hanging{Ring: ring.way, Thing: thing.way}
	}
	return nil
}

// swing takes the ring and the thing on it one row on, and keeps what they
// strike. The pull is what they feel; out and side are the ways out of the neck
// and to the animal's right.
func (made *Walk) swing(ring, thing *swinging, pull, out, side maths.Vec,
	at float64, place maths.Vec) {
	charm, tall := made.body.Charm, made.tall()
	const step = way.TableStep / charmSteps
	for range charmSteps {
		ring.fall(pull, charm.Ring*tall, charm.Damp, step)
		thing.fall(pull, thingShare*charm.Long*tall, charm.Damp, step)
		ring.stopped(out, inwardMost, 0)
		thing.stopped(out, inwardMost, 0) // on fur, and not heard
		made.knocks(StrikesPlate, at, place, thing.stopped(side.Neg(),
			-math.Sin(charm.Plate*maths.Degree), charm.Bounce))
		made.knocks(StrikesRing, at, place, thing.stopped(ring.way,
			math.Cos(charm.Clear*maths.Degree), charm.Bounce))
	}
}

// knocks keeps a strike, if it is one that is heard: hard enough, and not the
// same one again.
func (made *Walk) knocks(on string, at float64, place maths.Vec, speed float64) {
	if speed < knockLeast || at < 0 || at > made.ends {
		return
	}
	one := Knock{At: at, On: on, Place: made.lifted(place, at),
		Hard: math.Min(1, speed/knockMost)}
	if n := len(made.struck); n > 0 && at-made.struck[n-1].At < knockApart {
		if one.Hard > made.struck[n-1].Hard {
			made.struck[n-1] = one
		}
		return
	}
	made.struck = append(made.struck, one)
}

// collar is where the charm hangs from at a moment, and the ways out of the
// neck there and to the animal's right, in the scene.
func (made *Walk) collar(at float64) (place, out, side maths.Vec, err error) {
	now, err := made.held(at)
	if err != nil {
		return place, out, side, err
	}
	moved, err := now.bones.On(made.body.Charm.On, true)
	if err != nil {
		return place, out, side, err
	}
	place = now.place.Out(moved.Frame.Apply(vec(made.body.Charm.At)).
		Scale(made.body.Size))
	turn := now.place.Orientation
	return place, turn.Out(moved.Frame.Direction(vec(made.body.Charm.Out).Unit())),
		turn.Out(moved.Frame.Direction(maths.ZAxis)), nil
}

// hanging is how the charm hangs at any moment, or straight down where there is
// none.
func (made *Walk) hanging(at float64) Hanging {
	if len(made.hangs) == 0 {
		return Hanging{Ring: maths.V(0, -1, 0), Thing: maths.V(0, -1, 0)}
	}
	last := len(made.hangs) - 1
	held := math.Min(math.Max((at+way.LeadIn)/way.TableStep, 0), float64(last))
	i := min(int(held), last-1)
	a, b, t := made.hangs[i], made.hangs[i+1], held-float64(i)
	return Hanging{Ring: a.Ring.Scale(1 - t).Add(b.Ring.Scale(t)).Unit(),
		Thing: a.Thing.Scale(1 - t).Add(b.Thing.Scale(t)).Unit()}
}

// Knocks is every time the charm strikes its ring or the nameplate, from nought
// seconds on, in order.
func (made *Walk) Knocks() []Knock { return made.struck }
