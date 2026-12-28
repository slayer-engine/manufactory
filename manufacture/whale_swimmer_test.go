// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/bioforms/swimming"
	"github.com/slayer-engine/scrith/mesh"
)

// swimCodes is every code assess has for a swim.
var swimCodes = []string{swimming.FaultBend, swimming.FaultFall,
	swimming.FaultBeat, swimming.FaultFast, swimming.FaultClose,
	swimming.FaultThrough}

// swimmerNamed is one animal of a book of whales written in a test.
func swimmerNamed(t *testing.T, raw, name string) Kind {
	t.Helper()
	book, err := ReadAnimalBook("whale", "pod.yaml", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	row, err := book.New(AnimalOptions{Species: name})
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// swimSaid is the codes assess finds in one animal's swim.
func swimSaid(t *testing.T, raw, name string) []string {
	t.Helper()
	found, err := swimFindings(swimmerNamed(t, raw, name))
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	for _, one := range found {
		if one.Hint == "" || !slices.Contains(swimCodes, one.Code) {
			t.Errorf("a finding that helps nobody: %+v", one)
		}
		said = append(said, one.Code)
	}
	return said
}

// TestTheSwimsGuidesExampleSwimsWell
//
//	tests: assess.GuideTo, assess.SwimsExample, swimFindings
//	behaviour: the example an author is taught with has nothing wrong with it
//	ft:id=manufacture.whale_swimmer.the_swims_guides_example_swims_well
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheSwimsGuidesExampleSwimsWell(t *testing.T) {
	guide, err := massess.GuideTo(massess.GuideSwims)
	if err != nil || !strings.Contains(guide.Summary, massess.SwimsExample) {
		t.Fatalf("the guide does not show its example: %v", err)
	}
	for _, name := range []string{"rider", "leaper"} {
		if said := swimSaid(t, massess.SwimsExample, name); len(said) > 0 {
			t.Errorf("%s: %v", name, said)
		}
	}
}

// TestWhatAnAuthorCannotSeeInASwimIsSaid
//
//	tests: swimFindings, whaleSwimmer.faults
//	behaviour: an example spoiled one way at a time is told what is wrong
//	ft:id=manufacture.whale_swimmer.what_an_author_cannot_see_in_a_swim_is_said
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatAnAuthorCannotSeeInASwimIsSaid(t *testing.T) {
	for _, spoiled := range []struct{ from, to, name, code string }{
		{"[[0, 9, -1.3, -8], [10, 9.4, -1.3, -9]]",
			"[[0, 5, -1, -6], [5, 3.4, -.85, -8.6], [10, 2, -1, -11]]",
			"rider", swimming.FaultClose},
		{"[0, 3.3, -.9, -8.3]", "[0, 1.2, .5, -4]", "rider",
			swimming.FaultThrough},
		{"[10, 9.4, -1.3, -9]", "[10, 9.4, -1.3, -39]", "leaper",
			swimming.FaultFast},
		{"coasts: .3}", "coasts: 0, beat: 2.5}", "leaper", swimming.FaultBeat},
	} {
		raw := strings.Replace(massess.SwimsExample, spoiled.from, spoiled.to, 1)
		if raw == massess.SwimsExample {
			t.Fatalf("%q is not in the example", spoiled.from)
		}
		if said := swimSaid(t, raw, spoiled.name); !slices.Contains(said,
			spoiled.code) {
			t.Errorf("%q: want %s, said %v", spoiled.to, spoiled.code, said)
		}
	}
}

// TestADolphinIsClosedAndGoesWhereItsWaySays cuts one skin, which takes some
// seconds; every other test of a swim here works from the way alone.
//
//	tests: WhaleWay
//	behaviour: the skin is closed, as long as its row says, and its middle is
//	on its path at each time asked
//	ft:id=manufacture.whale_swimmer.a_dolphin_is_closed_and_goes_where_its_way_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADolphinIsClosedAndGoesWhereItsWaySays(t *testing.T) {
	const raw = `profiles:
  - {kind: one, of: common-dolphin, length: 2.2,
     swims: {path: [[0, 0, -2, 5], [4, 12, -2, 5]]}}
`
	way, err := WhaleWay(swimmerNamed(t, raw, "one"))
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []float64{0, 2} {
		now, err := way(time.Duration(at * float64(time.Second)))
		if err != nil {
			t.Fatal(err)
		}
		skin, drawn := now.Skin[0].Shape.(*mesh.Mesh)
		if !drawn || !skin.Closed() {
			t.Fatalf("at %g s its skin is not closed", at)
		}
		least, most := math.Inf(1), math.Inf(-1)
		for _, point := range skin.Points() {
			least, most = math.Min(least, point.X), math.Max(most, point.X)
		}
		if long := most - least; long < 2.1 || long > 2.35 {
			t.Errorf("at %g s it is %.2f m long", at, long)
		}
		if middle := (least + most) / 2; math.Abs(middle-3*at) > .4 ||
			math.Abs(now.Middle.X-3*at) > .05 || math.Abs(now.Speed-3) > .1 {
			t.Errorf("at %g s it is at %.2f, going %.2f m/s", at,
				now.Middle.X, now.Speed)
		}
	}
	book, err := ReadWhaleProfiles("profiles.yaml", whaleProfilesRaw)
	if err != nil {
		t.Fatal(err)
	}
	orca, err := book.NewWhale("orca", whaleSwimPose, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WhaleWay(orca); err == nil {
		t.Error("an orca with no way is given one")
	}
}
