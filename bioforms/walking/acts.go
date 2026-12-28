package walking

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/way"
	"github.com/slayer-engine/scrith/maths"
)

// How the acts any walker can do go. Each is chosen, by looking at small dogs.
const (
	lookEase   = .32 // seconds a head takes to turn, and to come back
	earsFirst  = .12 // seconds the ears go before it
	lookEars   = .35 // of the head's turn, how far they turn with it
	listenEase = .14 // seconds an ear takes to turn
	wagEase    = .35 // seconds a wag takes to get going
	wagRate    = 3.4 // times a second a tail goes over and back
	wagLate    = .07 // seconds each third of a tail is after the one before
	lookRate   = .55 // how often it looks about, in radians a second
	lookGoing  = .35 // how much of that is left when it is going along
	listenRate = 1.3 // how often its ears turn about, in radians a second
	wagDrift   = .6  // how often its tail's wag comes and goes
)

// much is how far an act is taken up at a time: nought before and after, and
// one between, an ease at either end of the time given.
func (act Act) much(at, long, into, out float64) float64 {
	from, to := act.At, act.At+or(act.For, long)
	into = math.Min(into, (to-from)/2)
	out = math.Min(out, (to-from)/2)
	return way.Ease(from, from+into, at) * (1 - way.Ease(to-out, to, at))
}

// posture is how it holds itself apart from its gait: every posture it is in,
// each by as much as it is in it. One that is not given a time is held to the
// end.
func (made *Walk) posture(at float64) Posture {
	sum := Posture{Nose: math.Inf(1)}
	for _, act := range made.spec.Acts {
		held, found := made.moves.Postures[act.Act]
		if !found {
			continue
		}
		much := act.much(at, 2*mostSeconds, held.Into, held.Out)
		sum.add(held, much)
		if held.Slides {
			sum.Turned += much * act.Turn
			sum.Slid = math.Max(sum.Slid, much)
		}
		if held.Nose > 0 && much > 0 {
			// Into is not a time in the sum: it is how far the nose is held
			sum.Nose, sum.Into = held.Nose, much
		}
	}
	return sum
}

// add adds a share of another posture to a posture.
func (sum *Posture) add(held Posture, much float64) {
	sum.Drop += much * held.Drop
	sum.Shift += much * held.Shift
	sum.Pitch += much * held.Pitch
	sum.Loin += much * held.Loin
	sum.Rump += much * held.Rump
	sum.NeckLow += much * held.NeckLow
	sum.NeckHigh += much * held.NeckHigh
	sum.Head += much * held.Head
	sum.TailLow += much * held.TailLow
	sum.Blade += much * held.Blade
	for end := range ends {
		sum.Step[end] += much * held.Step[end]
		sum.Wide[end] += much * held.Wide[end]
		sum.Pasterns[end] += much * held.Pasterns[end]
	}
}

// looking is which way its head is turned at a time, to its left and up, in
// degrees: where its acts say, and about it by itself when it is not looking.
func (made *Walk) looking(at float64) (turn, up float64) {
	busy := 0.
	for _, act := range made.spec.Acts {
		if act.Act != ActLook {
			continue
		}
		much := act.much(at, defaultLook, lookEase, lookEase)
		asked := act.Turn
		if act.Up == 0 {
			asked = or(act.Turn, defaultTurn)
		}
		turn += much * asked
		up += much * act.Up
		busy = math.Max(busy, much)
	}
	temper, seed := made.spec.Temper, made.spec.Seed
	idle := (1 - busy) * mix(1, lookGoing,
		way.Ease(0, 1, made.course.at(at).speed))
	about := way.Drift(seed, driftLook, lookRate, at)
	turn += idle * temper.Looks * about * math.Abs(about) * 3
	up += idle * temper.Looks / 3 * way.Drift(seed, driftNod, lookRate, at)
	return turn, up - careLooks*made.care(at)
}

// How its eyes shut. Each is chosen, by looking at small dogs; no count of a
// dog's blinks was read.
const (
	blinkEvery   = 4.5 // seconds it blinks once in, by itself
	blinkFor     = .05 // seconds it stays shut
	blinkEdge    = .07 // seconds to shut, and to open
	defaultBlink = .08 // seconds of a blink that is asked for
)

// lids is how far its eyes are shut at a time, nought to one: by itself now and
// then, as its acts say, and as long as it shakes itself.
func (made *Walk) lids(at float64) float64 {
	shut := way.Blinks{Every: blinkEvery, For: blinkFor, Edge: blinkEdge}.
		Shut(made.spec.Seed, at)
	for _, act := range made.spec.Acts {
		long := 0.
		switch act.Act {
		case ActBlink:
			long = or(act.For, defaultBlink)
		case ActShake:
			long = or(act.For, defaultShake)
		default:
			continue
		}
		held := way.Span{From: act.At, To: act.At + long}
		shut = math.Max(shut, held.During(at, blinkEdge))
	}
	return shut
}

// Shakes is from when until when it shakes itself, each time, for whoever must
// hear it.
func (made *Walk) Shakes() []way.Span {
	var found []way.Span
	for _, act := range made.spec.Acts {
		if act.Act == ActShake {
			found = append(found, way.Span{From: act.At,
				To: act.At + or(act.For, defaultShake)})
		}
	}
	return found
}

// listening is how far an ear is turned out at a time, in degrees: as its acts
// say, after a look before the head goes, and by itself.
func (made *Walk) listening(right bool, at float64) float64 {
	what, side := driftEarRight, -1.
	if !right {
		what, side = driftEarLeft, 1
	}
	early, _ := made.looking(at + earsFirst)
	turn := side * lookEars * early
	for _, act := range made.spec.Acts {
		if act.Act == ActListen {
			turn += act.much(at, defaultListen, listenEase, listenEase) *
				or(act.Turn, defaultOut)
		}
	}
	own := way.Drift(made.spec.Seed, what, listenRate, at)
	return turn + made.spec.Temper.Listens*own*math.Abs(own)*3
}

// wagging is how far a part of the tail is to the right at a time, in degrees.
// Each part is a little after the one before it.
func (made *Walk) wagging(part int, at float64) float64 {
	at -= float64(part) * wagLate
	seed := made.spec.Seed
	wide := made.spec.Temper.Wags *
		math.Abs(way.Drift(seed, driftTail, wagDrift, at)) * 2
	for _, act := range made.spec.Acts {
		if act.Act == ActWag {
			wide += act.much(at, defaultWag, wagEase, wagEase) *
				or(act.Turn, defaultWide)
		}
	}
	start := way.Chance(seed, driftTail, way.DriftParts-1)
	return wide * math.Sin(2*math.Pi*(wagRate*at+start))
}

// shaking is how far each part of it is rolled at a time, in degrees: a wave
// that begins at the head and goes back to the rump.
func (made *Walk) shaking(at float64) [shaken]float64 {
	var rolled [shaken]float64
	how := made.moves.Shake
	for _, act := range made.spec.Acts {
		if act.Act != ActShake {
			continue
		}
		long := or(act.For, defaultShake)
		for part := range rolled {
			since := at - act.At - how.Late[part]
			if since <= 0 || since >= long {
				continue
			}
			swell := math.Pow(math.Sin(math.Pi*since/long), .7)
			rolled[part] += how.Turn[part] * swell *
				math.Sin(2*math.Pi*how.Rate*since)
		}
	}
	return rolled
}

// hung is one soft part: how far it is from where it belongs, in degrees fore
// and aft and to the side, and how fast that changes.
type hung struct{ swing, side, swinging, siding float64 }

// after takes the part one step on, its root shaken by so much, in heights a
// second a second: ahead and to its right.
func (spring Spring) after(part hung, ahead, right float64) hung {
	pull := 2 * math.Pi * spring.Rate
	stop := 2 * spring.Damp * pull
	part.swinging += way.TableStep * (pull*pull*(spring.Give*ahead-part.swing) -
		stop*part.swinging)
	part.siding += way.TableStep * (pull*pull*(-spring.Give*right-part.side) -
		stop*part.siding)
	part.swing += way.TableStep * part.swinging
	part.side += way.TableStep * part.siding
	return part
}

// held is an angle that goes no further than the spring lets it, and gets
// there gently.
func (spring Spring) held(angle float64) float64 {
	return spring.Most * math.Tanh(angle/spring.Most)
}

// mixed is a soft part between two moments.
func (part hung) mixed(next hung, share float64) hung {
	return hung{swing: mix(part.swing, next.swing, share),
		side: mix(part.side, next.side, share)}
}

// trailing is the soft parts of an animal at a moment: its ears, right and
// left, and its tail.
type trailing [3]hung

// The places of the soft parts.
const (
	softRight = iota
	softLeft
	softTail
)

// follow works out every soft part at every row, from how the head and the
// rump are thrown about.
func (made *Walk) follow() error {
	count := len(made.course.rows)
	made.soft = make([]trailing, count)
	var places [3][3]maths.Vec // of each root, at the last three rows
	for i := range count {
		now, err := made.held(way.Second(i))
		if err != nil {
			return err
		}
		for part := range places {
			at, frame, err := made.root(part, now)
			if err != nil {
				return err
			}
			if i == 0 {
				places[part] = [3]maths.Vec{at, at, at}
				continue
			}
			past := &places[part]
			past[0], past[1], past[2] = past[1], past[2], at
			if i == 1 {
				past[0] = past[1].Scale(2).Sub(past[2])
			}
			thrown := past[2].Add(past[0]).Sub(past[1].Scale(2)).
				Scale(1 / (way.TableStep * way.TableStep * made.tall()))
			spring := made.moves.Ears
			if part == softTail {
				spring = made.moves.Tail
			}
			made.soft[i][part] = spring.after(made.soft[i-1][part],
				thrown.Dot(frame.Out(maths.XAxis)),
				thrown.Dot(frame.Out(maths.ZAxis)))
		}
	}
	return nil
}

// trailingAt is the soft parts at any moment.
func (made *Walk) trailingAt(at float64) trailing {
	last := len(made.soft) - 1
	held := math.Min(math.Max((at+way.LeadIn)/way.TableStep, 0), float64(last))
	i := min(int(held), last-1)
	var mixed trailing
	for part := range mixed {
		mixed[part] = made.soft[i][part].mixed(made.soft[i+1][part],
			held-float64(i))
	}
	return mixed
}
