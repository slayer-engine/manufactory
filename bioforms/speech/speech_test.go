// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package speech

import (
	"math"
	"os"
	"strings"
	"testing"
)

// lipped is a small creature with lips, brows and lids.
const lipped = `
jaw: {control: jaw, talks: 0.3, most: 0.8}
tongue: {lift: tip}
shapes:
  shut: {apart: 0, round: 0}
  bite: {apart: 0.1}
  oo: {round: 0.9, apart: 0.3}
  oh: {round: 0.6, apart: 0.5}
  ah: {round: 0, apart: 0.8}
  ee: {round: 0, apart: 0.7}
  breath: {apart: 0.5}
lives:
  stress: {brow: 0.3}
  blink: {lids: 1}
`

// least is a creature with a jaw and nothing else.
const least = `jaw: {control: beak, talks: 0.2, most: 0.5}`

// tableOf reads a table.
func tableOf(t *testing.T, raw string) *Table {
	t.Helper()
	made, err := ReadTable("a test", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// boats is the line of testdata.
func boats(t *testing.T) Line {
	t.Helper()
	raw, err := os.ReadFile("testdata/boats.yaml")
	if err != nil {
		t.Fatal(err)
	}
	line, err := ReadLine(raw, "")
	if err != nil {
		t.Fatal(err)
	}
	return line
}

// said is one word of sounds, each so many seconds long, a second into a line.
func said(each float64, sounds ...string) Line {
	const begins, after = 1, 1.5 // seconds
	word, at := Word{Text: strings.Join(sounds, ""), From: begins}, float64(begins)
	for _, sound := range sounds {
		word.Sounds = append(word.Sounds, Sound{sound, at, at + each})
		at += each
	}
	word.To = at
	return Line{Words: []Word{word}, Long: at + after}
}

// taken is a creature's take of a line.
func taken(t *testing.T, table string, line Line) *Take {
	t.Helper()
	made, err := Speak(tableOf(t, table), line)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestWhatIsWrittenIsTakenApart
//
//	tests: sounds.spelt, sounds.begins
//	behaviour: a sound written with marks is the sound, two written as one are
//	  two, and a mark of stress is heard
//	ft:id=bioforms.speech.what_is_written_is_taken_apart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestWhatIsWrittenIsTakenApart(t *testing.T) {
	book, err := theSounds()
	if err != nil {
		t.Fatal(err)
	}
	for written, want := range map[string]struct {
		shapes string
		stress float64
	}{"m": {"shut", 0}, "uː": {"oo", 0}, "ˈaɪ": {"ah ee", 1}, "tʃ": {"ridge hush", 0},
		"d͡ʒ": {"ridge hush", 0}, "ˌoʊ": {"oh oh", .5}, "pʰ": {"shut", 0}, "l̩": {"ridge", 0}} {
		shapes, stress, err := book.spelt(written)
		if err != nil {
			t.Errorf("%q: %v", written, err)
			continue
		}
		var names []string
		for _, shape := range shapes {
			names = append(names, shape.Name)
		}
		if got := strings.Join(names, " "); got != want.shapes || stress != want.stress {
			t.Errorf("%q is %s, said by %g", written, got, stress)
		}
	}
}

// TestWhatIsNoSoundIsRefused
//
//	tests: sounds.spelt
//	behaviour: what the alphabet has no such letter for is refused, and the
//	  refusal says which letter
//	anti-test of: TestWhatIsWrittenIsTakenApart
//	ft:id=bioforms.speech.what_is_no_sound_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestWhatIsNoSoundIsRefused(t *testing.T) {
	book, err := theSounds()
	if err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []string{"7", "a7", "", "ˈ"} {
		if _, _, err := book.spelt(wrong); err == nil {
			t.Errorf("%q was taken for a sound", wrong)
		} else if !strings.Contains(err.Error(), "7") && strings.Contains(wrong, "7") {
			t.Errorf("%q: %v does not say what is wrong", wrong, err)
		}
	}
}

// openAtMost is how far a control is open at its least open, in the keys near a
// closure, for the closure and the phase of a film where that is worst.
func openAtMost(t *testing.T, table *Table, line Line, control string,
	amount func(at float64) float64,
) float64 {
	t.Helper()
	const pictures, phases, beside = 24, 7, .03
	closures, err := table.Closures(line)
	if err != nil {
		t.Fatal(err)
	}
	if len(closures) == 0 {
		t.Fatal("the line has no closure")
	}
	worst := 0.0
	for _, one := range closures {
		for phase := range phases {
			best := math.Inf(1)
			for picture := range int(line.Long * pictures) {
				at := (float64(picture) + float64(phase)/phases) / pictures
				if at >= one.From-beside && at <= one.To+beside {
					best = min(best, math.Abs(amount(at)-one.Held[control]))
				}
			}
			worst = max(worst, best)
		}
	}
	return worst
}

// TestAClosingSoundAlwaysLands
//
//	tests: Take.landed, Take.At, Table.Closures
//	behaviour: however fast the sounds go by, some picture of a film of 24 a
//	  second has the lips and the jaw shut for each closing sound, wherever its
//	  pictures fall
//	ft:id=bioforms.speech.a_closing_sound_always_lands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAClosingSoundAlwaysLands(t *testing.T) {
	const slight = .02
	for _, each := range []float64{.035, .06, .12, .3} {
		line := said(each, "a", "p", "a", "m", "a", "b", "u")
		take := taken(t, lipped, line)
		for _, control := range []string{"jaw", "apart"} {
			open := openAtMost(t, take.table, line, control,
				func(at float64) float64 { return take.At(at)[control] })
			if open > slight {
				t.Errorf("sounds of %g s: %s stays open by %.3f", each, control, open)
			}
		}
	}
}

// TestAPullAloneShutsNoLips
//
//	tests: Take.pulled
//	behaviour: where sounds only pull on each other, as they do before they are made
//	  to land, a quick closing sound never shuts the lips, and the ruler finds it
//	anti-test of: TestAClosingSoundAlwaysLands
//	ft:id=bioforms.speech.a_pull_alone_shuts_no_lips
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPullAloneShutsNoLips(t *testing.T) {
	line := said(.05, "a", "p", "a", "m", "a")
	take := taken(t, lipped, line)
	open := openAtMost(t, take.table, line, "apart",
		func(at float64) float64 { return take.pulled("apart", at) })
	if open < .1 {
		t.Errorf("the lips are open by only %.3f", open)
	}
}

// TestAFastSoundFallsShort
//
//	tests: Take.pulled, Take.target
//	behaviour: a vowel with time gets as far as it goes, one that is held farther,
//	  and a quick one between two others falls well short
//	ft:id=bioforms.speech.a_fast_sound_falls_short
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFastSoundFallsShort(t *testing.T) {
	widest := func(each float64) float64 {
		line := said(each, "s", "a", "s")
		take, most := taken(t, lipped, line), 0.0
		for at := 0.0; at < line.Long; at += .005 {
			most = max(most, take.At(at)["jaw"])
		}
		return most
	}
	const talks = .3 * .9 // of a vowel nobody leans on
	quick, whole, held := widest(.05), widest(.24), widest(1.2)
	if quick > .65*talks || quick < .15*talks {
		t.Errorf("a quick vowel opens %.3f, of %.3f", quick, talks)
	}
	if whole < .9*talks || whole > 1.05*talks {
		t.Errorf("a vowel with time opens %.3f, of %.3f", whole, talks)
	}
	if held < 1.15*talks {
		t.Errorf("a held vowel opens %.3f, and one with time %.3f", held, whole)
	}
}

// TestLipsAreEarly
//
//	tests: part.reaches, Take.pulled
//	behaviour: the lips of an OO are partly round when the T before it begins, and
//	  before its jaw has begun; and those of an M go on being round
//	ft:id=bioforms.speech.lips_are_early
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestLipsAreEarly(t *testing.T) {
	const each, begins = .1, 1.0
	two := taken(t, lipped, said(each, "t", "u"))
	if round := two.At(begins)["round"]; round < .15 {
		t.Errorf("the lips are round by %.2f as the T begins", round)
	}
	const late = begins + each // where the vowel begins
	if round := two.At(late)["round"]; round < .6 {
		t.Errorf("the lips are round by %.2f as the vowel begins", round)
	}
	plain := taken(t, lipped, said(each, "t", "a"))
	if round := plain.At(late)["round"]; round > .02 {
		t.Errorf("the lips are round by %.2f for no reason", round)
	}
}

// TestTheJawGoesWithTheVoice
//
//	tests: Take.target, Line.voice
//	behaviour: a loud vowel opens the jaw farther than a soft one, a high one
//	  farther than a low one, and none past the most it goes
//	ft:id=bioforms.speech.the_jaw_goes_with_the_voice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheJawGoesWithTheVoice(t *testing.T) {
	widest := func(level, pitch float64) float64 {
		line := said(1.5, "ˈa")
		for at := 0.0; at < line.Long; at += .01 {
			moment := Moment{At: at}
			if at > 1 && at < 2.5 {
				moment.Level, moment.Pitch = level, pitch
			}
			line.Voice = append(line.Voice, moment)
		}
		return taken(t, lipped, line).At(1.8)["jaw"]
	}
	soft, loud, high, most := widest(.2, 0), widest(.9, 0), widest(.9, 12), widest(1, 40)
	if loud < 1.3*soft {
		t.Errorf("a loud vowel opens %.3f, and a soft one %.3f", loud, soft)
	}
	if high < 1.05*loud {
		t.Errorf("a high vowel opens %.3f, and a low one %.3f", high, loud)
	}
	if most > .8 {
		t.Errorf("the jaw opens %.3f, and goes to .8", most)
	}
}

// TestAVoiceMeasuredSeldomIsStillAVoice
//
//	tests: Line.voice, Line.moment
//	behaviour: a voice with a moment every fifth of a second moves the jaw as the
//	  same voice does with one every hundredth, and is silent past its ends
//	ft:id=bioforms.speech.a_voice_measured_seldom_is_still_a_voice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAVoiceMeasuredSeldomIsStillAVoice(t *testing.T) {
	measured := func(every float64) Line {
		line := said(1.5, "a")
		for i := range int(1/every) + 1 {
			at := float64(i) * every
			line.Voice = append(line.Voice, Moment{At: 1.2 + at, Level: .3 + .5*at, Pitch: 4 * at})
		}
		return line
	}
	often, seldom := taken(t, lipped, measured(.01)), taken(t, lipped, measured(.2))
	for at := 1.25; at < 2.15; at += .01 {
		if off := math.Abs(often.At(at)["jaw"] - seldom.At(at)["jaw"]); off > .01 {
			t.Fatalf("at %.2f s the jaw is off by %.3f", at, off)
		}
	}
	for _, at := range []float64{.5, 2.6} {
		if level, _, known := measured(.2).voice(at, .06); level != 0 || !known {
			t.Errorf("at %g s, past its ends, the voice is %g", at, level)
		}
	}
}

// TestAMouthIsQuietAtRest
//
//	tests: sounds.spansOf, Take.At, Take.Breath
//	behaviour: before and after a line the mouth does nothing, but for a breath
//	  before each phrase, which fills the lungs that the phrase empties
//	ft:id=bioforms.speech.a_mouth_is_quiet_at_rest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAMouthIsQuietAtRest(t *testing.T) {
	take := taken(t, lipped, boats(t))
	for _, at := range []float64{0, .05, 5.6, 6} {
		for _, control := range take.mouth {
			if moves := take.At(at)[control]; moves > .02 {
				t.Errorf("at %g s, in silence, %s is at %.3f", at, control, moves)
			}
		}
	}
	const inhaling, begun, ended = .55, .80, 2.94
	if apart := take.At(inhaling)["apart"]; apart < .25 {
		t.Errorf("the lips are apart by %.2f to breathe in", apart)
	}
	if full := take.Breath(begun); full < .99 {
		t.Errorf("the lungs are %.2f full as the phrase begins", full)
	}
	if left := take.Breath(ended); left > .8 || left < .1 {
		t.Errorf("the lungs are %.2f full at the phrase's end", left)
	}
	for at := 0.0; at < take.Long(); at += .01 {
		if by := math.Abs(take.Breath(at+.01) - take.Breath(at)); by > .06 {
			t.Fatalf("the breath jumps by %.2f at %.2f s", by, at)
		}
	}
}

// TestAFaceGoesWithTheVoice
//
//	tests: Take.stresses, Take.blinking, Take.lively
//	behaviour: each phrase has a syllable the brows go with, no two so near that
//	  they flutter, and the eyes blink in the pause between
//	ft:id=bioforms.speech.a_face_goes_with_the_voice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFaceGoesWithTheVoice(t *testing.T) {
	take := taken(t, lipped, boats(t))
	for _, phrase := range take.phrases {
		most := 0.0
		for at := phrase.from; at < phrase.to; at += .01 {
			most = max(most, take.At(at)["brow"])
		}
		if most < .15 {
			t.Errorf("from %.2f to %.2f s the brow moves %.2f", phrase.from, phrase.to, most)
		}
	}
	for i := 1; i < len(take.accents); i++ {
		if near := take.accents[i].at - take.accents[i-1].at; near < .55 {
			t.Errorf("two syllables are leant on %.2f s apart", near)
		}
	}
	shut := 0.0
	for at := 2.94; at < 3.70; at += .01 {
		shut = max(shut, take.At(at)["lids"])
	}
	if shut < .95 {
		t.Errorf("the eyes shut by %.2f in the pause", shut)
	}
}

// TestAJawAloneMayTalk
//
//	tests: Table.Check, Table.asked, Speak
//	behaviour: a creature that has said no more than how its jaw opens says the
//	  same line: open for the vowels, shut for each M and B, and with nothing else
//	ft:id=bioforms.speech.a_jaw_alone_may_talk
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAJawAloneMayTalk(t *testing.T) {
	line := boats(t)
	take := taken(t, least, line)
	open := openAtMost(t, take.table, line, "beak",
		func(at float64) float64 { return take.At(at)["beak"] })
	if open > .01 {
		t.Errorf("the beak stays open by %.3f at a closing sound", open)
	}
	const five = 1.94 // seconds, in the widest of the line
	moves := take.At(five)
	if moves["beak"] < .10 || len(moves) != 1 {
		t.Errorf("in the vowel of five it does %v", moves)
	}
}

// TestATableNobodyCouldFollowIsRefused
//
//	tests: ReadTable, Table.Check
//	behaviour: a table without a jaw, with one that opens past its most, with a
//	  shape there is none of, a control past its range or a word it does not know
//	  is refused, and says so by its name
//	anti-test of: TestAJawAloneMayTalk
//	ft:id=bioforms.speech.a_table_nobody_could_follow_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATableNobodyCouldFollowIsRefused(t *testing.T) {
	for _, wrong := range []string{
		"tongue: {lift: tip}",
		"jaw: {control: jaw}",
		"jaw: {control: jaw, talks: 2, most: 1}",
		"jaw: {control: jaw, talks: -1, most: 1}",
		least + "\ntongue: {lift: tip, share: 3}",
		least + "\nshapes: {yawn: {apart: 1}}",
		least + "\nshapes: {ah: {apart: 1.5}}",
		least + "\nlives: {stress: {brow: -1}}",
		least + "\nteeth: 32",
	} {
		if _, err := ReadTable("wrong.yaml", []byte(wrong)); err == nil {
			t.Errorf("%q was taken", wrong)
		} else if !strings.Contains(err.Error(), "wrong.yaml") {
			t.Errorf("%q: %v does not say which table", wrong, err)
		}
	}
}

// performance is what slayer's stem-performance writes, cut short: two voices,
// and for each the loudness that was measured.
const performance = `{"clock": {"duration": 2}, "performers": [
 {"id": "lead", "evidence": {"path": "x"}, "gateDb": -50, "jaw": [{"at": 0, "gape": 0.1}],
  "words": [{"text": "a", "start": 0.5, "end": 1, "phones": [{"phone": "ɐ", "start": 0.5, "end": 1}]}],
  "articulation": [{"at": 0, "rmsDb": -80}, {"at": 0.7, "rmsDb": -20}, {"at": 1.5, "rmsDb": -35}]},
 {"id": "other", "words": []}]}`

// TestAPerformanceIsRead
//
//	tests: ReadLine, timedLine.line
//	behaviour: what the stem's own program writes is read as it is, by the
//	  performer's id, with silence at nought and the loudest moment at one
//	ft:id=bioforms.speech.a_performance_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPerformanceIsRead(t *testing.T) {
	line, err := ReadLine([]byte(performance), "lead")
	if err != nil {
		t.Fatal(err)
	}
	if line.Long != 2 || len(line.Words) != 1 || line.Words[0].Sounds[0].Written != "ɐ" {
		t.Errorf("the line is %+v", line)
	}
	if len(line.Voice) != 3 || line.Voice[0].Level != 0 || line.Voice[1].Level != 1 ||
		math.Abs(line.Voice[2].Level-.5) > 1e-9 {
		t.Errorf("the voice is %+v", line.Voice)
	}
}

// TestALineOutOfTimeIsRefused
//
//	tests: ReadLine, Line.Check, Speak, Take.Keys
//	behaviour: a performer who is not there, times that go back, a word with no
//	  sounds and no voice to go by, and keys too far apart to see a closure in are
//	  each refused
//	anti-test of: TestAPerformanceIsRead
//	ft:id=bioforms.speech.a_line_out_of_time_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALineOutOfTimeIsRefused(t *testing.T) {
	if _, err := ReadLine([]byte(performance), "nobody"); err == nil {
		t.Error("a performer who is not there was read")
	}
	for _, raw := range []string{
		"words: [{text: a, start: 1, end: 2}]\nduration: 3",
		"words: [{text: a, start: 2, end: 1, phones: [{phone: a, start: 2, end: 1}]}]",
		"words: [{text: a, start: 1, end: 2, phones: [{phone: a, start: 0, end: 2}]}]",
		"words: [{text: a, start: 1, end: 9, phones: [{phone: a, start: 1, end: .nan}]}]",
		"words: []",
	} {
		if _, err := ReadLine([]byte(raw), ""); err == nil {
			t.Errorf("%q was read", raw)
		}
	}
	take := taken(t, least, boats(t))
	for _, every := range []float64{0, .1, math.NaN()} {
		if _, err := take.Keys(every); err == nil {
			t.Errorf("keys %g s apart were made", every)
		}
	}
	if keys, err := take.Keys(1. / 24); err != nil || len(keys) != 145 || keys[144].At != 6 {
		t.Errorf("a film's keys are %d, %v", len(keys), err)
	}
}
