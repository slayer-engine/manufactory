// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	valued "github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	reading "github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/ninjafilm/display/screen"
	"github.com/slayer-engine/ninjafilm/display/segment"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// gaugeTestTol is how close two lengths in metres, or two numbers of
// light, must be to count as equal. Picked by the cluster work,
// 2026-12-14: a nanometre, far below the rounding of a few sums of
// millimetres, and far above nothing a wrong layout could hide in.
const gaugeTestTol = 1e-9

// The instrument every gauge test starts from, in millimetres. Each was
// picked by the cluster work, 2026-12-14, as a plain round gauge whose
// numbers are easy to work by hand.
const (
	// gaugeTestRadius is the base case's radius.
	gaugeTestRadius = 40.0
	// gaugeTestDepth is the base case's depth.
	gaugeTestDepth = 30.0
	// gaugeTestBezel is the base case's bezel width.
	gaugeTestBezel = 3.0
	// gaugeTestWidth is the base needle's width at the pivot.
	gaugeTestWidth = 2.0
	// gaugeTestLength is the base needle's length, pivot to tip.
	gaugeTestLength = 30.0
	// gaugeTestTail is the base needle's tail.
	gaugeTestTail = 8.0
	// gaugeTestSquareWide is the width of the square case tests use.
	gaugeTestSquareWide = 80.0
	// gaugeTestSquareTall is the height of the square case tests use.
	gaugeTestSquareTall = 60.0
)

// The names the tests give parts and signals. Picked by the cluster
// work, 2026-12-14, short and free of strokes.
const (
	// gaugeTestName is the base instrument's name: a gadget's name.
	gaugeTestName = "tach-1"
	// gaugeTestDrums is the counter's name.
	gaugeTestDrums = "odo"
	// gaugeTestBoard is the board's name.
	gaugeTestBoard = "board"
	// gaugeTestSignal is the signal the base needle reads.
	gaugeTestSignal = "rpm"
)

// The depths and margins the well tests work by, in millimetres. Each
// was picked by the cockpit work, 2026-12-15.
const (
	// gaugeTestDeep is the depth of a case that has room for a counter
	// of ten faces: its well is 32.23 mm deep, so 60 mm leaves the case
	// 27.77 mm, far over the floor.
	gaugeTestDeep = 60.0
	// gaugeTestMargin is how far over or under the floor a case's
	// remaining depth is put, so that the test does not stand on a
	// rounding of sums of millimetres: a hundredth of a millimetre is
	// far over any such rounding and under any sensible step.
	gaugeTestMargin = 0.01
)

// gaugeTestOutliner is an outliner for the tests: every call gives
// one square loop as tall and wide as the height asked, standing on
// the baseline from x nought.
type gaugeTestOutliner struct{}

// Outline is one square loop, whatever the words.
func (gaugeTestOutliner) Outline(words, font string,
	height float64) ([][]artwork.Point, error) {
	return [][]artwork.Point{{{X: 0, Y: 0}, {X: height, Y: 0},
		{X: height, Y: height}, {X: 0, Y: height}}}, nil
}

// gaugeTestStill is a motion that is none of package joint's: it
// stands still, and says so at every time.
type gaugeTestStill struct{}

// At is no movement at every time.
func (gaugeTestStill) At(time.Duration) maths.Subspace {
	return maths.Local()
}

// gaugeTestLit is a segment controller that lights the region "a" at
// full level, in the region's own role, at every time.
type gaugeTestLit struct{}

// Validate is nil when the display has the region "a".
func (gaugeTestLit) Validate(regions map[string]bool) error {
	if !regions["a"] {
		return segment.ErrSegment
	}
	return nil
}

// Lights is the region "a" at full level.
func (gaugeTestLit) Lights(time.Duration) map[string]segment.Lit {
	return map[string]segment.Lit{"a": {Level: 1}}
}

// gaugeTestScheme is the scheme the tests colour by. Each colour was
// picked by the cluster work, 2026-12-14, for a linear light that is
// easy to know by hand: a screen colour of 255 or 0 in a part is one
// or nought in linear light, whatever the curve.
func gaugeTestScheme() cluster.Scheme {
	return cluster.Scheme{Name: "test", Roles: map[string]string{
		"face": "#ff0000", "ink": "#ffffff", "needle": "#00ff00",
		"bezel": "#0000ff", "caution": "#808080", "danger": "#000000",
		"normal": "#00ff00", "lit": "#ffff00", "unlit": "#202020",
		"glow": "#ffffff", "sky": "#0000ff", "ground": "#804000",
	}}
}

// gaugeTestDial is the scale every test needle and card reads by: nought
// to a hundred over 270 degrees, from 135 degrees left of up.
func gaugeTestDial() scale.Scale {
	return scale.Scale{Least: 0, Most: 100, Start: -135, Travel: 270}
}

// gaugeTestNeedle is a needle of the base size at the middle of the
// case, reading the base signal.
func gaugeTestNeedle(id string) cluster.Needle {
	return cluster.Needle{ID: id, Signal: gaugeTestSignal,
		Scale: gaugeTestDial(), Length: gaugeTestLength,
		Tail: gaugeTestTail, Width: gaugeTestWidth}
}

// gaugeTestFace is a face of words alone.
func gaugeTestFace() cluster.Face {
	return cluster.Face{Words: []cluster.Word{{Text: "RPM", Tall: 3,
		At: artwork.Point{X: 0, Y: -20}, Anchor: artwork.Middle}}}
}

// gaugeTestBase is a round gauge, radius 40, depth 30, bezel 3, with a
// face, one needle named "needle" and glass.
func gaugeTestBase() cluster.Instrument {
	return cluster.Instrument{Name: gaugeTestName, Title: "Tach",
		Scheme: gaugeTestScheme(),
		Case: cluster.Case{Radius: gaugeTestRadius,
			Depth: gaugeTestDepth, Bezel: gaugeTestBezel},
		Faces:   []cluster.Face{gaugeTestFace()},
		Needles: []cluster.Needle{gaugeTestNeedle("needle")},
		Glass:   true}
}

// gaugeTestPlus is the base gauge after an edit.
func gaugeTestPlus(edit func(*cluster.Instrument)) cluster.Instrument {
	made := gaugeTestBase()
	edit(&made)
	return made
}

// gaugeTestPanel is a panel of one round region, two millimetres in
// radius at the middle of its plane, lit in the role "lit" in the
// colour given, and kept lit by gaugeTestLit.
func gaugeTestPanel(darkens bool, lit maths.Light) *display.Panel {
	return &display.Panel{
		Display: segment.Segmented{
			Regions: []segment.Region{{ID: "a", Role: "lit",
				Marks: []artwork.Mark{{Kind: artwork.Circle,
					Radius: 2}}}},
			Control: []segment.Controller{gaugeTestLit{}}},
		Colours: display.Colours{"lit": lit}, Darkens: darkens}
}

// gaugeTestTube is a tube that shows nothing, ten by six millimetres.
func gaugeTestTube() *display.Tube {
	return &display.Tube{Screen: screen.Screen{Cols: 1, Rows: 1,
		Feed: screen.Still{}}, Width: 10, Height: 6}
}

// gaugeTestFull is the base gauge with one of every part, and an inset:
// a readout, a card, a tape, a counter of three drums, a board of
// three cells, a horizon, and a smaller round gauge with a needle. Its
// case is gaugeTestDeep deep, for the room its counter's drums need.
func gaugeTestFull() cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Depth = gaugeTestDeep
		made.Readouts = []cluster.Readout{{ID: "readout",
			At: artwork.Point{X: 22, Y: 15}, Wide: 10, Tall: 6,
			Panel: gaugeTestPanel(false, maths.RGB(.5, 0, 0))}}
		made.Cards = []cluster.Card{{ID: "card", Signal: "card",
			Turn: scale.Scale{Per: 360}, Face: gaugeTestFace(),
			At: artwork.Point{X: -20, Y: 10}, Radius: 10}}
		made.Tapes = []cluster.Tape{{ID: "tape", Signal: "tape",
			Scale: scale.Scale{Least: 0, Most: 10, Travel: 10},
			At:    artwork.Point{X: 20, Y: -5}, Wide: 3, Tall: 10,
			Role: "caution"}}
		made.Counters = []cluster.Counter{gaugeTestCounter(3, 10)}
		made.Boards = []cluster.Board{gaugeTestFlaps(2)}
		made.Horizons = []cluster.Horizon{{ID: "horizon",
			Attitude: "att", At: artwork.Point{X: 0, Y: 12}, Radius: 6}}
		inner := cluster.Instrument{Name: "manifold",
			Case: cluster.Case{Radius: gaugeTestSmallRadius, Depth: 8},
			Needles: []cluster.Needle{{ID: "mp", Signal: "mp",
				Scale: gaugeTestDial(), Length: 9, Width: 1}}}
		made.Insets = []cluster.Inset{{
			At: artwork.Point{X: -22, Y: -12}, Of: inner}}
	})
}

// gaugeTestCounter is a counter at (0, -10) of the drums and faces
// given, each window six millimetres wide and ten tall, with drums in
// the role "caution". It was at (0, -25) until the cockpit work,
// 2026-12-15, moved it up: a drum of ten faces is 15.92 mm in radius, so
// at y of -25 its box reached 40.9 mm down, past the 39 mm a case of 40
// mm radius lets a sunk part reach. At y of -10 the furthest corner of
// three drums is (9, 25.92) mm, 27.4 mm from the middle.
func gaugeTestCounter(drums, faces int) cluster.Counter {
	return cluster.Counter{ID: gaugeTestDrums, Signal: "odo", Step: 1,
		Drums: drums, Faces: faces, At: artwork.Point{X: 0, Y: -10},
		Wide: 6, Tall: 10, Ground: "caution"}
}

// gaugeTestWithDrums is the base gauge with a case gaugeTestDeep deep and
// the counter of the drums and faces given, so that the drums have room.
func gaugeTestWithDrums(drums, faces int) cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Depth = gaugeTestDeep
		made.Counters = []cluster.Counter{gaugeTestCounter(drums, faces)}
	})
}

// gaugeTestSmallRadius is the radius of the small gauge set into another,
// in millimetres. Picked by the cockpit work, 2026-12-15: its hole, set
// at (-22, -12), reaches 25.06 + 10 = 35.06 mm from the middle, inside
// the 37 mm of the base face, and the web left to the edge is 1.94 mm.
const gaugeTestSmallRadius = 10.0

// gaugeTestSmallNeedle is a needle for the small gauge set into another:
// named as the full fixture's, 1 mm wide and 9 mm long, reading "mp".
func gaugeTestSmallNeedle(id string) cluster.Needle {
	return cluster.Needle{ID: id, Signal: "mp", Scale: gaugeTestDial(),
		Length: 9, Width: 1}
}

// gaugeTestWithSmall is the base gauge with a small round gauge named
// "small", 10 mm in radius and 8 deep, set in it at (-22, -12), after
// the edit given has been made to the small gauge, which starts with a
// face of one letter, so that it has something on it.
func gaugeTestWithSmall(edit func(*cluster.Instrument)) cluster.Instrument {
	inner := cluster.Instrument{Name: "small",
		Case: cluster.Case{Radius: gaugeTestSmallRadius, Depth: 8},
		Faces: []cluster.Face{{Words: []cluster.Word{{Text: "S", Tall: 1,
			Anchor: artwork.Middle}}}}}
	edit(&inner)
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Insets = []cluster.Inset{{
			At: artwork.Point{X: -22, Y: -12}, Of: inner}}
	})
}

// gaugeTestFront is the full fixture less every part that is sunk, and
// with the base case's depth again: a card, a tape and a board are left,
// each standing in front of the face plate.
func gaugeTestFront() cluster.Instrument {
	made := gaugeTestFull()
	made.Case.Depth = gaugeTestDepth
	made.Readouts, made.Horizons = nil, nil
	made.Counters, made.Insets = nil, nil
	return made
}

// gaugeTestFlaps is a board of three cells at (0, 25), each eight
// millimetres wide and twelve tall, with the gap given between them.
func gaugeTestFlaps(gap float64) cluster.Board {
	return cluster.Board{ID: gaugeTestBoard,
		Signals: []string{"s1", "s2", "s3"}, Faces: 10,
		Snap: 100 * time.Millisecond, At: artwork.Point{X: 0, Y: 25},
		Wide: 8, Tall: 12, Gap: gap}
}

// gaugeTestBound binds every signal and attitude the fixtures read: a
// ramp from nought to a hundred over a second, and a level attitude.
func gaugeTestBound() cluster.Bound {
	ramp := reading.Ramp{From: 0, To: 100, Over: time.Second}
	return cluster.Bound{Signals: map[string]reading.Signal{
		"rpm": ramp, "card": ramp, "tape": ramp, "odo": ramp,
		"s1": ramp, "s2": ramp, "s3": ramp, "mp": ramp},
		Attitudes: map[string]reading.AttitudeSignal{
			"att": reading.Posed{}}}
}

// gaugeTestMovers is the instrument's joints, as the bound signals give
// them, or a failed test.
func gaugeTestMovers(t *testing.T,
	made cluster.Instrument) map[string]cluster.Mover {
	t.Helper()
	movers, err := made.Joints(gaugeTestBound())
	if err != nil {
		t.Fatalf("the fixture's joints: %v", err)
	}
	return movers
}

// gaugeTestLay is the layout of an instrument set in nothing, or a
// failed test.
func gaugeTestLay(t *testing.T, made cluster.Instrument) []gaugeSolid {
	t.Helper()
	solids, err := gaugeLayout(made, gaugeTestMovers(t, made), 0)
	if err != nil {
		t.Fatalf("gaugeLayout: %v", err)
	}
	return solids
}

// gaugeTestPaths is the paths of the solids, in order.
func gaugeTestPaths(solids []gaugeSolid) []string {
	paths := make([]string, len(solids))
	for i, solid := range solids {
		paths[i] = solid.path
	}
	return paths
}

// gaugeTestHas is whether a solid of the path is laid out.
func gaugeTestHas(solids []gaugeSolid, path string) bool {
	return slices.Contains(gaugeTestPaths(solids), path)
}

// gaugeTestFind is the solid of the path, or a failed test.
func gaugeTestFind(t *testing.T, solids []gaugeSolid,
	path string) gaugeSolid {
	t.Helper()
	for _, solid := range solids {
		if solid.path == path {
			return solid
		}
	}
	t.Fatalf("no solid %q among %v", path, gaugeTestPaths(solids))
	return gaugeSolid{}
}

// gaugeTestOrigin is where a solid's own origin stands, in metres, when
// its frames put it at rest: each frame's place taken in turn from the
// innermost out.
func gaugeTestOrigin(part gaugeSolid) maths.Vec {
	at := maths.Vec{}
	for i := len(part.frames) - 1; i >= 0; i-- {
		at = part.frames[i].trans.Out(at)
	}
	return at
}

// gaugeTestJoints is the places of the frames that carry a joint.
func gaugeTestJoints(part gaugeSolid) []int {
	var places []int
	for i, frame := range part.frames {
		if frame.joint != nil {
			places = append(places, i)
		}
	}
	return places
}

// gaugeTestHinge is where the frame that carries the solid's joint
// stands, in metres, at rest, and the joint. The solid has exactly one
// joint, or the test fails.
func gaugeTestHinge(t *testing.T, part gaugeSolid) (maths.Vec, thing.Motion) {
	t.Helper()
	places := gaugeTestJoints(part)
	if len(places) != 1 {
		t.Fatalf("%s has joints in frames %v, want exactly one",
			part.path, places)
	}
	at := part.frames[places[0]].trans.Origin
	for i := places[0] - 1; i >= 0; i-- {
		at = part.frames[i].trans.Out(at)
	}
	return at, part.frames[places[0]].joint
}

// gaugeTestNear fails the test when a length is not the length wanted.
func gaugeTestNear(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > gaugeTestTol {
		t.Errorf("%s = %.12g, want %.12g", what, got, want)
	}
}

// gaugeTestAt fails the test when a point is not the point wanted.
func gaugeTestAt(t *testing.T, what string, got maths.Vec, x, y, z float64) {
	t.Helper()
	if !got.Near(maths.V(x, y, z), gaugeTestTol) {
		t.Errorf("%s = (%.9g, %.9g, %.9g), want (%.9g, %.9g, %.9g)",
			what, got.X, got.Y, got.Z, x, y, z)
	}
}

// gaugeTestShape fails the test unless the solid is of the kind with
// the radius, length and size wanted, in metres.
func gaugeTestShape(t *testing.T, part gaugeSolid, kind string,
	radius, length float64, size [3]float64) {
	t.Helper()
	solid := part.solid
	if solid.Kind != kind {
		t.Errorf("%s is a %q, want a %q", part.path, solid.Kind, kind)
	}
	gaugeTestNear(t, part.path+" radius", solid.Radius, radius)
	gaugeTestNear(t, part.path+" length", solid.Length, length)
	for i := range size {
		gaugeTestNear(t, part.path+" size", solid.Size[i], size[i])
	}
}

// gaugeTestMillimetres fails the test unless the solid's origin on the
// plane is the place wanted, in millimetres.
func gaugeTestMillimetres(t *testing.T, part gaugeSolid, x, y float64) {
	t.Helper()
	gaugeTestNear(t, part.path+" origin x", part.origin.X, x)
	gaugeTestNear(t, part.path+" origin y", part.origin.Y, y)
}

// gaugeTestSame fails the test unless the solid is on the mover given.
func gaugeTestSame(t *testing.T, part gaugeSolid, mover cluster.Mover) {
	t.Helper()
	_, joint := gaugeTestHinge(t, part)
	if !reflect.DeepEqual(joint, mover) {
		t.Errorf("%s is on %#v, want %#v", part.path, joint, mover)
	}
}

// gaugeTestBox is a box from two corners given in metres.
func gaugeTestBox(x0, y0, z0, x1, y1, z1 float64) maths.Box {
	return maths.NewBox(maths.V(x0, y0, z0), maths.V(x1, y1, z1))
}

// gaugeTestSameBox fails the test unless the box is the box wanted.
func gaugeTestSameBox(t *testing.T, what string, got, want maths.Box) {
	t.Helper()
	if !got.Min.Near(want.Min, gaugeTestTol) ||
		!got.Max.Near(want.Max, gaugeTestTol) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// gaugeTestHoles fails the test unless the solid's holes are the holes
// wanted, in the same order, each place and size within the tolerance.
func gaugeTestHoles(t *testing.T, part gaugeSolid, want []mechanismHole) {
	t.Helper()
	got := part.solid.Holes
	if len(got) != len(want) {
		t.Fatalf("%s has %d holes, want %d", part.path, len(got), len(want))
	}
	for i := range want {
		what := part.path + " hole " + string(rune('0'+i))
		for axis := range want[i].At {
			gaugeTestNear(t, what+" at", got[i].At[axis], want[i].At[axis])
			gaugeTestNear(t, what+" size", got[i].Size[axis],
				want[i].Size[axis])
		}
		gaugeTestNear(t, what+" radius", got[i].Radius, want[i].Radius)
	}
}

// gaugeTestWell is the length of the "well" solid laid out, in metres, or
// a failed test. A ring's length is its depth.
func gaugeTestWell(t *testing.T, solids []gaugeSolid) float64 {
	t.Helper()
	return gaugeTestFind(t, solids, "well").solid.Length
}

// gaugeTestSteadily is the base roles' colour for a role, in linear
// light, worked by hand: face red, needle green, bezel blue.
var gaugeTestSteadily = map[string]maths.Light{
	"face": maths.RGB(1, 0, 0), "needle": maths.RGB(0, 1, 0),
	"bezel": maths.RGB(0, 0, 1), "ink": maths.RGB(1, 1, 1),
}

// TestARoundCaseAndItsFacePlateAreCylindersOfTheHandWorkedSizes
//
//	tests: gaugeLayout
//	behaviour: a round case is a cylinder behind z nought, and its face plate one plate thick in front
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_round_case_and_its_face_plate_are_cylinders_of_the_hand_worked_sizes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundCaseAndItsFacePlateAreCylindersOfTheHandWorkedSizes(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	// The case: radius 40 mm, depth 30 mm, front at z nought, so its
	// middle is 15 mm back: z = -0.015.
	box := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, box, "cylinder", 0.040, 0.030, [3]float64{})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(box), 0, 0, -0.015)
	if box.role != "bezel" || box.print != printNone {
		t.Errorf("case role %q print %d, want bezel and none",
			box.role, box.print)
	}
	// The face plate: radius 40 less the 3 mm bezel is 37 mm, one plate
	// (0.5 mm) thick with its back at z nought, so its middle is
	// 0.25 mm forward: z = 0.00025.
	face := gaugeTestFind(t, solids, "face")
	gaugeTestShape(t, face, "cylinder", 0.037, 0.0005, [3]float64{})
	gaugeTestAt(t, "face origin", gaugeTestOrigin(face), 0, 0, 0.00025)
	if face.role != "face" || face.print != printFlat || face.source != "" {
		t.Errorf("face role %q print %d source %q, want face, flat, none",
			face.role, face.print, face.source)
	}
	gaugeTestMillimetres(t, face, 0, 0)
}

// TestASquareCaseAndItsFacePlateAreBoxesNotCylinders
//
//	tests: gaugeLayout
//	behaviour: a square case and its face plate are boxes of the width and height less two bezels
//	anti-test of: TestARoundCaseAndItsFacePlateAreCylindersOfTheHandWorkedSizes
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_square_case_and_its_face_plate_are_boxes_not_cylinders
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareCaseAndItsFacePlateAreBoxesNotCylinders(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case = cluster.Case{Width: gaugeTestSquareWide,
			Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
			Bezel: gaugeTestBezel}
	})
	solids := gaugeTestLay(t, made)
	// The case: 80 by 60 by 30 mm, front at z nought: middle at -0.015.
	box := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, box, "box", 0, 0,
		[3]float64{0.080, 0.060, 0.030})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(box), 0, 0, -0.015)
	// The face: 80 less two 3 mm bezels is 74, and 60 less two is 54,
	// one plate thick, middle at 0.00025.
	face := gaugeTestFind(t, solids, "face")
	gaugeTestShape(t, face, "box", 0, 0,
		[3]float64{0.074, 0.054, 0.0005})
	gaugeTestAt(t, "face origin", gaugeTestOrigin(face), 0, 0, 0.00025)
	// The glass is a box the size of the face, 2 mm thick, its underside
	// 2 mm over the needle's top (2.8 mm), so its middle is at 5.8 mm.
	glass := gaugeTestFind(t, solids, "glass")
	gaugeTestShape(t, glass, "box", 0, 0, [3]float64{0.074, 0.054, 0.002})
	gaugeTestAt(t, "glass origin", gaugeTestOrigin(glass), 0, 0, 0.0058)
}

// TestACaseWearsTheBezelRoleWhenTheSchemeHasOne
//
//	tests: gaugeLayout
//	behaviour: the case is in the bezel role when the scheme gives one
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_case_wears_the_bezel_role_when_the_scheme_has_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseWearsTheBezelRoleWhenTheSchemeHasOne(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	if got := gaugeTestFind(t, solids, "case").role; got != "bezel" {
		t.Errorf("case role = %q, want bezel", got)
	}
}

// TestACaseFallsBackToTheFaceRoleWhenTheSchemeHasNoBezelRole
//
//	tests: gaugeLayout
//	behaviour: with no bezel role in the scheme the case is in the face role
//	anti-test of: TestACaseWearsTheBezelRoleWhenTheSchemeHasOne
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_case_falls_back_to_the_face_role_when_the_scheme_has_no_bezel_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseFallsBackToTheFaceRoleWhenTheSchemeHasNoBezelRole(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Bezel = 0
		made.Scheme = made.Scheme.With("plain", nil)
		delete(made.Scheme.Roles, "bezel")
	})
	solids := gaugeTestLay(t, made)
	if got := gaugeTestFind(t, solids, "case").role; got != "face" {
		t.Errorf("case role = %q, want face", got)
	}
}

// TestARoundBezelIsARingFromTheCaseEdgeInByTheBezelWidth
//
//	tests: gaugeLayout
//	behaviour: a round bezel is a ring from the case radius in by the bezel, in the bezel role
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_round_bezel_is_a_ring_from_the_case_edge_in_by_the_bezel_width
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundBezelIsARingFromTheCaseEdgeInByTheBezelWidth(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	ring := gaugeTestFind(t, solids, "bezel")
	// Outer radius 40 mm; inner radius 40 less the 3 mm bezel, 37 mm.
	if ring.solid.Kind != "ring" {
		t.Fatalf("bezel is a %q, want a ring", ring.solid.Kind)
	}
	gaugeTestNear(t, "bezel radius", ring.solid.Radius, 0.040)
	gaugeTestNear(t, "bezel bore", ring.solid.Bore, 0.037)
	if ring.role != "bezel" {
		t.Errorf("bezel role = %q, want bezel", ring.role)
	}
}

// TestACaseWithNoBezelHasNoBezelSolidAndAFaceAsWideAsTheCase
//
//	tests: gaugeLayout
//	behaviour: a case with no bezel has no bezel solid, and its face fills the case
//	anti-test of: TestARoundBezelIsARingFromTheCaseEdgeInByTheBezelWidth
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_case_with_no_bezel_has_no_bezel_solid_and_a_face_as_wide_as_the_case
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseWithNoBezelHasNoBezelSolidAndAFaceAsWideAsTheCase(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Bezel = 0
	})
	solids := gaugeTestLay(t, made)
	if gaugeTestHas(solids, "bezel") {
		t.Errorf("a case with no bezel has a bezel among %v",
			gaugeTestPaths(solids))
	}
	gaugeTestNear(t, "face radius",
		gaugeTestFind(t, solids, "face").solid.Radius, 0.040)
}

// TestASquareBezelIsFourBoxesWithTheTopAndBottomAsWideAsTheCase
//
//	tests: gaugeLayout
//	behaviour: a square bezel is four boxes, the top and bottom as wide as the case
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_square_bezel_is_four_boxes_with_the_top_and_bottom_as_wide_as_the_case
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareBezelIsFourBoxesWithTheTopAndBottomAsWideAsTheCase(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case = cluster.Case{Width: gaugeTestSquareWide,
			Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
			Bezel: gaugeTestBezel}
	})
	solids := gaugeTestLay(t, made)
	// The needle's top is 2.8 mm up, so the glass top and the bezel top
	// are 2.8 + 2 + 2 = 6.8 mm: the boxes are 0.0068 deep, middle 0.0034.
	// Top and bottom: 80 mm wide, 3 mm tall, 28.5 mm (30 less half the
	// bezel) up and down. Left and right: 3 mm wide and 54 mm tall,
	// 38.5 mm (40 less half the bezel) left and right.
	const deep = 0.0068
	for _, want := range []struct {
		path string
		size [3]float64
		x, y float64
	}{
		{"bezel/top", [3]float64{0.080, 0.003, deep}, 0, 0.0285},
		{"bezel/bottom", [3]float64{0.080, 0.003, deep}, 0, -0.0285},
		{"bezel/left", [3]float64{0.003, 0.054, deep}, -0.0385, 0},
		{"bezel/right", [3]float64{0.003, 0.054, deep}, 0.0385, 0},
	} {
		part := gaugeTestFind(t, solids, want.path)
		gaugeTestShape(t, part, "box", 0, 0, want.size)
		gaugeTestAt(t, want.path, gaugeTestOrigin(part), want.x, want.y,
			0.0034)
		if part.role != "bezel" {
			t.Errorf("%s role = %q, want bezel", want.path, part.role)
		}
	}
	if gaugeTestHas(solids, "bezel") {
		t.Errorf("a square case has a whole bezel among %v",
			gaugeTestPaths(solids))
	}
}

// TestASquareCaseWithNoBezelHasNoBezelBoxes
//
//	tests: gaugeLayout
//	behaviour: a square case with no bezel has none of the four bezel boxes
//	anti-test of: TestASquareBezelIsFourBoxesWithTheTopAndBottomAsWideAsTheCase
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_square_case_with_no_bezel_has_no_bezel_boxes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareCaseWithNoBezelHasNoBezelBoxes(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case = cluster.Case{Width: gaugeTestSquareWide,
			Height: gaugeTestSquareTall, Depth: gaugeTestDepth}
	})
	solids := gaugeTestLay(t, made)
	for _, path := range gaugeTestPaths(solids) {
		if strings.HasPrefix(path, "bezel") {
			t.Errorf("a case with no bezel has %q", path)
		}
	}
	// With no bezel the face is the case's whole width and height.
	gaugeTestShape(t, gaugeTestFind(t, solids, "face"), "box", 0, 0,
		[3]float64{0.080, 0.060, 0.0005})
}

// TestTheBezelRunsToTheTopOfTheGlassAboveTheHighestSolid
//
//	tests: gaugeLayout
//	behaviour: the bezel runs from z nought to the highest solid plus clearance plus glass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_bezel_runs_to_the_top_of_the_glass_above_the_highest_solid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheBezelRunsToTheTopOfTheGlassAboveTheHighestSolid(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	// One needle: underside 2.0 mm, 0.8 mm thick, top at 2.8 mm. Add the
	// 2.0 mm clearance and the 2.0 mm glass: 6.8 mm. The ring runs from
	// z nought to 0.0068, so is 0.0068 long and its middle is 0.0034.
	ring := gaugeTestFind(t, solids, "bezel")
	gaugeTestNear(t, "bezel length", ring.solid.Length, 0.0068)
	gaugeTestAt(t, "bezel origin", gaugeTestOrigin(ring), 0, 0, 0.0034)
}

// TestASecondNeedleRaisesTheBezelByOneStep
//
//	tests: gaugeLayout
//	behaviour: a second needle one step higher makes the bezel one step longer than one needle's
//	anti-test of: TestTheBezelRunsToTheTopOfTheGlassAboveTheHighestSolid
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_second_needle_raises_the_bezel_by_one_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASecondNeedleRaisesTheBezelByOneStep(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles = append(made.Needles, gaugeTestNeedle("second"))
	})
	solids := gaugeTestLay(t, made)
	// The second needle's underside is 2.0 + 1.3 = 3.3 mm, its top 4.1,
	// and 4.1 + 2.0 + 2.0 = 8.1 mm: length 0.0081, middle 0.00405. The
	// bezel is 1.3 mm longer than the single needle's 6.8 mm.
	ring := gaugeTestFind(t, solids, "bezel")
	gaugeTestNear(t, "bezel length", ring.solid.Length, 0.0081)
	gaugeTestAt(t, "bezel origin", gaugeTestOrigin(ring), 0, 0, 0.00405)
}

// TestTheGlassIsAPaneOneThickTheClearanceAboveTheHighestSolid
//
//	tests: gaugeLayout
//	behaviour: the glass is a cylinder of the face's size, one glass thick, printed as glass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_glass_is_a_pane_one_thick_the_clearance_above_the_highest_solid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGlassIsAPaneOneThickTheClearanceAboveTheHighestSolid(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	// Top of the needle 2.8 mm; underside of the glass 4.8 mm; 2.0 mm
	// thick, so its middle is at 5.8 mm. Radius as the face's: 37 mm.
	glass := gaugeTestFind(t, solids, "glass")
	gaugeTestShape(t, glass, "cylinder", 0.037, 0.002, [3]float64{})
	gaugeTestAt(t, "glass origin", gaugeTestOrigin(glass), 0, 0, 0.0058)
	if glass.print != printGlass {
		t.Errorf("glass print = %d, want printGlass", glass.print)
	}
}

// TestAnInstrumentWithoutGlassHasNoGlassSolid
//
//	tests: gaugeLayout
//	behaviour: an instrument with no glass has no glass solid
//	anti-test of: TestTheGlassIsAPaneOneThickTheClearanceAboveTheHighestSolid
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_instrument_without_glass_has_no_glass_solid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithoutGlassHasNoGlassSolid(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Glass = false
	})
	if solids := gaugeTestLay(t, made); gaugeTestHas(solids, "glass") {
		t.Errorf("an instrument with no glass has one among %v",
			gaugeTestPaths(solids))
	}
}

// TestAReadoutIsABoxOnePlateThickAtItsPlacePrintedAsAPanel
//
//	tests: gaugeLayout
//	behaviour: a panel readout is a box of its size, a plate thick, its front one seat behind z nought
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_readout_is_a_box_one_plate_thick_at_its_place_printed_as_a_panel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutIsABoxOnePlateThickAtItsPlacePrintedAsAPanel(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFull())
	// 10 by 6 mm, 0.5 mm thick, at (22, 15) mm. Its front is one seat
	// (0.2 mm) behind z nought, at -0.2 mm, so its back is at -0.7 mm and
	// its middle is half a plate back from the front: -0.2 - 0.25 =
	// -0.45 mm.
	part := gaugeTestFind(t, solids, "readout")
	gaugeTestShape(t, part, "box", 0, 0, [3]float64{0.010, 0.006, 0.0005})
	gaugeTestAt(t, "readout origin", gaugeTestOrigin(part), 0.022, 0.015,
		-(gaugeSeat+gaugePlate*gaugeHalf)*gaugeMetre)
	gaugeTestMillimetres(t, part, 22, 15)
	if part.print != printPanel || part.role != "face" ||
		part.source != "readout" {
		t.Errorf("readout print %d role %q source %q, want panel, face, readout",
			part.print, part.role, part.source)
	}
	if len(gaugeTestJoints(part)) != 0 {
		t.Errorf("a readout does not move, but has joints in %v",
			gaugeTestJoints(part))
	}
}

// TestAReadoutWithATubeIsPrintedAsATubeAndNotAPanel
//
//	tests: gaugeLayout
//	behaviour: a tube readout is printed as a tube and not as a panel
//	anti-test of: TestAReadoutIsABoxOnePlateThickAtItsPlacePrintedAsAPanel
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_readout_with_a_tube_is_printed_as_a_tube_and_not_a_panel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutWithATubeIsPrintedAsATubeAndNotAPanel(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "readout",
			At: artwork.Point{X: 22, Y: 15}, Wide: 10, Tall: 6,
			Tube: gaugeTestTube()}}
	})
	part := gaugeTestFind(t, gaugeTestLay(t, made), "readout")
	if part.print != printTube {
		t.Errorf("tube readout print = %d, want printTube %d",
			part.print, printTube)
	}
}

// TestACardIsAPlateThickDiscOnItsTurn
//
//	tests: gaugeLayout
//	behaviour: a card is a one-plate cylinder of its radius at its place on its own joint
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_card_is_a_plate_thick_disc_on_its_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACardIsAPlateThickDiscOnItsTurn(t *testing.T) {
	made := gaugeTestFull()
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	// Radius 10 mm, 0.5 mm thick, back at 0.5 mm so middle 0.75 mm, at
	// (-20, 10) mm.
	part := gaugeTestFind(t, solids, "card")
	gaugeTestShape(t, part, "cylinder", 0.010, 0.0005, [3]float64{})
	gaugeTestAt(t, "card origin", gaugeTestOrigin(part), -0.020, 0.010,
		0.00075)
	gaugeTestMillimetres(t, part, -20, 10)
	if part.print != printFlat || part.role != "face" ||
		part.source != "card" {
		t.Errorf("card print %d role %q source %q, want flat, face, card",
			part.print, part.role, part.source)
	}
	gaugeTestSame(t, part, movers["card"])
	if hinge, _ := gaugeTestHinge(t, part); !hinge.Near(
		maths.V(-0.020, 0.010, 0.00075), gaugeTestTol) {
		t.Errorf("card turns about %v, want its middle", hinge)
	}
}

// TestTheFixedFaceAndTheCaseCarryNoJoint
//
//	tests: gaugeLayout
//	behaviour: the case, the face plate, the bezel and the glass stand still on no joint
//	anti-test of: TestACardIsAPlateThickDiscOnItsTurn
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_fixed_face_and_the_case_carry_no_joint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFixedFaceAndTheCaseCarryNoJoint(t *testing.T) {
	for _, path := range []string{"case", "face", "bezel", "glass"} {
		part := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBase()), path)
		if places := gaugeTestJoints(part); len(places) != 0 {
			t.Errorf("%s has joints in frames %v", path, places)
		}
	}
}

// TestAHorizonIsATurnedBallOfItsRadiusBehindThePlateOnItsBallJoint
//
//	tests: gaugeLayout
//	behaviour: a horizon is a turned ball of its radius at its place, its cap through the plate
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_horizon_is_a_turned_ball_of_its_radius_behind_the_plate_on_its_ball_joint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonIsATurnedBallOfItsRadiusBehindThePlateOnItsBallJoint(
	t *testing.T) {
	made := gaugeTestFull()
	solids := gaugeTestLay(t, made)
	part := gaugeTestFind(t, solids, "horizon")
	// Radius 6 mm at (0, 12) mm, with no Window, so its opening is 0.6 of
	// 6, 3.6 mm, and its cap stands 6 - sqrt(36 - 12.96) = 6 - 4.8 =
	// 1.2 mm proud. Its middle is one seat (0.2 mm) plus its radius (6
	// mm) behind z nought, less 1.2 mm, at -5.0 mm, so that its top is
	// at 1.0 mm, through the plate: (0, 0.012, -0.0050).
	// A turned solid's profile is radius and height: every point of a
	// ball of radius 0.006 is 0.006 from the middle, the widest is
	// 0.006 across and the heights run from -0.006 to 0.006.
	if part.solid.Kind != "turned" {
		t.Fatalf("horizon is a %q, want turned", part.solid.Kind)
	}
	widest, low, high := 0.0, math.Inf(1), math.Inf(-1)
	for _, point := range part.solid.Profile {
		gaugeTestNear(t, "profile point's distance from the middle",
			math.Hypot(point[0], point[1]), 0.006)
		widest = max(widest, point[0])
		low, high = min(low, point[1]), max(high, point[1])
	}
	gaugeTestNear(t, "ball's widest", widest, 0.006)
	gaugeTestNear(t, "ball's lowest", low, -0.006)
	gaugeTestNear(t, "ball's highest", high, 0.006)
	gaugeTestAt(t, "horizon origin", gaugeTestOrigin(part), 0, 0.012,
		(-(gaugeSeat+6)+gaugeTestProudSix)*gaugeMetre)
	gaugeTestMillimetres(t, part, 0, 12)
	if part.print != printBall || part.source != "horizon" {
		t.Errorf("horizon print %d source %q, want ball, horizon",
			part.print, part.source)
	}
	shaped := part.solid
	shaped.Finish = "paint"
	if err := shaped.validate(); err != nil {
		t.Errorf("the horizon's ball does not validate: %v", err)
	}
}

// TestAHorizonIsOnTheBallJointOfItsNameAndNotATurn
//
//	tests: gaugeLayout
//	behaviour: a horizon carries the ball joint of its name, about its middle
//	anti-test of: TestAHorizonIsATurnedBallOfItsRadiusBehindThePlateOnItsBallJoint
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_horizon_is_on_the_ball_joint_of_its_name_and_not_a_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonIsOnTheBallJointOfItsNameAndNotATurn(t *testing.T) {
	made := gaugeTestFull()
	movers := gaugeTestMovers(t, made)
	part := gaugeTestFind(t, gaugeTestLay(t, made), "horizon")
	gaugeTestSame(t, part, movers["horizon"])
	_, joint := gaugeTestHinge(t, part)
	if _, ball := joint.(valued.Ball); !ball {
		t.Errorf("horizon joint is a %T, want a valued.Ball", joint)
	}
	hinge, _ := gaugeTestHinge(t, part)
	// The ball turns about its middle, 6.2 - 1.2 = 5.0 mm behind z nought.
	gaugeTestAt(t, "horizon turns about", hinge, 0, 0.012,
		(-(gaugeSeat+6)+gaugeTestProudSix)*gaugeMetre)
}

// TestEachDrumIsACylinderBehindThePlateByASeatAndItsRadius
//
//	tests: gaugeLayout
//	behaviour: a drum's radius is faces times height over two pi and its axis is a seat and a radius back
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.each_drum_is_a_cylinder_behind_the_plate_by_a_seat_and_its_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachDrumIsACylinderBehindThePlateByASeatAndItsRadius(
	t *testing.T) {
	made := gaugeTestWithDrums(3, 10)
	solids := gaugeTestLay(t, made)
	// Ten faces of a window 10 mm tall: radius 10 x 10 / (2 pi) =
	// 15.9154943 mm. Its length along the axis is the window's width,
	// 6 mm. The axis is one seat (0.2 mm) plus the radius behind z
	// nought, so that the top of the drum is 0.2 mm behind it: the axis
	// is at z = -(0.2 + 15.9154943) = -16.1154943 mm.
	for _, path := range []string{"odo/0", "odo/1", "odo/2"} {
		drum := gaugeTestFind(t, solids, path)
		gaugeTestShape(t, drum, "cylinder", 0.0159154943, 0.006,
			[3]float64{})
		gaugeTestAt(t, path+" z", maths.V(0, 0, gaugeTestOrigin(drum).Z),
			0, 0, -(gaugeSeat+100/(2*math.Pi))*gaugeMetre)
		shaped := drum.solid
		shaped.Finish = "paint"
		if err := shaped.validate(); err != nil {
			t.Errorf("%s does not validate: %v", path, err)
		}
	}
}

// TestADrumOfThreeFacesIsRefused
//
//	tests: gaugeLayout
//	behaviour: a counter whose drums have three faces cannot be laid out
//	anti-test of: TestEachDrumIsACylinderBehindThePlateByASeatAndItsRadius
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_drum_of_three_faces_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumOfThreeFacesIsRefused(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Counters = []cluster.Counter{gaugeTestCounter(3, 3)}
	})
	// Three faces of a 10 mm window make a drum of radius 30 / (2 pi) =
	// 4.77 mm, too small to be as tall as the window across a chord.
	// Four faces, 6.37 mm, can.
	_, err := gaugeLayout(made, gaugeTestMovers(t, made), 0)
	if err == nil {
		t.Error("a drum of three faces was laid out")
	}
	four := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Counters = []cluster.Counter{gaugeTestCounter(3, 4)}
	})
	if _, err := gaugeLayout(four, gaugeTestMovers(t, four), 0); err != nil {
		t.Errorf("a drum of four faces was refused: %v", err)
	}
}

// TestDrumsStandInARowWithTheLowestAtTheRight
//
//	tests: gaugeLayout
//	behaviour: drum p of n stands n less one over two less p windows right of the counter's place
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.drums_stand_in_a_row_with_the_lowest_at_the_right
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDrumsStandInARowWithTheLowestAtTheRight(t *testing.T) {
	made := gaugeTestWithDrums(3, 10)
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	// Three drums: (3 - 1) / 2 - p = 1, 0, -1 windows of 6 mm to the
	// right of (0, -10) mm: x = +6, 0, -6 mm.
	for place, x := range []float64{0.006, 0, -0.006} {
		path := []string{"odo/0", "odo/1", "odo/2"}[place]
		drum := gaugeTestFind(t, solids, path)
		got := gaugeTestOrigin(drum)
		gaugeTestAt(t, path, maths.V(got.X, got.Y, 0), x, -0.010, 0)
		gaugeTestMillimetres(t, drum, x*1000, -10)
		if drum.print != printDrum || drum.source != gaugeTestDrums ||
			drum.place != place {
			t.Errorf("%s print %d source %q place %d, want drum, odo, %d",
				path, drum.print, drum.source, drum.place, place)
		}
		gaugeTestSame(t, drum, movers[path])
	}
}

// TestTwoDrumsStandHalfAWindowEitherSideOfTheCountersPlace
//
//	tests: gaugeLayout
//	behaviour: two drums stand half a window either side of the counter's place
//	anti-test of: TestDrumsStandInARowWithTheLowestAtTheRight
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.two_drums_stand_half_a_window_either_side_of_the_counters_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoDrumsStandHalfAWindowEitherSideOfTheCountersPlace(
	t *testing.T) {
	made := gaugeTestWithDrums(2, 10)
	solids := gaugeTestLay(t, made)
	// (2 - 1) / 2 - p = 0.5, -0.5 windows of 6 mm: +3 mm and -3 mm.
	gaugeTestNear(t, "drum 0 x",
		gaugeTestOrigin(gaugeTestFind(t, solids, "odo/0")).X, 0.003)
	gaugeTestNear(t, "drum 1 x",
		gaugeTestOrigin(gaugeTestFind(t, solids, "odo/1")).X, -0.003)
	if gaugeTestHas(solids, "odo/2") {
		t.Errorf("two drums made %v", gaugeTestPaths(solids))
	}
}

// TestADrumsInnerFrameTurnsItsAxisOntoX
//
//	tests: gaugeLayout
//	behaviour: a drum's inner frame is a right-handed quarter turn about y sending z to x
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_drums_inner_frame_turns_its_axis_onto_x
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumsInnerFrameTurnsItsAxisOntoX(t *testing.T) {
	made := gaugeTestWithDrums(1, 10)
	drum := gaugeTestFind(t, gaugeTestLay(t, made), "odo/0")
	if len(drum.frames) != 2 {
		t.Fatalf("a drum has %d frames, want 2", len(drum.frames))
	}
	// A quarter turn about y by the right-hand rule carries z onto x
	// and y stays where it is.
	inner := drum.frames[1]
	if inner.joint != nil {
		t.Errorf("the inner frame carries a joint: %#v", inner.joint)
	}
	turn := inner.trans.Orientation
	gaugeTestAt(t, "inner frame's z", turn.Out(maths.ZAxis), 1, 0, 0)
	gaugeTestAt(t, "inner frame's y", turn.Out(maths.YAxis), 0, 1, 0)
	if drum.frames[0].joint == nil {
		t.Error("the outer frame carries no roll")
	}
}

// TestADrumsInnerFrameSendsXToMinusZAndNotPlusZ
//
//	tests: gaugeLayout
//	behaviour: a drum's inner frame sends x to minus z, as a right-handed turn does, not plus z
//	anti-test of: TestADrumsInnerFrameTurnsItsAxisOntoX
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_drums_inner_frame_sends_x_to_minus_z_and_not_plus_z
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumsInnerFrameSendsXToMinusZAndNotPlusZ(t *testing.T) {
	made := gaugeTestWithDrums(1, 10)
	drum := gaugeTestFind(t, gaugeTestLay(t, made), "odo/0")
	// A left-handed quarter turn would send z to -x and x to +z. The
	// right-handed one sends x to -z.
	turn := drum.frames[len(drum.frames)-1].trans.Orientation
	gaugeTestAt(t, "inner frame's x", turn.Out(maths.XAxis), 0, 0, -1)
	if turn.Out(maths.ZAxis).Near(maths.V(-1, 0, 0), gaugeTestTol) {
		t.Error("the inner frame is a left-handed turn")
	}
}

// TestACounterWhoseFacesAreNoughtHasTenFacedDrums
//
//	tests: gaugeLayout
//	behaviour: a counter with Faces nought has drums of ten faces
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_counter_whose_faces_are_nought_has_ten_faced_drums
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterWhoseFacesAreNoughtHasTenFacedDrums(t *testing.T) {
	made := gaugeTestWithDrums(1, 0)
	drum := gaugeTestFind(t, gaugeTestLay(t, made), "odo/0")
	// Ten faces of 10 mm: 100 / (2 pi) = 15.9154943 mm.
	gaugeTestNear(t, "drum radius", drum.solid.Radius, 0.0159154943)
}

// TestACounterOfFiveFacesHasHalfTheRadius
//
//	tests: gaugeLayout
//	behaviour: a counter of five faces has drums of half the radius of ten faces
//	anti-test of: TestACounterWhoseFacesAreNoughtHasTenFacedDrums
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_counter_of_five_faces_has_half_the_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterOfFiveFacesHasHalfTheRadius(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Counters = []cluster.Counter{gaugeTestCounter(1, 5)}
	})
	drum := gaugeTestFind(t, gaugeTestLay(t, made), "odo/0")
	// Five faces of 10 mm: 50 / (2 pi) = 7.9577472 mm.
	gaugeTestNear(t, "drum radius", drum.solid.Radius, 0.0079577472)
}

// TestDrumsAreInTheCountersGroundRole
//
//	tests: gaugeLayout
//	behaviour: a drum is in the counter's ground role
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.drums_are_in_the_counters_ground_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDrumsAreInTheCountersGroundRole(t *testing.T) {
	made := gaugeTestWithDrums(2, 10)
	// The counter's ground is "caution".
	for _, path := range []string{"odo/0", "odo/1"} {
		if got := gaugeTestFind(t, gaugeTestLay(t, made), path).role; got != "caution" {
			t.Errorf("%s role = %q, want caution", path, got)
		}
	}
}

// TestDrumsOfACounterWithNoGroundAreInTheFaceRole
//
//	tests: gaugeLayout
//	behaviour: a drum of a counter with no ground role is in the face role
//	anti-test of: TestDrumsAreInTheCountersGroundRole
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.drums_of_a_counter_with_no_ground_are_in_the_face_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestDrumsOfACounterWithNoGroundAreInTheFaceRole(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Depth = gaugeTestDeep
		counter := gaugeTestCounter(1, 10)
		counter.Ground = ""
		made.Counters = []cluster.Counter{counter}
	})
	if got := gaugeTestFind(t, gaugeTestLay(t, made), "odo/0").role; got != "face" {
		t.Errorf("drum role = %q, want face", got)
	}
}

// TestACellOfABoardIsUpperLowerAndLeafBoxes
//
//	tests: gaugeLayout
//	behaviour: a cell is an upper and a lower half a plate thick and a leaf hinged at the middle
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_cell_of_a_board_is_upper_lower_and_leaf_boxes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACellOfABoardIsUpperLowerAndLeafBoxes(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Boards = []cluster.Board{gaugeTestFlaps(2)}
	})
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	// Cell 1 of 3 is in the middle, x = 0, with its middle at (0, 25) mm.
	// Each half is 8 mm wide and 6 mm tall, 0.5 mm thick with its back
	// at 0.5 mm, so z = 0.75 mm; the upper's middle is 3 mm above the
	// cell's middle (y = 28 mm), the lower's 3 mm below (22 mm). The
	// leaf is 8 by 6 by 0.2 mm, its back 1.0 mm forward, so its middle
	// is at 1.1 mm; it stands up from the hinge at y = 25 mm, so its
	// middle is at 28 mm.
	upper := gaugeTestFind(t, solids, "board/1/upper")
	gaugeTestShape(t, upper, "box", 0, 0, [3]float64{0.008, 0.006, 0.0005})
	gaugeTestAt(t, "upper", gaugeTestOrigin(upper), 0, 0.028, 0.00075)
	lower := gaugeTestFind(t, solids, "board/1/lower")
	gaugeTestShape(t, lower, "box", 0, 0, [3]float64{0.008, 0.006, 0.0005})
	gaugeTestAt(t, "lower", gaugeTestOrigin(lower), 0, 0.022, 0.00075)
	leaf := gaugeTestFind(t, solids, "board/1/leaf")
	gaugeTestShape(t, leaf, "box", 0, 0, [3]float64{0.008, 0.006, 0.0002})
	gaugeTestAt(t, "leaf", gaugeTestOrigin(leaf), 0, 0.028, 0.0011)
	hinge, _ := gaugeTestHinge(t, leaf)
	gaugeTestAt(t, "leaf hinge", hinge, 0, 0.025, 0.0011)
	gaugeTestSame(t, leaf, movers["board/1"])
	for _, want := range []struct {
		part  gaugeSolid
		print int
	}{{upper, printUpper}, {lower, printLower}, {leaf, printLeaf}} {
		if want.part.print != want.print || want.part.role != "face" ||
			want.part.source != gaugeTestBoard || want.part.place != 1 {
			t.Errorf("%s print %d role %q source %q place %d, want %d, face, board, 1",
				want.part.path, want.part.print, want.part.role,
				want.part.source, want.part.place, want.print)
		}
	}
	if !slices.Equal(gaugeTestPaths(solids)[2:5],
		[]string{"board/0/upper", "board/0/lower", "board/0/leaf"}) {
		t.Errorf("a cell's solids are in order %v", gaugeTestPaths(solids))
	}
}

// TestOnlyTheLeafOfACellIsOnAJoint
//
//	tests: gaugeLayout
//	behaviour: the upper and lower of a cell carry no joint and its leaf carries one
//	anti-test of: TestACellOfABoardIsUpperLowerAndLeafBoxes
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.only_the_leaf_of_a_cell_is_on_a_joint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestOnlyTheLeafOfACellIsOnAJoint(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Boards = []cluster.Board{gaugeTestFlaps(2)}
	})
	solids := gaugeTestLay(t, made)
	for _, half := range []string{"board/0/upper", "board/0/lower"} {
		if places := gaugeTestJoints(gaugeTestFind(t, solids, half)); len(places) != 0 {
			t.Errorf("%s has joints in frames %v", half, places)
		}
	}
	if places := gaugeTestJoints(gaugeTestFind(t, solids, "board/0/leaf")); len(places) != 1 {
		t.Errorf("the leaf has joints in frames %v, want one", places)
	}
}

// TestCellsStandAPlaceAndAGapApartAboutTheBoardsPlace
//
//	tests: gaugeLayout
//	behaviour: cell c of n stands c less n less one over two, cells and gaps right of the place
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.cells_stand_a_place_and_a_gap_apart_about_the_boards_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestCellsStandAPlaceAndAGapApartAboutTheBoardsPlace(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Boards = []cluster.Board{gaugeTestFlaps(2)}
	})
	solids := gaugeTestLay(t, made)
	// A cell is 8 mm and a gap 2 mm: 10 mm a cell. Of three cells,
	// c - (3 - 1) / 2 = -1, 0, 1 cells: x = -10, 0, 10 mm.
	for cell, x := range []float64{-0.010, 0, 0.010} {
		path := []string{"board/0/upper", "board/1/upper",
			"board/2/upper"}[cell]
		gaugeTestNear(t, path+" x",
			gaugeTestOrigin(gaugeTestFind(t, solids, path)).X, x)
	}
}

// TestCellsWithNoGapStandOneCellApart
//
//	tests: gaugeLayout
//	behaviour: with no gap between cells they stand one cell's width apart
//	anti-test of: TestCellsStandAPlaceAndAGapApartAboutTheBoardsPlace
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.cells_with_no_gap_stand_one_cell_apart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestCellsWithNoGapStandOneCellApart(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Boards = []cluster.Board{gaugeTestFlaps(0)}
	})
	solids := gaugeTestLay(t, made)
	// 8 mm a cell and no gap: x = -8, 0, 8 mm.
	for cell, x := range []float64{-0.008, 0, 0.008} {
		path := []string{"board/0/upper", "board/1/upper",
			"board/2/upper"}[cell]
		gaugeTestNear(t, path+" x",
			gaugeTestOrigin(gaugeTestFind(t, solids, path)).X, x)
	}
}

// TestATapeIsABoxTwoPlatesForwardOnItsSlide
//
//	tests: gaugeLayout
//	behaviour: a tape is a one-plate box of its size with its back two plates forward on its slide
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_tape_is_a_box_two_plates_forward_on_its_slide
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeIsABoxTwoPlatesForwardOnItsSlide(t *testing.T) {
	made := gaugeTestFull()
	movers := gaugeTestMovers(t, made)
	part := gaugeTestFind(t, gaugeTestLay(t, made), "tape")
	// 3 by 10 mm, 0.5 mm thick, back at 1.0 mm so the middle is at
	// 1.25 mm, at (20, -5) mm, in the role it was given.
	gaugeTestShape(t, part, "box", 0, 0, [3]float64{0.003, 0.010, 0.0005})
	gaugeTestAt(t, "tape origin", gaugeTestOrigin(part), 0.020, -0.005,
		0.00125)
	gaugeTestMillimetres(t, part, 20, -5)
	gaugeTestSame(t, part, movers["tape"])
	if part.role != "caution" || part.print != printNone {
		t.Errorf("tape role %q print %d, want caution, none",
			part.role, part.print)
	}
}

// TestAReadoutStandsBehindThePlateWhereATapeStandsInFrontOfIt
//
//	tests: gaugeLayout
//	behaviour: a readout's middle is 0.45 mm behind z nought and a tape's 1.25 mm in front of it
//	anti-test of: TestATapeIsABoxTwoPlatesForwardOnItsSlide
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_readout_stands_behind_the_plate_where_a_tape_stands_in_front_of_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutStandsBehindThePlateWhereATapeStandsInFrontOfIt(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFull())
	readout := gaugeTestOrigin(gaugeTestFind(t, solids, "readout")).Z
	tape := gaugeTestOrigin(gaugeTestFind(t, solids, "tape")).Z
	// The readout's front is 0.2 mm behind z nought, so its middle, half
	// a 0.5 mm plate further back, is at -0.45 mm. The tape's back is 1.0
	// mm in front, so its middle is at 1.25 mm. They are 1.7 mm apart.
	want := -(gaugeSeat + gaugePlate*gaugeHalf) * gaugeMetre
	gaugeTestNear(t, "readout z", readout, want)
	gaugeTestNear(t, "tape z less readout z", tape-readout, 0.00125-want)
}

// TestANeedlesHandIsATaperedBladeAtTheHeightOfItsStep
//
//	tests: gaugeLayout
//	behaviour: the first needle's hand is a blade pointing along y with its underside 2 mm up
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needles_hand_is_a_tapered_blade_at_the_height_of_its_step
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesHandIsATaperedBladeAtTheHeightOfItsStep(t *testing.T) {
	made := gaugeTestBase()
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	// Width 2 mm, length 30 mm, 0.8 mm thick, tapering to a quarter of
	// its width. The underside of needle 0 is 2.0 mm forward, so the
	// hand's middle is 2.0 + 0.4 = 2.4 mm forward. The blade's own origin
	// is at the pivot, (0, 0), and the hand points along y.
	hand := gaugeTestFind(t, solids, "needle/hand")
	gaugeTestShape(t, hand, "blade", 0, 0, [3]float64{0.002, 0.030, 0.0008})
	gaugeTestNear(t, "hand taper", hand.solid.Taper, 0.25)
	gaugeTestAt(t, "hand origin", gaugeTestOrigin(hand), 0, 0, 0.0024)
	gaugeTestMillimetres(t, hand, 0, 0)
	gaugeTestSame(t, hand, movers["needle"])
	if hand.role != "needle" || hand.print != printNone {
		t.Errorf("hand role %q print %d, want needle, none",
			hand.role, hand.print)
	}
	shaped := hand.solid
	shaped.Finish = "paint"
	if err := shaped.validate(); err != nil {
		t.Errorf("the hand does not validate: %v", err)
	}
}

// TestTheSecondNeedlesHandIsOneStepHigherThanTheFirsts
//
//	tests: gaugeLayout
//	behaviour: the second needle's underside is 1.3 mm above the first's
//	anti-test of: TestANeedlesHandIsATaperedBladeAtTheHeightOfItsStep
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_second_needles_hand_is_one_step_higher_than_the_firsts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSecondNeedlesHandIsOneStepHigherThanTheFirsts(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles = append(made.Needles, gaugeTestNeedle("second"))
	})
	solids := gaugeTestLay(t, made)
	// Underside 2.0 + 1.3 = 3.3 mm, middle 3.3 + 0.4 = 3.7 mm; the first
	// needle stays at 2.4 mm.
	gaugeTestAt(t, "second hand",
		gaugeTestOrigin(gaugeTestFind(t, solids, "second/hand")), 0, 0,
		0.0037)
	gaugeTestAt(t, "second hub",
		gaugeTestOrigin(gaugeTestFind(t, solids, "second/hub")), 0, 0,
		0.0037)
	gaugeTestAt(t, "first hand",
		gaugeTestOrigin(gaugeTestFind(t, solids, "needle/hand")), 0, 0,
		0.0024)
}

// TestNeedlesAreStackedInTheOrderTheyAreDeclaredNotByName
//
//	tests: gaugeLayout
//	behaviour: needle i is the i-th declared, whatever its name, and its solids follow it
//	anti-test of: TestEveryKindOfPartIsLaidOutInTheOrderTheSpecificationGives
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.needles_are_stacked_in_the_order_they_are_declared_not_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedlesAreStackedInTheOrderTheyAreDeclaredNotByName(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles = []cluster.Needle{gaugeTestNeedle("b"),
			gaugeTestNeedle("a")}
	})
	solids := gaugeTestLay(t, made)
	want := []string{"case", "face", "b/hand", "b/tail", "b/hub",
		"a/hand", "a/tail", "a/hub", "bezel", "glass"}
	if got := gaugeTestPaths(solids); !slices.Equal(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
	gaugeTestNear(t, "b/hand z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "b/hand")).Z, 0.0024)
	gaugeTestNear(t, "a/hand z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "a/hand")).Z, 0.0037)
}

// TestANeedlesTailIsABoxRunningBackFromThePivot
//
//	tests: gaugeLayout
//	behaviour: a needle's tail is a box as long as the tail, 2 by 8 by 0.8 mm, on the needle's turn
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needles_tail_is_a_box_running_back_from_the_pivot
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesTailIsABoxRunningBackFromThePivot(t *testing.T) {
	made := gaugeTestBase()
	movers := gaugeTestMovers(t, made)
	tail := gaugeTestFind(t, gaugeTestLay(t, made), "needle/tail")
	// 2 by 8 by 0.8 mm, at the needle's height, 2.4 mm forward.
	gaugeTestShape(t, tail, "box", 0, 0, [3]float64{0.002, 0.008, 0.0008})
	gaugeTestNear(t, "tail z", gaugeTestOrigin(tail).Z, 0.0024)
	gaugeTestSame(t, tail, movers["needle"])
}

// TestANeedleWithNoTailHasNoTailSolid
//
//	tests: gaugeLayout
//	behaviour: a needle with no tail has a hand and a hub and no tail
//	anti-test of: TestANeedlesTailIsABoxRunningBackFromThePivot
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needle_with_no_tail_has_no_tail_solid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleWithNoTailHasNoTailSolid(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles[0].Tail = 0
	})
	solids := gaugeTestLay(t, made)
	if gaugeTestHas(solids, "needle/tail") {
		t.Errorf("a needle with no tail has one among %v",
			gaugeTestPaths(solids))
	}
	if !gaugeTestHas(solids, "needle/hand") ||
		!gaugeTestHas(solids, "needle/hub") {
		t.Errorf("hand or hub missing among %v", gaugeTestPaths(solids))
	}
}

// TestANeedlesHubIsACylinderOneAndAHalfWidthsInRadius
//
//	tests: gaugeLayout
//	behaviour: a hub is a cylinder of one and a half needle widths in radius, one hand thick
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needles_hub_is_a_cylinder_one_and_a_half_widths_in_radius
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesHubIsACylinderOneAndAHalfWidthsInRadius(t *testing.T) {
	hub := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBase()), "needle/hub")
	// 1.5 x the 2 mm width is 3 mm; 0.8 mm thick; middle at 2.4 mm.
	gaugeTestShape(t, hub, "cylinder", 0.003, 0.0008, [3]float64{})
	gaugeTestAt(t, "hub origin", gaugeTestOrigin(hub), 0, 0, 0.0024)
}

// TestAWiderNeedleHasAWiderHub
//
//	tests: gaugeLayout
//	behaviour: a needle 3 mm wide has a hub of 4.5 mm radius and a blade 3 mm wide
//	anti-test of: TestANeedlesHubIsACylinderOneAndAHalfWidthsInRadius
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_wider_needle_has_a_wider_hub
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWiderNeedleHasAWiderHub(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles[0].Width = 3
	})
	solids := gaugeTestLay(t, made)
	// 1.5 x 3 mm = 4.5 mm.
	gaugeTestNear(t, "hub radius",
		gaugeTestFind(t, solids, "needle/hub").solid.Radius, 0.0045)
	gaugeTestNear(t, "hand width",
		gaugeTestFind(t, solids, "needle/hand").solid.Size[0], 0.003)
}

// TestANeedleWithNoRoleIsInTheNeedleRole
//
//	tests: gaugeLayout
//	behaviour: a needle with no role is in the needle role in all three solids
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needle_with_no_role_is_in_the_needle_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleWithNoRoleIsInTheNeedleRole(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	for _, path := range []string{"needle/hand", "needle/tail", "needle/hub"} {
		if got := gaugeTestFind(t, solids, path).role; got != "needle" {
			t.Errorf("%s role = %q, want needle", path, got)
		}
	}
}

// TestANeedleWithARoleOfItsOwnIsInThatRole
//
//	tests: gaugeLayout
//	behaviour: a needle given the danger role is in that role and not the needle role
//	anti-test of: TestANeedleWithNoRoleIsInTheNeedleRole
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needle_with_a_role_of_its_own_is_in_that_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleWithARoleOfItsOwnIsInThatRole(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles[0].Role = "danger"
	})
	solids := gaugeTestLay(t, made)
	for _, path := range []string{"needle/hand", "needle/tail", "needle/hub"} {
		if got := gaugeTestFind(t, solids, path).role; got != "danger" {
			t.Errorf("%s role = %q, want danger", path, got)
		}
	}
}

// TestAllThreeSolidsOfANeedleTurnAboutThePivot
//
//	tests: gaugeLayout
//	behaviour: the hand, tail and hub carry the needle's turn at the pivot, at the needle's height
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.all_three_solids_of_a_needle_turn_about_the_pivot
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAllThreeSolidsOfANeedleTurnAboutThePivot(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles[0].Pivot = artwork.Point{X: 5, Y: -6}
	})
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	// The pivot is (5, -6) mm, the middle of the hand 2.4 mm forward.
	for _, path := range []string{"needle/hand", "needle/tail", "needle/hub"} {
		part := gaugeTestFind(t, solids, path)
		hinge, joint := gaugeTestHinge(t, part)
		gaugeTestAt(t, path+" hinge", hinge, 0.005, -0.006, 0.0024)
		if _, turn := joint.(valued.Turn); !turn {
			t.Errorf("%s joint is a %T, want a valued.Turn", path, joint)
		}
		gaugeTestSame(t, part, movers["needle"])
	}
	gaugeTestMillimetres(t, gaugeTestFind(t, solids, "needle/hand"), 5, -6)
	gaugeTestMillimetres(t, gaugeTestFind(t, solids, "needle/hub"), 5, -6)
}

// TestTheTailsMiddleIsBackFromThePivotByHalfItsLength
//
//	tests: gaugeLayout
//	behaviour: the tail turns about the pivot though its own middle stands half its length behind
//	anti-test of: TestAllThreeSolidsOfANeedleTurnAboutThePivot
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_tails_middle_is_back_from_the_pivot_by_half_its_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTailsMiddleIsBackFromThePivotByHalfItsLength(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles[0].Pivot = artwork.Point{X: 5, Y: -6}
	})
	tail := gaugeTestFind(t, gaugeTestLay(t, made), "needle/tail")
	// The pivot is (5, -6) mm and the tail is 8 mm long: its middle is
	// 4 mm back (down), at (5, -10) mm, while it turns about (5, -6).
	gaugeTestAt(t, "tail origin", gaugeTestOrigin(tail), 0.005, -0.010,
		0.0024)
	gaugeTestMillimetres(t, tail, 5, -10)
	hinge, _ := gaugeTestHinge(t, tail)
	gaugeTestAt(t, "tail hinge", hinge, 0.005, -0.006, 0.0024)
}

// TestAnInsetsSolidsAreUnderItsNameMovedToItsPlaceAndSunkLevelWithTheFace
//
//	tests: gaugeLayout
//	behaviour: an inset's solids are under its name, at its place, its highest level with the outer face
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_insets_solids_are_under_its_name_moved_to_its_place_and_sunk_level_with_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsSolidsAreUnderItsNameMovedToItsPlaceAndSunkLevelWithTheFace(
	t *testing.T) {
	made := gaugeTestFull()
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	// The inset is at (-22, -12) mm. Its highest solid at rest is its
	// needle's hand, whose underside is 2.0 mm and top 2.0 + 0.8 = 2.8 mm
	// in front of the inset's own z nought. It is moved to z = 0.5 - 2.8
	// = -2.3 mm, so that the top is at 0.5 mm, the front of the outer
	// face plate. Its face plate's middle, 0.25 mm in front of its own z
	// nought, is then at -2.05 mm; radius 10 mm (no bezel) and 0.5 mm
	// thick. Its hand's middle, 2.4 mm in front of its own z nought, is
	// at 0.1 mm. Its needle's size is its own: 1 mm wide and 9 mm long.
	face := gaugeTestFind(t, solids, "manifold/face")
	gaugeTestShape(t, face, "cylinder", 0.010, 0.0005, [3]float64{})
	gaugeTestAt(t, "inset face", gaugeTestOrigin(face), -0.022, -0.012,
		(gaugePlate-gaugeFirstHand-gaugeHand+gaugePlate*gaugeHalf)*gaugeMetre)
	gaugeTestMillimetres(t, face, -22, -12)
	hand := gaugeTestFind(t, solids, "manifold/mp/hand")
	gaugeTestShape(t, hand, "blade", 0, 0, [3]float64{0.001, 0.009, 0.0008})
	gaugeTestAt(t, "inset hand", gaugeTestOrigin(hand), -0.022, -0.012,
		(gaugePlate-gaugeHand*gaugeHalf)*gaugeMetre)
	gaugeTestSame(t, hand, movers["manifold/mp"])
}

// TestAnInsetDoesNotMoveTheSolidsOfTheInstrumentItIsSetInto
//
//	tests: gaugeLayout
//	behaviour: with an inset the outer face and needle stay where they stand without one
//	anti-test of: TestAnInsetsSolidsAreUnderItsNameMovedToItsPlaceAndSunkLevelWithTheFace
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_inset_does_not_move_the_solids_of_the_instrument_it_is_set_into
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetDoesNotMoveTheSolidsOfTheInstrumentItIsSetInto(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFull())
	gaugeTestAt(t, "outer face",
		gaugeTestOrigin(gaugeTestFind(t, solids, "face")), 0, 0, 0.00025)
	gaugeTestAt(t, "outer hand",
		gaugeTestOrigin(gaugeTestFind(t, solids, "needle/hand")), 0, 0,
		0.0024)
}

// TestAnInstrumentSetInSomethingHasNoCaseAndNoGlass
//
//	tests: gaugeLayout
//	behaviour: at level one there is no case and no glass, only the face and the parts
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_instrument_set_in_something_has_no_case_and_no_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentSetInSomethingHasNoCaseAndNoGlass(t *testing.T) {
	inner := gaugeTestBase()
	inner.Needles[0].Tail = 0
	solids, err := gaugeLayout(inner, gaugeTestMovers(t, inner), 1)
	if err != nil {
		t.Fatalf("gaugeLayout at level one: %v", err)
	}
	if gaugeTestHas(solids, "case") || gaugeTestHas(solids, "glass") {
		t.Errorf("an inset has a case or glass among %v",
			gaugeTestPaths(solids))
	}
	for _, path := range []string{"face", "needle/hand", "needle/hub"} {
		if !gaugeTestHas(solids, path) {
			t.Errorf("an inset lacks %q among %v", path,
				gaugeTestPaths(solids))
		}
	}
}

// TestAnInstrumentSetInNothingHasACaseAndGlass
//
//	tests: gaugeLayout
//	behaviour: at level nought the same instrument has a case and glass as well
//	anti-test of: TestAnInstrumentSetInSomethingHasNoCaseAndNoGlass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_instrument_set_in_nothing_has_a_case_and_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentSetInNothingHasACaseAndGlass(t *testing.T) {
	inner := gaugeTestBase()
	inner.Needles[0].Tail = 0
	solids := gaugeTestLay(t, inner)
	want := []string{"case", "face", "needle/hand", "needle/hub", "bezel",
		"glass"}
	if got := gaugeTestPaths(solids); !slices.Equal(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
}

// TestEveryKindOfPartIsLaidOutInTheOrderTheSpecificationGives
//
//	tests: gaugeLayout
//	behaviour: case, well, face, readouts, cards, horizons, drums, cells, tapes, needles, insets, bezel, glass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.every_kind_of_part_is_laid_out_in_the_order_the_specification_gives
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryKindOfPartIsLaidOutInTheOrderTheSpecificationGives(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFull())
	// The full fixture has parts behind z nought, so it has a well, which
	// comes straight after the case. Its case is round, so the well is the
	// one ring.
	want := []string{"case", "well", "face", "readout", "card", "horizon",
		"odo/0", "odo/1", "odo/2",
		"board/0/upper", "board/0/lower", "board/0/leaf",
		"board/1/upper", "board/1/lower", "board/1/leaf",
		"board/2/upper", "board/2/lower", "board/2/leaf",
		"tape", "needle/hand", "needle/tail", "needle/hub",
		"manifold/face", "manifold/mp/hand", "manifold/mp/hub",
		"bezel", "glass"}
	if got := gaugeTestPaths(solids); !slices.Equal(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
}

// TestAnInsetSunkLevelWithTheFaceDoesNotRaiseTheOuterBezelOrGlass
//
//	tests: gaugeLayout
//	behaviour: the outer bezel and glass clear the outer needle alone, for an inset is sunk level
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_inset_sunk_level_with_the_face_does_not_raise_the_outer_bezel_or_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetSunkLevelWithTheFaceDoesNotRaiseTheOuterBezelOrGlass(
	t *testing.T) {
	// The full fixture's horizon is a ball behind the plate, and its
	// inset is sunk so that its hand's top, 3.3 mm before it was sunk, is
	// level with the outer plate's front, 0.5 mm. Neither is the highest
	// solid: the outer needle's top, 2.0 + 0.8 = 2.8 mm, is. 2.8 + 2.0 +
	// 2.0 = 6.8 mm: the bezel is 0.0068 long and the glass's middle is
	// 2.8 + 2.0 + 1.0 = 5.8 mm. (An inset that was not sunk would have
	// made them 7.3 mm and 6.3 mm.)
	solids := gaugeTestLay(t, gaugeTestFull())
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0068)
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0058)
}

// TestAHigherOuterNeedleKeepsTheOuterBezelAboveAnInsetsSolids
//
//	tests: gaugeLayout
//	behaviour: when an outer needle stands above an inset's solids the bezel follows the needle
//	anti-test of: TestAnInsetSunkLevelWithTheFaceDoesNotRaiseTheOuterBezelOrGlass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_higher_outer_needle_keeps_the_outer_bezel_above_an_insets_solids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHigherOuterNeedleKeepsTheOuterBezelAboveAnInsetsSolids(
	t *testing.T) {
	made := gaugeTestFull()
	made.Needles = append(made.Needles, gaugeTestNeedle("second"))
	solids := gaugeTestLay(t, made)
	// The second outer needle's top is 2.0 + 1.3 + 0.8 = 4.1 mm, so it
	// stands above everything, the inset's top, level at 0.5 mm, too:
	// 4.1 + 2.0 + 2.0 = 8.1 mm.
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0081)
}

// The balls the tests ask about, by the cockpit work, 2026-12-15. Each is
// worked by hand for a ball with no Window, whose opening is then 0.6 of
// its radius, and whose cap stands proud by its radius less the root of
// its radius squared less its opening's radius squared.
const (
	// gaugeTestProudSix is how far a ball of 6 mm stands proud, in
	// millimetres. Worked by hand: the opening is 3.6, and 6 - sqrt(36 -
	// 12.96) = 6 - 4.8 = 1.2.
	gaugeTestProudSix = 1.2
	// gaugeTestWellSix is the well of a ball of 6 mm, in millimetres.
	// Worked by hand: 0.2 + 12 - 1.2 + 0.2 = 11.2.
	gaugeTestWellSix = 11.2
	// gaugeTestWellFour is the well of a ball of 4 mm. Worked by hand:
	// the opening is 2.4, 4 - sqrt(16 - 5.76) = 0.8 proud, and 0.2 + 8 -
	// 0.8 + 0.2 = 7.6.
	gaugeTestWellFour = 7.6
	// gaugeTestWellTwo is the well of a ball of 2 mm. Worked by hand: the
	// opening is 1.2, 2 - sqrt(4 - 1.44) = 0.4 proud, and 0.2 + 4 - 0.4 +
	// 0.2 = 4.0.
	gaugeTestWellTwo = 4.0
)

// gaugeTestWithBall is the base gauge with a horizon of the radius given,
// in millimetres, at (0, 12). Its cap stands through the face plate.
func gaugeTestWithBall(radius float64) cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Horizons = []cluster.Horizon{{ID: "horizon", Attitude: "att",
			At: artwork.Point{X: 0, Y: 12}, Radius: radius}}
	})
}

// gaugeTestReadout is a panel readout, 10 by 6 mm, at (22, 15).
func gaugeTestReadout() cluster.Readout {
	return cluster.Readout{ID: "readout", At: artwork.Point{X: 22, Y: 15},
		Wide: 10, Tall: 6, Panel: gaugeTestPanel(false, maths.RGB(.5, 0, 0))}
}

// gaugeTestWithReadout is the base gauge with a readout, which sits
// wholly behind the face plate.
func gaugeTestWithReadout() cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{gaugeTestReadout()}
	})
}

// gaugeTestSmallBezel is the width of the bezel the small gauge is given
// when a test wants one, in millimetres. Picked by the cockpit work,
// 2026-12-15: 2 mm, a whole number well inside the small gauge's 10 mm.
const gaugeTestSmallBezel = 2.0

// gaugeTestNeedleAndBezel edits a small gauge to have the one needle
// "mp" and a bezel of gaugeTestSmallBezel.
func gaugeTestNeedleAndBezel(inner *cluster.Instrument) {
	inner.Case.Bezel = gaugeTestSmallBezel
	inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp")}
}

// TestTheWellOfACounterIsAsDeepAsItsDeepestDrumPlusASeat
//
//	tests: gaugeLayout
//	behaviour: a counter's drums reach behind z nought, so the well is the drums' depth plus a seat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_counter_is_as_deep_as_its_deepest_drum_plus_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfACounterIsAsDeepAsItsDeepestDrumPlusASeat(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithDrums(3, 10))
	// A drum of ten faces of a 10 mm window has the radius 10 x 10 /
	// (2 pi) = 15.9154943 mm. Its axis is a seat (0.2 mm) and a radius
	// behind z nought, so its lowest place is a seat and two radii back:
	// 0.2 + 31.8309886 = 32.0309886 mm. The well is a seat deeper:
	// 32.2309886 mm. The case, 60 mm deep, is 27.7690114 mm of that, its
	// front at the well's floor, so its middle is at (32.2309886 + 60) /
	// 2 = 46.1154943 mm behind z nought.
	radius := 10 * 10 / (2 * math.Pi)
	well := gaugeSeat + 2*radius + gaugeSeat
	ring := gaugeTestFind(t, solids, "well")
	gaugeTestShape(t, ring, "ring", gaugeTestRadius*gaugeMetre,
		well*gaugeMetre, [3]float64{})
	gaugeTestAt(t, "well origin", gaugeTestOrigin(ring), 0, 0,
		-well*gaugeHalf*gaugeMetre)
	shell := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, shell, "cylinder", gaugeTestRadius*gaugeMetre,
		(gaugeTestDeep-well)*gaugeMetre, [3]float64{})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(shell), 0, 0,
		-(gaugeTestDeep+well)*gaugeHalf*gaugeMetre)
}

// TestTheWellOfACounterOfFiveFacesIsShallowerThanOneOfTen
//
//	tests: gaugeLayout
//	behaviour: a counter of five faces has half the drum and so a well of 16.32 mm, not 32.23 mm
//	anti-test of: TestTheWellOfACounterIsAsDeepAsItsDeepestDrumPlusASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_counter_of_five_faces_is_shallower_than_one_of_ten
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfACounterOfFiveFacesIsShallowerThanOneOfTen(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithDrums(3, 5))
	// Five faces of 10 mm: radius 50 / (2 pi) = 7.9577472 mm; the lowest
	// place is 0.2 + 15.9154943 = 16.1154943 mm back, and the well a seat
	// more: 16.3154943 mm.
	radius := 5 * 10 / (2 * math.Pi)
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		(gaugeSeat+2*radius+gaugeSeat)*gaugeMetre)
}

// TestTheWellOfAHorizonIsAsDeepAsItsBallPlusASeat
//
//	tests: gaugeLayout
//	behaviour: a ball's lowest place is a seat and two radii less its proud behind z nought, the well a seat more
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_horizon_is_as_deep_as_its_ball_plus_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfAHorizonIsAsDeepAsItsBallPlusASeat(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithBall(6))
	// A ball of 6 mm is 1.2 mm proud (see gaugeTestProudSix), so its
	// middle is 6.2 - 1.2 = 5.0 mm back, its lowest place 5.0 + 6 = 11.0
	// mm back, and the well 11.0 + 0.2 = 11.2 mm.
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		gaugeTestWellSix*gaugeMetre)
}

// TestTheWellOfASmallerHorizonIsShallower
//
//	tests: gaugeLayout
//	behaviour: a ball of 4 mm has a well of 7.6 mm and not the 11.2 mm of a ball of 6 mm
//	anti-test of: TestTheWellOfAHorizonIsAsDeepAsItsBallPlusASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_smaller_horizon_is_shallower
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfASmallerHorizonIsShallower(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithBall(4))
	// A ball of 4 mm: its window is 0.6 of 4, 2.4 mm, and it is 4 -
	// sqrt(16 - 5.76) = 4 - 3.2 = 0.8 mm proud, so its lowest place is
	// 0.2 + 8 - 0.8 = 7.4 mm back and the well 7.6 mm.
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		gaugeTestWellFour*gaugeMetre)
}

// TestTheWellOfAReadoutIsAsDeepAsItsBackPlusASeat
//
//	tests: gaugeLayout
//	behaviour: a readout's back is a seat and a plate behind z nought, and the well a seat more
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_readout_is_as_deep_as_its_back_plus_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfAReadoutIsAsDeepAsItsBackPlusASeat(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithReadout())
	// The readout's front is 0.2 mm back and it is 0.5 mm thick, so its
	// back is 0.7 mm back and the well is 0.9 mm deep. The case, 30 mm
	// deep, is 29.1 mm long, and its middle is (0.9 + 30) / 2 = 15.45 mm
	// behind z nought.
	well := gaugeSeat + gaugePlate + gaugeSeat
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		well*gaugeMetre)
	shell := gaugeTestFind(t, solids, "case")
	gaugeTestNear(t, "case length", shell.solid.Length,
		(gaugeTestDepth-well)*gaugeMetre)
	gaugeTestAt(t, "case origin", gaugeTestOrigin(shell), 0, 0,
		-(gaugeTestDepth+well)*gaugeHalf*gaugeMetre)
}

// TestTheWellOfAReadoutAndAHorizonIsTheDeeperAndNotTheSum
//
//	tests: gaugeLayout
//	behaviour: with a readout and a ball the well is the ball's 11.2 mm, not 0.9 mm and not the sum
//	anti-test of: TestTheWellOfAReadoutIsAsDeepAsItsBackPlusASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_readout_and_a_horizon_is_the_deeper_and_not_the_sum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfAReadoutAndAHorizonIsTheDeeperAndNotTheSum(
	t *testing.T) {
	made := gaugeTestWithBall(6)
	made.Readouts = []cluster.Readout{gaugeTestReadout()}
	solids := gaugeTestLay(t, made)
	// The ball's well is 11.2 mm and the readout's 0.9 mm: the deeper,
	// 11.2 mm, is the well; their sum would be 12.1 mm.
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		gaugeTestWellSix*gaugeMetre)
}

// TestTheWellOfAnInsetWithANeedleIsAsDeepAsItIsSunkPlusASeat
//
//	tests: gaugeLayout
//	behaviour: an inset with a needle is sunk 2.3 mm, so the outer well is 2.5 mm
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_an_inset_with_a_needle_is_as_deep_as_it_is_sunk_plus_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfAnInsetWithANeedleIsAsDeepAsItIsSunkPlusASeat(
	t *testing.T) {
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp")}
	})
	solids := gaugeTestLay(t, made)
	// The needle's top is 2.0 + 0.8 = 2.8 mm in front of the inset's own
	// z nought, so the inset is moved to 0.5 - 2.8 = -2.3 mm. Nothing of
	// the inset is further back than its own z nought (its face's back),
	// so the deepest place is 2.3 mm and the well 2.3 + 0.2 = 2.5 mm.
	sunk := gaugeFirstHand + gaugeHand - gaugePlate
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		(sunk+gaugeSeat)*gaugeMetre)
}

// TestTheWellOfAnInsetWithTwoNeedlesIsDeeper
//
//	tests: gaugeLayout
//	behaviour: an inset with a second needle is sunk 3.6 mm, so the outer well is 3.8 mm and not 2.5 mm
//	anti-test of: TestTheWellOfAnInsetWithANeedleIsAsDeepAsItIsSunkPlusASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_an_inset_with_two_needles_is_deeper
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfAnInsetWithTwoNeedlesIsDeeper(t *testing.T) {
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp"),
			gaugeTestSmallNeedle("mq")}
	})
	solids := gaugeTestLay(t, made)
	// The second needle's underside is 2.0 + 1.3 = 3.3 mm and its top
	// 4.1 mm, so the inset is moved to 0.5 - 4.1 = -3.6 mm and the well
	// is 3.6 + 0.2 = 3.8 mm.
	sunk := gaugeFirstHand + gaugeStep + gaugeHand - gaugePlate
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		(sunk+gaugeSeat)*gaugeMetre)
}

// TestAnInstrumentWithNothingSunkHasNoWellAndItsCaseAsItWas
//
//	tests: gaugeLayout
//	behaviour: with only a card, a tape and a board there is no well, and the case is whole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_instrument_with_nothing_sunk_has_no_well_and_its_case_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithNothingSunkHasNoWellAndItsCaseAsItWas(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFront())
	for _, path := range gaugeTestPaths(solids) {
		if strings.HasPrefix(path, "well") {
			t.Errorf("nothing is sunk, but there is %q", path)
		}
	}
	// The case is as it always was: 30 mm deep with its front at z
	// nought, so its middle is 15 mm back.
	shell := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, shell, "cylinder", 0.040, 0.030, [3]float64{})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(shell), 0, 0, -0.015)
	if got := gaugeTestPaths(solids)[:2]; !slices.Equal(got,
		[]string{"case", "face"}) {
		t.Errorf("the first solids are %v, want case and face", got)
	}
}

// TestAnInstrumentWithAReadoutHasAWellAfterTheCaseAndAShorterCase
//
//	tests: gaugeLayout
//	behaviour: a readout sinks 0.9 mm, so there is a well after the case and the case is 29.1 mm
//	anti-test of: TestAnInstrumentWithNothingSunkHasNoWellAndItsCaseAsItWas
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_instrument_with_a_readout_has_a_well_after_the_case_and_a_shorter_case
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithAReadoutHasAWellAfterTheCaseAndAShorterCase(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithReadout())
	want := []string{"case", "well", "face", "readout", "needle/hand",
		"needle/tail", "needle/hub", "bezel", "glass"}
	if got := gaugeTestPaths(solids); !slices.Equal(got, want) {
		t.Errorf("paths = %v, want %v", got, want)
	}
	// The well is 0.2 + 0.5 + 0.2 = 0.9 mm, the case 30 - 0.9 = 29.1 mm.
	gaugeTestNear(t, "case length",
		gaugeTestFind(t, solids, "case").solid.Length, 0.0291)
}

// TestASquareCaseIsShortenedByTheWellAndSetBackByIt
//
//	tests: gaugeLayout
//	behaviour: a square case is as deep as its depth less the well, its front at the well's floor
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_square_case_is_shortened_by_the_well_and_set_back_by_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareCaseIsShortenedByTheWellAndSetBackByIt(t *testing.T) {
	made := gaugeTestWithBall(6)
	made.Case = cluster.Case{Width: gaugeTestSquareWide,
		Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
		Bezel: gaugeTestBezel}
	solids := gaugeTestLay(t, made)
	// The well is 11.2 mm. The case is 30 - 11.2 = 18.8 mm deep, 80 by 60
	// mm across, its front 11.2 mm behind z nought, so its middle is
	// 11.2 + 9.4 = 20.6 mm behind z nought.
	well := gaugeTestWellSix
	shell := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, shell, "box", 0, 0, [3]float64{0.080, 0.060,
		(gaugeTestDepth - well) * gaugeMetre})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(shell), 0, 0,
		-(well+(gaugeTestDepth-well)*gaugeHalf)*gaugeMetre)
}

// TestTheBackOfTheCaseStaysAtItsDepthWhateverTheWell
//
//	tests: gaugeLayout
//	behaviour: a round case's back is 30 mm behind z nought with a well of 4.0 mm or one of 11.2 mm
//	anti-test of: TestASquareCaseIsShortenedByTheWellAndSetBackByIt
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_back_of_the_case_stays_at_its_depth_whatever_the_well
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheBackOfTheCaseStaysAtItsDepthWhateverTheWell(t *testing.T) {
	// Balls of 2 mm and 6 mm: the first has a window of 1.2 mm and is 2 -
	// sqrt(4 - 1.44) = 2 - 1.6 = 0.4 mm proud, so its well is 0.2 + 4 -
	// 0.4 + 0.2 = 4.0 mm; the second's is 11.2 mm. The case's back is 30
	// mm behind z nought for both, and its front is at the floor of the
	// well, not at z nought.
	for radius, depth := range map[float64]float64{
		2: gaugeTestWellTwo, 6: gaugeTestWellSix} {
		solids := gaugeTestLay(t, gaugeTestWithBall(radius))
		well := depth * gaugeMetre
		shell := gaugeTestFind(t, solids, "case")
		middle := gaugeTestOrigin(shell).Z
		gaugeTestNear(t, "case back", middle-shell.solid.Length*gaugeHalf,
			-gaugeTestDepth*gaugeMetre)
		gaugeTestNear(t, "case front", middle+shell.solid.Length*gaugeHalf,
			-well)
	}
}

// TestARoundWellIsARingOfTheCaseRadiusAndABoreOneWallLess
//
//	tests: gaugeLayout
//	behaviour: a round well is one ring straight after the case, in the case's role, from its floor to z nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_round_well_is_a_ring_of_the_case_radius_and_a_bore_one_wall_less
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundWellIsARingOfTheCaseRadiusAndABoreOneWallLess(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithBall(6))
	paths := gaugeTestPaths(solids)
	if paths[0] != "case" || paths[1] != "well" {
		t.Errorf("the first solids are %v, want case and well", paths[:2])
	}
	// Radius 40 mm, bore 40 - 1 = 39 mm, and as long as the well, 11.2
	// mm, from 11.2 mm behind z nought up to z nought, so its middle is
	// 5.6 mm behind it.
	well := gaugeTestWellSix * gaugeMetre
	ring := gaugeTestFind(t, solids, "well")
	gaugeTestShape(t, ring, "ring", 0.040, well, [3]float64{})
	gaugeTestNear(t, "well bore", ring.solid.Bore,
		(gaugeTestRadius-gaugeWall)*gaugeMetre)
	gaugeTestAt(t, "well origin", gaugeTestOrigin(ring), 0, 0,
		-well*gaugeHalf)
	if ring.role != "bezel" || ring.print != printNone ||
		len(gaugeTestJoints(ring)) != 0 {
		t.Errorf("well role %q print %d joints %v, want bezel, none, none",
			ring.role, ring.print, gaugeTestJoints(ring))
	}
	if gaugeTestHas(solids, "well/top") {
		t.Errorf("a round well has a box among %v", paths)
	}
}

// TestASquareWellIsFourBoxesOneWallThick
//
//	tests: gaugeLayout
//	behaviour: a square well is four boxes one wall thick, top, bottom, left and right, after the case
//	anti-test of: TestARoundWellIsARingOfTheCaseRadiusAndABoreOneWallLess
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_square_well_is_four_boxes_one_wall_thick
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareWellIsFourBoxesOneWallThick(t *testing.T) {
	made := gaugeTestWithBall(6)
	made.Case = cluster.Case{Width: gaugeTestSquareWide,
		Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
		Bezel: gaugeTestBezel}
	solids := gaugeTestLay(t, made)
	want := []string{"case", "well/top", "well/bottom", "well/left",
		"well/right", "face"}
	if got := gaugeTestPaths(solids)[:6]; !slices.Equal(got, want) {
		t.Errorf("the first solids are %v, want %v", got, want)
	}
	if gaugeTestHas(solids, "well") {
		t.Error("a square well has a whole ring")
	}
	// Each box is 11.2 mm deep, its middle 5.6 mm behind z nought. Top and
	// bottom are 80 mm wide and one wall (1 mm) tall, at y = +-(60 - 1) /
	// 2 = +-29.5 mm. Left and right are 1 mm wide and 60 - 2 = 58 mm
	// tall, at x = -+(80 - 1) / 2 = -+39.5 mm.
	deep := gaugeTestWellSix * gaugeMetre
	wall := gaugeWall * gaugeMetre
	across := (gaugeTestSquareWide - gaugeWall) * gaugeHalf * gaugeMetre
	up := (gaugeTestSquareTall - gaugeWall) * gaugeHalf * gaugeMetre
	between := (gaugeTestSquareTall - gaugeWall*2) * gaugeMetre
	for _, side := range []struct {
		path string
		size [3]float64
		x, y float64
	}{
		{"well/top", [3]float64{0.080, wall, deep}, 0, up},
		{"well/bottom", [3]float64{0.080, wall, deep}, 0, -up},
		{"well/left", [3]float64{wall, between, deep}, -across, 0},
		{"well/right", [3]float64{wall, between, deep}, across, 0},
	} {
		part := gaugeTestFind(t, solids, side.path)
		gaugeTestShape(t, part, "box", 0, 0, side.size)
		gaugeTestAt(t, side.path, gaugeTestOrigin(part), side.x, side.y,
			-deep*gaugeHalf)
		if part.role != "bezel" {
			t.Errorf("%s role = %q, want bezel", side.path, part.role)
		}
	}
}

// TestACaseAFloorDeeperThanItsWellIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a case a floor and a hundredth of a millimetre deeper than its well is laid out
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_case_a_floor_deeper_than_its_well_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseAFloorDeeperThanItsWellIsLaidOut(t *testing.T) {
	// The well of a ball of 6 mm is 11.2 mm. The floor is 1.0 mm. A case
	// of 11.2 + 1.0 + 0.01 = 12.21 mm leaves 1.01 mm, not less than a
	// floor.
	const well = gaugeTestWellSix
	made := gaugeTestWithBall(6)
	made.Case.Depth = well + gaugeFloor + gaugeTestMargin
	if _, err := gaugeLayout(made, gaugeTestMovers(t, made), 0); err != nil {
		t.Errorf("a case a floor deeper than its well was refused: %v", err)
	}
}

// TestACaseLessThanAFloorDeeperThanItsWellIsRefused
//
//	tests: gaugeLayout
//	behaviour: a case a hundredth of a millimetre under a floor deeper than its well is refused by name
//	anti-test of: TestACaseAFloorDeeperThanItsWellIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_case_less_than_a_floor_deeper_than_its_well_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseLessThanAFloorDeeperThanItsWellIsRefused(t *testing.T) {
	// A case of 11.2 + 1.0 - 0.01 = 12.19 mm leaves 0.99 mm, less than a
	// floor. The error names the instrument, "tach-1", the well's depth,
	// 11.2 mm, and the case's, 12.19 mm.
	const well = gaugeTestWellSix
	made := gaugeTestWithBall(6)
	made.Case.Depth = well + gaugeFloor - gaugeTestMargin
	_, err := gaugeLayout(made, gaugeTestMovers(t, made), 0)
	if err == nil {
		t.Fatal("a case less than a floor deeper than its well was laid out")
	}
	if !errors.Is(err, cluster.ErrCluster) {
		t.Errorf("the error %v does not wrap ErrCluster", err)
	}
	said := err.Error()
	if !strings.Contains(said, gaugeTestName) ||
		!strings.Contains(said, "12.19") ||
		!(strings.Contains(said, "11.2") || strings.Contains(said, "11.19")) {
		t.Errorf("the error %q does not name tach-1, 11.2 and 12.19", said)
	}
}

// gaugeTestThin is the depth, in millimetres, of a case less than a floor
// deep. Picked by the cockpit work, 2026-12-15: half a millimetre, under
// the floor of 1 mm.
const gaugeTestThin = 0.5

// TestAThinCaseWithNothingSunkIsLaidOutAsItAlwaysWas
//
//	tests: gaugeLayout
//	behaviour: a case under a floor deep with nothing sunk has no well and is laid out whole
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_thin_case_with_nothing_sunk_is_laid_out_as_it_always_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThinCaseWithNothingSunkIsLaidOutAsItAlwaysWas(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Depth = gaugeTestThin
	})
	solids := gaugeTestLay(t, made)
	// No well: the case is 0.5 mm deep with its front at z nought, so its
	// middle is 0.25 mm behind it.
	if gaugeTestHas(solids, "well") {
		t.Error("a case with nothing sunk has a well")
	}
	shell := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, shell, "cylinder", 0.040, gaugeTestThin*gaugeMetre,
		[3]float64{})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(shell), 0, 0,
		-gaugeTestThin*gaugeHalf*gaugeMetre)
}

// TestAThinCaseWithAReadoutIsRefused
//
//	tests: gaugeLayout
//	behaviour: the same case 0.5 mm deep with a readout, which needs a 0.9 mm well, is refused
//	anti-test of: TestAThinCaseWithNothingSunkIsLaidOutAsItAlwaysWas
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_thin_case_with_a_readout_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThinCaseWithAReadoutIsRefused(t *testing.T) {
	made := gaugeTestWithReadout()
	made.Case.Depth = gaugeTestThin
	// The readout needs a well of 0.9 mm, more than the case's 0.5 mm.
	if _, err := gaugeLayout(made, gaugeTestMovers(t, made), 0); err == nil {
		t.Error("a case 0.5 mm deep with a readout was laid out")
	}
}

// TestTheFaceOfAnInstrumentWithOpeningsIsAPiercedDiscWithAHolePerOpening
//
//	tests: gaugeLayout
//	behaviour: a round face with openings is a pierced disc with a hole for each, in order, in metres
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_face_of_an_instrument_with_openings_is_a_pierced_disc_with_a_hole_per_opening
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFaceOfAnInstrumentWithOpeningsIsAPiercedDiscWithAHolePerOpening(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFull())
	// The disc is 40 - 3 = 37 mm in radius and 0.5 mm thick. The openings
	// are a readout's, a horizon's, a counter's and an inset's, in that
	// order. The readout's is square, 10 by 6 mm at (22, 15). The
	// horizon's is round, 0.6 of its 6 mm radius (the window it is given
	// when it gives none), 3.6 mm, at (0, 12). The counter's is square, as
	// wide as its three drums of 6 mm together, 18 mm, and 10 mm tall, at
	// (0, -10). The inset's is round, the radius of its case, 10 mm, at
	// (-22, -12).
	face := gaugeTestFind(t, solids, "face")
	gaugeTestShape(t, face, "pierced", 0.037, 0.0005, [3]float64{})
	gaugeTestHoles(t, face, []mechanismHole{
		{At: [2]float64{0.022, 0.015}, Size: [2]float64{0.010, 0.006}},
		{At: [2]float64{0, 0.012}, Radius: 0.0036},
		{At: [2]float64{0, -0.010}, Size: [2]float64{0.018, 0.010}},
		{At: [2]float64{-0.022, -0.012}, Radius: 0.010},
	})
	gaugeTestAt(t, "face origin", gaugeTestOrigin(face), 0, 0, 0.00025)
	if face.role != "face" || face.print != printFlat {
		t.Errorf("face role %q print %d, want face and flat", face.role,
			face.print)
	}
}

// TestTheFaceOfAnInstrumentWithNoOpeningsIsTheOldCylinderOrBox
//
//	tests: gaugeLayout
//	behaviour: with no opening the face is a plain cylinder when the case is round and a box when square
//	anti-test of: TestTheFaceOfAnInstrumentWithOpeningsIsAPiercedDiscWithAHolePerOpening
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_face_of_an_instrument_with_no_openings_is_the_old_cylinder_or_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFaceOfAnInstrumentWithNoOpeningsIsTheOldCylinderOrBox(
	t *testing.T) {
	round := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBase()), "face")
	gaugeTestShape(t, round, "cylinder", 0.037, 0.0005, [3]float64{})
	if len(round.solid.Holes) != 0 {
		t.Errorf("a round face with no openings has holes %v",
			round.solid.Holes)
	}
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case = cluster.Case{Width: gaugeTestSquareWide,
			Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
			Bezel: gaugeTestBezel}
	})
	square := gaugeTestFind(t, gaugeTestLay(t, made), "face")
	gaugeTestShape(t, square, "box", 0, 0, [3]float64{0.074, 0.054, 0.0005})
	if len(square.solid.Holes) != 0 {
		t.Errorf("a square face with no openings has holes %v",
			square.solid.Holes)
	}
}

// TestTheFaceOfASquareCaseIsAPiercedBoxWithItsHolesInOrder
//
//	tests: gaugeLayout
//	behaviour: a square face with a horizon and an inset is a pierced box with their two holes in order
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_face_of_a_square_case_is_a_pierced_box_with_its_holes_in_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFaceOfASquareCaseIsAPiercedBoxWithItsHolesInOrder(
	t *testing.T) {
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Case = cluster.Case{Width: 20, Height: 16, Depth: 8}
	})
	made.Case = cluster.Case{Width: gaugeTestSquareWide,
		Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
		Bezel: gaugeTestBezel}
	made.Horizons = []cluster.Horizon{{ID: "horizon", Attitude: "att",
		At: artwork.Point{X: 0, Y: 12}, Radius: 6, Window: 4}}
	solids := gaugeTestLay(t, made)
	// The box is 80 - 6 = 74 mm by 60 - 6 = 54 mm and 0.5 mm thick, and
	// has no radius or length of a disc. The openings are the horizon's
	// first: round, of the window it is given, 4 mm, at (0, 12); then the
	// inset's: square, as its case is, 20 by 16 mm, at (-22, -12).
	face := gaugeTestFind(t, solids, "face")
	gaugeTestShape(t, face, "pierced", 0, 0, [3]float64{0.074, 0.054, 0.0005})
	gaugeTestHoles(t, face, []mechanismHole{
		{At: [2]float64{0, 0.012}, Radius: 0.004},
		{At: [2]float64{-0.022, -0.012}, Size: [2]float64{0.020, 0.016}},
	})
}

// TestCardsTapesAndBoardsCutNoHoleInASquareFace
//
//	tests: gaugeLayout
//	behaviour: a card, a tape and a board are no openings, so a square face of them is a plain box
//	anti-test of: TestTheFaceOfASquareCaseIsAPiercedBoxWithItsHolesInOrder
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.cards_tapes_and_boards_cut_no_hole_in_a_square_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestCardsTapesAndBoardsCutNoHoleInASquareFace(t *testing.T) {
	made := gaugeTestFront()
	made.Case = cluster.Case{Width: gaugeTestSquareWide,
		Height: gaugeTestSquareTall, Depth: gaugeTestDepth,
		Bezel: gaugeTestBezel}
	face := gaugeTestFind(t, gaugeTestLay(t, made), "face")
	gaugeTestShape(t, face, "box", 0, 0, [3]float64{0.074, 0.054, 0.0005})
	if len(face.solid.Holes) != 0 {
		t.Errorf("a face with no openings has holes %v", face.solid.Holes)
	}
}

// TestAnInsetOfAFaceAloneIsSetFlushAndMakesNoWell
//
//	tests: gaugeLayout
//	behaviour: an inset of a face alone has its face level with the outer face, and there is no well
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_of_a_face_alone_is_set_flush_and_makes_no_well
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetOfAFaceAloneIsSetFlushAndMakesNoWell(t *testing.T) {
	made := gaugeTestWithSmall(func(*cluster.Instrument) {})
	solids := gaugeTestLay(t, made)
	// Its highest solid is its face, 0.5 mm in front of its own z
	// nought, so it is moved to 0.5 - 0.5 = 0: its face's back is at z
	// nought and its middle at 0.25 mm, as the outer face's is. Nothing is
	// behind z nought, so there is no well, and the case is 30 mm.
	face := gaugeTestFind(t, solids, "small/face")
	gaugeTestAt(t, "inset face", gaugeTestOrigin(face), -0.022, -0.012,
		gaugePlate*gaugeHalf*gaugeMetre)
	if gaugeTestHas(solids, "well") {
		t.Errorf("a flush inset made a well among %v",
			gaugeTestPaths(solids))
	}
	gaugeTestNear(t, "case length",
		gaugeTestFind(t, solids, "case").solid.Length, 0.030)
}

// TestAnInsetWithANeedleIsSunkUntilTheNeedleIsLevel
//
//	tests: gaugeLayout
//	behaviour: an inset with a needle has its face 2.3 mm back and its hand's top at the face's front
//	anti-test of: TestAnInsetOfAFaceAloneIsSetFlushAndMakesNoWell
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_needle_is_sunk_until_the_needle_is_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithANeedleIsSunkUntilTheNeedleIsLevel(t *testing.T) {
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp")}
	})
	solids := gaugeTestLay(t, made)
	// The hand's top is 2.8 mm in front of the inset's z nought, so the
	// inset is at 0.5 - 2.8 = -2.3 mm. Its face's middle is 0.25 mm
	// further forward: -2.05 mm. Its hand's middle is 0.4 mm below the
	// top, which is at 0.5 mm: 0.1 mm.
	sunk := gaugePlate - gaugeFirstHand - gaugeHand
	face := gaugeTestFind(t, solids, "small/face")
	gaugeTestAt(t, "inset face", gaugeTestOrigin(face), -0.022, -0.012,
		(sunk+gaugePlate*gaugeHalf)*gaugeMetre)
	hand := gaugeTestFind(t, solids, "small/mp/hand")
	gaugeTestNear(t, "inset hand's top",
		gaugeTestOrigin(hand).Z+gaugeHand*gaugeHalf*gaugeMetre,
		gaugePlate*gaugeMetre)
}

// TestAnInsetWithANeedleAndABezelIsSunkUntilTheBezelIsLevel
//
//	tests: gaugeLayout
//	behaviour: an inset's bezel counts: with a needle its top is 4.8 mm and it is sunk until that is level
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_needle_and_a_bezel_is_sunk_until_the_bezel_is_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithANeedleAndABezelIsSunkUntilTheBezelIsLevel(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithSmall(gaugeTestNeedleAndBezel))
	// The needle's top is 2.8 mm. The inset's bezel runs to that plus the
	// 2.0 mm clearance and no glass: 4.8 mm, higher than the needle. The
	// inset is moved to 0.5 - 4.8 = -4.3 mm. Its face's middle is at
	// -4.3 + 0.25 = -4.05 mm. Its bezel is a ring of 10 mm radius and 8
	// mm bore (10 less the 2 mm bezel), 4.8 mm long, its middle 2.4 mm
	// forward of the inset's z nought: -1.9 mm, and its top at 0.5 mm.
	top := gaugeFirstHand + gaugeHand + gaugeClear
	drop := gaugePlate - top
	face := gaugeTestFind(t, solids, "small/face")
	gaugeTestAt(t, "inset face", gaugeTestOrigin(face), -0.022, -0.012,
		(drop+gaugePlate*gaugeHalf)*gaugeMetre)
	ring := gaugeTestFind(t, solids, "small/bezel")
	gaugeTestShape(t, ring, "ring", 0.010, top*gaugeMetre, [3]float64{})
	gaugeTestNear(t, "inset bezel's bore", ring.solid.Bore,
		(gaugeTestSmallRadius-gaugeTestSmallBezel)*gaugeMetre)
	gaugeTestAt(t, "inset bezel", gaugeTestOrigin(ring), -0.022, -0.012,
		(drop+top*gaugeHalf)*gaugeMetre)
	if ring.role != "bezel" {
		t.Errorf("inset bezel role = %q, want bezel", ring.role)
	}
}

// TestAnInsetOfAFaceAloneWithABezelIsSunkUntilTheBezelIsLevel
//
//	tests: gaugeLayout
//	behaviour: a face and a bezel alone: the bezel's top is 2.5 mm, so the inset is 2.0 mm back, not flush
//	anti-test of: TestAnInsetWithANeedleAndABezelIsSunkUntilTheBezelIsLevel
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_of_a_face_alone_with_a_bezel_is_sunk_until_the_bezel_is_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetOfAFaceAloneWithABezelIsSunkUntilTheBezelIsLevel(
	t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithSmall(
		func(inner *cluster.Instrument) {
			inner.Case.Bezel = gaugeTestSmallBezel
		}))
	// The face's top is 0.5 mm, so the bezel's is 0.5 + 2.0 = 2.5 mm. The
	// inset is moved to 0.5 - 2.5 = -2.0 mm. Its face's middle is at
	// -2.0 + 0.25 = -1.75 mm, and its bezel's, 1.25 mm forward of its z
	// nought, at -0.75 mm.
	top := gaugePlate + gaugeClear
	drop := gaugePlate - top
	face := gaugeTestFind(t, solids, "small/face")
	gaugeTestAt(t, "inset face", gaugeTestOrigin(face), -0.022, -0.012,
		(drop+gaugePlate*gaugeHalf)*gaugeMetre)
	ring := gaugeTestFind(t, solids, "small/bezel")
	gaugeTestNear(t, "inset bezel's length", ring.solid.Length,
		top*gaugeMetre)
	gaugeTestAt(t, "inset bezel", gaugeTestOrigin(ring), -0.022, -0.012,
		(drop+top*gaugeHalf)*gaugeMetre)
}

// TestAnInsetsSunkSolidsAreCountedIntoTheOuterWell
//
//	tests: gaugeLayout
//	behaviour: an inset sunk 4.3 mm deepens a readout's 0.9 mm well to 4.5 mm
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_insets_sunk_solids_are_counted_into_the_outer_well
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsSunkSolidsAreCountedIntoTheOuterWell(t *testing.T) {
	made := gaugeTestWithSmall(gaugeTestNeedleAndBezel)
	made.Readouts = []cluster.Readout{gaugeTestReadout()}
	solids := gaugeTestLay(t, made)
	// The inset's face and its bezel both have their backs at its z
	// nought, -4.3 mm (its top is 4.8 mm, sunk to 0.5 mm). The deepest
	// place of all is that, not the readout's back at 0.7 mm, and the well
	// is 4.3 + 0.2 = 4.5 mm.
	sunk := gaugeFirstHand + gaugeHand + gaugeClear - gaugePlate
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		(sunk+gaugeSeat)*gaugeMetre)
}

// TestAnOuterBallDeeperThanAnInsetSetsTheWell
//
//	tests: gaugeLayout
//	behaviour: a ball of 6 mm and an inset sunk 4.3 mm give a well of 11.2 mm, the ball's
//	anti-test of: TestAnInsetsSunkSolidsAreCountedIntoTheOuterWell
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_outer_ball_deeper_than_an_inset_sets_the_well
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOuterBallDeeperThanAnInsetSetsTheWell(t *testing.T) {
	made := gaugeTestWithSmall(gaugeTestNeedleAndBezel)
	made.Horizons = []cluster.Horizon{{ID: "horizon", Attitude: "att",
		At: artwork.Point{X: 0, Y: 12}, Radius: 6}}
	solids := gaugeTestLay(t, made)
	// The ball's lowest place is 11.0 mm back, deeper than the inset's
	// 4.3 mm: the well is 11.2 mm.
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		gaugeTestWellSix*gaugeMetre)
}

// TestABallLowerThanTheNeedleDoesNotRaiseTheGlass
//
//	tests: gaugeLayout
//	behaviour: with a ball of 6 mm, top 1.0 mm, the glass and bezel clear the needle's 2.8 mm
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_lower_than_the_needle_does_not_raise_the_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallLowerThanTheNeedleDoesNotRaiseTheGlass(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestWithBall(6))
	// The ball's top is 1.0 mm (its cap, 1.2 mm proud, less a seat), under
	// the needle's 2.8 mm, so the highest solid is the needle. The glass's
	// underside is 4.8 mm and its middle 5.8 mm; the bezel is 6.8 mm
	// long. (A ball one plate forward would have reached 6.5 mm.)
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0058)
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0068)
}

// TestASecondNeedleRaisesTheGlassAboveABall
//
//	tests: gaugeLayout
//	behaviour: with a ball and a second needle of top 4.1 mm the glass's middle is 7.1 mm
//	anti-test of: TestABallLowerThanTheNeedleDoesNotRaiseTheGlass
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_second_needle_raises_the_glass_above_a_ball
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASecondNeedleRaisesTheGlassAboveABall(t *testing.T) {
	made := gaugeTestWithBall(6)
	made.Needles = append(made.Needles, gaugeTestNeedle("second"))
	solids := gaugeTestLay(t, made)
	// The second needle's top is 2.0 + 1.3 + 0.8 = 4.1 mm: the glass's
	// underside is 6.1 mm and its middle 7.1 mm; the bezel is 8.1 mm long.
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0071)
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0081)
}

// TestADrumBehindThePlateDoesNotRaiseTheGlass
//
//	tests: gaugeLayout
//	behaviour: with a counter and no needle the glass clears the face plate's 0.5 mm alone
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_drum_behind_the_plate_does_not_raise_the_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumBehindThePlateDoesNotRaiseTheGlass(t *testing.T) {
	made := gaugeTestWithDrums(1, 10)
	made.Needles = nil
	solids := gaugeTestLay(t, made)
	// The drum is wholly behind the plate, so the highest solid is the
	// face plate, 0.5 mm in front of z nought. The glass's underside is
	// 2.5 mm and its middle 3.5 mm; the bezel is 0.5 + 2.0 + 2.0 = 4.5 mm
	// long. (A drum standing proud by a sagitta reached 1.3 mm.)
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0035)
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0045)
}

// TestATapeInFrontOfThePlateRaisesTheGlass
//
//	tests: gaugeLayout
//	behaviour: with a tape of top 1.5 mm and no needle the glass's middle is 4.5 mm
//	anti-test of: TestADrumBehindThePlateDoesNotRaiseTheGlass
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_tape_in_front_of_the_plate_raises_the_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeInFrontOfThePlateRaisesTheGlass(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles = nil
		made.Tapes = []cluster.Tape{{ID: "tape", Signal: "tape",
			Scale: scale.Scale{Least: 0, Most: 10, Travel: 10},
			At:    artwork.Point{X: 20, Y: -5}, Wide: 3, Tall: 10,
			Role: "caution"}}
	})
	solids := gaugeTestLay(t, made)
	// The tape's back is 1.0 mm in front and it is 0.5 mm thick: its top
	// is 1.5 mm. The glass's underside is 3.5 mm and its middle 4.5 mm;
	// the bezel is 1.5 + 2.0 + 2.0 = 5.5 mm long.
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0045)
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0055)
}

// TestFlatSolidsCarryTheirSourceAndAHorizonItsName
//
//	tests: gaugeLayout
//	behaviour: the source of a card, a horizon and a readout is its name and the face's is empty
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.flat_solids_carry_their_source_and_a_horizon_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFlatSolidsCarryTheirSourceAndAHorizonItsName(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestFull())
	for path, want := range map[string]string{"face": "", "card": "card",
		"horizon": "horizon", "readout": "readout", "tape": ""} {
		if got := gaugeTestFind(t, solids, path).source; got != want {
			t.Errorf("%s source = %q, want %q", path, got, want)
		}
	}
}

// TestAPartThatIsNotPrintedHasNoSource
//
//	tests: gaugeLayout
//	behaviour: the case, needle, bezel and glass are printed one colour and name no source
//	anti-test of: TestFlatSolidsCarryTheirSourceAndAHorizonItsName
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_part_that_is_not_printed_has_no_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartThatIsNotPrintedHasNoSource(t *testing.T) {
	solids := gaugeTestLay(t, gaugeTestBase())
	for _, path := range []string{"case", "needle/hand", "needle/tail",
		"needle/hub", "bezel"} {
		part := gaugeTestFind(t, solids, path)
		if part.print != printNone || part.source != "" {
			t.Errorf("%s print %d source %q, want none and empty",
				path, part.print, part.source)
		}
	}
}

// TestAMaterialIsTheSchemesColourForTheRoleAndTheGlossPickedForPaint
//
//	tests: gaugeWorn
//	behaviour: a painted part wears the role's colour in linear light and a gloss of one quarter
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_material_is_the_schemes_colour_for_the_role_and_the_gloss_picked_for_paint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMaterialIsTheSchemesColourForTheRoleAndTheGlossPickedForPaint(
	t *testing.T) {
	made := gaugeTestBase()
	shared := map[string]*thing.Material{}
	for role, want := range gaugeTestSteadily {
		part := gaugeSolid{path: "part", role: role, print: printNone}
		worn, err := gaugeWorn(made, part, nil, gaugeTestOutliner{}, shared)
		if err != nil {
			t.Fatalf("role %s: %v", role, err)
		}
		// Screen colours of 255 and 0 are one and nought in linear
		// light, whatever the curve. The gloss was picked as 0.25.
		if !gaugeTestLike(worn.Colour, want) {
			t.Errorf("role %s colour = %v, want %v", role, worn.Colour, want)
		}
		gaugeTestNear(t, "gloss of "+role, worn.Gloss, 0.25)
	}
}

// TestAPartInARoleTheSchemeLacksIsRefused
//
//	tests: gaugeWorn
//	behaviour: a part in a role the scheme does not give has no material and an error
//	anti-test of: TestAMaterialIsTheSchemesColourForTheRoleAndTheGlossPickedForPaint
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_part_in_a_role_the_scheme_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartInARoleTheSchemeLacksIsRefused(t *testing.T) {
	part := gaugeSolid{path: "part", role: "mauve", print: printNone}
	worn, err := gaugeWorn(gaugeTestBase(), part, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err == nil {
		t.Errorf("a part in an unknown role wore %v", worn)
	}
}

// TestTwoUnprintedSolidsOfOneRoleShareOneMaterial
//
//	tests: gaugeWorn
//	behaviour: two unprinted solids of one role are given the same material pointer
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.two_unprinted_solids_of_one_role_share_one_material
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoUnprintedSolidsOfOneRoleShareOneMaterial(t *testing.T) {
	made := gaugeTestBase()
	shared := map[string]*thing.Material{}
	first, err := gaugeWorn(made, gaugeSolid{path: "needle/hand",
		role: "needle"}, nil, gaugeTestOutliner{}, shared)
	if err != nil {
		t.Fatal(err)
	}
	second, err := gaugeWorn(made, gaugeSolid{path: "needle/hub",
		role: "needle"}, nil, gaugeTestOutliner{}, shared)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Error("two unprinted solids of one role have two materials")
	}
}

// TestTwoPrintedSolidsOfOneRoleDoNotShareAMaterial
//
//	tests: gaugeWorn
//	behaviour: two printed solids of one role are given different material pointers
//	anti-test of: TestTwoUnprintedSolidsOfOneRoleShareOneMaterial
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.two_printed_solids_of_one_role_do_not_share_a_material
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoPrintedSolidsOfOneRoleDoNotShareAMaterial(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Cards = []cluster.Card{{ID: "card", Signal: "card",
			Turn: scale.Scale{Per: 360}, Face: gaugeTestFace(),
			At: artwork.Point{X: -20, Y: 10}, Radius: 10}}
	})
	shared := map[string]*thing.Material{}
	first, err := gaugeWorn(made, gaugeSolid{path: "face", role: "face",
		print: printFlat}, nil, gaugeTestOutliner{}, shared)
	if err != nil {
		t.Fatal(err)
	}
	second, err := gaugeWorn(made, gaugeSolid{path: "card", role: "face",
		print: printFlat, source: "card"}, nil, gaugeTestOutliner{}, shared)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Error("two printed solids of one role share a material")
	}
}

// TestAPrintedSolidWearsATexture
//
//	tests: gaugeWorn
//	behaviour: a solid printed flat has a texture on its material
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_printed_solid_wears_a_texture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPrintedSolidWearsATexture(t *testing.T) {
	worn, err := gaugeWorn(gaugeTestBase(), gaugeSolid{path: "face",
		role: "face", print: printFlat}, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Texture == nil {
		t.Error("a face printed flat has no texture")
	}
}

// TestAnUnprintedSolidWearsNoTexture
//
//	tests: gaugeWorn
//	behaviour: a solid printed one colour has no texture and no shine
//	anti-test of: TestAPrintedSolidWearsATexture
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.an_unprinted_solid_wears_no_texture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnprintedSolidWearsNoTexture(t *testing.T) {
	worn, err := gaugeWorn(gaugeTestBase(), gaugeSolid{path: "case",
		role: "bezel"}, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Texture != nil || worn.Shine != nil {
		t.Errorf("an unprinted case has texture %v shine %v",
			worn.Texture, worn.Shine)
	}
}

// TestAGlowingPanelReadoutGivesAShineWhereARegionIsLit
//
//	tests: gaugeWorn
//	behaviour: a panel that glows gives a shine of its lit colour over its lit region
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_glowing_panel_readout_gives_a_shine_where_a_region_is_lit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGlowingPanelReadoutGivesAShineWhereARegionIsLit(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "readout", Wide: 10,
			Tall: 6, Panel: gaugeTestPanel(false, maths.RGB(.5, 0, 0))}}
	})
	part := gaugeSolid{path: "readout", role: "face", print: printPanel,
		source: "readout"}
	worn, err := gaugeWorn(made, part, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Shine == nil {
		t.Fatal("a glowing panel gives no shine")
	}
	// The region is a disc of 2 mm at the middle of the plane, lit at
	// level one in a colour of (0.5, 0, 0), and the gain is one.
	if got := worn.Shine.At(maths.Vec{}); !gaugeTestLike(got, maths.RGB(.5, 0, 0)) {
		t.Errorf("shine at the lit region = %v, want (0.5, 0, 0)", got)
	}
}

// TestADarkeningPanelReadoutGivesNoShine
//
//	tests: gaugeWorn
//	behaviour: a panel that darkens gives no shine
//	anti-test of: TestAGlowingPanelReadoutGivesAShineWhereARegionIsLit
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_darkening_panel_readout_gives_no_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADarkeningPanelReadoutGivesNoShine(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "readout", Wide: 10,
			Tall: 6, Panel: gaugeTestPanel(true, maths.RGB(.5, 0, 0))}}
	})
	part := gaugeSolid{path: "readout", role: "face", print: printPanel,
		source: "readout"}
	worn, err := gaugeWorn(made, part, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Shine != nil {
		if light := worn.Shine.At(maths.Vec{}); !gaugeTestLike(light, maths.Light{}) {
			t.Errorf("a darkening panel shines %v", light)
		}
	}
}

// TestADarkeningPanelReadoutIsItsPaintOverTheGround
//
//	tests: gaugeWorn
//	behaviour: a darkening panel's texture is the region's colour where lit and the ground elsewhere
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_darkening_panel_readout_is_its_paint_over_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADarkeningPanelReadoutIsItsPaintOverTheGround(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "readout", Wide: 10,
			Tall: 6, Panel: gaugeTestPanel(true,
				maths.RGB(.1, .1, .1))}}
	})
	part := gaugeSolid{path: "readout", role: "face", print: printPanel,
		source: "readout"}
	worn, err := gaugeWorn(made, part, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Texture == nil {
		t.Fatal("a darkening panel has no texture")
	}
	// At the middle of the plane the region, lit at level one, gives
	// its role's colour, (0.1, 0.1, 0.1); 10 mm away is no region, so
	// the face role's ground shows: (1, 0, 0).
	if got := worn.Texture.At(maths.Vec{}); !gaugeTestLike(got, maths.RGB(.1, .1, .1)) {
		t.Errorf("paint at the region = %v, want (0.1, 0.1, 0.1)", got)
	}
	if got := worn.Texture.At(maths.V(.010, 0, 0)); !gaugeTestLike(got, maths.RGB(1, 0, 0)) {
		t.Errorf("paint off the region = %v, want the ground (1, 0, 0)", got)
	}
}

// TestAGlowingPanelReadoutHasNoTexture
//
//	tests: gaugeWorn
//	behaviour: a panel that glows has its shine and no texture
//	anti-test of: TestADarkeningPanelReadoutIsItsPaintOverTheGround
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_glowing_panel_readout_has_no_texture
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGlowingPanelReadoutHasNoTexture(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "readout", Wide: 10,
			Tall: 6, Panel: gaugeTestPanel(false, maths.RGB(.5, 0, 0))}}
	})
	part := gaugeSolid{path: "readout", role: "face", print: printPanel,
		source: "readout"}
	worn, err := gaugeWorn(made, part, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Texture != nil {
		t.Errorf("a glowing panel has texture %v", worn.Texture)
	}
}

// TestATubeReadoutGivesAShine
//
//	tests: gaugeWorn
//	behaviour: a tube readout's material has a shine
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_tube_readout_gives_a_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATubeReadoutGivesAShine(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "readout", Wide: 10,
			Tall: 6, Tube: gaugeTestTube()}}
	})
	part := gaugeSolid{path: "readout", role: "face", print: printTube,
		source: "readout"}
	worn, err := gaugeWorn(made, part, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Shine == nil {
		t.Error("a tube readout gives no shine")
	}
}

// TestAPlainPaintedPartGivesNoShine
//
//	tests: gaugeWorn
//	behaviour: a painted part that is neither panel nor tube has no shine
//	anti-test of: TestATubeReadoutGivesAShine
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_plain_painted_part_gives_no_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlainPaintedPartGivesNoShine(t *testing.T) {
	worn, err := gaugeWorn(gaugeTestBase(), gaugeSolid{path: "hand",
		role: "needle"}, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Shine != nil {
		t.Errorf("a plain painted part shines %v", worn.Shine)
	}
}

// TestGlassWearsTheMechanismsFloatGlass
//
//	tests: gaugeWorn
//	behaviour: a glass solid wears the float glass pane of the mechanism
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.glass_wears_the_mechanisms_float_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestGlassWearsTheMechanismsFloatGlass(t *testing.T) {
	worn, err := gaugeWorn(gaugeTestBase(), gaugeSolid{path: "glass",
		print: printGlass}, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	// Float glass: a pane of soda-lime glass, index about 1.52, mirroring
	// fully by Fresnel, named "float glass".
	if worn.Name != "float glass" || !worn.Pane || worn.Index != 1.52 {
		t.Errorf("glass wears %q, pane %v, index %v, want float glass, true, 1.52",
			worn.Name, worn.Pane, worn.Index)
	}
}

// TestAPaintedPartIsNotAPane
//
//	tests: gaugeWorn
//	behaviour: a painted part is not float glass and not a pane
//	anti-test of: TestGlassWearsTheMechanismsFloatGlass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_painted_part_is_not_a_pane
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPaintedPartIsNotAPane(t *testing.T) {
	worn, err := gaugeWorn(gaugeTestBase(), gaugeSolid{path: "case",
		role: "bezel"}, nil, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatal(err)
	}
	if worn.Name == "float glass" || worn.Pane {
		t.Errorf("a painted case wears %q, pane %v", worn.Name, worn.Pane)
	}
}

// TestATurnSweepsTheBoxToTheCircleOfItsFurthestCorner
//
//	tests: valueSwept
//	behaviour: a turn widens the box in x and y to the circle of the furthest corner
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_turn_sweeps_the_box_to_the_circle_of_its_furthest_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnSweepsTheBoxToTheCircleOfItsFurthestCorner(t *testing.T) {
	// x from -1 to 3 mm and y from -4 to 2 mm: the furthest corner in x
	// and y is (3, -4), 5 mm from the axis (a 3-4-5 triangle). The box
	// becomes -5 to 5 mm in x and y; z is as it was.
	box := gaugeTestBox(-.001, -.004, .001, .003, .002, .002)
	got := valueSwept(box, valued.Turn{Scale: gaugeTestDial(),
		Of: reading.Const(0)})
	gaugeTestSameBox(t, "turned box", got,
		gaugeTestBox(-.005, -.005, .001, .005, .005, .002))
}

// TestATurnLeavesTheBoxsDepthAlone
//
//	tests: valueSwept
//	behaviour: a turn about z leaves the z extent and reaches no further than the tip
//	anti-test of: TestATurnSweepsTheBoxToTheCircleOfItsFurthestCorner
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_turn_leaves_the_boxs_depth_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnLeavesTheBoxsDepthAlone(t *testing.T) {
	// A hand 2 mm wide and 30 mm long: the circle's radius is
	// sqrt(1 + 900) = 30.0166 mm, and z is as it was.
	box := gaugeTestBox(-.001, 0, -.0004, .001, .030, .0004)
	got := valueSwept(box, valued.Turn{Scale: gaugeTestDial(),
		Of: reading.Const(0)})
	reach := math.Sqrt(.001*.001 + .030*.030)
	gaugeTestSameBox(t, "turned hand", got,
		gaugeTestBox(-reach, -reach, -.0004, reach, reach, .0004))
}

// TestARollAndAFlapSweepTheBoxAboutXToTheCircleOfTheirFurthestCorner
//
//	tests: valueSwept
//	behaviour: a roll and a flap widen the box in y and z to the circle of the furthest corner
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_roll_and_a_flap_sweep_the_box_about_x_to_the_circle_of_their_furthest_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollAndAFlapSweepTheBoxAboutXToTheCircleOfTheirFurthestCorner(
	t *testing.T) {
	// y from -3 to 1 mm and z from -4 to 2 mm: the furthest corner in y
	// and z is (-3, -4), 5 mm from the axis. y and z become -5 to 5 mm;
	// x is as it was.
	box := gaugeTestBox(-.002, -.003, -.004, .002, .001, .002)
	want := gaugeTestBox(-.002, -.005, -.005, .002, .005, .005)
	roll := valued.Roll{Of: reading.Const(0), Step: 1, Faces: 10}
	flap := valued.Flap{Of: reading.Const(0), Faces: 4}
	gaugeTestSameBox(t, "rolled box", valueSwept(box, roll), want)
	gaugeTestSameBox(t, "flapped box", valueSwept(box, flap), want)
}

// TestARollLeavesTheBoxsWidthAlone
//
//	tests: valueSwept
//	behaviour: a roll about x leaves the x extent as it was whatever the box's offset
//	anti-test of: TestARollAndAFlapSweepTheBoxAboutXToTheCircleOfTheirFurthestCorner
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_roll_leaves_the_boxs_width_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollLeavesTheBoxsWidthAlone(t *testing.T) {
	// A box far along x, 10 to 14 mm, is still 10 to 14 mm after a roll;
	// only y and z change: both are within 3 mm of the axis, so the
	// circle is 3 x sqrt(2) = 4.2426 mm.
	box := gaugeTestBox(.010, -.003, -.003, .014, .003, .003)
	reach := 3 * math.Sqrt2 / 1000
	got := valueSwept(box, valued.Roll{Of: reading.Const(0), Step: 1})
	gaugeTestSameBox(t, "rolled box", got,
		gaugeTestBox(.010, -reach, -reach, .014, reach, reach))
}

// TestASlideLengthensTheBoxAlongYFromTheLeastToTheMostOfItsPlaces
//
//	tests: valueSwept
//	behaviour: a slide stretches the box in y by its scale's least and most places
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_slide_lengthens_the_box_along_y_from_the_least_to_the_most_of_its_places
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideLengthensTheBoxAlongYFromTheLeastToTheMostOfItsPlaces(
	t *testing.T) {
	// The scale runs from value 0, at -5 mm, to value 10, at -5 + 25 =
	// 20 mm. The box spans y from -2 to 3 mm: its least y moves down by
	// 5 mm to -7 mm and its most up by 20 mm to 23 mm.
	slide := valued.Slide{Scale: scale.Scale{Least: 0, Most: 10,
		Start: -5, Travel: 25}, Of: reading.Const(0)}
	box := gaugeTestBox(-.001, -.002, -.0005, .001, .003, .0005)
	gaugeTestSameBox(t, "slid box", valueSwept(box, slide),
		gaugeTestBox(-.001, -.007, -.0005, .001, .023, .0005))
}

// TestASlideLeavesTheBoxsWidthAndDepthAlone
//
//	tests: valueSwept
//	behaviour: a slide changes y only: x and z stay as they were
//	anti-test of: TestASlideLengthensTheBoxAlongYFromTheLeastToTheMostOfItsPlaces
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_slide_leaves_the_boxs_width_and_depth_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideLeavesTheBoxsWidthAndDepthAlone(t *testing.T) {
	slide := valued.Slide{Scale: scale.Scale{Least: 0, Most: 10,
		Start: -5, Travel: 25}, Of: reading.Const(0)}
	box := gaugeTestBox(.004, -.002, .006, .009, .003, .008)
	got := valueSwept(box, slide)
	gaugeTestNear(t, "min x", got.Min.X, .004)
	gaugeTestNear(t, "max x", got.Max.X, .009)
	gaugeTestNear(t, "min z", got.Min.Z, .006)
	gaugeTestNear(t, "max z", got.Max.Z, .008)
}

// TestABallSweepsTheBoxToTheCubeHoldingTheSphereOfItsFurthestCorner
//
//	tests: valueSwept
//	behaviour: a ball makes the box a cube about the origin out to its furthest corner
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_ball_sweeps_the_box_to_the_cube_holding_the_sphere_of_its_furthest_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallSweepsTheBoxToTheCubeHoldingTheSphereOfItsFurthestCorner(
	t *testing.T) {
	// x from -1 to 2, y from -2 to 3, z from 1 to 6 mm: the furthest
	// corner is (2, 3, 6), sqrt(4 + 9 + 36) = 7 mm from the origin. The
	// sphere of 7 mm is in the cube from -7 to 7 mm on each side.
	box := gaugeTestBox(-.001, -.002, .001, .002, .003, .006)
	got := valueSwept(box, valued.Ball{Of: reading.Posed{}})
	gaugeTestSameBox(t, "ball box", got,
		gaugeTestBox(-.007, -.007, -.007, .007, .007, .007))
}

// TestABallSweepsABoxOnOneSideOfTheOriginToACubeAboutIt
//
//	tests: valueSwept
//	behaviour: a box wholly on the positive side becomes a cube reaching the negative side too
//	anti-test of: TestABallSweepsTheBoxToTheCubeHoldingTheSphereOfItsFurthestCorner
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_ball_sweeps_a_box_on_one_side_of_the_origin_to_a_cube_about_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallSweepsABoxOnOneSideOfTheOriginToACubeAboutIt(t *testing.T) {
	// The box is 2 to 3 mm in x, y and z: the furthest corner (3, 3, 3)
	// is 3 sqrt(3) = 5.196 mm away, and the cube is -5.196 to 5.196 mm.
	reach := 3 * math.Sqrt(3) / 1000
	box := gaugeTestBox(.002, .002, .002, .003, .003, .003)
	got := valueSwept(box, valued.Ball{Of: reading.Posed{}})
	gaugeTestSameBox(t, "ball box", got,
		gaugeTestBox(-reach, -reach, -reach, reach, reach, reach))
}

// TestAMotionThatIsNoneOfThePackageJointsLeavesTheBoxAsItIs
//
//	tests: valueSwept
//	behaviour: a motion that is not one of the five joints, or none, leaves the box unchanged
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_motion_that_is_none_of_the_package_joints_leaves_the_box_as_it_is
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMotionThatIsNoneOfThePackageJointsLeavesTheBoxAsItIs(
	t *testing.T) {
	box := gaugeTestBox(-.001, -.002, .001, .002, .003, .006)
	gaugeTestSameBox(t, "box moved by something else",
		valueSwept(box, gaugeTestStill{}), box)
	gaugeTestSameBox(t, "box moved by nothing", valueSwept(box, nil), box)
}

// TestEveryOneOfThePackageJointsChangesTheBox
//
//	tests: valueSwept
//	behaviour: a turn, slide, roll, flap and ball each change a box that a still motion leaves
//	anti-test of: TestAMotionThatIsNoneOfThePackageJointsLeavesTheBoxAsItIs
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.every_one_of_the_package_joints_changes_the_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryOneOfThePackageJointsChangesTheBox(t *testing.T) {
	box := gaugeTestBox(-.001, -.002, .001, .002, .003, .006)
	still := valueSwept(box, gaugeTestStill{})
	slide := valued.Slide{Scale: scale.Scale{Least: 0, Most: 10,
		Start: -5, Travel: 25}, Of: reading.Const(0)}
	for name, motion := range map[string]thing.Motion{
		"turn":  valued.Turn{Scale: gaugeTestDial(), Of: reading.Const(0)},
		"slide": slide,
		"roll":  valued.Roll{Of: reading.Const(0), Step: 1},
		"flap":  valued.Flap{Of: reading.Const(0), Faces: 4},
		"ball":  valued.Ball{Of: reading.Posed{}},
	} {
		if got := valueSwept(box, motion); got == still {
			t.Errorf("a %s left the box as it was: %v", name, got)
		}
	}
}

// gaugeTestWantPaths is the base instrument's solids, in order.
var gaugeTestWantPaths = []string{"case", "face", "needle/hand",
	"needle/tail", "needle/hub", "bezel", "glass"}

// TestAViewHasAPartForEachSolidAndOnlyTheNeedleMoves
//
//	tests: gaugeView
//	behaviour: the view's parts are the laid-out paths, each worn but the glass, and the needle's animated
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_view_has_a_part_for_each_solid_and_only_the_needle_moves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAViewHasAPartForEachSolidAndOnlyTheNeedleMoves(t *testing.T) {
	view, err := gaugeView(gaugeTestBase(), gaugeTestBound(),
		gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	if view.name != gaugeTestName {
		t.Errorf("view name = %q, want %q", view.name, gaugeTestName)
	}
	var paths []string
	for _, part := range view.parts {
		paths = append(paths, part.path)
		moves := strings.HasPrefix(part.path, "needle")
		if part.animated != moves {
			t.Errorf("%s animated = %v, want %v", part.path,
				part.animated, moves)
		}
		// The glass wears no material of its own: its finish is the
		// mechanism's float glass.
		glass := part.path == "glass"
		if (part.worn == nil) != glass || part.motion == nil {
			t.Errorf("%s has worn %v, motion %v", part.path, part.worn,
				part.motion)
		}
	}
	if !slices.Equal(paths, gaugeTestWantPaths) {
		t.Errorf("paths = %v, want %v", paths, gaugeTestWantPaths)
	}
	for _, part := range view.parts {
		switch part.path {
		case "case":
			if !gaugeTestLike(part.worn.Colour, gaugeTestSteadily["bezel"]) {
				t.Errorf("case wears %v, want the bezel colour", part.worn.Colour)
			}
		case "needle/hand":
			if !gaugeTestLike(part.worn.Colour, gaugeTestSteadily["needle"]) {
				t.Errorf("hand wears %v, want the needle colour", part.worn.Colour)
			}
		}
	}
}

// TestAViewOfAnInstrumentWithNoMovingPartHasNoAnimatedPart
//
//	tests: gaugeView
//	behaviour: with no needle, card, tape, drum, cell or horizon nothing in the view is animated
//	anti-test of: TestAViewHasAPartForEachSolidAndOnlyTheNeedleMoves
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_view_of_an_instrument_with_no_moving_part_has_no_animated_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAViewOfAnInstrumentWithNoMovingPartHasNoAnimatedPart(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles = nil
	})
	view, err := gaugeView(made, gaugeTestBound(), gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	for _, part := range view.parts {
		if part.animated {
			t.Errorf("%s is animated", part.path)
		}
	}
	if len(view.parts) != 4 {
		t.Errorf("parts = %d, want case, face, bezel and glass", len(view.parts))
	}
}

// TestANeedlesPartPointsWhereItsScalePutsTheSignalAtTheTime
//
//	tests: gaugeView
//	behaviour: at full scale the hand points 135 degrees clockwise from up, about the pivot
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needles_part_points_where_its_scale_puts_the_signal_at_the_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesPartPointsWhereItsScalePutsTheSignalAtTheTime(
	t *testing.T) {
	view, err := gaugeView(gaugeTestBase(), gaugeTestBound(),
		gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	var hand mechanismPart
	for _, part := range view.parts {
		if part.path == "needle/hand" {
			hand = part
		}
	}
	// The ramp reaches 100 after a second: the scale puts that 135
	// degrees clockwise from up. Up turned 135 degrees clockwise is
	// (sin 135, cos 135) = (0.7071, -0.7071), to the lower right. The
	// part's own origin stays at the pivot, 2.4 mm forward.
	pose := hand.motion.At(time.Second)
	gaugeTestAt(t, "hand origin", pose.Origin, 0, 0, 0.0024)
	gaugeTestAt(t, "hand direction at a second",
		pose.Orientation.Out(maths.YAxis), math.Sqrt2/2, -math.Sqrt2/2, 0)
}

// TestANeedlesPartPointsLowerLeftAtTheStartOfTheScale
//
//	tests: gaugeView
//	behaviour: at the start of the scale the hand points 135 degrees anticlockwise from up
//	anti-test of: TestANeedlesPartPointsWhereItsScalePutsTheSignalAtTheTime
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_needles_part_points_lower_left_at_the_start_of_the_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesPartPointsLowerLeftAtTheStartOfTheScale(t *testing.T) {
	view, err := gaugeView(gaugeTestBase(), gaugeTestBound(),
		gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	var hand mechanismPart
	var shell mechanismPart
	for _, part := range view.parts {
		switch part.path {
		case "needle/hand":
			hand = part
		case "case":
			shell = part
		}
	}
	// At time nought the ramp is nought: the scale puts that 135
	// degrees anticlockwise from up, at (-sin 135, cos 135) = (-0.7071,
	// -0.7071), to the lower left.
	gaugeTestAt(t, "hand direction at nought",
		hand.motion.At(0).Orientation.Out(maths.YAxis),
		-math.Sqrt2/2, -math.Sqrt2/2, 0)
	// The case does not move: its middle is 15 mm back at every time.
	for _, at := range []time.Duration{0, time.Second} {
		gaugeTestAt(t, "case origin", shell.motion.At(at).Origin, 0, 0, -0.015)
	}
}

// TestTheBoundsHoldTheCaseAndTheGlass
//
//	tests: gaugeView
//	behaviour: the bounds run from the case's back to the glass's top and the case's sides
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_bounds_hold_the_case_and_the_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheBoundsHoldTheCaseAndTheGlass(t *testing.T) {
	view, err := gaugeView(gaugeTestBase(), gaugeTestBound(),
		gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	// The case is 40 mm in radius and reaches 30 mm back; the glass and
	// the bezel reach 6.8 mm forward. The needle's circle, 30.0 mm, is
	// inside.
	gaugeTestSameBox(t, "bounds", view.bounds,
		gaugeTestBox(-.040, -.040, -.030, .040, .040, .0068))
	for _, part := range view.parts {
		swept := part.swept()
		if swept.Min.X < view.bounds.Min.X-gaugeTestTol ||
			swept.Min.Y < view.bounds.Min.Y-gaugeTestTol ||
			swept.Min.Z < view.bounds.Min.Z-gaugeTestTol ||
			swept.Max.X > view.bounds.Max.X+gaugeTestTol ||
			swept.Max.Y > view.bounds.Max.Y+gaugeTestTol ||
			swept.Max.Z > view.bounds.Max.Z+gaugeTestTol {
			t.Errorf("%s sweeps %v, outside the bounds %v",
				part.path, swept, view.bounds)
		}
	}
}

// TestTheBoundsOfAnInstrumentWithNoGlassOrBezelEndAtTheNeedle
//
//	tests: gaugeView
//	behaviour: with no glass and no bezel the bounds end at the needle's top, 2.8 mm forward
//	anti-test of: TestTheBoundsHoldTheCaseAndTheGlass
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.the_bounds_of_an_instrument_with_no_glass_or_bezel_end_at_the_needle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheBoundsOfAnInstrumentWithNoGlassOrBezelEndAtTheNeedle(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Glass = false
		made.Case.Bezel = 0
	})
	view, err := gaugeView(made, gaugeTestBound(), gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	// The needle's underside is 2.0 mm and it is 0.8 mm thick: 2.8 mm.
	gaugeTestSameBox(t, "bounds", view.bounds,
		gaugeTestBox(-.040, -.040, -.030, .040, .040, .0028))
}

// TestInstrumentKindRefusesANameThatIsNotAGadgetName
//
//	tests: InstrumentKind
//	behaviour: a name with a capital and a space is refused
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_refuses_a_name_that_is_not_a_gadget_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindRefusesANameThatIsNotAGadgetName(t *testing.T) {
	made := gaugeTestBase()
	made.Name = "Tach 1"
	if _, _, err := InstrumentKind(made, gaugeTestBound()); err == nil {
		t.Error(`the name "Tach 1" was accepted`)
	}
}

// TestInstrumentKindAcceptsALowerCaseHyphenatedName
//
//	tests: InstrumentKind
//	behaviour: the name tach-1 is accepted and is the kind's name
//	anti-test of: TestInstrumentKindRefusesANameThatIsNotAGadgetName
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_accepts_a_lower_case_hyphenated_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindAcceptsALowerCaseHyphenatedName(t *testing.T) {
	row, _, err := InstrumentKind(gaugeTestBase(), gaugeTestBound())
	if err != nil {
		t.Fatalf("InstrumentKind: %v", err)
	}
	if row.name != gaugeTestName {
		t.Errorf("kind name = %q, want %q", row.name, gaugeTestName)
	}
}

// TestInstrumentKindRefusesAnInstrumentThatDoesNotValidate
//
//	tests: InstrumentKind
//	behaviour: an instrument whose case has no depth is refused
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_refuses_an_instrument_that_does_not_validate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindRefusesAnInstrumentThatDoesNotValidate(
	t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Depth = 0
	})
	if _, _, err := InstrumentKind(made, gaugeTestBound()); err == nil {
		t.Error("an instrument with a case of no depth was accepted")
	}
}

// TestInstrumentKindAcceptsAnInstrumentThatValidates
//
//	tests: InstrumentKind
//	behaviour: the same instrument with a case of depth 30 mm is accepted
//	anti-test of: TestInstrumentKindRefusesAnInstrumentThatDoesNotValidate
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_accepts_an_instrument_that_validates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindAcceptsAnInstrumentThatValidates(t *testing.T) {
	if err := gaugeTestBase().Validate(); err != nil {
		t.Fatalf("the fixture does not validate: %v", err)
	}
	if _, _, err := InstrumentKind(gaugeTestBase(),
		gaugeTestBound()); err != nil {
		t.Errorf("InstrumentKind: %v", err)
	}
}

// TestInstrumentKindRefusesASignalThatIsNotBound
//
//	tests: InstrumentKind
//	behaviour: a needle reading a signal that is not bound is refused
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_refuses_a_signal_that_is_not_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindRefusesASignalThatIsNotBound(t *testing.T) {
	unbound := cluster.Bound{Signals: map[string]reading.Signal{}}
	if _, _, err := InstrumentKind(gaugeTestBase(), unbound); err == nil {
		t.Error("an unbound signal was accepted")
	}
}

// TestInstrumentKindAcceptsASignalThatIsBound
//
//	tests: InstrumentKind
//	behaviour: the same needle reading a bound signal is accepted
//	anti-test of: TestInstrumentKindRefusesASignalThatIsNotBound
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_accepts_a_signal_that_is_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindAcceptsASignalThatIsBound(t *testing.T) {
	bound := cluster.Bound{Signals: map[string]reading.Signal{
		gaugeTestSignal: reading.Const(50)}}
	if _, _, err := InstrumentKind(gaugeTestBase(), bound); err != nil {
		t.Errorf("InstrumentKind: %v", err)
	}
}

// TestInstrumentKindGivesTheBoxTheInstrumentSweepsAndAnAssemblyThatOpens
//
//	tests: InstrumentKind, GadgetAssemblyProvider, mechanismView.PoseAt
//	behaviour: the kind opens as an assembly whose box and posed parts are the instrument's own
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.instrument_kind_gives_the_box_the_instrument_sweeps_and_an_assembly_that_opens
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentKindGivesTheBoxTheInstrumentSweepsAndAnAssemblyThatOpens(
	t *testing.T) {
	row, box, err := InstrumentKind(gaugeTestBase(), gaugeTestBound())
	if err != nil {
		t.Fatalf("InstrumentKind: %v", err)
	}
	// As the view's bounds: the case, 40 mm round and 30 mm deep, to the
	// glass's top, 6.8 mm forward.
	want := gaugeTestBox(-.040, -.040, -.030, .040, .040, .0068)
	gaugeTestSameBox(t, "kind box", box, want)
	provider, err := GadgetAssemblyProvider(row)
	if err != nil {
		t.Fatalf("GadgetAssemblyProvider: %v", err)
	}
	posed, err := provider.PoseAt(time.Second)
	if err != nil {
		t.Fatalf("PoseAt: %v", err)
	}
	var paths []string
	for _, part := range posed.Parts {
		paths = append(paths, part.MeshID)
		if part.MeshID == "needle/hand" {
			gaugeTestAt(t, "hand direction",
				part.Pose.Orientation.Out(maths.YAxis),
				math.Sqrt2/2, -math.Sqrt2/2, 0)
		}
	}
	if !slices.Equal(paths, gaugeTestWantPaths) {
		t.Errorf("posed parts = %v, want %v", paths, gaugeTestWantPaths)
	}
	found, err := provider.MountsAndBounds(0, time.Second)
	if err != nil {
		t.Fatalf("MountsAndBounds: %v", err)
	}
	gaugeTestSameBox(t, "provider bounds", found.Bounds, want)
}

// TestAKindThatIsNotAnAssemblyDoesNotOpen
//
//	tests: GadgetAssemblyProvider
//	behaviour: a kind that was not made as a gadget assembly is refused by the provider
//	anti-test of: TestInstrumentKindGivesTheBoxTheInstrumentSweepsAndAnAssemblyThatOpens
//	added: 2026-12-14
//
//	ft:id=manufacture.gauge.a_kind_that_is_not_an_assembly_does_not_open
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAKindThatIsNotAnAssemblyDoesNotOpen(t *testing.T) {
	if _, err := GadgetAssemblyProvider(Kind{name: "plain"}); err == nil {
		t.Error("a kind with no assembly was opened")
	}
}

// gaugeTestLike is whether two lights are the same to within the
// tolerance in every colour.
func gaugeTestLike(got, want maths.Light) bool {
	return math.Abs(got.R-want.R) <= gaugeTestTol &&
		math.Abs(got.G-want.G) <= gaugeTestTol &&
		math.Abs(got.B-want.B) <= gaugeTestTol
}

// gaugeTestBroken is an outliner that cannot letter anything: every
// call is refused.
type gaugeTestBroken struct{}

// Outline is an error, whatever the words.
func (gaugeTestBroken) Outline(string, string, float64) ([][]artwork.Point,
	error) {
	return nil, errors.New("this outliner letters nothing")
}

// gaugeTestInset is the base gauge with a smaller round gauge set in it,
// named "small", of radius 10, with one counter named "ctr" of one drum
// of the faces given, a window 3 mm wide and 4 tall. It has no scheme of
// its own unless one is given.
func gaugeTestInset(faces int, own cluster.Scheme) cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		inner := cluster.Instrument{Name: "small", Scheme: own,
			Case: cluster.Case{Radius: gaugeTestSmallRadius, Depth: 8},
			Counters: []cluster.Counter{{ID: "ctr", Signal: "odo",
				Step: 1, Drums: 1, Faces: faces,
				At:   artwork.Point{X: 0, Y: -5},
				Wide: 3, Tall: 4}}}
		made.Insets = []cluster.Inset{{
			At: artwork.Point{X: -22, Y: -12}, Of: inner}}
	})
}

// TestAPartWithNoJointAmongTheMoversIsRefused
//
//	tests: gaugeLayout
//	behaviour: a needle whose joint is not among the movers cannot be laid out
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_part_with_no_joint_among_the_movers_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartWithNoJointAmongTheMoversIsRefused(t *testing.T) {
	_, err := gaugeLayout(gaugeTestBase(), map[string]cluster.Mover{}, 0)
	if err == nil {
		t.Error("a needle with no joint among the movers was laid out")
	}
}

// TestAPartWithItsJointAmongTheMoversIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: the same needle with its joint among the movers is laid out
//	anti-test of: TestAPartWithNoJointAmongTheMoversIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_part_with_its_joint_among_the_movers_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartWithItsJointAmongTheMoversIsLaidOut(t *testing.T) {
	made := gaugeTestBase()
	if _, err := gaugeLayout(made, gaugeTestMovers(t, made), 0); err != nil {
		t.Errorf("gaugeLayout: %v", err)
	}
}

// TestANeedleTooThinToBeASolidIsRefused
//
//	tests: gaugeLayout
//	behaviour: a needle 0.005 mm wide is refused, its blade below the least a solid may be
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_needle_too_thin_to_be_a_solid_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleTooThinToBeASolidIsRefused(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		// 0.005 mm is 5e-6 m, under the 1e-5 m (0.01 mm) that a box
		// or a blade may be across.
		made.Needles[0].Width = 0.005
	})
	if _, err := gaugeLayout(made, gaugeTestMovers(t, made), 0); err == nil {
		t.Error("a needle 0.005 mm wide was laid out")
	}
}

// TestANeedleJustWideEnoughToBeASolidIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a needle 0.02 mm wide is laid out, its blade above the least a solid may be
//	anti-test of: TestANeedleTooThinToBeASolidIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_needle_just_wide_enough_to_be_a_solid_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleJustWideEnoughToBeASolidIsLaidOut(t *testing.T) {
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		// 0.02 mm is 2e-5 m, over the 1e-5 m least.
		made.Needles[0].Width = 0.02
	})
	if _, err := gaugeLayout(made, gaugeTestMovers(t, made), 0); err != nil {
		t.Errorf("gaugeLayout: %v", err)
	}
}

// TestAnInsetWithADrumOfThreeFacesIsRefused
//
//	tests: gaugeLayout
//	behaviour: a fault inside an inset is a fault of the instrument it is set in
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_drum_of_three_faces_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithADrumOfThreeFacesIsRefused(t *testing.T) {
	// Three faces of a 4 mm window: radius 12 / (2 pi) = 1.91 mm, under
	// half the window, 2 mm.
	made := gaugeTestInset(3, cluster.Scheme{})
	if _, err := gaugeLayout(made, gaugeTestMovers(t, made), 0); err == nil {
		t.Error("an inset with a drum of three faces was laid out")
	}
}

// TestAnInsetWithADrumOfFourFacesIsLaidOutUnderItsName
//
//	tests: gaugeLayout
//	behaviour: the same inset with four faces is laid out, its drum under the inset's name
//	anti-test of: TestAnInsetWithADrumOfThreeFacesIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_drum_of_four_faces_is_laid_out_under_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithADrumOfFourFacesIsLaidOutUnderItsName(t *testing.T) {
	// Four faces of a 4 mm window: radius 16 / (2 pi) = 2.55 mm, over 2.
	made := gaugeTestInset(4, cluster.Scheme{})
	solids := gaugeTestLay(t, made)
	gaugeTestNear(t, "drum radius",
		gaugeTestFind(t, solids, "small/ctr/0").solid.Radius, 0.0025464791)
}

// TestAnInsetsSolidsWearTheOuterSchemeWhenItHasNone
//
//	tests: gaugeWorn
//	behaviour: an inset with no scheme of its own wears the outer scheme's colours and prints
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_insets_solids_wear_the_outer_scheme_when_it_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsSolidsWearTheOuterSchemeWhenItHasNone(t *testing.T) {
	made := gaugeTestInset(4, cluster.Scheme{})
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	shared := map[string]*thing.Material{}
	// The inset's drum is in the face role, red in the outer scheme.
	drum, err := gaugeWorn(made, gaugeTestFind(t, solids, "small/ctr/0"),
		movers, gaugeTestOutliner{}, shared)
	if err != nil {
		t.Fatalf("gaugeWorn: %v", err)
	}
	if !gaugeTestLike(drum.Colour, maths.RGB(1, 0, 0)) || drum.Texture == nil {
		t.Errorf("inset drum wears %v texture %v, want red and a print",
			drum.Colour, drum.Texture)
	}
}

// TestAnInsetsSolidsWearItsOwnSchemeWhenItHasOne
//
//	tests: gaugeWorn
//	behaviour: an inset with a scheme of its own wears that scheme's colours
//	anti-test of: TestAnInsetsSolidsWearTheOuterSchemeWhenItHasNone
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_insets_solids_wear_its_own_scheme_when_it_has_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsSolidsWearItsOwnSchemeWhenItHasOne(t *testing.T) {
	own := cluster.Scheme{Name: "own", Roles: map[string]string{
		"face": "#00ff00", "ink": "#ffffff"}}
	made := gaugeTestInset(4, own)
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	drum, err := gaugeWorn(made, gaugeTestFind(t, solids, "small/ctr/0"),
		movers, gaugeTestOutliner{}, map[string]*thing.Material{})
	if err != nil {
		t.Fatalf("gaugeWorn: %v", err)
	}
	if !gaugeTestLike(drum.Colour, maths.RGB(0, 1, 0)) {
		t.Errorf("inset drum wears %v, want green", drum.Colour)
	}
}

// TestAPrintWhoseSourceTheInstrumentLacksIsRefused
//
//	tests: gaugeWorn
//	behaviour: a print drawn from a part, a mover or a way that is not there is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_print_whose_source_the_instrument_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPrintWhoseSourceTheInstrumentLacksIsRefused(t *testing.T) {
	made := gaugeTestFull()
	movers := gaugeTestMovers(t, made)
	wrong := maps.Clone(movers)
	wrong["board/0"] = gaugeTestStill{}
	tubed := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{{ID: "tubed", Wide: 10, Tall: 6,
			Tube: gaugeTestTube()}}
	})
	for name, bad := range map[string]struct {
		made   cluster.Instrument
		movers map[string]cluster.Mover
		part   gaugeSolid
	}{
		"no such counter": {made, movers,
			gaugeSolid{role: "face", print: printDrum, source: "none"}},
		"no such horizon": {made, movers,
			gaugeSolid{role: "face", print: printBall, source: "none"}},
		"no such board": {made, movers,
			gaugeSolid{role: "face", print: printUpper, source: "none"}},
		"no such readout": {made, movers,
			gaugeSolid{role: "face", print: printPanel, source: "none"}},
		"a cell that is not on a flap": {made, wrong,
			gaugeSolid{role: "face", print: printLeaf, source: "board"}},
		"a panel print of a tube": {tubed, movers,
			gaugeSolid{role: "face", print: printPanel, source: "tubed"}},
		"a tube print of a panel": {made, movers,
			gaugeSolid{role: "face", print: printTube, source: "readout"}},
		"a way there is not": {made, movers,
			gaugeSolid{role: "face", print: printsCount}},
	} {
		worn, err := gaugeWorn(bad.made, bad.part, bad.movers,
			gaugeTestOutliner{}, map[string]*thing.Material{})
		if err == nil || worn != nil {
			t.Errorf("%s: gaugeWorn gave %v and %v, want an error only",
				name, worn, err)
		}
	}
}

// TestEveryPrintedKindOfSolidWearsATextureFromItsSource
//
//	tests: gaugeWorn
//	behaviour: a card, drum, ball and each solid of a cell wear a texture from their sources
//	anti-test of: TestAPrintWhoseSourceTheInstrumentLacksIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.every_printed_kind_of_solid_wears_a_texture_from_its_source
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryPrintedKindOfSolidWearsATextureFromItsSource(t *testing.T) {
	made := gaugeTestFull()
	movers := gaugeTestMovers(t, made)
	for name, part := range map[string]gaugeSolid{
		"card": {role: "face", print: printFlat, source: "card"},
		"drum": {role: "face", print: printDrum, source: "odo"},
		"ball": {role: "ground", print: printBall, source: "horizon"},
		"upper": {role: "face", print: printUpper, source: "board",
			place: 1},
		"lower": {role: "face", print: printLower, source: "board",
			place: 2},
		"leaf": {role: "face", print: printLeaf, source: "board"},
	} {
		worn, err := gaugeWorn(made, part, movers, gaugeTestOutliner{},
			map[string]*thing.Material{})
		if err != nil {
			t.Errorf("%s: %v", name, err)
		} else if worn.Texture == nil {
			t.Errorf("%s wears no texture", name)
		}
	}
}

// TestAViewIsRefusedWhenAPartCannotBeLaidOutOrLettered
//
//	tests: gaugeView
//	behaviour: a view is refused for a drum of three faces, and for an outliner that fails
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_view_is_refused_when_a_part_cannot_be_laid_out_or_lettered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAViewIsRefusedWhenAPartCannotBeLaidOutOrLettered(t *testing.T) {
	threes := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Counters = []cluster.Counter{gaugeTestCounter(1, 3)}
	})
	if _, err := gaugeView(threes, gaugeTestBound(),
		gaugeTestOutliner{}); err == nil {
		t.Error("a view of a drum of three faces was made")
	}
	if _, err := gaugeView(gaugeTestBase(), gaugeTestBound(),
		gaugeTestBroken{}); err == nil {
		t.Error("a view was made with an outliner that cannot letter")
	}
}

// TestAViewIsMadeWhenEveryPartCanBeLaidOutAndLettered
//
//	tests: gaugeView
//	behaviour: a view with a drum of four faces and a working outliner has the drum as a part
//	anti-test of: TestAViewIsRefusedWhenAPartCannotBeLaidOutOrLettered
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_view_is_made_when_every_part_can_be_laid_out_and_lettered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAViewIsMadeWhenEveryPartCanBeLaidOutAndLettered(t *testing.T) {
	fours := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Counters = []cluster.Counter{gaugeTestCounter(1, 4)}
	})
	view, err := gaugeView(fours, gaugeTestBound(), gaugeTestOutliner{})
	if err != nil {
		t.Fatalf("gaugeView: %v", err)
	}
	found := false
	for _, part := range view.parts {
		found = found || (part.path == "odo/0" && part.animated)
	}
	if !found {
		t.Error("the drum is not an animated part of the view")
	}
}

// gaugeTestDressRefused is the error a dress that fails gives. It is
// plain text, picked by the cluster work, 2026-12-15, so that the test
// can know it again.
const gaugeTestDressRefused = "this dress is refused"

// TestAGlassThatCannotBeDressedIsRefused
//
//	tests: gaugeGlassWorn
//	behaviour: a dress that fails gives its error and no material
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_glass_that_cannot_be_dressed_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGlassThatCannotBeDressedIsRefused(t *testing.T) {
	worn, err := gaugeGlassWorn(func(looks) error {
		return errors.New(gaugeTestDressRefused)
	})
	if err == nil || err.Error() != gaugeTestDressRefused {
		t.Errorf("gaugeGlassWorn error = %v, want %q", err,
			gaugeTestDressRefused)
	}
	if worn != nil {
		t.Errorf("gaugeGlassWorn gave %v with its error", worn)
	}
}

// TestAGlassDressedByTheMechanismIsFloatGlass
//
//	tests: gaugeGlassWorn
//	behaviour: the mechanism's own dress gives a pane of float glass and no error
//	anti-test of: TestAGlassThatCannotBeDressedIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_glass_dressed_by_the_mechanism_is_float_glass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGlassDressedByTheMechanismIsFloatGlass(t *testing.T) {
	worn, err := gaugeGlassWorn(dressGlass)
	if err != nil {
		t.Fatalf("gaugeGlassWorn: %v", err)
	}
	if worn == nil || worn.Name != "float glass" || !worn.Pane {
		t.Errorf("glass is %+v, want a pane named float glass", worn)
	}
}

// TestAHorizonWhoseSkyIsInARoleTheSchemeLacksIsRefused
//
//	tests: gaugeBallPrint
//	behaviour: a horizon naming a sky role that the scheme does not have is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_horizon_whose_sky_is_in_a_role_the_scheme_lacks_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWhoseSkyIsInARoleTheSchemeLacksIsRefused(t *testing.T) {
	// "nowhere" is a role picked by the cluster work, 2026-12-15, that
	// gaugeTestScheme does not have.
	horizon := cluster.Horizon{ID: "horizon", Radius: 6, Sky: "nowhere"}
	printed, err := gaugeBallPrint(gaugeTestBase(), horizon)
	if err == nil {
		t.Error("a horizon with a sky of no role was printed")
	}
	if printed != (printedBall{}) {
		t.Errorf("gaugeBallPrint gave %+v with its error", printed)
	}
}

// TestAHorizonWhoseRolesTheSchemeHasIsPrintedInTheirLights
//
//	tests: gaugeBallPrint
//	behaviour: a horizon naming a sky role the scheme has is printed in its light at its radius
//	anti-test of: TestAHorizonWhoseSkyIsInARoleTheSchemeLacksIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_horizon_whose_roles_the_scheme_has_is_printed_in_their_lights
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWhoseRolesTheSchemeHasIsPrintedInTheirLights(
	t *testing.T) {
	// The sky is the role "bezel", picked by the cluster work,
	// 2026-12-15: gaugeTestScheme gives it #0000ff, which is blue one
	// and red and green nought in linear light. The ball's radius is 6
	// mm, which is 0.006 m.
	horizon := cluster.Horizon{ID: "horizon", Radius: 6, Sky: "bezel"}
	printed, err := gaugeBallPrint(gaugeTestBase(), horizon)
	if err != nil {
		t.Fatalf("gaugeBallPrint: %v", err)
	}
	if !gaugeTestLike(printed.sky, maths.RGB(0, 0, 1)) {
		t.Errorf("sky = %v, want blue", printed.sky)
	}
	gaugeTestNear(t, "radius", printed.radius, 0.006)
}

// The numbers the forward ball tests share, each picked by the cockpit
// work, 2026-12-15, unless it says it is defined.
const (
	// gaugeTestBig is the radius of a ball whose cap rises above the
	// first hand. Picked: 20 mm, whose default window of 12 mm gives a
	// cap 20 - sqrt(400 - 144) = 20 - 16 = 4 mm proud.
	gaugeTestBig = 20.0
	// gaugeTestBigProud is how far that ball stands proud. Worked by
	// hand: see gaugeTestBig.
	gaugeTestBigProud = 4.0
	// gaugeTestDeepCase is a case deep enough for the ball of 20 mm.
	// Picked: 60 mm, over its well of 36.4 mm plus the floor of 1 mm.
	gaugeTestDeepCase = 60.0
	// gaugeTestWindow is a Window given to a ball of 6 mm. Picked: 4
	// mm, unlike the 3.6 mm the ball would have by default.
	gaugeTestWindow = 4.0
	// gaugeTestWindowProud is how far that ball stands proud. Worked by
	// hand: 6 - sqrt(36 - 16) = 6 - sqrt(20) = 6 - 4.472135955 =
	// 1.527864045 mm.
	gaugeTestWindowProud = 1.527864045
	// gaugeTestMid is the radius of the ball set in an inset. Picked: 15 mm,
	// whose default window of 9 mm fits the inset's face of radius 10 mm,
	// and whose cap is 15 - sqrt(225 - 81) = 15 - 12 = 3 mm proud.
	gaugeTestMid = 15.0
	// gaugeTestWideWindow is a Window given to the ball of 20 mm.
	// Picked: 16 mm, so the 3-4-5 triangle scaled by four makes the root
	// exact: 20 - sqrt(400 - 256) = 20 - 12 = 8 mm proud.
	gaugeTestWideWindow = 16.0
)

// gaugeTestBallWith is the base gauge with a ball of the radius and the
// Window given at (0, 12), in a case deep enough for any of them.
func gaugeTestBallWith(radius, window float64) cluster.Instrument {
	made := gaugeTestWithBall(radius)
	made.Horizons[0].Window = window
	made.Case.Depth = gaugeTestDeepCase
	return made
}

// TestABallWithNoWindowHasItsMiddleBehindItsRadiusAndASeatLessItsProud
//
//	tests: gaugeLayout
//	behaviour: a ball of 20 mm with no Window has its middle 16.2 mm behind z nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_with_no_window_has_its_middle_behind_its_radius_and_a_seat_less_its_proud
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithNoWindowHasItsMiddleBehindItsRadiusAndASeatLessItsProud(
	t *testing.T) {
	// Worked by hand: the window is 0.6 of 20, 12 mm, so the cap is 4 mm
	// proud and the middle is 20 + 0.2 - 4 = 16.2 mm behind z nought.
	part := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBallWith(
		gaugeTestBig, 0)), "horizon")
	gaugeTestAt(t, "ball origin", gaugeTestOrigin(part), 0, 0.012,
		-(gaugeTestBig+gaugeSeat-gaugeTestBigProud)*gaugeMetre)
}

// TestABallWithAGivenWindowHasItsMiddleBehindLessItsOwnProud
//
//	tests: gaugeLayout
//	behaviour: a ball of 6 mm with a Window of 4 mm has its middle 4.672 mm behind z nought
//	anti-test of: TestABallWithNoWindowHasItsMiddleBehindItsRadiusAndASeatLessItsProud
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_with_a_given_window_has_its_middle_behind_less_its_own_proud
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithAGivenWindowHasItsMiddleBehindLessItsOwnProud(
	t *testing.T) {
	// Worked by hand: the cap is 6 - sqrt(20) = 1.527864045 mm proud, so
	// the middle is 6.2 - 1.527864045 = 4.672135955 mm behind z nought,
	// not the 5.0 mm of the ball's default window.
	part := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBallWith(
		6, gaugeTestWindow)), "horizon")
	gaugeTestAt(t, "ball origin", gaugeTestOrigin(part), 0, 0.012,
		-(6+gaugeSeat-gaugeTestWindowProud)*gaugeMetre)
}

// TestTheTopOfABallIsItsProudLessASeatInFrontOfZNought
//
//	tests: gaugeLayout
//	behaviour: the highest place of a ball of 20 mm with no Window is 3.8 mm in front of z nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_top_of_a_ball_is_its_proud_less_a_seat_in_front_of_z_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTopOfABallIsItsProudLessASeatInFrontOfZNought(t *testing.T) {
	// Worked by hand: the cap is 4 mm proud, so its top is 4 - 0.2 = 3.8
	// mm in front of z nought: a seat clear of the rim of its opening.
	part := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBallWith(
		gaugeTestBig, 0)), "horizon")
	gaugeTestNear(t, "ball top", gaugeTop(part)*gaugeMetre,
		(gaugeTestBigProud-gaugeSeat)*gaugeMetre)
}

// TestTheTopOfABallWithAGivenWindowIsItsOwnProudLessASeat
//
//	tests: gaugeLayout
//	behaviour: the highest place of a ball of 6 mm with a Window of 4 mm is 1.328 mm in front
//	anti-test of: TestTheTopOfABallIsItsProudLessASeatInFrontOfZNought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_top_of_a_ball_with_a_given_window_is_its_own_proud_less_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheTopOfABallWithAGivenWindowIsItsOwnProudLessASeat(t *testing.T) {
	// Worked by hand: 1.527864045 - 0.2 = 1.327864045 mm, not the 3.8 mm
	// of the ball of 20 mm.
	part := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBallWith(
		6, gaugeTestWindow)), "horizon")
	gaugeTestNear(t, "ball top", gaugeTop(part)*gaugeMetre,
		(gaugeTestWindowProud-gaugeSeat)*gaugeMetre)
}

// TestTheWellOfABallOfTwentyIsItsTwoRadiiLessItsProudAndTwoSeats
//
//	tests: gaugeLayout
//	behaviour: a ball of 20 mm with no Window has a well of 36.4 mm
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_ball_of_twenty_is_its_two_radii_less_its_proud_and_two_seats
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfABallOfTwentyIsItsTwoRadiiLessItsProudAndTwoSeats(
	t *testing.T) {
	// Worked by hand: the lowest place is 16.2 + 20 = 36.2 mm back, and
	// the well a seat more, 36.4 mm.
	solids := gaugeTestLay(t, gaugeTestBallWith(gaugeTestBig, 0))
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		(2*gaugeTestBig-gaugeTestBigProud+2*gaugeSeat)*gaugeMetre)
}

// TestTheWellOfABallWithAWiderWindowIsShallower
//
//	tests: gaugeLayout
//	behaviour: a ball of 20 mm with a Window of 16 mm stands 8 mm proud and has a well of 32.4 mm
//	anti-test of: TestTheWellOfABallOfTwentyIsItsTwoRadiiLessItsProudAndTwoSeats
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_ball_with_a_wider_window_is_shallower
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfABallWithAWiderWindowIsShallower(t *testing.T) {
	// Worked by hand: 20 - sqrt(400 - 256) = 8 mm proud, so the well is
	// 40 - 8 + 0.4 = 32.4 mm, not the 36.4 mm of the default window.
	solids := gaugeTestLay(t, gaugeTestBallWith(
		gaugeTestBig, gaugeTestWideWindow))
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids), 0.0324)
}

// TestNeedlesAreRaisedOverACapHigherThanTheFirstHandLessASeat
//
//	tests: gaugeLayout
//	behaviour: over a cap with its top 3.8 mm up, two needles are raised 2.0 mm, hands at 4.4 and 5.7
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.needles_are_raised_over_a_cap_higher_than_the_first_hand_less_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedlesAreRaisedOverACapHigherThanTheFirstHandLessASeat(
	t *testing.T) {
	// Worked by hand: the cap's top is 3.8 mm, over 2.0 - 0.2 = 1.8 mm,
	// so every needle is raised by 3.8 - 1.8 = 2.0 mm. The first needle's
	// underside is 2.0 + 2.0 = 4.0 mm, a seat over the cap, and its
	// hand's middle 4.4 mm. The second's underside is 4.0 + 1.3 = 5.3 mm
	// and its middle 5.7 mm.
	made := gaugeTestBallWith(gaugeTestBig, 0)
	made.Needles = append(made.Needles, gaugeTestNeedle("second"))
	solids := gaugeTestLay(t, made)
	gaugeTestNear(t, "first hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "needle/hand")).Z, 0.0044)
	gaugeTestNear(t, "second hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "second/hand")).Z, 0.0057)
}

// TestNeedlesAreNotRaisedWhenThereIsNoHorizon
//
//	tests: gaugeLayout
//	behaviour: with no horizon two needles have their hands at 2.4 and 3.7 mm as they always had
//	anti-test of: TestNeedlesAreRaisedOverACapHigherThanTheFirstHandLessASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.needles_are_not_raised_when_there_is_no_horizon
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedlesAreNotRaisedWhenThereIsNoHorizon(t *testing.T) {
	// Worked by hand: underside 2.0 mm, middle 2.4 mm; the second is
	// 1.3 mm further, 3.7 mm.
	made := gaugeTestBase()
	made.Needles = append(made.Needles, gaugeTestNeedle("second"))
	solids := gaugeTestLay(t, made)
	gaugeTestNear(t, "first hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "needle/hand")).Z, 0.0024)
	gaugeTestNear(t, "second hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "second/hand")).Z, 0.0037)
}

// TestNeedlesAreNotRaisedByALowCapOrOneLevelWithTheFirstHandLessASeat
//
//	tests: gaugeLayout
//	behaviour: caps with their tops at 1.0 mm and exactly 1.8 mm leave the first hand at 2.4 mm
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.needles_are_not_raised_by_a_low_cap_or_one_level_with_the_first_hand_less_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedlesAreNotRaisedByALowCapOrOneLevelWithTheFirstHandLessASeat(
	t *testing.T) {
	// Worked by hand: a ball of 6 mm is 1.2 mm proud, its top 1.0 mm,
	// under 1.8 mm. A ball of 10 mm has a window of 6 mm, 10 - sqrt(100 -
	// 36) = 2.0 mm proud, its top 1.8 mm, level with the first hand's
	// height less a seat: not higher, so not raised. Both leave the
	// hand's middle at 2.4 mm.
	for _, radius := range []float64{6, 10} {
		solids := gaugeTestLay(t, gaugeTestBallWith(radius, 0))
		gaugeTestNear(t, "hand", gaugeTestOrigin(
			gaugeTestFind(t, solids, "needle/hand")).Z, 0.0024)
	}
}

// TestNeedlesAreRaisedByACapJustHigherThanTheFirstHandLessASeat
//
//	tests: gaugeLayout
//	behaviour: a ball of 10.5 mm, top 1.9 mm, raises the first hand by 0.1 mm, to 2.5 mm
//	anti-test of: TestNeedlesAreNotRaisedByALowCapOrOneLevelWithTheFirstHandLessASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.needles_are_raised_by_a_cap_just_higher_than_the_first_hand_less_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedlesAreRaisedByACapJustHigherThanTheFirstHandLessASeat(
	t *testing.T) {
	// Worked by hand: the window is 0.6 of 10.5, 6.3 mm, and the 6.3,
	// 8.4, 10.5 triangle is 3-4-5 scaled by 2.1, so the cap is 10.5 -
	// 8.4 = 2.1 mm proud and its top 1.9 mm, 0.1 mm over 1.8 mm. The
	// needle is raised 0.1 mm: its underside 2.1 mm, its hand's middle
	// 2.5 mm.
	solids := gaugeTestLay(t, gaugeTestBallWith(10.5, 0))
	gaugeTestNear(t, "hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "needle/hand")).Z, 0.0025)
}

// TestAnInsetsNeedlesAreRaisedByItsOwnHorizon
//
//	tests: gaugeLayout
//	behaviour: an inset with a ball of 15 mm has its hand 15.6 mm in front of the ball's middle
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_insets_needles_are_raised_by_its_own_horizon
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsNeedlesAreRaisedByItsOwnHorizon(t *testing.T) {
	// Worked by hand: the ball's cap is 3 mm proud, its top 2.8 mm, so in
	// the inset's own layout every needle is raised 2.8 - 1.8 = 1.0 mm.
	// The ball's middle is 15.2 - 3 = 12.2 mm behind its z nought and the
	// hand, underside 3.0 mm, is at 3.4 mm: 15.6 mm apart. The inset is
	// sunk to put its highest solid, the hand with its top at 3.8 mm,
	// level with the plate's front, 0.5 mm: it is moved to 0.5 - 3.8 =
	// -3.3 mm, so the hand is at 0.1 mm. The outer gauge has no horizon,
	// so its own needle is not raised: 2.4 mm.
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Horizons = []cluster.Horizon{{ID: "ball", Attitude: "att",
			Radius: gaugeTestMid}}
		inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp")}
	})
	made.Case.Depth = gaugeTestDeepCase
	// The inset was at (-22, -12), where the ball of 15 mm, in a box of
	// 30 mm across, reached (37, 27), 45.8 mm out and past the 39 mm a
	// sunk part may. At (-10, -5) it reaches (25, 20), 32.0 mm out. Set
	// by the cockpit work, 2026-12-15.
	made.Insets[0].At = artwork.Point{X: -10, Y: -5}
	solids := gaugeTestLay(t, made)
	hand := gaugeTestOrigin(gaugeTestFind(t, solids, "small/mp/hand")).Z
	ball := gaugeTestOrigin(gaugeTestFind(t, solids, "small/ball")).Z
	gaugeTestNear(t, "hand over ball", hand-ball, 0.0156)
	gaugeTestNear(t, "hand", hand, 0.0001)
	gaugeTestNear(t, "outer hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "needle/hand")).Z, 0.0024)
}

// TestAnOuterHorizonDoesNotRaiseAnInsetsNeedles
//
//	tests: gaugeLayout
//	behaviour: an outer ball of 20 mm raises the outer hand to 4.4 mm and leaves the inset sunk 2.3 mm
//	anti-test of: TestAnInsetsNeedlesAreRaisedByItsOwnHorizon
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_outer_horizon_does_not_raise_an_insets_needles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOuterHorizonDoesNotRaiseAnInsetsNeedles(t *testing.T) {
	// Worked by hand: the outer needle is raised 2.0 mm, its hand at 4.4
	// mm. The inset's needle is not: its top is 2.8 mm, so the inset is
	// sunk 0.5 - 2.8 = -2.3 mm and its face, 0.5 mm thick with its middle
	// 0.25 mm up, is at -2.05 mm. (Raised, it would be sunk 4.3 mm and
	// its face at -4.05 mm.)
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp")}
	})
	made.Horizons = []cluster.Horizon{{ID: "horizon", Attitude: "att",
		At: artwork.Point{X: 0, Y: 12}, Radius: gaugeTestBig}}
	made.Case.Depth = gaugeTestDeepCase
	solids := gaugeTestLay(t, made)
	gaugeTestNear(t, "outer hand", gaugeTestOrigin(
		gaugeTestFind(t, solids, "needle/hand")).Z, 0.0044)
	gaugeTestNear(t, "inset face", gaugeTestOrigin(
		gaugeTestFind(t, solids, "small/face")).Z, -0.00205)
}

// TestTheGlassAndBezelFollowTheRaisedNeedles
//
//	tests: gaugeLayout
//	behaviour: over a ball of 20 mm the needle's top is 4.8 mm, the glass's middle 7.8 mm, the bezel 8.8 mm
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_glass_and_bezel_follow_the_raised_needles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGlassAndBezelFollowTheRaisedNeedles(t *testing.T) {
	// Worked by hand: the raised needle's underside is 4.0 mm and its top
	// 4.8 mm, over the cap's 3.8 mm. The glass's underside is 4.8 + 2.0 =
	// 6.8 mm and its middle 7.8 mm; the bezel is 4.8 + 2.0 + 2.0 = 8.8
	// mm long.
	solids := gaugeTestLay(t, gaugeTestBallWith(gaugeTestBig, 0))
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0078)
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0088)
}

// TestTheGlassAndBezelFollowTheCapWhenNoNeedleStandsOverIt
//
//	tests: gaugeLayout
//	behaviour: over a ball of 20 mm and no needle the glass's middle is 6.8 mm and the bezel 7.8 mm
//	anti-test of: TestTheGlassAndBezelFollowTheRaisedNeedles
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_glass_and_bezel_follow_the_cap_when_no_needle_stands_over_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGlassAndBezelFollowTheCapWhenNoNeedleStandsOverIt(t *testing.T) {
	// Worked by hand: the highest solid is the cap, at 3.8 mm. The
	// glass's underside is 5.8 mm and its middle 6.8 mm; the bezel is
	// 3.8 + 2.0 + 2.0 = 7.8 mm long.
	made := gaugeTestBallWith(gaugeTestBig, 0)
	made.Needles = nil
	solids := gaugeTestLay(t, made)
	gaugeTestNear(t, "glass z",
		gaugeTestOrigin(gaugeTestFind(t, solids, "glass")).Z, 0.0068)
	gaugeTestNear(t, "bezel length",
		gaugeTestFind(t, solids, "bezel").solid.Length, 0.0078)
}

// The places and sizes the wall tests work by, in millimetres. Each was
// picked by the cockpit work, 2026-12-15, for a sum that is whole by hand.
const (
	// gaugeTestNarrow is the width of the narrow square case. Picked: 70
	// mm, as in the picture that showed the fault, so a wall of 1 mm lets
	// a sunk part reach 35 - 1 = 34 mm either side of the middle.
	gaugeTestNarrow = 70.0
	// gaugeTestRoomy is the other side of a square case, over what any
	// of the parts here reach. Picked: 90 mm, so a part may reach 44 mm.
	gaugeTestRoomy = 90.0
	// gaugeTestAcross is where the ball of the square tests stands to the
	// right of the middle. Picked: 5 mm, so that the ball's place offsets
	// its reach: 29 mm of ball and 5 of place make 34.
	gaugeTestAcross = 5.0
	// gaugeTestSquareBall is the radius of the ball that, stood
	// gaugeTestAcross to the right, just touches the line 34 mm out.
	// Worked by hand: 34 - 5 = 29 mm.
	gaugeTestSquareBall = 29.0
	// gaugeTestSquareRise is where that ball stands up the face. Picked:
	// 12 mm, as the horizon of the other fixtures.
	gaugeTestSquareRise = 12.0
	// gaugeTestTallBall is the radius of the ball that, stood 12 mm up,
	// just touches the line 34 mm up in a case 70 mm tall. Worked by
	// hand: 34 - 12 = 22 mm.
	gaugeTestTallBall = 22.0
	// gaugeTestRoundLeft is where the solid of the round tests stands
	// across the face. Picked: -5 mm, left of the middle, so that the
	// reach is of its distance from the middle and not its sign.
	gaugeTestRoundLeft = -5.0
	// gaugeTestRoundUp is where that solid stands up the face. Picked: 26
	// mm.
	gaugeTestRoundUp = 26.0
	// gaugeTestRoundHalf is the half-size, in x and in y, of the solid of
	// the round tests. Picked: 10 mm, so its furthest corner is at (5 +
	// 10, 26 + 10) = (15, 36), and 15 squared plus 36 squared is 225 +
	// 1296 = 1521, 39 squared: exactly the 40 mm of the case less its
	// wall, 1 mm.
	gaugeTestRoundHalf = 10.0
	// gaugeTestSolidDeep is the depth of a case that has room for the
	// wells of the large balls and drums here. Picked: 100 mm, over the
	// 52.6 mm well of the ball of 29 mm.
	gaugeTestSolidDeep = 100.0
	// gaugeTestLongDrums is the number of drums in the long counter.
	// Picked: 11, of 6 mm each, 66 mm together, so 33 mm either side of
	// the counter's place.
	gaugeTestLongDrums = 11
	// gaugeTestCounterAt is where the long counter's place stands to the
	// right. Picked: 1 mm, so that 33 + 1 = 34 mm is the reach of the
	// right-hand drum, the line a 70 mm case draws.
	gaugeTestCounterAt = 1.0
	// gaugeTestDrumsTall is the height of the case the long counter is
	// in. Picked: 80 mm, so a part may reach 39 mm up, over the drums'
	// 10 + 15.92 = 25.92 mm.
	gaugeTestDrumsTall = 80.0
	// gaugeTestSunkAcross is where the small gauge is set across the
	// face, in the inset test, as gaugeTestRoundLeft.
	gaugeTestSunkAcross = -5.0
	// gaugeTestSunkUp is where the small gauge is set up the face, so
	// that its face, 10 mm in radius, has a corner at (15, 35.99) mm:
	// 25.99 mm. Picked.
	gaugeTestSunkUp = 25.99
	// gaugeTestWide is the width of a part wider than any case here.
	// Picked: 100 mm, over the 80 mm of the base case.
	gaugeTestWide = 100.0
	// gaugeTestWiderCase is the radius of a case that takes the ball
	// that a round case of 40 mm refuses. Worked by hand: the ball
	// reaches sqrt(15.01 squared + 36.01 squared) = 39.0131 mm, under
	// the 39.02 of a case of 40.02 mm.
	gaugeTestWiderCase = 40.02
)

// gaugeTestSquare is the base gauge in a square case of the width and
// height given, deep enough for the largest well here, with the edit
// made after. It has no bezel, so that the face, which a bezel would
// narrow, reaches the wall and holds a hole that comes near it.
func gaugeTestSquare(wide, tall float64,
	edit func(*cluster.Instrument)) cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case = cluster.Case{Width: wide, Height: tall,
			Depth: gaugeTestSolidDeep}
		edit(made)
	})
}

// gaugeTestBallAt is a horizon of the radius given at the place given.
func gaugeTestBallAt(radius, x, y float64) []cluster.Horizon {
	return []cluster.Horizon{{ID: "horizon", Attitude: "att",
		At: artwork.Point{X: x, Y: y}, Radius: radius}}
}

// gaugeTestRefused is the error gaugeLayout gives for an instrument, or
// a failed test when it gives none or one that is not the package's.
func gaugeTestRefused(t *testing.T, made cluster.Instrument) string {
	t.Helper()
	_, err := gaugeLayout(made, gaugeTestMovers(t, made), 0)
	if err == nil {
		t.Fatal("the layout was made, and should have been refused")
	}
	if !errors.Is(err, cluster.ErrCluster) {
		t.Errorf("the error %v does not wrap ErrCluster", err)
	}
	return err.Error()
}

// gaugeTestRoundBall is a horizon whose furthest corner is the one of
// gaugeTestRoundHalf at the round tests' place, with the margin given
// added to its radius, in a round case of the radius given.
func gaugeTestRoundBall(radius, margin float64) cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Case.Radius = radius
		made.Case.Depth = gaugeTestDeepCase
		made.Horizons = gaugeTestBallAt(gaugeTestRoundHalf+margin,
			gaugeTestRoundLeft, gaugeTestRoundUp)
	})
}

// TestABallJustInsideASquareCasesWallIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a ball of 28.99 mm stood 5 mm right in a case 70 mm wide reaches 33.99 of the 34 it may
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_just_inside_a_square_cases_wall_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallJustInsideASquareCasesWallIsLaidOut(t *testing.T) {
	// The case is 70 mm wide: it may reach 35 - 1 = 34 mm either side. The
	// ball's box reaches 5 + 28.99 = 33.99 mm to the right (its radius
	// alone, 28.99, would be no test of the place), and 12 + 28.99 =
	// 40.99 mm up, under the 44 mm of a case 90 tall.
	made := gaugeTestSquare(gaugeTestNarrow, gaugeTestRoomy,
		func(made *cluster.Instrument) {
			made.Horizons = gaugeTestBallAt(
				gaugeTestSquareBall-gaugeTestMargin,
				gaugeTestAcross, gaugeTestSquareRise)
		})
	gaugeTestLay(t, made)
}

// TestABallJustOutsideASquareCasesWallIsRefused
//
//	tests: gaugeLayout
//	behaviour: a ball of 29.01 mm stood 5 mm right in a case 70 mm wide reaches 34.01 of the 34 and is refused
//	anti-test of: TestABallJustInsideASquareCasesWallIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_just_outside_a_square_cases_wall_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallJustOutsideASquareCasesWallIsRefused(t *testing.T) {
	// The ball's box reaches 5 + 29.01 = 34.01 mm to the right, 0.01 mm
	// past the 34 mm the case allows. Without its place it would reach
	// only 29.01 and pass.
	made := gaugeTestSquare(gaugeTestNarrow, gaugeTestRoomy,
		func(made *cluster.Instrument) {
			made.Horizons = gaugeTestBallAt(
				gaugeTestSquareBall+gaugeTestMargin,
				gaugeTestAcross, gaugeTestSquareRise)
		})
	said := gaugeTestRefused(t, made)
	if !strings.Contains(said, "reaches 34.01 mm") ||
		!strings.Contains(said, "may reach 34.00 mm") {
		t.Errorf("the error %q does not say 34.01 and 34.00", said)
	}
}

// TestABallJustUnderASquareCasesTopIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a ball of 21.99 mm stood 12 mm up in a case 70 mm tall reaches 33.99 of the 34 it may
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_just_under_a_square_cases_top_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallJustUnderASquareCasesTopIsLaidOut(t *testing.T) {
	// The case is 70 mm tall and 90 wide: it may reach 34 mm up and 44
	// across. The ball's box reaches 12 + 21.99 = 33.99 mm up and 5 +
	// 21.99 = 26.99 mm across.
	made := gaugeTestSquare(gaugeTestRoomy, gaugeTestNarrow,
		func(made *cluster.Instrument) {
			made.Horizons = gaugeTestBallAt(
				gaugeTestTallBall-gaugeTestMargin,
				gaugeTestAcross, gaugeTestSquareRise)
		})
	gaugeTestLay(t, made)
}

// TestABallJustOverASquareCasesTopIsRefused
//
//	tests: gaugeLayout
//	behaviour: a ball of 22.01 mm stood 12 mm up in a case 70 mm tall reaches 34.01 of the 34 and is refused
//	anti-test of: TestABallJustUnderASquareCasesTopIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_just_over_a_square_cases_top_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallJustOverASquareCasesTopIsRefused(t *testing.T) {
	// The ball's box reaches 12 + 22.01 = 34.01 mm up, over the 34 mm; it
	// reaches only 27.01 mm across, under the 44 mm.
	made := gaugeTestSquare(gaugeTestRoomy, gaugeTestNarrow,
		func(made *cluster.Instrument) {
			made.Horizons = gaugeTestBallAt(
				gaugeTestTallBall+gaugeTestMargin,
				gaugeTestAcross, gaugeTestSquareRise)
		})
	said := gaugeTestRefused(t, made)
	if !strings.Contains(said, "reaches 34.01 mm") ||
		!strings.Contains(said, "may reach 34.00 mm") {
		t.Errorf("the error %q does not say 34.01 and 34.00", said)
	}
}

// TestABallWhoseCornerIsJustInsideARoundCasesWallIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a ball of 9.99 mm at (-5, 26) has its corner 38.99 mm out, inside the 39 mm a 40 mm case allows
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_whose_corner_is_just_inside_a_round_cases_wall_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWhoseCornerIsJustInsideARoundCasesWallIsLaidOut(
	t *testing.T) {
	// The ball's box reaches 5 + 9.99 = 14.99 mm across and 26 + 9.99 =
	// 35.99 mm up. Its furthest corner is sqrt(14.99 squared + 35.99
	// squared) = sqrt(224.7001 + 1295.2801) = 38.987 mm, under the 40 - 1
	// = 39 mm. Neither side alone comes near 39.
	gaugeTestLay(t, gaugeTestRoundBall(gaugeTestRadius, -gaugeTestMargin))
}

// TestABallWhoseCornerIsJustOutsideARoundCasesWallIsRefused
//
//	tests: gaugeLayout
//	behaviour: a ball of 10.01 mm at (-5, 26) has its corner 39.01 mm out, no side being over 39, and is refused
//	anti-test of: TestABallWhoseCornerIsJustInsideARoundCasesWallIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_whose_corner_is_just_outside_a_round_cases_wall_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWhoseCornerIsJustOutsideARoundCasesWallIsRefused(
	t *testing.T) {
	// The box reaches 15.01 mm across and 36.01 mm up, each under 39 mm,
	// but its corner is sqrt(225.3001 + 1296.7201) = 39.013 mm out.
	said := gaugeTestRefused(t, gaugeTestRoundBall(gaugeTestRadius,
		gaugeTestMargin))
	if !strings.Contains(said, "reaches 39.01 mm") {
		t.Errorf("the error %q does not say 39.01", said)
	}
}

// TestACounterWhoseDrumsJustFitAcrossASquareCaseIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: eleven drums of 6 mm with the counter's place at x 0.99 reach 33.99 mm across a case 70 wide
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_counter_whose_drums_just_fit_across_a_square_case_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterWhoseDrumsJustFitAcrossASquareCaseIsLaidOut(
	t *testing.T) {
	// Eleven drums of 6 mm: the first stands (11 - 1) / 2 = 5 windows, 30
	// mm, to the right of the place, and its box reaches 3 mm further: 0.99
	// + 30 + 3 = 33.99 mm, under the 34 mm. Up, the drums reach 10 +
	// 15.92 = 25.92 mm, under 39.
	made := gaugeTestSquare(gaugeTestNarrow, gaugeTestDrumsTall,
		func(made *cluster.Instrument) {
			made.Counters = []cluster.Counter{gaugeTestCounter(
				gaugeTestLongDrums, 10)}
			made.Counters[0].At.X = gaugeTestCounterAt - gaugeTestMargin
		})
	gaugeTestLay(t, made)
}

// TestACounterWhoseDrumsAreTooLongForASquareCaseIsRefusedByItsFirstDrum
//
//	tests: gaugeLayout
//	behaviour: eleven drums of 6 mm with the counter's place at x 1.01 reach 34.01 mm and drum 0 is named
//	anti-test of: TestACounterWhoseDrumsJustFitAcrossASquareCaseIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_counter_whose_drums_are_too_long_for_a_square_case_is_refused_by_its_first_drum
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterWhoseDrumsAreTooLongForASquareCaseIsRefusedByItsFirstDrum(
	t *testing.T) {
	// The right-hand drum, odo/0, reaches 1.01 + 30 + 3 = 34.01 mm. The
	// left-hand one reaches 30 + 3 - 1.01 = 31.99 mm, so only drum 0 is
	// over.
	made := gaugeTestSquare(gaugeTestNarrow, gaugeTestDrumsTall,
		func(made *cluster.Instrument) {
			made.Counters = []cluster.Counter{gaugeTestCounter(
				gaugeTestLongDrums, 10)}
			made.Counters[0].At.X = gaugeTestCounterAt + gaugeTestMargin
		})
	said := gaugeTestRefused(t, made)
	if !strings.Contains(said, `"odo/0"`) ||
		!strings.Contains(said, "reaches 34.01 mm") {
		t.Errorf("the error %q does not name odo/0 and 34.01", said)
	}
}

// gaugeTestRoundReadout is a readout whose furthest corner is that of
// gaugeTestRoundHalf at the round tests' place, its sides each 2 x
// (half + margin), in a round case of the base radius and no bezel.
func gaugeTestRoundReadout(margin float64) cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{gaugeTestReadout()}
		made.Case.Bezel = 0
		made.Readouts[0].At = artwork.Point{X: gaugeTestRoundLeft,
			Y: gaugeTestRoundUp}
		made.Readouts[0].Wide = 2 * (gaugeTestRoundHalf + margin)
		made.Readouts[0].Tall = 2 * (gaugeTestRoundHalf + margin)
	})
}

// TestAReadoutJustInsideARoundCasesWallIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a readout 19.98 mm square at (-5, 26) has its corner 38.99 mm out, inside the 39 allowed
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_readout_just_inside_a_round_cases_wall_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutJustInsideARoundCasesWallIsLaidOut(t *testing.T) {
	// The box reaches 5 + 9.99 = 14.99 mm across and 26 + 9.99 = 35.99 mm
	// up: its corner is 38.987 mm out, under 39.
	gaugeTestLay(t, gaugeTestRoundReadout(-gaugeTestMargin))
}

// TestAReadoutJustOutsideARoundCasesWallIsRefusedByName
//
//	tests: gaugeLayout
//	behaviour: a readout 20.02 mm square at (-5, 26) has its corner 39.01 mm out and is refused by name
//	anti-test of: TestAReadoutJustInsideARoundCasesWallIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_readout_just_outside_a_round_cases_wall_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutJustOutsideARoundCasesWallIsRefusedByName(t *testing.T) {
	// The box reaches 15.01 mm across and 36.01 mm up: its corner is
	// 39.013 mm out, over 39.
	said := gaugeTestRefused(t, gaugeTestRoundReadout(gaugeTestMargin))
	if !strings.Contains(said, `"readout"`) ||
		!strings.Contains(said, "reaches 39.01 mm") {
		t.Errorf("the error %q does not name readout and 39.01", said)
	}
}

// gaugeTestSunkGauge is the small gauge, with a needle so that it is
// sunk, set into the base gauge at the round tests' x and the height
// given. Its case has no bezel, for the reason gaugeTestSquare says.
func gaugeTestSunkGauge(up float64) cluster.Instrument {
	made := gaugeTestWithSmall(func(inner *cluster.Instrument) {
		inner.Needles = []cluster.Needle{gaugeTestSmallNeedle("mp")}
	})
	made.Case.Bezel = 0
	made.Insets[0].At = artwork.Point{X: gaugeTestSunkAcross, Y: up}
	return made
}

// TestAnInsetsSunkFaceJustInsideTheOuterCasesWallIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: an inset whose sunk face has its corner 38.99 mm from the outer case's middle is laid out
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_insets_sunk_face_just_inside_the_outer_cases_wall_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsSunkFaceJustInsideTheOuterCasesWallIsLaidOut(
	t *testing.T) {
	// The small gauge's face is 10 mm in radius, its box 20 mm square,
	// set at (-5, 25.99): the box reaches 15 mm across and 35.99 mm up,
	// and its corner is sqrt(225 + 1295.2801) = 38.991 mm out, inside the
	// outer case's 39 mm. The needle sinks the inset 2.3 mm, so the face
	// is behind z nought.
	gaugeTestLay(t, gaugeTestSunkGauge(gaugeTestSunkUp))
}

// TestAnInsetsSunkFaceJustOutsideTheOuterCasesWallIsRefusedByName
//
//	tests: gaugeLayout
//	behaviour: an inset set 0.02 mm higher has its corner 39.01 mm out and its face is refused by path
//	anti-test of: TestAnInsetsSunkFaceJustInsideTheOuterCasesWallIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_insets_sunk_face_just_outside_the_outer_cases_wall_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetsSunkFaceJustOutsideTheOuterCasesWallIsRefusedByName(
	t *testing.T) {
	// Set at (-5, 26.01): the box reaches 15 mm across and 36.01 mm up,
	// its corner sqrt(225 + 1296.7201) = 39.009 mm out, over 39.
	said := gaugeTestRefused(t, gaugeTestSunkGauge(
		gaugeTestSunkUp+2*gaugeTestMargin))
	if !strings.Contains(said, `"small/face"`) ||
		!strings.Contains(said, "reaches 39.01 mm") {
		t.Errorf("the error %q does not name small/face and 39.01", said)
	}
}

// TestTheErrorNamesTheInstrumentTheSolidAndBothDistances
//
//	tests: gaugeLayout
//	behaviour: the refusal of a ball names tach-1 and horizon, says it reaches 39.01 mm and may reach 39.00
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_error_names_the_instrument_the_solid_and_both_distances
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheErrorNamesTheInstrumentTheSolidAndBothDistances(t *testing.T) {
	// The ball of 10.01 mm at (-5, 26) in the base case of 40 mm: its
	// corner is 39.013 mm out, and the case allows 40 - 1 = 39 mm.
	said := gaugeTestRefused(t, gaugeTestRoundBall(gaugeTestRadius,
		gaugeTestMargin))
	for _, want := range []string{`"tach-1"`, `"horizon"`,
		"reaches 39.01 mm", "may reach 39.00 mm"} {
		if !strings.Contains(said, want) {
			t.Errorf("the error %q does not say %s", said, want)
		}
	}
}

// TestACaseTwoHundredthsWiderTakesTheBallItsNarrowerSisterRefuses
//
//	tests: gaugeLayout
//	behaviour: the ball of 10.01 mm at (-5, 26) is laid out in a case of 40.02 mm radius, which may reach 39.02
//	anti-test of: TestTheErrorNamesTheInstrumentTheSolidAndBothDistances
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_case_two_hundredths_wider_takes_the_ball_its_narrower_sister_refuses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseTwoHundredthsWiderTakesTheBallItsNarrowerSisterRefuses(
	t *testing.T) {
	// The ball's corner is 39.013 mm out, and a case of 40.02 mm radius
	// allows 39.02 mm.
	gaugeTestLay(t, gaugeTestRoundBall(gaugeTestWiderCase,
		gaugeTestMargin))
}

// TestATapeWiderThanTheCaseInFrontOfThePlateIsLaidOut
//
//	tests: gaugeLayout
//	behaviour: a tape 100 mm wide, wholly in front of z nought, is not refused in a case of 40 mm radius
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_tape_wider_than_the_case_in_front_of_the_plate_is_laid_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeWiderThanTheCaseInFrontOfThePlateIsLaidOut(t *testing.T) {
	// The rule is for a solid that reaches behind z nought. A tape stands
	// with its back at 1.0 mm in front of it, so it is none of the rule's,
	// whatever its width.
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Tapes = []cluster.Tape{{ID: "tape", Signal: "tape",
			Scale: scale.Scale{Least: 0, Most: 10, Travel: 10},
			At:    artwork.Point{X: 0, Y: -30}, Wide: gaugeTestWide,
			Tall: 6, Role: "caution"}}
	})
	gaugeTestLay(t, made)
}

// TestAReadoutAsWideAsThatTapeBehindThePlateIsRefused
//
//	tests: gaugeLayout
//	behaviour: a readout 100 mm wide at the tape's place is behind z nought and so refused
//	anti-test of: TestATapeWiderThanTheCaseInFrontOfThePlateIsLaidOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_readout_as_wide_as_that_tape_behind_the_plate_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutAsWideAsThatTapeBehindThePlateIsRefused(t *testing.T) {
	// Its box reaches 50 mm across and 33 mm down: its corner is sqrt(2500
	// + 1089) = 59.9 mm out, over 39.
	made := gaugeTestPlus(func(made *cluster.Instrument) {
		made.Readouts = []cluster.Readout{gaugeTestReadout()}
		made.Readouts[0].At = artwork.Point{X: 0, Y: -30}
		made.Readouts[0].Wide = gaugeTestWide
		made.Readouts[0].Tall = 6
	})
	gaugeTestRefused(t, made)
}

// The numbers the lighting tests work by, each picked by the cockpit
// work, 2026-12-15.
const (
	// gaugeTestLevel is the Level of the lighting the tests give an
	// instrument: two, so that a colour times it is neither the colour
	// nor one, and the sums are easy by hand.
	gaugeTestLevel = 2.0
	// gaugeTestOtherLevel is a Level for an inset that has one of its
	// own: three, apart from gaugeTestLevel.
	gaugeTestOtherLevel = 3.0
)

// The places the lighting tests sample a shine at, in metres in the
// solid's own space, each worked by hand from the base fixtures.
var (
	// gaugeTestFaceInk is on the word of the face: its word is a square
	// three millimetres each way, its middle at x nought, standing on
	// the baseline at y of minus twenty, so it spans y from -20 to -17
	// mm and x from -1.5 to 1.5. The place is (0, -18.5) mm.
	gaugeTestFaceInk = maths.V(0, -0.0185, 0)
	// gaugeTestFaceBare is on the face and off its word: (20, 20) mm.
	gaugeTestFaceBare = maths.V(0.02, 0.02, 0)
	// gaugeTestHandAt is on a needle's hand and tail: any place will
	// do, for the shine is the same all over.
	gaugeTestHandAt = maths.V(0, 0.01, 0)
	// gaugeTestDrumInk is on a drum's character: the counter's drums are
	// ten faces of 10 mm, whose character is 7 mm high and wide, a
	// square from -3.5 to 3.5. Angle nought is the drum's own minus x,
	// 16 mm out, and along the axis nought, so the place is the middle
	// of the character.
	gaugeTestDrumInk = maths.V(-0.016, 0, 0)
	// gaugeTestDrumBare is off the character: 5 mm along the axis, past
	// its 3.5 mm.
	gaugeTestDrumBare = maths.V(-0.016, 0, 0.005)
	// gaugeTestBallInk is on the ball's line: its front, at its
	// equator, 6 mm out.
	gaugeTestBallInk = maths.V(0, 0, 0.006)
	// gaugeTestBallSky is the top of the ball, 90 degrees above its
	// line, where there is sky.
	gaugeTestBallSky = maths.V(0, 0.006, 0)
	// gaugeTestFlapInk is on the upper half of a cell's character: the
	// cell is 12 mm tall, so the character is a square 8.4 mm each way,
	// from -4.2 to 4.2, and the upper half's point at y nought is the
	// place (0, 3) on it.
	gaugeTestFlapInk = maths.V(0, 0, 0.00025)
	// gaugeTestFlapBare is off the character: 5 mm up is the place
	// (0, 8), above its 4.2.
	gaugeTestFlapBare = maths.V(0, 0.005, 0.00025)
)

// gaugeTestLighted is the full fixture given a lighting.
func gaugeTestLighted(light cluster.Lighting) cluster.Instrument {
	made := gaugeTestFull()
	made.Lighting = light
	return made
}

// gaugeTestWornOf is the material the part at a path of the instrument
// is given, or a failed test.
func gaugeTestWornOf(t *testing.T, made cluster.Instrument,
	path string) *thing.Material {
	t.Helper()
	solids := gaugeTestLay(t, made)
	worn, err := gaugeWorn(made, gaugeTestFind(t, solids, path),
		gaugeTestMovers(t, made), gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatalf("gaugeWorn %s: %v", path, err)
	}
	return worn
}

// gaugeTestShineAt is the shine of the part at a path, sampled at a
// place, or a failed test when the part has none.
func gaugeTestShineAt(t *testing.T, made cluster.Instrument, path string,
	at maths.Vec) maths.Light {
	t.Helper()
	worn := gaugeTestWornOf(t, made, path)
	if worn.Shine == nil {
		t.Fatalf("%s has no shine", path)
	}
	return worn.Shine.At(at)
}

// gaugeTestShines fails the test unless the part at a path shines the
// light wanted at the place.
func gaugeTestShines(t *testing.T, made cluster.Instrument, path string,
	at maths.Vec, want maths.Light) {
	t.Helper()
	if got := gaugeTestShineAt(t, made, path, at); !gaugeTestLike(got, want) {
		t.Errorf("%s shines %v at %v, want %v", path, got, at, want)
	}
}

// gaugeTestPrinted is the paths of the printed solids of the full
// fixture whose shine the lighting gives: the face, a card, a drum, the
// ball and the three solids of a flap cell.
var gaugeTestPrinted = []string{"face", "card", "odo/0", "horizon",
	"board/0/upper", "board/0/lower", "board/0/leaf"}

// TestWithNoLevelNothingOfAnInstrumentShines
//
//	tests: gaugeWorn
//	behaviour: with no Level the face, a card, a hand, tail, hub, drum, ball and flap have no Shine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.with_no_level_nothing_of_an_instrument_shines
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithNoLevelNothingOfAnInstrumentShines(t *testing.T) {
	// A Role without a Level is no light either.
	for _, light := range []cluster.Lighting{{},
		{Role: "bezel"}} {
		made := gaugeTestLighted(light)
		paths := append([]string{"needle/hand", "needle/tail",
			"needle/hub"}, gaugeTestPrinted...)
		for _, path := range paths {
			if worn := gaugeTestWornOf(t, made, path); worn.Shine != nil {
				t.Errorf("%s shines with lighting %+v", path, light)
			}
		}
	}
}

// TestWithALevelEveryPrintedSolidHasAShine
//
//	tests: gaugeWorn
//	behaviour: with a Level the face, a card, a drum, the ball and a flap cell's solids have a Shine
//	anti-test of: TestWithNoLevelNothingOfAnInstrumentShines
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.with_a_level_every_printed_solid_has_a_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithALevelEveryPrintedSolidHasAShine(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	for _, path := range gaugeTestPrinted {
		if worn := gaugeTestWornOf(t, made, path); worn.Shine == nil {
			t.Errorf("%s has no shine with a Level", path)
		}
	}
}

// TestAFacesShineIsItsInkTimesTheLevelOnAMark
//
//	tests: gaugeWorn
//	behaviour: the face shines the ink's colour times the Level on a word's stroke
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_faces_shine_is_its_ink_times_the_level_on_a_mark
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFacesShineIsItsInkTimesTheLevelOnAMark(t *testing.T) {
	// The ink role is white, one in each colour, so at Level 2 the
	// shine is two in each.
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "face", gaugeTestFaceInk, maths.RGB(2, 2, 2))
}

// TestAFacesShineIsBlackOnBareGround
//
//	tests: gaugeWorn
//	behaviour: the face shines black where nothing is printed, though its ground is red
//	anti-test of: TestAFacesShineIsItsInkTimesTheLevelOnAMark
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_faces_shine_is_black_on_bare_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFacesShineIsBlackOnBareGround(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "face", gaugeTestFaceBare, maths.Light{})
	// The paint is still the red ground there.
	worn := gaugeTestWornOf(t, made, "face")
	if got := worn.Texture.At(gaugeTestFaceBare); !gaugeTestLike(got,
		maths.RGB(1, 0, 0)) {
		t.Errorf("the face paints %v on bare ground, want red", got)
	}
}

// TestANeedlesHandAndTailShineAllOverInTheNeedlesColourTimesTheLevel
//
//	tests: gaugeWorn
//	behaviour: a hand and a tail shine the needle's green times the Level at any place
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_needles_hand_and_tail_shine_all_over_in_the_needles_colour_times_the_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesHandAndTailShineAllOverInTheNeedlesColourTimesTheLevel(
	t *testing.T) {
	// The needle role is (0, 1, 0), so (0, 2, 0) at Level 2.
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	for _, path := range []string{"needle/hand", "needle/tail"} {
		for _, at := range []maths.Vec{gaugeTestHandAt, {}} {
			gaugeTestShines(t, made, path, at, maths.RGB(0, 2, 0))
		}
	}
}

// TestANeedlesHubDoesNotShine
//
//	tests: gaugeWorn
//	behaviour: a needle's hub has no Shine under a lighting with a Level, and is still green
//	anti-test of: TestANeedlesHandAndTailShineAllOverInTheNeedlesColourTimesTheLevel
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_needles_hub_does_not_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedlesHubDoesNotShine(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	worn := gaugeTestWornOf(t, made, "needle/hub")
	if worn.Shine != nil {
		t.Errorf("the hub shines %v", worn.Shine)
	}
	if !gaugeTestLike(worn.Colour, maths.RGB(0, 1, 0)) {
		t.Errorf("the hub is %v, want green", worn.Colour)
	}
}

// TestADrumShinesItsInkTimesTheLevelOnACharacter
//
//	tests: gaugeWorn
//	behaviour: a drum shines the ink's colour times the Level at the middle of its character
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_drum_shines_its_ink_times_the_level_on_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumShinesItsInkTimesTheLevelOnACharacter(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "odo/0", gaugeTestDrumInk, maths.RGB(2, 2, 2))
}

// TestADrumShinesBlackOffACharacter
//
//	tests: gaugeWorn
//	behaviour: a drum shines black beside its character, though its ground is grey
//	anti-test of: TestADrumShinesItsInkTimesTheLevelOnACharacter
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_drum_shines_black_off_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumShinesBlackOffACharacter(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "odo/0", gaugeTestDrumBare, maths.Light{})
}

// TestABallShinesItsInkTimesTheLevelOnItsLine
//
//	tests: gaugeWorn
//	behaviour: a ball shines the ink's colour times the Level on the line between sky and ground
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_shines_its_ink_times_the_level_on_its_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallShinesItsInkTimesTheLevelOnItsLine(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "horizon", gaugeTestBallInk, maths.RGB(2, 2, 2))
}

// TestABallShinesBlackInItsSky
//
//	tests: gaugeWorn
//	behaviour: a ball shines black at its top, where its sky is blue
//	anti-test of: TestABallShinesItsInkTimesTheLevelOnItsLine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_ball_shines_black_in_its_sky
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallShinesBlackInItsSky(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "horizon", gaugeTestBallSky, maths.Light{})
}

// TestAFlapCellShinesItsInkTimesTheLevelOnACharacter
//
//	tests: gaugeWorn
//	behaviour: a cell's upper half shines the ink's colour times the Level on its character
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_flap_cell_shines_its_ink_times_the_level_on_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapCellShinesItsInkTimesTheLevelOnACharacter(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "board/0/upper", gaugeTestFlapInk,
		maths.RGB(2, 2, 2))
}

// TestAFlapCellShinesBlackOffACharacter
//
//	tests: gaugeWorn
//	behaviour: a cell's upper half shines black above its character, though its ground is red
//	anti-test of: TestAFlapCellShinesItsInkTimesTheLevelOnACharacter
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_flap_cell_shines_black_off_a_character
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapCellShinesBlackOffACharacter(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "board/0/upper", gaugeTestFlapBare,
		maths.Light{})
}

// gaugeTestMarks is, for each part that shines, the path and a place
// where it shines at its brightest.
var gaugeTestMarks = []struct {
	path string
	at   maths.Vec
}{
	{"face", gaugeTestFaceInk}, {"needle/hand", gaugeTestHandAt},
	{"needle/tail", gaugeTestHandAt}, {"odo/0", gaugeTestDrumInk},
	{"horizon", gaugeTestBallInk}, {"board/0/upper", gaugeTestFlapInk},
}

// TestWithARoleEveryMarkAndNeedleShinesInThatRolesColour
//
//	tests: gaugeWorn
//	behaviour: with a Role of bezel the face, hand, tail, drum, ball and flap shine blue times Level
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.with_a_role_every_mark_and_needle_shines_in_that_roles_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithARoleEveryMarkAndNeedleShinesInThatRolesColour(t *testing.T) {
	// The bezel role is (0, 0, 1), so (0, 0, 2) at Level 2.
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel,
		Role: "bezel"})
	for _, mark := range gaugeTestMarks {
		gaugeTestShines(t, made, mark.path, mark.at, maths.RGB(0, 0, 2))
	}
}

// TestWithNoRoleEveryMarkAndNeedleShinesInItsOwnColour
//
//	tests: gaugeWorn
//	behaviour: with no Role the marks shine white and the needle green, each times the Level
//	anti-test of: TestWithARoleEveryMarkAndNeedleShinesInThatRolesColour
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.with_no_role_every_mark_and_needle_shines_in_its_own_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithNoRoleEveryMarkAndNeedleShinesInItsOwnColour(t *testing.T) {
	// Ink is (1, 1, 1) and the needle (0, 1, 0), each doubled.
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	white, green := maths.RGB(2, 2, 2), maths.RGB(0, 2, 0)
	for _, mark := range gaugeTestMarks {
		want := white
		if strings.HasPrefix(mark.path, "needle") {
			want = green
		}
		gaugeTestShines(t, made, mark.path, mark.at, want)
	}
}

// TestTheCaseWellBezelTapeAndGlassNeverShine
//
//	tests: gaugeWorn
//	behaviour: under a Level and a Role the case, well, bezel, tape and glass have no Shine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_case_well_bezel_tape_and_glass_never_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheCaseWellBezelTapeAndGlassNeverShine(t *testing.T) {
	for _, light := range []cluster.Lighting{
		{Level: gaugeTestLevel},
		{Level: gaugeTestLevel, Role: "bezel"}} {
		made := gaugeTestLighted(light)
		for _, path := range []string{"case", "well", "bezel", "tape",
			"glass"} {
			if worn := gaugeTestWornOf(t, made, path); worn.Shine != nil {
				t.Errorf("%s shines with lighting %+v", path, light)
			}
		}
	}
}

// TestTheFaceShinesUnderTheLightingTheCaseDoesNotShineUnder
//
//	tests: gaugeWorn
//	behaviour: under a Level and a Role the face has a Shine in the same instrument as the case
//	anti-test of: TestTheCaseWellBezelTapeAndGlassNeverShine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_face_shines_under_the_lighting_the_case_does_not_shine_under
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFaceShinesUnderTheLightingTheCaseDoesNotShineUnder(
	t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel,
		Role: "bezel"})
	if worn := gaugeTestWornOf(t, made, "face"); worn.Shine == nil {
		t.Error("the face has no shine")
	}
}

// TestAReadoutsShineIsItsOwnWhateverTheLevel
//
//	tests: gaugeWorn
//	behaviour: a glowing panel shines the same half red under a Level of three as under none
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_readouts_shine_is_its_own_whatever_the_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutsShineIsItsOwnWhateverTheLevel(t *testing.T) {
	// The panel's own shine is (0.5, 0, 0), as its own test has it; the
	// instrument's Level of 3 does not make it (1.5, 0, 0).
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestOtherLevel})
	gaugeTestShines(t, made, "readout", maths.Vec{}, maths.RGB(0.5, 0, 0))
}

// TestADarkeningReadoutStillShinesNothingUnderALevel
//
//	tests: gaugeWorn
//	behaviour: a panel that darkens has no Shine under a Level, as with none
//	anti-test of: TestAReadoutsShineIsItsOwnWhateverTheLevel
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_darkening_readout_still_shines_nothing_under_a_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADarkeningReadoutStillShinesNothingUnderALevel(t *testing.T) {
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestOtherLevel})
	made.Readouts[0].Panel = gaugeTestPanel(true, maths.RGB(.5, 0, 0))
	if worn := gaugeTestWornOf(t, made, "readout"); worn.Shine != nil {
		t.Errorf("a darkening panel shines %v", worn.Shine)
	}
}

// TestAnInsetWithNoLevelOfItsOwnIsLitByTheOuterLighting
//
//	tests: gaugeWorn
//	behaviour: an inset's needle shines the outer Level, in its own colour, when it has none
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_no_level_of_its_own_is_lit_by_the_outer_lighting
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithNoLevelOfItsOwnIsLitByTheOuterLighting(t *testing.T) {
	// The inset takes the outer scheme, whose needle is (0, 1, 0), and
	// the outer Level of 2.
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	gaugeTestShines(t, made, "manifold/mp/hand", gaugeTestHandAt,
		maths.RGB(0, 2, 0))
}

// TestAnInsetWithALevelOfItsOwnKeepsIt
//
//	tests: gaugeWorn
//	behaviour: an inset's needle shines its own Level and Role, not the outer ones
//	anti-test of: TestAnInsetWithNoLevelOfItsOwnIsLitByTheOuterLighting
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_level_of_its_own_keeps_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithALevelOfItsOwnKeepsIt(t *testing.T) {
	// The inset's own Level of 3 and role bezel, (0, 0, 1), give
	// (0, 0, 3), whatever the outer Level of 2 and no role.
	made := gaugeTestLighted(cluster.Lighting{Level: gaugeTestLevel})
	made.Insets[0].Of.Lighting = cluster.Lighting{
		Level: gaugeTestOtherLevel, Role: "bezel"}
	gaugeTestShines(t, made, "manifold/mp/hand", gaugeTestHandAt,
		maths.RGB(0, 0, 3))
}

// TestAnInsetThatLightsItselfInsideAnInstrumentWithNoLightingShines
//
//	tests: gaugeWorn
//	behaviour: an inset with its own Level shines though the outer instrument has no lighting
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_that_lights_itself_inside_an_instrument_with_no_lighting_shines
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetThatLightsItselfInsideAnInstrumentWithNoLightingShines(
	t *testing.T) {
	made := gaugeTestFull()
	made.Insets[0].Of.Lighting = cluster.Lighting{Level: gaugeTestOtherLevel}
	gaugeTestShines(t, made, "manifold/mp/hand", gaugeTestHandAt,
		maths.RGB(0, 3, 0))
	// The outer needle is not lit by the inset's lighting.
	if worn := gaugeTestWornOf(t, made, "needle/hand"); worn.Shine != nil {
		t.Errorf("the outer needle shines %v", worn.Shine)
	}
}

// TestAnInsetWithNoLightingInsideAnInstrumentWithNoneDoesNotShine
//
//	tests: gaugeWorn
//	behaviour: neither the inset's needle nor the outer one shines when there is no lighting
//	anti-test of: TestAnInsetThatLightsItselfInsideAnInstrumentWithNoLightingShines
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_no_lighting_inside_an_instrument_with_none_does_not_shine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithNoLightingInsideAnInstrumentWithNoneDoesNotShine(
	t *testing.T) {
	made := gaugeTestFull()
	for _, path := range []string{"manifold/mp/hand", "needle/hand"} {
		if worn := gaugeTestWornOf(t, made, path); worn.Shine != nil {
			t.Errorf("%s shines %v", path, worn.Shine)
		}
	}
}

// gaugeTestTwoNeedles is the base gauge with a second needle, named
// "second", and a Lighting with a Level.
func gaugeTestTwoNeedles() cluster.Instrument {
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Needles = append(made.Needles, gaugeTestNeedle("second"))
		made.Lighting = cluster.Lighting{Level: gaugeTestLevel}
	})
}

// TestTwoNeedlesHubsOfOneRoleStillShareAMaterialUnderALevel
//
//	tests: gaugeWorn
//	behaviour: under a Level two hubs, which do not shine, are given the same material pointer
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.two_needles_hubs_of_one_role_still_share_a_material_under_a_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoNeedlesHubsOfOneRoleStillShareAMaterialUnderALevel(
	t *testing.T) {
	made := gaugeTestTwoNeedles()
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	shared := map[string]*thing.Material{}
	var worn [2]*thing.Material
	for i, path := range []string{"needle/hub", "second/hub"} {
		var err error
		worn[i], err = gaugeWorn(made, gaugeTestFind(t, solids, path),
			movers, gaugeTestOutliner{}, shared)
		if err != nil {
			t.Fatalf("gaugeWorn %s: %v", path, err)
		}
	}
	if worn[0] != worn[1] {
		t.Error("two hubs of one role have two materials under a Level")
	}
}

// TestAHubAndAHandOfOneRoleDoNotShareAMaterialUnderALevel
//
//	tests: gaugeWorn
//	behaviour: under a Level a hand that shines and a hub that does not are given different materials
//	anti-test of: TestTwoNeedlesHubsOfOneRoleStillShareAMaterialUnderALevel
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_hub_and_a_hand_of_one_role_do_not_share_a_material_under_a_level
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHubAndAHandOfOneRoleDoNotShareAMaterialUnderALevel(
	t *testing.T) {
	made := gaugeTestTwoNeedles()
	movers := gaugeTestMovers(t, made)
	solids := gaugeTestLay(t, made)
	shared := map[string]*thing.Material{}
	var worn [2]*thing.Material
	for i, path := range []string{"needle/hub", "needle/hand"} {
		var err error
		worn[i], err = gaugeWorn(made, gaugeTestFind(t, solids, path),
			movers, gaugeTestOutliner{}, shared)
		if err != nil {
			t.Fatalf("gaugeWorn %s: %v", path, err)
		}
	}
	if worn[0] == worn[1] {
		t.Error("a hub and a hand share a material under a Level")
	}
	if worn[0].Shine != nil || worn[1].Shine == nil {
		t.Errorf("hub shine %v and hand shine %v, want none and one",
			worn[0].Shine, worn[1].Shine)
	}
}

// gaugeTestOwnScheme is a scheme for an inset, of the roles face and
// ink and those given, each colour written in digits.
func gaugeTestOwnScheme(more map[string]string) cluster.Scheme {
	roles := map[string]string{"face": "#00ff00", "ink": "#ffffff"}
	maps.Copy(roles, more)
	return cluster.Scheme{Name: "own", Roles: roles}
}

// gaugeTestInsetLit is the instrument of an inset with a counter of
// four faces, with a scheme of its own that has the roles given besides
// face and ink, set in a gauge lit at Level 2 in the role bezel.
func gaugeTestInsetLit(more map[string]string) cluster.Instrument {
	made := gaugeTestInset(4, gaugeTestOwnScheme(more))
	made.Lighting = cluster.Lighting{Level: gaugeTestLevel, Role: "bezel"}
	return made
}

// TestAnInsetWithASchemeThatLacksTheOuterRoleIsRefused
//
//	tests: gaugeWorn
//	behaviour: an inset lit by an outer Role that its own scheme lacks has no material and an error
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_scheme_that_lacks_the_outer_role_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithASchemeThatLacksTheOuterRoleIsRefused(t *testing.T) {
	made := gaugeTestInsetLit(nil)
	solids := gaugeTestLay(t, made)
	worn, err := gaugeWorn(made, gaugeTestFind(t, solids, "small/ctr/0"),
		gaugeTestMovers(t, made), gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err == nil {
		t.Errorf("an inset with no bezel role was lit in it: %v", worn)
	}
}

// TestAnInsetWithASchemeThatHasTheOuterRoleShinesInItsColour
//
//	tests: gaugeWorn
//	behaviour: an inset lit by an outer Role that its own scheme has shines that scheme's colour
//	anti-test of: TestAnInsetWithASchemeThatLacksTheOuterRoleIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.an_inset_with_a_scheme_that_has_the_outer_role_shines_in_its_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetWithASchemeThatHasTheOuterRoleShinesInItsColour(
	t *testing.T) {
	// The inset's own bezel is "#ff00ff", (1, 0, 1), so at Level 2 the
	// shine on its drum's character, the middle of which is at the
	// drum's radius out at angle nought, is (2, 0, 2).
	made := gaugeTestInsetLit(map[string]string{"bezel": "#ff00ff"})
	gaugeTestShines(t, made, "small/ctr/0", maths.V(-0.0025, 0, 0),
		maths.RGB(2, 0, 2))
}

// The chart the chart tests start from, in millimetres. Each number was
// picked by the cockpit work, 2026-12-15, unless it says it is defined.
const (
	// gaugeTestChartName is the chart's name. Picked: any name without a
	// stroke, unlike every other part's here.
	gaugeTestChartName = "route"
	// gaugeTestChartSignal is the signal the chart reads. Picked: any name
	// the base bound does not give, so that a test binds it on purpose.
	gaugeTestChartSignal = "dist"
	// gaugeTestChartWell is the depth of the well a chart alone makes, in
	// millimetres. Worked by hand: the chart's plate is 0.5 thick with its
	// front a seat of 0.2 behind z nought, so its back is 0.7 behind, and
	// the well is a seat deeper: 0.9.
	gaugeTestChartWell = 0.9
	// gaugeTestChartJustShort and gaugeTestChartJustEnough are the depths
	// of a case a hundredth of a millimetre under and over the well of
	// 0.9 plus the floor of 1.0. Worked by hand: 1.89 and 1.91.
	gaugeTestChartJustShort  = 1.89
	gaugeTestChartJustEnough = 1.91
)

// gaugeTestChartOver is a signal that runs from nought to ten units over
// ten seconds. Picked by the cockpit work, 2026-12-15: at 2.5 s it is at
// 2.5 and at 10 s at ten, both exact in float64, so with a Per of two the
// strip has run 5 mm and 20 mm.
var gaugeTestChartOver = reading.Ramp{From: 0, To: 10,
	Over: 10 * time.Second}

// gaugeTestChart is a chart at (20, 15) with a window 10 wide and 16
// tall, a strip 60 long and a Per of 2 millimetres a unit, with nothing
// drawn on it.
func gaugeTestChart() cluster.Chart {
	return cluster.Chart{ID: gaugeTestChartName,
		Signal: gaugeTestChartSignal, Per: 2,
		At: artwork.Point{X: 20, Y: 15}, Wide: 10, Tall: 16, Long: 60}
}

// gaugeTestWithChart is the base gauge with the chart, after an edit.
func gaugeTestWithChart(edit func(*cluster.Chart)) cluster.Instrument {
	chart := gaugeTestChart()
	edit(&chart)
	return gaugeTestPlus(func(made *cluster.Instrument) {
		made.Charts = []cluster.Chart{chart}
	})
}

// gaugeTestChartBound is every signal the fixtures read, and the chart's
// signal bound to the one given.
func gaugeTestChartBound(distance reading.Signal) cluster.Bound {
	bound := gaugeTestBound()
	bound.Signals[gaugeTestChartSignal] = distance
	return bound
}

// gaugeTestChartMovers is the instrument's joints with the chart's signal
// bound to the one given, or a failed test.
func gaugeTestChartMovers(t *testing.T, made cluster.Instrument,
	distance reading.Signal) map[string]cluster.Mover {
	t.Helper()
	movers, err := made.Joints(gaugeTestChartBound(distance))
	if err != nil {
		t.Fatalf("the fixture's joints: %v", err)
	}
	return movers
}

// gaugeTestChartLay is the layout of an instrument with a chart, the
// chart's signal being the ramp, or a failed test.
func gaugeTestChartLay(t *testing.T, made cluster.Instrument) []gaugeSolid {
	t.Helper()
	solids, err := gaugeLayout(made, gaugeTestChartMovers(t, made,
		gaugeTestChartOver), 0)
	if err != nil {
		t.Fatalf("gaugeLayout: %v", err)
	}
	return solids
}

// gaugeTestChartWorn is the material the chart is given when its signal
// is the one given, or a failed test.
func gaugeTestChartWorn(t *testing.T, made cluster.Instrument,
	distance reading.Signal) *thing.Material {
	t.Helper()
	movers := gaugeTestChartMovers(t, made, distance)
	solids, err := gaugeLayout(made, movers, 0)
	if err != nil {
		t.Fatalf("gaugeLayout: %v", err)
	}
	part := gaugeTestFind(t, solids, gaugeTestChartName)
	worn, err := gaugeWorn(made, part, movers, gaugeTestOutliner{},
		map[string]*thing.Material{})
	if err != nil {
		t.Fatalf("gaugeWorn %s: %v", part.path, err)
	}
	return worn
}

// TestAChartIsAPlateAsBigAsItsWindowAtItsPlaceBehindTheFace
//
//	tests: gaugeLayout
//	behaviour: a chart is a box of its window's size, one plate thick, a seat behind z nought, printed as a chart
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_chart_is_a_plate_as_big_as_its_window_at_its_place_behind_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartIsAPlateAsBigAsItsWindowAtItsPlaceBehindTheFace(
	t *testing.T) {
	solids := gaugeTestChartLay(t, gaugeTestWithChart(func(*cluster.Chart) {}))
	plate := gaugeTestFind(t, solids, gaugeTestChartName)
	// The window is 10 wide and 16 tall and a plate is 0.5 thick: 0.010,
	// 0.016 and 0.0005 metres. Its front is a seat, 0.2 mm, behind z
	// nought, so its middle is 0.2 + 0.25 = 0.45 mm behind: z = -0.00045.
	// Its place is (20, 15) mm. With no Ground it is in the face role.
	gaugeTestShape(t, plate, "box", 0, 0, [3]float64{0.010, 0.016, 0.0005})
	gaugeTestAt(t, "chart origin", gaugeTestOrigin(plate), 0.020, 0.015,
		-0.00045)
	gaugeTestMillimetres(t, plate, 20, 15)
	if plate.role != "face" || plate.print != printChart ||
		plate.source != gaugeTestChartName {
		t.Errorf("role %q, print %d, source %q; want face, printChart %d, %q",
			plate.role, plate.print, plate.source, printChart,
			gaugeTestChartName)
	}
}

// TestAChartWithAGroundRoleIsAPlateOfThatRoleAndNotAsTallAsItsStrip
//
//	tests: gaugeLayout
//	behaviour: a chart whose Ground is the needle role has that role, and a plate 16 tall, not 60
//	anti-test of: TestAChartIsAPlateAsBigAsItsWindowAtItsPlaceBehindTheFace
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_chart_with_a_ground_role_is_a_plate_of_that_role_and_not_as_tall_as_its_strip
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartWithAGroundRoleIsAPlateOfThatRoleAndNotAsTallAsItsStrip(
	t *testing.T) {
	made := gaugeTestWithChart(func(c *cluster.Chart) { c.Ground = "needle" })
	plate := gaugeTestFind(t, gaugeTestChartLay(t, made), gaugeTestChartName)
	// The ground role is the plate's role, needle. The plate is the
	// window's 16 mm tall, 0.016 m, not the strip's 60 mm, 0.060 m.
	if plate.role != "needle" {
		t.Errorf("role %q, want needle", plate.role)
	}
	gaugeTestNear(t, "plate height", plate.solid.Size[1], 0.016)
}

// TestAChartsPlateIsOnNoFrameThatMoves
//
//	tests: gaugeLayout
//	behaviour: the chart's plate has one fixed frame and no joint, so it does not move
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_charts_plate_is_on_no_frame_that_moves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsPlateIsOnNoFrameThatMoves(t *testing.T) {
	plate := gaugeTestFind(t, gaugeTestChartLay(t,
		gaugeTestWithChart(func(*cluster.Chart) {})), gaugeTestChartName)
	if places := gaugeTestJoints(plate); len(places) != 0 {
		t.Errorf("the plate has joints in frames %v, want none", places)
	}
	if len(plate.frames) != 1 {
		t.Errorf("the plate has %d frames, want its one fixed place",
			len(plate.frames))
	}
}

// TestAChartsMoverIsAmongTheMoversThoughOnNoFrame
//
//	tests: gaugeLayout
//	behaviour: the chart is among the movers under its name, for its print to read
//	anti-test of: TestAChartsPlateIsOnNoFrameThatMoves
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_charts_mover_is_among_the_movers_though_on_no_frame
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartsMoverIsAmongTheMoversThoughOnNoFrame(t *testing.T) {
	movers := gaugeTestChartMovers(t,
		gaugeTestWithChart(func(*cluster.Chart) {}), gaugeTestChartOver)
	if movers[gaugeTestChartName] == nil {
		t.Errorf("there is no mover named %q among %v", gaugeTestChartName,
			slices.Sorted(maps.Keys(movers)))
	}
}

// gaugeTestChartLow is the chart set at (22, -12), clear of every hole
// the full fixture's face plate has: its window runs x 17 to 27 and y -20
// to -4, whose furthest corner is 33.6 mm from the middle.
func gaugeTestChartLow() cluster.Chart {
	chart := gaugeTestChart()
	chart.At = artwork.Point{X: 22, Y: -12}
	return chart
}

// gaugeTestFullWithCharts is the full fixture with the charts given.
func gaugeTestFullWithCharts(charts ...cluster.Chart) cluster.Instrument {
	made := gaugeTestFull()
	made.Charts = charts
	return made
}

// TestAChartIsLaidOutAfterTheReadoutsAndBeforeTheCards
//
//	tests: gaugeLayout
//	behaviour: the chart's solid comes straight after the readout's and straight before the card's
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_chart_is_laid_out_after_the_readouts_and_before_the_cards
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAChartIsLaidOutAfterTheReadoutsAndBeforeTheCards(t *testing.T) {
	paths := gaugeTestPaths(gaugeTestChartLay(t,
		gaugeTestFullWithCharts(gaugeTestChartLow())))
	readout := slices.Index(paths, "readout")
	chart := slices.Index(paths, gaugeTestChartName)
	card := slices.Index(paths, "card")
	if readout < 0 || chart != readout+1 || card != chart+1 {
		t.Errorf("readout at %d, chart at %d, card at %d in %v; want them "+
			"in a row", readout, chart, card, paths)
	}
}

// TestTwoChartsAreLaidOutInTheOrderTheyAreGiven
//
//	tests: gaugeLayout
//	behaviour: two charts are laid out one straight after the other, in the order they are written
//	anti-test of: TestAChartIsLaidOutAfterTheReadoutsAndBeforeTheCards
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.two_charts_are_laid_out_in_the_order_they_are_given
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTwoChartsAreLaidOutInTheOrderTheyAreGiven(t *testing.T) {
	second := gaugeTestChart()
	second.ID, second.At = "route-2", artwork.Point{X: -14, Y: 22}
	paths := gaugeTestPaths(gaugeTestChartLay(t,
		gaugeTestFullWithCharts(gaugeTestChartLow(), second)))
	first := slices.Index(paths, gaugeTestChartName)
	if first < 0 || slices.Index(paths, "route-2") != first+1 {
		t.Errorf("route at %d and route-2 at %d in %v; want route-2 right "+
			"after route", first, slices.Index(paths, "route-2"), paths)
	}
}

// TestTheWellOfAChartIsAsDeepAsItsPlatePlusASeat
//
//	tests: gaugeLayout
//	behaviour: a chart's plate reaches 0.7 mm behind z nought, so the well is 0.9 mm deep
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_well_of_a_chart_is_as_deep_as_its_plate_plus_a_seat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheWellOfAChartIsAsDeepAsItsPlatePlusASeat(t *testing.T) {
	solids := gaugeTestChartLay(t, gaugeTestWithChart(func(*cluster.Chart) {}))
	// Worked by hand: the plate's back is 0.2 + 0.5 = 0.7 mm behind z
	// nought, the well a seat more, 0.9 mm. The case, 30 mm deep, is 29.1
	// mm of that, its middle at (0.9 + 30) / 2 = 15.45 mm behind.
	ring := gaugeTestFind(t, solids, "well")
	gaugeTestShape(t, ring, "ring", 0.040, 0.0009, [3]float64{})
	shell := gaugeTestFind(t, solids, "case")
	gaugeTestShape(t, shell, "cylinder", 0.040, 0.0291, [3]float64{})
	gaugeTestAt(t, "case origin", gaugeTestOrigin(shell), 0, 0, -0.01545)
	gaugeTestNear(t, "well depth", gaugeTestWell(t, solids),
		gaugeTestChartWell*gaugeMetre)
}

// TestACaseNotAFloorDeeperThanAChartsWellIsRefused
//
//	tests: gaugeLayout
//	behaviour: a case 1.89 deep, a floor less a hundredth past the 0.9 well, is refused, and 1.91 is not
//	anti-test of: TestTheWellOfAChartIsAsDeepAsItsPlatePlusASeat
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.a_case_not_a_floor_deeper_than_a_charts_well_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseNotAFloorDeeperThanAChartsWellIsRefused(t *testing.T) {
	// Worked by hand: the well is 0.9 mm. A case 1.89 deep leaves 0.99, under
	// the floor of 1.0, and one 1.91 deep leaves 1.01, over it.
	short := gaugeTestWithChart(func(*cluster.Chart) {})
	short.Case.Depth = gaugeTestChartJustShort
	_, err := gaugeLayout(short, gaugeTestChartMovers(t, short,
		gaugeTestChartOver), 0)
	if err == nil || !errors.Is(err, cluster.ErrCluster) ||
		!strings.Contains(err.Error(), gaugeTestName) {
		t.Errorf("a case %v deep gave %v, want an ErrCluster naming %q",
			gaugeTestChartJustShort, err, gaugeTestName)
	}
	enough := short
	enough.Case.Depth = gaugeTestChartJustEnough
	if _, err := gaugeLayout(enough, gaugeTestChartMovers(t, enough,
		gaugeTestChartOver), 0); err != nil {
		t.Errorf("a case %v deep was refused: %v", gaugeTestChartJustEnough,
			err)
	}
}

// TestTheFacePlateHasAHoleForAChartAsBigAsItsWindow
//
//	tests: gaugeLayout
//	behaviour: with a chart the face plate is pierced by one square hole of the window's size at its place
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_face_plate_has_a_hole_for_a_chart_as_big_as_its_window
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFacePlateHasAHoleForAChartAsBigAsItsWindow(t *testing.T) {
	face := gaugeTestFind(t, gaugeTestChartLay(t,
		gaugeTestWithChart(func(*cluster.Chart) {})), "face")
	// Worked by hand: the hole is 10 by 16 mm about (20, 15) mm, in metres.
	if face.solid.Kind != mechanismPierced {
		t.Errorf("the face is a %q, want %q", face.solid.Kind,
			mechanismPierced)
	}
	gaugeTestHoles(t, face, []mechanismHole{{At: [2]float64{0.020, 0.015},
		Size: [2]float64{0.010, 0.016}}})
}

// TestTheFacePlateHasNoHoleForAChartThatIsNotThere
//
//	tests: gaugeLayout
//	behaviour: the base gauge, which has no chart or other opening, has a face plate with no hole
//	anti-test of: TestTheFacePlateHasAHoleForAChartAsBigAsItsWindow
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge.the_face_plate_has_no_hole_for_a_chart_that_is_not_there
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheFacePlateHasNoHoleForAChartThatIsNotThere(t *testing.T) {
	face := gaugeTestFind(t, gaugeTestLay(t, gaugeTestBase()), "face")
	if face.solid.Kind == mechanismPierced || len(face.solid.Holes) != 0 {
		t.Errorf("the face is a %q with %d holes, want a plain plate",
			face.solid.Kind, len(face.solid.Holes))
	}
}
