// Package joint is the joints a gauge moves by. Where an engine's
// joints turn for ever at the rate of a clock, a gauge's joints follow
// a signal: a needle stands where its scale puts the value it reads.
//
// Each joint gives the pose of its part at a time, in the frame it is
// installed in, as the joints of package assembly do, so a gadget can
// carry either kind. The frame is a gauge's own: the face lies in the
// plane of x and y, x to the right and y up, and z comes out of the
// face toward whoever reads it. Poses are in metres and scales are in
// millimetres or degrees; a joint converts.
//
// A pose comes from the time asked and nothing else.
package joint

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/scrith/maths"
)

// ErrJoint is a joint that cannot be posed: no signal to follow, a
// scale that cannot be read, a drum with no faces. The error says
// which.
var ErrJoint = errors.New("joint")

// Turn is a part turning about z to where a scale puts a value: a
// needle, a clock's hand, a compass card. The part is made pointing
// straight up, along y; at a scale angle it has turned that many
// degrees clockwise, seen from in front. A wrapping scale turns it
// round and round.
type Turn struct {
	Scale scale.Scale
	Of    signal.Signal
}

// Validate is nil when there is a signal and the scale validates. An
// error wraps ErrJoint and, for a scale, the scale's own error.
func (turn Turn) Validate() error {
	return followsScale("turn", turn.Of, turn.Scale)
}

// Angle is how far the part has turned at a time, in degrees clockwise
// from straight up: where the scale puts the signal's value. A wrapping
// scale's angle is not brought back below a full turn. A turn with no
// signal is at nought.
func (turn Turn) Angle(t time.Duration) float64 {
	if turn.Of == nil {
		return 0
	}
	return turn.Scale.At(turn.Of.At(t))
}

// At is the part's pose at a time: turned by Angle about z, clockwise
// seen from in front, and not moved. A turn that does not validate
// stays as made.
func (turn Turn) At(t time.Duration) maths.Subspace {
	if turn.Validate() != nil {
		return maths.Local()
	}
	clockwise := -turn.Angle(t) * maths.Degree
	return maths.NewSubspace(maths.Vec{},
		maths.Rotation(maths.ZAxis, clockwise), 1)
}

// Slide is a part moving along y to where a scale puts a value: a
// tape, a ribbon, the level in a sight glass. The scale's places are
// millimetres; the part has moved that far up from where it was made.
type Slide struct {
	Scale scale.Scale
	Of    signal.Signal
}

// Validate is nil when there is a signal and the scale validates and
// does not wrap. An error wraps ErrJoint and, for a scale, the scale's
// own error.
func (slide Slide) Validate() error {
	if err := followsScale("slide", slide.Of, slide.Scale); err != nil {
		return err
	}
	if slide.Scale.Per != 0 {
		return fmt.Errorf("%w: slide scale wraps, with Per %v, and a "+
			"slide cannot go round", ErrJoint, slide.Scale.Per)
	}
	return nil
}

// Travel is how far the part has moved at a time, in millimetres:
// where the scale puts the signal's value. A slide with no signal is at
// nought.
func (slide Slide) Travel(t time.Duration) float64 {
	if slide.Of == nil {
		return 0
	}
	return slide.Scale.At(slide.Of.At(t))
}

// At is the part's pose at a time: moved Travel along y, in metres,
// and not turned. A slide that does not validate stays as made.
func (slide Slide) At(t time.Duration) maths.Subspace {
	if slide.Validate() != nil {
		return maths.Local()
	}
	up := maths.V(0, slide.Travel(t)/millimetresPerMetre, 0)
	return maths.NewSubspace(up, maths.Identity, 1)
}

// Roll is one drum of a counter, as an odometer has: a drum with its
// numerals round it, turning about x so the next numeral comes up from
// below as the value grows.
//
// Step is the value of one numeral of the lowest drum, and Place is
// which drum this is, nought being the lowest. The lowest drum turns
// evenly with the value.
//
// A higher drum stands still on its numeral
// and turns to the next only while the drum below it goes from its
// last numeral round to its first, in step with it. With Faces other
// than ten the numerals are counted in that base, so a higher drum
// turns when the one below is at its last numeral, Faces less one.
type Roll struct {
	Of    signal.Signal
	Step  float64
	Place int
	Faces int // numerals round the drum; nought is ten
}

// Validate is nil when there is a signal, Step is finite and above
// nought, Place is not below nought and Faces is nought or at least
// two. An error wraps ErrJoint.
func (roll Roll) Validate() error {
	switch {
	case roll.Of == nil:
		return fmt.Errorf("%w: roll has no signal to follow", ErrJoint)
	case math.IsNaN(roll.Step) || math.IsInf(roll.Step, 0) ||
		roll.Step <= 0:
		return fmt.Errorf("%w: roll Step %v is not finite and above "+
			"nought", ErrJoint, roll.Step)
	case roll.Place < 0:
		return fmt.Errorf("%w: roll Place %d is below nought", ErrJoint,
			roll.Place)
	case roll.Faces != 0 && roll.Faces < leastFaces:
		return fmt.Errorf("%w: roll Faces %d is not nought or "+
			"at least %d", ErrJoint, roll.Faces, leastFaces)
	}
	return nil
}

// Shows is which numeral the drum is showing at a time, and how far it
// has turned toward the next, from nought up to one.
//
// With ten faces and the value in steps called x: the lowest drum shows
// the whole part of x, less whole tens, and is turned by x's part after
// the point. A higher drum shows its own digit of x, and is turned by how
// far the drum below is past its last numeral, which is nought until
// then. A roll that does not validate shows nought turned nought.
func (roll Roll) Shows(t time.Duration) (numeral int, toward float64) {
	if roll.Validate() != nil {
		return 0, 0
	}
	steps := roll.Of.At(t) / roll.Step
	if math.IsNaN(steps) || math.IsInf(steps, 0) {
		return 0, 0
	}
	base := float64(roll.faces())
	last := base - 1
	whole := math.Floor(steps)
	digit := floorMod(whole, base)
	toward = steps - whole
	for place := 0; place < roll.Place; place++ {
		below := digit
		whole = math.Floor(whole / base)
		digit = floorMod(whole, base)
		if below != last {
			toward = 0
		}
		// Past the last digit of a number the digits no longer change:
		// nought for a number of nought, the last numeral for
		// minus one.
		if place+1 < roll.Place && whole == 0 {
			return 0, 0
		}
		if place+1 < roll.Place && whole == -1 {
			return int(last), toward
		}
	}
	return int(digit), toward
}

// faces is the numerals round the drum, with nought read as ten.
func (roll Roll) faces() int {
	if roll.Faces == 0 {
		return tenFaces
	}
	return roll.Faces
}

// floorMod is a number less whole multiples of the base, as a number
// from nought up to, and not including, the base, even for a number
// below nought.
func floorMod(number, base float64) float64 {
	rest := math.Mod(number, base)
	if rest < 0 {
		rest += base
	}
	return rest
}

// At is the drum's pose at a time: turned about x by one face's share
// of a turn for each numeral shown and part numeral turned, so that
// the numeral shown faces out of the face, along z, and the next comes
// up from below. The drum is made with each numeral a face below the
// last, so the turn is by minus that many faces, right-handed about x.
// A roll that does not validate stays as made.
func (roll Roll) At(t time.Duration) maths.Subspace {
	if roll.Validate() != nil {
		return maths.Local()
	}
	numeral, toward := roll.Shows(t)
	faces := (float64(numeral) + toward) * fullTurn / float64(roll.faces())
	return maths.NewSubspace(maths.Vec{},
		maths.Rotation(maths.XAxis, -faces*maths.Degree), 1)
}

// Ball is an attitude indicator's ball, or a horizon's card: it stays
// level with the world while the craft, and the gauge with it, moves
// round it.
//
// With the nose up, the ball turns about x so that the point of it
// facing out of the face moves down. With the right side down, the
// ball turns about z, anticlockwise seen from in front. Pitch is
// applied to the ball first and roll after. PitchGain is how many
// degrees the ball turns for a degree of pitch.
//
// Heading, angle of attack and sideslip are not used.
type Ball struct {
	Of        signal.AttitudeSignal
	PitchGain float64 // nought is one
}

// Validate is nil when there is an attitude to follow and PitchGain is
// finite and not below nought. An error wraps ErrJoint.
func (ball Ball) Validate() error {
	if ball.Of == nil {
		return fmt.Errorf("%w: ball has no attitude to follow",
			ErrJoint)
	}
	if math.IsNaN(ball.PitchGain) || math.IsInf(ball.PitchGain, 0) ||
		ball.PitchGain < 0 {
		return fmt.Errorf("%w: ball PitchGain %v is not finite and "+
			"not below nought", ErrJoint, ball.PitchGain)
	}
	return nil
}

// At is the ball's pose at a time, turned and not moved. At a pitch p
// and a roll r, after the gain, the point of the ball that faced along
// z faces along (sin p sin r, -sin p cos r, cos p). A ball that does
// not validate stays as made.
func (ball Ball) At(t time.Duration) maths.Subspace {
	if ball.Validate() != nil {
		return maths.Local()
	}
	gain := ball.PitchGain
	if gain == 0 {
		gain = 1
	}
	attitude := ball.Of.At(t)
	pitch := maths.Rotation(maths.XAxis, attitude.Pitch*gain*maths.Degree)
	roll := maths.Rotation(maths.ZAxis, attitude.Roll*maths.Degree)
	return maths.NewSubspace(maths.Vec{}, roll.Then(pitch), 1)
}

// Flap is one cell of a split-flap board or a flip clock: a stack of
// faces, of which one shows, and a flap that falls to show the next.
// The signal's whole part, less whole stacks, is the face that shows.
// When that changes, the flap takes Snap to fall. A value below nought
// shows the face its whole part toward minus infinity picks, so a face
// is never below nought.
type Flap struct {
	Of    signal.Signal
	Faces int
	Snap  time.Duration
}

// Validate is nil when there is a signal, there are at least two faces
// and Snap is not below nought. An error wraps ErrJoint.
func (flap Flap) Validate() error {
	switch {
	case flap.Of == nil:
		return fmt.Errorf("%w: flap has no signal to follow", ErrJoint)
	case flap.Faces < leastFaces:
		return fmt.Errorf("%w: flap Faces %d is below %d", ErrJoint,
			flap.Faces, leastFaces)
	case flap.Snap < 0:
		return fmt.Errorf("%w: flap Snap %v is below nought", ErrJoint,
			flap.Snap)
	}
	return nil
}

// Fall is where a flap is at a time: the face that showed before it
// began to fall, the face it is falling to show, and how far it has
// fallen, from nought up to one. A flap at rest has the same face for
// both and has fallen nought. A flap never has fallen the whole one: at
// the end of its fall it is at rest on its next face.
type Fall struct {
	Showing, Next int
	Share         float64
}

// State is where the flap is at a time. It compares the face the signal
// picks at the time with the one it picked Snap earlier.
//
// When they are the same, the flap is at rest on that face. When they
// differ, the flap is falling from the earlier face to the later: the
// moment the face changed is found by halving the time between, twenty
// times, and the share fallen is the time since that moment over Snap.
//
// With no Snap a flap is always at rest. A flap that does not validate
// is at rest on face nought.
func (flap Flap) State(t time.Duration) Fall {
	if flap.Validate() != nil {
		return Fall{}
	}
	now := flap.faceAt(t)
	if flap.Snap == 0 {
		return Fall{Showing: now, Next: now}
	}
	before := flap.faceAt(t - flap.Snap)
	if before == now {
		return Fall{Showing: now, Next: now}
	}
	// The face is the earlier one at low and differs at high. Halving keeps
	// that so, until high is within Snap over 2 to the 20 of the change.
	low, high := t-flap.Snap, t
	for range halvings {
		middle := low + (high-low)/halve
		if flap.faceAt(middle) == before {
			low = middle
		} else {
			high = middle
		}
	}
	share := float64(t-high) / float64(flap.Snap)
	return Fall{Showing: before, Next: now, Share: share}
}

// faceAt is the face the signal picks at a time: the whole part of its
// value toward minus infinity, less whole stacks. A value that is no
// number or is infinite picks face nought.
func (flap Flap) faceAt(t time.Duration) int {
	value := flap.Of.At(t)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return int(floorMod(math.Floor(value), float64(flap.Faces)))
}

// At is the falling flap's pose at a time: turned about x by its share
// of half a turn, so that at rest it stands up, facing out along z,
// and when fallen it hangs down. The turn is right-handed about x, with
// the hinge at the origin, so a falling flap's top comes toward the
// reader first. A flap that does not validate stays as made.
func (flap Flap) At(t time.Duration) maths.Subspace {
	if flap.Validate() != nil {
		return maths.Local()
	}
	fallen := flap.State(t).Share * halfTurn * maths.Degree
	return maths.NewSubspace(maths.Vec{},
		maths.Rotation(maths.XAxis, fallen), 1)
}

// followsScale is nil when a joint of the given kind has a signal and a
// scale that validates. Otherwise it is an ErrJoint, which also wraps the
// scale's own error when the scale is the fault.
func followsScale(kind string, of signal.Signal, by scale.Scale) error {
	if of == nil {
		return fmt.Errorf("%w: %s has no signal to follow",
			ErrJoint, kind)
	}
	if err := by.Validate(); err != nil {
		return fmt.Errorf("%w: %s scale cannot be read: %w", ErrJoint,
			kind, err)
	}
	return nil
}

// The numbers the joints count in.
const (
	// millimetresPerMetre is defined: a metre is a thousand millimetres.
	millimetresPerMetre = 1000.0

	// fullTurn is defined: degrees in a whole turn.
	fullTurn = 360.0

	// halfTurn is defined: degrees in half a turn, how far a flap falls.
	halfTurn = 180.0

	// tenFaces is defined: the faces a Faces of nought stands for.
	tenFaces = 10

	// leastFaces is defined: a stack needs two faces for there to be a
	// next to show.
	leastFaces = 2

	// halvings is defined by Flap.State's comment: it halves the time
	// between twenty times to find when the face changed.
	halvings = 20

	// halve is defined: halving cuts a time into two.
	halve = 2
)
