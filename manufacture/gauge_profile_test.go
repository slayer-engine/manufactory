// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

// These tests are written against the specification in gauge_profile.go
// and the guarded hooks in gadget_mechanism.go alone, before any body
// exists. The readings they rest on, where those leave a choice, are
// these.
//
// A signal bound from outside stands in for a written one of its name
// everywhere, so a written map naming that name reads the bound one.
// A map that gives only a least or only a most is refused. A diamond
// of signals, two naming one, is not a cycle. A signal's name must
// match a mechanism's name only when it is written, not when it is
// bound. A joint that gives what its kind does not use, such as a
// signal on a ball, is not tested. A drive's joint that gives any field
// only a gauge's joint has is refused and not ignored, as the
// coordinator asked. A value joint that gives any field a drive's joint takes, the linkage fields too, is
// refused, reading "nothing a drive's joint takes" as it says.
//
// A needle, a hub and a tail ride the turn alone, and the case, face,
// bezel and glass stand still, so a part's orientation is its joint's.
// An instrument node's parts are named under the node's id, a round
// case's bezel being the one part "bezel". Errors are checked for the
// text the specification says they carry: the node's path for an
// instrument, and the name of a signal or an attitude a joint or an
// instrument reads and nobody gives.

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/scale"
	reading "github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/manufactory/gadgets/assembly"
	"github.com/slayer-engine/scrith/maths"
)

// gaugeProfileTestSlop is how far two numbers may differ and be the
// same. Picked by the cluster work, 2026-12-15: far above the rounding
// of sines and cosines at one, and far below the smallest gap between
// two hand-worked answers these tests tell apart.
const gaugeProfileTestSlop = 1e-9

// gaugeProfileTestLoose is how far a flap's pose may be from the hand
// worked one. Picked by the cluster work, 2026-12-15: the flap finds
// when its face changed by halving twenty times, so its share of a fall
// is out by at most one in a million, which is about three millionths
// of a radian; this is thirty times that.
const gaugeProfileTestLoose = 1e-4

// gaugeProfileTestMilli is how many metres a millimetre is. Defined.
const gaugeProfileTestMilli = 0.001

// gaugeProfileTestHalf is sine of forty-five degrees, which is also its
// cosine. Defined: it is the square root of a half.
const gaugeProfileTestHalf = 0.7071067811865476

// gaugeProfileTestDial is a scale of nought to eight that spreads over
// two hundred and seventy degrees from minus one hundred and thirty
// five, so that four is straight up and eight is a hundred and thirty
// five degrees clockwise. Picked by the cluster work, 2026-12-15, as
// the sweep of a tachometer's dial.
const gaugeProfileTestDial = "{least: 0, most: 8, start: -135, travel: 270}"

// gaugeProfileTestHead is the start of every profile the tests write.
// Picked by the cluster work, 2026-12-15: the least that readMechanism
// requires besides sources or fiction and parts.
const gaugeProfileTestHead = `version: gadget-assembly/v1
name: gauge-profile-test
title: "A made-up gauge"
geometry-notes: "Picked for a test, not from any source."
`

// gaugeProfileTestFictionLine marks a profile as made up.
const gaugeProfileTestFictionLine = "fiction: true\n"

// gaugeProfileTestSourcesLine gives a profile a source, as a real one
// has. Picked by the cluster work, 2026-12-15: any address that begins
// with https is read.
const gaugeProfileTestSourcesLine = "sources: [\"https://example.org/gauge\"]\n"

// gaugeProfileTestTurn is a turn joint on the signal rpm and the dial.
const gaugeProfileTestTurn = "{kind: turn, signal: rpm, scale: " +
	gaugeProfileTestDial + "}"

// gaugeProfileTestScheme is the colours of the instruments the tests
// lay out: each role an instrument with a bezel, needles and a horizon
// asks for. Picked by the cluster work, 2026-12-15.
const gaugeProfileTestScheme = `scheme: {name: plain, roles: {face: "#202020", ink: "#f0f0f0", needle: "#ff6a00", bezel: "#101010", sky: "#3070c0", ground: "#805020"}}`

// gaugeProfileTestNeedle is one needle named rpm, reading the signal
// rpm over the dial, pivoted in the middle. Picked by the cluster work,
// 2026-12-15: it fits inside the round case below.
const gaugeProfileTestNeedle = "{id: rpm, signal: rpm, scale: " +
	gaugeProfileTestDial + ", pivot: {x: 0, y: 0}, length: 20, width: 2}"

// gaugeProfileTestNeedleTail is the same needle with a tail.
const gaugeProfileTestNeedleTail = "{id: rpm, signal: rpm, scale: " +
	gaugeProfileTestDial + ", pivot: {x: 0, y: 0}, length: 20, tail: 5, width: 2}"

// gaugeProfileTestNeedleEngine is the same needle named rpm, but
// reading a signal named engine-speed, so that a refusal saying the
// signal's name cannot be mistaken for one saying the needle's.
const gaugeProfileTestNeedleEngine = "{id: rpm, signal: engine-speed, scale: " +
	gaugeProfileTestDial + ", pivot: {x: 0, y: 0}, length: 20, width: 2}"

// gaugeProfileTestRound is a round case thirty millimetres in radius
// and ten deep, with no bezel. Picked by the cluster work, 2026-12-15.
const gaugeProfileTestRound = "{radius: 30, depth: 10}"

// gaugeProfileTestDeep is the same case thirty deep, deep enough for a
// ball of ten millimetres' radius or a drum of ten faces of a window
// eight tall behind the plate, with a well about 26 mm deep and a floor
// to spare. Picked by the cockpit work, 2026-12-15.
const gaugeProfileTestDeep = "{radius: 30, depth: 30}"

// gaugeProfileTestBezelled is the same case with a bezel two wide.
const gaugeProfileTestBezelled = "{radius: 30, depth: 10, bezel: 2}"

// gaugeProfileTestStill is a profile's signals: rpm held at four,
// which is the middle of the dial.
const gaugeProfileTestStill = "  rpm: {const: 4}\n"

// gaugeProfileTestClimb is a profile's signals: rpm climbing from four
// to eight over two seconds, the middle of the dial to its top.
const gaugeProfileTestClimb = "  rpm: {ramp: {from: 4, to: 8, start-s: 0, over-s: 2}}\n"

// gaugeProfileTestSecond is a time of one second to read poses at.
// Picked by the cluster work, 2026-12-15, as a plain time.
const gaugeProfileTestSecond = time.Second

// gaugeProfileTestProfile is a profile of a source line, signals and
// parts, each already written as the lines of its section.
func gaugeProfileTestProfile(source, signals, parts string) string {
	text := gaugeProfileTestHead + source
	if signals != "" {
		text += "signals:\n" + signals
	}
	return text + "parts:\n" + parts
}

// gaugeProfileTestFiction is a made-up profile of signals and parts.
func gaugeProfileTestFiction(signals, parts string) string {
	return gaugeProfileTestProfile(gaugeProfileTestFictionLine, signals, parts)
}

// gaugeProfileTestBlade is a part list of one thin box named blade, with
// what a node may say before its joint, and the joint, which is left
// out when it is empty. Picked by the cluster work, 2026-12-15: a box
// a centimetre wide and ten long, its middle at its own origin.
func gaugeProfileTestBlade(extras, joint string) string {
	if joint != "" {
		joint = "joint: " + joint + ", "
	}
	return "  - {id: blade, " + extras + joint +
		"solid: {kind: box, finish: board, size: [0.01, 0.1, 0.01]}}\n"
}

// gaugeProfileTestTach is an instrument node named id, with what a
// node may say before it, a case and the rest of the instrument. It is
// a flow mapping with no indent, to be put in a list.
func gaugeProfileTestTach(id, extras, caseText, content string) string {
	return "{id: " + id + ", " + extras + "instrument: {name: gauge-one, " +
		gaugeProfileTestScheme + ", case: " + caseText + ", " + content + "}}"
}

// gaugeProfileTestTachProfile is a made-up profile of one instrument
// node named tach, with the needle rpm unless the content says
// otherwise.
func gaugeProfileTestTachProfile(signals, extras, caseText, content string) string {
	return gaugeProfileTestFiction(signals, "  - "+
		gaugeProfileTestTach("tach", extras, caseText, content)+"\n")
}

// gaugeProfileTestNeedles is the content of an instrument with one
// needle.
func gaugeProfileTestNeedles(needle string) string {
	return "needles: [" + needle + "]"
}

// gaugeProfileTestRead reads a profile as a component, with
// ReadGadgetAssemblyWithSignals when bound is given and with
// ReadGadgetAssembly when it is not.
func gaugeProfileTestRead(raw string, bound *cluster.Bound,
	component string) (Kind, error) {
	if bound == nil {
		return ReadGadgetAssembly("profile.yaml", []byte(raw), component)
	}
	return ReadGadgetAssemblyWithSignals("profile.yaml", []byte(raw),
		component, nil, *bound)
}

// gaugeProfileTestProvider reads a profile and opens its assembly,
// ending the test when either is refused.
func gaugeProfileTestProvider(t *testing.T, raw string,
	bound *cluster.Bound, component string) assembly.Provider {
	t.Helper()
	row, err := gaugeProfileTestRead(raw, bound, component)
	if err != nil {
		t.Fatalf("a profile that should read was refused: %v\n%s", err, raw)
	}
	provider, err := GadgetAssemblyProvider(row)
	if err != nil {
		t.Fatalf("a profile that read has no assembly: %v", err)
	}
	return provider
}

// gaugeProfileTestPoses is where each part of a provider stands at a
// time, by its path.
func gaugeProfileTestPoses(t *testing.T, provider assembly.Provider,
	at time.Duration) map[string]maths.Subspace {
	t.Helper()
	solved, err := provider.PoseAt(at)
	if err != nil {
		t.Fatalf("no pose at %v: %v", at, err)
	}
	poses := make(map[string]maths.Subspace, len(solved.Parts))
	for _, part := range solved.Parts {
		poses[part.MeshID] = part.Pose
	}
	return poses
}

// gaugeProfileTestPosesOf reads a profile that has no bound signals and
// no component, and gives where its parts stand at a time.
func gaugeProfileTestPosesOf(t *testing.T, raw string,
	at time.Duration) map[string]maths.Subspace {
	t.Helper()
	return gaugeProfileTestPoses(t,
		gaugeProfileTestProvider(t, raw, nil, ""), at)
}

// gaugeProfileTestPart is the pose of one part, ending the test when
// there is no such part.
func gaugeProfileTestPart(t *testing.T, poses map[string]maths.Subspace,
	path string) maths.Subspace {
	t.Helper()
	pose, ok := poses[path]
	if !ok {
		t.Fatalf("no part %q among %v", path, gaugeProfileTestNames(poses))
	}
	return pose
}

// gaugeProfileTestNames is the paths of some poses, sorted.
func gaugeProfileTestNames(poses map[string]maths.Subspace) []string {
	names := make([]string, 0, len(poses))
	for name := range poses {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// gaugeProfileTestUp is where a pose sends the y axis, which is where a
// needle made pointing up points.
func gaugeProfileTestUp(pose maths.Subspace) maths.Vec {
	return pose.Orientation.Out(maths.V(0, 1, 0))
}

// gaugeProfileTestSameTurn is whether two poses turn every axis the
// same way, whatever each moves.
func gaugeProfileTestSameTurn(first, second maths.Subspace) bool {
	for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		if !first.Orientation.Out(axis).Near(second.Orientation.Out(axis),
			gaugeProfileTestSlop) {
			return false
		}
	}
	return true
}

// gaugeProfileTestFloat is a number as a pointer, as a profile's
// optional numbers are.
func gaugeProfileTestFloat(number float64) *float64 { return &number }

// gaugeProfileTestConst is a written signal that is a constant.
func gaugeProfileTestConst(number float64) mechanismSignal {
	return mechanismSignal{Const: gaugeProfileTestFloat(number)}
}

// gaugeProfileTestSignals is a profile's signals made ready, ending the
// test when it is refused.
func gaugeProfileTestSignals(t *testing.T, written map[string]mechanismSignal,
	bound map[string]reading.Signal) map[string]reading.Signal {
	t.Helper()
	got, err := profileSignals(written, bound)
	if err != nil {
		t.Fatalf("signals that should be ready were refused: %v", err)
	}
	return got
}

// gaugeProfileTestValue is a ready signal's value at a time, ending the
// test when there is no signal of the name.
func gaugeProfileTestValue(t *testing.T, got map[string]reading.Signal,
	name string, at time.Duration) float64 {
	t.Helper()
	found, ok := got[name]
	if !ok {
		t.Fatalf("no signal %q among the %d made", name, len(got))
	}
	return found.At(at)
}

// gaugeProfileTestWantValue ends the test when a ready signal's value
// at a time is not the one worked by hand.
func gaugeProfileTestWantValue(t *testing.T, got map[string]reading.Signal,
	name string, at time.Duration, want float64) {
	t.Helper()
	if value := gaugeProfileTestValue(t, got, name, at); math.Abs(value-want) > gaugeProfileTestSlop {
		t.Fatalf("signal %q at %v is %v, want %v", name, at, value, want)
	}
}

// gaugeProfileTestMentions ends the test unless err is not nil and
// says every one of the texts.
func gaugeProfileTestMentions(t *testing.T, what string, err error,
	texts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s was not refused", what)
	}
	for _, text := range texts {
		if !strings.Contains(err.Error(), text) {
			t.Fatalf("%s: the error does not say %q: %v", what, text, err)
		}
	}
}

// gaugeProfileTestAdjust is a text with the first of a piece of it
// changed, ending the test when the text has none of the piece, so a
// change that missed cannot pass for a refusal.
func gaugeProfileTestAdjust(t *testing.T, text, old, now string) string {
	t.Helper()
	if !strings.Contains(text, old) {
		t.Fatalf("the profile has no %q to change", old)
	}
	return strings.Replace(text, old, now, 1)
}

// gaugeProfileTestTurnNode is a node with a turn joint on the signal
// rpm over the dial, as valueFrame is given it.
func gaugeProfileTestTurnNode() mechanismNode {
	dial := scale.Scale{Least: 0, Most: 8, Start: -135, Travel: 270}
	return mechanismNode{ID: "blade", Joint: &mechanismJoint{Kind: jointTurn,
		Gauge: mechanismGauge{Signal: "rpm", Scale: &dial}}}
}

// gaugeProfileTestBoundSignals is the signals valueFrame is given: rpm
// at the top of the dial.
func gaugeProfileTestBoundSignals() map[string]reading.Signal {
	return map[string]reading.Signal{"rpm": reading.Const(8)}
}

// gaugeProfileTestBoundAttitudes is the attitudes valueFrame is given:
// one named horizon, level.
func gaugeProfileTestBoundAttitudes() map[string]reading.AttitudeSignal {
	return map[string]reading.AttitudeSignal{"horizon": reading.Posed{}}
}

// TestFollowsSignalIsTrueForEachKindThatFollowsAValue
//
//	tests: followsSignal
//	behaviour: a turn, a slide, a roll, a flap and a ball each follow a signal or an attitude
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.follows_signal_is_true_for_each_kind_that_follows_a_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFollowsSignalIsTrueForEachKindThatFollowsAValue(t *testing.T) {
	for _, kind := range []string{"turn", "slide", "roll", "flap", "ball"} {
		if !followsSignal(kind) {
			t.Errorf("a %q joint does not follow a signal", kind)
		}
	}
}

// TestFollowsSignalIsFalseForEachKindThatFollowsADrive
//
//	tests: followsSignal
//	behaviour: the drive joints, an empty kind and a misspelt kind follow no signal
//	anti-test of: TestFollowsSignalIsTrueForEachKindThatFollowsAValue
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.follows_signal_is_false_for_each_kind_that_follows_a_drive
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestFollowsSignalIsFalseForEachKindThatFollowsADrive(t *testing.T) {
	// The kinds jointFrame knows, a kind with no name, and the kinds
	// above with their capitals changed.
	for _, kind := range []string{"spin", "pulse", "rod", "piston",
		"radial-rod", "radial-piston", "planet-carrier", "planet-spin",
		"", "Turn", "ball ", "unknown"} {
		if followsSignal(kind) {
			t.Errorf("a %q joint follows a signal", kind)
		}
	}
}

// TestAFictionProfileWithNoSourcesIsRead
//
//	tests: ReadGadgetAssembly
//	behaviour: a profile that says fiction and gives no sources is read and has its part
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_fiction_profile_with_no_sources_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFictionProfileWithNoSourcesIsRead(t *testing.T) {
	raw := gaugeProfileTestFiction("", gaugeProfileTestBlade("", ""))
	poses := gaugeProfileTestPosesOf(t, raw, 0)
	if names := gaugeProfileTestNames(poses); !slices.Equal(names, []string{"blade"}) {
		t.Fatalf("a fiction profile's parts are %v, want just blade", names)
	}
}

// TestAFictionProfileThatAlsoGivesSourcesIsRefused
//
//	tests: ReadGadgetAssembly
//	behaviour: the same profile with a source as well as fiction is refused
//	anti-test of: TestAFictionProfileWithNoSourcesIsRead
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_fiction_profile_that_also_gives_sources_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFictionProfileThatAlsoGivesSourcesIsRefused(t *testing.T) {
	raw := gaugeProfileTestProfile(
		gaugeProfileTestFictionLine+gaugeProfileTestSourcesLine, "",
		gaugeProfileTestBlade("", ""))
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "fiction with sources", err)
}

// TestAProfileWithSourcesAndNoFictionIsStillRead
//
//	tests: ReadGadgetAssembly
//	behaviour: an ordinary sourced profile that does not say fiction is read as before
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_profile_with_sources_and_no_fiction_is_still_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWithSourcesAndNoFictionIsStillRead(t *testing.T) {
	raw := gaugeProfileTestProfile(gaugeProfileTestSourcesLine, "",
		gaugeProfileTestBlade("", ""))
	poses := gaugeProfileTestPosesOf(t, raw, 0)
	if names := gaugeProfileTestNames(poses); !slices.Equal(names, []string{"blade"}) {
		t.Fatalf("a sourced profile's parts are %v, want just blade", names)
	}
}

// TestAProfileWithNeitherSourcesNorFictionIsRefused
//
//	tests: ReadGadgetAssembly
//	behaviour: a profile with no sources that does not say fiction, or says it is not, is refused
//	anti-test of: TestAProfileWithSourcesAndNoFictionIsStillRead
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_profile_with_neither_sources_nor_fiction_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWithNeitherSourcesNorFictionIsRefused(t *testing.T) {
	for what, source := range map[string]string{
		"neither":       "",
		"fiction false": "fiction: false\n",
	} {
		raw := gaugeProfileTestProfile(source, "", gaugeProfileTestBlade("", ""))
		_, err := gaugeProfileTestRead(raw, nil, "")
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestARampIsHalfWayHalfWayThroughItsTime
//
//	tests: profileSignals
//	behaviour: a ramp from nought to ten over four seconds from one is five at three seconds
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ramp_is_half_way_half_way_through_its_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampIsHalfWayHalfWayThroughItsTime(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"climb": {Ramp: &mechanismRamp{From: 0, To: 10, StartS: 1, OverS: 4}},
	}, nil)
	// It starts at one second and takes four, so at three seconds it has
	// gone two of four, half the way from nought to ten: five.
	gaugeProfileTestWantValue(t, got, "climb", 3*time.Second, 5)
}

// TestARampIsAtItsEndsBeforeItStartsAndAfterItEnds
//
//	tests: profileSignals
//	behaviour: the same ramp is nought before it starts, a quarter of ten at two seconds, ten at its end
//	anti-test of: TestARampIsHalfWayHalfWayThroughItsTime
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ramp_is_at_its_ends_before_it_starts_and_after_it_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARampIsAtItsEndsBeforeItStartsAndAfterItEnds(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"climb": {Ramp: &mechanismRamp{From: 0, To: 10, StartS: 1, OverS: 4}},
	}, nil)
	for _, row := range []struct {
		at   time.Duration
		want float64
	}{
		{0, 0},                          // before it starts it is at its from
		{2 * time.Second, 2.5},          // one of four seconds gone: a quarter of ten
		{5 * time.Second, 10},           // the four seconds are gone exactly: its to
		{9 * time.Second, 10},           // long after, it stays at its to
		{time.Second / 2, 0},            // half a second in, still before it starts
		{time.Second, 0},                // at its start it has gone nought
		{3 * time.Second, 5},            // and it is half way between them
		{3500 * time.Millisecond, 6.25}, // two and a half of four: 6.25
	} {
		gaugeProfileTestWantValue(t, got, "climb", row.at, row.want)
	}
}

// TestATableIsReadBetweenItsPointsByLine
//
//	tests: profileSignals
//	behaviour: a table of zero, ten and thirty at nought, two and four seconds is five at one second
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_table_is_read_between_its_points_by_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableIsReadBetweenItsPointsByLine(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"steps": {Table: &mechanismTable{TimesS: []float64{0, 2, 4},
			Values: []float64{0, 10, 30}}},
	}, nil)
	// One second is half way from the point at nought to the one at two,
	// so half way from zero to ten: five. Three seconds is half way from
	// the point at two to the one at four, so half way from ten to
	// thirty: twenty.
	gaugeProfileTestWantValue(t, got, "steps", time.Second, 5)
	gaugeProfileTestWantValue(t, got, "steps", 3*time.Second, 20)
}

// TestATableHoldsItsFirstValueBeforeAndItsLastAfter
//
//	tests: profileSignals
//	behaviour: the same table is its first value before its first time and its last after its last
//	anti-test of: TestATableIsReadBetweenItsPointsByLine
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_table_holds_its_first_value_before_and_its_last_after
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATableHoldsItsFirstValueBeforeAndItsLastAfter(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"steps": {Table: &mechanismTable{TimesS: []float64{0, 2, 4},
			Values: []float64{0, 10, 30}}},
	}, nil)
	gaugeProfileTestWantValue(t, got, "steps", -time.Second, 0)
	gaugeProfileTestWantValue(t, got, "steps", 4*time.Second, 30)
	gaugeProfileTestWantValue(t, got, "steps", 9*time.Second, 30)
	// At a point it is the point's own value, which a line through
	// the neighbours does not give.
	gaugeProfileTestWantValue(t, got, "steps", 2*time.Second, 10)
}

// TestAMapThatClampsHoldsItsValueAtItsMost
//
//	tests: profileSignals
//	behaviour: ten scaled by a half and offset by one is six, held at a most of five
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_that_clamps_holds_its_value_at_its_most
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapThatClampsHoldsItsValueAtItsMost(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base": gaugeProfileTestConst(10),
		"held": {Map: &mechanismMap{Of: "base", Scale: 0.5, Offset: 1,
			Least: gaugeProfileTestFloat(0), Most: gaugeProfileTestFloat(5)}},
	}, nil)
	// Ten times a half is five, plus one is six, which is above the
	// most of five, so it is held at five.
	gaugeProfileTestWantValue(t, got, "held", 0, 5)
}

// TestAMapThatGivesNoLimitsDoesNotClamp
//
//	tests: profileSignals
//	behaviour: the same map with no least or most is six, not held at five
//	anti-test of: TestAMapThatClampsHoldsItsValueAtItsMost
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_that_gives_no_limits_does_not_clamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapThatGivesNoLimitsDoesNotClamp(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base": gaugeProfileTestConst(10),
		"free": {Map: &mechanismMap{Of: "base", Scale: 0.5, Offset: 1}},
	}, nil)
	// Ten times a half, plus one: six.
	gaugeProfileTestWantValue(t, got, "free", 0, 6)
}

// TestAMapThatClampsHoldsItsValueAtItsLeastEvenWhenThatIsNought
//
//	tests: profileSignals
//	behaviour: minus ten scaled by a half and offset by one is minus four, held at a least of nought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_that_clamps_holds_its_value_at_its_least_even_when_that_is_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapThatClampsHoldsItsValueAtItsLeastEvenWhenThatIsNought(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base": gaugeProfileTestConst(-10),
		"held": {Map: &mechanismMap{Of: "base", Scale: 0.5, Offset: 1,
			Least: gaugeProfileTestFloat(0), Most: gaugeProfileTestFloat(5)}},
	}, nil)
	// Minus ten times a half is minus five, plus one is minus four,
	// below the least of nought, so it is held at nought. A least of
	// nought is given, so it clamps.
	gaugeProfileTestWantValue(t, got, "held", 0, 0)
}

// TestAMapThatClampsLeavesAValueBetweenItsLimitsAlone
//
//	tests: profileSignals
//	behaviour: four scaled by a half and offset by one is three, inside nought and five, so unchanged
//	anti-test of: TestAMapThatClampsHoldsItsValueAtItsLeastEvenWhenThatIsNought
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_that_clamps_leaves_a_value_between_its_limits_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapThatClampsLeavesAValueBetweenItsLimitsAlone(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base": gaugeProfileTestConst(4),
		"held": {Map: &mechanismMap{Of: "base", Scale: 0.5, Offset: 1,
			Least: gaugeProfileTestFloat(0), Most: gaugeProfileTestFloat(5)}},
	}, nil)
	// Four times a half is two, plus one is three.
	gaugeProfileTestWantValue(t, got, "held", 0, 3)
}

// TestAMapThatGivesOnlyOneLimitIsRefused
//
//	tests: profileSignals
//	behaviour: a map that gives a least and no most, or a most and no least, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_that_gives_only_one_limit_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapThatGivesOnlyOneLimitIsRefused(t *testing.T) {
	for what, mapped := range map[string]mechanismMap{
		"least only": {Of: "base", Scale: 1, Least: gaugeProfileTestFloat(0)},
		"most only":  {Of: "base", Scale: 1, Most: gaugeProfileTestFloat(5)},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"base": gaugeProfileTestConst(1),
			"held": {Map: &mapped},
		}, nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestAMapThatGivesBothLimitsIsRead
//
//	tests: profileSignals
//	behaviour: a map that gives a least and a most together is read
//	anti-test of: TestAMapThatGivesOnlyOneLimitIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_that_gives_both_limits_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapThatGivesBothLimitsIsRead(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base": gaugeProfileTestConst(1),
		"held": {Map: &mechanismMap{Of: "base", Scale: 1,
			Least: gaugeProfileTestFloat(0), Most: gaugeProfileTestFloat(5)}},
	}, nil)
	gaugeProfileTestWantValue(t, got, "held", 0, 1)
}

// TestASumAddsItsMembers
//
//	tests: profileSignals
//	behaviour: a sum of signals holding two and three is five
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_sum_adds_its_members
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASumAddsItsMembers(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"two":   gaugeProfileTestConst(2),
		"three": gaugeProfileTestConst(3),
		"total": {Sum: []string{"two", "three"}},
	}, nil)
	// Two and three.
	gaugeProfileTestWantValue(t, got, "total", 0, 5)
}

// TestASumOfOneSignalIsThatSignal
//
//	tests: profileSignals
//	behaviour: a sum of the signal holding two alone is two, and of it twice is four
//	anti-test of: TestASumAddsItsMembers
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_sum_of_one_signal_is_that_signal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASumOfOneSignalIsThatSignal(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"two":    gaugeProfileTestConst(2),
		"single": {Sum: []string{"two"}},
		"double": {Sum: []string{"two", "two"}},
	}, nil)
	gaugeProfileTestWantValue(t, got, "single", 0, 2)
	gaugeProfileTestWantValue(t, got, "double", 0, 4)
}

// TestALagOfAConstantIsThatConstant
//
//	tests: profileSignals
//	behaviour: a lag of a signal holding seven is seven at three seconds
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_lag_of_a_constant_is_that_constant
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagOfAConstantIsThatConstant(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base":   gaugeProfileTestConst(7),
		"steady": {Lag: &mechanismLag{Of: "base", TauS: 1}},
	}, nil)
	// It starts at seven and never has anywhere to go.
	gaugeProfileTestWantValue(t, got, "steady", 3*time.Second, 7)
}

// TestALagOfARampTrailsTheRampItFollows
//
//	tests: profileSignals
//	behaviour: a lag of two seconds on a unit ramp is about two below it, and starts level with it
//	anti-test of: TestALagOfAConstantIsThatConstant
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_lag_of_a_ramp_trails_the_ramp_it_follows
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALagOfARampTrailsTheRampItFollows(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"base":   {Ramp: &mechanismRamp{From: 0, To: 10, OverS: 10}},
		"behind": {Lag: &mechanismLag{Of: "base", TauS: 2}},
	}, nil)
	gaugeProfileTestWantValue(t, got, "behind", 0, 0)
	// A first order lag of two seconds on a ramp of one a second is
	// five less two times one less e to the minus two and a half
	// at five seconds: 5 - 2 * (1 - 0.0821) = 3.164. Its steps are a
	// tenth of the lag, which moves that by about a tenth, so it is
	// picked as between 2.9 and 3.5. A lag of the wrong unit is nowhere
	// near.
	const least, most = 2.9, 3.5
	value := gaugeProfileTestValue(t, got, "behind", 5*time.Second)
	if value < least || value > most {
		t.Fatalf("a lag of two seconds on a ramp is %v at five seconds, "+
			"want between %v and %v", value, least, most)
	}
}

// TestAWobbleStaysWithinItsAmplitudeAndDoesNotStandStill
//
//	tests: profileSignals
//	behaviour: a wobble of amplitude two never leaves two either side of nought, and does move
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_wobble_stays_within_its_amplitude_and_does_not_stand_still
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleStaysWithinItsAmplitudeAndDoesNotStandStill(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"shake": {Wobble: &mechanismWobble{Amplitude: 2, Hz: 1, Seed: 7}},
	}, nil)
	// A hundred times a little over a third of a second apart are some
	// thirty seven periods of one hertz. The draws are even between
	// minus two and two, so that none is beyond half of two is as
	// unlikely as a quarter to the thirty seventh.
	const samples, apart, quiet = 100, 370 * time.Millisecond, 1.0
	most := 0.0
	for i := range samples {
		value := gaugeProfileTestValue(t, got, "shake", time.Duration(i)*apart)
		if math.Abs(value) > 2+gaugeProfileTestSlop {
			t.Fatalf("a wobble of amplitude 2 is %v at sample %d", value, i)
		}
		most = max(most, math.Abs(value))
	}
	if most <= quiet/2 {
		t.Fatalf("a wobble of amplitude 2 never goes beyond %v over %d samples", most, samples)
	}
}

// TestAWobbleWithNoFrequencyIsRefused
//
//	tests: profileSignals
//	behaviour: a wobble that gives no hz, or a hz below nought, or an amplitude below nought is refused
//	anti-test of: TestAWobbleStaysWithinItsAmplitudeAndDoesNotStandStill
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_wobble_with_no_frequency_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWobbleWithNoFrequencyIsRefused(t *testing.T) {
	for what, wobble := range map[string]mechanismWobble{
		"no hz":              {Amplitude: 2},
		"hz below nought":    {Amplitude: 2, Hz: -1},
		"negative amplitude": {Amplitude: -2, Hz: 1},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"shake": {Wobble: &wobble}}, nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestTheSeedOfAWobbleChangesWhatItDoes
//
//	tests: profileSignals
//	behaviour: two wobbles that differ only in their seeds differ somewhere over a hundred samples
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_seed_of_a_wobble_changes_what_it_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSeedOfAWobbleChangesWhatItDoes(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"one": {Wobble: &mechanismWobble{Amplitude: 2, Hz: 1, Seed: 1}},
		"two": {Wobble: &mechanismWobble{Amplitude: 2, Hz: 1, Seed: 2}},
	}, nil)
	const samples, apart = 100, 370 * time.Millisecond
	for i := range samples {
		at := time.Duration(i) * apart
		first := gaugeProfileTestValue(t, got, "one", at)
		second := gaugeProfileTestValue(t, got, "two", at)
		if math.Abs(first-second) > gaugeProfileTestSlop {
			return
		}
	}
	t.Fatalf("seeds 1 and 2 gave the same wobble at every one of %d samples", samples)
}

// TestTheSameSeedGivesTheSameWobbleEveryTime
//
//	tests: profileSignals
//	behaviour: two wobbles with one seed agree at every sample, and one wobble agrees with itself
//	anti-test of: TestTheSeedOfAWobbleChangesWhatItDoes
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_same_seed_gives_the_same_wobble_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameSeedGivesTheSameWobbleEveryTime(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"one":  {Wobble: &mechanismWobble{Amplitude: 2, Hz: 1, Seed: 1}},
		"same": {Wobble: &mechanismWobble{Amplitude: 2, Hz: 1, Seed: 1}},
	}, nil)
	const samples, apart = 100, 370 * time.Millisecond
	for i := range samples {
		at := time.Duration(i) * apart
		first := gaugeProfileTestValue(t, got, "one", at)
		if second := gaugeProfileTestValue(t, got, "same", at); first != second {
			t.Fatalf("seed 1 gave %v and then %v at %v", first, second, at)
		}
		if again := gaugeProfileTestValue(t, got, "one", at); first != again {
			t.Fatalf("one wobble gave %v and then %v at %v", first, again, at)
		}
	}
}

// TestASignalWithMoreThanOneFormIsRefused
//
//	tests: profileSignals
//	behaviour: a written signal that gives a const and a sum, a ramp and a table, or two more is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_with_more_than_one_form_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalWithMoreThanOneFormIsRefused(t *testing.T) {
	one := gaugeProfileTestFloat(1)
	for what, both := range map[string]mechanismSignal{
		"const and sum":  {Const: one, Sum: []string{"other"}},
		"ramp and table": {Ramp: &mechanismRamp{To: 1, OverS: 1}, Table: &mechanismTable{TimesS: []float64{0}, Values: []float64{1}}},
		"const and map":  {Const: one, Map: &mechanismMap{Of: "other", Scale: 1}},
		"wobble and lag": {Wobble: &mechanismWobble{Amplitude: 1, Hz: 1}, Lag: &mechanismLag{Of: "other", TauS: 1}},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"both":  both,
			"other": gaugeProfileTestConst(2),
		}, nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestASignalWithExactlyOneFormIsRead
//
//	tests: profileSignals
//	behaviour: each of those forms alone is read, so that it is the second form that was refused
//	anti-test of: TestASignalWithMoreThanOneFormIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_with_exactly_one_form_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalWithExactlyOneFormIsRead(t *testing.T) {
	one := gaugeProfileTestFloat(1)
	for what, alone := range map[string]mechanismSignal{
		"const":  {Const: one},
		"sum":    {Sum: []string{"other"}},
		"ramp":   {Ramp: &mechanismRamp{To: 1, OverS: 1}},
		"table":  {Table: &mechanismTable{TimesS: []float64{0}, Values: []float64{1}}},
		"map":    {Map: &mechanismMap{Of: "other", Scale: 1}},
		"wobble": {Wobble: &mechanismWobble{Amplitude: 1, Hz: 1}},
		"lag":    {Lag: &mechanismLag{Of: "other", TauS: 1}},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"alone": alone, "other": gaugeProfileTestConst(2),
		}, nil)
		if err != nil {
			t.Errorf("a %s signal alone was refused: %v", what, err)
		}
	}
}

// TestASignalWithNoFormIsRefused
//
//	tests: profileSignals
//	behaviour: a written signal that gives no form at all is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_with_no_form_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalWithNoFormIsRefused(t *testing.T) {
	_, err := profileSignals(map[string]mechanismSignal{"empty": {}}, nil)
	gaugeProfileTestMentions(t, "a signal with no form", err)
}

// TestASignalThatIsAConstantOfNoughtIsAForm
//
//	tests: profileSignals
//	behaviour: a signal whose only form is a const of nought is read and is nought
//	anti-test of: TestASignalWithNoFormIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_that_is_a_constant_of_nought_is_a_form
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalThatIsAConstantOfNoughtIsAForm(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"nought": gaugeProfileTestConst(0)}, nil)
	gaugeProfileTestWantValue(t, got, "nought", 0, 0)
}

// TestASignalThatDoesNotValidateIsRefused
//
//	tests: profileSignals
//	behaviour: a ramp over below nought, a table of unequal lengths and a lag of no time are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_that_does_not_validate_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalThatDoesNotValidateIsRefused(t *testing.T) {
	for what, bad := range map[string]mechanismSignal{
		"ramp over below nought": {Ramp: &mechanismRamp{To: 1, OverS: -1}},
		"table of unequal lengths": {Table: &mechanismTable{
			TimesS: []float64{0, 1}, Values: []float64{1}}},
		"table times that do not rise": {Table: &mechanismTable{
			TimesS: []float64{1, 1}, Values: []float64{1, 2}}},
		"lag of no time": {Lag: &mechanismLag{Of: "other"}},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"bad": bad, "other": gaugeProfileTestConst(2)}, nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestASignalAtTheEdgeOfWhatValidatesIsRead
//
//	tests: profileSignals
//	behaviour: a ramp over nought, a table of one point and a lag of a microsecond are read
//	anti-test of: TestASignalThatDoesNotValidateIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_at_the_edge_of_what_validates_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalAtTheEdgeOfWhatValidatesIsRead(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"jump":  {Ramp: &mechanismRamp{From: 0, To: 3, StartS: 1}},
		"point": {Table: &mechanismTable{TimesS: []float64{0}, Values: []float64{4}}},
		"quick": {Lag: &mechanismLag{Of: "jump", TauS: 1e-6}},
	}, nil)
	// A ramp over nought seconds is its from until its start and its to
	// from then on.
	gaugeProfileTestWantValue(t, got, "jump", time.Second/2, 0)
	gaugeProfileTestWantValue(t, got, "jump", time.Second, 3)
	gaugeProfileTestWantValue(t, got, "point", 5*time.Second, 4)
}

// TestAMapASumOrALagNamingNoSuchSignalIsRefused
//
//	tests: profileSignals
//	behaviour: a map, a sum or a lag naming a signal that is neither written nor bound is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_a_sum_or_a_lag_naming_no_such_signal_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapASumOrALagNamingNoSuchSignalIsRefused(t *testing.T) {
	for what, naming := range map[string]mechanismSignal{
		"map":                 {Map: &mechanismMap{Of: "ghost", Scale: 1}},
		"sum":                 {Sum: []string{"ghost"}},
		"sum with a real one": {Sum: []string{"real", "ghost"}},
		"lag":                 {Lag: &mechanismLag{Of: "ghost", TauS: 1}},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"naming": naming, "real": gaugeProfileTestConst(1)}, nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestAMapASumOrALagMayNameASignalOnlyBoundFromOutside
//
//	tests: profileSignals
//	behaviour: the same forms naming a signal that is only bound are read, and read its value
//	anti-test of: TestAMapASumOrALagNamingNoSuchSignalIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_map_a_sum_or_a_lag_may_name_a_signal_only_bound_from_outside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMapASumOrALagMayNameASignalOnlyBoundFromOutside(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"mapped": {Map: &mechanismMap{Of: "ghost", Scale: 2}},
		"summed": {Sum: []string{"real", "ghost"}},
		"lagged": {Lag: &mechanismLag{Of: "ghost", TauS: 1}},
		"real":   gaugeProfileTestConst(1),
	}, map[string]reading.Signal{"ghost": reading.Const(4)})
	// Four doubled; one and four; a lag of a constant four.
	gaugeProfileTestWantValue(t, got, "mapped", 0, 8)
	gaugeProfileTestWantValue(t, got, "summed", 0, 5)
	gaugeProfileTestWantValue(t, got, "lagged", 2*time.Second, 4)
}

// TestSignalsThatNameEachOtherOrThemselvesAreRefused
//
//	tests: profileSignals
//	behaviour: two maps of each other, a map of itself and a ring of three are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.signals_that_name_each_other_or_themselves_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSignalsThatNameEachOtherOrThemselvesAreRefused(t *testing.T) {
	mapOf := func(name string) mechanismSignal {
		return mechanismSignal{Map: &mechanismMap{Of: name, Scale: 1}}
	}
	for what, written := range map[string]map[string]mechanismSignal{
		"two of each other": {"a": mapOf("b"), "b": mapOf("a")},
		"one of itself":     {"a": mapOf("a")},
		"a sum of itself":   {"a": {Sum: []string{"a"}}},
		"a lag of itself":   {"a": {Lag: &mechanismLag{Of: "a", TauS: 1}}},
		"a ring of three":   {"a": mapOf("b"), "b": mapOf("c"), "c": mapOf("a")},
	} {
		_, err := profileSignals(written, nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestSignalsThatNameOthersInAChainOrADiamondAreRead
//
//	tests: profileSignals
//	behaviour: a chain of maps ending in a const and two signals sharing one are read and valued
//	anti-test of: TestSignalsThatNameEachOtherOrThemselvesAreRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.signals_that_name_others_in_a_chain_or_a_diamond_are_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSignalsThatNameOthersInAChainOrADiamondAreRead(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"a": {Map: &mechanismMap{Of: "b", Scale: 2}},
		"b": {Map: &mechanismMap{Of: "c", Scale: 3}},
		"c": gaugeProfileTestConst(5),
		// Two signals both naming c, and one summing them: no ring.
		"left":  {Map: &mechanismMap{Of: "c", Scale: 1}},
		"right": {Map: &mechanismMap{Of: "c", Scale: 1}},
		"both":  {Sum: []string{"left", "right"}},
	}, nil)
	// c is five, b is three of it, fifteen, and a is two of that, thirty.
	gaugeProfileTestWantValue(t, got, "a", 0, 30)
	// Each of left and right is five, and their sum ten.
	gaugeProfileTestWantValue(t, got, "both", 0, 10)
}

// TestABoundSignalWinsOverAWrittenOneOfItsName
//
//	tests: profileSignals
//	behaviour: a bound signal of a written signal's name is the one read, by name and by a map of it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_bound_signal_wins_over_a_written_one_of_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoundSignalWinsOverAWrittenOneOfItsName(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"speed":  gaugeProfileTestConst(1),
		"echoed": {Map: &mechanismMap{Of: "speed", Scale: 1}},
	}, map[string]reading.Signal{"speed": reading.Const(9)})
	// The bound nine, not the written one; and a map of it follows it.
	gaugeProfileTestWantValue(t, got, "speed", 0, 9)
	gaugeProfileTestWantValue(t, got, "echoed", 0, 9)
}

// TestABoundSignalOfAnotherNameLeavesTheWrittenOneAlone
//
//	tests: profileSignals
//	behaviour: a bound signal of another name is added and the written signal is still its own value
//	anti-test of: TestABoundSignalWinsOverAWrittenOneOfItsName
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_bound_signal_of_another_name_leaves_the_written_one_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoundSignalOfAnotherNameLeavesTheWrittenOneAlone(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"speed":  gaugeProfileTestConst(1),
		"echoed": {Map: &mechanismMap{Of: "speed", Scale: 1}},
	}, map[string]reading.Signal{"height": reading.Const(4)})
	gaugeProfileTestWantValue(t, got, "speed", 0, 1)
	gaugeProfileTestWantValue(t, got, "echoed", 0, 1)
	// The bound one is among the ready ones, for joints to name.
	gaugeProfileTestWantValue(t, got, "height", 0, 4)
}

// TestASignalNamedWithCapitalsOrAnUnderscoreIsRefused
//
//	tests: profileSignals
//	behaviour: a written signal named Rpm, or rpm_1, or with a space, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_named_with_capitals_or_an_underscore_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalNamedWithCapitalsOrAnUnderscoreIsRefused(t *testing.T) {
	for _, name := range []string{"Rpm", "rpm_1", "rpm 1"} {
		_, err := profileSignals(map[string]mechanismSignal{
			name: gaugeProfileTestConst(1)}, nil)
		gaugeProfileTestMentions(t, fmt.Sprintf("a signal named %q", name), err)
	}
}

// TestASignalNamedInLowerCaseDigitsAndHyphensIsRead
//
//	tests: profileSignals
//	behaviour: written signals named rpm-2, a and x9 are read
//	anti-test of: TestASignalNamedWithCapitalsOrAnUnderscoreIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_named_in_lower_case_digits_and_hyphens_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalNamedInLowerCaseDigitsAndHyphensIsRead(t *testing.T) {
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"rpm-2": gaugeProfileTestConst(1),
		"a":     gaugeProfileTestConst(2),
		"x9":    gaugeProfileTestConst(3),
	}, nil)
	gaugeProfileTestWantValue(t, got, "rpm-2", 0, 1)
	gaugeProfileTestWantValue(t, got, "a", 0, 2)
	gaugeProfileTestWantValue(t, got, "x9", 0, 3)
}

// gaugeProfileTestForm is one form of signal as a profile writes it,
// what it should be at a time, and the same form with one key
// misspelt. Within is how far from the want a value may be, nought
// meaning to the slop alone.
type gaugeProfileTestForm struct {
	name   string
	right  string
	wrong  string
	at     time.Duration
	want   float64
	within float64
}

// gaugeProfileTestForms are the forms of signal, each as the profile
// writes it, worked by hand. The signals base, at ten, and other, at
// two and a half, are written beside them. Picked by the cluster work,
// 2026-12-15.
var gaugeProfileTestForms = []gaugeProfileTestForm{
	{"const", "{const: 3}", "{konst: 3}", 0, 3, 0},
	// Three seconds is two of the four seconds it takes from one: half.
	{"ramp", "{ramp: {from: 0, to: 10, start-s: 1, over-s: 4}}",
		"{ramp: {from: 0, to: 10, start-s: 1, over: 4}}", 3 * time.Second, 5, 0},
	// Half way between the points at two and four seconds: ten to thirty.
	{"table", "{table: {times-s: [0, 2, 4], values: [0, 10, 30]}}",
		"{table: {times: [0, 2, 4], values: [0, 10, 30]}}", 3 * time.Second, 20, 0},
	// Ten times a half, plus one, is six, held at five.
	{"map", "{map: {of: base, scale: 0.5, offset: 1, least: 0, most: 5}}",
		"{map: {of: base, scale: 0.5, offset: 1, min: 0, most: 5}}", 0, 5, 0},
	{"sum", "{sum: [base, other]}", "{sums: [base, other]}", 0, 12.5, 0},
	// Never further than its amplitude of two from nought.
	{"wobble", "{wobble: {amplitude: 2, hz: 1, seed: 7}}",
		"{wobble: {amplitude: 2, hertz: 1, seed: 7}}", 3300 * time.Millisecond, 0, 2},
	// A lag of a constant is the constant.
	{"lag", "{lag: {of: base, tau-s: 2, start-s: 0, step-s: 0.1}}",
		"{lag: {of: base, tau: 2, start-s: 0, step-s: 0.1}}", 5 * time.Second, 10, 0},
}

// gaugeProfileTestFormProfile is a profile whose signal x is a form, and
// whose slide follows x over a scale in which the signal's value is its
// own place in millimetres. Picked by the cluster work, 2026-12-15:
// a scale of minus a thousand to a thousand over two thousand
// millimetres from minus a thousand puts a value where it reads.
func gaugeProfileTestFormProfile(form string) string {
	return gaugeProfileTestFiction("  base: {const: 10}\n  other: {const: 2.5}\n  x: "+
		form+"\n", gaugeProfileTestBlade("",
		"{kind: slide, signal: x, scale: {least: -1000, most: 1000, start: -1000, travel: 2000}}"))
}

// TestEachFormOfSignalIsReadFromAProfileByItsKeys
//
//	tests: ReadGadgetAssembly, profileSignals
//	behaviour: each form of signal, written as yaml, reaches a slide with the value worked by hand
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.each_form_of_signal_is_read_from_a_profile_by_its_keys
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachFormOfSignalIsReadFromAProfileByItsKeys(t *testing.T) {
	for _, form := range gaugeProfileTestForms {
		poses := gaugeProfileTestPosesOf(t, gaugeProfileTestFormProfile(form.right), form.at)
		travel := gaugeProfileTestPart(t, poses, "blade").Origin.Y / gaugeProfileTestMilli
		within := max(form.within, gaugeProfileTestSlop)
		if math.Abs(travel-form.want) > within {
			t.Errorf("%s: the slide is %v mm along at %v, want %v within %v",
				form.name, travel, form.at, form.want, within)
		}
	}
}

// TestAFormOfSignalWithAKeyMisspeltIsRefused
//
//	tests: ReadGadgetAssembly
//	behaviour: each of those forms with one key misspelt is refused, as an unknown key
//	anti-test of: TestEachFormOfSignalIsReadFromAProfileByItsKeys
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_form_of_signal_with_a_key_misspelt_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFormOfSignalWithAKeyMisspeltIsRefused(t *testing.T) {
	for _, form := range gaugeProfileTestForms {
		_, err := gaugeProfileTestRead(gaugeProfileTestFormProfile(form.wrong), nil, "")
		gaugeProfileTestMentions(t, form.name+" with a misspelt key", err)
	}
}

// TestAValueFrameFollowsTheSignalItNamesThroughTheJointOfItsKind
//
//	tests: mechanismNode.valueFrame
//	behaviour: a turn, slide, roll, flap and ball node each give the joint of package joint it names
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_value_frame_follows_the_signal_it_names_through_the_joint_of_its_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueFrameFollowsTheSignalItNamesThroughTheJointOfItsKind(t *testing.T) {
	dial := scale.Scale{Least: 0, Most: 100, Start: 0, Travel: 50}
	for _, row := range []struct {
		joint mechanismJoint
		want  string
	}{
		{mechanismJoint{Kind: "turn", Gauge: mechanismGauge{Signal: "rpm", Scale: &dial}}, "joint.Turn"},
		{mechanismJoint{Kind: "slide", Gauge: mechanismGauge{Signal: "rpm", Scale: &dial}}, "joint.Slide"},
		{mechanismJoint{Kind: "roll", Gauge: mechanismGauge{Signal: "rpm", Step: 1}}, "joint.Roll"},
		{mechanismJoint{Kind: "flap", Gauge: mechanismGauge{Signal: "rpm", Faces: 2}}, "joint.Flap"},
		{mechanismJoint{Kind: "ball", Gauge: mechanismGauge{Attitude: "horizon"}}, "joint.Ball"},
	} {
		node := mechanismNode{ID: "blade", Joint: &row.joint}
		frame, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes())
		if err != nil {
			t.Errorf("a %s joint was refused: %v", row.joint.Kind, err)
			continue
		}
		if got := fmt.Sprintf("%T", frame.joint); got != row.want {
			t.Errorf("a %s joint is a %s, want %s", row.joint.Kind, got, row.want)
		}
	}
}

// TestAValueFrameThatNamesNoBoundSignalOrAttitudeIsRefused
//
//	tests: mechanismNode.valueFrame
//	behaviour: a joint naming a signal or an attitude that is not there is refused, nil maps too
//	anti-test of: TestAValueFrameFollowsTheSignalItNamesThroughTheJointOfItsKind
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_value_frame_that_names_no_bound_signal_or_attitude_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueFrameThatNamesNoBoundSignalOrAttitudeIsRefused(t *testing.T) {
	dial := scale.Scale{Least: 0, Most: 100, Start: 0, Travel: 50}
	for what, joint := range map[string]mechanismJoint{
		"turn":                      {Kind: "turn", Gauge: mechanismGauge{Signal: "ghost", Scale: &dial}},
		"slide":                     {Kind: "slide", Gauge: mechanismGauge{Signal: "ghost", Scale: &dial}},
		"roll":                      {Kind: "roll", Gauge: mechanismGauge{Signal: "ghost", Step: 1}},
		"flap":                      {Kind: "flap", Gauge: mechanismGauge{Signal: "ghost", Faces: 2}},
		"ball":                      {Kind: "ball", Gauge: mechanismGauge{Attitude: "ghost"}},
		"ball with no attitude":     {Kind: "ball"},
		"turn with no signal named": {Kind: "turn", Gauge: mechanismGauge{Scale: &dial}},
	} {
		node := mechanismNode{ID: "blade", Joint: &joint}
		_, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes())
		gaugeProfileTestMentions(t, what, err)
		_, err = node.valueFrame(nil, nil)
		gaugeProfileTestMentions(t, what+" with nothing bound", err)
	}
}

// TestAValueJointThatAlsoGivesWhatADriveTakesIsRefused
//
//	tests: mechanismNode.valueFrame
//	behaviour: a turn that gives a drive, ratio, phase, throw, rod, bore, travel, width or teeth is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_value_joint_that_also_gives_what_a_drive_takes_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueJointThatAlsoGivesWhatADriveTakesIsRefused(t *testing.T) {
	for what, add := range map[string]func(*mechanismJoint){
		"drive":        func(j *mechanismJoint) { j.Drive = "crank" },
		"ratio":        func(j *mechanismJoint) { j.Ratio = gaugeProfileTestFloat(1) },
		"phase":        func(j *mechanismJoint) { j.PhaseDeg = 10 },
		"throw":        func(j *mechanismJoint) { j.ThrowM = 0.01 },
		"rod":          func(j *mechanismJoint) { j.RodM = 0.05 },
		"bore":         func(j *mechanismJoint) { j.BoreDeg = 15 },
		"travel":       func(j *mechanismJoint) { j.TravelM = 0.01 },
		"width":        func(j *mechanismJoint) { j.WidthDeg = 30 },
		"sun teeth":    func(j *mechanismJoint) { j.SunTeeth = 20 },
		"planet teeth": func(j *mechanismJoint) { j.PlanetTeeth = 10 },
		"ring teeth":   func(j *mechanismJoint) { j.RingTeeth = 40 },
		"master":       func(j *mechanismJoint) { j.MasterM = 0.05 },
		"master angle": func(j *mechanismJoint) { j.MasterDeg = 10 },
		"articulation": func(j *mechanismJoint) { j.ArticulateM = 0.01 },
	} {
		node := gaugeProfileTestTurnNode()
		add(node.Joint)
		_, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes())
		gaugeProfileTestMentions(t, "a turn that gives a "+what, err)
	}
}

// TestTheSameValueJointWithNoneOfThoseIsTaken
//
//	tests: mechanismNode.valueFrame
//	behaviour: the turn without any of those is taken and, at the top of the dial, is turned 135 degrees
//	anti-test of: TestAValueJointThatAlsoGivesWhatADriveTakesIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_same_value_joint_with_none_of_those_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameValueJointWithNoneOfThoseIsTaken(t *testing.T) {
	node := gaugeProfileTestTurnNode()
	frame, err := node.valueFrame(gaugeProfileTestBoundSignals(),
		gaugeProfileTestBoundAttitudes())
	if err != nil {
		t.Fatalf("a plain turn joint was refused: %v", err)
	}
	// The signal is eight, the top of the dial: a hundred and thirty
	// five degrees clockwise sends up to down and to the right.
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(frame.joint.At(0)); !got.Near(want, gaugeProfileTestSlop) {
		t.Fatalf("the turn sends up to %v, want %v", got, want)
	}
}

// TestATurnOrASlideWithNoScaleOrASpoiltOneIsRefused
//
//	tests: mechanismNode.valueFrame
//	behaviour: a turn or slide with no scale, a scale of no range, or a slide that wraps is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_turn_or_a_slide_with_no_scale_or_a_spoilt_one_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnOrASlideWithNoScaleOrASpoiltOneIsRefused(t *testing.T) {
	backwards := scale.Scale{Least: 8, Most: 0, Start: -135, Travel: 270}
	wraps := scale.Scale{Per: 360}
	for what, joint := range map[string]mechanismJoint{
		"turn with no scale":          {Kind: "turn", Gauge: mechanismGauge{Signal: "rpm"}},
		"slide with no scale":         {Kind: "slide", Gauge: mechanismGauge{Signal: "rpm"}},
		"turn with a backward scale":  {Kind: "turn", Gauge: mechanismGauge{Signal: "rpm", Scale: &backwards}},
		"slide with a backward scale": {Kind: "slide", Gauge: mechanismGauge{Signal: "rpm", Scale: &backwards}},
		"slide that wraps":            {Kind: "slide", Gauge: mechanismGauge{Signal: "rpm", Scale: &wraps}},
	} {
		node := mechanismNode{ID: "blade", Joint: &joint}
		_, err := node.valueFrame(gaugeProfileTestBoundSignals(), nil)
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestATurnOrASlideWithAScaleThatReadsIsTaken
//
//	tests: mechanismNode.valueFrame
//	behaviour: a turn and a slide with a good scale are taken, and so is a turn on a wrapping scale
//	anti-test of: TestATurnOrASlideWithNoScaleOrASpoiltOneIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_turn_or_a_slide_with_a_scale_that_reads_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnOrASlideWithAScaleThatReadsIsTaken(t *testing.T) {
	good := scale.Scale{Least: 0, Most: 8, Start: -135, Travel: 270}
	wraps := scale.Scale{Per: 360}
	for what, joint := range map[string]mechanismJoint{
		"turn":            {Kind: "turn", Gauge: mechanismGauge{Signal: "rpm", Scale: &good}},
		"slide":           {Kind: "slide", Gauge: mechanismGauge{Signal: "rpm", Scale: &good}},
		"turn that wraps": {Kind: "turn", Gauge: mechanismGauge{Signal: "rpm", Scale: &wraps}},
	} {
		node := mechanismNode{ID: "blade", Joint: &joint}
		if _, err := node.valueFrame(gaugeProfileTestBoundSignals(), nil); err != nil {
			t.Errorf("a %s was refused: %v", what, err)
		}
	}
}

// TestARollNeedsAStepAFlapTwoFacesAndABallAnAttitudeThatWorks
//
//	tests: mechanismNode.valueFrame
//	behaviour: a roll with no step, a flap with one face and a ball with a bad gain are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_roll_needs_a_step_a_flap_two_faces_and_a_ball_an_attitude_that_works
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollNeedsAStepAFlapTwoFacesAndABallAnAttitudeThatWorks(t *testing.T) {
	for what, joint := range map[string]mechanismJoint{
		"roll with no step":          {Kind: "roll", Gauge: mechanismGauge{Signal: "rpm"}},
		"roll with a negative step":  {Kind: "roll", Gauge: mechanismGauge{Signal: "rpm", Step: -1}},
		"roll with a negative place": {Kind: "roll", Gauge: mechanismGauge{Signal: "rpm", Step: 1, Place: -1}},
		"roll with one face":         {Kind: "roll", Gauge: mechanismGauge{Signal: "rpm", Step: 1, Faces: 1}},
		"flap with no faces":         {Kind: "flap", Gauge: mechanismGauge{Signal: "rpm"}},
		"flap with one face":         {Kind: "flap", Gauge: mechanismGauge{Signal: "rpm", Faces: 1}},
		"flap with a negative snap":  {Kind: "flap", Gauge: mechanismGauge{Signal: "rpm", Faces: 2, SnapS: -1}},
		"ball with a negative gain":  {Kind: "ball", Gauge: mechanismGauge{Attitude: "horizon", PitchGain: -1}},
	} {
		node := mechanismNode{ID: "blade", Joint: &joint}
		_, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes())
		gaugeProfileTestMentions(t, what, err)
	}
}

// TestARollWithAStepAFlapWithTwoFacesAndABallWithAGainAreTaken
//
//	tests: mechanismNode.valueFrame
//	behaviour: a roll with a step, a flap with two faces and a snap, and a ball with a gain are taken
//	anti-test of: TestARollNeedsAStepAFlapTwoFacesAndABallAnAttitudeThatWorks
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_roll_with_a_step_a_flap_with_two_faces_and_a_ball_with_a_gain_are_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollWithAStepAFlapWithTwoFacesAndABallWithAGainAreTaken(t *testing.T) {
	for what, joint := range map[string]mechanismJoint{
		"roll": {Kind: "roll", Gauge: mechanismGauge{Signal: "rpm", Step: 1}},
		"roll in the third place on twelve faces": {Kind: "roll", Gauge: mechanismGauge{Signal: "rpm", Step: 1, Place: 2, Faces: 12}},
		"flap":                             {Kind: "flap", Gauge: mechanismGauge{Signal: "rpm", Faces: 2}},
		"flap that falls in half a second": {Kind: "flap", Gauge: mechanismGauge{Signal: "rpm", Faces: 2, SnapS: 0.5}},
		"ball":                             {Kind: "ball", Gauge: mechanismGauge{Attitude: "horizon"}},
		"ball with a gain":                 {Kind: "ball", Gauge: mechanismGauge{Attitude: "horizon", PitchGain: 2}},
	} {
		node := mechanismNode{ID: "blade", Joint: &joint}
		if _, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes()); err != nil {
			t.Errorf("a %s was refused: %v", what, err)
		}
	}
}

// TestATurnAtTheTopOfItsScaleIsTurnedOneHundredThirtyFiveDegreesClockwise
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a turn on a const of eight, on a dial of nought to eight, sends up to down and right
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_turn_at_the_top_of_its_scale_is_turned_one_hundred_thirty_five_degrees_clockwise
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnAtTheTopOfItsScaleIsTurnedOneHundredThirtyFiveDegreesClockwise(t *testing.T) {
	raw := gaugeProfileTestFiction("  rpm: {const: 8}\n",
		gaugeProfileTestBlade("", gaugeProfileTestTurn))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	// Eight is the top of the scale, 270 degrees on from minus 135, a
	// hundred and thirty five degrees clockwise: the part's up, turned
	// by that, is (sin 135, cos 135), which is right and down.
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	for _, at := range []time.Duration{0, 3 * gaugeProfileTestSecond} {
		pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, at), "blade")
		if got := gaugeProfileTestUp(pose); !got.Near(want, gaugeProfileTestSlop) {
			t.Errorf("at %v the blade's up goes to %v, want %v", at, got, want)
		}
		if !pose.Origin.Near(maths.Vec{}, gaugeProfileTestSlop) {
			t.Errorf("at %v a turn moved the blade to %v", at, pose.Origin)
		}
	}
}

// TestATurnAtTheMiddleOfItsScaleLeavesThePartUnturned
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a const of four is angle nought, and nought is one hundred thirty five anticlockwise
//	anti-test of: TestATurnAtTheTopOfItsScaleIsTurnedOneHundredThirtyFiveDegreesClockwise
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_turn_at_the_middle_of_its_scale_leaves_the_part_unturned
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnAtTheMiddleOfItsScaleLeavesThePartUnturned(t *testing.T) {
	for _, row := range []struct {
		value string
		want  maths.Vec
	}{
		// Four is half way up the scale: minus 135 plus half of 270 is nought.
		{"4", maths.V(0, 1, 0)},
		// Nought is the foot of the scale, 135 degrees anticlockwise,
		// which is (sin -135, cos -135): left and down.
		{"0", maths.V(-gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)},
	} {
		raw := gaugeProfileTestFiction("  rpm: {const: "+row.value+"}\n",
			gaugeProfileTestBlade("", gaugeProfileTestTurn))
		provider := gaugeProfileTestProvider(t, raw, nil, "")
		for _, at := range []time.Duration{0, 3 * gaugeProfileTestSecond} {
			pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, at), "blade")
			if got := gaugeProfileTestUp(pose); !got.Near(row.want, gaugeProfileTestSlop) {
				t.Errorf("a const of %s at %v: up goes to %v, want %v", row.value, at, got, row.want)
			}
		}
	}
}

// TestATurnFollowsItsSignalAsItClimbsThroughTime
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a turn on rpm climbing from four to eight is unturned, 67.5, then 135 degrees clockwise
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_turn_follows_its_signal_as_it_climbs_through_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnFollowsItsSignalAsItClimbsThroughTime(t *testing.T) {
	raw := gaugeProfileTestFiction(gaugeProfileTestClimb,
		gaugeProfileTestBlade("", gaugeProfileTestTurn))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	for _, row := range []struct {
		at   time.Duration
		want maths.Vec
	}{
		// Four at the start: unturned.
		{0, maths.V(0, 1, 0)},
		// Six after one second: minus 135 plus 270 times six eighths,
		// 67.5 degrees clockwise: (sin 67.5, cos 67.5).
		{gaugeProfileTestSecond, maths.V(0.9238795325112867, 0.3826834323650898, 0)},
		// Eight after two, and held for ever after.
		{2 * gaugeProfileTestSecond, maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)},
		{5 * gaugeProfileTestSecond, maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)},
	} {
		pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, row.at), "blade")
		if got := gaugeProfileTestUp(pose); !got.Near(row.want, gaugeProfileTestSlop) {
			t.Errorf("at %v up goes to %v, want %v", row.at, got, row.want)
		}
	}
}

// TestATurnOnAConstantStandsWhereItIsAtEveryTime
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a turn on a const of eight is posed the same at nought, one second and a hundred
//	anti-test of: TestATurnFollowsItsSignalAsItClimbsThroughTime
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_turn_on_a_constant_stands_where_it_is_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurnOnAConstantStandsWhereItIsAtEveryTime(t *testing.T) {
	raw := gaugeProfileTestFiction("  rpm: {const: 8}\n",
		gaugeProfileTestBlade("", gaugeProfileTestTurn))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	first := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "blade")
	for _, at := range []time.Duration{gaugeProfileTestSecond, 100 * gaugeProfileTestSecond} {
		later := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, at), "blade")
		if later != first {
			t.Errorf("a turn on a const is %v at %v and was %v at nought", later, at, first)
		}
	}
}

// TestASlideMovesAlongYByItsPlaceInMillimetresAsMetresBesideTheNodesAt
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a slide at forty on a scale of nought to a hundred over fifty mm is 0.02 m up
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_slide_moves_along_y_by_its_place_in_millimetres_as_metres_beside_the_nodes_at
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideMovesAlongYByItsPlaceInMillimetresAsMetresBesideTheNodesAt(t *testing.T) {
	raw := gaugeProfileTestFiction("  level: {const: 40}\n",
		gaugeProfileTestBlade("at: [0.1, 0, 0], ",
			"{kind: slide, signal: level, scale: {least: 0, most: 100, start: 0, travel: 50}}"))
	pose := gaugeProfileTestPart(t, gaugeProfileTestPosesOf(t, raw, 0), "blade")
	// Forty of a hundred is two fifths of fifty millimetres, twenty
	// millimetres, 0.02 metres up. The node stands a tenth of a metre to
	// the right, and the slide does not turn the part.
	if want := maths.V(0.1, 0.02, 0); !pose.Origin.Near(want, gaugeProfileTestSlop) {
		t.Errorf("the slide stands at %v, want %v", pose.Origin, want)
	}
	if got := gaugeProfileTestUp(pose); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
		t.Errorf("a slide turned the part: up goes to %v", got)
	}
}

// TestASlideAtOtherValuesStandsAtTheOtherPlacesOfItsScale
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: the same slide at nought, a hundred, two hundred fifty and minus thirty is at its ends
//	anti-test of: TestASlideMovesAlongYByItsPlaceInMillimetresAsMetresBesideTheNodesAt
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_slide_at_other_values_stands_at_the_other_places_of_its_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlideAtOtherValuesStandsAtTheOtherPlacesOfItsScale(t *testing.T) {
	for _, row := range []struct {
		value string
		want  float64
	}{
		// The foot of the scale is nought millimetres.
		{"0", 0},
		// The head of it is fifty millimetres.
		{"100", 0.05},
		// Beyond the head the scale holds at its head.
		{"250", 0.05},
		// Below its foot it holds at its foot.
		{"-30", 0},
	} {
		raw := gaugeProfileTestFiction("  level: {const: "+row.value+"}\n",
			gaugeProfileTestBlade("at: [0.1, 0, 0], ",
				"{kind: slide, signal: level, scale: {least: 0, most: 100, start: 0, travel: 50}}"))
		pose := gaugeProfileTestPart(t, gaugeProfileTestPosesOf(t, raw, 0), "blade")
		if want := maths.V(0.1, row.want, 0); !pose.Origin.Near(want, gaugeProfileTestSlop) {
			t.Errorf("a const of %s: the slide stands at %v, want %v", row.value, pose.Origin, want)
		}
	}
}

// TestASlidesBoundsReachItsScalesLeastAndMostPlaces
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a slide of minus 20 to 30 mm on a box ten centimetres tall bounds y at -0.07 and 0.08
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_slides_bounds_reach_its_scales_least_and_most_places
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASlidesBoundsReachItsScalesLeastAndMostPlaces(t *testing.T) {
	raw := gaugeProfileTestFiction("  level: {const: 50}\n",
		gaugeProfileTestBlade("",
			"{kind: slide, signal: level, scale: {least: 0, most: 100, start: -20, travel: 50}}"))
	box, err := gaugeProfileTestProvider(t, raw, nil, "").MountsAndBounds(0, gaugeProfileTestSecond)
	if err != nil || !box.BoundKnown {
		t.Fatalf("no bounds: known %v, %v", box.BoundKnown, err)
	}
	// The scale's places run from minus twenty to minus twenty plus
	// fifty, thirty millimetres. The box is a tenth tall about its
	// middle, so it reaches from 0.05 down and 0.05 up at rest, and from
	// 0.07 down to 0.08 up through all the slide's places.
	if want := maths.V(-0.005, -0.07, -0.005); !box.Bounds.Min.Near(want, gaugeProfileTestSlop) {
		t.Errorf("the bounds' least corner is %v, want %v", box.Bounds.Min, want)
	}
	if want := maths.V(0.005, 0.08, 0.005); !box.Bounds.Max.Near(want, gaugeProfileTestSlop) {
		t.Errorf("the bounds' greatest corner is %v, want %v", box.Bounds.Max, want)
	}
}

// TestAPartWithNoJointHasTheBoundsOfItsSolidAlone
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: the same box with no joint is bounded by its own size, a centimetre by ten by one
//	anti-test of: TestASlidesBoundsReachItsScalesLeastAndMostPlaces
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_part_with_no_joint_has_the_bounds_of_its_solid_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartWithNoJointHasTheBoundsOfItsSolidAlone(t *testing.T) {
	raw := gaugeProfileTestFiction("", gaugeProfileTestBlade("", ""))
	box, err := gaugeProfileTestProvider(t, raw, nil, "").MountsAndBounds(0, gaugeProfileTestSecond)
	if err != nil || !box.BoundKnown {
		t.Fatalf("no bounds: known %v, %v", box.BoundKnown, err)
	}
	if want := maths.V(-0.005, -0.05, -0.005); !box.Bounds.Min.Near(want, gaugeProfileTestSlop) {
		t.Errorf("the bounds' least corner is %v, want %v", box.Bounds.Min, want)
	}
	if want := maths.V(0.005, 0.05, 0.005); !box.Bounds.Max.Near(want, gaugeProfileTestSlop) {
		t.Errorf("the bounds' greatest corner is %v, want %v", box.Bounds.Max, want)
	}
}

// TestARollTurnsAboutXByTheNumeralItsStepPlaceAndFacesShow
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: rolls on a const of 25 show the numeral their step, place and faces pick, turned about x
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_roll_turns_about_x_by_the_numeral_its_step_place_and_faces_show
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollTurnsAboutXByTheNumeralItsStepPlaceAndFacesShow(t *testing.T) {
	for _, row := range []struct {
		what  string
		joint string
		want  maths.Vec
	}{
		// 25 steps, the lowest of ten faces shows 5: five of ten faces is
		// 180 degrees, about x the other way: up goes to straight down.
		{"lowest drum", "{kind: roll, signal: count, step: 1}", maths.V(0, -1, 0)},
		// The next drum shows 2, 72 degrees: (0, cos 72, -sin 72).
		{"second drum", "{kind: roll, signal: count, step: 1, place: 1}",
			maths.V(0, 0.30901699437494745, -0.9510565162951535)},
		// A step of 2.5 makes 10 steps, which shows 0 on the lowest drum.
		{"a step of two and a half", "{kind: roll, signal: count, step: 2.5}", maths.V(0, 1, 0)},
		// Twelve faces: 25 shows 1 on the lowest, a twelfth of a turn is
		// 30 degrees: (0, cos 30, -sin 30).
		{"twelve faces", "{kind: roll, signal: count, step: 1, faces: 12}",
			maths.V(0, 0.8660254037844387, -0.5)},
		// And 2 on the next, 60 degrees: (0, cos 60, -sin 60).
		{"twelve faces second drum", "{kind: roll, signal: count, step: 1, place: 1, faces: 12}",
			maths.V(0, 0.5, -0.8660254037844386)},
	} {
		raw := gaugeProfileTestFiction("  count: {const: 25}\n",
			gaugeProfileTestBlade("", row.joint))
		pose := gaugeProfileTestPart(t, gaugeProfileTestPosesOf(t, raw, 0), "blade")
		if got := gaugeProfileTestUp(pose); !got.Near(row.want, gaugeProfileTestSlop) {
			t.Errorf("%s: up goes to %v, want %v", row.what, got, row.want)
		}
	}
}

// TestARollThatGivesNoPlaceOrFacesIsTheLowestDrumOfTenFaces
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a roll with no place and no faces is posed as one of place nought and ten faces
//	anti-test of: TestARollTurnsAboutXByTheNumeralItsStepPlaceAndFacesShow
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_roll_that_gives_no_place_or_faces_is_the_lowest_drum_of_ten_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARollThatGivesNoPlaceOrFacesIsTheLowestDrumOfTenFaces(t *testing.T) {
	plain := gaugeProfileTestFiction("  count: {const: 25}\n",
		gaugeProfileTestBlade("", "{kind: roll, signal: count, step: 1}"))
	spelt := gaugeProfileTestFiction("  count: {const: 25}\n",
		gaugeProfileTestBlade("", "{kind: roll, signal: count, step: 1, place: 0, faces: 10}"))
	left := gaugeProfileTestPart(t, gaugeProfileTestPosesOf(t, plain, 0), "blade")
	right := gaugeProfileTestPart(t, gaugeProfileTestPosesOf(t, spelt, 0), "blade")
	if !gaugeProfileTestSameTurn(left, right) {
		t.Errorf("a roll with place and faces left out is posed %v, and with them spelt out %v", left, right)
	}
	// Both are the 5 of the lowest of ten faces, 180 degrees.
	if got := gaugeProfileTestUp(left); !got.Near(maths.V(0, -1, 0), gaugeProfileTestSlop) {
		t.Errorf("up goes to %v, want straight down", got)
	}
}

// gaugeProfileTestFlap is a profile whose flap, of four faces, follows
// a signal that steps from face nought to face one at two seconds, and
// takes the given text for the rest of its joint. Picked by the cluster
// work, 2026-12-15.
func gaugeProfileTestFlap(rest string) string {
	return gaugeProfileTestFiction(
		"  step: {ramp: {from: 0, to: 1, start-s: 2, over-s: 0}}\n",
		gaugeProfileTestBlade("", "{kind: flap, signal: step, faces: 4"+rest+"}"))
}

// TestAFlapFallsInItsSnapAfterItsFaceChanges
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: a flap with a snap of a second is a quarter, a half down at 2.25 and 2.5 s, at rest after
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_flap_falls_in_its_snap_after_its_face_changes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapFallsInItsSnapAfterItsFaceChanges(t *testing.T) {
	provider := gaugeProfileTestProvider(t, gaugeProfileTestFlap(", snap-s: 1"), nil, "")
	for _, row := range []struct {
		at   time.Duration
		want maths.Vec
	}{
		// Before the change at two seconds, at rest, standing up.
		{gaugeProfileTestSecond, maths.V(0, 1, 0)},
		// A quarter of a second on, a quarter of the way down, 45 degrees
		// toward the reader: (0, cos 45, sin 45).
		{2250 * time.Millisecond, maths.V(0, gaugeProfileTestHalf, gaugeProfileTestHalf)},
		// Half a second on, half way, 90 degrees: straight at the reader.
		{2500 * time.Millisecond, maths.V(0, 0, 1)},
		// More than a snap on, it has settled on its next face.
		{3500 * time.Millisecond, maths.V(0, 1, 0)},
	} {
		pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, row.at), "blade")
		if got := gaugeProfileTestUp(pose); !got.Near(row.want, gaugeProfileTestLoose) {
			t.Errorf("at %v up goes to %v, want %v", row.at, got, row.want)
		}
	}
}

// TestAFlapWithNoSnapIsAtRestWhateverItsFaceDoes
//
//	tests: ReadGadgetAssembly, GadgetAssemblyProvider
//	behaviour: the same flap with no snap-s is upright at 2.25 and 2.5 seconds, as at every time
//	anti-test of: TestAFlapFallsInItsSnapAfterItsFaceChanges
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_flap_with_no_snap_is_at_rest_whatever_its_face_does
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFlapWithNoSnapIsAtRestWhateverItsFaceDoes(t *testing.T) {
	provider := gaugeProfileTestProvider(t, gaugeProfileTestFlap(""), nil, "")
	for _, at := range []time.Duration{gaugeProfileTestSecond, 2250 * time.Millisecond,
		2500 * time.Millisecond, 3500 * time.Millisecond} {
		pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, at), "blade")
		if got := gaugeProfileTestUp(pose); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
			t.Errorf("at %v a flap with no snap has up at %v", at, got)
		}
	}
}

// gaugeProfileTestBall is a profile of a ball joint on the attitude
// horizon, with the text given for the rest of its joint.
func gaugeProfileTestBall(rest string) string {
	return gaugeProfileTestFiction("",
		gaugeProfileTestBlade("", "{kind: ball, attitude: horizon"+rest+"}"))
}

// gaugeProfileTestLevel is a bound attitude held at a pitch and a roll
// in degrees.
func gaugeProfileTestLevel(pitch, roll float64) cluster.Bound {
	return cluster.Bound{Attitudes: map[string]reading.AttitudeSignal{
		"horizon": reading.Posed{Pitch: reading.Const(pitch), Roll: reading.Const(roll)}}}
}

// TestABallFollowsTheAttitudeBoundToIt
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: a ball on a bound attitude turns about x for pitch, then about z for roll
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ball_follows_the_attitude_bound_to_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallFollowsTheAttitudeBoundToIt(t *testing.T) {
	for _, row := range []struct {
		what        string
		pitch, roll float64
		want        maths.Vec
	}{
		// Ten degrees of pitch turns up about x by ten degrees:
		// (0, cos 10, sin 10).
		{"ten degrees of pitch", 10, 0, maths.V(0, 0.984807753012208, 0.17364817766693033)},
		// Ninety of roll turns up about z, anticlockwise, to the left.
		{"ninety degrees of roll", 0, 90, maths.V(-1, 0, 0)},
		// Pitch first, then roll: the pitched up, (0, cos 10, sin 10),
		// turned a quarter about z, (-cos 10, 0, sin 10).
		{"both", 10, 90, maths.V(-0.984807753012208, 0, 0.17364817766693033)},
	} {
		bound := gaugeProfileTestLevel(row.pitch, row.roll)
		provider := gaugeProfileTestProvider(t, gaugeProfileTestBall(""), &bound, "")
		pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "blade")
		if got := gaugeProfileTestUp(pose); !got.Near(row.want, gaugeProfileTestSlop) {
			t.Errorf("%s: up goes to %v, want %v", row.what, got, row.want)
		}
	}
}

// TestABallOnALevelAttitudeStaysAsMade
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: a ball on an attitude of no pitch and no roll is posed upright and unturned
//	anti-test of: TestABallFollowsTheAttitudeBoundToIt
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ball_on_a_level_attitude_stays_as_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallOnALevelAttitudeStaysAsMade(t *testing.T) {
	bound := gaugeProfileTestLevel(0, 0)
	provider := gaugeProfileTestProvider(t, gaugeProfileTestBall(""), &bound, "")
	pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "blade")
	for _, axis := range []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		if got := pose.Orientation.Out(axis); !got.Near(axis, gaugeProfileTestSlop) {
			t.Errorf("a level ball sends %v to %v", axis, got)
		}
	}
}

// TestAPitchGainMultipliesTheBallsPitch
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: a ball with a pitch gain of two at ten degrees of pitch turns twenty degrees
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_pitch_gain_multiplies_the_balls_pitch
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPitchGainMultipliesTheBallsPitch(t *testing.T) {
	bound := gaugeProfileTestLevel(10, 0)
	provider := gaugeProfileTestProvider(t, gaugeProfileTestBall(", pitch-gain: 2"), &bound, "")
	pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "blade")
	// Twice ten degrees: (0, cos 20, sin 20).
	want := maths.V(0, 0.9396926207859084, 0.3420201433256687)
	if got := gaugeProfileTestUp(pose); !got.Near(want, gaugeProfileTestSlop) {
		t.Errorf("up goes to %v, want %v", got, want)
	}
}

// TestABallWithNoPitchGainTurnsByTheBarePitch
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: a ball with no gain or a gain of one at ten degrees of pitch turns ten degrees
//	anti-test of: TestAPitchGainMultipliesTheBallsPitch
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ball_with_no_pitch_gain_turns_by_the_bare_pitch
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithNoPitchGainTurnsByTheBarePitch(t *testing.T) {
	bound := gaugeProfileTestLevel(10, 0)
	for what, rest := range map[string]string{"no gain": "", "a gain of one": ", pitch-gain: 1"} {
		provider := gaugeProfileTestProvider(t, gaugeProfileTestBall(rest), &bound, "")
		pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "blade")
		// Ten degrees: (0, cos 10, sin 10).
		want := maths.V(0, 0.984807753012208, 0.17364817766693033)
		if got := gaugeProfileTestUp(pose); !got.Near(want, gaugeProfileTestSlop) {
			t.Errorf("%s: up goes to %v, want %v", what, got, want)
		}
	}
}

// TestABallWithNoAttitudeBoundToItIsRefusedByName
//
//	tests: ReadGadgetAssemblyWithSignals, ReadGadgetAssembly
//	behaviour: a ball is refused, saying horizon, when nothing, or only another attitude, is bound
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ball_with_no_attitude_bound_to_it_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallWithNoAttitudeBoundToItIsRefusedByName(t *testing.T) {
	raw := gaugeProfileTestBall("")
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "a ball with nothing bound", err, "horizon")
	empty := cluster.Bound{}
	_, err = gaugeProfileTestRead(raw, &empty, "")
	gaugeProfileTestMentions(t, "a ball with an empty bound", err, "horizon")
	other := cluster.Bound{Attitudes: map[string]reading.AttitudeSignal{"compass": reading.Posed{}}}
	_, err = gaugeProfileTestRead(raw, &other, "")
	gaugeProfileTestMentions(t, "a ball with another attitude bound", err, "horizon")
	signalOnly := cluster.Bound{Signals: map[string]reading.Signal{"horizon": reading.Const(1)}}
	_, err = gaugeProfileTestRead(raw, &signalOnly, "")
	gaugeProfileTestMentions(t, "a ball with a signal of that name bound", err, "horizon")
}

// TestTheSameBallIsReadOnceItsAttitudeIsBound
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: the same ball profile reads when an attitude named horizon is bound
//	anti-test of: TestABallWithNoAttitudeBoundToItIsRefusedByName
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_same_ball_is_read_once_its_attitude_is_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameBallIsReadOnceItsAttitudeIsBound(t *testing.T) {
	bound := gaugeProfileTestLevel(0, 0)
	if _, err := gaugeProfileTestRead(gaugeProfileTestBall(""), &bound, ""); err != nil {
		t.Fatalf("a ball with its attitude bound was refused: %v", err)
	}
}

// TestASignalBoundFromOutsideDrivesAJointOfAProfileThatWritesNone
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: a profile with no signals follows rpm bound at eight, 135 degrees clockwise
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_signal_bound_from_outside_drives_a_joint_of_a_profile_that_writes_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASignalBoundFromOutsideDrivesAJointOfAProfileThatWritesNone(t *testing.T) {
	raw := gaugeProfileTestFiction("", gaugeProfileTestBlade("", gaugeProfileTestTurn))
	bound := cluster.Bound{Signals: map[string]reading.Signal{"rpm": reading.Const(8)}}
	pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t,
		gaugeProfileTestProvider(t, raw, &bound, ""), 0), "blade")
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(pose); !got.Near(want, gaugeProfileTestSlop) {
		t.Fatalf("up goes to %v, want %v", got, want)
	}
}

// TestAJointNamingASignalNobodyGivesIsRefusedByName
//
//	tests: ReadGadgetAssemblyWithSignals, ReadGadgetAssembly
//	behaviour: the same profile is refused, saying rpm, with nothing bound or with another name bound
//	anti-test of: TestASignalBoundFromOutsideDrivesAJointOfAProfileThatWritesNone
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_joint_naming_a_signal_nobody_gives_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAJointNamingASignalNobodyGivesIsRefusedByName(t *testing.T) {
	raw := gaugeProfileTestFiction("", gaugeProfileTestBlade("", gaugeProfileTestTurn))
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "a turn with nothing bound", err, "rpm")
	other := cluster.Bound{Signals: map[string]reading.Signal{"speed": reading.Const(8)}}
	_, err = gaugeProfileTestRead(raw, &other, "")
	gaugeProfileTestMentions(t, "a turn with another signal bound", err, "rpm")
	written := gaugeProfileTestFiction("  speed: {const: 8}\n",
		gaugeProfileTestBlade("", gaugeProfileTestTurn))
	_, err = gaugeProfileTestRead(written, nil, "")
	gaugeProfileTestMentions(t, "a turn with another signal written", err, "rpm")
}

// TestABoundSignalStandsInForAWrittenOneOfItsNameInAProfile
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: rpm written at four and bound at eight turns the blade as eight does
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_bound_signal_stands_in_for_a_written_one_of_its_name_in_a_profile
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoundSignalStandsInForAWrittenOneOfItsNameInAProfile(t *testing.T) {
	raw := gaugeProfileTestFiction(gaugeProfileTestStill,
		gaugeProfileTestBlade("", gaugeProfileTestTurn))
	bound := cluster.Bound{Signals: map[string]reading.Signal{"rpm": reading.Const(8)}}
	pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t,
		gaugeProfileTestProvider(t, raw, &bound, ""), 0), "blade")
	// Bound at eight, not written at four: a hundred and thirty five
	// degrees clockwise and not unturned.
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(pose); !got.Near(want, gaugeProfileTestSlop) {
		t.Fatalf("up goes to %v, want %v", got, want)
	}
}

// TestAWrittenSignalIsReadWhenTheBoundOnesAreOfOtherNames
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: rpm written at four stays four when only a signal named speed is bound
//	anti-test of: TestABoundSignalStandsInForAWrittenOneOfItsNameInAProfile
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_written_signal_is_read_when_the_bound_ones_are_of_other_names
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrittenSignalIsReadWhenTheBoundOnesAreOfOtherNames(t *testing.T) {
	raw := gaugeProfileTestFiction(gaugeProfileTestStill,
		gaugeProfileTestBlade("", gaugeProfileTestTurn))
	bound := cluster.Bound{Signals: map[string]reading.Signal{"speed": reading.Const(8)}}
	pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t,
		gaugeProfileTestProvider(t, raw, &bound, ""), 0), "blade")
	if got := gaugeProfileTestUp(pose); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
		t.Fatalf("up goes to %v, want straight up", got)
	}
}

// gaugeProfileTestBoth is a made-up profile of an instrument node named
// tach and a blade beside it, the one for the component tests.
func gaugeProfileTestBoth() string {
	return gaugeProfileTestFiction(gaugeProfileTestStill,
		"  - "+gaugeProfileTestTach("tach", "", gaugeProfileTestRound,
			gaugeProfileTestNeedles(gaugeProfileTestNeedle))+"\n"+
			gaugeProfileTestBlade("", ""))
}

// TestAComponentNamingAnInstrumentNodeGivesOnlyItsParts
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: the component assembled/tach has the parts under tach and not the blade beside it
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_component_naming_an_instrument_node_gives_only_its_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAComponentNamingAnInstrumentNodeGivesOnlyItsParts(t *testing.T) {
	bound := cluster.Bound{}
	provider := gaugeProfileTestProvider(t, gaugeProfileTestBoth(), &bound, "assembled/tach")
	names := gaugeProfileTestNames(gaugeProfileTestPoses(t, provider, 0))
	if len(names) == 0 {
		t.Fatalf("the component has no parts")
	}
	for _, name := range names {
		if !strings.HasPrefix(name, "tach/") {
			t.Errorf("the part %q is not under tach", name)
		}
	}
}

// TestAComponentNamingTheBladeBesideAnInstrumentGivesOnlyTheBlade
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: the component assembled/blade has the blade alone and a ghost component is refused
//	anti-test of: TestAComponentNamingAnInstrumentNodeGivesOnlyItsParts
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_component_naming_the_blade_beside_an_instrument_gives_only_the_blade
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAComponentNamingTheBladeBesideAnInstrumentGivesOnlyTheBlade(t *testing.T) {
	bound := cluster.Bound{}
	provider := gaugeProfileTestProvider(t, gaugeProfileTestBoth(), &bound, "assembled/blade")
	names := gaugeProfileTestNames(gaugeProfileTestPoses(t, provider, 0))
	if !slices.Equal(names, []string{"blade"}) {
		t.Errorf("the component's parts are %v, want just blade", names)
	}
	_, err := gaugeProfileTestRead(gaugeProfileTestBoth(), &bound, "assembled/ghost")
	gaugeProfileTestMentions(t, "a component with no parts", err)
}

// TestAnInstrumentsPartsAreNamedUnderTheNodesPath
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: a bezelled, glazed instrument with a tailed needle has its parts under tach/
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instruments_parts_are_named_under_the_nodes_path
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentsPartsAreNamedUnderTheNodesPath(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestBezelled, gaugeProfileTestNeedles(gaugeProfileTestNeedleTail)+", glass: true")
	got := gaugeProfileTestNames(gaugeProfileTestPosesOf(t, raw, 0))
	want := []string{"tach/bezel", "tach/case", "tach/face", "tach/glass",
		"tach/rpm/hand", "tach/rpm/hub", "tach/rpm/tail"}
	if !slices.Equal(got, want) {
		t.Fatalf("the parts are %v, want %v", got, want)
	}
}

// TestAnInstrumentWithNoBezelTailOrGlassHasNoSuchParts
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: with no bezel, tail or glass an instrument has a case, a face, a hand and a hub only
//	anti-test of: TestAnInstrumentsPartsAreNamedUnderTheNodesPath
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_with_no_bezel_tail_or_glass_has_no_such_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithNoBezelTailOrGlassHasNoSuchParts(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestRound, gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	got := gaugeProfileTestNames(gaugeProfileTestPosesOf(t, raw, 0))
	want := []string{"tach/case", "tach/face", "tach/rpm/hand", "tach/rpm/hub"}
	if !slices.Equal(got, want) {
		t.Fatalf("the parts are %v, want %v", got, want)
	}
}

// TestANeedleTurnsWithItsSignalAndTheCaseStandsStill
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: as rpm climbs from four to eight the needle's parts turn 135 degrees and the case stays
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_needle_turns_with_its_signal_and_the_case_stands_still
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANeedleTurnsWithItsSignalAndTheCaseStandsStill(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestClimb, "",
		gaugeProfileTestBezelled, gaugeProfileTestNeedles(gaugeProfileTestNeedleTail))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	before := gaugeProfileTestPoses(t, provider, 0)
	after := gaugeProfileTestPoses(t, provider, 2*gaugeProfileTestSecond)
	// The needle is made pointing up. At four it is unturned, and at
	// eight it is 135 degrees clockwise, which sends up right and down.
	hand0 := gaugeProfileTestPart(t, before, "tach/rpm/hand")
	hand2 := gaugeProfileTestPart(t, after, "tach/rpm/hand")
	if got := gaugeProfileTestUp(hand0); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
		t.Errorf("at four the hand points %v, want straight up", got)
	}
	if got, want := gaugeProfileTestUp(hand2), maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0); !got.Near(want, gaugeProfileTestSlop) {
		t.Errorf("at eight the hand points %v, want %v", got, want)
	}
	// The tail and the hub are on the same turn as the hand.
	for _, part := range []string{"tach/rpm/tail", "tach/rpm/hub"} {
		if !gaugeProfileTestSameTurn(gaugeProfileTestPart(t, before, part), hand0) ||
			!gaugeProfileTestSameTurn(gaugeProfileTestPart(t, after, part), hand2) {
			t.Errorf("%s does not turn with the hand", part)
		}
	}
	// The case, face and bezel do not move at all.
	for _, part := range []string{"tach/case", "tach/face", "tach/bezel"} {
		if gaugeProfileTestPart(t, before, part) != gaugeProfileTestPart(t, after, part) {
			t.Errorf("%s moved between nought and two seconds", part)
		}
	}
}

// TestNothingOfAnInstrumentMovesWhenItsSignalIsHeld
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: with rpm held at four no part of the instrument is posed differently at two seconds
//	anti-test of: TestANeedleTurnsWithItsSignalAndTheCaseStandsStill
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.nothing_of_an_instrument_moves_when_its_signal_is_held
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNothingOfAnInstrumentMovesWhenItsSignalIsHeld(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestBezelled, gaugeProfileTestNeedles(gaugeProfileTestNeedleTail))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	before := gaugeProfileTestPoses(t, provider, 0)
	after := gaugeProfileTestPoses(t, provider, 2*gaugeProfileTestSecond)
	if len(before) == 0 {
		t.Fatal("the instrument has no parts")
	}
	for path, pose := range before {
		if after[path] != pose {
			t.Errorf("%s moved from %v to %v with its signal held", path, pose, after[path])
		}
	}
}

// TestAnInstrumentNodesAtMovesEveryPartOfIt
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: a node at half a metre across and a quarter up has every part that far from where it was
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_nodes_at_moves_every_part_of_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentNodesAtMovesEveryPartOfIt(t *testing.T) {
	content := gaugeProfileTestNeedles(gaugeProfileTestNeedleTail)
	plain := gaugeProfileTestTachProfile(gaugeProfileTestClimb, "",
		gaugeProfileTestBezelled, content)
	moved := gaugeProfileTestTachProfile(gaugeProfileTestClimb, "at: [0.5, 0.25, 0], ",
		gaugeProfileTestBezelled, content)
	for _, at := range []time.Duration{0, 2 * gaugeProfileTestSecond} {
		before := gaugeProfileTestPosesOf(t, plain, at)
		after := gaugeProfileTestPosesOf(t, moved, at)
		if len(before) == 0 || len(after) != len(before) {
			t.Fatalf("there are %d parts, and %d once moved", len(before), len(after))
		}
		for path, pose := range before {
			// Half a metre across, a quarter of a metre up, and not along.
			want := pose.Origin.Add(maths.V(0.5, 0.25, 0))
			if got := gaugeProfileTestPart(t, after, path).Origin; !got.Near(want, gaugeProfileTestSlop) {
				t.Errorf("at %v %s is at %v, want %v", at, path, got, want)
			}
		}
	}
}

// TestAnInstrumentNodesAtDoesNotTurnAnyPartOfIt
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: the same node at that place has every part turned just as it was, whatever the time
//	anti-test of: TestAnInstrumentNodesAtMovesEveryPartOfIt
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_nodes_at_does_not_turn_any_part_of_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentNodesAtDoesNotTurnAnyPartOfIt(t *testing.T) {
	content := gaugeProfileTestNeedles(gaugeProfileTestNeedleTail)
	plain := gaugeProfileTestTachProfile(gaugeProfileTestClimb, "",
		gaugeProfileTestBezelled, content)
	moved := gaugeProfileTestTachProfile(gaugeProfileTestClimb, "at: [0.5, 0.25, 0], ",
		gaugeProfileTestBezelled, content)
	for _, at := range []time.Duration{0, gaugeProfileTestSecond, 2 * gaugeProfileTestSecond} {
		before := gaugeProfileTestPosesOf(t, plain, at)
		after := gaugeProfileTestPosesOf(t, moved, at)
		for path, pose := range before {
			if !gaugeProfileTestSameTurn(pose, gaugeProfileTestPart(t, after, path)) {
				t.Errorf("at %v a node's at turned %s", at, path)
			}
		}
	}
}

// TestAnInstrumentThatDoesNotValidateIsRefusedWithTheNodesPath
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: a needle of no length, a case of no shape, no face role or a backward scale is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_that_does_not_validate_is_refused_with_the_nodes_path
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatDoesNotValidateIsRefusedWithTheNodesPath(t *testing.T) {
	good := gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestRound, gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	for what, change := range map[string][2]string{
		"a needle of no length": {"length: 20", "length: 0"},
		"a case of no shape":    {"case: {radius: 30, depth: 10}", "case: {depth: 10}"},
		"no face role":          {`face: "#202020", `, ""},
		"a backward scale":      {"least: 0, most: 8", "least: 8, most: 0"},
	} {
		raw := gaugeProfileTestAdjust(t, good, change[0], change[1])
		_, err := gaugeProfileTestRead(raw, nil, "")
		gaugeProfileTestMentions(t, what, err, "tach")
	}
}

// TestTheSameInstrumentWithNoFaultIsRead
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: the instrument those were made from, with nothing changed, is read
//	anti-test of: TestAnInstrumentThatDoesNotValidateIsRefusedWithTheNodesPath
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_same_instrument_with_no_fault_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameInstrumentWithNoFaultIsRead(t *testing.T) {
	good := gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestRound, gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	if _, err := gaugeProfileTestRead(good, nil, ""); err != nil {
		t.Fatalf("a good instrument was refused: %v", err)
	}
}

// TestAnInstrumentNodeThatAlsoHasASolidOrPartsIsRefused
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: an instrument node that also gives a solid, or parts, is refused with its path
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_node_that_also_has_a_solid_or_parts_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentNodeThatAlsoHasASolidOrPartsIsRefused(t *testing.T) {
	content := gaugeProfileTestNeedles(gaugeProfileTestNeedle)
	for what, extras := range map[string]string{
		"a solid": "solid: {kind: box, finish: board, size: [0.1, 0.1, 0.1]}, ",
		"parts":   "parts: [{id: pin, solid: {kind: box, finish: board, size: [0.1, 0.1, 0.1]}}], ",
	} {
		raw := gaugeProfileTestTachProfile(gaugeProfileTestStill, extras,
			gaugeProfileTestRound, content)
		_, err := gaugeProfileTestRead(raw, nil, "")
		gaugeProfileTestMentions(t, "an instrument with "+what, err, "tach")
	}
}

// TestAnInstrumentNodeWithOnlyPlacementBesideItIsRead
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: an instrument node that gives only at, rotate-deg and explode beside it is read
//	anti-test of: TestAnInstrumentNodeThatAlsoHasASolidOrPartsIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_node_with_only_placement_beside_it_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentNodeWithOnlyPlacementBesideItIsRead(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestStill,
		"at: [0.1, 0, 0], rotate-deg: [0, 0, 90], explode: [0, 0, 0.2], ",
		gaugeProfileTestRound, gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	if _, err := gaugeProfileTestRead(raw, nil, ""); err != nil {
		t.Fatalf("an instrument with a placement was refused: %v", err)
	}
}

// TestAnInstrumentReadingASignalNobodyGivesIsRefusedByName
//
//	tests: mechanismMaker.gauge, ReadGadgetAssemblyWithSignals
//	behaviour: an instrument whose needle reads rpm is refused, saying rpm, when rpm is not given
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_reading_a_signal_nobody_gives_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentReadingASignalNobodyGivesIsRefusedByName(t *testing.T) {
	// The needle is named rpm and reads engine-speed, so that the name of
	// the signal in the error is not the name of the needle's part.
	content := gaugeProfileTestNeedles(gaugeProfileTestNeedleEngine)
	nothing := gaugeProfileTestTachProfile("", "", gaugeProfileTestRound, content)
	_, err := gaugeProfileTestRead(nothing, nil, "")
	gaugeProfileTestMentions(t, "an instrument with nothing given", err, "engine-speed")
	elsewhere := gaugeProfileTestTachProfile("  speed: {const: 4}\n", "",
		gaugeProfileTestRound, content)
	_, err = gaugeProfileTestRead(elsewhere, nil, "")
	gaugeProfileTestMentions(t, "an instrument with another signal written", err, "engine-speed")
	bound := cluster.Bound{Signals: map[string]reading.Signal{"speed": reading.Const(4)}}
	_, err = gaugeProfileTestRead(nothing, &bound, "")
	gaugeProfileTestMentions(t, "an instrument with another signal bound", err, "engine-speed")
}

// TestAnInstrumentReadsASignalWrittenOrBoundOfItsName
//
//	tests: mechanismMaker.gauge, ReadGadgetAssemblyWithSignals
//	behaviour: the same instrument is read with rpm written, or bound, and a bound rpm moves its needle
//	anti-test of: TestAnInstrumentReadingASignalNobodyGivesIsRefusedByName
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_reads_a_signal_written_or_bound_of_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentReadsASignalWrittenOrBoundOfItsName(t *testing.T) {
	content := gaugeProfileTestNeedles(gaugeProfileTestNeedleEngine)
	written := gaugeProfileTestTachProfile("  engine-speed: {const: 4}\n", "",
		gaugeProfileTestRound, content)
	if _, err := gaugeProfileTestRead(written, nil, ""); err != nil {
		t.Fatalf("an instrument with its signal written was refused: %v", err)
	}
	bare := gaugeProfileTestTachProfile("", "", gaugeProfileTestRound, content)
	bound := cluster.Bound{Signals: map[string]reading.Signal{"engine-speed": reading.Const(8)}}
	poses := gaugeProfileTestPoses(t, gaugeProfileTestProvider(t, bare, &bound, ""), 0)
	// Bound at eight: the hand is 135 degrees clockwise.
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(gaugeProfileTestPart(t, poses, "tach/rpm/hand")); !got.Near(want, gaugeProfileTestSlop) {
		t.Fatalf("a bound rpm of eight points the hand %v, want %v", got, want)
	}
}

// gaugeProfileTestHorizon is an instrument node of a horizon named ball
// reading the attitude horizon. Picked by the cluster work, 2026-12-15.
func gaugeProfileTestHorizon() string {
	return gaugeProfileTestTachProfile("", "", gaugeProfileTestDeep,
		"horizons: [{id: ball, attitude: horizon, at: {x: 0, y: 0}, radius: 10}]")
}

// TestAnInstrumentsHorizonFollowsTheAttitudeBoundToIt
//
//	tests: mechanismMaker.gauge, ReadGadgetAssemblyWithSignals
//	behaviour: a horizon on a pitch climbing to twenty degrees turns by that, and the case stays
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instruments_horizon_follows_the_attitude_bound_to_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentsHorizonFollowsTheAttitudeBoundToIt(t *testing.T) {
	bound := cluster.Bound{Attitudes: map[string]reading.AttitudeSignal{
		"horizon": reading.Posed{Pitch: reading.Ramp{From: 0, To: 20,
			Over: 2 * gaugeProfileTestSecond}}}}
	provider := gaugeProfileTestProvider(t, gaugeProfileTestHorizon(), &bound, "")
	before := gaugeProfileTestPoses(t, provider, 0)
	after := gaugeProfileTestPoses(t, provider, 2*gaugeProfileTestSecond)
	if got := gaugeProfileTestUp(gaugeProfileTestPart(t, before, "tach/ball")); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
		t.Errorf("level, the ball's up goes to %v", got)
	}
	// Twenty degrees of pitch: (0, cos 20, sin 20).
	want := maths.V(0, 0.9396926207859084, 0.3420201433256687)
	if got := gaugeProfileTestUp(gaugeProfileTestPart(t, after, "tach/ball")); !got.Near(want, gaugeProfileTestSlop) {
		t.Errorf("at twenty degrees of pitch the ball's up goes to %v, want %v", got, want)
	}
	if gaugeProfileTestPart(t, before, "tach/case") != gaugeProfileTestPart(t, after, "tach/case") {
		t.Error("the case moved with the attitude")
	}
}

// TestAnInstrumentsHorizonWithNoAttitudeBoundIsRefusedByName
//
//	tests: mechanismMaker.gauge, ReadGadgetAssemblyWithSignals
//	behaviour: an instrument with a horizon on horizon is refused, saying horizon, when none is bound
//	anti-test of: TestAnInstrumentsHorizonFollowsTheAttitudeBoundToIt
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instruments_horizon_with_no_attitude_bound_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentsHorizonWithNoAttitudeBoundIsRefusedByName(t *testing.T) {
	_, err := gaugeProfileTestRead(gaugeProfileTestHorizon(), nil, "")
	gaugeProfileTestMentions(t, "a horizon with nothing bound", err, "horizon")
	other := cluster.Bound{Attitudes: map[string]reading.AttitudeSignal{"compass": reading.Posed{}}}
	_, err = gaugeProfileTestRead(gaugeProfileTestHorizon(), &other, "")
	gaugeProfileTestMentions(t, "a horizon with another attitude bound", err, "horizon")
}

// TestAnInstrumentNodeWithAJointOfItsOwnCarriesEveryPartOnIt
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: a turn on the instrument node itself turns its case 135 degrees as rpm climbs to eight
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_node_with_a_joint_of_its_own_carries_every_part_on_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentNodeWithAJointOfItsOwnCarriesEveryPartOnIt(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestClimb,
		"joint: "+gaugeProfileTestTurn+", ", gaugeProfileTestRound,
		gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	before := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "tach/case")
	after := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 2*gaugeProfileTestSecond), "tach/case")
	// Unturned at four; at eight a hundred and thirty five degrees
	// clockwise, which sends up right and down.
	if got := gaugeProfileTestUp(before); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
		t.Errorf("at four the case's up goes to %v", got)
	}
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(after); !got.Near(want, gaugeProfileTestSlop) {
		t.Errorf("at eight the case's up goes to %v, want %v", got, want)
	}
}

// TestAnInstrumentNodeWithNoJointOfItsOwnKeepsItsCaseStill
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: the same node with no joint of its own has a case posed the same at nought and two seconds
//	anti-test of: TestAnInstrumentNodeWithAJointOfItsOwnCarriesEveryPartOnIt
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_instrument_node_with_no_joint_of_its_own_keeps_its_case_still
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentNodeWithNoJointOfItsOwnKeepsItsCaseStill(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestClimb, "",
		gaugeProfileTestRound, gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	before := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "tach/case")
	after := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 2*gaugeProfileTestSecond), "tach/case")
	if before != after {
		t.Errorf("a case with no joint above it moved from %v to %v", before, after)
	}
}

// TestInTheExplodedViewAnInstrumentsPartsAreMovedOutByTheNodesExplode
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: exploded, a node with explode 0.2 along z has every part 0.2 further along z
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.in_the_exploded_view_an_instruments_parts_are_moved_out_by_the_nodes_explode
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInTheExplodedViewAnInstrumentsPartsAreMovedOutByTheNodesExplode(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestStill, "explode: [0, 0, 0.2], ",
		gaugeProfileTestBezelled, gaugeProfileTestNeedles(gaugeProfileTestNeedle))
	assembled := gaugeProfileTestPoses(t, gaugeProfileTestProvider(t, raw, nil, "assembled"), 0)
	exploded := gaugeProfileTestPoses(t, gaugeProfileTestProvider(t, raw, nil, "exploded"), 0)
	if len(assembled) == 0 || len(exploded) != len(assembled) {
		t.Fatalf("there are %d parts assembled and %d exploded", len(assembled), len(exploded))
	}
	for path, pose := range assembled {
		want := pose.Origin.Add(maths.V(0, 0, 0.2))
		if got := gaugeProfileTestPart(t, exploded, path).Origin; !got.Near(want, gaugeProfileTestSlop) {
			t.Errorf("%s exploded is at %v, want %v", path, got, want)
		}
	}
}

// TestAssembledAnInstrumentNodesExplodeMovesNothing
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: assembled, a node with an explode has its parts where the node with none has them
//	anti-test of: TestInTheExplodedViewAnInstrumentsPartsAreMovedOutByTheNodesExplode
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.assembled_an_instrument_nodes_explode_moves_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAssembledAnInstrumentNodesExplodeMovesNothing(t *testing.T) {
	content := gaugeProfileTestNeedles(gaugeProfileTestNeedle)
	spread := gaugeProfileTestTachProfile(gaugeProfileTestStill, "explode: [0, 0, 0.2], ",
		gaugeProfileTestBezelled, content)
	plain := gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestBezelled, content)
	with := gaugeProfileTestPoses(t, gaugeProfileTestProvider(t, spread, nil, "assembled"), 0)
	without := gaugeProfileTestPoses(t, gaugeProfileTestProvider(t, plain, nil, "assembled"), 0)
	if len(without) == 0 || len(with) != len(without) {
		t.Fatalf("there are %d parts with an explode and %d without", len(with), len(without))
	}
	for path, pose := range without {
		if got := gaugeProfileTestPart(t, with, path); got != pose {
			t.Errorf("%s assembled is %v with an explode, %v without", path, got, pose)
		}
	}
}

// gaugeProfileTestTapes is the content of an instrument of count tapes
// named t0 and on, each reading the signal level. A tape is one solid,
// printed nothing and worn from the one shared material, so many of them
// are cheap to lay out. Picked by the cluster work, 2026-12-15.
func gaugeProfileTestTapes(count int) string {
	tapes := make([]string, count)
	for place := range tapes {
		tapes[place] = fmt.Sprintf("{id: t%d, signal: level, "+
			"scale: {least: 0, most: 1, travel: 10}, at: {x: 0, y: 0}, "+
			"wide: 1, tall: 1}", place)
	}
	return "tapes: [" + strings.Join(tapes, ", ") + "]"
}

// gaugeProfileTestMany is a made-up profile of one instrument node
// repeated four times, each instrument having count tapes. Picked by the
// cluster work, 2026-12-15: an instrument is a case, a face and a solid
// for each tape, and the limit on solids is twelve thousand.
func gaugeProfileTestMany(count int) string {
	return gaugeProfileTestFiction("  level: {const: 0}\n",
		"  - "+gaugeProfileTestTach("gauge",
			"repeat: {count: 4, step: [0.1, 0, 0]}, ",
			gaugeProfileTestRound, gaugeProfileTestTapes(count))+"\n")
}

// TestInstrumentsCountTowardTheLimitOnSolids
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: four instruments of 2999 tapes, which are 12004 solids, are refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.instruments_count_toward_the_limit_on_solids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentsCountTowardTheLimitOnSolids(t *testing.T) {
	// An instrument of 2999 tapes is a case, a face and 2999 tapes:
	// 3001 solids. Four of them are 12004, which is over the limit of
	// 12000.
	_, err := gaugeProfileTestRead(gaugeProfileTestMany(2999), nil, "")
	gaugeProfileTestMentions(t, "twelve thousand and four solids", err,
		"12000")
}

// TestInstrumentsAtTheLimitOnSolidsAreRead
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: four instruments of 2998 tapes, which are exactly 12000 solids, are read
//	anti-test of: TestInstrumentsCountTowardTheLimitOnSolids
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.instruments_at_the_limit_on_solids_are_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInstrumentsAtTheLimitOnSolidsAreRead(t *testing.T) {
	// An instrument of 2998 tapes is a case, a face and 2998 tapes:
	// 3000 solids. Four of them are exactly 12000, the limit, which
	// is allowed.
	if _, err := gaugeProfileTestRead(gaugeProfileTestMany(2998), nil, ""); err != nil {
		t.Fatalf("twelve thousand solids were refused: %v", err)
	}
}

// gaugeProfileTestDrives is the source line of a profile that has a
// drive named crank, for the joints that follow a drive.
const gaugeProfileTestDrives = gaugeProfileTestFictionLine +
	"drives:\n  crank: {hz: 1}\n"

// TestADriveJointThatGivesAGaugeFieldIsRefused
//
//	tests: ReadGadgetAssembly, mechanismJoint.refuseGauge
//	behaviour: a spin that gives a signal, attitude, scale, step, place, faces, snap or gain is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_drive_joint_that_gives_a_gauge_field_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADriveJointThatGivesAGaugeFieldIsRefused(t *testing.T) {
	for what, extra := range map[string]string{
		"a signal":     "signal: rpm",
		"an attitude":  "attitude: horizon",
		"a scale":      "scale: " + gaugeProfileTestDial,
		"a step":       "step: 1",
		"a place":      "place: 1",
		"faces":        "faces: 2",
		"a snap":       "snap-s: 1",
		"a pitch gain": "pitch-gain: 1",
	} {
		raw := gaugeProfileTestProfile(gaugeProfileTestDrives, "",
			gaugeProfileTestBlade("", "{kind: spin, drive: crank, "+extra+"}"))
		_, err := gaugeProfileTestRead(raw, nil, "")
		gaugeProfileTestMentions(t, "a spin that gives "+what, err, "blade", "spin")
	}
}

// TestADriveJointThatGivesNoGaugeFieldIsReadAndTurns
//
//	tests: ReadGadgetAssembly, mechanismJoint.refuseGauge
//	behaviour: the same spin with only a drive and a ratio is read, and turns as its drive runs
//	anti-test of: TestADriveJointThatGivesAGaugeFieldIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_drive_joint_that_gives_no_gauge_field_is_read_and_turns
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADriveJointThatGivesNoGaugeFieldIsReadAndTurns(t *testing.T) {
	raw := gaugeProfileTestProfile(gaugeProfileTestDrives, "",
		gaugeProfileTestBlade("", "{kind: spin, drive: crank, ratio: 1}"))
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	before := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 0), "blade")
	// A quarter of a second on a drive of one hertz is a quarter turn.
	after := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider, 250*time.Millisecond), "blade")
	if gaugeProfileTestSameTurn(before, after) {
		t.Errorf("a spin on a drive of one hertz did not turn in a quarter second")
	}
}

// TestAValueFrameOfAKindThatFollowsNoSignalIsRefused
//
//	tests: mechanismNode.valueFrame
//	behaviour: a joint of kind spin, pulse, nothing or Turn, given a signal and a scale, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_value_frame_of_a_kind_that_follows_no_signal_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAValueFrameOfAKindThatFollowsNoSignalIsRefused(t *testing.T) {
	for _, kind := range []string{"spin", "pulse", "", "Turn"} {
		node := gaugeProfileTestTurnNode()
		node.Joint.Kind = kind
		_, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes())
		gaugeProfileTestMentions(t, fmt.Sprintf("a joint of kind %q", kind), err)
	}
}

// TestTheSameValueFrameOfKindTurnIsTaken
//
//	tests: mechanismNode.valueFrame
//	behaviour: the same node with the kind turn is taken, and so is it with its kind slide
//	anti-test of: TestAValueFrameOfAKindThatFollowsNoSignalIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_same_value_frame_of_kind_turn_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameValueFrameOfKindTurnIsTaken(t *testing.T) {
	for _, kind := range []string{"turn", "slide"} {
		node := gaugeProfileTestTurnNode()
		node.Joint.Kind = kind
		if _, err := node.valueFrame(gaugeProfileTestBoundSignals(),
			gaugeProfileTestBoundAttitudes()); err != nil {
			t.Errorf("a joint of kind %q was refused: %v", kind, err)
		}
	}
}

// TestATimeThatIsNotANumberOrIsFarTooLongIsRefused
//
//	tests: profileSignals, mechanismNode.valueFrame
//	behaviour: a nan or a billion and one seconds in a ramp, table, lag or flap, or a nan const, is refused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_time_that_is_not_a_number_or_is_far_too_long_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimeThatIsNotANumberOrIsFarTooLongIsRefused(t *testing.T) {
	// A billion seconds is the most a profile may write, picked by the
	// cluster work, 2026-12-15, so this is one more, and nan is none.
	const toolong = 1e9 + 1
	nan := math.NaN()
	for what, bad := range map[string]mechanismSignal{
		"a nan ramp start":      {Ramp: &mechanismRamp{To: 1, StartS: nan}},
		"a ramp over too long":  {Ramp: &mechanismRamp{To: 1, OverS: toolong}},
		"a nan table time":      {Table: &mechanismTable{TimesS: []float64{nan}, Values: []float64{1}}},
		"a lag tau too long":    {Lag: &mechanismLag{Of: "other", TauS: toolong}},
		"a lag step below that": {Lag: &mechanismLag{Of: "other", TauS: 1, StepS: -toolong}},
		"a nan const":           {Const: gaugeProfileTestFloat(nan)},
		"an infinite const":     {Const: gaugeProfileTestFloat(math.Inf(1))},
	} {
		_, err := profileSignals(map[string]mechanismSignal{
			"bad": bad, "other": gaugeProfileTestConst(2)}, nil)
		gaugeProfileTestMentions(t, what, err)
	}
	for what, snap := range map[string]float64{"a nan snap": nan, "a snap too long": toolong} {
		node := mechanismNode{ID: "blade", Joint: &mechanismJoint{Kind: "flap",
			Gauge: mechanismGauge{Signal: "rpm", Faces: 2, SnapS: snap}}}
		_, err := node.valueFrame(gaugeProfileTestBoundSignals(), nil)
		gaugeProfileTestMentions(t, what, err, "snap-s")
	}
}

// TestATimeOfAThousandMillionSecondsEitherWayIsRead
//
//	tests: profileSignals, mechanismNode.valueFrame
//	behaviour: times of a billion seconds, either way, and a big finite const are read
//	anti-test of: TestATimeThatIsNotANumberOrIsFarTooLongIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_time_of_a_thousand_million_seconds_either_way_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATimeOfAThousandMillionSecondsEitherWayIsRead(t *testing.T) {
	const most = 1e9
	got := gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"other": gaugeProfileTestConst(2),
		"late":  {Ramp: &mechanismRamp{To: 1, StartS: most, OverS: most}},
		"early": {Ramp: &mechanismRamp{To: 1, StartS: -most}},
		"point": {Table: &mechanismTable{TimesS: []float64{-most, most}, Values: []float64{0, 1}}},
		"slow":  {Lag: &mechanismLag{Of: "other", TauS: most, StepS: most}},
		"big":   gaugeProfileTestConst(1e300),
	}, nil)
	gaugeProfileTestWantValue(t, got, "late", 0, 0)
	gaugeProfileTestWantValue(t, got, "early", 0, 1)
	gaugeProfileTestWantValue(t, got, "point", 0, 0.5)
	node := mechanismNode{ID: "blade", Joint: &mechanismJoint{Kind: "flap",
		Gauge: mechanismGauge{Signal: "rpm", Faces: 2, SnapS: most}}}
	if _, err := node.valueFrame(gaugeProfileTestBoundSignals(), nil); err != nil {
		t.Errorf("a snap of a billion seconds was refused: %v", err)
	}
}

// gaugeProfileTestLibrary is a library holding one template of one
// instrument node named dial, which reads the signal rpm. Picked by the
// cluster work, 2026-12-15.
func gaugeProfileTestLibrary() string {
	return "version: gadget-library/v1\ntemplates:\n  gauge:\n    - " +
		gaugeProfileTestTach("dial", "", gaugeProfileTestRound,
			gaugeProfileTestNeedles(gaugeProfileTestNeedle)) + "\n"
}

// gaugeProfileTestLibraried is a made-up profile with that library,
// using its template at a node named tach.
func gaugeProfileTestLibraried() string {
	return gaugeProfileTestHead + gaugeProfileTestFictionLine +
		"libraries: [gauges.yaml]\n" +
		"parts:\n  - {id: tach, use: gauge}\n"
}

// gaugeProfileTestLoad is a loader that has the library and no other
// file.
func gaugeProfileTestLoad(file string) ([]byte, error) {
	if file != "gauges.yaml" {
		return nil, fmt.Errorf("no file %q", file)
	}
	return []byte(gaugeProfileTestLibrary()), nil
}

// TestALibraryTemplateWithAnInstrumentReadsTheSignalsBoundToTheProfile
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: an instrument in a library template, used by a node, follows the bound rpm of eight
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_library_template_with_an_instrument_reads_the_signals_bound_to_the_profile
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestALibraryTemplateWithAnInstrumentReadsTheSignalsBoundToTheProfile(t *testing.T) {
	bound := cluster.Bound{Signals: map[string]reading.Signal{"rpm": reading.Const(8)}}
	row, err := ReadGadgetAssemblyWithSignals("profile.yaml",
		[]byte(gaugeProfileTestLibraried()), "", gaugeProfileTestLoad, bound)
	if err != nil {
		t.Fatalf("a profile with a library was refused: %v", err)
	}
	provider, err := GadgetAssemblyProvider(row)
	if err != nil {
		t.Fatal(err)
	}
	poses := gaugeProfileTestPoses(t, provider, 0)
	// The parts are under the node, then the template's node, then the
	// instrument's own names; the hand is 135 degrees clockwise at eight.
	want := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(gaugeProfileTestPart(t, poses, "tach/dial/rpm/hand")); !got.Near(want, gaugeProfileTestSlop) {
		t.Fatalf("the hand points %v, want %v", got, want)
	}
}

// TestAProfileWithALibraryAndNoLoaderIsRefused
//
//	tests: ReadGadgetAssemblyWithSignals
//	behaviour: the same profile given no loader, or a loader without the file, is refused
//	anti-test of: TestALibraryTemplateWithAnInstrumentReadsTheSignalsBoundToTheProfile
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_profile_with_a_library_and_no_loader_is_refused
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWithALibraryAndNoLoaderIsRefused(t *testing.T) {
	bound := cluster.Bound{Signals: map[string]reading.Signal{"rpm": reading.Const(8)}}
	_, err := ReadGadgetAssemblyWithSignals("profile.yaml",
		[]byte(gaugeProfileTestLibraried()), "", nil, bound)
	gaugeProfileTestMentions(t, "a library with no loader", err, "loader")
	empty := func(string) ([]byte, error) { return nil, fmt.Errorf("nothing here") }
	_, err = ReadGadgetAssemblyWithSignals("profile.yaml",
		[]byte(gaugeProfileTestLibraried()), "", empty, bound)
	gaugeProfileTestMentions(t, "a library the loader lacks", err, "gauges.yaml")
}

// gaugeProfileTestCover is a made-up profile of an instrument node
// named tach that covers, and a blade beside it.
func gaugeProfileTestCover() string {
	return gaugeProfileTestFiction(gaugeProfileTestStill,
		"  - "+gaugeProfileTestTach("tach", "cover: true, ",
			gaugeProfileTestRound,
			gaugeProfileTestNeedles(gaugeProfileTestNeedle))+"\n"+
			gaugeProfileTestBlade("", ""))
}

// TestInTheCutawayViewAnInstrumentMarkedCoverIsLeftOut
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: cutaway, an instrument node marked cover has no parts, and the blade beside it stays
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.in_the_cutaway_view_an_instrument_marked_cover_is_left_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInTheCutawayViewAnInstrumentMarkedCoverIsLeftOut(t *testing.T) {
	provider := gaugeProfileTestProvider(t, gaugeProfileTestCover(), nil, "cutaway")
	names := gaugeProfileTestNames(gaugeProfileTestPoses(t, provider, 0))
	if !slices.Equal(names, []string{"blade"}) {
		t.Fatalf("the cutaway's parts are %v, want just blade", names)
	}
}

// TestInTheAssembledViewAnInstrumentMarkedCoverIsThere
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: assembled, the same instrument node has its parts as well as the blade
//	anti-test of: TestInTheCutawayViewAnInstrumentMarkedCoverIsLeftOut
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.in_the_assembled_view_an_instrument_marked_cover_is_there
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestInTheAssembledViewAnInstrumentMarkedCoverIsThere(t *testing.T) {
	provider := gaugeProfileTestProvider(t, gaugeProfileTestCover(), nil, "assembled")
	got := gaugeProfileTestNames(gaugeProfileTestPoses(t, provider, 0))
	want := []string{"blade", "tach/case", "tach/face", "tach/rpm/hand", "tach/rpm/hub"}
	if !slices.Equal(got, want) {
		t.Fatalf("the assembled parts are %v, want %v", got, want)
	}
}

// gaugeProfileTestLettered is a made-up profile of an instrument of a
// face of words in the given font, with the signal rpm. The anchor is
// two, which is the middle of the words.
func gaugeProfileTestLettered(font string) string {
	return gaugeProfileTestTachProfile(gaugeProfileTestStill, "",
		gaugeProfileTestRound, "faces: [{words: [{text: RPM, tall: 3, "+
			"at: {x: 0, y: -12}, anchor: 2"+font+"}]}], "+
			gaugeProfileTestNeedles(gaugeProfileTestNeedle))
}

// TestAFaceLetteredInAFontNobodyKnowsIsRefusedWithThePathAndTheFont
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: a face word in the font no-such-face is refused, saying tach and the font
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_face_lettered_in_a_font_nobody_knows_is_refused_with_the_path_and_the_font
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceLetteredInAFontNobodyKnowsIsRefusedWithThePathAndTheFont(t *testing.T) {
	_, err := gaugeProfileTestRead(gaugeProfileTestLettered(", font: no-such-face"), nil, "")
	gaugeProfileTestMentions(t, "a word in an unknown font", err, "tach", "no-such-face")
}

// TestAFaceLetteredInThePlainFontIsRead
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: the same face with no font is lettered in the plain face and read, with its parts
//	anti-test of: TestAFaceLetteredInAFontNobodyKnowsIsRefusedWithThePathAndTheFont
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_face_lettered_in_the_plain_font_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceLetteredInThePlainFontIsRead(t *testing.T) {
	got := gaugeProfileTestNames(gaugeProfileTestPosesOf(t, gaugeProfileTestLettered(""), 0))
	want := []string{"tach/case", "tach/face", "tach/rpm/hand", "tach/rpm/hub"}
	if !slices.Equal(got, want) {
		t.Fatalf("the parts are %v, want %v", got, want)
	}
}

// gaugeProfileTestCounter is a made-up profile of an instrument of one
// counter of the given faces on a drum, reading the signal level.
func gaugeProfileTestCounter(faces int) string {
	return gaugeProfileTestFiction("  level: {const: 0}\n",
		"  - "+gaugeProfileTestTach("tach", "", gaugeProfileTestDeep,
			fmt.Sprintf("counters: [{id: odo, signal: level, step: 1, "+
				"drums: 1, faces: %d, at: {x: 0, y: 0}, wide: 5, "+
				"tall: 8}]", faces))+"\n")
}

// TestADrumOfThreeFacesIsRefusedWithThePathOfTheInstrument
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: a counter whose drum has three faces cannot be laid out, and is refused saying tach
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_drum_of_three_faces_is_refused_with_the_path_of_the_instrument
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumOfThreeFacesIsRefusedWithThePathOfTheInstrument(t *testing.T) {
	_, err := gaugeProfileTestRead(gaugeProfileTestCounter(3), nil, "")
	gaugeProfileTestMentions(t, "a drum of three faces", err, "tach")
}

// TestADrumOfTenFacesIsLaidOutAsPartsUnderTheInstrument
//
//	tests: mechanismMaker.gauge, ReadGadgetAssembly
//	behaviour: the same counter with ten faces is read, its drum a part under tach/odo
//	anti-test of: TestADrumOfThreeFacesIsRefusedWithThePathOfTheInstrument
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_drum_of_ten_faces_is_laid_out_as_parts_under_the_instrument
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADrumOfTenFacesIsLaidOutAsPartsUnderTheInstrument(t *testing.T) {
	poses := gaugeProfileTestPosesOf(t, gaugeProfileTestCounter(10), 0)
	// A drum is named by the counter's name and its place, nought.
	gaugeProfileTestPart(t, poses, "tach/odo/0")
}

// gaugeProfileTestExample is where the made-up tachometer lies, from
// this package's directory.
const gaugeProfileTestExample = "../doc/examples/tachometer-fiction.yaml"

// gaugeProfileTestExampleText is the made-up tachometer's text, ending
// the test when it cannot be read.
func gaugeProfileTestExampleText(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(gaugeProfileTestExample)
	if err != nil {
		t.Fatalf("the example cannot be read: %v", err)
	}
	return string(raw)
}

// TestTheMadeUpTachometerReadsAndNamesItsNeedlesParts
//
//	tests: ReadGadgetAssembly
//	behaviour: the example tachometer reads, has its case, face, bezel, glass, hand and hub, and moves
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_made_up_tachometer_reads_and_names_its_needles_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMadeUpTachometerReadsAndNamesItsNeedlesParts(t *testing.T) {
	provider := gaugeProfileTestProvider(t, gaugeProfileTestExampleText(t), nil, "")
	before := gaugeProfileTestPoses(t, provider, 0)
	want := []string{"tach/bezel", "tach/case", "tach/face", "tach/glass",
		"tach/rpm/hand", "tach/rpm/hub"}
	if got := gaugeProfileTestNames(before); !slices.Equal(got, want) {
		t.Fatalf("the parts are %v, want %v", got, want)
	}
	// The signal is nought until a second, so the needle is at the foot
	// of its dial, 135 degrees anticlockwise, which is (sin -135,
	// cos -135). At five seconds it is at eight, the top of the dial,
	// 135 degrees clockwise.
	after := gaugeProfileTestPoses(t, provider, 5*gaugeProfileTestSecond)
	foot := maths.V(-gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	top := maths.V(gaugeProfileTestHalf, -gaugeProfileTestHalf, 0)
	if got := gaugeProfileTestUp(before["tach/rpm/hand"]); !got.Near(foot, gaugeProfileTestSlop) {
		t.Errorf("at nought the hand points %v, want %v", got, foot)
	}
	if got := gaugeProfileTestUp(after["tach/rpm/hand"]); !got.Near(top, gaugeProfileTestSlop) {
		t.Errorf("at five seconds the hand points %v, want %v", got, top)
	}
}

// TestTheMadeUpTachometerWithItsSignalRemovedIsRefusedByName
//
//	tests: ReadGadgetAssembly
//	behaviour: the example without its signals section is refused, saying rpm
//	anti-test of: TestTheMadeUpTachometerReadsAndNamesItsNeedlesParts
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_made_up_tachometer_with_its_signal_removed_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheMadeUpTachometerWithItsSignalRemovedIsRefusedByName(t *testing.T) {
	raw := gaugeProfileTestAdjust(t, gaugeProfileTestExampleText(t),
		"signals:\n  rpm: {ramp: {from: 0, to: 8, start-s: 1, over-s: 4}}\n", "")
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "the tachometer with no signal", err, "rpm")
}

// TestAProfileWhoseWrittenSignalHasABadNameIsRefusedAtTheSelection
//
//	tests: ReadGadgetAssembly
//	behaviour: a profile that writes a signal named Rpm is refused when its view is chosen
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_profile_whose_written_signal_has_a_bad_name_is_refused_at_the_selection
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWhoseWrittenSignalHasABadNameIsRefusedAtTheSelection(
	t *testing.T) {
	// "Rpm" is a name picked by the cluster work, 2026-12-15: a
	// capital is not a mechanism's name, and the profile is otherwise
	// good, as the anti-test shows.
	raw := gaugeProfileTestFiction("  Rpm: {const: 1}\n",
		gaugeProfileTestBlade("", ""))
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "a signal named Rpm", err,
		"invalid signal name", "Rpm")
}

// TestAProfileWhoseWrittenSignalHasAGoodNameIsRead
//
//	tests: ReadGadgetAssembly
//	behaviour: the same profile with the signal named rpm is read
//	anti-test of: TestAProfileWhoseWrittenSignalHasABadNameIsRefusedAtTheSelection
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_profile_whose_written_signal_has_a_good_name_is_read
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAProfileWhoseWrittenSignalHasAGoodNameIsRead(t *testing.T) {
	raw := gaugeProfileTestFiction("  rpm: {const: 1}\n",
		gaugeProfileTestBlade("", ""))
	if _, err := gaugeProfileTestRead(raw, nil, ""); err != nil {
		t.Errorf("a profile with a signal named rpm was refused: %v", err)
	}
}

// gaugeProfileTestPartNames is the five parts of an attitude, as a
// profile writes them, in the order of mechanismAttitude's fields.
// Defined: they are package signal's Posed's parts.
var gaugeProfileTestPartNames = []string{"pitch", "roll", "heading", "aoa", "slip"}

// gaugeProfileTestAttitudeWith is a written attitude with one part
// named, by the name of the part, ending the test when the part is not
// one of the five.
func gaugeProfileTestAttitudeWith(t *testing.T, part, signal string) mechanismAttitude {
	t.Helper()
	var written mechanismAttitude
	switch part {
	case "pitch":
		written.Pitch = signal
	case "roll":
		written.Roll = signal
	case "heading":
		written.Heading = signal
	case "aoa":
		written.AoA = signal
	case "slip":
		written.Slip = signal
	default:
		t.Fatalf("no part %q in an attitude", part)
	}
	return written
}

// gaugeProfileTestAttitudeSignals is the signals the attitude tests
// name: a climb of nought to twenty over two seconds, and constants.
// Picked by the cockpit work, 2026-12-15: five different values, so that
// a part read from the wrong signal is seen.
func gaugeProfileTestAttitudeSignals(t *testing.T) map[string]reading.Signal {
	t.Helper()
	return gaugeProfileTestSignals(t, map[string]mechanismSignal{
		"climb": {Ramp: &mechanismRamp{From: 0, To: 20, OverS: 2}},
		"bank":  gaugeProfileTestConst(30),
		"yaw":   gaugeProfileTestConst(40),
		"alpha": gaugeProfileTestConst(5),
		"skid":  gaugeProfileTestConst(-3),
	}, nil)
}

// gaugeProfileTestAttitudes is a profile's attitudes made ready, ending
// the test when it is refused.
func gaugeProfileTestAttitudes(t *testing.T,
	written map[string]mechanismAttitude, signals map[string]reading.Signal,
	bound map[string]reading.AttitudeSignal) map[string]reading.AttitudeSignal {
	t.Helper()
	got, err := profileAttitudes(written, signals, bound)
	if err != nil {
		t.Fatalf("attitudes that should be ready were refused: %v", err)
	}
	return got
}

// gaugeProfileTestWithAttitudes is a profile with an attitudes section
// put before its parts, ending the test when it has no parts.
func gaugeProfileTestWithAttitudes(t *testing.T, raw, lines string) string {
	t.Helper()
	return gaugeProfileTestAdjust(t, raw, "parts:\n",
		"attitudes:\n"+lines+"parts:\n")
}

// gaugeProfileTestAttitudeProfile is the signals the reader tests write:
// a climb of nought to twenty over two seconds, and a bank of ninety.
// Picked by the cockpit work, 2026-12-15, to match the bound attitudes
// of the tests above: twenty degrees of pitch and ninety of roll.
const gaugeProfileTestAttitudeProfile = "  climb: {ramp: {from: 0, to: 20, over-s: 2}}\n" +
	"  bank: {const: 90}\n"

// gaugeProfileTestHorizonLines is an attitudes section of one attitude
// named horizon that pitches with climb. Picked by the cockpit work,
// 2026-12-15.
const gaugeProfileTestHorizonLines = "  horizon: {pitch: climb}\n"

// TestAWrittenAttitudeReadsEachPartFromTheSignalItNames
//
//	tests: profileAttitudes
//	behaviour: a written attitude at one second reads each of its five parts from its own signal
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_written_attitude_reads_each_part_from_the_signal_it_names
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrittenAttitudeReadsEachPartFromTheSignalItNames(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	written := map[string]mechanismAttitude{"horizon": {Pitch: "climb",
		Roll: "bank", Heading: "yaw", AoA: "alpha", Slip: "skid"}}
	got := gaugeProfileTestAttitudes(t, written, signals, nil)
	// One second, half way up a climb of twenty: ten. The others are
	// constants: thirty, forty, five and minus three.
	want := reading.Attitude{Pitch: 10, Roll: 30, Heading: 40, AoA: 5, Slip: -3}
	horizon, ok := got["horizon"]
	if !ok {
		t.Fatalf("no attitude horizon among the %d made", len(got))
	}
	if at := horizon.At(gaugeProfileTestSecond); at != want {
		t.Errorf("horizon at one second is %+v, want %+v", at, want)
	}
}

// TestAPartOfAnAttitudeThatIsNotNamedReadsNought
//
//	tests: profileAttitudes
//	behaviour: an attitude naming only pitch has a roll, heading, aoa and slip of nought at one second
//	anti-test of: TestAWrittenAttitudeReadsEachPartFromTheSignalItNames
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_part_of_an_attitude_that_is_not_named_reads_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartOfAnAttitudeThatIsNotNamedReadsNought(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	written := map[string]mechanismAttitude{"horizon": {Pitch: "climb"}}
	got := gaugeProfileTestAttitudes(t, written, signals, nil)
	// Ten from the climb at one second, and nought for each part left
	// unnamed.
	want := reading.Attitude{Pitch: 10}
	if at := got["horizon"].At(gaugeProfileTestSecond); at != want {
		t.Errorf("horizon at one second is %+v, want %+v", at, want)
	}
}

// TestABoundAttitudeWinsOverAWrittenOneOfItsName
//
//	tests: profileAttitudes
//	behaviour: a bound attitude of pitch 25 stands in for a written one, even one naming no such signal
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_bound_attitude_wins_over_a_written_one_of_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoundAttitudeWinsOverAWrittenOneOfItsName(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	// Picked by the cockpit work, 2026-12-15: twenty five is none of
	// the values the signals give, so the written one is not mistaken
	// for it.
	const boundPitch = 25
	bound := map[string]reading.AttitudeSignal{
		"horizon": reading.Posed{Pitch: reading.Const(boundPitch)}}
	written := map[string]mechanismAttitude{
		"horizon": {Pitch: "climb", Roll: "nowhere"}}
	got := gaugeProfileTestAttitudes(t, written, signals, bound)
	want := reading.Attitude{Pitch: boundPitch}
	if at := got["horizon"].At(gaugeProfileTestSecond); at != want {
		t.Errorf("horizon at one second is %+v, want %+v", at, want)
	}
}

// TestABoundAttitudeOfAnotherNameLeavesTheWrittenOneAlone
//
//	tests: profileAttitudes
//	behaviour: with compass bound, a written horizon is still made and compass is the bound one
//	anti-test of: TestABoundAttitudeWinsOverAWrittenOneOfItsName
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_bound_attitude_of_another_name_leaves_the_written_one_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoundAttitudeOfAnotherNameLeavesTheWrittenOneAlone(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	// Picked by the cockpit work, 2026-12-15: a heading none of the
	// signals give.
	const boundHeading = 77
	bound := map[string]reading.AttitudeSignal{
		"compass": reading.Posed{Heading: reading.Const(boundHeading)}}
	written := map[string]mechanismAttitude{"horizon": {Pitch: "climb"}}
	got := gaugeProfileTestAttitudes(t, written, signals, bound)
	// Ten from the climb at one second.
	if at := got["horizon"].At(gaugeProfileTestSecond); at != (reading.Attitude{Pitch: 10}) {
		t.Errorf("horizon at one second is %+v, want a pitch of ten", at)
	}
	if at := got["compass"].At(gaugeProfileTestSecond); at != (reading.Attitude{Heading: boundHeading}) {
		t.Errorf("compass at one second is %+v, want a heading of %d", at, boundHeading)
	}
}

// TestAnAttitudeNamedInLowerCaseDigitsAndHyphensIsMade
//
//	tests: profileAttitudes
//	behaviour: an attitude named horizon-2 is made
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_attitude_named_in_lower_case_digits_and_hyphens_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAttitudeNamedInLowerCaseDigitsAndHyphensIsMade(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	written := map[string]mechanismAttitude{"horizon-2": {Pitch: "climb"}}
	got := gaugeProfileTestAttitudes(t, written, signals, nil)
	if _, ok := got["horizon-2"]; !ok {
		t.Errorf("no attitude horizon-2 among the %d made", len(got))
	}
}

// TestAnAttitudeNamedWithCapitalsOrAnUnderscoreIsRefused
//
//	tests: profileAttitudes
//	behaviour: attitudes named Horizon and horizon_two are refused, each error saying the name
//	anti-test of: TestAnAttitudeNamedInLowerCaseDigitsAndHyphensIsMade
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_attitude_named_with_capitals_or_an_underscore_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAttitudeNamedWithCapitalsOrAnUnderscoreIsRefused(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	for _, name := range []string{"Horizon", "horizon_two"} {
		written := map[string]mechanismAttitude{name: {Pitch: "climb"}}
		_, err := profileAttitudes(written, signals, nil)
		gaugeProfileTestMentions(t, "an attitude named "+name, err,
			"invalid attitude name", name)
	}
}

// TestAPartNamingAnUnknownSignalIsRefusedSayingTheAttitudeAndThePart
//
//	tests: profileAttitudes
//	behaviour: each part naming nowhere is refused, the error saying horizon, the part and nowhere
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_part_naming_an_unknown_signal_is_refused_saying_the_attitude_and_the_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartNamingAnUnknownSignalIsRefusedSayingTheAttitudeAndThePart(
	t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	for _, part := range gaugeProfileTestPartNames {
		written := map[string]mechanismAttitude{
			"horizon": gaugeProfileTestAttitudeWith(t, part, "nowhere")}
		_, err := profileAttitudes(written, signals, nil)
		gaugeProfileTestMentions(t, "a "+part+" naming nowhere", err,
			"horizon", part, "nowhere")
	}
}

// TestEachPartNamingAKnownSignalIsMade
//
//	tests: profileAttitudes
//	behaviour: each part alone naming the signal climb is made, and reads ten at one second
//	anti-test of: TestAPartNamingAnUnknownSignalIsRefusedSayingTheAttitudeAndThePart
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.each_part_naming_a_known_signal_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachPartNamingAKnownSignalIsMade(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	for index, part := range gaugeProfileTestPartNames {
		written := map[string]mechanismAttitude{
			"horizon": gaugeProfileTestAttitudeWith(t, part, "climb")}
		at := gaugeProfileTestAttitudes(t, written, signals,
			nil)["horizon"].At(gaugeProfileTestSecond)
		// Half way up the climb of twenty: ten, in the one part named.
		var want reading.Attitude
		parts := []*float64{&want.Pitch, &want.Roll, &want.Heading,
			&want.AoA, &want.Slip}
		*parts[index] = 10
		if at != want {
			t.Errorf("%s alone gives %+v, want %+v", part, at, want)
		}
	}
}

// TestAnAttitudeNamingNoSignalIsRefused
//
//	tests: profileAttitudes
//	behaviour: an attitude with no part named is refused, the error saying horizon
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_attitude_naming_no_signal_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAttitudeNamingNoSignalIsRefused(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	written := map[string]mechanismAttitude{"horizon": {}}
	_, err := profileAttitudes(written, signals, nil)
	gaugeProfileTestMentions(t, "an attitude naming nothing", err, "horizon")
}

// TestAnAttitudeNamingOnePartIsMade
//
//	tests: profileAttitudes
//	behaviour: an attitude naming only a slip is made
//	anti-test of: TestAnAttitudeNamingNoSignalIsRefused
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.an_attitude_naming_one_part_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAttitudeNamingOnePartIsMade(t *testing.T) {
	signals := gaugeProfileTestAttitudeSignals(t)
	written := map[string]mechanismAttitude{"horizon": {Slip: "skid"}}
	got := gaugeProfileTestAttitudes(t, written, signals, nil)
	if _, ok := got["horizon"]; !ok {
		t.Errorf("no attitude horizon among the %d made", len(got))
	}
}

// TestAHorizonFollowsAnAttitudeTheProfileWritesWithNothingBound
//
//	tests: profileAttitudes, ReadGadgetAssembly
//	behaviour: a horizon on a written pitch climbing to twenty degrees turns by that, and the case stays
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_horizon_follows_an_attitude_the_profile_writes_with_nothing_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonFollowsAnAttitudeTheProfileWritesWithNothingBound(t *testing.T) {
	raw := gaugeProfileTestWithAttitudes(t,
		gaugeProfileTestTachProfile(gaugeProfileTestAttitudeProfile, "",
			gaugeProfileTestDeep,
			"horizons: [{id: ball, attitude: horizon, at: {x: 0, y: 0}, radius: 10}]"),
		gaugeProfileTestHorizonLines)
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	before := gaugeProfileTestPoses(t, provider, 0)
	after := gaugeProfileTestPoses(t, provider, 2*gaugeProfileTestSecond)
	if got := gaugeProfileTestUp(gaugeProfileTestPart(t, before, "tach/ball")); !got.Near(maths.V(0, 1, 0), gaugeProfileTestSlop) {
		t.Errorf("level, the ball's up goes to %v", got)
	}
	// Twenty degrees of pitch: (0, cos 20, sin 20).
	want := maths.V(0, 0.9396926207859084, 0.3420201433256687)
	if got := gaugeProfileTestUp(gaugeProfileTestPart(t, after, "tach/ball")); !got.Near(want, gaugeProfileTestSlop) {
		t.Errorf("at twenty degrees of pitch the ball's up goes to %v, want %v", got, want)
	}
	if gaugeProfileTestPart(t, before, "tach/case") != gaugeProfileTestPart(t, after, "tach/case") {
		t.Error("the case moved with the attitude")
	}
}

// TestTheSameHorizonWithNoAttitudesSectionIsRefusedByName
//
//	tests: profileAttitudes, ReadGadgetAssembly
//	behaviour: the same profile with no attitudes section is refused, the error saying horizon
//	anti-test of: TestAHorizonFollowsAnAttitudeTheProfileWritesWithNothingBound
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.the_same_horizon_with_no_attitudes_section_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheSameHorizonWithNoAttitudesSectionIsRefusedByName(t *testing.T) {
	raw := gaugeProfileTestTachProfile(gaugeProfileTestAttitudeProfile, "",
		gaugeProfileTestDeep,
		"horizons: [{id: ball, attitude: horizon, at: {x: 0, y: 0}, radius: 10}]")
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "a horizon with no attitudes section", err,
		"horizon")
}

// TestABallJointFollowsAnAttitudeTheProfileWrites
//
//	tests: profileAttitudes, ReadGadgetAssembly
//	behaviour: a ball on a written attitude of pitch 20 and roll 90 turns up to the left and forward
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ball_joint_follows_an_attitude_the_profile_writes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallJointFollowsAnAttitudeTheProfileWrites(t *testing.T) {
	raw := gaugeProfileTestWithAttitudes(t, gaugeProfileTestFiction(
		gaugeProfileTestAttitudeProfile,
		gaugeProfileTestBlade("", "{kind: ball, attitude: horizon}")),
		"  horizon: {pitch: climb, roll: bank}\n")
	provider := gaugeProfileTestProvider(t, raw, nil, "")
	pose := gaugeProfileTestPart(t, gaugeProfileTestPoses(t, provider,
		2*gaugeProfileTestSecond), "blade")
	// Twenty degrees of pitch at two seconds: (0, cos 20, sin 20);
	// then a quarter turn about z: (-cos 20, 0, sin 20).
	want := maths.V(-0.9396926207859084, 0, 0.3420201433256687)
	if got := gaugeProfileTestUp(pose); !got.Near(want, gaugeProfileTestSlop) {
		t.Errorf("up goes to %v, want %v", got, want)
	}
}

// TestABallJointOnAnAttitudeTheProfileDoesNotWriteIsRefusedByName
//
//	tests: profileAttitudes, ReadGadgetAssembly
//	behaviour: a ball on horizon, with only compass written, is refused, the error saying horizon
//	anti-test of: TestABallJointFollowsAnAttitudeTheProfileWrites
//	added: 2026-12-15
//
//	ft:id=manufacture.gauge_profile.a_ball_joint_on_an_attitude_the_profile_does_not_write_is_refused_by_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallJointOnAnAttitudeTheProfileDoesNotWriteIsRefusedByName(
	t *testing.T) {
	raw := gaugeProfileTestWithAttitudes(t, gaugeProfileTestFiction(
		gaugeProfileTestAttitudeProfile,
		gaugeProfileTestBlade("", "{kind: ball, attitude: horizon}")),
		"  compass: {pitch: climb, roll: bank}\n")
	_, err := gaugeProfileTestRead(raw, nil, "")
	gaugeProfileTestMentions(t, "a ball on an attitude not written", err,
		"horizon")
}
