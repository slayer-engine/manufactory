// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/speech"
	"github.com/slayer-engine/scrith/maths"
)

// saying is a head that has said one sound for a second, in the middle of it.
func saying(t *testing.T, head *Head, sound string) *Head {
	t.Helper()
	table, err := Speech()
	if err != nil {
		t.Fatal(err)
	}
	const from, to = 1, 2
	take, err := speech.Speak(table, speech.Line{Long: 3, Words: []speech.Word{{Text: sound,
		From: from, To: to, Sounds: []speech.Sound{{Written: sound, From: from, To: to}}}}})
	if err != nil {
		t.Fatal(err)
	}
	made, err := head.Express(Saying(take, (from+to)/2.))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// lipAt is where one of the places of a mouth is on the left.
func lipAt(head *Head, name string) maths.Vec {
	shaper := head.book.shaper
	return shaper.probe.At(head.net)[2*shaper.number[name]+left]
}

// between is how far apart the lips are in the middle and beside it, in
// millimetres: the wider of the two.
func between(head *Head) float64 {
	middle := lipAt(head, "line-top").Y - lipAt(head, "line-low").Y
	beside := lipAt(head, "line-top-side").Y - lipAt(head, "line-low-side").Y
	return max(middle, beside)
}

// speakers are some people nobody is.
func speakers(t *testing.T) []*Head {
	t.Helper()
	return []*Head{somebody(t, 7, 0), somebody(t, 8, 1), somebody(t, 21, .5)}
}

// TestAnMShutsTheLips
//
//	tests: Speech, Saying
//	behaviour: for M, B and P the lips of anybody are as near together as at rest,
//	  or nearer
//	ft:id=bioforms.visage.an_m_shuts_the_lips
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnMShutsTheLips(t *testing.T) {
	const slight = .15 // millimetres
	for i, head := range speakers(t) {
		rest := between(head)
		for _, sound := range []string{"m", "b", "p"} {
			if open := between(saying(t, head, sound)); open > rest+slight {
				t.Errorf("speaker %d: %s leaves the lips %.2f mm apart, and rest %.2f", i, sound,
					open, rest)
			}
		}
	}
}

// TestAnAhOpensThem
//
//	tests: Speech, Saying
//	behaviour: the ruler finds the lips apart for an AH by a finger's breadth, and
//	  for every other vowel by less, though not by nothing
//	anti-test of: TestAnMShutsTheLips
//	ft:id=bioforms.visage.an_ah_opens_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnAhOpensThem(t *testing.T) {
	const finger, wide, some = 9, 24, 2 // millimetres
	for i, head := range speakers(t) {
		ah := between(saying(t, head, "a"))
		if ah < finger || ah > wide {
			t.Errorf("speaker %d: an AH opens the lips %.1f mm", i, ah)
		}
		for _, sound := range []string{"i", "u", "ə", "o"} {
			if open := between(saying(t, head, sound)); open < some || open > ah {
				t.Errorf("speaker %d: %s opens the lips %.1f mm, and AH %.1f", i, sound, open, ah)
			}
		}
	}
}

// TestAnFIsOnTheTeeth
//
//	tests: Saying, Head.Express, Head.Landmarks
//	behaviour: for F and V the edge of the lower lip comes within a millimetre or
//	  two of the edge of the upper teeth, and the upper lip leaves that edge seen;
//	  for an M it does neither
//	ft:id=bioforms.visage.an_f_is_on_the_teeth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnFIsOnTheTeeth(t *testing.T) {
	const touches, seen = 2.2, .6 // millimetres
	for i, head := range speakers(t) {
		teeth := head.Landmarks()["teeth-line"]
		for _, sound := range []string{"f", "v"} {
			made := saying(t, head, sound)
			if off := lipAt(made, "line-low").Sub(teeth); math.Hypot(off.Y, off.Z) > touches {
				t.Errorf("speaker %d: in %s the lower lip is off the teeth by %.1f", i, sound, off)
			}
			if over := lipAt(made, "line-top").Y - teeth.Y; over < seen {
				t.Errorf("speaker %d: in %s the upper lip hides the teeth by %.1f mm", i, sound, -over)
			}
		}
		if off := lipAt(saying(t, head, "m"), "line-low").Sub(teeth); math.Hypot(off.Y, off.Z) < touches {
			t.Errorf("speaker %d: in an M the lower lip is on the teeth", i)
		}
	}
}

// TestAnOoIsRound
//
//	tests: Speech, Saying
//	behaviour: an OO draws the corners in by a centimetre or so in all and the lips
//	  ahead, and an EE draws them out
//	ft:id=bioforms.visage.an_oo_is_round
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnOoIsRound(t *testing.T) {
	const in, out, ahead = 6, 1.5, 3 // millimetres, on one side
	for i, head := range speakers(t) {
		rest := lipAt(head, "corner").X
		oo, ee := saying(t, head, "u"), saying(t, head, "i")
		if by := rest - lipAt(oo, "corner").X; by < in {
			t.Errorf("speaker %d: an OO draws the corner in by %.1f mm", i, by)
		}
		if by := lipAt(oo, "upper-full").Z - lipAt(head, "upper-full").Z; by < ahead {
			t.Errorf("speaker %d: an OO puts the lips out by %.1f mm", i, by)
		}
		if by := lipAt(ee, "corner").X - rest; by < out {
			t.Errorf("speaker %d: an EE draws the corner out by %.1f mm", i, by)
		}
	}
}

// lump is how much farther in the lining of a mouth goes behind its corner than
// the corner does itself, in millimetres.
func lump(head *Head, net []maths.Vec) float64 {
	const edge, last = 3, 7 // rings: where the red begins, and behind the lips
	rings := head.book.shaper.mould.frame.rings["mouth"][left]
	farthest := math.Inf(-1)
	for _, ring := range rings[edge+1 : last+1] {
		farthest = max(farthest, net[rings[edge][0]].X-net[ring[0]].X)
	}
	return farthest
}

// TestAPursedCornerHasNoLumpInside
//
//	tests: Head.Express
//	behaviour: when lips are drawn together what is behind their corner goes with
//	  it and less, so that nothing hangs into the open mouth there
//	ft:id=bioforms.visage.a_pursed_corner_has_no_lump_inside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPursedCornerHasNoLumpInside(t *testing.T) {
	const slight = 2 // millimetres
	for i, head := range speakers(t) {
		for _, action := range []string{"pucker", "funnel"} {
			made, err := head.Express(Expression{Actions: map[string]float64{action: 1}})
			if err != nil {
				t.Fatal(err)
			}
			if in := lump(made, made.net); in > slight {
				t.Errorf("speaker %d: %s leaves a lump of %.1f mm behind the corner", i, action, in)
			}
		}
	}
}

// TestALumpInsideIsFound
//
//	tests: lump
//	behaviour: the ruler finds the point behind the corner when it hangs in as far
//	  as it did when the whole of the corner's move was asked of it
//	anti-test of: TestAPursedCornerHasNoLumpInside
//	ft:id=bioforms.visage.a_lump_inside_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALumpInsideIsFound(t *testing.T) {
	const inner, hung = 6, 5 // the ring, and millimetres
	head := somebody(t, 7, 0)
	net := slices.Clone(head.net)
	net[head.book.shaper.mould.frame.rings["mouth"][left][inner][0]].X -= hung
	if in := lump(head, net); in < hung {
		t.Errorf("it measures %.1f mm", in)
	}
}

// tipOf is the tip of a head's tongue.
func tipOf(t *testing.T, head *Head) maths.Vec {
	t.Helper()
	parts, err := head.Mouth()
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range parts {
		if part.Name == "tongue" {
			return part.Points[len(part.Points)-1]
		}
	}
	t.Fatal("there is no tongue")
	return maths.Vec{}
}

// TestATongueGoesToTheTeeth
//
//	tests: Head.tongued, reach.add, Head.Mouth
//	behaviour: for a TH the tip of the tongue is ahead of the upper teeth and under
//	  their edge, for L, T and N it is up behind them however far the jaw is down,
//	  and at rest it is neither
//	ft:id=bioforms.visage.a_tongue_goes_to_the_teeth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATongueGoesToTheTeeth(t *testing.T) {
	for i, head := range speakers(t) {
		teeth := head.Landmarks()["teeth-line"]
		if tip := tipOf(t, saying(t, head, "θ")); tip.Z < teeth.Z+1 || tip.Y > teeth.Y || tip.Y < teeth.Y-4 {
			t.Errorf("speaker %d: in a TH the tip is off the teeth's edge by %.1f", i, tip.Sub(teeth))
		}
		for _, sound := range []string{"l", "t", "n"} {
			tip := tipOf(t, saying(t, head, sound))
			if tip.Z > teeth.Z-5 || tip.Y < teeth.Y+3 {
				t.Errorf("speaker %d: in %s the tip is off the teeth's edge by %.1f", i, sound,
					tip.Sub(teeth))
			}
		}
		if tip := tipOf(t, head); tip.Z > teeth.Z-5 || tip.Y > teeth.Y-3 {
			t.Errorf("speaker %d: at rest the tip is off the teeth's edge by %.1f", i, tip.Sub(teeth))
		}
	}
}
