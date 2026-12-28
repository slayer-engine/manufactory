package speech

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Take is one creature's face for one line. It may be asked of any moment, in any
// order, and by several at once.
type Take struct {
	table   *Table
	line    Line
	mouth   []string
	spans   []span
	phrases []phrase
	accents []accent
	blinks  []float64
}

// Speak has a creature say a line.
func Speak(table *Table, line Line) (*Take, error) {
	if err := table.Check(); err != nil {
		return nil, err
	}
	if err := line.Check(); err != nil {
		return nil, err
	}
	book, err := theSounds()
	if err != nil {
		return nil, err
	}
	made := &Take{table: table, line: line, mouth: table.Mouth()}
	if made.spans, made.phrases, err = book.spansOf(line); err != nil {
		return nil, err
	}
	made.accents = made.stresses()
	made.blinks = made.blinking()
	return made, nil
}

// Long is how many seconds the take lasts.
func (take *Take) Long() float64 { return take.line.Long }

// At is how far every control of the creature's table has gone at a moment.
func (take *Take) At(seconds float64) map[string]float64 {
	made := take.lively(seconds)
	for _, control := range take.mouth {
		amount := take.landed(control, seconds, take.pulled(control, seconds))
		made[control] = max(made[control], min(take.table.Most(control), amount))
	}
	return made
}

// Key is where the controls are at a time, in seconds.
type Key struct {
	At    float64
	Moves map[string]float64
}

// Keys are the take at moments so many seconds apart, from its beginning to its
// end. They may be no farther apart than a closure lasts, or one of them might
// never be seen shut.
func (take *Take) Keys(every float64) ([]Key, error) {
	if !(every > 0 && every <= shutLeast) {
		return nil, fmt.Errorf("speech: keys lie up to %g s apart, not %g", shutLeast, every)
	}
	count := int(math.Ceil(take.line.Long / every))
	made := make([]Key, 0, count+1)
	for i := range count + 1 {
		at := min(take.line.Long, float64(i)*every)
		made = append(made, Key{At: at, Moves: take.At(at)})
	}
	return made, nil
}

// shutLeast is how long a closure is held at the least, in seconds: a little more
// than one picture of a film of 24 a second, so that it is in one of them.
const shutLeast = .05

// reaches are how long before its sound each part of a mouth begins to move, and
// how long after it that goes on, in seconds. Lips are early: they are round for
// the vowel of "two" before the T is out.
func (which part) reaches() (lead, lag float64) {
	switch which {
	case partJaw:
		return .065, .06
	case partTongue:
		return .045, .035
	}
	return .10, .065
}

// firm is how strongly a shape holds a part of the mouth.
func (which part) firm(of Firmness) float64 {
	return [...]float64{partLips: of.Lips, partJaw: of.Jaw, partTongue: of.Tongue}[which]
}

// pulled is where the sounds round a moment pull a control between them, each as
// firmly as its shape is and less the farther off it is. A sound that goes by
// fast is outweighed by its neighbours, and does not get all the way.
func (take *Take) pulled(control string, at float64) float64 {
	const (
		slack = .25  // of a sound, at both ends, that is on the way
		most  = .03  // and no more than so many seconds
		floor = 1e-3 // how firmly nothing at all holds it at nought
		far   = 3.5  // reaches off, where a sound pulls no more
	)
	which := take.table.partOf(control)
	lead, lag := which.reaches()
	sum, weight := 0.0, floor
	for _, one := range take.spans {
		on := min(most, slack*one.long())
		off := max((one.from+on-at)/lead, (at-one.to+on)/lag, 0)
		if off > far {
			continue
		}
		if target, asked := take.target(&one, control, at); asked {
			pull := one.faint * which.firm(one.shape.Firm) * math.Exp(-off*off)
			sum, weight = sum+pull*target, weight+pull
		}
	}
	return sum / weight
}

// landed brings a control to where a sound that must be made has it, while that
// is made: an M that does not shut the lips is no M, however fast it goes by.
func (take *Take) landed(control string, at, amount float64) float64 {
	const (
		eases = .05 // seconds before it and after
		slack = .012
		clear = 8 // how much the nearer of two outweighs the other, as a power
	)
	strongest, sum, weight := 0.0, 0.0, 0.0
	for _, one := range take.spans {
		if one.shape.Lands == 0 || !take.table.names(one.shape, control) {
			continue
		}
		held := max(one.long()/2-slack, shutLeast/2)
		off := math.Abs(at-(one.from+one.to)/2) - held
		how := one.shape.Lands * (1 - maths.Smooth(0, eases, off))
		if how > 0 {
			target, _ := take.target(&one, control, at)
			strongest = max(strongest, how)
			near := math.Pow(how, clear)
			sum, weight = sum+near*target, weight+near
		}
	}
	if weight == 0 {
		return amount
	}
	return amount + strongest*(sum/weight-amount)
}

// target is where a sound would have a control if it had all the time there is,
// and whether it cares. The jaw drops farther for a vowel that is loud, high,
// long or leant on.
func (take *Take) target(one *span, control string, at float64) (float64, bool) {
	amount, asked := take.table.asked(one.shape, control)
	if control != take.table.Jaw.Control || !one.shape.Vowel {
		return amount, asked
	}
	const (
		over          = .06     // seconds of voice either way
		quietly, loud = .55, .9 // of a jaw in quiet talk, and more for the voice
		higher        = .02     // more for a semitone
		held, holds   = .25, .9 // seconds from which a vowel is long, and is held
		longer        = .3      // more for one that is held
		light, leant  = .9, .22 // for one that is said lightly, and more leant on
	)
	level, pitch, known := take.line.voice(at, over)
	gain := (light + leant*one.stress) * (1 + longer*maths.Smooth(held, holds, one.long()))
	if known {
		gain *= quietly + loud*level + higher*max(0, pitch)
	}
	return min(take.table.Jaw.Most, amount*gain), asked
}
