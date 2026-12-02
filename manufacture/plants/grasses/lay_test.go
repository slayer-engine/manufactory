package grasses_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/janearc/slayer/manufacture/plants/grasses"
	"github.com/janearc/slayer/manufacture/plants/grasses/mocks"
	"github.com/janearc/slayer/maths"
)

// the numbers the sward tests are drawn with
const (
	// rootTolerance is how far from the ground a blade's root may be,
	// metres: a millimetre, as the brief asks.
	rootTolerance = 0.001
	// riseEast and riseSouth are how far the test's slope rises a metre
	// east and a metre south. Picked: steep, and leaning both ways.
	riseEast  = 0.6
	riseSouth = -0.35
	// testNear is the test sward's reach, metres. Picked: small, so the
	// tests are quick.
	testNear = 3
	// unthinnedShare is a share of the reach inside which no tuft is
	// thinned by its distance. Picked: under the sward's own 0.6.
	unthinnedShare = 0.55
	// halfway is the middle of a band, as a share of it.
	halfway = 0.5 // defined
)

// testSward is a short dense turf with straw and tussocks, every number
// picked.
func testSward() grasses.Sward {
	return grasses.Sward{Height: 0.08, Spread: 0.4, Width: 0.003,
		Density: 3000, Bend: 0.5, Dry: 0.1, Tussocks: 0.05,
		TussockHeight: 0.25, Near: testNear, Seed: 7,
		Colours: []maths.Light{maths.RGB(0.1, 0.18, 0.04),
			maths.RGB(0.13, 0.21, 0.06)},
		Straw: maths.RGB(0.3, 0.27, 0.15)}
}

// slope is ground that is one tilted plane through the origin, seen
// everywhere, its surface's share whatever share says.
type slope struct {
	share func(point maths.Vec) float64
}

// height is the slope's height at a place.
func (slope) height(x, z float64) float64 { return riseEast*x + riseSouth*z }

// normal is the slope's unit normal, turned up.
func (slope) normal() maths.Vec {
	return maths.V(-riseEast, 1, -riseSouth).Unit()
}

// Under is the point on the slope under a place and its normal.
func (ground slope) Under(x, z float64) (maths.Vec, maths.Vec, bool) {
	return maths.V(x, ground.height(x, z), z), ground.normal(), true
}

// Share is what the slope's share says of a point.
func (ground slope) Share(point, _ maths.Vec) float64 {
	return ground.share(point)
}

// Seen is true everywhere.
func (slope) Seen(maths.Vec) bool { return true }

// whole is the share of ground the sward's surface wholly holds.
func whole(maths.Vec) float64 { return 1 }

// eyeOver is an eye a little over the slope at the origin.
var eyeOver = maths.V(0, 1.2, 0)

// lay is a sward laid on a slope, or the test stops.
func lay(t *testing.T, sward grasses.Sward, ground slope,
	eye maths.Vec) grasses.Laid {
	t.Helper()
	laid, err := grasses.Lay(sward, ground, eye)
	if err != nil {
		t.Fatal(err)
	}
	return laid
}

// Every blade's root is on the ground, within a millimetre, on a slope
// that rises steeply both ways; and some stand.
func TestEveryRootIsOnTheSlope(t *testing.T) {
	ground := slope{share: whole}
	roots := lay(t, testSward(), ground, eyeOver).Roots()
	if len(roots) == 0 {
		t.Fatal("no blade stands")
	}
	normal := ground.normal()
	for _, root := range roots {
		on := maths.V(root.X, ground.height(root.X, root.Z), root.Z)
		if off := math.Abs(root.Sub(on).Dot(normal)); off > rootTolerance {
			t.Fatalf("a root %v stands %v m off the slope", root, off)
		}
	}
}

// The same sward, ground and eye lay the same blades in the same places,
// draw after draw.
func TestTheSameSeedLaysTheSameBlades(t *testing.T) {
	ground := slope{share: whole}
	first := lay(t, testSward(), ground, eyeOver).Roots()
	again := lay(t, testSward(), ground, eyeOver).Roots()
	if !slices.Equal(first, again) {
		t.Errorf("two lays of one sward differ: %d and %d roots",
			len(first), len(again))
	}
}

// Anti: another seed lays other blades.
func TestAnotherSeedLaysOtherBlades(t *testing.T) {
	ground := slope{share: whole}
	other := testSward()
	other.Seed++
	if slices.Equal(lay(t, testSward(), ground, eyeOver).Roots(),
		lay(t, other, ground, eyeOver).Roots()) {
		t.Error("two seeds lay the same blades")
	}
}

// A cell's tuft is the cell's and the seed's, not the eye's: two eyes a
// metre apart lay the same tuft in every cell both have unthinned.
func TestACellsTuftIsTheSameFromAnotherEye(t *testing.T) {
	ground := slope{share: whole}
	moved := eyeOver.Add(maths.V(1, 0, 0))
	here := lay(t, testSward(), ground, eyeOver).Places()
	there := lay(t, testSward(), ground, moved).Places()
	unthinned := unthinnedShare * testNear
	shared := 0
	for _, place := range here {
		if place.Sub(eyeOver).Len() > unthinned ||
			place.Sub(moved).Len() > unthinned {
			continue
		}
		shared++
		if !slices.Contains(there, place) {
			t.Fatalf("a tuft at %v is not laid from the other eye", place)
		}
	}
	if shared == 0 {
		t.Fatal("no tuft is in reach of both eyes")
	}
}

// No tuft stands past the reach, and a longer reach lays more.
func TestTheReachIsHonoured(t *testing.T) {
	ground := slope{share: whole}
	near := lay(t, testSward(), ground, eyeOver)
	for _, place := range near.Places() {
		if far := place.Sub(eyeOver).Len(); far > testNear {
			t.Fatalf("a tuft at %v stands %v m off, past %v", place, far,
				float64(testNear))
		}
	}
	longer := testSward()
	longer.Near *= 2
	if lay(t, longer, ground, eyeOver).Tufts() <= near.Tufts() {
		t.Error("a longer reach lays no more tufts")
	}
}

// Anti: no tuft stands where the sward's surface holds none of the
// ground: west of the origin here.
func TestNoTuftWhereTheShareIsNought(t *testing.T) {
	ground := slope{share: func(point maths.Vec) float64 {
		if point.X < 0 {
			return 0
		}
		return 1
	}}
	places := lay(t, testSward(), ground, eyeOver).Places()
	if len(places) == 0 {
		t.Fatal("no tuft stands on the east half")
	}
	for _, place := range places {
		if place.X < 0 {
			t.Fatalf("a tuft stands at %v, where the share is nought", place)
		}
	}
}

// Anti: on ground the surface holds none of, nothing stands and no group
// is made.
func TestNothingStandsWhereNoGroundIsTheSurface(t *testing.T) {
	none := slope{share: func(maths.Vec) float64 { return 0 }}
	laid := lay(t, testSward(), none, eyeOver)
	if laid.Tufts() != 0 || laid.Blades() != 0 {
		t.Errorf("%d tufts of %d blades stand", laid.Tufts(), laid.Blades())
	}
	for slot, group := range laid.Groups {
		if group != nil {
			t.Errorf("slot %d has a group", slot)
		}
	}
}

// Anti: where the ground says there is none, nothing stands, and the
// ground is never asked its share or whether it is seen.
func TestNothingStandsWhereThereIsNoGround(t *testing.T) {
	control := gomock.NewController(t)
	ground := mocks.NewMockGround(control)
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).
		Return(maths.Vec{}, maths.Vec{}, false).MinTimes(1)
	laid, err := grasses.Lay(testSward(), ground, eyeOver)
	if err != nil || laid.Tufts() != 0 {
		t.Errorf("%d tufts, err %v", laid.Tufts(), err)
	}
}

// The tufts share their meshes: a group holds far more faces than it
// stores, one for each slot that has a blade, the living colours then the
// straw.
func TestTuftsShareTheirMeshes(t *testing.T) {
	sward := testSward()
	laid := lay(t, sward, slope{share: whole}, eyeOver)
	if len(laid.Groups) != len(sward.Colours)+1 {
		t.Fatalf("%d groups for %d colours and the straw", len(laid.Groups),
			len(sward.Colours))
	}
	for slot, group := range laid.Groups {
		if group == nil {
			t.Fatalf("slot %d has no group", slot)
		}
		if group.StoredFaces()*2 > group.FaceCount() {
			t.Errorf("slot %d stores %d of its %d faces", slot,
				group.StoredFaces(), group.FaceCount())
		}
	}
}

// Anti: a sward that cannot be made is refused, and lays nothing.
func TestASwardThatCannotBeMadeIsRefused(t *testing.T) {
	for name, change := range map[string]func(*grasses.Sward){
		"no height":      func(sward *grasses.Sward) { sward.Height = 0 },
		"no width":       func(sward *grasses.Sward) { sward.Width = 0 },
		"no density":     func(sward *grasses.Sward) { sward.Density = 0 },
		"no reach":       func(sward *grasses.Sward) { sward.Near = 0 },
		"no colour":      func(sward *grasses.Sward) { sward.Colours = nil },
		"a whole spread": func(sward *grasses.Sward) { sward.Spread = 1 },
	} {
		sward := testSward()
		change(&sward)
		laid, err := grasses.Lay(sward, slope{share: whole}, eyeOver)
		if !errors.Is(err, grasses.ErrSward) || laid.Tufts() != 0 {
			t.Errorf("%s: %d tufts, err %v", name, laid.Tufts(), err)
		}
	}
}

// The sward thins across its band: whole inside it, so a square metre
// there holds more tufts than one in the band's outer half, and none
// past the reach, where the band ends.
func TestTheSwardThinsAcrossItsBand(t *testing.T) {
	sward := testSward()
	from, until := sward.Thinning()
	if !(from > 0 && from < until && until == sward.Near) {
		t.Fatalf("the band runs %v to %v of a reach of %v", from, until,
			sward.Near)
	}
	inner, outer := 0, 0
	for _, place := range lay(t, sward, slope{share: whole},
		eyeOver).Places() {
		switch far := place.Sub(eyeOver).Len(); {
		case far < from:
			inner++
		case far > (from+until)*halfway:
			outer++
		}
	}
	middle := (from + until) * halfway
	innerArea := from * from
	outerArea := until*until - middle*middle
	if float64(outer)/outerArea >= float64(inner)/innerArea {
		t.Errorf("%d tufts inside the band and %d in its outer half: no "+
			"thinning", inner, outer)
	}
}
