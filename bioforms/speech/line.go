package speech

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

// Line is what somebody said, or sang, as it was timed: its words and their
// sounds, how loud the voice was, and how long all of it is, in seconds. The
// recording itself is not here and is not needed.
type Line struct {
	Words []Word
	// Voice is how the voice went, where that was measured.
	Voice []Moment
	Long  float64
}

// Word is one word, and its sounds in order. A word whose sounds nobody timed has
// none, and then the mouth only opens as the voice does.
type Word struct {
	Text   string
	From   float64
	To     float64
	Sounds []Sound
}

// Sound is one timed sound, in the letters of the International Phonetic Alphabet.
type Sound struct {
	Written  string
	From, To float64
}

// Moment is the voice at a time: how loud, nought being silence, a half quiet talk
// and one the loudest there is, and how many semitones over the middle of what
// this voice does. A measure that has no pitch leaves it at nought. Between two
// moments the voice goes evenly from the one to the other.
type Moment struct {
	At, Level, Pitch float64
}

// timedLine is one performer's track as stem-performance writes it. What it says of
// a jaw is for a creature without a table, and is not read.
type timedLine struct {
	ID    string `yaml:"id"`
	Words []struct {
		Text   string  `yaml:"text"`
		Start  float64 `yaml:"start"`
		End    float64 `yaml:"end"`
		Phones []struct {
			Phone string  `yaml:"phone"`
			Start float64 `yaml:"start"`
			End   float64 `yaml:"end"`
		} `yaml:"phones"`
	} `yaml:"words"`
	Articulation []struct {
		At    float64 `yaml:"at"`
		Power float64 `yaml:"rmsDb"`
	} `yaml:"articulation"`
	Gate  float64 `yaml:"gateDb"`
	Pitch []struct {
		At        float64 `yaml:"at"`
		Semitones float64 `yaml:"semitones"`
	} `yaml:"pitch"`
	Duration float64 `yaml:"duration"`
}

// ReadLine reads a line out of a performance that `slayer stem-performance` has
// written, by the performer's id; or out of one track alone, such as somebody
// writes by hand, with words:, their phones:, and duration: beside them. Pitch,
// which that program does not measure, may be put beside them as pitch:.
func ReadLine(raw []byte, performer string) (Line, error) {
	var book struct {
		timedLine `yaml:",inline"`
		Clock     struct {
			Duration float64 `yaml:"duration"`
		} `yaml:"clock"`
		Performers []timedLine `yaml:"performers"`
	}
	if err := yaml.Unmarshal(raw, &book); err != nil {
		return Line{}, fmt.Errorf("speech: a line: %w", err)
	}
	track := book.timedLine
	if len(book.Performers) > 0 {
		which := slices.IndexFunc(book.Performers, func(one timedLine) bool {
			return one.ID == performer
		})
		if which < 0 {
			return Line{}, fmt.Errorf("speech: nobody in the performance is %q", performer)
		}
		track = book.Performers[which]
		track.Duration = book.Clock.Duration
	}
	made := track.line()
	return made, made.Check()
}

// line is the track as a line.
func (track timedLine) line() Line {
	made := Line{Long: track.Duration}
	for _, word := range track.Words {
		one := Word{Text: word.Text, From: word.Start, To: word.End}
		for _, phone := range word.Phones {
			one.Sounds = append(one.Sounds, Sound{phone.Phone, phone.Start, phone.End})
		}
		made.Words = append(made.Words, one)
		made.Long = max(made.Long, word.End)
	}
	loudest := math.Inf(-1)
	for _, moment := range track.Articulation {
		loudest = max(loudest, moment.Power)
	}
	const least = 12 // decibels between the gate and the loudest, at the least
	for _, moment := range track.Articulation {
		level := (moment.Power - track.Gate) / max(least, loudest-track.Gate)
		made.Voice = append(made.Voice, Moment{At: moment.At, Level: max(0, min(1, level))})
	}
	for i := range made.Voice {
		for k := 1; k < len(track.Pitch); k++ {
			from, to := track.Pitch[k-1], track.Pitch[k]
			if at := made.Voice[i].At; at >= from.At && at <= to.At && to.At > from.At {
				share := (at - from.At) / (to.At - from.At)
				made.Voice[i].Pitch = from.Semitones + share*(to.Semitones-from.Semitones)
			}
		}
	}
	return made
}

// Check refuses a line whose times go backwards or that says nothing.
func (line Line) Check() error {
	if !(line.Long > 0) || math.IsInf(line.Long, 0) {
		return fmt.Errorf("speech: a line needs a length")
	}
	last := 0.0
	for _, word := range line.Words {
		if !(word.From >= last && word.To > word.From && word.To <= line.Long) {
			return fmt.Errorf("speech: the word %q is timed from %g to %g, after %g and in %g",
				word.Text, word.From, word.To, last, line.Long)
		}
		if len(word.Sounds) == 0 && len(line.Voice) == 0 {
			return fmt.Errorf("speech: %q has no sounds, and the line no voice to go by", word.Text)
		}
		const near = 1e-4 // seconds that two clocks may be apart
		within := word.From - near
		for _, sound := range word.Sounds {
			if !(sound.From >= within && sound.To > sound.From && sound.To <= word.To+near) {
				return fmt.Errorf("speech: in %q the sound %q is timed from %g to %g",
					word.Text, sound.Written, sound.From, sound.To)
			}
			within = sound.To - near
		}
		last = word.To
	}
	for i, moment := range line.Voice {
		if !(moment.Level >= 0 && moment.Level <= 1) || i > 0 && !(moment.At > line.Voice[i-1].At) {
			return fmt.Errorf("speech: the voice at %g s is no moment after the last, or no level",
				moment.At)
		}
	}
	return nil
}

// voice is how the voice is about a time, over so many seconds either way, and
// whether anybody measured it.
func (line Line) voice(at, over float64) (level, pitch float64, known bool) {
	const asks = 8 // times to either side
	weight := 0.0
	for i := 1 - asks; i < asks; i++ {
		off := float64(i) / asks
		near := 1 - maths.Smooth(0, 1, math.Abs(off))
		one := line.moment(at + off*over)
		level, pitch, weight = level+near*one.Level, pitch+near*one.Pitch, weight+near
	}
	return level / weight, pitch / weight, len(line.Voice) > 0
}

// moment is the voice at a time, between the moments to either side of it. Before
// the first and after the last there is silence.
func (line Line) moment(at float64) Moment {
	later, _ := slices.BinarySearchFunc(line.Voice, at, func(one Moment, at float64) int {
		if one.At <= at {
			return -1
		}
		return 1
	})
	if later == 0 || later == len(line.Voice) {
		return Moment{At: at}
	}
	from, to := line.Voice[later-1], line.Voice[later]
	share := (at - from.At) / (to.At - from.At)
	return Moment{At: at, Level: from.Level + share*(to.Level-from.Level),
		Pitch: from.Pitch + share*(to.Pitch-from.Pitch)}
}
