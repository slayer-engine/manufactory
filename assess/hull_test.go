// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess

import (
	"context"
	"errors"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
	"github.com/slayer-engine/scrith/scene/voxel/carve"
)

// The sizes every hull test starts from. Each was picked by the cockpit
// work, 2026-12-15, unless it says it is defined.
const (
	// hullTestTolerance is how far a measured number may be from the
	// one worked by hand. Picked: far above the rounding of a few
	// operations on numbers near ten, far below any gap the tests tell
	// apart.
	hullTestTolerance = 1e-9
	// hullTestFinish is how far a length the suite refines may be from
	// the one worked by hand. Picked: the suite refines an end to a
	// hundredth of the pitch, 0.005 m at a pitch of half a metre, so
	// each end is within half of that and a length within the whole;
	// 0.01 is over that, and under every gap the tests tell apart.
	hullTestFinish = 0.01
	// hullTestSize is how many metres one cube of a recipe is. Picked:
	// a half, so that every length below is a multiple of an eighth and
	// is exact in binary, and no sample falls on a face by rounding.
	hullTestSize = 0.5
	// hullTestPitch is the width of a cell in metres. Picked: one cell
	// to a cube, so that the exact wrap of a box has its corners on the
	// box.
	hullTestPitch = 0.5
	// hullTestHalfBox is half the hull's box on every side. Defined:
	// ten cubes of half a metre make five metres, and half of it.
	hullTestHalfBox = 2.5
	// hullTestName names every subject the tests make. Picked: any name.
	hullTestName = "hull"
)

// The recipe every hull test builds from: ten cubes each way and one
// paint. Each op below is a line of its ops list, and each was picked by
// the cockpit work, 2026-12-15, to make the shape its name says. In the
// subject's frame with the cube at half a metre, recipe x is X from -2.5
// to 2.5 as (x-5)/2, recipe z is Y as (z-5)/2, and recipe y is Z as
// -(y-5)/2, so that north is toward minus Z.
const (
	// hullTestHead is the recipe's dims and palette.
	hullTestHead = "dims: [10, 10, 10]\npalette:\n  1: [200, 200, 200]\n"
	// hullTestSolid fills the whole box: five metres a side.
	hullTestSolid = "  - fill: {box: {min: [0, 0, 0], max: [10, 10, 10]}, paint: 1}\n"
	// hullTestRoomOp carves a room from cube 2 to 8, so that it runs
	// from -1.5 to 1.5 metres and the walls of a solid are a metre.
	hullTestRoomOp = "  - carve: {box: {min: [2, 2, 2], max: [8, 8, 8]}}\n"
	// hullTestWindowOp carves through the west wall, from cube 0 to 2
	// across and 4 to 6 north and up: X from -2.5 to -1.5, and Y and Z
	// from -0.5 to 0.5.
	hullTestWindowOp = "  - carve: {box: {min: [0, 4, 4], max: [2, 6, 6]}}\n"
	// hullTestShellOp carves a room from cube 1 to 9, leaving walls of
	// one cube, half a metre, which is one cell.
	hullTestShellOp = "  - carve: {box: {min: [1, 1, 1], max: [9, 9, 9]}}\n"
	// hullTestSlabOp fills cubes 0 to 4 up: Y from -2.5 to -0.5.
	hullTestSlabOp = "  - fill: {box: {min: [0, 0, 0], max: [10, 10, 4]}, paint: 1}\n"
	// hullTestNorthOp fills cubes 6 to 10 north and 5 to 10 up: Z from
	// -2.5 to -0.5 and Y from 0 to 2.5.
	hullTestNorthOp = "  - fill: {box: {min: [0, 6, 5], max: [10, 10, 10]}, paint: 1}\n"
	// hullTestOffOp fills cubes 1 to 5 across: X from -2 to 0, wholly on
	// one side of the middle across.
	hullTestOffOp = "  - fill: {box: {min: [1, 0, 0], max: [5, 10, 10]}, paint: 1}\n"
	// hullTestEvenOp fills cubes 1 to 9 across: X from -2 to 2, the same
	// on both sides of the middle across.
	hullTestEvenOp = "  - fill: {box: {min: [1, 0, 0], max: [9, 10, 10]}, paint: 1}\n"
	// hullTestPairOps fills two boxes of four cubes with two cubes
	// between them in every direction, so that they share no corner.
	hullTestPairOps = "  - fill: {box: {min: [0, 0, 0], max: [4, 4, 4]}, paint: 1}\n" +
		"  - fill: {box: {min: [6, 6, 6], max: [10, 10, 10]}, paint: 1}\n"
	// hullTestSmallOp fills a box of four cubes, two metres a side.
	hullTestSmallOp = "  - fill: {box: {min: [3, 3, 3], max: [7, 7, 7]}, paint: 1}\n"
	// hullTestHollowOp only carves, so that nothing is ever filled.
	hullTestHollowOp = "  - carve: {box: {min: [0, 0, 0], max: [10, 10, 10]}}\n"
	// hullTestSphereHead is the dims and palette of the sphere's
	// recipe: sixteen cubes each way, eight metres.
	hullTestSphereHead = "dims: [16, 16, 16]\npalette:\n  1: [200, 200, 200]\n"
	// hullTestSphereOp fills a ball of radius six cubes, three metres,
	// about the middle.
	hullTestSphereOp = "  - fill: {ellipsoid: {centre: [8, 8, 8], radii: [6, 6, 6]}, paint: 1}\n"
	// hullTestTolerant is the line that has a recipe contoured directly.
	hullTestTolerant = "surface-tolerance: 0\n"
)

// hullTestRead is the recipe of the head, the extra top level lines and
// the ops, ending the test when carve cannot read it.
func hullTestRead(t *testing.T, extra string, ops ...string) carve.Spec {
	t.Helper()
	source := hullTestHead + extra + "ops:\n" + strings.Join(ops, "")
	recipe, err := carve.Read([]byte(source))
	if err != nil {
		t.Fatalf("carve.Read: %v\n%s", err, source)
	}
	return recipe
}

// hullTestSphere is the recipe of the ball, with the extra top level
// lines, ending the test when carve cannot read it.
func hullTestSphere(t *testing.T, extra string) carve.Spec {
	t.Helper()
	source := hullTestSphereHead + extra + "ops:\n" + hullTestSphereOp
	recipe, err := carve.Read([]byte(source))
	if err != nil {
		t.Fatalf("carve.Read: %v\n%s", err, source)
	}
	return recipe
}

// hullTestAt is a hull subject of the recipe at the pitch and the
// smoothing, ending the test on any error.
func hullTestAt(t *testing.T, recipe carve.Spec, pitch,
	smoothing float64) hullSubject {
	t.Helper()
	subject, err := HullSubject(hullTestName, recipe, hullTestSize, pitch,
		smoothing)
	if err != nil {
		t.Fatalf("HullSubject: %v", err)
	}
	return subject.(hullSubject)
}

// hullTestMake is a hull subject of the recipe at the pitch of one cell
// to a cube, ending the test on any error.
func hullTestMake(t *testing.T, recipe carve.Spec,
	smoothing float64) hullSubject {
	t.Helper()
	return hullTestAt(t, recipe, hullTestPitch, smoothing)
}

// hullTestSkinned is a subject whose form is the recipe's and whose
// skin is the one given, made by hand, so that the skin's numbers are
// the ones the test worked out.
func hullTestSkinned(t *testing.T, recipe carve.Spec,
	skin hullSkin) hullSubject {
	t.Helper()
	subject := hullTestMake(t, recipe, 0)
	subject.skin = skin
	return subject
}

// hullTestAssess runs the suite of the options on the subject and gives
// its report, ending the test on any error.
func hullTestAssess(t *testing.T, subject sassess.Subject,
	opts HullOptions) sassess.Report {
	t.Helper()
	suite, err := HullSuite(opts)
	if err != nil {
		t.Fatalf("HullSuite: %v", err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		t.Fatalf("Assess: %v", err)
	}
	return report
}

// hullTestCoded is the findings of a report with one code.
func hullTestCoded(report sassess.Report, code string) []sassess.Finding {
	var hits []sassess.Finding
	for _, found := range report.Findings() {
		if found.Code == code {
			hits = append(hits, found)
		}
	}
	return hits
}

// hullTestOne ends the test unless the report has exactly one finding
// with the code, and says if its severity or part path is not the one
// given or its message or hint is empty. It gives that finding.
func hullTestOne(t *testing.T, report sassess.Report, code string,
	severity sassess.Severity, path string) sassess.Finding {
	t.Helper()
	hits := hullTestCoded(report, code)
	if len(hits) != 1 {
		t.Fatalf("want one %q finding, got %d: %+v", code, len(hits), hits)
	}
	found := hits[0]
	if found.Severity != severity {
		t.Errorf("%q severity is %v, want %v", code, found.Severity,
			severity)
	}
	if found.PartPath != path {
		t.Errorf("%q part path is %q, want %q", code, found.PartPath, path)
	}
	if found.Message == "" || found.Hint == "" {
		t.Errorf("%q has no message or no hint: %+v", code, found)
	}
	return found
}

// hullTestNone says if the report has any finding with the code.
func hullTestNone(t *testing.T, report sassess.Report, code string) {
	t.Helper()
	if hits := hullTestCoded(report, code); len(hits) != 0 {
		t.Errorf("want no %q finding, got %+v", code, hits)
	}
}

// hullTestNear says if a number is not the one worked by hand.
func hullTestNear(t *testing.T, what string, got, want float64) {
	t.Helper()
	hullTestWithin(t, what, got, want, hullTestTolerance)
}

// hullTestWithin says if a number is further from the one worked by
// hand than the tolerance given.
func hullTestWithin(t *testing.T, what string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s is %v, want %v within %v", what, got, want, tolerance)
	}
}

// hullTestPoint says if a place is not the one worked by hand, within
// the tolerance of the suite's end refinement.
func hullTestPoint(t *testing.T, what string, got, want maths.Vec) {
	t.Helper()
	hullTestWithin(t, what+" x", got.X, want.X, hullTestFinish)
	hullTestWithin(t, what+" y", got.Y, want.Y, hullTestFinish)
	hullTestWithin(t, what+" z", got.Z, want.Z, hullTestFinish)
}

// hullTestMeasure says if a measurement is not the one worked by hand:
// the unit and the direction of the limit, the measured number and the
// limit within the tolerance, and a measurement that is in fact outside
// its limit.
func hullTestMeasure(t *testing.T, got sassess.Measurement, unit string,
	measured, limit float64, minimum bool) {
	t.Helper()
	if got.Quantity == "" {
		t.Errorf("measurement has no quantity: %+v", got)
	}
	if got.Unit != unit {
		t.Errorf("unit is %q, want %q", got.Unit, unit)
	}
	hullTestWithin(t, "measured", got.Measured, measured, hullTestFinish)
	hullTestWithin(t, "limit", got.Limit, limit, hullTestFinish)
	if got.Minimum != minimum {
		t.Errorf("minimum is %v, want %v", got.Minimum, minimum)
	}
	if !got.Violated() {
		t.Errorf("measurement is within its limit: %+v", got)
	}
}

// hullTestDepth is how deep the form is at a place, below nought inside,
// in metres.
func hullTestDepth(hull hullSubject, at maths.Vec) float64 {
	distance, _ := hull.form(at)
	return distance
}

// hullTestBlob is a shape that is no mesh, for a skin that cannot be
// read. Its box is empty and it is nowhere.
type hullTestBlob struct{}

// Bounds is the empty box.
func (hullTestBlob) Bounds() maths.Box { return maths.Box{} }

// Distance is nought everywhere.
func (hullTestBlob) Distance(maths.Vec) float64 { return 0 }

// hullTestBlobStage stages as hullStage does, and then swaps the first
// part's mesh for a blob.
func hullTestBlobStage(recipe carve.Spec, size, pitch,
	smoothing float64) (*voxel.Grid, []voxel.PaintedSurface, error) {
	grid, parts, err := hullStage(recipe, size, pitch, smoothing)
	if err == nil {
		parts[0].Mesh = hullTestBlob{}
	}
	return grid, parts, err
}

// hullTestTriangle is a skin of one face from three places, whose
// corners are as written.
func hullTestTriangle(a, b, c maths.Vec) hullSkin {
	return hullSkin{
		points: []maths.Vec{a, b, c},
		faces:  [][3]int{{0, 1, 2}},
	}
}

// hullTestFlat is a face lying on the top of the five metre box, its
// corners at Y 2.5 and its normal straight up. Worked: the edges from
// the first corner are (1,0,0) and (0,0,-1), whose cross is (0,1,0), and
// each leg is one, so the area is a half.
func hullTestFlat() (maths.Vec, maths.Vec, maths.Vec) {
	return maths.V(0, hullTestHalfBox, 0), maths.V(1, hullTestHalfBox, 0),
		maths.V(0, hullTestHalfBox, -1)
}

// hullTestTilted is a face of area a half, leaning the angle given from
// straight up, standing 0.1 above the top of the box and on it.
// Worked: its edges from the first corner are u, (1,0,0), and v, one
// long and turned up by the angle from the Z axis: (0, sin, -cos). Their
// cross is (0, cos, sin), a normal that leans from straight up by the
// angle, and its length is one, so the area is a half.
func hullTestTilted(degrees float64) (maths.Vec, maths.Vec, maths.Vec) {
	const above = 0.1 // picked by the cockpit work, 2026-12-15: clear of the top
	radians := degrees * math.Pi / 180
	first := maths.V(-2, hullTestHalfBox+above, 0)
	return first, first.Add(maths.V(1, 0, 0)),
		first.Add(maths.V(0, math.Sin(radians), -math.Cos(radians)))
}

// hullTestTwoFaces is a skin of the flat face and the tilted one.
func hullTestTwoFaces(degrees float64) hullSkin {
	a, b, c := hullTestFlat()
	d, e, f := hullTestTilted(degrees)
	return hullSkin{
		points: []maths.Vec{a, b, c, d, e, f},
		faces:  [][3]int{{0, 1, 2}, {3, 4, 5}},
	}
}

// hullTestPieces is a skin made by hand of a square of two faces and a
// lone third beside it, whose numbers the tests work out. Worked: the
// square's corners are (0,0,0), (1,0,0), (1,1,0) and (0,1,0) and the lone
// face's (3,0,0), (4,0,0) and (3,1,0).
func hullTestPieces() hullSkin {
	return hullSkin{
		points: []maths.Vec{
			maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(1, 1, 0),
			maths.V(0, 1, 0), maths.V(3, 0, 0), maths.V(4, 0, 0),
			maths.V(3, 1, 0),
		},
		faces: [][3]int{{0, 1, 2}, {0, 2, 3}, {4, 5, 6}},
	}
}

// The ratio every proportion test starts from: the across chord of the
// slab at its height of -1.5 over the up chord of the slab at the
// middle. Worked: see TestAcrossAndUpChordsMeasureTheHullsWidthAndHeight.
var (
	// hullTestAcross is the slab's across chord, at height -1.5.
	hullTestAcross = HullChord{Station: 0, At: -1.5, Up: false}
	// hullTestUp is the slab's up chord, at the middle across.
	hullTestUp = HullChord{Station: 0, At: 0, Up: true}
)

// hullTestSlabRatio is 5 over 2. Worked: the across chord is the box's
// five metres and the up chord the slab's two, from -2.5 to -0.5, each
// known to a hundredth of the pitch, so the ratio is 2.5, give or take
// about 0.007: the error of 0.004 in the across chord over 2, and that
// of 0.004 in the up chord times 5 over 4.
const hullTestSlabRatio = 5.0 / 2.0

// hullTestSlabOptions is the options of one ratio of the slab's chords,
// wanting the number given within the number given.
func hullTestSlabOptions(want, within float64) HullOptions {
	return HullOptions{Ratios: []HullRatio{{
		Name: "slab", Of: hullTestAcross, Over: hullTestUp,
		Want: want, Within: within,
	}}}
}

// TestAHullSubjectHasTheFormAndTheSkinBothInTheHullsBox
//
//	tests: HullSubject
//	behaviour: the subject is named, with parts form and skin, each in the box of the recipe in metres
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_hull_subject_has_the_form_and_the_skin_both_in_the_hulls_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHullSubjectHasTheFormAndTheSkinBothInTheHullsBox(t *testing.T) {
	// Worked: ten cubes of half a metre are five metres each way, about
	// the middle, so the box is from -2.5 to 2.5 on every axis.
	want := maths.NewBox(
		maths.V(-hullTestHalfBox, -hullTestHalfBox, -hullTestHalfBox),
		maths.V(hullTestHalfBox, hullTestHalfBox, hullTestHalfBox))
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSolid), 0)
	if hull.Name() != hullTestName {
		t.Errorf("name is %q, want %q", hull.Name(), hullTestName)
	}
	if hull.Bounds() != want {
		t.Errorf("bounds are %v, want %v", hull.Bounds(), want)
	}
	for _, path := range []string{"form", "skin"} {
		part, ok := hull.Part(path)
		if !ok || part.Bounds != want {
			t.Errorf("part %q is %+v (%v), want the box", path, part, ok)
		}
	}
	if got := hull.PartsIn(want); len(got) != 2 {
		t.Errorf("%d parts in the box, want 2", len(got))
	}
}

// TestAHullSubjectHasNoPartButTheFormAndTheSkin
//
//	tests: HullSubject
//	behaviour: the subject has two parts and no other, and none of them lies outside its box
//	anti-test of: TestAHullSubjectHasTheFormAndTheSkinBothInTheHullsBox
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_hull_subject_has_no_part_but_the_form_and_the_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHullSubjectHasNoPartButTheFormAndTheSkin(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSolid), 0)
	if got := len(hull.Parts()); got != 2 {
		t.Errorf("%d parts, want 2", got)
	}
	if _, ok := hull.Part("hull"); ok {
		t.Error("a part named hull is there, and it should not be")
	}
	far := maths.NewBox(maths.V(10, 10, 10), maths.V(11, 11, 11))
	if got := hull.PartsIn(far); len(got) != 0 {
		t.Errorf("%d parts far from the box, want none", len(got))
	}
}

// TestHullSubjectRefusesWhatItCannotAssess
//
//	tests: HullSubject
//	behaviour: no name, a bad size, pitch or smoothing, no level set and no skin are each an ErrHull
//	added: 2026-12-15
//
//	ft:id=assess.hull.hull_subject_refuses_what_it_cannot_assess
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHullSubjectRefusesWhatItCannotAssess(t *testing.T) {
	box := hullTestRead(t, "", hullTestSolid)
	tolerant := hullTestRead(t, hullTestTolerant, hullTestSolid)
	kept := hullTestRead(t, "keep: grounded\n", hullTestSolid)
	hollow := hullTestRead(t, "", hullTestHollowOp)
	// Worked: at a pitch of a thousandth of a metre a cube of half a
	// metre is 500 cells across, and the box 5000 cells a side, far
	// over the 32 Mi cells the sampler holds.
	const fine = 0.001 // picked by the cockpit work, 2026-12-15
	const size, pitch = hullTestSize, hullTestPitch
	for _, refused := range []struct {
		what                  string
		recipe                carve.Spec
		name                  string
		size, pitch, smoothed float64
		word                  string
	}{
		{"no name", box, "", size, pitch, 0, "name"},
		{"size nought", box, "h", 0, pitch, 0, "size"},
		{"size not a number", box, "h", math.NaN(), pitch, 0, "size"},
		{"size infinite", box, "h", math.Inf(1), pitch, 0, "size"},
		{"pitch nought", box, "h", size, 0, 0, "pitch"},
		{"pitch below nought", box, "h", size, -pitch, 0, "pitch"},
		{"pitch infinite", box, "h", size, math.Inf(1), 0, "pitch"},
		{"smoothing below nought", box, "h", size, pitch, -0.1, "smoothing"},
		{"smoothing above one", box, "h", size, pitch, 1.1, "smoothing"},
		{"smoothing not a number", box, "h", size, pitch, math.NaN(),
			"smoothing"},
		{"a recipe with keep", kept, "h", size, pitch, 0, "level set"},
		{"a recipe not read", carve.Spec{}, "h", size, pitch, 0,
			"level set"},
		{"a pitch too fine to sample", box, "h", size, fine, 0, "skin"},
		{"a pitch too fine to contour", tolerant, "h", size, fine, 0,
			"skin"},
		{"nothing filled, exact", hollow, "h", size, pitch, 0, "skin"},
		{"nothing filled, fitted", hollow, "h", size, pitch, 0.5, "skin"},
	} {
		_, err := HullSubject(refused.name, refused.recipe, refused.size,
			refused.pitch, refused.smoothed)
		if !errors.Is(err, ErrHull) {
			t.Errorf("%s: error is %v, want ErrHull", refused.what, err)
			continue
		}
		if !strings.Contains(err.Error(), refused.word) {
			t.Errorf("%s: error %q does not say %q", refused.what, err,
				refused.word)
		}
	}
}

// TestHullSubjectAcceptsTheNearestGoodInputs
//
//	tests: HullSubject
//	behaviour: smoothing of nought and of one, and a name of one letter, are accepted
//	anti-test of: TestHullSubjectRefusesWhatItCannotAssess
//	added: 2026-12-15
//
//	ft:id=assess.hull.hull_subject_accepts_the_nearest_good_inputs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHullSubjectAcceptsTheNearestGoodInputs(t *testing.T) {
	box := hullTestRead(t, "", hullTestSolid)
	for _, smoothing := range []float64{0, 1} {
		_, err := HullSubject("h", box, hullTestSize, hullTestPitch,
			smoothing)
		if err != nil {
			t.Errorf("smoothing %v: %v", smoothing, err)
		}
	}
}

// TestTheNorthOfTheRecipeIsTowardMinusZInTheSubjectsFrame
//
//	tests: HullSubject
//	behaviour: a box in the recipe's north and upper half is inside there, in metres, along Z and Y
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_north_of_the_recipe_is_toward_minus_z_in_the_subjects_frame
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheNorthOfTheRecipeIsTowardMinusZInTheSubjectsFrame(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestNorthOp), 0)
	// Worked: the box is Z from -2.5 to -0.5 and Y from 0 to 2.5. At Z
	// -1.5 and Y 1.5 the faces are 1.0 away to the north and to the
	// south, 1.5 below and 1.0 above, 2.5 east and west, so the
	// nearest is 1.0, and the form is 1.0 deep.
	got := hullTestDepth(hull, maths.V(0, 1.5, -1.5))
	hullTestNear(t, "depth in the north and up", got, -1.0)
}

// TestTheSouthAndTheLowerHalfAreOutsideTheNorthernBox
//
//	tests: HullSubject
//	behaviour: the places south, and below, the northern upper box are outside it by their distance
//	anti-test of: TestTheNorthOfTheRecipeIsTowardMinusZInTheSubjectsFrame
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_south_and_the_lower_half_are_outside_the_northern_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSouthAndTheLowerHalfAreOutsideTheNorthernBox(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestNorthOp), 0)
	// Worked: at Z +1.5 the nearest face is the one at Z -0.5, 2.0 away,
	// and at Y -1.5 the nearest is the one at Y 0, 1.5 away.
	south := hullTestDepth(hull, maths.V(0, 1.5, 1.5))
	hullTestNear(t, "distance to the south", south, 2.0)
	below := hullTestDepth(hull, maths.V(0, -1.5, -1.5))
	hullTestNear(t, "distance below", below, 1.5)
}

// TestWithNoToleranceTheSkinIsTheExactWrapOfTheCubes
//
//	tests: HullSubject
//	behaviour: a box with no surface tolerance has the exact wrap, 12 triangles on 8 corners
//	added: 2026-12-15
//
//	ft:id=assess.hull.with_no_tolerance_the_skin_is_the_exact_wrap_of_the_cubes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithNoToleranceTheSkinIsTheExactWrapOfTheCubes(t *testing.T) {
	// Worked: the exact wrap joins the cubes of a plane into one
	// rectangle, six rectangles of two triangles each make 12, and a
	// box has 8 corners, each shared by three rectangles.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSolid), 0)
	if got := len(hull.skin.faces); got != 12 {
		t.Errorf("%d faces, want 12", got)
	}
	if got := len(hull.skin.points); got != 8 {
		t.Errorf("%d corners, want 8", got)
	}
}

// TestWithASurfaceToleranceTheSkinIsContouredFromTheField
//
//	tests: HullSubject
//	behaviour: the same box with a surface tolerance has far more than 12 triangles, as a set stages it
//	anti-test of: TestWithNoToleranceTheSkinIsTheExactWrapOfTheCubes
//	added: 2026-12-15
//
//	ft:id=assess.hull.with_a_surface_tolerance_the_skin_is_contoured_from_the_field
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithASurfaceToleranceTheSkinIsContouredFromTheField(t *testing.T) {
	// Worked: contouring cuts every cell on the box's six sides into at
	// least two triangles, of which there are 600 cells, so over 1200;
	// the test says only that it is more than the exact wrap's 12.
	recipe := hullTestRead(t, hullTestTolerant, hullTestSolid)
	hull := hullTestMake(t, recipe, 0)
	if got := len(hull.skin.faces); got <= 12 {
		t.Errorf("%d faces, want more than 12", got)
	}
}

// TestTheSkinsFloorLiesOnTheFloorOfTheHullsBox
//
//	tests: HullSubject
//	behaviour: at a pitch that does not divide the recipe, the skin's floor is at the box's floor
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_skins_floor_lies_on_the_floor_of_the_hulls_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSkinsFloorLiesOnTheFloorOfTheHullsBox(t *testing.T) {
	// Worked: a pitch of 0.6 m is 1.2 cubes, and ten cubes take 9 cells
	// across, 5.4 m, so the grid's floor is -2.7 and the subject lifts
	// the skin by (5.4 - 5.0) / 2 = 0.2, to -2.5, the box's floor.
	const pitch = 0.6 // picked by the cockpit work, 2026-12-15
	hull := hullTestAt(t, hullTestRead(t, "", hullTestSolid), pitch, 0)
	low := math.Inf(1)
	for _, point := range hull.skin.points {
		low = math.Min(low, point.Y)
	}
	hullTestNear(t, "lowest corner of the skin", low, -hullTestHalfBox)
}

// TestTheSkinsTopIsWhereTheFilledCellsEndNotTheBoxsTop
//
//	tests: HullSubject
//	behaviour: at that pitch the skin's top is 2.3, eight filled layers up, and not the box's 2.5
//	anti-test of: TestTheSkinsFloorLiesOnTheFloorOfTheHullsBox
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_skins_top_is_where_the_filled_cells_end_not_the_boxs_top
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSkinsTopIsWhereTheFilledCellsEndNotTheBoxsTop(t *testing.T) {
	// Worked: cells are 1.2 cubes tall from the floor, and a cell is
	// filled when its middle is in the box: the ninth cell's middle is
	// at 8.5 times 1.2, which is 10.2, past the top at 10, so there are
	// eight layers of 0.6 m, 4.8 m, from -2.5 to 2.3.
	const pitch = 0.6 // picked by the cockpit work, 2026-12-15
	hull := hullTestAt(t, hullTestRead(t, "", hullTestSolid), pitch, 0)
	high := math.Inf(-1)
	for _, point := range hull.skin.points {
		high = math.Max(high, point.Y)
	}
	hullTestNear(t, "highest corner of the skin", high, 2.3)
}

// TestASkinThatIsNotMadeOfMeshesIsRefused
//
//	tests: HullSubject
//	behaviour: a staged skin holding a shape that is no mesh is an ErrHull that says so
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_skin_that_is_not_made_of_meshes_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASkinThatIsNotMadeOfMeshesIsRefused(t *testing.T) {
	recipe := hullTestRead(t, "", hullTestSolid)
	_, err := hullMake(hullTestName, recipe, hullTestSize, hullTestPitch, 0,
		hullTestBlobStage)
	if !errors.Is(err, ErrHull) || !strings.Contains(err.Error(), "mesh") {
		t.Errorf("error is %v, want an ErrHull that names meshes", err)
	}
}

// TestBothSkinsASetStagesAreMeshesTheSubjectReads
//
//	tests: HullSubject
//	behaviour: the exact wrap, a group of meshes, and the fitted skin, a mesh, both give a skin of faces
//	anti-test of: TestASkinThatIsNotMadeOfMeshesIsRefused
//	added: 2026-12-15
//
//	ft:id=assess.hull.both_skins_a_set_stages_are_meshes_the_subject_reads
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestBothSkinsASetStagesAreMeshesTheSubjectReads(t *testing.T) {
	recipe := hullTestRead(t, "", hullTestSolid)
	for _, smoothing := range []float64{0, 0.5} {
		hull := hullTestMake(t, recipe, smoothing)
		if len(hull.skin.faces) == 0 {
			t.Errorf("smoothing %v: the skin has no faces", smoothing)
		}
	}
}

// hullTestCriteria is the ids of the suite's seven criteria, in order.
// Defined by the specification of HullSuite.
var hullTestCriteria = []string{
	"hull.proportions", "hull.fairness", "hull.walls", "hull.sights",
	"hull.rooms", "hull.symmetry", "hull.closed",
}

// TestTheHullSuiteHasSevenCriteriaInOrder
//
//	tests: HullSuite
//	behaviour: the suite is of the family hull and has the seven criteria in the order specified
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_hull_suite_has_seven_criteria_in_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheHullSuiteHasSevenCriteriaInOrder(t *testing.T) {
	suite, err := HullSuite(HullOptions{})
	if err != nil {
		t.Fatalf("HullSuite: %v", err)
	}
	if suite.Family() != HullFamily || HullFamily != "hull" {
		t.Errorf("family is %q, want hull", suite.Family())
	}
	var ids []string
	for _, criterion := range suite.Criteria() {
		ids = append(ids, criterion.ID())
	}
	if !slices.Equal(ids, hullTestCriteria) {
		t.Errorf("criteria are %v, want %v", ids, hullTestCriteria)
	}
}

// TestNoCriterionOfTheHullSuiteIsGivenTwice
//
//	tests: HullSuite
//	behaviour: no criterion id is given twice, and each one begins with the family's word
//	anti-test of: TestTheHullSuiteHasSevenCriteriaInOrder
//	added: 2026-12-15
//
//	ft:id=assess.hull.no_criterion_of_the_hull_suite_is_given_twice
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoCriterionOfTheHullSuiteIsGivenTwice(t *testing.T) {
	suite, err := HullSuite(HullOptions{})
	if err != nil {
		t.Fatalf("HullSuite: %v", err)
	}
	seen := map[string]bool{}
	for _, criterion := range suite.Criteria() {
		id := criterion.ID()
		if seen[id] || !strings.HasPrefix(id, HullFamily+".") {
			t.Errorf("criterion %q is given twice or has no family", id)
		}
		seen[id] = true
	}
	if len(seen) != len(hullTestCriteria) {
		t.Errorf("%d criteria, want %d", len(seen), len(hullTestCriteria))
	}
}

// hullTestSight is a sight of the name from one end to the other.
func hullTestSight(name string, from, to maths.Vec) HullSight {
	return HullSight{Name: name, From: from, To: to}
}

// TestHullSuiteRefusesOptionsThatMakeNoSense
//
//	tests: HullSuite
//	behaviour: a bad limit, a ratio, a sight, a room or a piece count each is an ErrHull naming the fault
//	added: 2026-12-15
//
//	ft:id=assess.hull.hull_suite_refuses_options_that_make_no_sense
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHullSuiteRefusesOptionsThatMakeNoSense(t *testing.T) {
	one, two := maths.V(0, 0, 0), maths.V(1, 0, 0)
	empty := maths.NewBox(maths.V(1, 1, 1), maths.V(1, 2, 2))
	upside := maths.NewBox(maths.V(0, 0, 0), maths.V(1, -1, 1))
	whole := maths.NewBox(maths.V(0, 0, 0), maths.V(1, 1, 1))
	good := HullRatio{Name: "r", Of: hullTestAcross, Over: hullTestUp, Want: 1}
	for _, refused := range []struct {
		what string
		opts HullOptions
		word string
	}{
		{"normal below nought", HullOptions{MaxNormalDeg: -1},
			"MaxNormalDeg"},
		{"stepped share not a number",
			HullOptions{MaxSteppedShare: math.NaN()}, "MaxSteppedShare"},
		{"off cells infinite", HullOptions{MaxOffCells: math.Inf(1)},
			"MaxOffCells"},
		{"wall metres below nought", HullOptions{MinWallM: -0.1},
			"MinWallM"},
		{"wall cells below nought", HullOptions{MinWallCells: -1},
			"MinWallCells"},
		{"lopsided below nought", HullOptions{MaxLopsided: -1},
			"MaxLopsided"},
		{"pieces below nought", HullOptions{Pieces: -1}, "Pieces"},
		{"ratio with no name", HullOptions{Ratios: []HullRatio{
			{Of: hullTestAcross, Over: hullTestUp, Want: 1}}}, "Ratios"},
		{"ratio wanting nought", HullOptions{Ratios: []HullRatio{
			{Name: "r", Want: 0}}}, "Want"},
		{"ratio wanting below nought", HullOptions{Ratios: []HullRatio{
			{Name: "r", Want: -1}}}, "Want"},
		{"ratio wanting no number", HullOptions{Ratios: []HullRatio{
			{Name: "r", Want: math.NaN()}}}, "Want"},
		{"ratio within below nought", HullOptions{Ratios: []HullRatio{
			{Name: "r", Want: 1, Within: -0.1}}}, "Within"},
		{"a clear sight with no name", HullOptions{Clear: []HullSight{
			hullTestSight("", one, two)}}, "Clear"},
		{"a blocked sight with no name", HullOptions{Blocked: []HullSight{
			hullTestSight("", one, two)}}, "Blocked"},
		{"a sight of one place", HullOptions{Clear: []HullSight{
			hullTestSight("s", one, one)}}, "one place"},
		{"a room with no name", HullOptions{Rooms: []HullRoom{
			{Box: maths.NewBox(one, maths.V(1, 1, 1))}}}, "Rooms"},
		{"a room with no volume", HullOptions{Rooms: []HullRoom{
			{Name: "r", Box: empty}}}, "empty"},
		{"a room with its top below its bottom", HullOptions{
			Rooms: []HullRoom{{Name: "r", Box: upside}}}, "empty"},
		{"a room with a margin below nought", HullOptions{
			Rooms: []HullRoom{{Name: "r", Box: whole,
				Margin: -0.1}}}, "Margin"},
		{"a room with a margin that is no number", HullOptions{
			Rooms: []HullRoom{{Name: "r", Box: whole,
				Margin: math.NaN()}}}, "Margin"},
		{"a room with an infinite margin", HullOptions{
			Rooms: []HullRoom{{Name: "r", Box: whole,
				Margin: math.Inf(1)}}}, "Margin"},
	} {
		_, err := HullSuite(refused.opts)
		if !errors.Is(err, ErrHull) {
			t.Errorf("%s: error is %v, want ErrHull", refused.what, err)
			continue
		}
		if !strings.Contains(err.Error(), refused.word) {
			t.Errorf("%s: error %q does not say %q", refused.what, err,
				refused.word)
		}
	}
	if _, err := HullSuite(HullOptions{Ratios: []HullRatio{good}}); err != nil {
		t.Errorf("the good ratio is refused: %v", err)
	}
}

// TestHullSuiteAcceptsTheNearestGoodOptions
//
//	tests: HullSuite
//	behaviour: no options, tiny limits, a within of nought and a room a hair thick are all accepted
//	anti-test of: TestHullSuiteRefusesOptionsThatMakeNoSense
//	added: 2026-12-15
//
//	ft:id=assess.hull.hull_suite_accepts_the_nearest_good_options
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHullSuiteAcceptsTheNearestGoodOptions(t *testing.T) {
	const hair = 1e-9 // picked by the cockpit work, 2026-12-15: above nought
	room := maths.NewBox(maths.V(0, 0, 0), maths.V(hair, hair, hair))
	for what, opts := range map[string]HullOptions{
		"none": {},
		"tiny limits": {MaxNormalDeg: hair, MaxSteppedShare: hair,
			MaxOffCells: hair, MinWallM: hair, MinWallCells: hair,
			MaxLopsided: hair, Pieces: 1},
		"within nought": {Ratios: []HullRatio{{Name: "r",
			Of: hullTestAcross, Over: hullTestUp, Want: hair}}},
		"sights a hair long": {
			Clear: []HullSight{hullTestSight("c", maths.V(0, 0, 0),
				maths.V(hair, 0, 0))},
			Blocked: []HullSight{hullTestSight("b", maths.V(0, 0, 0),
				maths.V(0, hair, 0))}},
		"a thin room": {Rooms: []HullRoom{{Name: "r", Box: room}},
			Pieces: 5},
	} {
		if _, err := HullSuite(opts); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// TestALimitOfNoughtIsTheLimitPicked
//
//	tests: HullSuite
//	behaviour: with no options a wall of one cell is a feature advisory against the picked two cells
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_limit_of_nought_is_the_limit_picked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALimitOfNoughtIsTheLimitPicked(t *testing.T) {
	// Worked: the shell's walls are one cube, 0.5 m, which at a pitch
	// of 0.5 m is 1.0 cell. 0.5 m is over the 0.02 m picked, so it is
	// no thin wall, and 1.0 cell is under the 2.0 cells picked.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestShellOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0), HullOptions{})
	hullTestNone(t, report, CodeWallThin)
	found := hullTestOne(t, report, CodeFeatureThin,
		sassess.SeverityAdvisory, "form")
	hullTestMeasure(t, found.Measurement, "cells", 1.0, 2.0, true)
}

// TestAGivenLimitReplacesTheLimitPicked
//
//	tests: HullSuite
//	behaviour: a least of half a cell finds no such wall, and one of one and a half is measured as given
//	anti-test of: TestALimitOfNoughtIsTheLimitPicked
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_given_limit_replaces_the_limit_picked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGivenLimitReplacesTheLimitPicked(t *testing.T) {
	recipe := hullTestRead(t, "", hullTestSolid, hullTestShellOp)
	hull := hullTestMake(t, recipe, 0)
	lenient := hullTestAssess(t, hull, HullOptions{MinWallCells: 0.5})
	hullTestNone(t, lenient, CodeFeatureThin)
	strict := hullTestAssess(t, hull, HullOptions{MinWallCells: 1.5})
	found := hullTestOne(t, strict, CodeFeatureThin,
		sassess.SeverityAdvisory, "form")
	hullTestMeasure(t, found.Measurement, "cells", 1.0, 1.5, true)
}

// TestASubjectNotMadeByHullSubjectIsInvalidToEveryCriterion
//
//	tests: HullSuite
//	behaviour: each of the seven criteria gives ErrInvalidSubject for a subject of another maker
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_subject_not_made_by_hull_subject_is_invalid_to_every_criterion
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASubjectNotMadeByHullSubjectIsInvalidToEveryCriterion(t *testing.T) {
	suite, err := HullSuite(HullOptions{})
	if err != nil {
		t.Fatalf("HullSuite: %v", err)
	}
	other, err := SubjectFromParts("other", []sassess.PartRef{{
		Path: "form", Bounds: maths.NewBox(maths.V(0, 0, 0),
			maths.V(1, 1, 1)),
	}})
	if err != nil {
		t.Fatalf("SubjectFromParts: %v", err)
	}
	for _, criterion := range suite.Criteria() {
		_, err := criterion.Assess(context.Background(), other)
		if !errors.Is(err, ErrInvalidSubject) {
			t.Errorf("%s: error is %v, want ErrInvalidSubject",
				criterion.ID(), err)
		}
	}
}

// TestEveryCriterionAssessesASubjectMadeByHullSubject
//
//	tests: HullSuite
//	behaviour: each of the seven criteria assesses a subject made by HullSubject without an error
//	anti-test of: TestASubjectNotMadeByHullSubjectIsInvalidToEveryCriterion
//	added: 2026-12-15
//
//	ft:id=assess.hull.every_criterion_assesses_a_subject_made_by_hull_subject
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryCriterionAssessesASubjectMadeByHullSubject(t *testing.T) {
	suite, err := HullSuite(HullOptions{})
	if err != nil {
		t.Fatalf("HullSuite: %v", err)
	}
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSolid), 0)
	for _, criterion := range suite.Criteria() {
		if _, err := criterion.Assess(context.Background(), hull); err != nil {
			t.Errorf("%s: %v", criterion.ID(), err)
		}
	}
}

// TestAcrossAndUpChordsMeasureTheHullsWidthAndHeight
//
//	tests: HullSuite
//	behaviour: on the slab an across chord is 5 m and an up chord is 2 m, each to a hundredth of the pitch
//	added: 2026-12-15
//
//	ft:id=assess.hull.across_and_up_chords_measure_the_hulls_width_and_height
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAcrossAndUpChordsMeasureTheHullsWidthAndHeight(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	// Worked: the line across at Y -1.5 is inside the slab from X -2.5
	// to 2.5, the box's width, 5 m. The line up at X 0 is inside from
	// Y -2.5 to -0.5, the slab's top, 2 m. Each end is found to a
	// hundredth of the pitch, 0.005 m, so each length to 0.005.
	across := hull.chord(hullTestAcross)
	hullTestWithin(t, "across chord", across.length(), 5.0, hullTestFinish)
	hullTestPoint(t, "across chord's middle", across.middle(),
		maths.V(0, -1.5, 0))
	up := hull.chord(hullTestUp)
	hullTestWithin(t, "up chord", up.length(), 2.0, hullTestFinish)
	hullTestPoint(t, "up chord's middle", up.middle(),
		maths.V(0, -1.5, 0))
}

// TestAChordThatMeetsNothingMeasuresNought
//
//	tests: HullSuite
//	behaviour: lines above the slab and past the box's end measure nought, centred in the box
//	anti-test of: TestAcrossAndUpChordsMeasureTheHullsWidthAndHeight
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_chord_that_meets_nothing_measures_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChordThatMeetsNothingMeasuresNought(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	// Worked: the slab's top is Y -0.5, so a line across at 1.5 is
	// clear of it, and its middle is the middle of the box's width,
	// X 0. A station of 4 is past the box's Z of 2.5.
	above := hull.chord(HullChord{Station: 0, At: 1.5})
	hullTestNear(t, "chord above the slab", above.length(), 0)
	hullTestPoint(t, "the middle of the line", above.middle(),
		maths.V(0, 1.5, 0))
	past := hull.chord(HullChord{Station: 4, At: -1.5})
	hullTestNear(t, "chord past the box", past.length(), 0)
}

// TestARatioJustInsideWithinIsNotAFinding
//
//	tests: HullSuite
//	behaviour: a ratio of 2.5, 0.02 from the wanted one, with a tolerance of 0.05, gives no finding
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_ratio_just_inside_within_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARatioJustInsideWithinIsNotAFinding(t *testing.T) {
	// Worked: 5 over 2 is 2.5, and from the wanted 2.48 it is 0.02 away,
	// which is under 0.05 even with the 0.007 the chords may be out by.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	report := hullTestAssess(t, hull, hullTestSlabOptions(2.48, 0.05))
	hullTestNone(t, report, CodeHullProportion)
}

// TestARatioJustOutsideWithinAboveWantIsAWarning
//
//	tests: HullSuite
//	behaviour: the same ratio with a tolerance of 0.01 is one warning measuring it against Want, too long
//	anti-test of: TestARatioJustInsideWithinIsNotAFinding
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_ratio_just_outside_within_above_want_is_a_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARatioJustOutsideWithinAboveWantIsAWarning(t *testing.T) {
	// Worked: 0.02 away is over 0.01 by 0.01, more than the 0.007 the
	// chords may be out by.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	report := hullTestAssess(t, hull, hullTestSlabOptions(2.48, 0.01))
	found := hullTestOne(t, report, CodeHullProportion,
		sassess.SeverityWarning, "form")
	hullTestMeasure(t, found.Measurement, "", hullTestSlabRatio, 2.48, false)
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(0, -1.5, 0))
	for _, word := range []string{"slab", "Over chord"} {
		if !strings.Contains(found.Message, word) {
			t.Errorf("message %q does not say %q", found.Message, word)
		}
	}
	if !strings.Contains(found.Hint, "Of chord shorter") {
		t.Errorf("hint %q does not say to shorten the Of chord", found.Hint)
	}
}

// TestARatioBelowWantIsAWarningMeasuredAsAMinimum
//
//	tests: HullSuite
//	behaviour: a ratio of 2.5 where 3 is wanted within 0.1 is one warning, a minimum, to lengthen Of
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_ratio_below_want_is_a_warning_measured_as_a_minimum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARatioBelowWantIsAWarningMeasuredAsAMinimum(t *testing.T) {
	// Worked: 3 less 2.5 is 0.5, over the tolerance of 0.1.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	report := hullTestAssess(t, hull, hullTestSlabOptions(3.0, 0.1))
	found := hullTestOne(t, report, CodeHullProportion,
		sassess.SeverityWarning, "form")
	hullTestMeasure(t, found.Measurement, "", hullTestSlabRatio, 3.0, true)
	if !strings.Contains(found.Hint, "Of chord longer") {
		t.Errorf("hint %q does not say to lengthen the Of chord", found.Hint)
	}
}

// TestARatioOnWantWithinAHairIsNotAFinding
//
//	tests: HullSuite
//	behaviour: a ratio of 2.5 where 2.5 is wanted, with a tolerance of 0.02, gives no finding
//	anti-test of: TestARatioBelowWantIsAWarningMeasuredAsAMinimum
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_ratio_on_want_within_a_hair_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARatioOnWantWithinAHairIsNotAFinding(t *testing.T) {
	// Worked: the chords are known to 0.005 each, so the ratio is 2.5
	// to 0.007, under 0.02.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	report := hullTestAssess(t, hull,
		hullTestSlabOptions(hullTestSlabRatio, 0.02))
	hullTestNone(t, report, CodeHullProportion)
}

// TestAnOverChordThatMeetsNoHullIsAWarningWithNoMeasurement
//
//	tests: HullSuite
//	behaviour: an Over chord past the hull is one warning, with no measurement, saying it meets no hull
//	added: 2026-12-15
//
//	ft:id=assess.hull.an_over_chord_that_meets_no_hull_is_a_warning_with_no_measurement
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOverChordThatMeetsNoHullIsAWarningWithNoMeasurement(t *testing.T) {
	// Worked: an up chord at X 3 is outside the box, whose side is 2.5.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	opts := hullTestSlabOptions(1, 1)
	opts.Ratios[0].Over = HullChord{Station: 0, At: 3, Up: true}
	report := hullTestAssess(t, hull, opts)
	found := hullTestOne(t, report, CodeHullProportion,
		sassess.SeverityWarning, "form")
	if found.Measurement != (sassess.Measurement{}) {
		t.Errorf("measurement is %+v, want none", found.Measurement)
	}
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(0, -1.5, 0))
	if !strings.Contains(found.Message, "no hull") {
		t.Errorf("message %q does not say the line meets no hull",
			found.Message)
	}
}

// TestAnOverChordThatMeetsTheHullGivesNoSuchWarning
//
//	tests: HullSuite
//	behaviour: the same ratio with an Over chord through the slab says nothing of a line meeting no hull
//	anti-test of: TestAnOverChordThatMeetsNoHullIsAWarningWithNoMeasurement
//	added: 2026-12-15
//
//	ft:id=assess.hull.an_over_chord_that_meets_the_hull_gives_no_such_warning
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOverChordThatMeetsTheHullGivesNoSuchWarning(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSlabOp), 0)
	report := hullTestAssess(t, hull,
		hullTestSlabOptions(hullTestSlabRatio, 0.02))
	hullTestNone(t, report, CodeHullProportion)
}

// TestAFaceLeaningFromTheFormIsSteppedAndItsShareIsMeasured
//
//	tests: HullSuite
//	behaviour: of two faces of equal area, one leaning 30 degrees, the stepped share is 0.5, at its middle
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_face_leaning_from_the_form_is_stepped_and_its_share_is_measured
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceLeaningFromTheFormIsSteppedAndItsShareIsMeasured(t *testing.T) {
	// Worked: the flat face is a half and leans 0 from the form's
	// straight up there, the other is a half and leans 30, over the 12
	// degrees picked; so the stepped share of the area is 0.5 over 1.
	// The middle of the leaning face is the mean of its corners:
	// x (-2 - 1 - 2) / 3, y (2.6 + 2.6 + 3.1) / 3, z (0 + 0 - cos 30) / 3.
	recipe := hullTestRead(t, "", hullTestSolid)
	hull := hullTestSkinned(t, recipe, hullTestTwoFaces(30))
	report := hullTestAssess(t, hull, HullOptions{})
	found := hullTestOne(t, report, CodeHullStepped,
		sassess.SeverityWarning, "skin")
	hullTestMeasure(t, found.Measurement, "", 0.5, 0.02, false)
	hullTestPoint(t, "focus", found.Region.Focus,
		maths.V(-5.0/3, 8.3/3, -math.Cos(math.Pi/6)/3))
	if !strings.Contains(found.Message, "1 of 2") {
		t.Errorf("message %q does not count one of two faces",
			found.Message)
	}
}

// TestAFaceLeaningLessThanTheMostIsNotStepped
//
//	tests: HullSuite
//	behaviour: the same skin with the face leaning only 5 degrees has no stepped face
//	anti-test of: TestAFaceLeaningFromTheFormIsSteppedAndItsShareIsMeasured
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_face_leaning_less_than_the_most_is_not_stepped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceLeaningLessThanTheMostIsNotStepped(t *testing.T) {
	// Worked: 5 degrees is under the 12 picked, so the share is nought.
	recipe := hullTestRead(t, "", hullTestSolid)
	hull := hullTestSkinned(t, recipe, hullTestTwoFaces(5))
	report := hullTestAssess(t, hull, HullOptions{})
	hullTestNone(t, report, CodeHullStepped)
}

// TestACornerStandingFarFromTheFormIsOff
//
//	tests: HullSuite
//	behaviour: a corner 0.3 m above the box where the limit is 0.25 m is one warning at the corner
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_corner_standing_far_from_the_form_is_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACornerStandingFarFromTheFormIsOff(t *testing.T) {
	// Worked: the limit is half a cell of 0.5 m, which is 0.25 m. The
	// corner at Y 2.8 is 0.3 above the top at 2.5, over its footprint,
	// and the others are on the top, at nought.
	a, b, c := hullTestFlat()
	c = c.Add(maths.V(0, 0.3, 0))
	recipe := hullTestRead(t, "", hullTestSolid)
	hull := hullTestSkinned(t, recipe, hullTestTriangle(a, b, c))
	report := hullTestAssess(t, hull, HullOptions{})
	found := hullTestOne(t, report, CodeHullOff, sassess.SeverityWarning,
		"skin")
	hullTestMeasure(t, found.Measurement, "m", 0.3, 0.25, false)
	hullTestPoint(t, "focus", found.Region.Focus, c)
}

// TestACornerWithinTheMostCellsFromTheFormIsNotOff
//
//	tests: HullSuite
//	behaviour: the same corner, with a most of 0.7 cells, which is 0.35 m, is not off
//	anti-test of: TestACornerStandingFarFromTheFormIsOff
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_corner_within_the_most_cells_from_the_form_is_not_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACornerWithinTheMostCellsFromTheFormIsNotOff(t *testing.T) {
	a, b, c := hullTestFlat()
	c = c.Add(maths.V(0, 0.3, 0))
	recipe := hullTestRead(t, "", hullTestSolid)
	hull := hullTestSkinned(t, recipe, hullTestTriangle(a, b, c))
	report := hullTestAssess(t, hull, HullOptions{MaxOffCells: 0.7})
	hullTestNone(t, report, CodeHullOff)
}

// TestAFinelyContouredSphereFollowsItsForm
//
//	tests: HullSuite
//	behaviour: a ball contoured at twelve cells of radius with some smoothing is not stepped and not off
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_finely_contoured_sphere_follows_its_form
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFinelyContouredSphereFollowsItsForm(t *testing.T) {
	// Picked by the cockpit work, 2026-12-15, so that the outcome is
	// certain: radius 3 m at a pitch of a quarter metre is 12 cells. A
	// triangle with its corners on a sphere of radius R and no side
	// longer than about 1.4 cells leans from the sphere's own normal at
	// its middle by at most about the arc sine of the side over R,
	// which is under 6 degrees, and the 12 degrees picked is twice
	// that. The corners are set on the field by sixteen bisections, so
	// they stand from it by far less than the half cell allowed.
	const pitch = 0.25 // picked by the cockpit work, 2026-12-15
	recipe := hullTestSphere(t, hullTestTolerant)
	report := hullTestAssess(t, hullTestAt(t, recipe, pitch, 0.5),
		HullOptions{})
	hullTestNone(t, report, CodeHullStepped)
	hullTestNone(t, report, CodeHullOff)
}

// TestACoarseUnsmoothedSphereIsStepped
//
//	tests: HullSuite
//	behaviour: the ball at six cells of radius with no smoothing is stepped over most of its skin
//	anti-test of: TestAFinelyContouredSphereFollowsItsForm
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_coarse_unsmoothed_sphere_is_stepped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACoarseUnsmoothedSphereIsStepped(t *testing.T) {
	// Worked: the exact wrap's faces all look along an axis. Those
	// within 12 degrees of the sphere's own normal are the ones near
	// the six poles: of the stair's area, which per unit of sphere is
	// |nx| + |ny| + |nz|, adding to 6 pi over the sphere, the polar caps
	// hold six times pi times sin^2 12 degrees, 0.81, which is 4.3 per
	// cent. So about 0.95 is stepped in the limit of ever finer cells.
	// At six cells the stair is coarser than that limit and has more
	// faces near its axes, so the test says only over 0.8, and far
	// over the 0.02 picked.
	report := hullTestAssess(t,
		hullTestMake(t, hullTestSphere(t, ""), 0), HullOptions{})
	found := hullTestOne(t, report, CodeHullStepped,
		sassess.SeverityWarning, "skin")
	if found.Measurement.Measured < 0.8 || found.Measurement.Measured > 1 {
		t.Errorf("stepped share is %v, want from 0.8 to 1",
			found.Measurement.Measured)
	}
	hullTestNear(t, "limit", found.Measurement.Limit, 0.02)
	if found.Measurement.Minimum {
		t.Error("a share of the skin stepped is a most, not a least")
	}
}

// TestAHeavilySmoothedSmallBoxIsOff
//
//	tests: HullSuite
//	behaviour: a box of four cells fitted with all the smoothing has a corner over a quarter cell off
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_heavily_smoothed_small_box_is_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHeavilySmoothedSmallBoxIsOff(t *testing.T) {
	// Picked by the cockpit work, 2026-12-15: smoothing 1 relaxes the
	// fitted skin eight times over with a pass of 0.72 and a pass back
	// of 0.5, which takes out every feature of a few cells; a box of
	// four cells is such a feature, and its corners are drawn inside
	// the box. The limit is a quarter of a cell, half the one picked
	// for the suite, because the rounding of a box of four cells at the
	// most smoothing, well under half a cell at its corners, is over
	// it, and the exact wrap, which has no rounding, is at nought.
	recipe := hullTestRead(t, "", hullTestSmallOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 1),
		HullOptions{MaxOffCells: 0.25})
	found := hullTestOne(t, report, CodeHullOff, sassess.SeverityWarning,
		"skin")
	if found.Measurement.Measured <= found.Measurement.Limit {
		t.Errorf("worst corner %v is within the limit %v",
			found.Measurement.Measured, found.Measurement.Limit)
	}
}

// TestTheSameSmallBoxWithNoSmoothingIsNotOff
//
//	tests: HullSuite
//	behaviour: the same box with no smoothing has every corner on the form, so none is off
//	anti-test of: TestAHeavilySmoothedSmallBoxIsOff
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_same_small_box_with_no_smoothing_is_not_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameSmallBoxWithNoSmoothingIsNotOff(t *testing.T) {
	// Worked: the exact wrap of cubes whose faces lie on cell borders
	// has its corners on the box, at a distance of nought.
	recipe := hullTestRead(t, "", hullTestSmallOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MaxOffCells: 0.25})
	hullTestNone(t, report, CodeHullOff)
}

// TestAWallBelowTheLeastMetresIsOneWarningCountingItsFaces
//
//	tests: HullSuite
//	behaviour: walls of a metre against a least of 1.1 m are one warning that counts 24 faces
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_wall_below_the_least_metres_is_one_warning_counting_its_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallBelowTheLeastMetresIsOneWarningCountingItsFaces(t *testing.T) {
	// Worked: the room is cubes 2 to 8 of ten, so each wall of the
	// box is two cubes, a metre. A walk in from any face of the skin,
	// from outside or from the room, takes eight steps of an eighth and
	// comes out at 1.0, where the form is nought. The skin has six
	// outer and six inner rectangles of two triangles, 24 faces, on
	// walls that thin.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MinWallM: 1.1, MinWallCells: 0.01})
	found := hullTestOne(t, report, CodeWallThin,
		sassess.SeverityWarning, "form")
	hullTestMeasure(t, found.Measurement, "m", 1.0, 1.1, true)
	if !strings.Contains(found.Message, "24 faces") {
		t.Errorf("message %q does not count 24 faces", found.Message)
	}
	hullTestNone(t, report, CodeFeatureThin)
}

// TestAWallAboveTheLeastMetresIsNotAFinding
//
//	tests: HullSuite
//	behaviour: the same walls against a least of 0.9 m give neither wall warning nor advisory
//	anti-test of: TestAWallBelowTheLeastMetresIsOneWarningCountingItsFaces
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_wall_above_the_least_metres_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallAboveTheLeastMetresIsNotAFinding(t *testing.T) {
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MinWallM: 0.9, MinWallCells: 0.01})
	hullTestNone(t, report, CodeWallThin)
	hullTestNone(t, report, CodeFeatureThin)
}

// TestAWallBelowTheLeastCellsIsOneAdvisoryMeasuredInCells
//
//	tests: HullSuite
//	behaviour: walls of two cells against a least of 2.5 cells are one advisory, in cells, and no warning
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_wall_below_the_least_cells_is_one_advisory_measured_in_cells
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallBelowTheLeastCellsIsOneAdvisoryMeasuredInCells(t *testing.T) {
	// Worked: a wall of a metre at a pitch of half a metre is 2.0
	// cells, under 2.5 and over the 0.01 m asked in metres.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MinWallM: 0.01, MinWallCells: 2.5})
	found := hullTestOne(t, report, CodeFeatureThin,
		sassess.SeverityAdvisory, "form")
	hullTestMeasure(t, found.Measurement, "cells", 2.0, 2.5, true)
	hullTestNone(t, report, CodeWallThin)
}

// TestAWallAboveTheLeastCellsIsNotAFinding
//
//	tests: HullSuite
//	behaviour: the same walls against a least of 1.5 cells are no advisory
//	anti-test of: TestAWallBelowTheLeastCellsIsOneAdvisoryMeasuredInCells
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_wall_above_the_least_cells_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallAboveTheLeastCellsIsNotAFinding(t *testing.T) {
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MinWallM: 0.01, MinWallCells: 1.5})
	hullTestNone(t, report, CodeFeatureThin)
}

// hullTestRoomWindow is the recipe of the room with its window.
func hullTestRoomWindow(t *testing.T) carve.Spec {
	t.Helper()
	return hullTestRead(t, "", hullTestSolid, hullTestRoomOp,
		hullTestWindowOp)
}

// TestASightClearThroughTheWindowIsNotBlocked
//
//	tests: HullSuite
//	behaviour: a line from the middle of the room out through the window meets nothing
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_sight_clear_through_the_window_is_not_blocked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASightClearThroughTheWindowIsNotBlocked(t *testing.T) {
	// Worked: from (0,0,0) to (-4,0,0) the line crosses the west wall,
	// X from -2.5 to -1.5, where the window is carved for Y and Z within
	// 0.5 of nought: nothing along it is inside the form.
	hull := hullTestMake(t, hullTestRoomWindow(t), 0)
	report := hullTestAssess(t, hull, HullOptions{Clear: []HullSight{
		hullTestSight("eye", maths.V(0, 0, 0), maths.V(-4, 0, 0))}})
	hullTestNone(t, report, CodeSightBlocked)
}

// TestASightClearThroughAWallIsBlockedByIt
//
//	tests: HullSuite
//	behaviour: a line from the middle of the room through the east wall is one warning, 0.875 m inside
//	anti-test of: TestASightClearThroughTheWindowIsNotBlocked
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_sight_clear_through_a_wall_is_blocked_by_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASightClearThroughAWallIsBlockedByIt(t *testing.T) {
	// Worked: from (0,0,0) to (4,0,0) in steps of an eighth, 32 of
	// them. The east wall is X 1.5 to 2.5, and the samples inside it,
	// not on its faces, are 1.625 to 2.375, which are seven; seven
	// times an eighth is 0.875. The first is at 1.625.
	hull := hullTestMake(t, hullTestRoomWindow(t), 0)
	report := hullTestAssess(t, hull, HullOptions{Clear: []HullSight{
		hullTestSight("eye", maths.V(0, 0, 0), maths.V(4, 0, 0))}})
	found := hullTestOne(t, report, CodeSightBlocked,
		sassess.SeverityWarning, "form")
	hullTestMeasure(t, found.Measurement, "m", 0.875, 0, false)
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(1.625, 0, 0))
	if !strings.Contains(found.Message, "eye") {
		t.Errorf("message %q does not name the sight", found.Message)
	}
}

// TestABlockedSightMeetingTheWallIsNotOpen
//
//	tests: HullSuite
//	behaviour: a line that has to meet the hull and meets the east wall gives no finding
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_blocked_sight_meeting_the_wall_is_not_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABlockedSightMeetingTheWallIsNotOpen(t *testing.T) {
	hull := hullTestMake(t, hullTestRoomWindow(t), 0)
	report := hullTestAssess(t, hull, HullOptions{Blocked: []HullSight{
		hullTestSight("post", maths.V(0, 0, 0), maths.V(4, 0, 0))}})
	hullTestNone(t, report, CodeSightOpen)
}

// TestABlockedSightPassingThroughTheWindowIsOpen
//
//	tests: HullSuite
//	behaviour: a line that has to meet the hull and goes out through the window is one warning, no number
//	anti-test of: TestABlockedSightMeetingTheWallIsNotOpen
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_blocked_sight_passing_through_the_window_is_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABlockedSightPassingThroughTheWindowIsOpen(t *testing.T) {
	hull := hullTestMake(t, hullTestRoomWindow(t), 0)
	report := hullTestAssess(t, hull, HullOptions{Blocked: []HullSight{
		hullTestSight("post", maths.V(0, 0, 0), maths.V(-4, 0, 0))}})
	found := hullTestOne(t, report, CodeSightOpen,
		sassess.SeverityWarning, "form")
	if found.Measurement != (sassess.Measurement{}) {
		t.Errorf("measurement is %+v, want none", found.Measurement)
	}
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(-2, 0, 0))
	if !strings.Contains(found.Message, "post") {
		t.Errorf("message %q does not name the sight", found.Message)
	}
}

// hullTestRoomOf is the options of one room of the half-side given
// about the middle, with the margin given.
func hullTestRoomOf(half, margin float64) HullOptions {
	return HullOptions{Rooms: []HullRoom{{
		Name:   "cockpit",
		Box:    maths.NewBox(maths.V(-half, -half, -half), maths.V(half, half, half)),
		Margin: margin,
	}}}
}

// TestARoomThatFitsWithMarginIsNotAFinding
//
//	tests: HullSuite
//	behaviour: a room 2 m across in the room of 3 m, with a margin of a quarter metre, gives no finding
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_room_that_fits_with_margin_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoomThatFitsWithMarginIsNotAFinding(t *testing.T) {
	// Worked: the cavity is X, Y and Z from -1.5 to 1.5. The room of
	// half a side of 1.0 stands at least 0.5 from every wall, over 0.25.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		hullTestRoomOf(1.0, 0.25))
	hullTestNone(t, report, CodeRoomTight)
}

// TestARoomThatTouchesAWallIsTightAndCountsItsPlaces
//
//	tests: HullSuite
//	behaviour: a room filling the cavity is one warning, nought clear of a wall, with 5824 places too near
//	anti-test of: TestARoomThatFitsWithMarginIsNotAFinding
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_room_that_touches_a_wall_is_tight_and_counts_its_places
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoomThatTouchesAWallIsTightAndCountsItsPlaces(t *testing.T) {
	// Worked: 24 places along a side of 3 m, from -1.5, are 3/23 apart.
	// A place is within 0.25 of a wall when one of its coordinates is
	// further out than 1.25: the first two and last two of each side,
	// 4 of 24. The others, 20 of 24, are clear, in 20 cubed, 8000, of
	// the 24 cubed, 13824. So 13824 less 8000, 5824, are too near. The
	// least is nought, at the box's corner, the first place looked at.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		hullTestRoomOf(1.5, 0.25))
	found := hullTestOne(t, report, CodeRoomTight, sassess.SeverityWarning,
		"form")
	hullTestMeasure(t, found.Measurement, "m", 0, 0.25, true)
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(-1.5, -1.5, -1.5))
	for _, word := range []string{"cockpit", "5824"} {
		if !strings.Contains(found.Message, word) {
			t.Errorf("message %q does not say %q", found.Message, word)
		}
	}
}

// TestARoomReachingIntoTheHullIsMeasuredBelowNought
//
//	tests: HullSuite
//	behaviour: a room 4 m across in the room of 3 m is measured below nought, inside the wall, at a corner
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_room_reaching_into_the_hull_is_measured_below_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoomReachingIntoTheHullIsMeasuredBelowNought(t *testing.T) {
	// Worked: the walls are 1.5 to 2.5. The places along a side of 4 m
	// are 4/23 apart from -2, and the second from an end is at 1.826,
	// 0.326 past the room's face, which is 7.5/23. At the corner where
	// all three are 1.826 the nearest outer face is 0.674 away and the
	// cavity is the root of three times 0.326 squared, 0.5648, away, so
	// the form is 0.5648 deep there; at an end, 2.0, the outer face is
	// only 0.5 away, so no place is deeper. The first such corner is
	// (-1.826,-1.826,-1.826), at index one of each side.
	const depth = 1.7320508075688772 * 7.5 / 23 // the root of 3, times 7.5/23
	const near = -2 + 4.0/23
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		hullTestRoomOf(2.0, 0.25))
	found := hullTestOne(t, report, CodeRoomTight, sassess.SeverityWarning,
		"form")
	hullTestMeasure(t, found.Measurement, "m", -depth, 0.25, true)
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(near, near, near))
}

// TestARoomTouchingTheWallWithNoMarginIsNotTight
//
//	tests: HullSuite
//	behaviour: the room that fills the cavity with a margin of nought is on the wall, and not tight
//	anti-test of: TestARoomReachingIntoTheHullIsMeasuredBelowNought
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_room_touching_the_wall_with_no_margin_is_not_tight
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoomTouchingTheWallWithNoMarginIsNotTight(t *testing.T) {
	// Worked: the least distance is nought, at the walls, and nought is
	// not below a margin of nought.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		hullTestRoomOf(1.5, 0))
	hullTestNone(t, report, CodeRoomTight)
}

// TestASymmetricBoxIsNotLopsidedWhenMirroredIsAsked
//
//	tests: HullSuite
//	behaviour: a box from X -2 to 2, asked to be mirrored, has no place unlike its mirror
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_symmetric_box_is_not_lopsided_when_mirrored_is_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASymmetricBoxIsNotLopsidedWhenMirroredIsAsked(t *testing.T) {
	// Worked: every place of the low half has a mirror at the same
	// height and station, and the box is the same distance each side of
	// X 0, so both are in or both are out.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestEvenOp), 0)
	report := hullTestAssess(t, hull, HullOptions{Mirrored: true})
	hullTestNone(t, report, CodeHullLopsided)
}

// TestAnOffCentreBoxIsLopsidedWhenMirroredIsAsked
//
//	tests: HullSuite
//	behaviour: a box from X -2 to 0, asked to be mirrored, is one warning, 8712 of 13824 places unlike
//	anti-test of: TestASymmetricBoxIsNotLopsidedWhenMirroredIsAsked
//	added: 2026-12-15
//
//	ft:id=assess.hull.an_off_centre_box_is_lopsided_when_mirrored_is_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOffCentreBoxIsLopsidedWhenMirroredIsAsked(t *testing.T) {
	// Worked: the places across run from -2.5 to 0 in 24 steps of 2.5/23.
	// Those with X above -2 and below 0 are indexes 5 to 22, 18 of
	// them, inside the box; the mirror of each is east of 0, outside.
	// Up and along, 22 of 24 each are inside, the two ends being on the
	// box's faces. So 18 times 22 times 22, 8712, of 24 cubed, 13824,
	// are unlike, a share of 0.6302083. The first is at across index 5,
	// up and along index 1.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestOffOp), 0)
	report := hullTestAssess(t, hull, HullOptions{Mirrored: true})
	found := hullTestOne(t, report, CodeHullLopsided,
		sassess.SeverityWarning, "form")
	hullTestMeasure(t, found.Measurement, "", 8712.0/13824.0, 0.002, false)
	hullTestPoint(t, "focus", found.Region.Focus,
		maths.V(-2.5+12.5/23, -2.5+5.0/23, -2.5+5.0/23))
}

// TestAnOffCentreBoxIsNotLopsidedWhenMirroredIsNotAsked
//
//	tests: HullSuite
//	behaviour: the off-centre box with no mirroring asked gives no finding
//	added: 2026-12-15
//
//	ft:id=assess.hull.an_off_centre_box_is_not_lopsided_when_mirrored_is_not_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOffCentreBoxIsNotLopsidedWhenMirroredIsNotAsked(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestOffOp), 0)
	report := hullTestAssess(t, hull, HullOptions{})
	hullTestNone(t, report, CodeHullLopsided)
}

// TestTheSameBoxIsLopsidedAgainstTheLimitPickedOnceMirroredIsAsked
//
//	tests: HullSuite
//	behaviour: with mirroring asked the same box is a warning against the picked share of 0.002
//	anti-test of: TestAnOffCentreBoxIsNotLopsidedWhenMirroredIsNotAsked
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_same_box_is_lopsided_against_the_limit_picked_once_mirrored_is_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameBoxIsLopsidedAgainstTheLimitPickedOnceMirroredIsAsked(
	t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestOffOp), 0)
	report := hullTestAssess(t, hull, HullOptions{Mirrored: true})
	found := hullTestOne(t, report, CodeHullLopsided,
		sassess.SeverityWarning, "form")
	hullTestNear(t, "limit", found.Measurement.Limit, 0.002)
}

// TestAClosedBoxHasNoOpenEdgeAndOnePiece
//
//	tests: HullSuite
//	behaviour: the exact wrap of one box has every edge on two faces and is one piece
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_closed_box_has_no_open_edge_and_one_piece
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAClosedBoxHasNoOpenEdgeAndOnePiece(t *testing.T) {
	// Worked: a box's twelve edges are each on two rectangles, and the
	// six diagonals of its rectangles on the two faces of each, so no
	// edge is on one face alone; the six rectangles share corners, so
	// the faces are one piece.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSolid), 0)
	report := hullTestAssess(t, hull, HullOptions{})
	hullTestNone(t, report, CodeHullOpen)
	hullTestNone(t, report, CodeHullPieces)
}

// TestASkinWithEdgesOnOneFaceAloneIsOpen
//
//	tests: HullSuite
//	behaviour: a skin of a square of two faces and a lone face has 7 open edges, the first at its middle
//	anti-test of: TestAClosedBoxHasNoOpenEdgeAndOnePiece
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_skin_with_edges_on_one_face_alone_is_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASkinWithEdgesOnOneFaceAloneIsOpen(t *testing.T) {
	// Worked: the square's faces are (0,1,2) and (0,2,3), sharing the
	// edge 0-2 and having 0-1, 1-2, 2-3 and 3-0 each alone; the lone
	// face (4,5,6) has three. That is 7. Edges are met in the order of
	// the faces' corners, so the first is 0-1, from (0,0,0) to (1,0,0),
	// whose middle is (0.5,0,0).
	recipe := hullTestRead(t, "", hullTestSolid)
	report := hullTestAssess(t, hullTestSkinned(t, recipe, hullTestPieces()),
		HullOptions{})
	found := hullTestOne(t, report, CodeHullOpen, sassess.SeverityWarning,
		"skin")
	hullTestMeasure(t, found.Measurement, "", 7, 0, false)
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(0.5, 0, 0))
}

// TestTwoSeparateBoxesAreMorePiecesThanOneAsked
//
//	tests: HullSuite
//	behaviour: two boxes that share no corner, with Pieces unsaid, are one warning measuring 2 against 1
//	added: 2026-12-15
//
//	ft:id=assess.hull.two_separate_boxes_are_more_pieces_than_one_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoSeparateBoxesAreMorePiecesThanOneAsked(t *testing.T) {
	// Worked: the boxes are cubes 0 to 4 and 6 to 10, two cubes apart
	// each way, so no corner is shared: 2 pieces, against the 1 that
	// an unsaid Pieces means.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestPairOps), 0)
	report := hullTestAssess(t, hull, HullOptions{})
	found := hullTestOne(t, report, CodeHullPieces,
		sassess.SeverityWarning, "skin")
	hullTestMeasure(t, found.Measurement, "", 2, 1, false)
}

// TestAsManyPiecesAsAskedIsNotAFinding
//
//	tests: HullSuite
//	behaviour: the same two boxes with Pieces asked to be 2 give no finding
//	anti-test of: TestTwoSeparateBoxesAreMorePiecesThanOneAsked
//	added: 2026-12-15
//
//	ft:id=assess.hull.as_many_pieces_as_asked_is_not_a_finding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAsManyPiecesAsAskedIsNotAFinding(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestPairOps), 0)
	report := hullTestAssess(t, hull, HullOptions{Pieces: 2})
	hullTestNone(t, report, CodeHullPieces)
}

// TestTheSmallestPieceIsWhereThePiecesWarningIs
//
//	tests: HullSuite
//	behaviour: of a square piece and a lone face the warning is at the middle of the lone face
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_smallest_piece_is_where_the_pieces_warning_is
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSmallestPieceIsWhereThePiecesWarningIs(t *testing.T) {
	// Worked: the lone face has corners (3,0,0), (4,0,0) and (3,1,0),
	// whose box is from (3,0,0) to (4,1,0), with its middle at
	// (3.5,0.5,0). The square has two faces and the lone one has one.
	recipe := hullTestRead(t, "", hullTestSolid)
	report := hullTestAssess(t, hullTestSkinned(t, recipe, hullTestPieces()),
		HullOptions{})
	found := hullTestOne(t, report, CodeHullPieces,
		sassess.SeverityWarning, "skin")
	hullTestPoint(t, "focus", found.Region.Focus, maths.V(3.5, 0.5, 0))
	if !strings.Contains(found.Message, "smallest piece: 1") {
		t.Errorf("message %q does not give the smallest piece's one face",
			found.Message)
	}
}

// TestTheBiggerPieceIsNotWhereThePiecesWarningIs
//
//	tests: HullSuite
//	behaviour: the warning is not at the middle of the square piece, at (0.5, 0.5, 0)
//	anti-test of: TestTheSmallestPieceIsWhereThePiecesWarningIs
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_bigger_piece_is_not_where_the_pieces_warning_is
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheBiggerPieceIsNotWhereThePiecesWarningIs(t *testing.T) {
	recipe := hullTestRead(t, "", hullTestSolid)
	report := hullTestAssess(t, hullTestSkinned(t, recipe, hullTestPieces()),
		HullOptions{})
	found := hullTestOne(t, report, CodeHullPieces,
		sassess.SeverityWarning, "skin")
	if found.Region.Focus.X < 1 {
		t.Errorf("focus %v is by the square piece", found.Region.Focus)
	}
}

// hullTestPromptsPath is where the prompt document for hulls is, from the
// package's directory. Picked by the cockpit work, 2026-12-15: beside
// the instrument prompts.
const hullTestPromptsPath = "../doc/hull-prompts.md"

// hullTestCodes is every finding code of the hull suite.
var hullTestCodes = []string{
	CodeHullProportion, CodeHullStepped, CodeHullOff, CodeWallThin,
	CodeFeatureThin, CodeSightBlocked, CodeSightOpen, CodeRoomTight,
	CodeHullLopsided, CodeHullOpen, CodeHullPieces, CodeLookCoarse,
}

// hullTestPrompts is the text of the prompt document, ending the test
// when it cannot be read.
func hullTestPrompts(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(hullTestPromptsPath)
	if err != nil {
		t.Fatalf("reading the prompt document: %v", err)
	}
	return string(text)
}

// TestHullPromptsNameEveryFindingCode
//
//	tests: HullSuite
//	behaviour: the prompt document names every finding code the hull suite can give, in backticks
//	added: 2026-12-15
//
//	ft:id=assess.hull.hull_prompts_name_every_finding_code
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHullPromptsNameEveryFindingCode(t *testing.T) {
	text := hullTestPrompts(t)
	for _, code := range hullTestCodes {
		if !strings.Contains(text, "`"+code+"`") {
			t.Errorf("the prompt document does not name %q", code)
		}
	}
}

// TestHullPromptsNameOnlyWhatExists
//
//	tests: HullSuite
//	behaviour: every code in the prompt document's list of findings is a code the hull suite can give
//	anti-test of: TestHullPromptsNameEveryFindingCode
//	added: 2026-12-15
//
//	ft:id=assess.hull.hull_prompts_name_only_what_exists
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestHullPromptsNameOnlyWhatExists(t *testing.T) {
	// A code is lower case words joined by hyphens, and in the list of
	// findings it opens an item, in backticks, before its severity.
	row := regexp.MustCompile(
		"^- `([a-z]+(-[a-z]+)+)`, (warning|advisory):")
	rows := 0
	for _, line := range strings.Split(hullTestPrompts(t), "\n") {
		match := row.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		rows++
		if !slices.Contains(hullTestCodes, match[1]) {
			t.Errorf("the list names %q, which is not a finding code",
				match[1])
		}
	}
	if rows != len(hullTestCodes) {
		t.Errorf("the list has %d items of codes, want %d", rows,
			len(hullTestCodes))
	}
}

// hullTestThickRoomOp carves a room from cube 3 to 7, so that the walls
// of a solid are three cubes, 1.5 metres.
const hullTestThickRoomOp = "  - carve: {box: {min: [3, 3, 3], max: [7, 7, 7]}}\n"

// TestThickeningTheWallsOfTheCabinIsAnImprovement
//
//	tests: HullSuite
//	behaviour: a room carved smaller, so the walls are 1.5 m not 1 m, resolves wall-thin and nothing new
//	added: 2026-12-15
//
//	ft:id=assess.hull.thickening_the_walls_of_the_cabin_is_an_improvement
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThickeningTheWallsOfTheCabinIsAnImprovement(t *testing.T) {
	// Worked: against a least of 1.1 m the walls of a metre are the one
	// warning, and walls of 1.5 m, three cubes, are not: a walk in from
	// a face comes out of the form at 1.5, over the 1.1. Nothing else
	// is found of either box, whose rectangles are closed and aligned,
	// but that the room is sealed: its walls are a piece of the skin
	// with no corner shared with the outside, so two pieces are asked.
	opts := HullOptions{MinWallM: 1.1, Pieces: 2}
	before := hullTestAssess(t, hullTestMake(t, hullTestRead(t, "",
		hullTestSolid, hullTestRoomOp), 0), opts)
	after := hullTestAssess(t, hullTestMake(t, hullTestRead(t, "",
		hullTestSolid, hullTestThickRoomOp), 0), opts)
	hullTestOne(t, before, CodeWallThin, sassess.SeverityWarning, "form")
	if len(before.Findings()) != 1 || len(after.Findings()) != 0 {
		t.Errorf("findings before %+v and after %+v, want one and none",
			before.Findings(), after.Findings())
	}
	if !after.Delta(before).Improved() {
		t.Error("the thicker walls are not an improvement")
	}
}

// TestThinningTheWallsOfTheCabinIsNotAnImprovement
//
//	tests: HullSuite
//	behaviour: a room carved larger, so the walls are half a metre, adds wall-thin and is no improvement
//	anti-test of: TestThickeningTheWallsOfTheCabinIsAnImprovement
//	added: 2026-12-15
//
//	ft:id=assess.hull.thinning_the_walls_of_the_cabin_is_not_an_improvement
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestThinningTheWallsOfTheCabinIsNotAnImprovement(t *testing.T) {
	opts := HullOptions{MinWallM: 1.1, Pieces: 2}
	before := hullTestAssess(t, hullTestMake(t, hullTestRead(t, "",
		hullTestSolid, hullTestThickRoomOp), 0), opts)
	after := hullTestAssess(t, hullTestMake(t, hullTestRead(t, "",
		hullTestSolid, hullTestShellOp), 0), opts)
	hullTestOne(t, after, CodeWallThin, sassess.SeverityWarning, "form")
	if after.Delta(before).Improved() {
		t.Error("the thinner walls are an improvement")
	}
}

// The ops and sizes the tests of the second pass use. Each was picked by
// the cockpit work, 2026-12-15, to make the shape its name says.
const (
	// hullTestOffCellsOp fills X from -0.95 to 0.95: cubes 3.1 to 6.9
	// across, a width of 1.9 m, which no sample of an eighth of a metre
	// lands on.
	hullTestOffCellsOp = "  - fill: {box: {min: [3.1, 0, 0], max: [6.9, 10, 10]}, paint: 1}\n"
	// hullTestFractionalRoomOp carves a room from cube 2.1 to 7.9, so
	// that the form's walls are 2.1 cubes, 1.05 m, and the skin's, whose
	// cubes are whole, are two.
	hullTestFractionalRoomOp = "  - carve: {box: {min: [2.1, 2.1, 2.1], max: [7.9, 7.9, 7.9]}}\n"
	// hullTestFinePitch is a pitch a thousandth of a metre. Picked: so
	// small that two cells are 0.002 m, and a look of that spacing over
	// a few metres is far past the most places the suite looks at.
	hullTestFinePitch = 0.001
	// hullTestChordTolerance is a hundredth of the pitch of half a
	// metre. Defined by the specification of the chords' ends.
	hullTestChordTolerance = 0.005
)

// hullTestFine is the subject with its pitch said to be a thousandth of
// a metre, the form and the skin as they were, so that the places the
// suite looks at are many without a grid of as many cells being made.
func hullTestFine(hull hullSubject) hullSubject {
	hull.pitch = hullTestFinePitch
	return hull
}

// TestAChordAcrossABoxOffTheCellsIsItsWidthToAHundredthOfThePitch
//
//	tests: HullSuite
//	behaviour: a chord across a box 1.9 m wide, whose faces no sample lands on, is 1.9 m to 0.005 m
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_chord_across_a_box_off_the_cells_is_its_width_to_a_hundredth_of_the_pitch
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChordAcrossABoxOffTheCellsIsItsWidthToAHundredthOfThePitch(
	t *testing.T) {
	// Worked: cubes 3.1 to 6.9 are X (3.1-5)/2 = -0.95 to 0.95, a width
	// of 1.9. Each end is halved to between samples an eighth apart down
	// to under 0.005, and its middle taken, so within 0.0025 of the
	// face, and the chord within 0.005 of the width.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestOffCellsOp), 0)
	across := hull.chord(HullChord{Station: 0, At: 0})
	hullTestWithin(t, "chord across", across.length(), 1.9,
		hullTestChordTolerance)
}

// TestAChordIsNotTheDistanceBetweenItsFirstAndLastSamples
//
//	tests: HullSuite
//	behaviour: the same chord is not 1.75 m, the distance from the first sample inside to the last
//	anti-test of: TestAChordAcrossABoxOffTheCellsIsItsWidthToAHundredthOfThePitch
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_chord_is_not_the_distance_between_its_first_and_last_samples
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChordIsNotTheDistanceBetweenItsFirstAndLastSamples(t *testing.T) {
	// Worked: the samples are at -2.5 and every eighth on. The first
	// inside -0.95 is -0.875, the last 0.875, which are 1.75 apart; the
	// chord is 0.15 over that.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestOffCellsOp), 0)
	across := hull.chord(HullChord{Station: 0, At: 0})
	if math.Abs(across.length()-1.75) < 0.1 {
		t.Errorf("chord is %v, the distance between samples", across.length())
	}
}

// TestTheLookAtARoomFollowsAFinePitchToTwoCellsApart
//
//	tests: HullSuite
//	behaviour: a room of 4.9 m at a pitch of 0.1 m is looked at in 26 places a side, 17576 in all
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_look_at_a_room_follows_a_fine_pitch_to_two_cells_apart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheLookAtARoomFollowsAFinePitchToTwoCellsApart(t *testing.T) {
	// Worked: two cells are 0.2 m, and 4.9 over 0.2 is 24.5, which is 25
	// gaps, so 26 places a side; 26 cubed is 17576. It is over the 24 at
	// least, and well under the most places.
	recipe := hullTestRead(t, "", hullTestSolid)
	hull := hullTestAt(t, recipe, 0.1, 0)
	report := hullTestAssess(t, hull, hullTestRoomOf(2.45, 0.25))
	found := hullTestOne(t, report, CodeRoomTight, sassess.SeverityWarning,
		"form")
	if !strings.Contains(found.Message, "of 17576 places") {
		t.Errorf("message %q does not count 17576 places", found.Message)
	}
	hullTestNone(t, report, CodeLookCoarse)
}

// TestTheLookAtARoomAtACoarsePitchIsTheLeastLooks
//
//	tests: HullSuite
//	behaviour: the same room at a pitch of half a metre is looked at in 24 places a side, 13824 in all
//	anti-test of: TestTheLookAtARoomFollowsAFinePitchToTwoCellsApart
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_look_at_a_room_at_a_coarse_pitch_is_the_least_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheLookAtARoomAtACoarsePitchIsTheLeastLooks(t *testing.T) {
	// Worked: two cells are a metre, 4.9 over 1 is 4.9, which is 5
	// gaps and 6 places, under the least of 24, which is 24 cubed, 13824.
	recipe := hullTestRead(t, "", hullTestSolid)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		hullTestRoomOf(2.45, 0.25))
	found := hullTestOne(t, report, CodeRoomTight, sassess.SeverityWarning,
		"form")
	if !strings.Contains(found.Message, "of 13824 places") {
		t.Errorf("message %q does not count 13824 places", found.Message)
	}
}

// TestTheMostPlacesOfALookBitesOnTheLongestSidesAlike
//
//	tests: HullSuite
//	behaviour: sides that need 33 places each, over a most of 20000 in all, are looked at in 27 each
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_most_places_of_a_look_bites_on_the_longest_sides_alike
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMostPlacesOfALookBitesOnTheLongestSidesAlike(t *testing.T) {
	// Worked: 6.3 m over 0.2 is 31.5, 32 gaps, 33 places a side, 35937
	// in all, over 20000. The share to keep is 20000 over 35937, 0.5565,
	// whose cube root is 0.822, and 33 times that is 27.1, so 27 a side:
	// 19683 in all, under 20000.
	counts, capped := hullAxes(maths.V(6.3, 6.3, 6.3), 0.2, 20000)
	if counts != [3]int{27, 27, 27} || !capped {
		t.Errorf("counts %v, capped %v, want 27 each and capped",
			counts, capped)
	}
}

// TestPlacesUnderTheMostAreAsManyAsTheGapNeedsOrTheLeastLooks
//
//	tests: HullSuite
//	behaviour: the same sides under a most of 100000 keep 33 places each, and short sides keep 24
//	anti-test of: TestTheMostPlacesOfALookBitesOnTheLongestSidesAlike
//	added: 2026-12-15
//
//	ft:id=assess.hull.places_under_the_most_are_as_many_as_the_gap_needs_or_the_least_looks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPlacesUnderTheMostAreAsManyAsTheGapNeedsOrTheLeastLooks(
	t *testing.T) {
	// Worked: 35937 places are under 100000, so each side keeps its 33.
	// Sides of a metre need 6 places at a gap of 0.2, under the 24 least.
	counts, capped := hullAxes(maths.V(6.3, 6.3, 6.3), 0.2, 100000)
	if counts != [3]int{33, 33, 33} || capped {
		t.Errorf("counts %v, capped %v, want 33 each, not capped",
			counts, capped)
	}
	counts, capped = hullAxes(maths.V(1, 1, 1), 0.2, 100000)
	if counts != [3]int{24, 24, 24} || capped {
		t.Errorf("counts %v, capped %v, want 24 each, not capped",
			counts, capped)
	}
}

// TestARoomLookHeldToTheMostPlacesIsToldAsAnAdvisory
//
//	tests: HullSuite
//	behaviour: a room of 3 m at a pitch of a thousandth of a metre is looked at coarsely, and the advisory says so
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_room_look_held_to_the_most_places_is_told_as_an_advisory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoomLookHeldToTheMostPlacesIsToldAsAnAdvisory(t *testing.T) {
	// Worked: two cells are 0.002 m and 3 m over that is 1500 gaps, 1501
	// places a side, over a million cubed, far past the most, 1048576.
	// The share to keep is the cube root of the most over the whole,
	// which times 1501 is the cube root of 1048576, 101.6, so 101 a
	// side: 101 cubed, 1030301, under the most. They stand 3 over 100,
	// 0.03 m apart, where 0.002 m was asked.
	room := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	hull := hullTestFine(hullTestMake(t, room, 0))
	report := hullTestAssess(t, hull, hullTestRoomOf(1.5, 0))
	found := hullTestOne(t, report, CodeLookCoarse,
		sassess.SeverityAdvisory, "form")
	hullTestMeasure(t, found.Measurement, "m", 0.03, 0.002, false)
	for _, word := range []string{"cockpit", "1030301"} {
		if !strings.Contains(found.Message, word) {
			t.Errorf("message %q does not say %q", found.Message, word)
		}
	}
}

// TestARoomLookWithinTheMostPlacesIsNotToldAsCoarse
//
//	tests: HullSuite
//	behaviour: the same room at a pitch of half a metre is looked at finely enough, and no advisory is given
//	anti-test of: TestARoomLookHeldToTheMostPlacesIsToldAsAnAdvisory
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_room_look_within_the_most_places_is_not_told_as_coarse
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoomLookWithinTheMostPlacesIsNotToldAsCoarse(t *testing.T) {
	room := hullTestRead(t, "", hullTestSolid, hullTestRoomOp)
	report := hullTestAssess(t, hullTestMake(t, room, 0),
		hullTestRoomOf(1.5, 0))
	hullTestNone(t, report, CodeLookCoarse)
}

// TestASymmetryLookHeldToTheMostPlacesIsToldAsAnAdvisory
//
//	tests: HullSuite
//	behaviour: a mirror look over a half box at a pitch of a thousandth of a metre is told as coarse
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_symmetry_look_held_to_the_most_places_is_told_as_an_advisory
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASymmetryLookHeldToTheMostPlacesIsToldAsAnAdvisory(t *testing.T) {
	// Worked: the half box is 2.5 by 5 by 5 metres, which at a gap of
	// 0.002 m is over a thousand places a side, and many millions in
	// all, over the most. The box is symmetric, so there is no
	// lopsided finding, and the spacing is far over 0.002.
	hull := hullTestFine(hullTestMake(t,
		hullTestRead(t, "", hullTestEvenOp), 0))
	report := hullTestAssess(t, hull, HullOptions{Mirrored: true})
	found := hullTestOne(t, report, CodeLookCoarse,
		sassess.SeverityAdvisory, "form")
	if found.Measurement.Measured <= found.Measurement.Limit {
		t.Errorf("spacing %v is not over the limit %v",
			found.Measurement.Measured, found.Measurement.Limit)
	}
	hullTestNone(t, report, CodeHullLopsided)
}

// TestASymmetryLookWithinTheMostPlacesIsNotToldAsCoarse
//
//	tests: HullSuite
//	behaviour: the same mirror look at a pitch of half a metre is fine enough, and no advisory is given
//	anti-test of: TestASymmetryLookHeldToTheMostPlacesIsToldAsAnAdvisory
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_symmetry_look_within_the_most_places_is_not_told_as_coarse
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASymmetryLookWithinTheMostPlacesIsNotToldAsCoarse(t *testing.T) {
	hull := hullTestMake(t, hullTestRead(t, "", hullTestEvenOp), 0)
	report := hullTestAssess(t, hull, HullOptions{Mirrored: true})
	hullTestNone(t, report, CodeLookCoarse)
}

// TestAFaceStandingOffTheFormIsNotAThinWall
//
//	tests: HullSuite
//	behaviour: a face 0.3 m above a solid box reads the box's wall from the box's surface, not a step
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_face_standing_off_the_form_is_not_a_thin_wall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceStandingOffTheFormIsNotAThinWall(t *testing.T) {
	// Worked: the face's corners are at Y 2.8, 0.3 over the top of the
	// box at 2.5. The walk starts on the surface, at 2.5, and the box is
	// five metres deep: past the metre, the greater of the limits, so
	// the wall is over two cells, and nothing is thin.
	a, b, c := hullTestFlat()
	lift := maths.V(0, 0.3, 0)
	skin := hullTestTriangle(a.Add(lift), b.Add(lift), c.Add(lift))
	hull := hullTestSkinned(t, hullTestRead(t, "", hullTestSolid), skin)
	report := hullTestAssess(t, hull, HullOptions{})
	hullTestNone(t, report, CodeFeatureThin)
	hullTestNone(t, report, CodeWallThin)
}

// TestAFaceStandingOffAThinWallReadsTheWall
//
//	tests: HullSuite
//	behaviour: the same face over the shell's wall of half a metre reads 1 cell, from the surface
//	anti-test of: TestAFaceStandingOffTheFormIsNotAThinWall
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_face_standing_off_a_thin_wall_reads_the_wall
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceStandingOffAThinWallReadsTheWall(t *testing.T) {
	// Worked: the shell's top wall is Y 2.0 to 2.5, half a metre, which
	// is one cell. From the surface at 2.5 the walk is 0.5 to the far
	// side, within 0.005.
	a, b, c := hullTestFlat()
	lift := maths.V(0, 0.3, 0)
	skin := hullTestTriangle(a.Add(lift), b.Add(lift), c.Add(lift))
	recipe := hullTestRead(t, "", hullTestSolid, hullTestShellOp)
	report := hullTestAssess(t, hullTestSkinned(t, recipe, skin),
		HullOptions{})
	found := hullTestOne(t, report, CodeFeatureThin,
		sassess.SeverityAdvisory, "form")
	hullTestMeasure(t, found.Measurement, "cells", 1.0, 2.0, true)
}

// TestAWallOffTheCellsIsMeasuredFromTheSurfaceToTheFarSide
//
//	tests: HullSuite
//	behaviour: walls of 1.05 m, whose skin is 1 m thick, are measured at 1.05 m, and 24 faces are too thin for 1.1
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_wall_off_the_cells_is_measured_from_the_surface_to_the_far_side
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallOffTheCellsIsMeasuredFromTheSurfaceToTheFarSide(t *testing.T) {
	// Worked: the room is cubes 2.1 to 7.9, so the form's walls are 2.1
	// cubes, 1.05 m, and the skin, of whole cubes, has its cavity faces
	// at 2 and 8, 0.05 m inside the form's wall. Each of the 24 faces
	// is moved to the form's surface, and from there walks 1.05 m to the
	// other face, to within 0.005; the room is sealed, so two pieces.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestFractionalRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MinWallM: 1.1, Pieces: 2})
	found := hullTestOne(t, report, CodeWallThin,
		sassess.SeverityWarning, "form")
	hullTestMeasure(t, found.Measurement, "m", 1.05, 1.1, true)
	if !strings.Contains(found.Message, "24 faces") {
		t.Errorf("message %q does not count 24 faces", found.Message)
	}
}

// TestAWallOfOnePointOhFiveMetresIsNotThinForALeastOfOneMetre
//
//	tests: HullSuite
//	behaviour: the same walls against a least of 1 m and the cells picked give no wall finding
//	anti-test of: TestAWallOffTheCellsIsMeasuredFromTheSurfaceToTheFarSide
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_wall_of_one_point_oh_five_metres_is_not_thin_for_a_least_of_one_metre
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallOfOnePointOhFiveMetresIsNotThinForALeastOfOneMetre(
	t *testing.T) {
	// Worked: 1.05 is over 1.0 by 0.05, far over the 0.005, and is 2.1
	// cells, over the 2 picked.
	recipe := hullTestRead(t, "", hullTestSolid, hullTestFractionalRoomOp)
	report := hullTestAssess(t, hullTestMake(t, recipe, 0),
		HullOptions{MinWallM: 1.0, Pieces: 2})
	hullTestNone(t, report, CodeWallThin)
	hullTestNone(t, report, CodeFeatureThin)
}

// TestTheExactWrapOfASphereAndOfACabinWithAWindowIsClosed
//
//	tests: HullSuite
//	behaviour: at smoothing nought, a coarse sphere and a windowed cabin have no open edge
//	added: 2026-12-15
//
//	ft:id=assess.hull.the_exact_wrap_of_a_sphere_and_of_a_cabin_with_a_window_is_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheExactWrapOfASphereAndOfACabinWithAWindowIsClosed(t *testing.T) {
	// Worked: the exact wrap joins cells into rectangles, and where a
	// rectangle's side is met by several smaller sides of another plane
	// those lie along it, so every edge has a face on its far side, as
	// a closed surface does: no edge is open. The cabin's window joins
	// its room to the outside, so it is one piece.
	for what, hull := range map[string]hullSubject{
		"sphere": hullTestMake(t, hullTestSphere(t, ""), 0),
		"cabin":  hullTestMake(t, hullTestRoomWindow(t), 0),
	} {
		report := hullTestAssess(t, hull, HullOptions{})
		if hits := hullTestCoded(report, CodeHullOpen); len(hits) != 0 {
			t.Errorf("%s: open edges %+v", what, hits)
		}
		hullTestNone(t, report, CodeHullPieces)
	}
}

// TestABoxWithOneFaceRemovedIsOpenAtThreeEdges
//
//	tests: HullSuite
//	behaviour: the exact wrap of a box less one triangle has 3 open edges, no other face along any
//	anti-test of: TestTheExactWrapOfASphereAndOfACabinWithAWindowIsClosed
//	added: 2026-12-15
//
//	ft:id=assess.hull.a_box_with_one_face_removed_is_open_at_three_edges
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoxWithOneFaceRemovedIsOpenAtThreeEdges(t *testing.T) {
	// Worked: the removed triangle had three edges, each shared with one
	// other face: two on edges of the box, with a face of the next side,
	// and its diagonal, with the triangle that made its rectangle. Each
	// is now on one face, and no other edge lies along any of them: a
	// box edge is only the one edge, and a diagonal is alone on its line.
	hull := hullTestMake(t, hullTestRead(t, "", hullTestSolid), 0)
	hull.skin.faces = hull.skin.faces[1:]
	report := hullTestAssess(t, hull, HullOptions{})
	found := hullTestOne(t, report, CodeHullOpen, sassess.SeverityWarning,
		"skin")
	hullTestMeasure(t, found.Measurement, "", 3, 0, false)
}
