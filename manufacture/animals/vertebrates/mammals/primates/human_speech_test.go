// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/bioforms/speech"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
)

// humSays is a second of AH and a second of M, a second into a line of four.
func humSays(t *testing.T) *speech.Take {
	t.Helper()
	table, err := visage.Speech()
	if err != nil {
		t.Fatal(err)
	}
	take, err := speech.Speak(table, speech.Line{Long: 4, Words: []speech.Word{{Text: "am",
		From: 1, To: 3, Sounds: []speech.Sound{{Written: "a", From: 1, To: 2},
			{Written: "m", From: 2, To: 3}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return take
}

// TestATakeIsAClipOfAnAdult
//
//	tests: SpokenKeys
//	behaviour: the keys of a take make a clip as long as the line, in which the jaw
//	  is open for the AH and shut for the M, and the body does what it was given
//	ft:id=manufacture.primates.human_speech.a_take_is_a_clip_of_an_adult
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATakeIsAClipOfAnAdult(t *testing.T) {
	const picture, nods = 1. / 24, .1 // seconds, and radians
	take := humSays(t)
	keys, err := SpokenKeys(take, picture, func(seconds float64) skeleton.Pose {
		return skeleton.Pose{}.With("head", skeleton.NewTurn(maths.XAxis, nods*take.Breath(seconds)))
	})
	if err != nil {
		t.Fatal(err)
	}
	adult := headed(t, visage.Person{}).RestSkeleton()
	clip, err := adult.NewPoseClip(keys)
	if err != nil {
		t.Fatal(err)
	}
	if clip.Duration() != 4*time.Second {
		t.Errorf("the clip lasts %v", clip.Duration())
	}
	for _, one := range []struct{ at, low, high float64 }{{1.5, .25, .4}, {2.5, 0, .01}} {
		pose := clip.At(time.Duration(one.at * float64(time.Second)))
		head, want := turned(t, adult, pose, "head"), nods*take.Breath(one.at)
		if math.Abs(head-want) > .002 {
			t.Errorf("at %g s the head is turned by %.3f, not %.3f", one.at, head, want)
		}
		// the face's bones turn with the head, and then on their own
		jaw := (turned(t, adult, pose, faceBone+"jaw-open") - head) / faceTurn
		if jaw < one.low || jaw > one.high {
			t.Errorf("at %g s the jaw is open by %.3f", one.at, jaw)
		}
	}
}

// turned is how far a bone is turned in a pose, in radians.
func turned(t *testing.T, bones *skeleton.Skeleton, pose skeleton.Pose, name string) float64 {
	t.Helper()
	number, is := bones.Find(name)
	if !is {
		t.Fatalf("no bone called %s", name)
	}
	ahead := bones.Frames(pose)[number].Direction(maths.ZAxis)
	return math.Acos(min(1, ahead.Dot(maths.ZAxis)))
}

// TestATakeOfAnotherCreatureIsNotAFace
//
//	tests: SpokenKeys
//	behaviour: a take by a table that is not the human one asks for what a human
//	  face has not got, and is refused, as are keys a second apart
//	anti-test of: TestATakeIsAClipOfAnAdult
//	ft:id=manufacture.primates.human_speech.a_take_of_another_creature_is_not_a_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATakeOfAnotherCreatureIsNotAFace(t *testing.T) {
	const picture = 1. / 24
	beaked, err := speech.ReadTable("a beak", []byte("jaw: {control: beak, talks: 0.2, most: 0.5}"))
	if err != nil {
		t.Fatal(err)
	}
	take, err := speech.Speak(beaked, speech.Line{Long: 2, Words: []speech.Word{{Text: "a", From: 1,
		To: 2, Sounds: []speech.Sound{{Written: "a", From: 1, To: 2}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SpokenKeys(take, picture, nil); err == nil {
		t.Error("a beak was put on a human face")
	}
	if _, err := SpokenKeys(humSays(t), 1, nil); err == nil {
		t.Error("keys a second apart were made")
	}
}
