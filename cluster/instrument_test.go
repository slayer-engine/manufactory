// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cluster_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	"github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/ninjafilm/display/screen"
	"github.com/slayer-engine/ninjafilm/display/segment"
	"github.com/slayer-engine/scrith/maths"
)

// The case and the sizes of the fixture instruments, each picked by the
// cluster work, 2026-12-14, unless it says it is defined.
const (
	// instrumentName is the name of the round tachometer every Validate
	// test starts from. Picked: any name without a stroke.
	instrumentName = "tach"
	// instrumentRadius is the round case's radius in millimetres. Picked:
	// a case 100 across is roomy for every part the fixtures place.
	instrumentRadius = 50.0
	// instrumentDepth is the case's depth. Picked: any depth above nought.
	instrumentDepth = 20.0
	// instrumentBezel is a rim that fits a case. Picked: narrow beside the
	// radius.
	instrumentBezel = 3.0
	// instrumentJustUnder is a bezel just under the radius. Picked: half a
	// millimetre less than instrumentRadius.
	instrumentJustUnder = 49.5
	// instrumentBeyond is a place just past the round case's edge. Picked:
	// half a millimetre beyond instrumentRadius.
	instrumentBeyond = 50.5
	// instrumentSquareWide and instrumentSquareTall are a square case's
	// sides. Picked: 80 by 60, so half the shorter side is 30.
	instrumentSquareWide = 80.0
	instrumentSquareTall = 60.0
	// instrumentHalfShorter is half the shorter side of that case.
	// Defined: half of 60.
	instrumentHalfShorter = 30.0
	// instrumentSquareJustUnder is a bezel just under half the shorter
	// side. Picked: half a millimetre less than instrumentHalfShorter.
	instrumentSquareJustUnder = 29.5
	// instrumentLeast is the smallest size tried above nought. Picked: a
	// micron, far below any size a gauge has and far above rounding.
	instrumentLeast = 0.001
	// instrumentLong is a needle's length. Picked: inside the dial.
	instrumentLong = 35.0
	// instrumentShort is a small length: a needle's tail, a board cell's
	// width, a readout's height. Picked: a fifth of the radius or so.
	instrumentShort = 5.0
	// instrumentThin is a needle's width. Picked: a fine hand.
	instrumentThin = 2.0
	// instrumentBig is the radius of a card or a horizon and a place in
	// the case. Picked: well inside the radius of 50.
	instrumentBig = 20.0
	// instrumentMedium is a middling length: a tape's height, a readout's
	// width. Picked: twice instrumentShort.
	instrumentMedium = 10.0
	// instrumentNegative is a length below nought. Picked: minus one.
	instrumentNegative = -1.0
)

// The numbers the scales, dials and signals of the fixtures use, each
// picked by the cluster work, 2026-12-14.
const (
	// instrumentScaleMost is the top of the dial scale. Picked: with a
	// major step of one and no minor ticks, it gives five ticks, 0 to 4.
	instrumentScaleMost = 4.0
	// instrumentMajor is the major step of the dial scale. Picked: one.
	instrumentMajor = 1.0
	// instrumentMinor is the minor count of the dial scale. Picked: one
	// cuts a step into one part, so there are no minor ticks.
	instrumentMinor = 1
	// instrumentDialStart and instrumentDialTravel put the scale's ends
	// 120 degrees either side of straight up. Picked: a 240 degree sweep.
	instrumentDialStart  = -120.0
	instrumentDialTravel = 240.0
	// instrumentTurn is a full turn in degrees. Defined.
	instrumentTurn = 360.0
	// instrumentTapePer is the value of a full turn of the card's
	// wrapping scale. Picked: it divides 360 evenly, so 15 is a quarter.
	instrumentTapePer = 60.0
	// instrumentTapeMost and instrumentTapeTravel are a tape's scale:
	// values 0 to 100 over 50 millimetres. Picked: half as many
	// millimetres as value, so a value is not its own length.
	instrumentTapeMost   = 100.0
	instrumentTapeTravel = 50.0
	// instrumentRing is the radius of the dial. Picked: inside the case.
	instrumentRing = 40.0
	// instrumentMajorLength, instrumentMinorLength and instrumentStroke
	// are the lengths of the ticks and their stroke. Picked: unlike each
	// other, so none could be taken for another.
	instrumentMajorLength = 5.0
	instrumentMinorLength = 3.0
	instrumentStroke      = 1.0
	// instrumentNumeralAt and instrumentNumeralTall are where numerals
	// stand and how tall they are. Picked: inside the ticks.
	instrumentNumeralAt   = 30.0
	instrumentNumeralTall = 4.0
	// instrumentBandAt and instrumentBandWide are where a band stands and
	// how wide it is. Picked: between the ticks and the numerals.
	instrumentBandAt   = 36.0
	instrumentBandWide = 2.0
	// instrumentBandFrom and instrumentBandTo are the values a band runs
	// over. Picked: the top step of the dial scale.
	instrumentBandFrom = 3.0
	instrumentBandTo   = 4.0
	// instrumentFont is the font name words are set in. Picked: any name.
	instrumentFont = "plain"
	// instrumentWordTall is how tall words are. Picked: the hand-written
	// outliner makes a square this side, so the width is the same.
	instrumentWordTall = 4.0
	// instrumentHalfWord is half a word's width, which is its height for
	// the hand-written outliner. Defined: half of instrumentWordTall.
	instrumentHalfWord = 2.0
)

// The names of the signals and attitudes the fixtures read, picked by
// the cluster work, 2026-12-14. Each is unlike the others, and none is a
// part of another, so a message can be searched for one without finding
// another.
const (
	instrumentRPM      = "rpm"
	instrumentHeading  = "heading"
	instrumentFuel     = "fuel"
	instrumentDistance = "distance"
	instrumentHours    = "hours"
	instrumentMinutes  = "minutes"
	instrumentMap      = "map"
	instrumentPose     = "pose"
	instrumentTilt     = "tilt"
	// instrumentHand is the name of the base instrument's needle.
	instrumentHand = "hand"
	// instrumentNoRole is a colour role no scheme here has. Picked: any
	// name no fixture scheme gives.
	instrumentNoRole = "no-such-role"
)

// The places and times of the fixtures, picked by the cluster work,
// 2026-12-14.
var (
	// instrumentLow and instrumentHigh are places in the round case.
	// Picked: below and above the middle, well inside.
	instrumentLow  = artwork.Point{Y: -instrumentBig}
	instrumentHigh = artwork.Point{Y: instrumentBig}
	// instrumentInsetAt is where the inset is set. Picked: off the
	// middle in both ways, so a sum of places cannot be mistaken.
	instrumentInsetAt = artwork.Point{X: 10, Y: 20}
	// instrumentWordAt is where words are set from their face's place.
	// Picked: off the middle in both ways.
	instrumentWordAt = artwork.Point{X: 10, Y: 20}
	// instrumentWhen is a time asked of a joint that follows a signal
	// holding still. Picked: any time after the start.
	instrumentWhen = 3 * time.Second
)

// The poses worked out by hand, in metres or unit lengths.
var (
	// instrumentUp, instrumentOut and instrumentOrigin are the probes sent
	// through a pose. Defined: a needle is made along y, a ball's front
	// faces along z.
	instrumentUp     = maths.Vec{Y: 1}
	instrumentOut    = maths.Vec{Z: 1}
	instrumentOrigin = maths.Vec{}
	// instrumentRight, instrumentLeft and instrumentDown are where up goes
	// when turned a quarter, three quarters and a half clockwise from in
	// front. Defined: seen from +z, clockwise takes up to the right.
	instrumentRight = maths.Vec{X: 1}
	instrumentLeft  = maths.Vec{X: -1}
	instrumentDown  = maths.Vec{Y: -1}
)

// The tolerances these tests allow, each picked by the cluster work,
// 2026-12-14.
const (
	// instrumentPoseWithin is how far a posed point may be from where it
	// is worked out to be. 1e-9 is far above the rounding of float64
	// sines and far below one degree of error, 1.7e-2.
	instrumentPoseWithin = 1e-9
	// instrumentSlideWithin is how far a slide may be from the metres
	// worked out. The lengths are about 1e-2 metres, and 1e-12 is a
	// picometre.
	instrumentSlideWithin = 1e-12
	// instrumentFlapWithin is how far a falling flap's pose may be from
	// the hand-worked one. A flap finds when its face changed by halving
	// twenty times, so its share is out by about one millionth of a snap,
	// 1e-6, which is 2e-4 of a degree and 3e-6 of a unit length; 1e-4 is
	// far above that and far below one degree.
	instrumentFlapWithin = 1e-4
)

// instrumentScheme is a scheme that gives every role the fixtures ask
// for, as colours written in digits.
func instrumentScheme() cluster.Scheme {
	return cluster.Scheme{Name: "test", Roles: map[string]string{
		cluster.RoleFace:    "#202020",
		cluster.RoleInk:     "#ffffff",
		cluster.RoleNeedle:  "#ff6a00",
		cluster.RoleBezel:   "#808080",
		cluster.RoleNormal:  "#00aa00",
		cluster.RoleCaution: "#ffcc00",
		cluster.RoleDanger:  "#cc0000",
		cluster.RoleLit:     "#ff0000",
		cluster.RoleSky:     "#4a90d9",
		cluster.RoleGround:  "#8b5a2b",
	}}
}

// instrumentSchemeWithout is the fixture scheme with one role taken
// out.
func instrumentSchemeWithout(role string) cluster.Scheme {
	scheme := instrumentScheme()
	delete(scheme.Roles, role)
	return scheme
}

// instrumentRound is the round case of the fixtures.
func instrumentRound() cluster.Case {
	return cluster.Case{Radius: instrumentRadius, Depth: instrumentDepth}
}

// instrumentSquare is a square case of the fixtures, with a bezel as
// given.
func instrumentSquare(bezel float64) cluster.Case {
	return cluster.Case{Width: instrumentSquareWide,
		Height: instrumentSquareTall, Depth: instrumentDepth, Bezel: bezel}
}

// instrumentDialScale is a dial scale of values 0 to 4 over 240
// degrees, with a major tick at each whole value and no minor ticks, so
// five ticks.
func instrumentDialScale() scale.Scale {
	return scale.Scale{Least: 0, Most: instrumentScaleMost,
		Start: instrumentDialStart, Travel: instrumentDialTravel,
		Major: instrumentMajor, Minor: instrumentMinor}
}

// instrumentBandedScale is the dial scale with one band over its top
// step, in the danger role.
func instrumentBandedScale() scale.Scale {
	banded := instrumentDialScale()
	banded.Bands = []scale.Band{{From: instrumentBandFrom,
		To: instrumentBandTo, Role: cluster.RoleDanger,
		Width: instrumentBandWide}}
	return banded
}

// instrumentDegreeScale is a scale whose value is its own angle in
// degrees, as a needle's joint reads it.
func instrumentDegreeScale() scale.Scale {
	return scale.Scale{Least: 0, Most: instrumentTurn, Start: 0,
		Travel: instrumentTurn}
}

// instrumentTapeScale is a tape's scale: values 0 to 100 over 50
// millimetres.
func instrumentTapeScale() scale.Scale {
	return scale.Scale{Least: 0, Most: instrumentTapeMost, Start: 0,
		Travel: instrumentTapeTravel}
}

// instrumentBadScale is a scale that does not validate: its Least is
// not below its Most, and it is not the empty scale of a face with no
// scale.
func instrumentBadScale() scale.Scale {
	return scale.Scale{Least: instrumentShort, Most: instrumentShort,
		Travel: instrumentDialTravel}
}

// instrumentWrapping is a scale that wraps, a turn for each
// instrumentTapePer.
func instrumentWrapping() scale.Scale {
	return scale.Scale{Per: instrumentTapePer}
}

// instrumentDial is the dial the faces are drawn with, with no numerals
// asked for.
func instrumentDial() scale.Dial {
	return scale.Dial{Radius: instrumentRing,
		MajorLength: instrumentMajorLength,
		MinorLength: instrumentMinorLength, Stroke: instrumentStroke,
		NumeralAt: instrumentNumeralAt, NumeralTall: instrumentNumeralTall,
		BandAt: instrumentBandAt, Font: instrumentFont}
}

// instrumentNumeralDial is the dial with numerals asked for.
func instrumentNumeralDial() scale.Dial {
	dial := instrumentDial()
	dial.WithNumerals = true
	return dial
}

// instrumentFace is a face with the dial scale and no words.
func instrumentFace() cluster.Face {
	return cluster.Face{Scale: instrumentDialScale(), Dial: instrumentDial()}
}

// instrumentWord is a word set from the word place, with its start at
// that place and no role of its own.
func instrumentWord(text string) cluster.Word {
	return cluster.Word{Text: text, Font: instrumentFont,
		Tall: instrumentWordTall, At: instrumentWordAt,
		Anchor: artwork.Start}
}

// instrumentWordsFace is a face with no scale and some words.
func instrumentWordsFace(at artwork.Point, words ...cluster.Word) cluster.Face {
	return cluster.Face{At: at, Words: words}
}

// instrumentNeedle is a needle on the dial scale, reading the rpm.
func instrumentNeedle(id string) cluster.Needle {
	return cluster.Needle{ID: id, Signal: instrumentRPM,
		Scale: instrumentDialScale(), Length: instrumentLong,
		Tail: instrumentShort, Width: instrumentThin}
}

// instrumentCard is a card turning by a wrapping scale, with the dial
// scale printed on it.
func instrumentCard(id string) cluster.Card {
	return cluster.Card{ID: id, Signal: instrumentHeading,
		Turn: instrumentWrapping(), Face: instrumentFace(),
		Radius: instrumentBig}
}

// instrumentTape is a tape on the tape scale, below the middle.
func instrumentTape(id string) cluster.Tape {
	return cluster.Tape{ID: id, Signal: instrumentFuel,
		Scale: instrumentTapeScale(), At: instrumentLow,
		Wide: instrumentShort, Tall: instrumentMedium}
}

// instrumentCounter is a counter of three drums with ten faces each.
func instrumentCounter(id string) cluster.Counter {
	return cluster.Counter{ID: id, Signal: instrumentDistance, Step: 1,
		Drums: 3, At: instrumentLow, Wide: instrumentShort,
		Tall: instrumentMedium}
}

// The glyphs of the board fixtures, each picked by the cluster work,
// 2026-12-14.
const (
	// instrumentGlyphs is one character for each of the base board's
	// twelve faces. Picked: twelve plain capitals, A to L.
	instrumentGlyphs = "ABCDEFGHIJKL"
	// instrumentGlyphsShort is one character too few for twelve faces.
	// Picked: A to K.
	instrumentGlyphsShort = "ABCDEFGHIJK"
	// instrumentGlyphsLong is one character too many for twelve faces.
	// Picked: A to M.
	instrumentGlyphsLong = "ABCDEFGHIJKLM"
	// instrumentGlyphsGreek is twelve characters that are two bytes each.
	// Picked: twelve Greek letters, so a count of bytes would say
	// twenty-four.
	instrumentGlyphsGreek = "αβγδεζηθικλμ"
	// instrumentGlyphsHalfGreek is six Greek letters, which is twelve
	// bytes but six characters. Picked: half of instrumentGlyphsGreek, so
	// that a count of bytes would take it for twelve.
	instrumentGlyphsHalfGreek = "αβγδεζ"
	// instrumentTen and instrumentEleven are the most faces a board may
	// have with no glyphs, and one more. Defined by the Board comment.
	instrumentTen    = 10
	instrumentEleven = 11
)

// instrumentBoard is a board of two cells of twelve faces, lettered A to
// L, with a snap of half a second.
func instrumentBoard(id string) cluster.Board {
	return cluster.Board{ID: id,
		Signals: []string{instrumentHours, instrumentMinutes},
		Faces:   12, Glyphs: instrumentGlyphs, Snap: time.Second / 2,
		At: instrumentHigh, Wide: instrumentShort, Tall: instrumentMedium,
		Gap: 1}
}

// instrumentHorizon is a ball reading the attitude, with no gain.
func instrumentHorizon(id string) cluster.Horizon {
	return cluster.Horizon{ID: id, Attitude: instrumentPose,
		Radius: instrumentBig}
}

// instrumentPanel is a segment display of one region, in the lit role
// with a colour for it.
func instrumentPanel() *display.Panel {
	return &display.Panel{
		Display: segment.Segmented{Regions: []segment.Region{{
			ID: "seg", Role: cluster.RoleLit,
			Marks: []artwork.Mark{{Kind: artwork.Circle, Radius: 1}},
		}}},
		Colours: display.Colours{cluster.RoleLit: maths.RGB(1, 0, 0)},
	}
}

// instrumentTube is a screen of one dot that shows nothing.
func instrumentTube() *display.Tube {
	return &display.Tube{
		Screen: screen.Screen{Cols: 1, Rows: 1, Feed: screen.Still{}},
		Width:  instrumentMedium, Height: instrumentShort,
	}
}

// instrumentReadout is a readout of a panel, set below the middle.
func instrumentReadout(id string) cluster.Readout {
	return cluster.Readout{ID: id, At: instrumentLow,
		Wide: instrumentMedium, Tall: instrumentShort,
		Panel: instrumentPanel()}
}

// instrumentSmall is a small round instrument with a face and a needle,
// to be set into another. It has no scheme, so it takes its host's.
func instrumentSmall(name string) cluster.Instrument {
	return cluster.Instrument{Name: name,
		Case:    cluster.Case{Radius: instrumentBig, Depth: instrumentDepth},
		Faces:   []cluster.Face{instrumentFace()},
		Needles: []cluster.Needle{instrumentNeedle("needle")}}
}

// instrumentInset is the small instrument set into another at the inset
// place.
func instrumentInset(name string) cluster.Inset {
	return cluster.Inset{At: instrumentInsetAt, Of: instrumentSmall(name)}
}

// instrumentGood is the round tachometer every test varies one thing
// of: a scheme with every role, a round case, a face with the dial
// scale, one needle on the same scale and glass.
func instrumentGood() cluster.Instrument {
	return cluster.Instrument{
		Name: instrumentName, Title: "tachometer",
		Scheme:  instrumentScheme(),
		Case:    instrumentRound(),
		Faces:   []cluster.Face{instrumentFace()},
		Needles: []cluster.Needle{instrumentNeedle(instrumentHand)},
		Glass:   true,
	}
}

// instrumentFull is the tachometer with one of every other moving part,
// a readout and an inset that reads a signal of its own.
func instrumentFull() cluster.Instrument {
	made := instrumentGood()
	made.Name = "full"
	made.Cards = []cluster.Card{instrumentCard("compass")}
	made.Tapes = []cluster.Tape{instrumentTape("level")}
	made.Counters = []cluster.Counter{instrumentCounter("odo")}
	made.Boards = []cluster.Board{instrumentBoard("clock")}
	made.Horizons = []cluster.Horizon{instrumentHorizon("horizon")}
	made.Readouts = []cluster.Readout{instrumentReadout("lamps")}
	inset := instrumentInset("manifold")
	inset.Of.Needles[0].Signal = instrumentMap
	made.Insets = []cluster.Inset{inset}
	return made
}

// instrumentBind is signals bound to the values given, each held at its
// value at every time.
func instrumentBind(values map[string]float64) cluster.Bound {
	bound := cluster.Bound{Signals: map[string]signal.Signal{}}
	for name, value := range values {
		bound.Signals[name] = signal.Const(value)
	}
	return bound
}

// instrumentBindFull is every name the full instrument reads, bound to
// a signal held at nought and an attitude of nought.
func instrumentBindFull() cluster.Bound {
	bound := instrumentBind(map[string]float64{
		instrumentRPM: 0, instrumentHeading: 0, instrumentFuel: 0,
		instrumentDistance: 0, instrumentHours: 0, instrumentMinutes: 0,
		instrumentMap: 0})
	bound.Attitudes = map[string]signal.AttitudeSignal{
		instrumentPose: signal.Posed{}}
	return bound
}

// instrumentRefused stops the test unless the error is an ErrCluster.
func instrumentRefused(t *testing.T, name string, err error) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: was not refused", name)
		return
	}
	if !errors.Is(err, cluster.ErrCluster) {
		t.Errorf("%s: error %v is not ErrCluster", name, err)
	}
}

// instrumentAccepted stops the test unless the error is nil.
func instrumentAccepted(t *testing.T, name string, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("%s: was refused: %v", name, err)
	}
}

// instrumentSends fails the test when the pose does not take the point
// to where it is wanted, within the distance given.
func instrumentSends(t *testing.T, name string, pose maths.Subspace,
	point, want maths.Vec, within float64) {
	t.Helper()
	if got := pose.Out(point); !got.Near(want, within) {
		t.Errorf("%s: pose sends %v to %v, want %v", name, point, got, want)
	}
}

// instrumentFaces fails the test when the pose does not turn the
// direction to where it is wanted, within the distance given.
func instrumentFaces(t *testing.T, name string, pose maths.Subspace,
	direction, want maths.Vec, within float64) {
	t.Helper()
	got := pose.Orientation.Out(direction)
	if !got.Near(want, within) {
		t.Errorf("%s: pose turns %v to %v, want %v", name, direction, got,
			want)
	}
}

// instrumentMover is the joint under a name, or the test stops.
func instrumentMover(t *testing.T, movers map[string]cluster.Mover,
	name string) cluster.Mover {
	t.Helper()
	mover, ok := movers[name]
	if !ok {
		t.Fatalf("there is no joint named %q", name)
	}
	return mover
}

// instrumentJoints is an instrument's joints, or the test stops.
func instrumentJoints(t *testing.T, made cluster.Instrument,
	bound cluster.Bound) map[string]cluster.Mover {
	t.Helper()
	movers, err := made.Joints(bound)
	if err != nil {
		t.Fatalf("joints: %v", err)
	}
	return movers
}

// instrumentRow is one fault of an instrument, a way to make it, and the
// nearest good instrument, a way to mend it.
type instrumentRow struct {
	name      string
	bad, good func(*cluster.Instrument)
}

// instrumentTextRow is a row where a piece of text is the fault and a
// nearby text is the mending.
func instrumentTextRow(name string, set func(*cluster.Instrument, string),
	bad, good string) instrumentRow {
	return instrumentRow{name: name,
		bad:  func(made *cluster.Instrument) { set(made, bad) },
		good: func(made *cluster.Instrument) { set(made, good) }}
}

// instrumentNumberRow is a row where a number is the fault and a nearby
// number is the mending.
func instrumentNumberRow(name string,
	set func(*cluster.Instrument, float64), bad, good float64) instrumentRow {
	return instrumentRow{name: name,
		bad:  func(made *cluster.Instrument) { set(made, bad) },
		good: func(made *cluster.Instrument) { set(made, good) }}
}

// instrumentCaseRow is a row where the case is the fault.
func instrumentCaseRow(name string, bad, good cluster.Case) instrumentRow {
	return instrumentRow{name: name,
		bad:  func(made *cluster.Instrument) { made.Case = bad },
		good: func(made *cluster.Instrument) { made.Case = good }}
}

// instrumentScaleRow is a row where a part's scale is the fault.
func instrumentScaleRow(name string,
	set func(*cluster.Instrument, scale.Scale), bad,
	good scale.Scale) instrumentRow {
	return instrumentRow{name: name,
		bad:  func(made *cluster.Instrument) { set(made, bad) },
		good: func(made *cluster.Instrument) { set(made, good) }}
}

// instrumentNoChange leaves an instrument as it is.
func instrumentNoChange(*cluster.Instrument) {}

// instrumentAddCard adds a card, changed by edit, to the instrument.
func instrumentAddCard(made *cluster.Instrument, edit func(*cluster.Card)) {
	card := instrumentCard("extra-card")
	edit(&card)
	made.Cards = append(made.Cards, card)
}

// instrumentAddTape adds a tape, changed by edit, to the instrument.
func instrumentAddTape(made *cluster.Instrument, edit func(*cluster.Tape)) {
	tape := instrumentTape("extra-tape")
	edit(&tape)
	made.Tapes = append(made.Tapes, tape)
}

// instrumentAddCounter adds a counter, changed by edit, to the
// instrument.
func instrumentAddCounter(made *cluster.Instrument,
	edit func(*cluster.Counter)) {
	counter := instrumentCounter("extra-counter")
	edit(&counter)
	made.Counters = append(made.Counters, counter)
}

// instrumentAddBoard adds a board, changed by edit, to the instrument.
func instrumentAddBoard(made *cluster.Instrument,
	edit func(*cluster.Board)) {
	board := instrumentBoard("extra-board")
	edit(&board)
	made.Boards = append(made.Boards, board)
}

// instrumentAddHorizon adds a horizon, changed by edit, to the
// instrument.
func instrumentAddHorizon(made *cluster.Instrument,
	edit func(*cluster.Horizon)) {
	horizon := instrumentHorizon("extra-horizon")
	edit(&horizon)
	made.Horizons = append(made.Horizons, horizon)
}

// instrumentAddReadout adds a readout, changed by edit, to the
// instrument.
func instrumentAddReadout(made *cluster.Instrument,
	edit func(*cluster.Readout)) {
	readout := instrumentReadout("extra-readout")
	edit(&readout)
	made.Readouts = append(made.Readouts, readout)
}

// instrumentSetWord puts one word, changed by edit, on the first face.
func instrumentSetWord(made *cluster.Instrument, edit func(*cluster.Word)) {
	word := instrumentWord("rpm")
	edit(&word)
	made.Faces[0].Words = []cluster.Word{word}
}

// instrumentExpectRefused stops the test for each row whose bad
// instrument is not refused with an ErrCluster.
func instrumentExpectRefused(t *testing.T, rows []instrumentRow) {
	t.Helper()
	for _, row := range rows {
		made := instrumentGood()
		row.bad(&made)
		instrumentRefused(t, row.name, made.Validate())
	}
}

// instrumentExpectAccepted stops the test for each row whose good
// instrument is not accepted.
func instrumentExpectAccepted(t *testing.T, rows []instrumentRow) {
	t.Helper()
	for _, row := range rows {
		made := instrumentGood()
		row.good(&made)
		instrumentAccepted(t, row.name, made.Validate())
	}
}

// The places and sizes the Covers tests ask about, each picked by the
// cluster work, 2026-12-14, unless it says it is defined.
const (
	// instrumentCoverRadius is a round case's radius. Picked: five, so
	// that the 3-4-5 triangle puts (3, 4) exactly on the edge.
	instrumentCoverRadius = 5.0
	// instrumentCoverWide and instrumentCoverTall are a square case's
	// sides. Picked: 10 and 6, so the edges are at 5 and 3, and a place
	// 4 up is past the top but inside the round case's radius.
	instrumentCoverWide = 10.0
	instrumentCoverTall = 6.0
	// instrumentCoverBezel is a rim. Picked: a millimetre, to see that
	// the rim is part of the case.
	instrumentCoverBezel = 1.0
	// instrumentCoverDepth is any depth above nought. Picked: two.
	instrumentCoverDepth = 2.0
	// instrumentThree and instrumentFour are the short sides of the 3-4-5
	// triangle. Defined: three squared and four squared make five squared.
	instrumentThree = 3.0
	instrumentFour  = 4.0
	// instrumentOver is how far past an edge a place is put to be just
	// outside it. Picked: a hundredth of a millimetre, far above rounding.
	instrumentOver = 0.01
)

// instrumentCoverRound is the round case the Covers tests ask about.
func instrumentCoverRound() cluster.Case {
	return cluster.Case{Radius: instrumentCoverRadius,
		Depth: instrumentCoverDepth, Bezel: instrumentCoverBezel}
}

// instrumentCoverSquare is the square case the Covers tests ask about.
func instrumentCoverSquare() cluster.Case {
	return cluster.Case{Width: instrumentCoverWide,
		Height: instrumentCoverTall, Depth: instrumentCoverDepth}
}

// instrumentPlace is a named place on the plane.
type instrumentPlace struct {
	name string
	at   artwork.Point
}

// TestARoundCaseCoversWhatIsInsideItAndOnItsEdge
//
//	tests: Case.Covers
//	behaviour: a round case covers its middle, its rim and every place up to its edge
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_round_case_covers_what_is_inside_it_and_on_its_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundCaseCoversWhatIsInsideItAndOnItsEdge(t *testing.T) {
	// Worked by hand: the radius is 5. (3, 4) is 3*3 + 4*4 = 25 = 5*5
	// out, exactly on the edge. (-5, 0) and (0, 5) are 5 out on an axis.
	// (4.5, 0) is in the bezel, which is a millimetre in from the edge
	// and is part of the case.
	for _, row := range []instrumentPlace{
		{"the middle", artwork.Point{}},
		{"on the edge by a 3-4-5 triangle",
			artwork.Point{X: instrumentThree, Y: instrumentFour}},
		{"on the edge to the left",
			artwork.Point{X: -instrumentCoverRadius}},
		{"on the edge above", artwork.Point{Y: instrumentCoverRadius}},
		{"in the bezel", artwork.Point{
			X: instrumentCoverRadius - instrumentCoverBezel/2}},
	} {
		if !instrumentCoverRound().Covers(row.at) {
			t.Errorf("%s, %v, is not covered", row.name, row.at)
		}
	}
}

// TestARoundCaseDoesNotCoverWhatIsBeyondItsEdge
//
//	tests: Case.Covers
//	behaviour: a round case covers nothing past its radius, even inside its bounding square
//	anti-test of: TestARoundCaseCoversWhatIsInsideItAndOnItsEdge
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_round_case_does_not_cover_what_is_beyond_its_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundCaseDoesNotCoverWhatIsBeyondItsEdge(t *testing.T) {
	// Worked by hand: the radius is 5. A hundredth past it on an axis is
	// outside. (4, 4) is 4*4 + 4*4 = 32 out, root 32 = 5.66, past 5
	// though inside the square of side 10. (3, 4.01) is 9 + 16.08 = 25.08
	// out squared, past 25.
	for _, row := range []instrumentPlace{
		{"past the edge to the right",
			artwork.Point{X: instrumentCoverRadius + instrumentOver}},
		{"past the edge below",
			artwork.Point{Y: -(instrumentCoverRadius + instrumentOver)}},
		{"in the corner of the bounding square",
			artwork.Point{X: instrumentFour, Y: instrumentFour}},
		{"just past the 3-4-5 place", artwork.Point{
			X: instrumentThree, Y: instrumentFour + instrumentOver}},
	} {
		if instrumentCoverRound().Covers(row.at) {
			t.Errorf("%s, %v, is covered", row.name, row.at)
		}
	}
}

// TestASquareCaseCoversWhatIsInsideItAndOnItsEdges
//
//	tests: Case.Covers
//	behaviour: a square case covers its middle, its edges and its corners
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_square_case_covers_what_is_inside_it_and_on_its_edges
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareCaseCoversWhatIsInsideItAndOnItsEdges(t *testing.T) {
	// Worked by hand: the sides are 10 and 6, so the edges are at x of
	// plus and minus 5 and y of plus and minus 3, and the corners are
	// where they meet.
	right, up := instrumentCoverWide/2, instrumentCoverTall/2
	for _, row := range []instrumentPlace{
		{"the middle", artwork.Point{}},
		{"the top right corner", artwork.Point{X: right, Y: up}},
		{"the bottom left corner", artwork.Point{X: -right, Y: -up}},
		{"the bottom right corner", artwork.Point{X: right, Y: -up}},
		{"the middle of the top edge", artwork.Point{Y: up}},
	} {
		if !instrumentCoverSquare().Covers(row.at) {
			t.Errorf("%s, %v, is not covered", row.name, row.at)
		}
	}
}

// TestASquareCaseDoesNotCoverWhatIsBeyondAnEdge
//
//	tests: Case.Covers
//	behaviour: a square case covers nothing past an edge, even inside a circle as wide
//	anti-test of: TestASquareCaseCoversWhatIsInsideItAndOnItsEdges
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_square_case_does_not_cover_what_is_beyond_an_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASquareCaseDoesNotCoverWhatIsBeyondAnEdge(t *testing.T) {
	// Worked by hand: the edges are at x of plus and minus 5 and y of
	// plus and minus 3. A hundredth past each is outside. (0, 4) is past
	// the top edge, 3, though only 4 from the middle, inside a circle of
	// radius 5.
	right, up := instrumentCoverWide/2, instrumentCoverTall/2
	for _, row := range []instrumentPlace{
		{"past the right edge", artwork.Point{X: right + instrumentOver}},
		{"past the left edge", artwork.Point{X: -(right + instrumentOver)}},
		{"past the top edge", artwork.Point{Y: up + instrumentOver}},
		{"past the bottom edge", artwork.Point{Y: -(up + instrumentOver)}},
		{"above the top edge but inside the circle",
			artwork.Point{Y: instrumentFour}},
	} {
		if instrumentCoverSquare().Covers(row.at) {
			t.Errorf("%s, %v, is covered", row.name, row.at)
		}
	}
}

// TestACaseThatIsNeitherRoundNorSquareCoversNothing
//
//	tests: Case.Covers
//	behaviour: a case with no radius, and no width and height together, covers no place at all
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_case_that_is_neither_round_nor_square_covers_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACaseThatIsNeitherRoundNorSquareCoversNothing(t *testing.T) {
	// Defined by the comment: neither round nor square covers nothing, so
	// not even the middle. A width without a height, or a height without
	// a width, is not square.
	for _, row := range []struct {
		name string
		box  cluster.Case
	}{
		{"no sizes", cluster.Case{Depth: instrumentCoverDepth}},
		{"a width only", cluster.Case{Width: instrumentCoverWide,
			Depth: instrumentCoverDepth}},
		{"a height only", cluster.Case{Height: instrumentCoverTall,
			Depth: instrumentCoverDepth}},
	} {
		for _, at := range []artwork.Point{{}, {X: 1, Y: 1}} {
			if row.box.Covers(at) {
				t.Errorf("%s covers %v", row.name, at)
			}
		}
	}
}

// TestARoundOrASquareCaseCoversItsMiddle
//
//	tests: Case.Covers
//	behaviour: a round case and a square case each cover the middle that no other case does
//	anti-test of: TestACaseThatIsNeitherRoundNorSquareCoversNothing
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_round_or_a_square_case_covers_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARoundOrASquareCaseCoversItsMiddle(t *testing.T) {
	// The same middle, the origin, that the case with no shape did not
	// cover, is covered by each of the two shapes.
	for name, box := range map[string]cluster.Case{
		"round": instrumentCoverRound(), "square": instrumentCoverSquare(),
	} {
		if !box.Covers(artwork.Point{}) {
			t.Errorf("the %s case does not cover its middle", name)
		}
	}
}

// TestPartIDJoinsTheGroupAndThePartWithAStroke
//
//	tests: PartID
//	behaviour: a part's id is its group's name, a stroke, and its own name
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.part_id_joins_the_group_and_the_part_with_a_stroke
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPartIDJoinsTheGroupAndThePartWithAStroke(t *testing.T) {
	// Defined by the comment: "odometer/0" and "manifold/needle".
	for _, row := range []struct{ group, part, want string }{
		{"odometer", "0", "odometer/0"},
		{"manifold", "needle", "manifold/needle"},
	} {
		if got := cluster.PartID(row.group, row.part); got != row.want {
			t.Errorf("PartID(%q, %q) is %q, want %q", row.group, row.part,
				got, row.want)
		}
	}
}

// TestPartIDKeepsDifferentGroupsAndPartsApart
//
//	tests: PartID
//	behaviour: ids differ when the group or the part differs, and when they swap places
//	anti-test of: TestPartIDJoinsTheGroupAndThePartWithAStroke
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.part_id_keeps_different_groups_and_parts_apart
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPartIDKeepsDifferentGroupsAndPartsApart(t *testing.T) {
	// Picked by the cluster work, 2026-12-14: two drums of one counter,
	// one drum of two counters, and a group and a part swapped. Each pair
	// is told apart because the stroke and the order are kept.
	for _, row := range []struct{ name, groupA, partA, groupB, partB string }{
		{"two drums", "odo", "0", "odo", "1"},
		{"two counters", "odo", "0", "trip", "0"},
		{"swapped", "odo", "trip", "trip", "odo"},
	} {
		a := cluster.PartID(row.groupA, row.partA)
		b := cluster.PartID(row.groupB, row.partB)
		if a == b {
			t.Errorf("%s: both ids are %q", row.name, a)
		}
	}
}

// instrumentIdentityRows are faults of the name and the scheme.
func instrumentIdentityRows() []instrumentRow {
	return []instrumentRow{
		instrumentTextRow("the instrument's name",
			func(made *cluster.Instrument, v string) { made.Name = v },
			"", instrumentName),
		instrumentTextRow("the scheme's name",
			func(made *cluster.Instrument, v string) { made.Scheme.Name = v },
			"", "night"),
		instrumentTextRow("a colour with too few digits",
			func(made *cluster.Instrument, v string) {
				made.Scheme.Roles[cluster.RoleNeedle] = v
			}, "#ff6a0", "#ff6a00"),
		instrumentTextRow("a colour that is no swatch",
			func(made *cluster.Instrument, v string) {
				made.Scheme.Roles[cluster.RoleNeedle] = v
			}, "no-such-swatch", "sea"),
	}
}

// TestAnInstrumentWithoutAUsableNameOrSchemeIsRefused
//
//	tests: Instrument.Validate
//	behaviour: no name, a nameless scheme or a colour that cannot be read is an ErrCluster
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_without_a_usable_name_or_scheme_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithoutAUsableNameOrSchemeIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentIdentityRows())
}

// TestAnInstrumentWithANameAndAReadableSchemeIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same instrument with its name and its colours mended is accepted
//	anti-test of: TestAnInstrumentWithoutAUsableNameOrSchemeIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_with_a_name_and_a_readable_scheme_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithANameAndAReadableSchemeIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentIdentityRows())
}

// instrumentCaseRows are faults of the case.
func instrumentCaseRows() []instrumentRow {
	round := func(edit func(*cluster.Case)) cluster.Case {
		box := instrumentRound()
		edit(&box)
		return box
	}
	square := func(bezel float64) cluster.Case { return instrumentSquare(bezel) }
	return []instrumentRow{
		instrumentCaseRow("neither round nor square",
			cluster.Case{Depth: instrumentDepth}, instrumentRound()),
		instrumentCaseRow("round and square at once",
			round(func(c *cluster.Case) {
				c.Width, c.Height = instrumentSquareWide, instrumentSquareTall
			}), instrumentRound()),
		instrumentCaseRow("a width with no height",
			cluster.Case{Width: instrumentSquareWide, Depth: instrumentDepth},
			square(0)),
		instrumentCaseRow("a radius that is not a number",
			round(func(c *cluster.Case) { c.Radius = math.NaN() }),
			instrumentRound()),
		instrumentCaseRow("a radius below nought",
			round(func(c *cluster.Case) { c.Radius = instrumentNegative }),
			instrumentRound()),
		instrumentCaseRow("a width below nought",
			cluster.Case{Width: -instrumentSquareWide,
				Height: instrumentSquareTall, Depth: instrumentDepth},
			square(0)),
		instrumentCaseRow("a radius that is infinite",
			round(func(c *cluster.Case) { c.Radius = math.Inf(1) }),
			instrumentRound()),
		instrumentCaseRow("a width that is infinite",
			cluster.Case{Width: math.Inf(1), Height: instrumentSquareTall,
				Depth: instrumentDepth}, square(0)),
		instrumentCaseRow("a depth of nought",
			round(func(c *cluster.Case) { c.Depth = 0 }),
			round(func(c *cluster.Case) { c.Depth = instrumentLeast })),
		instrumentCaseRow("a depth below nought",
			round(func(c *cluster.Case) { c.Depth = instrumentNegative }),
			round(func(c *cluster.Case) { c.Depth = instrumentLeast })),
		instrumentCaseRow("a depth that is not a number",
			round(func(c *cluster.Case) { c.Depth = math.NaN() }),
			instrumentRound()),
		instrumentCaseRow("a bezel below nought",
			round(func(c *cluster.Case) { c.Bezel = instrumentNegative }),
			instrumentRound()),
		instrumentCaseRow("a bezel that is not a number",
			round(func(c *cluster.Case) { c.Bezel = math.NaN() }),
			round(func(c *cluster.Case) { c.Bezel = instrumentBezel })),
		instrumentCaseRow("a bezel as wide as the radius",
			round(func(c *cluster.Case) { c.Bezel = instrumentRadius }),
			round(func(c *cluster.Case) { c.Bezel = instrumentJustUnder })),
		instrumentCaseRow("a bezel wider than the radius",
			round(func(c *cluster.Case) { c.Bezel = 2 * instrumentRadius }),
			round(func(c *cluster.Case) { c.Bezel = instrumentJustUnder })),
		instrumentCaseRow("a bezel half the shorter side of a square",
			square(instrumentHalfShorter),
			square(instrumentSquareJustUnder)),
		instrumentCaseRow("a bezel the whole shorter side of a square",
			square(instrumentSquareTall), square(instrumentSquareJustUnder)),
	}
}

// TestAnInstrumentWithAnImpossibleCaseIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a case of no shape, two shapes, bad numbers, no depth or too wide a bezel is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_with_an_impossible_case_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithAnImpossibleCaseIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentCaseRows())
}

// TestAnInstrumentWithAPossibleCaseIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a round or square case with a depth and a bezel just narrow enough is accepted
//	anti-test of: TestAnInstrumentWithAnImpossibleCaseIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_with_a_possible_case_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithAPossibleCaseIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentCaseRows())
}

// instrumentAlone is each kind of content on an instrument that has
// nothing else on it, by what the kind is called.
func instrumentAlone() map[string]cluster.Instrument {
	alone := func(edit func(*cluster.Instrument)) cluster.Instrument {
		made := instrumentGood()
		made.Faces, made.Needles = nil, nil
		edit(&made)
		return made
	}
	return map[string]cluster.Instrument{
		"a face": alone(func(made *cluster.Instrument) {
			made.Faces = []cluster.Face{instrumentFace()}
		}),
		"a needle": alone(func(made *cluster.Instrument) {
			made.Needles = []cluster.Needle{instrumentNeedle("p")}
		}),
		"a card": alone(func(made *cluster.Instrument) {
			made.Cards = []cluster.Card{instrumentCard("p")}
		}),
		"a tape": alone(func(made *cluster.Instrument) {
			made.Tapes = []cluster.Tape{instrumentTape("p")}
		}),
		"a counter": alone(func(made *cluster.Instrument) {
			made.Counters = []cluster.Counter{instrumentCounter("p")}
		}),
		"a board": alone(func(made *cluster.Instrument) {
			made.Boards = []cluster.Board{instrumentBoard("p")}
		}),
		"a horizon": alone(func(made *cluster.Instrument) {
			made.Horizons = []cluster.Horizon{instrumentHorizon("p")}
		}),
		"a panel readout": alone(func(made *cluster.Instrument) {
			made.Readouts = []cluster.Readout{instrumentReadout("p")}
		}),
		"a tube readout": alone(func(made *cluster.Instrument) {
			readout := instrumentReadout("p")
			readout.Panel, readout.Tube = nil, instrumentTube()
			made.Readouts = []cluster.Readout{readout}
		}),
		"an inset": alone(func(made *cluster.Instrument) {
			made.Insets = []cluster.Inset{instrumentInset("p")}
		}),
	}
}

// TestAnInstrumentWithNothingOnItIsRefused
//
//	tests: Instrument.Validate
//	behaviour: no face, moving part, readout or inset is an ErrCluster, glass and title or not
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_with_nothing_on_it_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithNothingOnItIsRefused(t *testing.T) {
	made := instrumentGood()
	made.Faces, made.Needles = nil, nil
	instrumentRefused(t, "nothing on it", made.Validate())
}

// TestAnInstrumentWithAnyOneKindOfThingOnItIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a face, a needle, a card, a tape, a counter, a board, a horizon, a readout or an inset will do
//	anti-test of: TestAnInstrumentWithNothingOnItIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_with_any_one_kind_of_thing_on_it_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentWithAnyOneKindOfThingOnItIsAccepted(t *testing.T) {
	for name, made := range instrumentAlone() {
		instrumentAccepted(t, name, made.Validate())
	}
}

// instrumentNameRows are faults of the names of moving parts and
// readouts.
func instrumentNameRows() []instrumentRow {
	rows := []instrumentRow{
		instrumentTextRow("a needle with no name",
			func(made *cluster.Instrument, v string) { made.Needles[0].ID = v },
			"", "pointer"),
		instrumentTextRow("a card with no name",
			func(made *cluster.Instrument, v string) {
				made.Cards = append(made.Cards, instrumentCard(v))
			}, "", "p"),
		instrumentTextRow("a tape with no name",
			func(made *cluster.Instrument, v string) {
				made.Tapes = append(made.Tapes, instrumentTape(v))
			}, "", "p"),
		instrumentTextRow("a counter with no name",
			func(made *cluster.Instrument, v string) {
				made.Counters = append(made.Counters, instrumentCounter(v))
			}, "", "p"),
		instrumentTextRow("a board with no name",
			func(made *cluster.Instrument, v string) {
				made.Boards = append(made.Boards, instrumentBoard(v))
			}, "", "p"),
		instrumentTextRow("a horizon with no name",
			func(made *cluster.Instrument, v string) {
				made.Horizons = append(made.Horizons, instrumentHorizon(v))
			}, "", "p"),
		instrumentTextRow("a readout with no name",
			func(made *cluster.Instrument, v string) {
				made.Readouts = append(made.Readouts, instrumentReadout(v))
			}, "", "p"),
		instrumentTextRow("a needle named with a stroke",
			func(made *cluster.Instrument, v string) { made.Needles[0].ID = v },
			"a/b", "a-b"),
		instrumentTextRow("a card named with a stroke",
			func(made *cluster.Instrument, v string) {
				made.Cards = append(made.Cards, instrumentCard(v))
			}, "a/b", "a-b"),
		instrumentTextRow("a counter named with a stroke",
			func(made *cluster.Instrument, v string) {
				made.Counters = append(made.Counters, instrumentCounter(v))
			}, "a/b", "a-b"),
		instrumentTextRow("a readout named with a stroke",
			func(made *cluster.Instrument, v string) {
				made.Readouts = append(made.Readouts, instrumentReadout(v))
			}, "a/b", "a-b"),
	}
	// Each shared name is between two different kinds, or two of one.
	return append(rows,
		instrumentTextRow("two needles with one name",
			func(made *cluster.Instrument, v string) {
				twin := instrumentNeedle(v)
				made.Needles = append(made.Needles, twin)
			}, instrumentHand, "other"),
		instrumentTextRow("a needle and a tape with one name",
			func(made *cluster.Instrument, v string) {
				made.Tapes = append(made.Tapes, instrumentTape(v))
			}, instrumentHand, "other"),
		instrumentTextRow("a needle and a readout with one name",
			func(made *cluster.Instrument, v string) {
				made.Readouts = append(made.Readouts, instrumentReadout(v))
			}, instrumentHand, "other"),
		instrumentTextRow("a card and a counter with one name",
			func(made *cluster.Instrument, v string) {
				made.Cards = append(made.Cards, instrumentCard("same"))
				made.Counters = append(made.Counters, instrumentCounter(v))
			}, "same", "other"),
		instrumentTextRow("a board and a horizon with one name",
			func(made *cluster.Instrument, v string) {
				made.Boards = append(made.Boards, instrumentBoard("same"))
				made.Horizons = append(made.Horizons, instrumentHorizon(v))
			}, "same", "other"))
}

// TestPartsAndReadoutsWithBadOrSharedNamesAreRefused
//
//	tests: Instrument.Validate
//	behaviour: a part or readout with no name, a stroke in it, or a name another has is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.parts_and_readouts_with_bad_or_shared_names_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPartsAndReadoutsWithBadOrSharedNamesAreRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentNameRows())
}

// TestPartsAndReadoutsWithGoodUniqueNamesAreAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same parts named, without strokes, and each name once, are accepted
//	anti-test of: TestPartsAndReadoutsWithBadOrSharedNamesAreRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.parts_and_readouts_with_good_unique_names_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestPartsAndReadoutsWithGoodUniqueNamesAreAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentNameRows())
}

// instrumentPlaceRows are faults of a part's place: just beyond the
// edge of the round case on the x axis, against exactly on the edge.
func instrumentPlaceRows() []instrumentRow {
	at := func(x float64) artwork.Point { return artwork.Point{X: x} }
	return []instrumentRow{
		instrumentNumberRow("a needle's pivot",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Pivot = at(v)
			}, instrumentBeyond, instrumentRadius),
		instrumentNumberRow("a card's place",
			func(made *cluster.Instrument, v float64) {
				instrumentAddCard(made, func(c *cluster.Card) { c.At = at(v) })
			}, instrumentBeyond, instrumentRadius),
		instrumentNumberRow("a tape's place",
			func(made *cluster.Instrument, v float64) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.At = at(v) })
			}, instrumentBeyond, instrumentRadius),
		instrumentNumberRow("a counter's place",
			func(made *cluster.Instrument, v float64) {
				instrumentAddCounter(made,
					func(c *cluster.Counter) { c.At = at(v) })
			}, instrumentBeyond, instrumentRadius),
		instrumentNumberRow("a board's place",
			func(made *cluster.Instrument, v float64) {
				instrumentAddBoard(made,
					func(c *cluster.Board) { c.At = at(v) })
			}, instrumentBeyond, instrumentRadius),
		instrumentNumberRow("a horizon's place",
			func(made *cluster.Instrument, v float64) {
				instrumentAddHorizon(made,
					func(c *cluster.Horizon) { c.At = at(v) })
			}, instrumentBeyond, instrumentRadius),
		instrumentNumberRow("a readout's place",
			func(made *cluster.Instrument, v float64) {
				instrumentAddReadout(made,
					func(c *cluster.Readout) { c.At = at(v) })
			}, instrumentBeyond, instrumentRadius),
	}
}

// TestAPartOutsideTheCaseIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a needle's pivot or a part's place just past the case's edge is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_part_outside_the_case_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartOutsideTheCaseIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentPlaceRows())
}

// TestAPartInsideTheCaseOrOnItsEdgeIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same parts placed exactly on the case's edge are accepted
//	anti-test of: TestAPartOutsideTheCaseIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_part_inside_the_case_or_on_its_edge_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartInsideTheCaseOrOnItsEdgeIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentPlaceRows())
}

// instrumentSizeRows are faults of lengths and sizes. Each bad one is
// nought, below nought or not finite where it must be above nought, and
// each good one is the smallest size tried, or nought where nought is
// allowed.
func instrumentSizeRows() []instrumentRow {
	return []instrumentRow{
		instrumentNumberRow("a needle's length of nought",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Length = v
			}, 0, instrumentLeast),
		instrumentNumberRow("a needle's length that is not a number",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Length = v
			}, math.NaN(), instrumentLeast),
		instrumentNumberRow("a needle's length that is infinite",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Length = v
			}, math.Inf(1), instrumentLeast),
		instrumentNumberRow("a needle's width of nought",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Width = v
			}, 0, instrumentLeast),
		instrumentNumberRow("a needle's width below nought",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Width = v
			}, instrumentNegative, instrumentLeast),
		instrumentNumberRow("a needle's tail below nought",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Tail = v
			}, instrumentNegative, 0),
		instrumentNumberRow("a needle's tail that is not a number",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Tail = v
			}, math.NaN(), 0),
		instrumentNumberRow("a needle's tail that is infinite",
			func(made *cluster.Instrument, v float64) {
				made.Needles[0].Tail = v
			}, math.Inf(1), 0),
		instrumentNumberRow("a card's radius of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddCard(made, func(c *cluster.Card) { c.Radius = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a tape's width of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.Wide = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a tape's height of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.Tall = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a counter's width of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddCounter(made,
					func(c *cluster.Counter) { c.Wide = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a counter's height of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddCounter(made,
					func(c *cluster.Counter) { c.Tall = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a board's width of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddBoard(made, func(c *cluster.Board) { c.Wide = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a board's height of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddBoard(made, func(c *cluster.Board) { c.Tall = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a board's gap below nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddBoard(made, func(c *cluster.Board) { c.Gap = v })
			}, instrumentNegative, 0),
		instrumentNumberRow("a board's gap that is not a number",
			func(made *cluster.Instrument, v float64) {
				instrumentAddBoard(made, func(c *cluster.Board) { c.Gap = v })
			}, math.NaN(), 0),
		instrumentNumberRow("a horizon's radius of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddHorizon(made,
					func(c *cluster.Horizon) { c.Radius = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a readout's width of nought",
			func(made *cluster.Instrument, v float64) {
				instrumentAddReadout(made,
					func(c *cluster.Readout) { c.Wide = v })
			}, 0, instrumentLeast),
		instrumentNumberRow("a readout's height that is infinite",
			func(made *cluster.Instrument, v float64) {
				instrumentAddReadout(made,
					func(c *cluster.Readout) { c.Tall = v })
			}, math.Inf(1), instrumentLeast),
	}
}

// TestALengthOrSizeThatIsNotFiniteAndAboveNoughtIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a size of nought, below it or not finite is refused, as is a tail or gap below nought
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_length_or_size_that_is_not_finite_and_above_nought_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALengthOrSizeThatIsNotFiniteAndAboveNoughtIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentSizeRows())
}

// TestALengthOrSizeOfAMicronIsAcceptedAndATailOrGapOfNought
//
//	tests: Instrument.Validate
//	behaviour: the smallest size above nought is accepted, and a needle's tail or a gap of nought
//	anti-test of: TestALengthOrSizeThatIsNotFiniteAndAboveNoughtIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_length_or_size_of_a_micron_is_accepted_and_a_tail_or_gap_of_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALengthOrSizeOfAMicronIsAcceptedAndATailOrGapOfNought(t *testing.T) {
	instrumentExpectAccepted(t, instrumentSizeRows())
}

// instrumentSignalRows are faults of the names a part reads by.
func instrumentSignalRows() []instrumentRow {
	return []instrumentRow{
		instrumentTextRow("a needle that names no signal",
			func(made *cluster.Instrument, v string) {
				made.Needles[0].Signal = v
			}, "", instrumentRPM),
		instrumentTextRow("a card that names no signal",
			func(made *cluster.Instrument, v string) {
				instrumentAddCard(made, func(c *cluster.Card) { c.Signal = v })
			}, "", instrumentHeading),
		instrumentTextRow("a tape that names no signal",
			func(made *cluster.Instrument, v string) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.Signal = v })
			}, "", instrumentFuel),
		instrumentTextRow("a counter that names no signal",
			func(made *cluster.Instrument, v string) {
				instrumentAddCounter(made,
					func(c *cluster.Counter) { c.Signal = v })
			}, "", instrumentDistance),
		instrumentTextRow("a horizon that names no attitude",
			func(made *cluster.Instrument, v string) {
				instrumentAddHorizon(made,
					func(c *cluster.Horizon) { c.Attitude = v })
			}, "", instrumentPose),
		instrumentTextRow("a board with a cell that names no signal",
			func(made *cluster.Instrument, v string) {
				instrumentAddBoard(made, func(c *cluster.Board) {
					c.Signals = []string{instrumentHours, v}
				})
			}, "", instrumentMinutes),
		instrumentTextRow("a board with one cell that names no signal",
			func(made *cluster.Instrument, v string) {
				instrumentAddBoard(made, func(c *cluster.Board) {
					c.Signals = []string{v}
				})
			}, "", instrumentHours),
	}
}

// TestAPartThatNamesNoSignalOrAttitudeIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a needle, card, tape, counter, horizon or board cell that names nothing is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_part_that_names_no_signal_or_attitude_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartThatNamesNoSignalOrAttitudeIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentSignalRows())
}

// TestAPartThatNamesItsSignalOrAttitudeIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same parts each naming what they read are accepted
//	anti-test of: TestAPartThatNamesNoSignalOrAttitudeIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_part_that_names_its_signal_or_attitude_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartThatNamesItsSignalOrAttitudeIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentSignalRows())
}

// instrumentRoleRows are faults of the colour roles a part asks for or
// falls back to, and of the roles the case asks for.
func instrumentRoleRows() []instrumentRow {
	rows := []instrumentRow{
		instrumentTextRow("a needle's role",
			func(made *cluster.Instrument, v string) { made.Needles[0].Role = v },
			instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a tape's role",
			func(made *cluster.Instrument, v string) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.Role = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a counter's ground",
			func(made *cluster.Instrument, v string) {
				instrumentAddCounter(made,
					func(c *cluster.Counter) { c.Ground = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a counter's ink",
			func(made *cluster.Instrument, v string) {
				instrumentAddCounter(made, func(c *cluster.Counter) { c.Ink = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a board's ground",
			func(made *cluster.Instrument, v string) {
				instrumentAddBoard(made, func(c *cluster.Board) { c.Ground = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a board's ink",
			func(made *cluster.Instrument, v string) {
				instrumentAddBoard(made, func(c *cluster.Board) { c.Ink = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a face's ink",
			func(made *cluster.Instrument, v string) { made.Faces[0].Ink = v },
			instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a card's face's ink",
			func(made *cluster.Instrument, v string) {
				instrumentAddCard(made, func(c *cluster.Card) { c.Face.Ink = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a word's role",
			func(made *cluster.Instrument, v string) {
				instrumentSetWord(made, func(w *cluster.Word) { w.Role = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a band's role",
			func(made *cluster.Instrument, v string) {
				banded := instrumentBandedScale()
				banded.Bands[0].Role = v
				made.Faces[0].Scale = banded
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a horizon's sky",
			func(made *cluster.Instrument, v string) {
				instrumentAddHorizon(made, func(c *cluster.Horizon) { c.Sky = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a horizon's ground",
			func(made *cluster.Instrument, v string) {
				instrumentAddHorizon(made,
					func(c *cluster.Horizon) { c.Ground = v })
			}, instrumentNoRole, cluster.RoleDanger),
		instrumentTextRow("a horizon's ink",
			func(made *cluster.Instrument, v string) {
				instrumentAddHorizon(made, func(c *cluster.Horizon) { c.Ink = v })
			}, instrumentNoRole, cluster.RoleDanger),
	}
	return append(rows,
		instrumentRow{name: "no sky role for a horizon that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleSky)
				instrumentAddHorizon(made, func(c *cluster.Horizon) {})
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleSky)
				instrumentAddHorizon(made, func(c *cluster.Horizon) {
					c.Sky = cluster.RoleFace
				})
			}},
		instrumentRow{name: "no ground role for a horizon that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleGround)
				instrumentAddHorizon(made, func(c *cluster.Horizon) {})
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleGround)
				instrumentAddHorizon(made, func(c *cluster.Horizon) {
					c.Ground = cluster.RoleFace
				})
			}},
		instrumentRow{name: "no ink role for a horizon that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
				instrumentAddHorizon(made, func(c *cluster.Horizon) {})
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
				instrumentAddHorizon(made, func(c *cluster.Horizon) {
					c.Ink = cluster.RoleNeedle
				})
			}},
		instrumentRow{name: "no needle role for a needle that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleNeedle)
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleNeedle)
				made.Needles[0].Role = cluster.RoleInk
			}},
		instrumentRow{name: "no needle role for a tape that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Needles = nil
				made.Tapes = []cluster.Tape{instrumentTape("p")}
				made.Scheme = instrumentSchemeWithout(cluster.RoleNeedle)
			},
			good: func(made *cluster.Instrument) {
				made.Needles = nil
				made.Tapes = []cluster.Tape{instrumentTape("p")}
				made.Tapes[0].Role = cluster.RoleInk
				made.Scheme = instrumentSchemeWithout(cluster.RoleNeedle)
			}},
		instrumentRow{name: "no ink role for a face that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
			}},
		instrumentRow{name: "no ink role for a counter that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
				instrumentAddCounter(made, func(c *cluster.Counter) {})
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
				instrumentAddCounter(made, func(c *cluster.Counter) {
					c.Ink = cluster.RoleNeedle
				})
			}},
		instrumentRow{name: "no ink role for a word that falls back to it",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
				instrumentSetWord(made, func(w *cluster.Word) {})
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleInk)
				made.Faces[0].Ink = cluster.RoleNeedle
				instrumentSetWord(made, func(w *cluster.Word) {
					w.Role = cluster.RoleNeedle
				})
			}},
		instrumentRow{name: "no face role",
			bad: func(made *cluster.Instrument) {
				made.Scheme = instrumentSchemeWithout(cluster.RoleFace)
			},
			good: func(made *cluster.Instrument) {
				made.Scheme = instrumentScheme()
			}},
		instrumentRow{name: "a bezel and no bezel role",
			bad: func(made *cluster.Instrument) {
				made.Case.Bezel = instrumentBezel
				made.Scheme = instrumentSchemeWithout(cluster.RoleBezel)
			},
			good: func(made *cluster.Instrument) {
				made.Case.Bezel = 0
				made.Scheme = instrumentSchemeWithout(cluster.RoleBezel)
			}})
}

// TestAColourRoleTheSchemeLacksIsRefusedWhoeverAsksForIt
//
//	tests: Instrument.Validate
//	behaviour: a part, word, band or fallback asking for a role the scheme lacks is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_colour_role_the_scheme_lacks_is_refused_whoever_asks_for_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAColourRoleTheSchemeLacksIsRefusedWhoeverAsksForIt(t *testing.T) {
	instrumentExpectRefused(t, instrumentRoleRows())
}

// TestAColourRoleTheSchemeHasIsAcceptedWhoeverAsksForIt
//
//	tests: Instrument.Validate
//	behaviour: the same asks, for a role the scheme has or for no bezel, are accepted
//	anti-test of: TestAColourRoleTheSchemeLacksIsRefusedWhoeverAsksForIt
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_colour_role_the_scheme_has_is_accepted_whoever_asks_for_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAColourRoleTheSchemeHasIsAcceptedWhoeverAsksForIt(t *testing.T) {
	instrumentExpectAccepted(t, instrumentRoleRows())
}

// instrumentFaceRows are faults of a face and its words.
func instrumentFaceRows() []instrumentRow {
	return []instrumentRow{
		instrumentScaleRow("a face with a scale that does not validate",
			func(made *cluster.Instrument, v scale.Scale) {
				made.Faces[0].Scale = v
			}, instrumentBadScale(), instrumentDialScale()),
		{name: "a face with no scale and no words",
			bad: func(made *cluster.Instrument) {
				made.Faces[0] = cluster.Face{}
			},
			good: func(made *cluster.Instrument) {
				made.Faces[0] = instrumentWordsFace(artwork.Point{},
					instrumentWord("rpm"))
			}},
		{name: "a card's face with no scale and no words",
			bad: func(made *cluster.Instrument) {
				instrumentAddCard(made, func(c *cluster.Card) {
					c.Face = cluster.Face{}
				})
			},
			good: func(made *cluster.Instrument) {
				instrumentAddCard(made, func(c *cluster.Card) {
					c.Face = instrumentWordsFace(artwork.Point{},
						instrumentWord("rpm"))
				})
			}},
		instrumentScaleRow("a card's face with a scale that does not validate",
			func(made *cluster.Instrument, v scale.Scale) {
				instrumentAddCard(made, func(c *cluster.Card) { c.Face.Scale = v })
			}, instrumentBadScale(), instrumentDialScale()),
		instrumentTextRow("a word with no text",
			func(made *cluster.Instrument, v string) {
				instrumentSetWord(made, func(w *cluster.Word) { w.Text = v })
			}, "", "rpm"),
		instrumentNumberRow("a word with no height",
			func(made *cluster.Instrument, v float64) {
				instrumentSetWord(made, func(w *cluster.Word) { w.Tall = v })
			}, 0, instrumentWordTall),
		instrumentNumberRow("a word with a height below nought",
			func(made *cluster.Instrument, v float64) {
				instrumentSetWord(made, func(w *cluster.Word) { w.Tall = v })
			}, instrumentNegative, instrumentWordTall),
		instrumentNumberRow("a word with a height that is not a number",
			func(made *cluster.Instrument, v float64) {
				instrumentSetWord(made, func(w *cluster.Word) { w.Tall = v })
			}, math.NaN(), instrumentWordTall),
		instrumentNumberRow("a word with no anchor",
			func(made *cluster.Instrument, v float64) {
				instrumentSetWord(made, func(w *cluster.Word) {
					w.Anchor = artwork.Anchor(v)
				})
			}, 0, float64(artwork.Middle)),
		instrumentNumberRow("a word with an anchor past the last",
			func(made *cluster.Instrument, v float64) {
				instrumentSetWord(made, func(w *cluster.Word) {
					w.Anchor = artwork.Anchor(v)
				})
			}, float64(artwork.End)+1, float64(artwork.End)),
	}
}

// TestAFaceOrWordThatCannotBePrintedIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a face of nothing, a bad scale, or a word with no text, height or anchor is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_or_word_that_cannot_be_printed_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceOrWordThatCannotBePrintedIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentFaceRows())
}

// TestAFaceOrWordThatCanBePrintedIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a face of one word and no scale, a good scale, or a whole word is accepted
//	anti-test of: TestAFaceOrWordThatCannotBePrintedIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_or_word_that_can_be_printed_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceOrWordThatCanBePrintedIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentFaceRows())
}

// instrumentPartScaleRows are faults of the scales parts read by.
func instrumentPartScaleRows() []instrumentRow {
	return []instrumentRow{
		instrumentScaleRow("a needle's scale that does not validate",
			func(made *cluster.Instrument, v scale.Scale) {
				made.Needles[0].Scale = v
			}, instrumentBadScale(), instrumentDialScale()),
		instrumentScaleRow("a needle's scale below nought in Per",
			func(made *cluster.Instrument, v scale.Scale) {
				made.Needles[0].Scale = v
			}, scale.Scale{Per: instrumentNegative}, instrumentWrapping()),
		instrumentScaleRow("a card's turn that does not validate",
			func(made *cluster.Instrument, v scale.Scale) {
				instrumentAddCard(made, func(c *cluster.Card) { c.Turn = v })
			}, instrumentBadScale(), instrumentWrapping()),
		instrumentScaleRow("a tape's scale that does not validate",
			func(made *cluster.Instrument, v scale.Scale) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.Scale = v })
			}, instrumentBadScale(), instrumentTapeScale()),
		instrumentScaleRow("a tape's scale that wraps",
			func(made *cluster.Instrument, v scale.Scale) {
				instrumentAddTape(made, func(c *cluster.Tape) { c.Scale = v })
			}, instrumentWrapping(), instrumentTapeScale()),
	}
}

// TestAScaleThatDoesNotSuitItsPartIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a scale that does not validate, or a tape's that wraps, is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_scale_that_does_not_suit_its_part_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleThatDoesNotSuitItsPartIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentPartScaleRows())
}

// TestAScaleThatSuitsItsPartIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a good scale, and a wrapping one for a needle or a card, is accepted
//	anti-test of: TestAScaleThatDoesNotSuitItsPartIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_scale_that_suits_its_part_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAScaleThatSuitsItsPartIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentPartScaleRows())
}

// instrumentNumberRows are faults of the counts and numbers of
// counters, boards and horizons.
func instrumentNumberRows() []instrumentRow {
	counter := func(edit func(*cluster.Counter, float64)) func(
		*cluster.Instrument, float64) {
		return func(made *cluster.Instrument, v float64) {
			instrumentAddCounter(made, func(c *cluster.Counter) { edit(c, v) })
		}
	}
	board := func(edit func(*cluster.Board, float64)) func(
		*cluster.Instrument, float64) {
		return func(made *cluster.Instrument, v float64) {
			instrumentAddBoard(made, func(c *cluster.Board) { edit(c, v) })
		}
	}
	horizon := func(edit func(*cluster.Horizon, float64)) func(
		*cluster.Instrument, float64) {
		return func(made *cluster.Instrument, v float64) {
			instrumentAddHorizon(made, func(c *cluster.Horizon) { edit(c, v) })
		}
	}
	step := counter(func(c *cluster.Counter, v float64) { c.Step = v })
	gain := horizon(func(c *cluster.Horizon, v float64) { c.PitchGain = v })
	return []instrumentRow{
		instrumentNumberRow("a counter's step of nought", step, 0,
			instrumentLeast),
		instrumentNumberRow("a counter's step below nought", step,
			instrumentNegative, instrumentLeast),
		instrumentNumberRow("a counter's step that is not a number", step,
			math.NaN(), instrumentLeast),
		instrumentNumberRow("a counter's step that is infinite", step,
			math.Inf(1), instrumentLeast),
		instrumentNumberRow("a counter with no drums",
			counter(func(c *cluster.Counter, v float64) {
				c.Drums = int(v)
			}), 0, 1),
		instrumentNumberRow("a counter with drums below nought",
			counter(func(c *cluster.Counter, v float64) {
				c.Drums = int(v)
			}), instrumentNegative, 1),
		instrumentNumberRow("a counter with one face a drum",
			counter(func(c *cluster.Counter, v float64) {
				c.Faces = int(v)
			}), 1, 2),
		instrumentNumberRow("a counter with faces below nought",
			counter(func(c *cluster.Counter, v float64) {
				c.Faces = int(v)
			}), instrumentNegative, 0),
		instrumentNumberRow("a board with no faces",
			board(func(c *cluster.Board, v float64) {
				c.Faces, c.Glyphs = int(v), ""
			}), 0, 2),
		instrumentNumberRow("a board with one face",
			board(func(c *cluster.Board, v float64) {
				c.Faces, c.Glyphs = int(v), ""
			}), 1, 2),
		instrumentNumberRow("a board with a snap below nought",
			board(func(c *cluster.Board, v float64) {
				c.Snap = time.Duration(v)
			}), instrumentNegative, 0),
		instrumentNumberRow("a board with no cells",
			board(func(c *cluster.Board, v float64) {
				c.Signals = nil
				if v > 0 {
					c.Signals = []string{instrumentHours}
				}
			}), 0, 1),
		instrumentNumberRow("a horizon's gain below nought", gain,
			instrumentNegative, 0),
		instrumentNumberRow("a horizon's gain that is not a number", gain,
			math.NaN(), 0),
		instrumentNumberRow("a horizon's gain that is infinite", gain,
			math.Inf(1), 0),
	}
}

// TestACounterBoardOrHorizonWithBadNumbersIsRefused
//
//	tests: Instrument.Validate
//	behaviour: a bad step, drum or face count, snap, cell count or gain is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_counter_board_or_horizon_with_bad_numbers_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterBoardOrHorizonWithBadNumbersIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentNumberRows())
}

// TestACounterBoardOrHorizonWithGoodNumbersIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the nearest good step, counts, snap, cells and gain, nought where allowed, are accepted
//	anti-test of: TestACounterBoardOrHorizonWithBadNumbersIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_counter_board_or_horizon_with_good_numbers_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACounterBoardOrHorizonWithGoodNumbersIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentNumberRows())
}

// instrumentGlyphRows are faults of a board's glyphs against its faces,
// each with the nearest good pair of faces and glyphs.
func instrumentGlyphRows() []instrumentRow {
	lettered := func(faces int, glyphs string) func(*cluster.Instrument) {
		return func(made *cluster.Instrument) {
			instrumentAddBoard(made, func(c *cluster.Board) {
				c.Faces, c.Glyphs = faces, glyphs
			})
		}
	}
	return []instrumentRow{
		{name: "twelve faces and no glyphs",
			bad:  lettered(12, ""),
			good: lettered(12, instrumentGlyphs)},
		{name: "eleven faces and no glyphs",
			bad:  lettered(instrumentEleven, ""),
			good: lettered(instrumentTen, "")},
		{name: "one glyph too few",
			bad:  lettered(12, instrumentGlyphsShort),
			good: lettered(12, instrumentGlyphs)},
		{name: "one glyph too many",
			bad:  lettered(12, instrumentGlyphsLong),
			good: lettered(12, instrumentGlyphs)},
		{name: "glyphs counted in bytes and not characters",
			bad:  lettered(12, instrumentGlyphsHalfGreek),
			good: lettered(12, instrumentGlyphsGreek)},
	}
}

// TestABoardWhoseGlyphsDoNotMatchItsFacesIsRefused
//
//	tests: Instrument.Validate
//	behaviour: more than ten faces with no glyphs, or glyphs not as many characters as faces, is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_board_whose_glyphs_do_not_match_its_faces_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoardWhoseGlyphsDoNotMatchItsFacesIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentGlyphRows())
}

// TestABoardWhoseGlyphsMatchItsFacesIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: ten faces with no glyphs, or glyphs of as many characters as faces, is accepted
//	anti-test of: TestABoardWhoseGlyphsDoNotMatchItsFacesIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_board_whose_glyphs_match_its_faces_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoardWhoseGlyphsMatchItsFacesIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentGlyphRows())
}

// instrumentReadoutRow is a row where a readout is the fault.
func instrumentReadoutRow(name string, bad,
	good func(*cluster.Readout)) instrumentRow {
	placed := func(edit func(*cluster.Readout)) func(*cluster.Instrument) {
		return func(made *cluster.Instrument) {
			readout := instrumentReadout("p")
			edit(&readout)
			made.Readouts = append(made.Readouts, readout)
		}
	}
	return instrumentRow{name: name, bad: placed(bad), good: placed(good)}
}

// instrumentReadoutRows are faults of a readout's display.
func instrumentReadoutRows() []instrumentRow {
	keep := func(*cluster.Readout) {}
	tube := func(r *cluster.Readout) { r.Panel, r.Tube = nil, instrumentTube() }
	return []instrumentRow{
		instrumentReadoutRow("a readout with no panel and no tube",
			func(r *cluster.Readout) { r.Panel = nil }, keep),
		instrumentReadoutRow("a readout with a panel and a tube",
			func(r *cluster.Readout) { r.Tube = instrumentTube() }, keep),
		instrumentReadoutRow("a readout with a panel and a tube, mended to a tube",
			func(r *cluster.Readout) { r.Tube = instrumentTube() }, tube),
		instrumentReadoutRow("a panel with no regions",
			func(r *cluster.Readout) { r.Panel.Display.Regions = nil }, keep),
		instrumentReadoutRow("a panel with no colour for its role",
			func(r *cluster.Readout) { r.Panel.Colours = nil }, keep),
		instrumentReadoutRow("a tube with no columns",
			func(r *cluster.Readout) {
				tube(r)
				r.Tube.Screen.Cols = 0
			}, tube),
	}
}

// TestAReadoutThatIsNotExactlyOneValidDisplayIsRefused
//
//	tests: Instrument.Validate
//	behaviour: no display, two displays, or a panel or tube that does not validate is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_readout_that_is_not_exactly_one_valid_display_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutThatIsNotExactlyOneValidDisplayIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentReadoutRows())
}

// TestAReadoutOfOneValidPanelOrOneValidTubeIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: a readout of one good panel, or of one good tube, is accepted
//	anti-test of: TestAReadoutThatIsNotExactlyOneValidDisplayIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_readout_of_one_valid_panel_or_one_valid_tube_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAReadoutOfOneValidPanelOrOneValidTubeIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentReadoutRows())
}

// instrumentInsetRow is a row where an inset, or the instrument it is
// set into, is the fault. The inset is added after the edit.
func instrumentInsetRow(name string, bad,
	good func(*cluster.Instrument, *cluster.Inset)) instrumentRow {
	with := func(edit func(*cluster.Instrument, *cluster.Inset)) func(
		*cluster.Instrument) {
		return func(made *cluster.Instrument) {
			inset := instrumentInset("manifold")
			edit(made, &inset)
			made.Insets = append(made.Insets, inset)
		}
	}
	return instrumentRow{name: name, bad: with(bad), good: with(good)}
}

// instrumentInsetRows are faults of an inset.
func instrumentInsetRows() []instrumentRow {
	keep := func(*cluster.Instrument, *cluster.Inset) {}
	named := func(name string) func(*cluster.Instrument, *cluster.Inset) {
		return func(_ *cluster.Instrument, inset *cluster.Inset) {
			inset.Of.Name = name
		}
	}
	// lackingNeedle is an instrument whose own needle does not fall back
	// to the needle role, set in a scheme that lacks it.
	lackingNeedle := func(made *cluster.Instrument) {
		made.Scheme = instrumentSchemeWithout(cluster.RoleNeedle)
		made.Needles[0].Role = cluster.RoleInk
	}
	return []instrumentRow{
		instrumentInsetRow("an inset instrument with no name", named(""),
			named("manifold")),
		instrumentInsetRow("an inset instrument named with a stroke",
			named("man/ifold"), named("man-ifold")),
		instrumentInsetRow("two insets with one name",
			func(made *cluster.Instrument, _ *cluster.Inset) {
				made.Insets = []cluster.Inset{instrumentInset("manifold")}
			},
			func(made *cluster.Instrument, _ *cluster.Inset) {
				made.Insets = []cluster.Inset{instrumentInset("other")}
			}),
		instrumentInsetRow("an inset named like a needle",
			named(instrumentHand),
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Needles[0].ID = instrumentHand
			}),
		instrumentInsetRow("an inset instrument that does not validate",
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Faces, inset.Of.Needles = nil, nil
			}, keep),
		instrumentInsetRow("an inset with a scheme with a colour unreadable",
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Scheme = instrumentScheme()
				inset.Of.Scheme.Roles[cluster.RoleNeedle] = "#12"
			},
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Scheme = instrumentScheme()
			}),
		instrumentInsetRow("an inset with a scheme that lacks a role it asks for",
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Scheme = instrumentSchemeWithout(cluster.RoleNeedle)
			},
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Scheme = instrumentScheme()
			}),
		instrumentInsetRow("an inset with no scheme in a host that lacks a role",
			func(made *cluster.Instrument, _ *cluster.Inset) {
				lackingNeedle(made)
			},
			func(made *cluster.Instrument, _ *cluster.Inset) {
				made.Needles[0].Role = cluster.RoleInk
			}),
		instrumentInsetRow("an inset with no scheme in a host that lacks a role, mended by its own",
			func(made *cluster.Instrument, _ *cluster.Inset) {
				lackingNeedle(made)
			},
			func(made *cluster.Instrument, inset *cluster.Inset) {
				lackingNeedle(made)
				inset.Of.Scheme = instrumentScheme()
			}),
		instrumentInsetRow("an inset with an inset of its own that has no name",
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Insets = []cluster.Inset{instrumentInset("")}
			},
			func(_ *cluster.Instrument, inset *cluster.Inset) {
				inset.Of.Insets = []cluster.Inset{instrumentInset("deep")}
			}),
	}
}

// TestAnInsetThatCannotStandIsRefused
//
//	tests: Instrument.Validate
//	behaviour: an inset with no name, a bad or shared one, a bad scheme or a bad part is refused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_inset_that_cannot_stand_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetThatCannotStandIsRefused(t *testing.T) {
	instrumentExpectRefused(t, instrumentInsetRows())
}

// TestAnInsetThatCanStandIsAccepted
//
//	tests: Instrument.Validate
//	behaviour: the same insets named once, or with a scheme of their own or their host's, are accepted
//	anti-test of: TestAnInsetThatCannotStandIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_inset_that_can_stand_is_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInsetThatCanStandIsAccepted(t *testing.T) {
	instrumentExpectAccepted(t, instrumentInsetRows())
}

// TestNeedsGivesEachNameOnceInTheOrderOfTheAlphabet
//
//	tests: Instrument.Needs
//	behaviour: signals and attitudes are listed once each, alphabetically, however they are met
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.needs_gives_each_name_once_in_the_order_of_the_alphabet
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsGivesEachNameOnceInTheOrderOfTheAlphabet(t *testing.T) {
	// Worked by hand from the fixtures.
	//
	// The full instrument reads, in the order its parts come: rpm (the
	// needle), heading (the card), fuel (the tape), distance (the
	// counter), hours and minutes (the board), and map (the inset's
	// needle); and the attitude pose (the horizon).
	//
	// A second needle on rpm and a second horizon on pose are the same
	// names again. In the order of the alphabet the signals are
	// distance, fuel, heading, hours, map, minutes and rpm.
	made := instrumentFull()
	made.Needles = append(made.Needles, instrumentNeedle("twin"))
	made.Horizons = append(made.Horizons, instrumentHorizon("twin-horizon"))
	signals, attitudes := made.Needs()
	wantSignals := []string{instrumentDistance, instrumentFuel,
		instrumentHeading, instrumentHours, instrumentMap,
		instrumentMinutes, instrumentRPM}
	if !slices.Equal(signals, wantSignals) {
		t.Errorf("signals %v, want %v", signals, wantSignals)
	}
	if !slices.Equal(attitudes, []string{instrumentPose}) {
		t.Errorf("attitudes %v, want [%s]", attitudes, instrumentPose)
	}
}

// TestNeedsOfAnInstrumentThatReadsNothingAreEmpty
//
//	tests: Instrument.Needs
//	behaviour: an instrument with only a face on it needs no signal and no attitude
//	anti-test of: TestNeedsGivesEachNameOnceInTheOrderOfTheAlphabet
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.needs_of_an_instrument_that_reads_nothing_are_empty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsOfAnInstrumentThatReadsNothingAreEmpty(t *testing.T) {
	made := instrumentGood()
	made.Needles = nil
	signals, attitudes := made.Needs()
	if len(signals) != 0 || len(attitudes) != 0 {
		t.Errorf("needs %v and %v, want nothing", signals, attitudes)
	}
}

// TestNeedsIncludesWhatAnInsetReads
//
//	tests: Instrument.Needs
//	behaviour: the signals and attitudes of an inset's parts are needed by the instrument as well
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.needs_includes_what_an_inset_reads
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsIncludesWhatAnInsetReads(t *testing.T) {
	// Worked by hand: the inset's needle reads map, which no part of the
	// host reads, and the horizon set into the inset reads tilt, which
	// nothing else does.
	made := instrumentFull()
	made.Insets[0].Of.Horizons = []cluster.Horizon{
		instrumentHorizon("inset-horizon")}
	made.Insets[0].Of.Horizons[0].Attitude = instrumentTilt
	signals, attitudes := made.Needs()
	if !slices.Contains(signals, instrumentMap) {
		t.Errorf("signals %v lack %q", signals, instrumentMap)
	}
	if want := []string{instrumentPose, instrumentTilt}; !slices.Equal(
		attitudes, want) {
		t.Errorf("attitudes %v, want %v", attitudes, want)
	}
}

// TestNeedsLeavesOutWhatAnInsetThatReadsNothingWouldHaveAdded
//
//	tests: Instrument.Needs
//	behaviour: an inset with no part that reads adds no name to the host's needs
//	anti-test of: TestNeedsIncludesWhatAnInsetReads
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.needs_leaves_out_what_an_inset_that_reads_nothing_would_have_added
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsLeavesOutWhatAnInsetThatReadsNothingWouldHaveAdded(t *testing.T) {
	made := instrumentFull()
	made.Insets[0].Of.Needles = nil
	signals, attitudes := made.Needs()
	if slices.Contains(signals, instrumentMap) {
		t.Errorf("signals %v hold %q, which only the inset read", signals,
			instrumentMap)
	}
	if !slices.Equal(attitudes, []string{instrumentPose}) {
		t.Errorf("attitudes %v, want [%s]", attitudes, instrumentPose)
	}
}

// TestNeedsKeepsAttitudesApartFromSignals
//
//	tests: Instrument.Needs
//	behaviour: a horizon's attitude is listed among the attitudes and not among the signals
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.needs_keeps_attitudes_apart_from_signals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsKeepsAttitudesApartFromSignals(t *testing.T) {
	made := instrumentGood()
	made.Horizons = []cluster.Horizon{instrumentHorizon("horizon")}
	signals, attitudes := made.Needs()
	if !slices.Equal(signals, []string{instrumentRPM}) {
		t.Errorf("signals %v, want [%s]", signals, instrumentRPM)
	}
	if !slices.Equal(attitudes, []string{instrumentPose}) {
		t.Errorf("attitudes %v, want [%s]", attitudes, instrumentPose)
	}
}

// TestNeedsLeavesAnAttitudeOutOfAnInstrumentThatOnlyReadsSignals
//
//	tests: Instrument.Needs
//	behaviour: a needle's signal is listed among the signals, and no attitude is needed
//	anti-test of: TestNeedsKeepsAttitudesApartFromSignals
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.needs_leaves_an_attitude_out_of_an_instrument_that_only_reads_signals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNeedsLeavesAnAttitudeOutOfAnInstrumentThatOnlyReadsSignals(
	t *testing.T) {
	signals, attitudes := instrumentGood().Needs()
	if !slices.Equal(signals, []string{instrumentRPM}) {
		t.Errorf("signals %v, want [%s]", signals, instrumentRPM)
	}
	if len(attitudes) != 0 {
		t.Errorf("attitudes %v, want none", attitudes)
	}
}

// instrumentKinds are the kinds of joint the full instrument has, by
// the name of the part, as a test of the Mover's type.
func instrumentKinds() map[string]func(cluster.Mover) bool {
	return map[string]func(cluster.Mover) bool{
		"hand":            func(m cluster.Mover) bool { _, ok := m.(joint.Turn); return ok },
		"compass":         func(m cluster.Mover) bool { _, ok := m.(joint.Turn); return ok },
		"level":           func(m cluster.Mover) bool { _, ok := m.(joint.Slide); return ok },
		"odo/0":           func(m cluster.Mover) bool { _, ok := m.(joint.Roll); return ok },
		"odo/1":           func(m cluster.Mover) bool { _, ok := m.(joint.Roll); return ok },
		"odo/2":           func(m cluster.Mover) bool { _, ok := m.(joint.Roll); return ok },
		"clock/0":         func(m cluster.Mover) bool { _, ok := m.(joint.Flap); return ok },
		"clock/1":         func(m cluster.Mover) bool { _, ok := m.(joint.Flap); return ok },
		"horizon":         func(m cluster.Mover) bool { _, ok := m.(joint.Ball); return ok },
		"manifold/needle": func(m cluster.Mover) bool { _, ok := m.(joint.Turn); return ok },
	}
}

// TestEveryMovingPartHasItsJointUnderItsName
//
//	tests: Instrument.Joints
//	behaviour: each part has a joint of its kind, drums, cells and inset parts by PartID names
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.every_moving_part_has_its_joint_under_its_name
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryMovingPartHasItsJointUnderItsName(t *testing.T) {
	// Defined by the comment: a needle and a card are a Turn, a tape a
	// Slide, a horizon a Ball, each drum a Roll and each cell a Flap. The
	// full instrument has a counter of three drums, "odo", a board of two
	// cells, "clock", and an inset "manifold" with a needle "needle".
	movers := instrumentJoints(t, instrumentFull(), instrumentBindFull())
	kinds := instrumentKinds()
	if len(movers) != len(kinds) {
		t.Errorf("there are %d joints, want %d", len(movers), len(kinds))
	}
	for name, isKind := range kinds {
		mover, ok := movers[name]
		if !ok {
			t.Errorf("there is no joint named %q", name)
		} else if !isKind(mover) {
			t.Errorf("the joint %q is a %T, which is not its kind", name,
				mover)
		}
	}
}

// TestAFaceAndAReadoutHaveNoJoint
//
//	tests: Instrument.Joints
//	behaviour: an instrument of a face and a readout has no joint and is no error
//	anti-test of: TestEveryMovingPartHasItsJointUnderItsName
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_and_a_readout_have_no_joint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceAndAReadoutHaveNoJoint(t *testing.T) {
	made := instrumentGood()
	made.Needles = nil
	made.Readouts = []cluster.Readout{instrumentReadout("lamps")}
	movers, err := made.Joints(cluster.Bound{})
	if err != nil {
		t.Fatalf("joints: %v", err)
	}
	if len(movers) != 0 {
		t.Errorf("there are %d joints, want none", len(movers))
	}
}

// TestEachNeedleFollowsTheSignalItNames
//
//	tests: Instrument.Joints
//	behaviour: two needles on different signals turn to where each one's own value puts it
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.each_needle_follows_the_signal_it_names
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachNeedleFollowsTheSignalItNames(t *testing.T) {
	// Worked by hand: the scale's value is its angle in degrees. A value
	// of 90 is a quarter turn clockwise from in front, which takes the
	// needle that was made along y to the right, (1, 0, 0). A value of
	// 180 is half a turn, which takes it to (0, -1, 0).
	made := instrumentGood()
	first, second := instrumentNeedle("first"), instrumentNeedle("second")
	first.Scale, first.Signal = instrumentDegreeScale(), "a"
	second.Scale, second.Signal = instrumentDegreeScale(), "b"
	made.Needles = []cluster.Needle{first, second}
	movers := instrumentJoints(t, made, instrumentBind(
		map[string]float64{"a": 90, "b": 180}))
	instrumentSends(t, "first needle", instrumentMover(t, movers,
		"first").At(instrumentWhen), instrumentUp, instrumentRight,
		instrumentPoseWithin)
	instrumentSends(t, "second needle", instrumentMover(t, movers,
		"second").At(instrumentWhen), instrumentUp, instrumentDown,
		instrumentPoseWithin)
}

// TestSwappingTheBindingSwapsWhatTheNeedlesDo
//
//	tests: Instrument.Joints
//	behaviour: with the two signals' values swapped, the two needles' poses swap
//	anti-test of: TestEachNeedleFollowsTheSignalItNames
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.swapping_the_binding_swaps_what_the_needles_do
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSwappingTheBindingSwapsWhatTheNeedlesDo(t *testing.T) {
	// The same needles and scales as the test, with a at 180 and b at 90:
	// the first now half a turn, to (0, -1, 0), and the second a quarter,
	// to (1, 0, 0).
	made := instrumentGood()
	first, second := instrumentNeedle("first"), instrumentNeedle("second")
	first.Scale, first.Signal = instrumentDegreeScale(), "a"
	second.Scale, second.Signal = instrumentDegreeScale(), "b"
	made.Needles = []cluster.Needle{first, second}
	movers := instrumentJoints(t, made, instrumentBind(
		map[string]float64{"a": 180, "b": 90}))
	instrumentSends(t, "first needle", instrumentMover(t, movers,
		"first").At(instrumentWhen), instrumentUp, instrumentDown,
		instrumentPoseWithin)
	instrumentSends(t, "second needle", instrumentMover(t, movers,
		"second").At(instrumentWhen), instrumentUp, instrumentRight,
		instrumentPoseWithin)
}

// TestACardTurnsByItsTurnScale
//
//	tests: Instrument.Joints
//	behaviour: a card on a wrapping scale at a quarter of its Per is turned a quarter, to the right
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_card_turns_by_its_turn_scale
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACardTurnsByItsTurnScale(t *testing.T) {
	// Worked by hand: the Per is 60, so a value of 15 is a quarter of a
	// turn, 360 * 15 / 60 = 90 degrees clockwise, which takes up to the
	// right.
	const quarterOfPer = 15.0 // picked: a quarter of instrumentTapePer
	made := instrumentGood()
	made.Needles = nil
	made.Cards = []cluster.Card{instrumentCard("card")}
	movers := instrumentJoints(t, made, instrumentBind(
		map[string]float64{instrumentHeading: quarterOfPer}))
	instrumentSends(t, "card", instrumentMover(t, movers,
		"card").At(instrumentWhen), instrumentUp, instrumentRight,
		instrumentPoseWithin)
}

// TestACardThreeQuartersRoundTurnsToTheLeft
//
//	tests: Instrument.Joints
//	behaviour: the same card at three quarters of its Per is turned three quarters, to the left
//	anti-test of: TestACardTurnsByItsTurnScale
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_card_three_quarters_round_turns_to_the_left
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACardThreeQuartersRoundTurnsToTheLeft(t *testing.T) {
	// Worked by hand: 360 * 45 / 60 = 270 degrees clockwise, which takes
	// up to the left, (-1, 0, 0).
	const threeQuartersOfPer = 45.0 // picked: three quarters of the Per
	made := instrumentGood()
	made.Needles = nil
	made.Cards = []cluster.Card{instrumentCard("card")}
	movers := instrumentJoints(t, made, instrumentBind(
		map[string]float64{instrumentHeading: threeQuartersOfPer}))
	instrumentSends(t, "card", instrumentMover(t, movers,
		"card").At(instrumentWhen), instrumentUp, instrumentLeft,
		instrumentPoseWithin)
}

// TestATapeSlidesToWhereItsScalePutsTheValue
//
//	tests: Instrument.Joints
//	behaviour: a tape at half its scale has moved up by half its travel, in metres
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_tape_slides_to_where_its_scale_puts_the_value
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeSlidesToWhereItsScalePutsTheValue(t *testing.T) {
	// Worked by hand: the scale is 0 to 100 over 50 millimetres, so 50 is
	// half way, 25 millimetres, which is 0.025 metres up along y.
	const half = 50.0 // picked: half of instrumentTapeMost
	madeUp := maths.Vec{Y: 0.025}
	made := instrumentGood()
	made.Needles = nil
	made.Tapes = []cluster.Tape{instrumentTape("tape")}
	movers := instrumentJoints(t, made, instrumentBind(
		map[string]float64{instrumentFuel: half}))
	instrumentSends(t, "tape", instrumentMover(t, movers,
		"tape").At(instrumentWhen), instrumentOrigin, madeUp,
		instrumentSlideWithin)
}

// TestATapeAtTheBottomOfItsScaleHasNotMoved
//
//	tests: Instrument.Joints
//	behaviour: a tape at the least value of its scale has not moved from where it was made
//	anti-test of: TestATapeSlidesToWhereItsScalePutsTheValue
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_tape_at_the_bottom_of_its_scale_has_not_moved
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATapeAtTheBottomOfItsScaleHasNotMoved(t *testing.T) {
	// Worked by hand: the least value is at a place of nought, so the
	// origin goes to the origin.
	made := instrumentGood()
	made.Needles = nil
	made.Tapes = []cluster.Tape{instrumentTape("tape")}
	movers := instrumentJoints(t, made, instrumentBind(
		map[string]float64{instrumentFuel: 0}))
	instrumentSends(t, "tape", instrumentMover(t, movers,
		"tape").At(instrumentWhen), instrumentOrigin, instrumentOrigin,
		instrumentSlideWithin)
}

// instrumentCounted is an instrument of a face and two counters: "odo",
// two drums of ten faces counting in steps of a half, and "quad", one
// drum of four faces counting in steps of one.
func instrumentCounted() cluster.Instrument {
	made := instrumentGood()
	made.Needles = nil
	odo, quad := instrumentCounter("odo"), instrumentCounter("quad")
	odo.Step, odo.Drums = 0.5, 2
	quad.Signal, quad.Faces, quad.Drums = "laps", 4, 1
	made.Counters = []cluster.Counter{odo, quad}
	return made
}

// TestEachDrumTurnsByItsPlaceAndTheCountersStepAndFaces
//
//	tests: Instrument.Joints
//	behaviour: the drums of a counter show their own digits, by its step and its number of faces
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.each_drum_turns_by_its_place_and_the_counters_step_and_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachDrumTurnsByItsPlaceAndTheCountersStepAndFaces(t *testing.T) {
	// Worked by hand. The odo reads 6.25 in steps of a half, which is
	// 12.5 steps. Drum 0 shows 2, half way to 3: 2.5 faces of a tenth of
	// a turn, 90 degrees, turned about x by minus that, which takes up
	// (0, 1, 0) to (0, cos -90, sin -90) = (0, 0, -1).
	//
	// Drum 1 shows 1, and the drum below is not at its last numeral, so
	// it has not begun to turn: one face, 36 degrees, takes up to
	// (0, cos 36, -sin 36) = (0, 0.8090169943749475, -0.5877852522924731).
	// The quad reads 1 in steps of one, with four faces: one face of a
	// quarter turn, 90 degrees, to (0, 0, -1).
	made := instrumentCounted()
	movers := instrumentJoints(t, made, instrumentBind(map[string]float64{
		instrumentDistance: 6.25, "laps": 1}))
	at := instrumentWhen
	instrumentSends(t, "drum 0", instrumentMover(t, movers,
		"odo/0").At(at), instrumentUp, maths.Vec{Z: -1},
		instrumentPoseWithin)
	instrumentSends(t, "drum 1", instrumentMover(t, movers,
		"odo/1").At(at), instrumentUp, maths.Vec{
		Y: 0.8090169943749475, Z: -0.5877852522924731},
		instrumentPoseWithin)
	instrumentSends(t, "quad's drum", instrumentMover(t, movers,
		"quad/0").At(at), instrumentUp, maths.Vec{Z: -1},
		instrumentPoseWithin)
}

// TestAHigherDrumStandsStillWhileTheLowestTurns
//
//	tests: Instrument.Joints
//	behaviour: at a whole numeral of the lowest drum, the next drum and a drum at nought stand still
//	anti-test of: TestEachDrumTurnsByItsPlaceAndTheCountersStepAndFaces
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_higher_drum_stands_still_while_the_lowest_turns
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHigherDrumStandsStillWhileTheLowestTurns(t *testing.T) {
	// Worked by hand. The odo reads 2.5 in steps of a half, which is 5
	// steps. Drum 0 shows 5 and no more: 5 faces of a tenth of a turn,
	// 180 degrees, takes up to (0, -1, 0). Drum 1 shows 0 and stands
	// still, so up stays up. The quad reads 0: nought faces, no turn.
	made := instrumentCounted()
	movers := instrumentJoints(t, made, instrumentBind(map[string]float64{
		instrumentDistance: 2.5, "laps": 0}))
	at := instrumentWhen
	instrumentSends(t, "drum 0", instrumentMover(t, movers,
		"odo/0").At(at), instrumentUp, instrumentDown, instrumentPoseWithin)
	instrumentSends(t, "drum 1", instrumentMover(t, movers,
		"odo/1").At(at), instrumentUp, instrumentUp, instrumentPoseWithin)
	instrumentSends(t, "quad's drum", instrumentMover(t, movers,
		"quad/0").At(at), instrumentUp, instrumentUp, instrumentPoseWithin)
}

// The times and values of the board tests, picked by the cluster work,
// 2026-12-14.
const (
	// instrumentFlipAt is when the board's signals step. Picked: well
	// after the start.
	instrumentFlipAt = 10 * time.Second
	// instrumentSnap is how long a flap takes to fall. Picked: two
	// seconds, so that a second after the step is half way.
	instrumentSnap = 2 * time.Second
	// instrumentHalfFallen is a second after the step. Picked: half a
	// snap, so the flap is half way down.
	instrumentHalfFallen = instrumentFlipAt + time.Second
	// instrumentBoardFaces is the faces of each cell. Picked: the least
	// there may be, so that a step of two goes right round.
	instrumentBoardFaces = 2
	// instrumentFlipTo and instrumentFlipRound are the values the board's
	// signals step to. Picked: one picks the next face, and two goes
	// right round to the same face as before.
	instrumentFlipTo    = 1.0
	instrumentFlipRound = 2.0
)

// instrumentFlipped is an instrument of a face and a board of two cells
// that read "falls" and "rests", which both step at the flip time, with
// the snap given. The first steps from face 0 to face 1, the second from
// 0 to 2 which with two faces is face 0 again.
func instrumentFlipped(snap time.Duration) (cluster.Instrument, cluster.Bound) {
	made := instrumentGood()
	made.Needles = nil
	board := instrumentBoard("flip")
	board.Signals = []string{"falls", "rests"}
	board.Faces, board.Glyphs, board.Snap = instrumentBoardFaces, "", snap
	made.Boards = []cluster.Board{board}
	return made, cluster.Bound{Signals: map[string]signal.Signal{
		"falls": signal.Ramp{To: instrumentFlipTo, Start: instrumentFlipAt},
		"rests": signal.Ramp{To: instrumentFlipRound, Start: instrumentFlipAt},
	}}
}

// TestEachCellFallsByItsOwnSignalAndTheBoardsSnap
//
//	tests: Instrument.Joints
//	behaviour: half a snap after its face changes a cell is half fallen; a cell that stays is at rest
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.each_cell_falls_by_its_own_signal_and_the_boards_snap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachCellFallsByItsOwnSignalAndTheBoardsSnap(t *testing.T) {
	// Worked by hand: the snap is two seconds and the face of cell 0
	// changes at ten seconds, so at eleven it is half way down, half of
	// 180 degrees, 90, turned about x, which takes up (0, 1, 0) to
	// (0, cos 90, sin 90) = (0, 0, 1). Cell 1 steps to 2 over two faces,
	// the face it had, so it stays at rest.
	made, bound := instrumentFlipped(instrumentSnap)
	movers := instrumentJoints(t, made, bound)
	instrumentSends(t, "cell 0", instrumentMover(t, movers,
		"flip/0").At(instrumentHalfFallen), instrumentUp, instrumentOut,
		instrumentFlapWithin)
	instrumentSends(t, "cell 1", instrumentMover(t, movers,
		"flip/1").At(instrumentHalfFallen), instrumentUp, instrumentUp,
		instrumentFlapWithin)
}

// TestABoardWithNoSnapNeverFalls
//
//	tests: Instrument.Joints
//	behaviour: with a snap of nought, a cell is at rest at the very moment its face changes
//	anti-test of: TestEachCellFallsByItsOwnSignalAndTheBoardsSnap
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_board_with_no_snap_never_falls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABoardWithNoSnapNeverFalls(t *testing.T) {
	// Defined by the flap: with no Snap a flap is always at rest, so up
	// stays up in both cells.
	made, bound := instrumentFlipped(0)
	movers := instrumentJoints(t, made, bound)
	for _, name := range []string{"flip/0", "flip/1"} {
		instrumentSends(t, name, instrumentMover(t, movers,
			name).At(instrumentHalfFallen), instrumentUp, instrumentUp,
			instrumentFlapWithin)
	}
}

// instrumentLevelled is an instrument of a face and a horizon of the
// gain given, reading the attitude "pose" at a pitch.
func instrumentLevelled(gain, pitch float64) (cluster.Instrument,
	cluster.Bound) {
	made := instrumentGood()
	made.Needles = nil
	horizon := instrumentHorizon("ball")
	horizon.PitchGain = gain
	made.Horizons = []cluster.Horizon{horizon}
	return made, cluster.Bound{Attitudes: map[string]signal.AttitudeSignal{
		instrumentPose: signal.Posed{Pitch: signal.Const(pitch)}}}
}

// TestAHorizonTurnsByItsGainAndTheAttitude
//
//	tests: Instrument.Joints
//	behaviour: a gain of a half turns the ball half as far as the pitch, the front facing down
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_horizon_turns_by_its_gain_and_the_attitude
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonTurnsByItsGainAndTheAttitude(t *testing.T) {
	// Worked by hand: a pitch of 60 degrees at a gain of a half turns the
	// ball 30. The front, which faced along z, then faces along
	// (sin 30 sin 0, -sin 30 cos 0, cos 30) = (0, -0.5, 0.8660254037844386).
	const (
		gain  = 0.5  // picked: a half, to see it taken and not its default
		pitch = 60.0 // picked: twice 30 degrees, whose sine and cosine are plain
	)
	made, bound := instrumentLevelled(gain, pitch)
	movers := instrumentJoints(t, made, bound)
	instrumentFaces(t, "ball", instrumentMover(t, movers,
		"ball").At(instrumentWhen), instrumentOut,
		maths.Vec{Y: -0.5, Z: 0.8660254037844386}, instrumentPoseWithin)
}

// TestAHorizonWithNoGainTurnsAsFarAsThePitch
//
//	tests: Instrument.Joints
//	behaviour: a gain of nought is one, so a pitch of 30 faces the ball the same way
//	anti-test of: TestAHorizonTurnsByItsGainAndTheAttitude
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_horizon_with_no_gain_turns_as_far_as_the_pitch
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAHorizonWithNoGainTurnsAsFarAsThePitch(t *testing.T) {
	// Worked by hand: a pitch of 30 at a gain of one is 30 degrees, the
	// same as 60 at a half, so the front faces along (0, -0.5,
	// 0.8660254037844386).
	const pitch = 30.0 // picked: the angle the test of the gain comes to
	made, bound := instrumentLevelled(0, pitch)
	movers := instrumentJoints(t, made, bound)
	instrumentFaces(t, "ball", instrumentMover(t, movers,
		"ball").At(instrumentWhen), instrumentOut,
		maths.Vec{Y: -0.5, Z: 0.8660254037844386}, instrumentPoseWithin)
}

// instrumentUnbound is the full instrument's names, all bound to nought
// but for the changes made.
func instrumentUnbound(edit func(*cluster.Bound)) cluster.Bound {
	bound := instrumentBindFull()
	edit(&bound)
	return bound
}

// TestANameThatIsNotBoundOrIsBoundToNothingIsRefused
//
//	tests: Instrument.Joints
//	behaviour: an unbound or nil signal or attitude is an ErrCluster naming the first, signals first
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_name_that_is_not_bound_or_is_bound_to_nothing_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestANameThatIsNotBoundOrIsBoundToNothingIsRefused(t *testing.T) {
	// The full instrument reads distance, fuel, heading, hours, map,
	// minutes and rpm, and the attitude pose. Each row leaves some of
	// them out or binds them to nil, and says which name must be told:
	// the first of the signals by the alphabet, or if they are all there,
	// the attitude. Each not wanted is a name that comes later, or that
	// is an attitude, and so must not be the one told.
	for _, row := range []struct {
		name      string
		edit      func(*cluster.Bound)
		told      string
		notTold   string
		unlessNil bool
	}{
		{"one signal unbound", func(b *cluster.Bound) {
			delete(b.Signals, instrumentRPM)
		}, instrumentRPM, instrumentPose, false},
		{"one signal bound to nil", func(b *cluster.Bound) {
			b.Signals[instrumentRPM] = nil
		}, instrumentRPM, instrumentPose, false},
		{"the inset's signal unbound", func(b *cluster.Bound) {
			delete(b.Signals, instrumentMap)
		}, instrumentMap, instrumentPose, false},
		{"two signals unbound", func(b *cluster.Bound) {
			delete(b.Signals, instrumentRPM)
			delete(b.Signals, instrumentFuel)
		}, instrumentFuel, instrumentRPM, false},
		{"a signal and the attitude unbound", func(b *cluster.Bound) {
			delete(b.Signals, instrumentMap)
			delete(b.Attitudes, instrumentPose)
		}, instrumentMap, instrumentPose, false},
		{"the attitude unbound", func(b *cluster.Bound) {
			delete(b.Attitudes, instrumentPose)
		}, instrumentPose, instrumentRPM, false},
		{"the attitude bound to nil", func(b *cluster.Bound) {
			b.Attitudes[instrumentPose] = nil
		}, instrumentPose, instrumentRPM, false},
		{"nothing bound", func(b *cluster.Bound) {
			*b = cluster.Bound{}
		}, instrumentDistance, instrumentPose, false},
	} {
		movers, err := instrumentFull().Joints(instrumentUnbound(row.edit))
		instrumentRefused(t, row.name, err)
		if err == nil {
			continue
		}
		if len(movers) != 0 {
			t.Errorf("%s: %d joints came with the error", row.name,
				len(movers))
		}
		if !strings.Contains(err.Error(), row.told) {
			t.Errorf("%s: error %q does not name %q", row.name, err, row.told)
		}
		if strings.Contains(err.Error(), row.notTold) {
			t.Errorf("%s: error %q names %q, which is not the first", row.name,
				err, row.notTold)
		}
	}
}

// TestEveryNameBoundGivesJointsWhateverElseIsBound
//
//	tests: Instrument.Joints
//	behaviour: every name read bound, with others beside them that nothing reads, is no error
//	anti-test of: TestANameThatIsNotBoundOrIsBoundToNothingIsRefused
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.every_name_bound_gives_joints_whatever_else_is_bound
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryNameBoundGivesJointsWhateverElseIsBound(t *testing.T) {
	bound := instrumentBindFull()
	bound.Signals["unread"] = signal.Const(0)
	bound.Attitudes["unread"] = signal.Posed{}
	movers, err := instrumentFull().Joints(bound)
	instrumentAccepted(t, "everything bound", err)
	if len(movers) != len(instrumentKinds()) {
		t.Errorf("there are %d joints, want %d", len(movers),
			len(instrumentKinds()))
	}
}

// TestAnInstrumentThatDoesNotValidateHasNoJoints
//
//	tests: Instrument.Joints
//	behaviour: an instrument with no name is an ErrCluster even with everything bound
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_that_does_not_validate_has_no_joints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatDoesNotValidateHasNoJoints(t *testing.T) {
	made := instrumentFull()
	made.Name = ""
	movers, err := made.Joints(instrumentBindFull())
	instrumentRefused(t, "an instrument with no name", err)
	if len(movers) != 0 {
		t.Errorf("%d joints came with the error", len(movers))
	}
}

// TestAnInstrumentThatValidatesHasItsJoints
//
//	tests: Instrument.Joints
//	behaviour: the same instrument with its name has a joint for each moving part
//	anti-test of: TestAnInstrumentThatDoesNotValidateHasNoJoints
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_that_validates_has_its_joints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatValidatesHasItsJoints(t *testing.T) {
	movers := instrumentJoints(t, instrumentFull(), instrumentBindFull())
	if len(movers) != len(instrumentKinds()) {
		t.Errorf("there are %d joints, want %d", len(movers),
			len(instrumentKinds()))
	}
}

// instrumentSquares is an outliner for the tests: whatever words it is
// asked for, it gives one closed loop, a square as tall as the height
// asked, with its corner at the origin, so that its width is its height.
type instrumentSquares struct{}

// Outline is one square loop, the same for any words and font.
func (instrumentSquares) Outline(_, _ string, height float64) (
	[][]artwork.Point, error) {
	return [][]artwork.Point{{
		{X: 0, Y: 0}, {X: height, Y: 0}, {X: height, Y: height},
		{X: 0, Y: height},
	}}, nil
}

// errInstrumentOutliner is what the failing outliner says.
var errInstrumentOutliner = errors.New("the outliner has no such letters")

// instrumentFailing is an outliner that cannot letter anything.
type instrumentFailing struct{}

// Outline is always an error.
func (instrumentFailing) Outline(_, _ string, _ float64) (
	[][]artwork.Point, error) {
	return nil, errInstrumentOutliner
}

// The places of the printed fixture, each picked by the cluster work,
// 2026-12-14. Each is different, so that a place taken from the wrong
// part cannot be mistaken.
var (
	instrumentScaledAt = artwork.Point{X: 1, Y: 2}
	instrumentWordedAt = artwork.Point{X: 3, Y: 4}
	instrumentCardAt   = artwork.Point{X: 5, Y: 6}
	instrumentCardAtB  = artwork.Point{X: 7, Y: 8}
	// instrumentCardFaceAt is a place on a card's face, which is not
	// read. Picked: unlike every other place.
	instrumentCardFaceAt = artwork.Point{X: 9, Y: 9}
	instrumentInnerFace  = artwork.Point{X: 1, Y: 1}
	instrumentInnerCard  = artwork.Point{X: 2, Y: 3}
)

// instrumentPrinted is an instrument with something printed in every
// way. Its artwork, in order, is: a face at (1, 2) with a scale of five
// ticks, a band and two words; a face at (3, 4) of one word; a card "c1"
// at (5, 6) with five numbered ticks; a card "c2" at (7, 8) with one
// word; and the inset "manifold" at (10, 20), with a face at (1, 1) of
// five ticks and a card "dial" at (2, 3) with one word.
func instrumentPrinted() cluster.Instrument {
	scaled := cluster.Face{At: instrumentScaledAt,
		Scale: instrumentBandedScale(), Dial: instrumentDial(),
		Words: []cluster.Word{instrumentWord("a"), instrumentWord("b")}}
	first := instrumentCard("c1")
	first.At = instrumentCardAt
	first.Face = cluster.Face{At: instrumentCardFaceAt,
		Scale: instrumentDialScale(), Dial: instrumentNumeralDial()}
	second := instrumentCard("c2")
	second.At = instrumentCardAtB
	second.Face = instrumentWordsFace(artwork.Point{}, instrumentWord("d"))
	inset := instrumentInset("manifold")
	inset.Of.Needles = nil
	inset.Of.Faces = []cluster.Face{{At: instrumentInnerFace,
		Scale: instrumentDialScale(), Dial: instrumentDial()}}
	dial := instrumentCard("dial")
	dial.At = instrumentInnerCard
	dial.Face = instrumentWordsFace(artwork.Point{}, instrumentWord("e"))
	inset.Of.Cards = []cluster.Card{dial}
	return cluster.Instrument{
		Name: "printed", Scheme: instrumentScheme(), Case: instrumentRound(),
		Faces: []cluster.Face{scaled,
			instrumentWordsFace(instrumentWordedAt, instrumentWord("c"))},
		Cards:  []cluster.Card{first, second},
		Insets: []cluster.Inset{inset},
	}
}

// instrumentSizes is how many marks there are in each group of printed
// artwork.
func instrumentSizes(laid cluster.Laid) []int {
	sizes := make([]int, len(laid.Printed))
	for i, group := range laid.Printed {
		sizes[i] = len(group.Marks)
	}
	return sizes
}

// instrumentRoles is the role of each group of printed artwork.
func instrumentRoles(laid cluster.Laid) []string {
	roles := make([]string, len(laid.Printed))
	for i, group := range laid.Printed {
		roles[i] = group.Role
	}
	return roles
}

// TestArtworkLaysFacesThenCardsThenInsetsInOrder
//
//	tests: Instrument.Artwork
//	behaviour: faces, then cards' faces, then an inset's, each with its part and place and groups
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.artwork_lays_faces_then_cards_then_insets_in_order
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestArtworkLaysFacesThenCardsThenInsetsInOrder(t *testing.T) {
	// Counted by hand from the fixture. A scale of 0 to 4 in major steps
	// of one with one minor part has major ticks at 0, 1, 2, 3 and 4 and
	// no minor ticks, so five lines. With numerals each major tick has an
	// outline after its line, so ten marks.
	//
	// The first face has the five-line group, then its one band, an arc,
	// then two words, one outline each: [5 1 1 1], in the roles ink,
	// danger, ink, ink. The second face is one word, [1]. The cards: c1 is
	// ten marks [10] and c2 one word [1].
	//
	// The inset's face is five lines [5] at its place (1, 1) moved by the
	// inset's (10, 20), which is (11, 21), and its card "dial" is at (2, 3)
	// moved to (12, 23) and is named by PartID, "manifold/dial". The cards'
	// places are their own, (5, 6) and (7, 8), and not the places of the
	// faces on them.
	laid, err := instrumentPrinted().Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	want := []struct {
		part  string
		at    artwork.Point
		sizes []int
	}{
		{"", artwork.Point{X: 1, Y: 2}, []int{5, 1, 1, 1}},
		{"", artwork.Point{X: 3, Y: 4}, []int{1}},
		{"c1", artwork.Point{X: 5, Y: 6}, []int{10}},
		{"c2", artwork.Point{X: 7, Y: 8}, []int{1}},
		{"", artwork.Point{X: 11, Y: 21}, []int{5}},
		{"manifold/dial", artwork.Point{X: 12, Y: 23}, []int{1}},
	}
	if len(laid) != len(want) {
		t.Fatalf("there are %d laid, want %d", len(laid), len(want))
	}
	for i, row := range want {
		if laid[i].Part != row.part {
			t.Errorf("laid %d is part %q, want %q", i, laid[i].Part, row.part)
		}
		if laid[i].At != row.at {
			t.Errorf("laid %d is at %v, want %v", i, laid[i].At, row.at)
		}
		if got := instrumentSizes(laid[i]); !slices.Equal(got, row.sizes) {
			t.Errorf("laid %d has groups of %v marks, want %v", i, got,
				row.sizes)
		}
	}
	wantRoles := []string{cluster.RoleInk, cluster.RoleDanger,
		cluster.RoleInk, cluster.RoleInk}
	if got := instrumentRoles(laid[0]); !slices.Equal(got, wantRoles) {
		t.Errorf("the first face's groups are in %v, want %v", got, wantRoles)
	}
	first := laid[0].Printed
	if first[0].Marks[0].Kind != artwork.Line ||
		first[1].Marks[0].Kind != artwork.Arc ||
		first[2].Marks[0].Kind != artwork.Outline {
		t.Errorf("the first face's marks are a %v, a %v and a %v, want a "+
			"line, an arc and an outline", first[0].Marks[0].Kind,
			first[1].Marks[0].Kind, first[2].Marks[0].Kind)
	}
	card := laid[2].Printed[0].Marks
	if card[0].Kind != artwork.Line || card[1].Kind != artwork.Outline {
		t.Errorf("the card's first marks are a %v and a %v, want a line "+
			"and then its numeral", card[0].Kind, card[1].Kind)
	}
}

// TestArtworkOfAnInstrumentWithNothingPrintedIsEmpty
//
//	tests: Instrument.Artwork
//	behaviour: needles and readouts alone are no artwork and no error
//	anti-test of: TestArtworkLaysFacesThenCardsThenInsetsInOrder
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.artwork_of_an_instrument_with_nothing_printed_is_empty
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestArtworkOfAnInstrumentWithNothingPrintedIsEmpty(t *testing.T) {
	made := instrumentGood()
	made.Faces = nil
	made.Readouts = []cluster.Readout{instrumentReadout("lamps")}
	laid, err := made.Artwork(instrumentSquares{})
	instrumentAccepted(t, "an instrument with nothing printed", err)
	if len(laid) != 0 {
		t.Errorf("there are %d laid, want none", len(laid))
	}
}

// TestAGroupIsInTheRoleItsFaceBandOrWordAsksFor
//
//	tests: Instrument.Artwork
//	behaviour: ticks are in the face's ink, a band in its own role, a word in its own role
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_group_is_in_the_role_its_face_band_or_word_asks_for
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGroupIsInTheRoleItsFaceBandOrWordAsksFor(t *testing.T) {
	// Defined by the comment: the ticks are in the face's Ink, each band
	// in its own role and each word in its own role, in that order.
	made := instrumentGood()
	made.Faces = []cluster.Face{{Ink: cluster.RoleCaution,
		Scale: instrumentBandedScale(), Dial: instrumentDial(),
		Words: []cluster.Word{instrumentWord("rpm")}}}
	made.Faces[0].Words[0].Role = cluster.RoleNormal
	laid, err := made.Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	want := []string{cluster.RoleCaution, cluster.RoleDanger,
		cluster.RoleNormal}
	if got := instrumentRoles(laid[0]); !slices.Equal(got, want) {
		t.Errorf("the groups are in %v, want %v", got, want)
	}
}

// TestAnEmptyRoleOfAFaceOrWordIsTheInkRole
//
//	tests: Instrument.Artwork
//	behaviour: a face with no ink and a word with no role are printed in the ink role
//	anti-test of: TestAGroupIsInTheRoleItsFaceBandOrWordAsksFor
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_empty_role_of_a_face_or_word_is_the_ink_role
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEmptyRoleOfAFaceOrWordIsTheInkRole(t *testing.T) {
	// Defined by the comments: an empty ink or role is the ink role. The
	// band keeps its own role, danger.
	made := instrumentGood()
	made.Faces = []cluster.Face{{Scale: instrumentBandedScale(),
		Dial: instrumentDial(), Words: []cluster.Word{instrumentWord("rpm")}}}
	laid, err := made.Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	want := []string{cluster.RoleInk, cluster.RoleDanger, cluster.RoleInk}
	if got := instrumentRoles(laid[0]); !slices.Equal(got, want) {
		t.Errorf("the groups are in %v, want %v", got, want)
	}
}

// TestAFaceOfWordsAloneHasOneGroupForEachWord
//
//	tests: Instrument.Artwork
//	behaviour: a face with no scale has no scale group, only one outline group for each word
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_of_words_alone_has_one_group_for_each_word
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceOfWordsAloneHasOneGroupForEachWord(t *testing.T) {
	// Counted by hand: two words, so two groups, one outline mark each.
	made := instrumentGood()
	made.Faces = []cluster.Face{instrumentWordsFace(artwork.Point{},
		instrumentWord("a"), instrumentWord("b"))}
	laid, err := made.Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	if got := instrumentSizes(laid[0]); !slices.Equal(got, []int{1, 1}) {
		t.Fatalf("the groups have %v marks, want [1 1]", got)
	}
	for i, group := range laid[0].Printed {
		if group.Marks[0].Kind != artwork.Outline {
			t.Errorf("group %d is a %v, want an outline", i,
				group.Marks[0].Kind)
		}
	}
}

// TestAFaceOfScaleAloneHasNoGroupForWords
//
//	tests: Instrument.Artwork
//	behaviour: a face with a scale and no words has the scale's groups and no outline
//	anti-test of: TestAFaceOfWordsAloneHasOneGroupForEachWord
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_of_scale_alone_has_no_group_for_words
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceOfScaleAloneHasNoGroupForWords(t *testing.T) {
	// Counted by hand: five ticks as lines, and one band as an arc: two
	// groups, [5 1].
	made := instrumentGood()
	made.Faces = []cluster.Face{{Scale: instrumentBandedScale(),
		Dial: instrumentDial()}}
	laid, err := made.Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	if got := instrumentSizes(laid[0]); !slices.Equal(got, []int{5, 1}) {
		t.Fatalf("the groups have %v marks, want [5 1]", got)
	}
	for _, group := range laid[0].Printed {
		for _, mark := range group.Marks {
			if mark.Kind == artwork.Outline {
				t.Errorf("a face with no words has an outline mark")
			}
		}
	}
}

// instrumentAnchored is the first point of the first loop of one word
// printed with an anchor, on a face of its own at the origin.
func instrumentAnchored(t *testing.T, anchor artwork.Anchor) artwork.Point {
	t.Helper()
	made := instrumentGood()
	word := instrumentWord("rpm")
	word.Anchor = anchor
	made.Faces = []cluster.Face{instrumentWordsFace(artwork.Point{}, word)}
	laid, err := made.Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	return laid[0].Printed[0].Marks[0].Loops[0][0]
}

// TestAWordStartsWhereItIsSetWhenAnchoredAtItsStart
//
//	tests: Instrument.Artwork
//	behaviour: a word anchored at its start begins at its own place, as tall as it was asked
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_word_starts_where_it_is_set_when_anchored_at_its_start
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordStartsWhereItIsSetWhenAnchoredAtItsStart(t *testing.T) {
	// Worked by hand: the square is 4 across and 4 up from its corner at
	// the origin, and it is moved so that its left end, x of nought, is at
	// the word's place, (10, 20): its corner is at (10, 20) and its far
	// corner (14, 24).
	made := instrumentGood()
	word := instrumentWord("rpm")
	made.Faces = []cluster.Face{instrumentWordsFace(artwork.Point{}, word)}
	laid, err := made.Artwork(instrumentSquares{})
	if err != nil {
		t.Fatalf("artwork: %v", err)
	}
	loop := laid[0].Printed[0].Marks[0].Loops[0]
	if loop[0] != (artwork.Point{X: 10, Y: 20}) ||
		loop[2] != (artwork.Point{X: 14, Y: 24}) {
		t.Errorf("the loop runs %v to %v, want (10, 20) to (14, 24)", loop[0],
			loop[2])
	}
}

// TestAWordMovesLeftByHalfOrAllItsWidthWhenAnchoredAtItsMiddleOrEnd
//
//	tests: Instrument.Artwork
//	behaviour: a word anchored in the middle or at its end stands left of its place by half or all its width
//	anti-test of: TestAWordStartsWhereItIsSetWhenAnchoredAtItsStart
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_word_moves_left_by_half_or_all_its_width_when_anchored_at_its_middle_or_end
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordMovesLeftByHalfOrAllItsWidthWhenAnchoredAtItsMiddleOrEnd(
	t *testing.T) {
	// Worked by hand: the word is 4 wide, so its middle is 2 from its
	// start and its end 4. Set at (10, 20), the start is at 8 with the
	// middle anchored and at 6 with the end anchored.
	if got, want := instrumentAnchored(t, artwork.Middle),
		(artwork.Point{X: 10 - instrumentHalfWord, Y: 20}); got != want {
		t.Errorf("anchored at the middle the word starts at %v, want %v",
			got, want)
	}
	if got, want := instrumentAnchored(t, artwork.End),
		(artwork.Point{X: 10 - 2*instrumentHalfWord, Y: 20}); got != want {
		t.Errorf("anchored at the end the word starts at %v, want %v", got,
			want)
	}
}

// instrumentArtRow is one fault of the printed instrument that Artwork
// refuses, the nearest instrument that it does not, and what the error
// must wrap besides ErrCluster. A nil outliner is the squares.
type instrumentArtRow struct {
	name      string
	bad, good func(*cluster.Instrument)
	outliner  artwork.Outliner
	inner     error
}

// instrumentArtRows are the faults Artwork refuses.
func instrumentArtRows() []instrumentArtRow {
	return []instrumentArtRow{
		{name: "an instrument that does not validate",
			bad:  func(made *cluster.Instrument) { made.Name = "" },
			good: func(made *cluster.Instrument) { made.Name = "printed" }},
		{name: "a face's dial with no radius",
			bad: func(made *cluster.Instrument) {
				made.Faces[0].Dial.Radius = 0
			},
			good: func(made *cluster.Instrument) {
				made.Faces[0].Dial.Radius = instrumentRing
			},
			inner: scale.ErrScale},
		{name: "a card's face's dial with no radius",
			bad: func(made *cluster.Instrument) {
				made.Cards[0].Face.Dial.Radius = 0
			},
			good: func(made *cluster.Instrument) {
				made.Cards[0].Face.Dial.Radius = instrumentRing
			},
			inner: scale.ErrScale},
		{name: "an inset's face's dial with no radius",
			bad: func(made *cluster.Instrument) {
				made.Insets[0].Of.Faces[0].Dial.Radius = 0
			},
			good: func(made *cluster.Instrument) {
				made.Insets[0].Of.Faces[0].Dial.Radius = instrumentRing
			},
			inner: scale.ErrScale},
		{name: "an outliner that fails on a word",
			bad: instrumentNoChange, good: instrumentNoChange,
			outliner: instrumentFailing{}, inner: artwork.ErrArtwork},
		{name: "an outliner that fails on a numeral",
			bad:      func(made *cluster.Instrument) { made.Faces = nil },
			good:     func(made *cluster.Instrument) { made.Faces = nil },
			outliner: instrumentFailing{}, inner: scale.ErrScale},
	}
}

// TestAnInstrumentThatCannotBePrintedIsAnErrClusterWrappingTheCause
//
//	tests: Instrument.Artwork
//	behaviour: a bad instrument, dial, or outliner is an ErrCluster wrapping the scale's or word's error
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_that_cannot_be_printed_is_an_err_cluster_wrapping_the_cause
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatCannotBePrintedIsAnErrClusterWrappingTheCause(
	t *testing.T) {
	for _, row := range instrumentArtRows() {
		made := instrumentPrinted()
		row.bad(&made)
		var by artwork.Outliner = instrumentSquares{}
		if row.outliner != nil {
			by = row.outliner
		}
		_, err := made.Artwork(by)
		instrumentRefused(t, row.name, err)
		if err != nil && row.inner != nil && !errors.Is(err, row.inner) {
			t.Errorf("%s: error %v does not wrap %v", row.name, err, row.inner)
		}
	}
}

// TestAnInstrumentThatCanBePrintedIsPrinted
//
//	tests: Instrument.Artwork
//	behaviour: the same instrument with its name, radius or outliner mended is printed without error
//	anti-test of: TestAnInstrumentThatCannotBePrintedIsAnErrClusterWrappingTheCause
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.an_instrument_that_can_be_printed_is_printed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnInstrumentThatCanBePrintedIsPrinted(t *testing.T) {
	for _, row := range instrumentArtRows() {
		made := instrumentPrinted()
		row.good(&made)
		_, err := made.Artwork(instrumentSquares{})
		instrumentAccepted(t, row.name, err)
	}
}

// TestAWordNeedsAnOutlinerToBeLettered
//
//	tests: Instrument.Artwork
//	behaviour: an instrument with a word and no outliner is an ErrCluster wrapping ErrArtwork
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_word_needs_an_outliner_to_be_lettered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWordNeedsAnOutlinerToBeLettered(t *testing.T) {
	made := instrumentGood()
	made.Faces = []cluster.Face{instrumentWordsFace(artwork.Point{},
		instrumentWord("rpm"))}
	_, err := made.Artwork(nil)
	instrumentRefused(t, "a word with no outliner", err)
	if err != nil && !errors.Is(err, artwork.ErrArtwork) {
		t.Errorf("error %v does not wrap ErrArtwork", err)
	}
}

// TestNothingLetteredNeedsNoOutliner
//
//	tests: Instrument.Artwork
//	behaviour: a face of ticks with no numerals or words is printed with no outliner
//	anti-test of: TestAWordNeedsAnOutlinerToBeLettered
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.nothing_lettered_needs_no_outliner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNothingLetteredNeedsNoOutliner(t *testing.T) {
	laid, err := instrumentGood().Artwork(nil)
	instrumentAccepted(t, "a face with no lettering", err)
	if len(laid) != 1 {
		t.Errorf("there are %d laid, want 1", len(laid))
	}
}

// TestAFaceWithNoScaleDoesNotReadItsDial
//
//	tests: Instrument.Artwork
//	behaviour: a face of words with a dial that could not be drawn is printed all the same
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_with_no_scale_does_not_read_its_dial
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceWithNoScaleDoesNotReadItsDial(t *testing.T) {
	// Defined by the Face comment: with no scale its dial is not read, so
	// a radius that is not a number does no harm.
	made := instrumentGood()
	face := instrumentWordsFace(artwork.Point{}, instrumentWord("rpm"))
	face.Dial = scale.Dial{Radius: math.NaN()}
	made.Faces = []cluster.Face{face}
	laid, err := made.Artwork(instrumentSquares{})
	instrumentAccepted(t, "a face with no scale and a dial of no use", err)
	if len(laid) != 1 || len(laid[0].Printed) != 1 {
		t.Errorf("the face is not printed as one group of words")
	}
}

// TestAFaceWithAScaleReadsItsDial
//
//	tests: Instrument.Artwork
//	behaviour: the same dial on a face with a scale is an ErrCluster wrapping ErrScale
//	anti-test of: TestAFaceWithNoScaleDoesNotReadItsDial
//	added: 2026-12-14
//
//	ft:id=cluster.instrument.a_face_with_a_scale_reads_its_dial
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAFaceWithAScaleReadsItsDial(t *testing.T) {
	made := instrumentGood()
	made.Faces[0].Dial = scale.Dial{Radius: math.NaN()}
	_, err := made.Artwork(instrumentSquares{})
	instrumentRefused(t, "a face with a scale and a dial of no use", err)
	if err != nil && !errors.Is(err, scale.ErrScale) {
		t.Errorf("error %v does not wrap ErrScale", err)
	}
}
