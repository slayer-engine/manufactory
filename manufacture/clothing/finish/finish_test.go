package finish_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/garments"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// overalls are work overalls on a form, not long fallen.
func overalls(test *testing.T) *drape.Sheet { return worn(test, "work-overalls") }

// worn is a garment on a form, not long fallen.
func worn(test *testing.T, name string) *drape.Sheet {
	test.Helper()
	body, err := form.New("middling", form.Standing)
	if err != nil {
		test.Fatal(err)
	}
	garment, err := garments.Named(name)
	if err != nil {
		test.Fatal(err)
	}
	little := drape.Fineness{Grain: .036, Grow: 40, Fall: []int{20}}
	cuts, err := drape.Cuts(body, []*pattern.Garment{garment}, little)
	if err != nil {
		test.Fatal(err)
	}
	worn, err := drape.Dress(body, cuts, little, nil)
	if err != nil {
		test.Fatal(err)
	}
	return worn[0]
}

// count is how many things have a word in their name, and that they are all
// closed skins.
func count(test *testing.T, things []thing.Thing, word string) int {
	test.Helper()
	found := 0
	for _, one := range things {
		if !strings.Contains(one.Material.Name, word) {
			continue
		}
		found++
		if shape, ok := one.Shape.(*mesh.Mesh); !ok || !shape.Closed() && word != "buckle" {
			test.Errorf("%s is not closed", one.Material.Name)
		}
	}
	return found
}

// TestOverallsAreFinished
//
//	tests: Finish
//	behaviour: the cloth, pockets, loop and stitches are closed skins, on the hands they are for
//	added: 2026-12-23
func TestOverallsAreFinished(test *testing.T) {
	things, err := finish.Finish(overalls(test), finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	for word, want := range map[string]int{"duck": 1, "bib-pocket": 1, "hip-pocket": 2, "front-pocket": 2, "knee": 2,
		"rule-pocket": 1, "hammer-loop": 1, "thread": 1, "button": 6, "rivet": 10, "buckle": 4} {
		if found := count(test, things, word); found != want {
			test.Errorf("there are %d of %s, not %d", found, word, want)
		}
	}
}

// TestAZipHasTeethAndAPull
//
//	tests: Finish
//	behaviour: a quarter-zip's two runs of teeth and their pulls are closed skins
//	added: 2026-12-24
func TestAZipHasTeethAndAPull(test *testing.T) {
	things, err := finish.Finish(worn(test, "quarter-zip"), finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	if found := count(test, things, " zip"); found != 4 {
		test.Errorf("there are %d parts of zips, not 4", found)
	}
}

// TestAZipWithNoEndIsRefused
//
//	tests: Finish
//	behaviour: a zip that does not say where it ends is refused by name
//	anti-test of: TestAZipHasTeethAndAPull
//	added: 2026-12-24
func TestAZipWithNoEndIsRefused(test *testing.T) {
	sheet := worn(test, "quarter-zip")
	for i := range sheet.Cut.Garment.Trim {
		sheet.Cut.Garment.Trim[i].End = nil
	}
	if _, err := finish.Finish(sheet, finish.Look{}); !errors.Is(err, finish.ErrFinish) {
		test.Errorf("a zip with no end gives %v", err)
	}
}

// TestALapelIsSewnBlind
//
//	tests: Finish
//	behaviour: a velvet jacket has two lapels, a collar in three, two flaps, and not a stitch to be seen
//	added: 2026-12-24
func TestALapelIsSewnBlind(test *testing.T) {
	things, err := finish.Finish(worn(test, "velvet-jacket"), finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	for word, want := range map[string]int{"lapel": 2, "collar": 3, "flap": 2, "button": 2, "thread": 0} {
		if found := count(test, things, word); found != want {
			test.Errorf("there are %d of %s, not %d", found, word, want)
		}
	}
}

// TestALapelSewnThroughShowsItsThread
//
//	tests: Finish
//	behaviour: the same lapels, not said to be blind, show their stitches
//	anti-test of: TestALapelIsSewnBlind
//	added: 2026-12-24
func TestALapelSewnThroughShowsItsThread(test *testing.T) {
	sheet := worn(test, "velvet-jacket")
	for i := range sheet.Cut.Garment.Trim {
		sheet.Cut.Garment.Trim[i].Blind = false
	}
	things, err := finish.Finish(sheet, finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	if count(test, things, "thread") != 1 {
		test.Error("a lapel sewn through shows no thread")
	}
}

// TestANeckbandIsOneBand
//
//	tests: Finish
//	behaviour: a tee's neck has one closed band in front and one behind, not two halves with a notch
//	added: 2026-12-24
func TestANeckbandIsOneBand(test *testing.T) {
	things, err := finish.Finish(worn(test, "tee"), finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	for _, edge := range []string{"band front.neck", "band back.neck"} {
		if found := count(test, things, edge); found != 1 {
			test.Errorf("%s is in %d pieces", edge, found)
		}
	}
}

// TestTwoArmholesHaveTwoBands
//
//	tests: Finish
//	behaviour: the two armholes of one piece, which do not meet, have a band each
//	anti-test of: TestANeckbandIsOneBand
//	added: 2026-12-24
func TestTwoArmholesHaveTwoBands(test *testing.T) {
	things, err := finish.Finish(worn(test, "sports-top"), finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	if found := count(test, things, "band front.armhole"); found != 2 {
		test.Errorf("two armholes have %d bands", found)
	}
}

// lowest is how low the things with a word in their name come, and how many
// triangles there are in all of them.
func lowest(things []thing.Thing, word string) (low float64, faces int) {
	low = math.Inf(1)
	for _, one := range things {
		if shape, ok := one.Shape.(*mesh.Mesh); ok && strings.Contains(one.Material.Name, word) {
			low = min(low, shape.Bounds().Min.Y)
			faces += len(shape.Faces())
		}
	}
	return low, faces
}

// TestARawHemHangsInThreads
//
//	tests: Finish
//	behaviour: a thousand closed threads in two colours hang under both legs' hems, no longer than is said, off the floor
//	added: 2026-12-24
func TestARawHemHangsInThreads(test *testing.T) {
	const threads, each, long, floor = 1000, 56, .014, .05
	things, err := finish.Finish(worn(test, "pale-jeans"), finish.Look{})
	if err != nil {
		test.Fatal(err)
	}
	// two colours on the front and the back of two legs
	if found := count(test, things, "fray"); found != 8 {
		test.Errorf("there are %d lots of threads, not 8", found)
	}
	low, faces := lowest(things, "fray")
	hem, _ := lowest(things, "denim-washed")
	if faces < threads*each {
		test.Errorf("there are %d threads", faces/each)
	}
	if hem-low < long/2 || hem-low > 1.2*long || low < floor {
		test.Errorf("the hem is at %.4f m and the threads come down to %.4f", hem, low)
	}
}

// TestAHemThatIsTurnedDoesNotFray
//
//	tests: Finish
//	behaviour: a fray on an edge that is hemmed, and one of no length, are refused
//	anti-test of: TestARawHemHangsInThreads
//	added: 2026-12-24
func TestAHemThatIsTurnedDoesNotFray(test *testing.T) {
	sheet := worn(test, "pale-jeans")
	trim := sheet.Cut.Garment.Trim
	for name, change := range map[string]func() pattern.Trim{
		"hemmed":    func() pattern.Trim { return pattern.Trim{Fray: []string{"band-front.top"}, Long: .01} },
		"no length": func() pattern.Trim { return pattern.Trim{Fray: []string{"leg-front.hem"}} },
	} {
		sheet.Cut.Garment.Trim = append(slices.Clone(trim), change())
		if _, err := finish.Finish(sheet, finish.Look{}); !errors.Is(err, finish.ErrFinish) {
			test.Errorf("a fray that is %s gives %v", name, err)
		}
	}
}

// TestAPocketOffTheEdgeIsRefused
//
//	tests: Finish
//	behaviour: a pocket that hangs past its piece is refused by name, and not drawn in the air
//	anti-test of: TestOverallsAreFinished
//	added: 2026-12-23
func TestAPocketOffTheEdgeIsRefused(test *testing.T) {
	sheet := overalls(test)
	for i, trim := range sheet.Cut.Garment.Trim {
		if trim.Patch == "bib-pocket" {
			sheet.Cut.Garment.Trim[i].At[0][1] = "0.9"
		}
	}
	_, err := finish.Finish(sheet, finish.Look{})
	if !errors.Is(err, finish.ErrFinish) || !strings.Contains(err.Error(), "bib-pocket") {
		test.Errorf("a pocket half a metre over the bib gives %v", err)
	}
}
