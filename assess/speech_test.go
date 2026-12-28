// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/bioforms/speech"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/manufactory/manufacture"
)

// picture is one of a film of 24 a second, in seconds.
const picture = 1. / 24

// longTalk is somebody who talks for five seconds and a half with no pause, and
// then says nothing for three.
func longTalk() speech.Line {
	const begins, each, words, after = 1, .11, 10, 3 // seconds, but for the words
	line, at := speech.Line{}, float64(begins)
	for range words {
		word := speech.Word{Text: "maybe", From: at}
		for _, sound := range []string{"m", "ˈeɪ", "b", "iː", "s"} {
			word.Sounds = append(word.Sounds, speech.Sound{Written: sound, From: at, To: at + each})
			at += each
		}
		word.To = at
		line.Words = append(line.Words, word)
	}
	line.Long = at + after
	return line
}

// talking is a face that says the long talk by a table, as the library makes it.
func talking(t *testing.T, table *speech.Table, err error) assess.SpokenPart {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	line := longTalk()
	take, err := speech.Speak(table, line)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := take.Keys(picture)
	if err != nil {
		t.Fatal(err)
	}
	return assess.SpokenPart{Line: line, Table: table, Keys: keys}
}

// speechFound are the codes that a face is found with, and what was said of it.
func speechFound(t *testing.T, part assess.SpokenPart) map[string]string {
	t.Helper()
	suite, err := assess.SpeechSuite()
	if err != nil {
		t.Fatal(err)
	}
	subject, err := assess.SpokenSubject(part)
	if err != nil {
		t.Fatal(err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		t.Fatal(err)
	}
	made := map[string]string{}
	for _, finding := range report.Findings() {
		made[finding.Code] += finding.Message + "; " + finding.Hint
	}
	return made
}

// TestATakeOfTheLibrarysIsSound
//
//	tests: SpeechSuite, visage.Speech, manufacture.MosasaurSpeech
//	behaviour: what the library makes of a line has no finding, for a human face
//	  and for a mosasaur's jaw
//	ft:id=assess.speech.a_take_of_the_librarys_is_sound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATakeOfTheLibrarysIsSound(t *testing.T) {
	human, err := visage.Speech()
	if found := speechFound(t, talking(t, human, err)); len(found) > 0 {
		t.Errorf("a human face: %v", found)
	}
	mosasaur, err := manufacture.MosasaurSpeech()
	if found := speechFound(t, talking(t, mosasaur, err)); len(found) > 0 {
		t.Errorf("a mosasaur: %v", found)
	}
}

// TestEachFaultOfATalkingFaceIsFound
//
//	tests: SpeechSuite, unshut, fluttering, pastRange, deadFaced, restless
//	behaviour: a mouth that is never shut, one that chatters, a jaw past its range,
//	  a face that is still and a mouth that goes on in a silence are each found by
//	  their own code and by no other, with a hint
//	anti-test of: TestATakeOfTheLibrarysIsSound
//	ft:id=assess.speech.each_fault_of_a_talking_face_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestEachFaultOfATalkingFaceIsFound(t *testing.T) {
	const over, quiet = 6.5, 7 // seconds, when the talk is over, and well after it
	for code, spoils := range map[string]func(number int, key speech.Key){
		assess.CodeLipsOpen: func(_ int, key speech.Key) {
			key.Moves["lips-part"] = max(key.Moves["lips-part"], .3)
		},
		assess.CodeMouthFlutters: func(number int, key speech.Key) {
			if key.At > 1 && key.At < over {
				key.Moves["pucker"] = .4 * float64(number%2)
			}
		},
		assess.CodePastRange: func(_ int, key speech.Key) { key.Moves["cheeks-up"] = 1.3 },
		assess.CodeDeadFace: func(_ int, key speech.Key) {
			for _, control := range []string{"brow-inner-up", "brow-outer-up", "lids-up", "cheeks-up",
				"eyes-shut"} {
				key.Moves[control] = 0
			}
		},
		assess.CodeRestless: func(_ int, key speech.Key) {
			if key.At > quiet {
				key.Moves["jaw-open"] = .2 + .1*math.Sin(key.At)
			}
		},
	} {
		human, err := visage.Speech()
		part := talking(t, human, err)
		for number, key := range part.Keys {
			spoils(number, key)
		}
		found := speechFound(t, part)
		if code == assess.CodeLipsOpen {
			delete(found, assess.CodeRestless) // the lips never close in a silence either
		}
		if said, is := found[code]; !is || len(found) != 1 || strings.HasSuffix(said, "; ") {
			t.Errorf("%s: %v", code, found)
		}
	}
}

// TestKeysFarApartMissAClosure
//
//	tests: unshut
//	behaviour: keys of the library's own take that lie so far apart that none is
//	  near a closing sound are found, and the hint says how near they must be
//	anti-test of: TestATakeOfTheLibrarysIsSound
//	ft:id=assess.speech.keys_far_apart_miss_a_closure
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestKeysFarApartMissAClosure(t *testing.T) {
	human, err := visage.Speech()
	part := talking(t, human, err)
	const every = 12 // half a second
	var few []speech.Key
	for i := 0; i < len(part.Keys); i += every {
		few = append(few, part.Keys[i])
	}
	part.Keys = few
	if said := speechFound(t, part)[assess.CodeLipsOpen]; !strings.Contains(said, "0.0417 s") {
		t.Errorf("it says %q", said)
	}
}

// TestAFaceWithNothingToSayIsRefused
//
//	tests: SpokenSubject
//	behaviour: no table, no keys or a line that is out of time is no subject
//	anti-test of: TestATakeOfTheLibrarysIsSound
//	ft:id=assess.speech.a_face_with_nothing_to_say_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFaceWithNothingToSayIsRefused(t *testing.T) {
	human, err := visage.Speech()
	whole := talking(t, human, err)
	mute, still, late := whole, whole, whole
	mute.Table, still.Keys, late.Line = nil, whole.Keys[:1], speech.Line{Long: math.NaN()}
	for i, part := range []assess.SpokenPart{mute, still, late} {
		if _, err := assess.SpokenSubject(part); err == nil {
			t.Errorf("part %d was taken", i)
		}
	}
}

// TestTheLeastTheGuideGivesTalks
//
//	tests: speechGuide, SpeechExample
//	behaviour: the example in the guide is a whole table, each preset makes one and
//	  both ends of each key do, and what each says is sound
//	ft:id=assess.speech_guide.the_least_the_guide_gives_talks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestTheLeastTheGuideGivesTalks(t *testing.T) {
	made := func(values map[string]float64) *speech.Table {
		table, err := speech.ReadTable("the example", []byte(assess.SpeechExample))
		if err != nil {
			t.Fatal(err)
		}
		for name, value := range values {
			switch name {
			case "talks":
				table.Jaw.Talks = value
			case "most":
				table.Jaw.Most = value
			case "share":
				table.Tongue.Share = value
			}
		}
		return table
	}
	if found := speechFound(t, talking(t, made(nil), nil)); len(found) > 0 {
		t.Errorf("the example: %v", found)
	}
	guide := guided(t, assess.GuideSpeech)
	for _, preset := range guide.Presets {
		if found := speechFound(t, talking(t, made(spelt(preset.Values)), nil)); len(found) > 0 {
			t.Errorf("%s: %v", preset.Name, found)
		}
	}
	for _, param := range guide.Params {
		if param.Name == "most" {
			continue // it has to be more than talks is, and the check says so
		}
		for _, end := range []float64{param.Min, param.Max} {
			if err := made(map[string]float64{param.Name: end, "most": 2}).Check(); err != nil {
				t.Errorf("the guide offers %s %g: %v", param.Name, end, err)
			}
		}
	}
}
