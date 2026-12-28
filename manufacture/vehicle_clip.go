package manufacture

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// vehicleClip moves joints over time: by keys, with the words of a bioform's
// pose clip, and by beats, for what goes to and fro for ever.
type vehicleClip struct {
	// Timing is smooth, which eases out of and into each key, or linear.
	Timing string                 `yaml:"timing,omitempty"`
	Keys   []vehicleKey           `yaml:"keys,omitempty"`
	Beats  map[string]vehicleBeat `yaml:"beats,omitempty"`
}

// vehicleKey is a whole pose at a time. A joint it leaves out is where the
// file's pose has it.
type vehicleKey struct {
	At            vehicleMoment `yaml:"at"`
	vehicleStance `yaml:",inline"`
	// Readings are what readings are then, by name.
	Readings map[string]float64 `yaml:"readings,omitempty"`
}

// of are the key's values for one way of moving.
func (key vehicleKey) of(way jointWay) map[string]float64 {
	if way == jointReads {
		return key.Readings
	}
	return key.vehicleStance.of(way)
}

// vehicleMoment is a time, in s or ms.
type vehicleMoment struct {
	Value float64 `yaml:"value"`
	Unit  string  `yaml:"unit"`
}

// vehicleBeat is a joint or a reading going to and fro. It has a rate of its
// own, or follows one that has.
type vehicleBeat struct {
	Rate    float64 `yaml:"rate-hz,omitempty"`
	Follows string  `yaml:"follows,omitempty"`
	// Lead is how far ahead of the rate or of the followed joint it runs, in
	// degrees of the beat: 360 is a whole one, and under nought is behind.
	Lead float64 `yaml:"lead-deg,omitempty"`
	// Sweep is the least and the most of its turn.
	Sweep *[2]float64 `yaml:"sweep,omitempty"`
	// Twist is its turn as the followed joint's falls fastest, and as it
	// rises fastest, so that a wing feathers on its way up.
	Twist *[2]float64 `yaml:"twist,omitempty"`
	// Slide is the least and the most of its slide.
	Slide *[2]float64 `yaml:"slide,omitempty"`
	// Reads is the least and the most of a reading. Shakes is in its place,
	// and is how far to either side of its keys a reading goes.
	Reads  *[2]float64 `yaml:"reads,omitempty"`
	Shakes float64     `yaml:"shakes,omitempty"`
	// Begins is when the beat starts, and Grows how long it takes to its
	// full sweep. Until then the joint is where the keys or the pose have it.
	Begins *vehicleMoment `yaml:"begins,omitempty"`
	Grows  *vehicleMoment `yaml:"grows,omitempty"`
}

// The limits of a clip.
const (
	clipMostKeys = 256   // picked: far more than a hand would write
	clipMostTime = 86400 // s, a day
	clipMostRate = 1000  // Hz, as a wheel's
	clipMilli    = 1000  // ms in a second
)

// The names of a clip's timings.
const (
	clipSmooth = "smooth"
	clipLinear = "linear"
)

// seconds is the moment in seconds, or why it is none.
func (moment vehicleMoment) seconds() (float64, error) {
	value := moment.Value
	switch moment.Unit {
	case "s":
	case "ms":
		value /= clipMilli
	default:
		return 0, errors.New("a time is {value: 1.2, unit: s}, in s or ms")
	}
	if !(value >= 0 && value <= clipMostTime) {
		return 0, fmt.Errorf("a time is from nought to a day: %g s", value)
	}
	return value, nil
}

// after is a moment in seconds that may be left out, once checked.
func (moment *vehicleMoment) after() float64 {
	if moment == nil {
		return 0
	}
	value, _ := moment.seconds()
	return value
}

// check refuses a clip that moves nothing, or a joint where it cannot go.
func (clip vehicleClip) check(rig vehicleRig) error {
	switch {
	case len(clip.Keys) == 0 && len(clip.Beats) == 0:
		return errors.New("a clip needs keys or beats")
	case len(clip.Keys) > clipMostKeys:
		return fmt.Errorf("a clip has at the most %d keys", clipMostKeys)
	case clip.Timing != "" && clip.Timing != clipSmooth &&
		clip.Timing != clipLinear:
		return fmt.Errorf("timing is smooth or linear, not %q", clip.Timing)
	}
	if err := clip.checkKeys(rig); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(clip.Beats)) {
		if err := clip.checkBeat(rig, name); err != nil {
			return fmt.Errorf("beat of %q: %w", name, err)
		}
	}
	return nil
}

// checkKeys refuses keys out of order, and one that puts a joint where it
// cannot go.
func (clip vehicleClip) checkKeys(rig vehicleRig) error {
	last := 0.0
	for i, key := range clip.Keys {
		at, err := key.At.seconds()
		if err != nil {
			return fmt.Errorf("key %d: %w", i+1, err)
		}
		if i == 0 && at != 0 || i > 0 && at <= last {
			return fmt.Errorf("key %d: keys start at nought, and each is "+
				"later than the last", i+1)
		}
		if err := rig.checkStance(key.vehicleStance); err != nil {
			return fmt.Errorf("key %d: %w", i+1, err)
		}
		if err := rig.checkReads(key.Readings); err != nil {
			return fmt.Errorf("key %d: %w", i+1, err)
		}
		last = at
	}
	return nil
}

// checkBeat refuses a beat with no rate, or that cannot move what it names.
func (clip vehicleClip) checkBeat(rig vehicleRig, name string) error {
	beat := clip.Beats[name]
	leader, found := clip.Beats[beat.Follows]
	switch {
	case (beat.Rate != 0) == (beat.Follows != ""):
		return errors.New("it needs one of rate-hz, and follows, the joint " +
			"whose beat it goes by")
	case !(beat.Rate >= 0 && beat.Rate <= clipMostRate):
		return fmt.Errorf("rate-hz is over nought and at the most %d",
			clipMostRate)
	case beat.Follows != "" && (!found || leader.Rate == 0):
		return fmt.Errorf("it follows %q, which has no beat with a rate-hz",
			beat.Follows)
	case !vehicleValues([]float64{beat.Lead}, jointMostTurn):
		return errors.New("lead-deg is within 360")
	}
	if _, read := rig.readings[name]; read || beat.reading() {
		if err := clip.checkBeatReads(rig, name); err != nil {
			return err
		}
	} else if err := beat.checkMoves(rig, name); err != nil {
		return err
	}
	return clip.checkBegins(name)
}

// checkMoves refuses a beat that moves a joint no way, or two ways at once.
func (beat vehicleBeat) checkMoves(rig vehicleRig, name string) error {
	switch {
	case beat.Twist != nil && beat.Follows == "":
		return errors.New("a twist goes by another joint's beat: say which " +
			"with follows")
	case beat.Sweep != nil && beat.Twist != nil:
		return errors.New("it takes sweep or twist, not both")
	case beat.Sweep == nil && beat.Twist == nil && beat.Slide == nil:
		return errors.New("it needs a sweep, a twist or a slide")
	}
	return beat.checkSwept(rig, name)
}

// checkSwept refuses a beat whose ends are out of the joint's range, or a
// sweep that is not from the less to the more.
func (beat vehicleBeat) checkSwept(rig vehicleRig, name string) error {
	for _, one := range []struct {
		ends *[2]float64
		way  jointWay
		what string
	}{{beat.Sweep, jointTurns, "sweep"}, {beat.Twist, jointTurns, "twist"},
		{beat.Slide, jointSlides, "slide"}} {
		if one.ends == nil {
			continue
		}
		for _, value := range one.ends {
			if err := rig.within(name, one.way, value); err != nil {
				return fmt.Errorf("%s: %w", one.what, err)
			}
		}
		if one.ends != beat.Twist && one.ends[0] >= one.ends[1] {
			return fmt.Errorf("%s goes from the less to the more: [-20, 45]",
				one.what)
		}
	}
	return nil
}

// checkBegins refuses a time that is none, and a joint or a reading that keys
// move and a beat takes from the start, where the keys would never be seen.
// One that shakes keeps its keys.
func (clip vehicleClip) checkBegins(name string) error {
	beat := clip.Beats[name]
	for _, moment := range []*vehicleMoment{beat.Begins, beat.Grows} {
		if moment == nil {
			continue
		}
		if _, err := moment.seconds(); err != nil {
			return err
		}
	}
	if begins, grows := clip.starts(beat, false); begins+grows > 0 {
		return nil
	}
	for _, key := range clip.Keys {
		_, turned := key.Turns[name]
		_, slid := key.Slides[name]
		_, read := key.Readings[name]
		if turned && (beat.Sweep != nil || beat.Twist != nil) ||
			slid && beat.Slide != nil || read && beat.Reads != nil {
			return errors.New("keys move it too, and it beats from the " +
				"start: say when the beat begins")
		}
	}
	return nil
}

// starts is when a beat begins and how long it grows, its own or those of
// the joint it follows, in seconds.
func (clip vehicleClip) starts(beat vehicleBeat, port bool) (
	begins, grows float64) {
	leader, _ := sided(clip.Beats, beat.Follows, port)
	from, over := beat.Begins, beat.Grows
	if from == nil {
		from = leader.Begins
	}
	if over == nil {
		over = leader.Grows
	}
	return from.after(), over.after()
}

// move adds to a joint's or a reading's path what the clip does to it.
func (clip vehicleClip) move(path *jointPath, name string, way jointWay,
	port bool) {
	path.smooth = clip.Timing != clipLinear
	moved := false
	for _, key := range clip.Keys {
		value, said := sided(key.of(way), name, port)
		if !said {
			value = path.base
		}
		moved = moved || said
		path.keys = append(path.keys, pathKey{at: key.At.after(),
			value: value})
	}
	if !moved {
		path.keys = nil
	}
	if beat, beats := sided(clip.Beats, name, port); beats {
		path.beat = clip.beatOf(beat, way, port)
	}
}
