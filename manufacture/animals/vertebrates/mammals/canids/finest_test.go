// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package canids

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/mesh"
)

// TestHowThinAHairIsGoesByTheTime
//
//	tests: finest.at, finest.nearest, finest.checked
//	behaviour: the width is even between two rows, as the end rows have it outside them, and nought with no rows
//	ft:id=canids.finest.goes_by_the_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHowThinAHairIsGoesByTheTime(t *testing.T) {
	rows := finest{{1, .004}, {3, .001}}
	if err := rows.checked(); err != nil {
		t.Fatal(err)
	}
	for _, ask := range [][2]float64{{0, .004}, {1, .004}, {2, .0025}, {3, .001}, {9, .001}} {
		if got := rows.at(ask[0]); math.Abs(got-ask[1]) > 1e-12 {
			t.Errorf("at %g s it is %g m and not %g", ask[0], got, ask[1])
		}
	}
	if got := rows.nearest(); got != .001 {
		t.Errorf("at its nearest it is %g m", got)
	}
	if none := (finest{}); none.at(1) != 0 || none.nearest() != 0 {
		t.Error("with no rows a hair has a least width")
	}
}

// TestADogKeepsItsHairsAsItGoesFurtherOff
//
//	tests: Read, Specimen.Walker, Walker.Made
//	behaviour: a dog told to be drawn in wider hairs later on her way has every one of the same faces then, in every part of her, and her hairs are not as wide as they were
//	ft:id=canids.finest.same_hairs_further_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogKeepsItsHairsAsItGoesFurtherOff(t *testing.T) {
	raw := strings.Replace(twoDogs, "    walks:",
		"    finest: [[0, 0.001], [2, 0.004]]\n    walks:", 1)
	book, err := Read("two.yaml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	picked, err := book.New("first", Standing)
	if err != nil {
		t.Fatal(err)
	}
	dog, err := picked.Far().Walker(evenly(.5))
	if err != nil {
		t.Fatal(err)
	}
	near, _, err := dog.Made(0)
	if err != nil {
		t.Fatal(err)
	}
	far, _, err := dog.Made(2 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if len(near) != len(far) {
		t.Fatalf("%d parts near and %d far", len(near), len(far))
	}
	for i := range near {
		was, is := near[i].Shape.(*mesh.Mesh), far[i].Shape.(*mesh.Mesh)
		if !slices.Equal(was.Faces(), is.Faces()) {
			t.Errorf("her %s has other faces", near[i].Material.Name)
		}
	}
	thin, wide := widestHair(part(t, near, "fur")), widestHair(part(t, far, "fur"))
	if wide < 2*thin {
		t.Errorf("a wide hair is %.5f near and %.5f far", thin, wide)
	}
}

// widestHair is how far apart two corners of the ring of a coat's widest hair are.
func widestHair(coat *mesh.Mesh) float64 {
	const corners = 5 // of a hair of two bends: a root, a ring of three and a tip
	most, points := 0., coat.Points()
	for from := 0; from < len(points); from += corners {
		most = max(most, points[from+1].Sub(points[from+2]).Len())
	}
	return most
}

// TestHairsThatCannotBeDrawnAreRefused is the anti-test.
//
//	tests: Read, Book.addAnimal, finest.checked
//	behaviour: a width of nought or of a hand, and a time that is not after the last, are refused in a row
//	anti-test of: TestADogKeepsItsHairsAsItGoesFurtherOff
//	ft:id=canids.finest.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairsThatCannotBeDrawnAreRefused(t *testing.T) {
	for _, rows := range []string{"[[0, 0]]", "[[0, 0.1]]", "[[0, .nan]]",
		"[[1, 0.001], [1, 0.002]]", "[[.nan, 0.001]]", "[[.inf, 0.001]]"} {
		raw := strings.Replace(twoDogs, "    walks:",
			"    finest: "+rows+"\n    walks:", 1)
		if _, err := Read("two.yaml", []byte(raw)); err == nil ||
			!strings.Contains(err.Error(), "finest") {
			t.Errorf("%s: %v", rows, err)
		}
	}
}
