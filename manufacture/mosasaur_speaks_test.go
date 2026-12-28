// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/speech"
)

// mosasaurSays is a mosasaur's take of one word of sounds, a second long each.
func mosasaurSays(t *testing.T, sounds ...string) *speech.Take {
	t.Helper()
	table, err := MosasaurSpeech()
	if err != nil {
		t.Fatal(err)
	}
	word := speech.Word{Text: "a word", From: 1}
	for i, sound := range sounds {
		at := 1 + float64(i)
		word.Sounds = append(word.Sounds, speech.Sound{Written: sound, From: at, To: at + 1})
		word.To = at + 1
	}
	take, err := speech.Speak(table, speech.Line{Words: []speech.Word{word}, Long: word.To + 1})
	if err != nil {
		t.Fatal(err)
	}
	return take
}

// TestAMosasaurSaysTheSoundsOfAHuman
//
//	tests: MosasaurSpeech, MosasaurSkinPose.Saying
//	behaviour: by a table of a jaw and a tongue the animal opens for an AH, shuts
//	  for an M and lifts its tongue for an L, and what else its pose does stays
//	ft:id=manufacture.mosasaur_speaks.a_mosasaur_says_the_sounds_of_a_human
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAMosasaurSaysTheSoundsOfAHuman(t *testing.T) {
	take := mosasaurSays(t, "a", "m", "l")
	swims := MosasaurSkinPose{Phase: .3, Amplitude: .2}
	open, shut, lifts := swims.Saying(take, 1.5), swims.Saying(take, 2.5), swims.Saying(take, 3.5)
	if open.Gape < .3 || shut.Gape > .001 {
		t.Errorf("it opens %.3f for an AH and %.3f for an M", open.Gape, shut.Gape)
	}
	if lifts.Speech.TongueLift < .4 || open.Speech.TongueLift > .05 {
		t.Errorf("its tongue lifts %.2f for an L and %.2f for an AH", lifts.Speech.TongueLift,
			open.Speech.TongueLift)
	}
	for _, pose := range []MosasaurSkinPose{open, shut, lifts} {
		if pose.Phase != swims.Phase || pose.Amplitude != swims.Amplitude {
			t.Error("to talk stopped it swimming")
		}
		if err := pose.check(); err != nil {
			t.Error(err)
		}
	}
}

// TestAShoutIsNotPastTheHinge
//
//	tests: MosasaurSpeech, MosasaurSkinPose.Saying, MosasaurSkinPose.check
//	behaviour: the loudest and highest vowel there is opens the animal's jaw farther
//	  than a quiet one and no farther than its hinge lets it, and the hinge does
//	  refuse a jaw that goes past that
//	anti-test of: TestAMosasaurSaysTheSoundsOfAHuman
//	ft:id=manufacture.mosasaur_speaks.a_shout_is_not_past_the_hinge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAShoutIsNotPastTheHinge(t *testing.T) {
	table, err := MosasaurSpeech()
	if err != nil {
		t.Fatal(err)
	}
	line := speech.Line{Long: 4, Words: []speech.Word{{Text: "a", From: 1, To: 3,
		Sounds: []speech.Sound{{Written: "ˈa", From: 1, To: 3}}}},
		Voice: []speech.Moment{{At: 1, Level: 1, Pitch: 60}, {At: 3, Level: 1, Pitch: 60}}}
	take, err := speech.Speak(table, line)
	if err != nil {
		t.Fatal(err)
	}
	shout := MosasaurSkinPose{}.Saying(take, 2)
	if err := shout.check(); err != nil || shout.Gape < 1.5*table.Jaw.Talks {
		t.Errorf("a shout opens it %.3f, %v", shout.Gape, err)
	}
	const slight = .02 // radians past the most of the table
	if (MosasaurSkinPose{Gape: table.Jaw.Most + slight}).check() == nil {
		t.Error("the table stops well short of the hinge")
	}
}
