package cluster

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	"github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/ninjafilm/display"
	"github.com/slayer-engine/ninjafilm/display/artwork"
	"github.com/slayer-engine/scrith/maths"
)

// Case is the box an instrument sits in, seen from in front, in
// millimetres. A round case has a Radius above nought and no Width or
// Height; a square one has a Width and a Height above nought and no
// Radius. Depth is how far back it goes. Bezel is how wide its rim
// is, measured inward from its edge, and may be nought for no rim.
type Case struct {
	Radius float64 `yaml:"radius,omitempty"`
	Width  float64 `yaml:"width,omitempty"`
	Height float64 `yaml:"height,omitempty"`
	Depth  float64 `yaml:"depth,omitempty"`
	Bezel  float64 `yaml:"bezel,omitempty"`
}

// Covers is whether a place on the instrument's plane is inside the
// case, its edge counted as inside. The case's middle is the origin.
// A case that is neither round nor square covers nothing.
func (box Case) Covers(at artwork.Point) bool {
	switch {
	case box.isRound():
		return math.Hypot(at.X, at.Y) <= box.Radius
	case box.isSquare():
		return math.Abs(at.X) <= box.Width*half &&
			math.Abs(at.Y) <= box.Height*half
	}
	return false
}

// Word is words printed on a face: what they say, the font they are
// set in, how tall their capitals are, in millimetres, where they
// stand, measured from the face's own place, which part of them
// stands there, and the colour role they are printed in. An empty
// role is the ink role.
type Word struct {
	Text   string         `yaml:"text,omitempty"`
	Font   string         `yaml:"font,omitempty"`
	Tall   float64        `yaml:"tall,omitempty"`
	At     artwork.Point  `yaml:"at,omitempty"`
	Anchor artwork.Anchor `yaml:"anchor,omitempty"`
	Role   string         `yaml:"role,omitempty"`
}

// Face is printed artwork that does not move by itself: a round scale
// with its ticks, numerals and bands, and words. At is where the
// scale's middle is on the instrument's plane. Ink is the colour role
// of ticks and numerals, the ink role when empty.
//
// A face whose scale has a Least, a Most and a Per of nought prints
// no scale, only its words, and its dial is not read.
type Face struct {
	At    artwork.Point `yaml:"at,omitempty"`
	Scale scale.Scale   `yaml:"scale,omitempty"`
	Dial  scale.Dial    `yaml:"dial,omitempty"`
	Ink   string        `yaml:"ink,omitempty"`
	Words []Word        `yaml:"words,omitempty"`
}

// Needle is a hand turning about a pivot to where its scale puts the
// signal it reads. Signal is the signal's name. Length is from the
// pivot to the tip, Tail from the pivot back to the other end, and
// Width is how wide the hand is, all in millimetres. An empty role is
// the needle role. Its joint is a joint.Turn.
//
// Two needles on one pivot, each with a scale on its own half of the
// face, are a dual gauge. Three with wrapping scales are an altimeter
// or a clock.
type Needle struct {
	ID     string        `yaml:"id,omitempty"`
	Signal string        `yaml:"signal,omitempty"`
	Scale  scale.Scale   `yaml:"scale,omitempty"`
	Pivot  artwork.Point `yaml:"pivot,omitempty"`
	Length float64       `yaml:"length,omitempty"`
	Tail   float64       `yaml:"tail,omitempty"`
	Width  float64       `yaml:"width,omitempty"`
	Role   string        `yaml:"role,omitempty"`
}

// Card is a printed disc that turns under a fixed mark, as a compass
// card does. Turn is the scale that says how far the disc has turned
// for a value, and is most often a wrapping one. Face is what is
// printed on the disc, about the disc's own middle, so the face's own
// place is not read. At is where the disc's middle is, and Radius how
// big it is. Its joint is a joint.Turn.
type Card struct {
	ID     string        `yaml:"id,omitempty"`
	Signal string        `yaml:"signal,omitempty"`
	Turn   scale.Scale   `yaml:"turn,omitempty"`
	Face   Face          `yaml:"face,omitempty"`
	At     artwork.Point `yaml:"at,omitempty"`
	Radius float64       `yaml:"radius,omitempty"`
}

// Tape is a part that moves up and down to where its scale puts a
// value: the level in a tank gauge, a ribbon, an index on a strip.
// The scale's places are millimetres up from At, where the part is
// at a place of nought. Wide and Tall are the part's own size. An
// empty role is the needle role. Its joint is a joint.Slide.
type Tape struct {
	ID     string        `yaml:"id,omitempty"`
	Signal string        `yaml:"signal,omitempty"`
	Scale  scale.Scale   `yaml:"scale,omitempty"`
	At     artwork.Point `yaml:"at,omitempty"`
	Wide   float64       `yaml:"wide,omitempty"`
	Tall   float64       `yaml:"tall,omitempty"`
	Role   string        `yaml:"role,omitempty"`
}

// Counter is a row of numbered drums, as an odometer has. Step is the
// value of one numeral of the lowest drum, Drums how many drums there
// are, and Faces how many numerals go round each, nought being ten.
//
// At is the middle of the row, the lowest drum at the right. Wide and
// Tall are the size of one drum's window. Ground is the colour role
// of the drums and Ink of their numerals, the face role and the ink
// role when empty, and Font is what the numerals are set in.
//
// Each drum is a joint.Roll, named by PartID from the counter's name
// and the drum's place, nought being the lowest.
type Counter struct {
	ID     string        `yaml:"id,omitempty"`
	Signal string        `yaml:"signal,omitempty"`
	Step   float64       `yaml:"step,omitempty"`
	Drums  int           `yaml:"drums,omitempty"`
	Faces  int           `yaml:"faces,omitempty"`
	At     artwork.Point `yaml:"at,omitempty"`
	Wide   float64       `yaml:"wide,omitempty"`
	Tall   float64       `yaml:"tall,omitempty"`
	Ground string        `yaml:"ground,omitempty"`
	Ink    string        `yaml:"ink,omitempty"`
	Font   string        `yaml:"font,omitempty"`
}

// Board is a row of split-flap cells, as a flip clock or a departure
// board has. Signals names one signal for each cell, from the left;
// a cell shows the face its signal's whole part picks. Faces is how
// many faces each cell has and Snap how long a flap takes to fall.
//
// At is the middle of the row, Wide and Tall the size of one cell
// and Gap the space between cells. Ground, Ink and Font are as a
// counter's.
//
// Glyphs is the character each face shows, in the faces' order, and
// then has as many characters as there are faces. When it is empty
// the faces show the numerals from nought, and there may be at most
// ten of them.
//
// Each cell is a joint.Flap, named by PartID from the board's name
// and the cell's place, nought being the leftmost.
type Board struct {
	ID      string        `yaml:"id,omitempty"`
	Signals []string      `yaml:"signals,omitempty"`
	Faces   int           `yaml:"faces,omitempty"`
	Glyphs  string        `yaml:"glyphs,omitempty"`
	Snap    time.Duration `yaml:"snap,omitempty"`
	At      artwork.Point `yaml:"at,omitempty"`
	Wide    float64       `yaml:"wide,omitempty"`
	Tall    float64       `yaml:"tall,omitempty"`
	Gap     float64       `yaml:"gap,omitempty"`
	Ground  string        `yaml:"ground,omitempty"`
	Ink     string        `yaml:"ink,omitempty"`
	Font    string        `yaml:"font,omitempty"`
}

// The colour roles a horizon's ball falls back to.
const (
	RoleSky    = "sky"    // the half of a ball above the horizon
	RoleGround = "ground" // the half below it
)

// Horizon is an attitude indicator's ball. Attitude is the name of
// the attitude it follows, PitchGain how many degrees the ball turns
// for a degree of pitch, nought being one, At where its middle is
// and Radius how big it is. Sky and Ground are the colour roles of
// its two halves and Ink that of the line between them, the sky,
// ground and ink roles when empty. Its joint is a joint.Ball.
//
// The ball sits behind the face plate with its cap standing through
// a round opening cut in it, as far forward as the opening lets it
// come. Window is that opening's radius, and nought asks for
// HorizonWindow of the ball's radius. A ball much bigger than its
// window shows a shallow cap, and one little bigger a deep one.
type Horizon struct {
	ID        string        `yaml:"id,omitempty"`
	Attitude  string        `yaml:"attitude,omitempty"`
	PitchGain float64       `yaml:"pitch-gain,omitempty"`
	At        artwork.Point `yaml:"at,omitempty"`
	Radius    float64       `yaml:"radius,omitempty"`
	Sky       string        `yaml:"sky,omitempty"`
	Ground    string        `yaml:"ground,omitempty"`
	Ink       string        `yaml:"ink,omitempty"`
	Window    float64       `yaml:"window,omitempty"`
}

// Readout is something lit set into the instrument: a segment
// display, a row of lamps, a magic eye, a small screen. It is either
// a panel or a tube from ninjafilm's package display, and never both.
// At is its middle, and Wide and Tall the size of the window cut for
// it. The display's own Place is not read here: whoever makes the
// instrument puts the display's plane at At.
type Readout struct {
	ID    string         `yaml:"id,omitempty"`
	At    artwork.Point  `yaml:"at,omitempty"`
	Wide  float64        `yaml:"wide,omitempty"`
	Tall  float64        `yaml:"tall,omitempty"`
	Panel *display.Panel `yaml:"-"`
	Tube  *display.Tube  `yaml:"-"`
}

// Inset is a smaller instrument set into a larger one, as a manifold
// pressure gauge sits in the face of a tachometer. At is where the
// smaller one's middle is on the larger one's plane.
//
// The smaller instrument's parts are named by PartID from its name
// and their own. When its scheme has no name it takes the scheme of
// the instrument it is set into.
type Inset struct {
	At artwork.Point `yaml:"at,omitempty"`
	Of Instrument    `yaml:"of,omitempty"`
}

// Instrument is one gauge, clock or readout as it is to be made:
// a case, what is printed on its face, the parts that move, what
// lights up and any smaller instruments set into it. Its plane is the
// face, x to the right and y up, in millimetres from the middle of
// the case, and z comes out toward whoever reads it.
//
// It names the signals it reads and holds none, so one instrument
// can be drawn from a recording, a set file or a made-up ramp. Glass
// is whether a pane covers the face.
//
// Lighting is the instrument's own light, by which its marks are
// read in the dark. With no Level it has none.
type Instrument struct {
	Name     string    `yaml:"name,omitempty"`
	Title    string    `yaml:"title,omitempty"`
	Scheme   Scheme    `yaml:"scheme,omitempty"`
	Case     Case      `yaml:"case,omitempty"`
	Faces    []Face    `yaml:"faces,omitempty"`
	Needles  []Needle  `yaml:"needles,omitempty"`
	Cards    []Card    `yaml:"cards,omitempty"`
	Tapes    []Tape    `yaml:"tapes,omitempty"`
	Counters []Counter `yaml:"counters,omitempty"`
	Boards   []Board   `yaml:"boards,omitempty"`
	Horizons []Horizon `yaml:"horizons,omitempty"`
	Readouts []Readout `yaml:"readouts,omitempty"`
	Charts   []Chart   `yaml:"charts,omitempty"`
	Insets   []Inset   `yaml:"insets,omitempty"`
	Glass    bool      `yaml:"glass,omitempty"`
	Lighting Lighting  `yaml:"lighting,omitempty"`
}

// Bound is what an instrument reads, by the names it reads them by.
type Bound struct {
	Signals   map[string]signal.Signal
	Attitudes map[string]signal.AttitudeSignal
}

// Mover is a part's pose at a time, about the part's own place: what
// every joint of package joint gives.
type Mover interface {
	At(t time.Duration) maths.Subspace
}

// Laid is printed artwork and the part that carries it. Part is empty
// for what is printed on the instrument's fixed face, and otherwise
// the name of the card it turns with. At is where the artwork's
// origin is on the instrument's plane.
type Laid struct {
	Part    string
	At      artwork.Point
	Printed []scale.Printed
}

// PartID is the name of a part inside a named group: a drum of a
// counter, a cell of a board, a part of an inset instrument. It is
// the group's name, a stroke and the part's: "odometer/0", or
// "manifold/needle". A place in a row is written as a whole number.
func PartID(group, part string) string { return group + stroke + part }

// Validate is nil for an instrument that can be made, and otherwise
// an ErrCluster saying which part is wrong and how. The first fault
// found is the one told, looking in the order the fields are written
// in and, within a field, from its first entry.
//
// The instrument has a name. Its scheme validates. Its case has
// finite numbers, is round or square and not both, has a Depth above
// nought, and a Bezel not below nought and narrower than the radius,
// or than half the shorter side. There is at least one face, moving
// part, readout, chart or inset.
//
// Every moving part, readout and chart has a name, with no stroke in
// it, and no two share one. Every part's place, a needle's pivot
// included, is inside the case, and every length and size is finite
// and above nought, but that a needle's Tail and a board's Gap may be
// nought.
//
// Every part that reads a signal or an attitude names it. Every
// colour role a part or a band asks for, or falls back to, is in the
// scheme, and so are the face role and, with a Bezel, the bezel role.
//
// A face has a scale that validates, or none and at least one word.
// A word has text, a height above nought and an anchor that artwork
// knows. A needle's scale and a card's Turn validate; a tape's scale
// validates and does not wrap.
//
// A counter has a finite Step above
// nought, at least one drum, and Faces of nought or at least two.
// A board has at least one cell, at least two Faces, a Snap not
// below nought, and either no Glyphs and at most ten Faces or as many
// Glyphs, counted as characters, as Faces.
//
// A horizon's PitchGain is
// finite and not below nought, and its Window is finite, not below
// nought and not above its Radius. A readout has a panel or a tube and
// not both, and it validates.
//
// A chart has a Wide, a Tall, a Long and a Per that are finite and above
// nought, a Long not below its Tall, and a Glow and a Grid that are
// finite and not below nought. With a Grid it has a GridStroke above
// nought, and with none the GridStroke is not read. Each line's Stroke
// and each mark's Radius is above nought.
//
// Every place drawn on a chart, each end of a line, each mark and each
// word, is finite and on its strip: x within half the Wide either side
// of nought, and y from nought to the Long. A chart's words are those
// of a face, and each role of a chart, its Ground and Ink included, is
// in the scheme.
//
// An inset's instrument has a name, with no stroke in it, that no
// other inset or part shares, and validates in its turn, with the
// scheme it takes when it has none.
//
// A Lighting's Level is finite and not below nought, and its Role,
// when it names one, is in the scheme.
func (made Instrument) Validate() error {
	if made.Name == "" {
		return refuse("the instrument has no name")
	}
	if err := made.Scheme.Validate(); err != nil {
		return fmt.Errorf("%w: the scheme of %q does not validate: %w",
			ErrCluster, made.Name, err)
	}
	if err := made.Case.check(); err != nil {
		return err
	}
	check := checker{made: made, names: map[string]bool{}}
	for _, step := range []func() error{
		check.faceRole, check.bezelRole, check.content, check.faces,
		check.needles, check.cards, check.tapes, check.counters,
		check.boards, check.horizons, check.readouts, check.charts,
		check.insets, check.lighting,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// Needs is the names of the signals and of the attitudes the
// instrument reads, its insets' included, each once and in the order
// of the alphabet. An instrument that reads none has empty lists.
func (made Instrument) Needs() (signals, attitudes []string) {
	signalSet, attitudeSet := map[string]bool{}, map[string]bool{}
	made.collect(signalSet, attitudeSet)
	return slices.Sorted(maps.Keys(signalSet)),
		slices.Sorted(maps.Keys(attitudeSet))
}

// Joints is the joint of every moving part, by the part's name, with
// each signal and attitude taken from what is bound. A needle and a
// card have a joint.Turn, a tape a joint.Slide, a horizon a
// joint.Ball, each drum of a counter a joint.Roll and each cell of a
// board a joint.Flap. An inset's parts are there too, under PartID
// of the inset's name and their own.
//
// A chart has a mover of its own kind, under the chart's name: its
// pose at a time is not turned and is moved up y, in metres, by the
// chart's Run of its signal's value then. It is no joint of package
// joint, and a layout puts it on no frame, for a chart's plate does not
// move: its print reads the mover.
//
// It is an ErrCluster when the instrument does not validate, or when
// a name it reads is not bound or is bound to nil; the first such
// name by the alphabet is told, signals before attitudes.
func (made Instrument) Joints(bound Bound) (map[string]Mover, error) {
	if err := made.Validate(); err != nil {
		return nil, err
	}
	signals, attitudes := made.Needs()
	for _, name := range signals {
		if bound.Signals[name] == nil {
			return nil, refuse("signal %q is unbound or nil", name)
		}
	}
	for _, name := range attitudes {
		if bound.Attitudes[name] == nil {
			return nil, refuse("attitude %q is unbound or nil",
				name)
		}
	}
	return made.joints(bound), nil
}

// Artwork is everything printed on the instrument, as marks: first
// each face, in order, then each card's face, then each inset's
// artwork in its turn.
//
// A face's scale is drawn by scale.Scale.Face
// and its words by artwork.Lettered, each word a group of its own
// after the scale's groups, in its own role. A face's artwork lies
// at the face's place and a card's at the card's, with the card's
// name as its part. An inset's artwork lies at its own places moved
// by the inset's, and a card's name in it is under PartID.
//
// It is an ErrCluster when the instrument does not validate, and a
// scale's or a word's own error comes back wrapped with ErrCluster.
// An instrument with nothing printed gives no artwork and no error.
func (made Instrument) Artwork(by artwork.Outliner) ([]Laid, error) {
	if err := made.Validate(); err != nil {
		return nil, err
	}
	return made.laid(by)
}

// The numbers the bodies above count in.
const (
	// stroke is what PartID puts between a group's name and a part's.
	// Defined by PartID's comment.
	stroke = "/"
	// half is one half, as in half the shorter side. Defined.
	half = 0.5
	// plainFaces is the most faces a board has with no glyphs, being the
	// numerals nought to nine. Defined by the Board comment.
	plainFaces = 10
	// fewestFaces is the fewest faces a stack has, so that there is a
	// next to show. Defined by the Counter and Board comments.
	fewestFaces = 2
	// millimetresPerMetre is how many millimetres make a metre, for a
	// chart's mover, which poses in metres. Defined.
	millimetresPerMetre = 1000.0
)

// refuse is an ErrCluster that says what is wrong, the message written
// as fmt writes it.
func refuse(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrCluster, fmt.Sprintf(format, args...))
}

// finite is whether a number is neither infinite nor not a number.
func finite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, 0)
}

// fallback is the role asked, or the one to fall back to when it is
// empty.
func fallback(role, otherwise string) string {
	if role == "" {
		return otherwise
	}
	return role
}

// first is the first of the errors that is not nil, and nil when all
// are.
func first(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// isRound is whether the case has a radius above nought and no width or
// height.
func (box Case) isRound() bool {
	return box.Radius > 0 && box.Width == 0 && box.Height == 0
}

// isSquare is whether the case has a width and a height above nought
// and no radius.
func (box Case) isSquare() bool {
	return box.Radius == 0 && box.Width > 0 && box.Height > 0
}

// check is an ErrCluster for a case that cannot be made, and otherwise
// nil.
func (box Case) check() error {
	for _, field := range []struct {
		name   string
		number float64
	}{
		{"Radius", box.Radius}, {"Width", box.Width},
		{"Height", box.Height}, {"Depth", box.Depth},
		{"Bezel", box.Bezel},
	} {
		if !finite(field.number) {
			return refuse("the case's %s is %v, not finite",
				field.name, field.number)
		}
	}
	round := box.Radius != 0
	square := box.Width != 0 || box.Height != 0
	switch {
	case round && square:
		return refuse("the case is round and square at once")
	case !round && !square:
		return refuse("the case is neither round nor square")
	case round && box.Radius < 0:
		return refuse("the case's Radius %v is below nought",
			box.Radius)
	case square && !(box.Width > 0 && box.Height > 0):
		return refuse("the case's Width %v and Height %v are not both "+
			"above nought", box.Width, box.Height)
	case box.Depth <= 0:
		return refuse("the case's Depth %v is not above nought",
			box.Depth)
	case box.Bezel < 0:
		return refuse("the case's Bezel %v is below nought", box.Bezel)
	case box.Bezel >= box.rimLimit():
		return refuse("the case's Bezel %v is not narrower than %v",
			box.Bezel, box.rimLimit())
	}
	return nil
}

// rimLimit is how wide a bezel must stay under: the radius of a round
// case, or half the shorter side of a square one.
func (box Case) rimLimit() float64 {
	if box.Radius != 0 {
		return box.Radius
	}
	return min(box.Width, box.Height) * half
}

// checker holds what Validate needs while it goes through an
// instrument's parts: the instrument, and the names taken so far.
type checker struct {
	made  Instrument
	names map[string]bool
}

// faceRole is an ErrCluster when the scheme has no face role.
func (c *checker) faceRole() error {
	return c.has("the instrument", "face role", RoleFace, "")
}

// bezelRole is an ErrCluster when the case has a bezel and the scheme
// has no bezel role.
func (c *checker) bezelRole() error {
	if c.made.Case.Bezel == 0 {
		return nil
	}
	return c.has("the instrument", "bezel role", RoleBezel, "")
}

// content is an ErrCluster when there is nothing on the instrument.
func (c *checker) content() error {
	made := c.made
	count := len(made.Faces) + len(made.Needles) + len(made.Cards) +
		len(made.Tapes) + len(made.Counters) + len(made.Boards) +
		len(made.Horizons) + len(made.Readouts) + len(made.Charts) +
		len(made.Insets)
	if count == 0 {
		return refuse("the instrument has nothing on it")
	}
	return nil
}

// named takes a part's name, giving how to speak of the part, or is an
// ErrCluster when the name is empty, has a stroke or is taken.
func (c *checker) named(kind, id string) (string, error) {
	what := fmt.Sprintf("%s %q", kind, id)
	switch {
	case id == "":
		return what, refuse("a %s has no name", kind)
	case strings.Contains(id, stroke):
		return what, refuse("%s has a stroke in its name", what)
	case c.names[id]:
		return what, refuse("%s has a name another part has", what)
	}
	c.names[id] = true
	return what, nil
}

// inside is an ErrCluster when a place is outside the case.
func (c *checker) inside(what, field string, at artwork.Point) error {
	if !c.made.Case.Covers(at) {
		return refuse("%s's %s %v is outside the case", what, field, at)
	}
	return nil
}

// positive is an ErrCluster when a number is not finite and above
// nought.
func (c *checker) positive(what, field string, number float64) error {
	if !finite(number) || number <= 0 {
		return refuse("%s's %s %v is not finite and above nought", what,
			field, number)
	}
	return nil
}

// nonNegative is an ErrCluster when a number is not finite and not
// below nought.
func (c *checker) nonNegative(what, field string, number float64) error {
	if !finite(number) || number < 0 {
		return refuse("%s's %s %v is not finite and not below nought",
			what, field, number)
	}
	return nil
}

// reads is an ErrCluster when a part names no signal or attitude.
func (c *checker) reads(what, field, name string) error {
	if name == "" {
		return refuse("%s names no %s", what, field)
	}
	return nil
}

// has is an ErrCluster when the role, or the one it falls back to when
// it is empty, is not in the scheme.
func (c *checker) has(what, field, role, otherwise string) error {
	resolved := fallback(role, otherwise)
	if _, ok := c.made.Scheme.Has(resolved); !ok {
		return refuse("%s's %s is %q, which scheme %q lacks", what,
			field, resolved, c.made.Scheme.Name)
	}
	return nil
}

// scale is an ErrCluster when a scale does not validate, wraps where it
// may not, or has a band in a role the scheme lacks.
func (c *checker) scale(what, field string, by scale.Scale,
	mayWrap bool) error {
	if err := by.Validate(); err != nil {
		return fmt.Errorf("%w: %s's %s does not validate: %w",
			ErrCluster, what, field, err)
	}
	if by.Per > 0 && !mayWrap {
		return refuse("%s's %s wraps, which it may not", what, field)
	}
	for i, band := range by.Bands {
		at := fmt.Sprintf("%s's %s band %d", what, field, i)
		if err := c.has(at, "role", band.Role, ""); err != nil {
			return err
		}
	}
	return nil
}

// face is an ErrCluster for a face with a scale that does not validate,
// no scale and no words, or a word that cannot be printed.
func (c *checker) face(what string, face Face) error {
	if !face.hasScale() && len(face.Words) == 0 {
		return refuse("%s has no scale and no words", what)
	}
	if face.hasScale() {
		err := first(c.scale(what, "scale", face.Scale, true),
			c.has(what, "ink", face.Ink, RoleInk))
		if err != nil {
			return err
		}
	}
	for i, word := range face.Words {
		at := fmt.Sprintf("%s word %d", what, i)
		err := first(
			c.reads(at, "text", word.Text),
			c.positive(at, "Tall", word.Tall),
			c.has(at, "role", word.Role, RoleInk),
		)
		if err != nil {
			return err
		}
		if err := word.checkAnchor(at); err != nil {
			return err
		}
	}
	return nil
}

// checkAnchor is an ErrCluster for a word whose anchor is no part of a
// word that artwork knows.
func (word Word) checkAnchor(what string) error {
	if word.Anchor < artwork.Start || word.Anchor > artwork.End {
		return refuse("%s has anchor %d, no part of a word", what,
			int(word.Anchor))
	}
	return nil
}

// hasScale is whether the face prints a scale: its Least, Most and Per
// are not all nought.
func (face Face) hasScale() bool {
	return face.Scale.Least != 0 || face.Scale.Most != 0 ||
		face.Scale.Per != 0
}

// faces is an ErrCluster for the first face that cannot be printed.
func (c *checker) faces() error {
	for i, face := range c.made.Faces {
		if err := c.face(fmt.Sprintf("face %d", i), face); err != nil {
			return err
		}
	}
	return nil
}

// needles is an ErrCluster for the first needle that cannot be made.
func (c *checker) needles() error {
	for _, needle := range c.made.Needles {
		what, err := c.named("needle", needle.ID)
		if err == nil {
			err = first(
				c.inside(what, "pivot", needle.Pivot),
				c.positive(what, "Length", needle.Length),
				c.nonNegative(what, "Tail", needle.Tail),
				c.positive(what, "Width", needle.Width),
				c.reads(what, "signal", needle.Signal),
				c.has(what, "role", needle.Role, RoleNeedle),
				c.scale(what, "scale", needle.Scale, true),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// cards is an ErrCluster for the first card that cannot be made.
func (c *checker) cards() error {
	for _, card := range c.made.Cards {
		what, err := c.named("card", card.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", card.At),
				c.positive(what, "Radius", card.Radius),
				c.reads(what, "signal", card.Signal),
				c.scale(what, "turn", card.Turn, true),
				c.face(what+"'s face", card.Face),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// tapes is an ErrCluster for the first tape that cannot be made.
func (c *checker) tapes() error {
	for _, tape := range c.made.Tapes {
		what, err := c.named("tape", tape.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", tape.At),
				c.positive(what, "Wide", tape.Wide),
				c.positive(what, "Tall", tape.Tall),
				c.reads(what, "signal", tape.Signal),
				c.has(what, "role", tape.Role, RoleNeedle),
				c.scale(what, "scale", tape.Scale, false),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// counters is an ErrCluster for the first counter that cannot be made.
func (c *checker) counters() error {
	for _, counter := range c.made.Counters {
		what, err := c.named("counter", counter.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", counter.At),
				c.positive(what, "Step", counter.Step),
				c.positive(what, "Wide", counter.Wide),
				c.positive(what, "Tall", counter.Tall),
				c.reads(what, "signal", counter.Signal),
				c.has(what, "ground", counter.Ground, RoleFace),
				c.has(what, "ink", counter.Ink, RoleInk),
				counter.checkCounts(what),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkCounts is an ErrCluster for a counter with no drums or with
// one face to a drum.
func (counter Counter) checkCounts(what string) error {
	switch {
	case counter.Drums < 1:
		return refuse("%s has %d drums, and needs one", what,
			counter.Drums)
	case counter.Faces != 0 && counter.Faces < fewestFaces:
		return refuse("%s has %d faces, not nought or at least %d",
			what, counter.Faces, fewestFaces)
	}
	return nil
}

// boards is an ErrCluster for the first board that cannot be made.
func (c *checker) boards() error {
	for _, board := range c.made.Boards {
		what, err := c.named("board", board.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", board.At),
				c.positive(what, "Wide", board.Wide),
				c.positive(what, "Tall", board.Tall),
				c.nonNegative(what, "Gap", board.Gap),
				c.has(what, "ground", board.Ground, RoleFace),
				c.has(what, "ink", board.Ink, RoleInk),
				c.cells(what, board),
				board.checkFaces(what),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// cells is an ErrCluster for a board with no cell, or a cell that
// names no signal.
func (c *checker) cells(what string, board Board) error {
	if len(board.Signals) == 0 {
		return refuse("%s has no cell", what)
	}
	for i, name := range board.Signals {
		at := fmt.Sprintf("%s cell %d", what, i)
		if err := c.reads(at, "signal", name); err != nil {
			return err
		}
	}
	return nil
}

// checkFaces is an ErrCluster for a board with too few faces, a snap
// below nought, or glyphs that do not match its faces.
func (board Board) checkFaces(what string) error {
	glyphs := utf8.RuneCountInString(board.Glyphs)
	switch {
	case board.Faces < fewestFaces:
		return refuse("%s has %d faces, and needs %d", what,
			board.Faces, fewestFaces)
	case board.Snap < 0:
		return refuse("%s has a Snap of %v, below nought", what,
			board.Snap)
	case board.Glyphs == "" && board.Faces > plainFaces:
		return refuse("%s has %d faces and no glyphs, and plain "+
			"numerals go to %d", what, board.Faces, plainFaces)
	case board.Glyphs != "" && glyphs != board.Faces:
		return refuse("%s has %d faces but glyphs of %d characters",
			what, board.Faces, glyphs)
	}
	return nil
}

// horizons is an ErrCluster for the first horizon that cannot be made.
func (c *checker) horizons() error {
	for _, ball := range c.made.Horizons {
		what, err := c.named("horizon", ball.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", ball.At),
				c.positive(what, "Radius", ball.Radius),
				c.nonNegative(what, "PitchGain",
					ball.PitchGain),
				c.nonNegative(what, "Window", ball.Window),
				c.windowWithin(what, ball),
				c.reads(what, "attitude", ball.Attitude),
				c.has(what, "sky", ball.Sky, RoleSky),
				c.has(what, "ground", ball.Ground, RoleGround),
				c.has(what, "ink", ball.Ink, RoleInk),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// readouts is an ErrCluster for the first readout that cannot be made.
func (c *checker) readouts() error {
	for _, readout := range c.made.Readouts {
		what, err := c.named("readout", readout.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", readout.At),
				c.positive(what, "Wide", readout.Wide),
				c.positive(what, "Tall", readout.Tall),
				readout.checkDisplay(what),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkDisplay is an ErrCluster for a readout that has not exactly one
// of a panel and a tube, or whose display does not validate.
func (readout Readout) checkDisplay(what string) error {
	var err error
	switch {
	case readout.Panel == nil && readout.Tube == nil:
		return refuse("%s has neither a panel nor a tube", what)
	case readout.Panel != nil && readout.Tube != nil:
		return refuse("%s has both a panel and a tube", what)
	case readout.Panel != nil:
		err = readout.Panel.Validate()
	default:
		err = readout.Tube.Validate()
	}
	if err != nil {
		return fmt.Errorf("%w: %s does not validate: %w", ErrCluster,
			what, err)
	}
	return nil
}

// charts is an ErrCluster for the first chart that cannot be made.
func (c *checker) charts() error {
	for _, chart := range c.made.Charts {
		what, err := c.named("chart", chart.ID)
		if err == nil {
			err = first(
				c.inside(what, "place", chart.At),
				c.positive(what, "Wide", chart.Wide),
				c.positive(what, "Tall", chart.Tall),
				c.positive(what, "Long", chart.Long),
				chart.checkLong(what),
				c.positive(what, "Per", chart.Per),
				c.reads(what, "signal", chart.Signal),
				c.has(what, "ground", chart.Ground, RoleFace),
				c.has(what, "ink", chart.Ink, RoleInk),
				c.nonNegative(what, "Glow", chart.Glow),
				c.nonNegative(what, "Grid", chart.Grid),
				c.gridStroke(what, chart),
				c.drawn(what, chart),
			)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// checkLong is an ErrCluster for a chart whose strip is shorter than its
// window is tall. A Long or a Tall that is not a number is refused by
// its own check.
func (chart Chart) checkLong(what string) error {
	if chart.Long < chart.Tall {
		return refuse("%s's Long %v is below its Tall %v", what,
			chart.Long, chart.Tall)
	}
	return nil
}

// gridStroke is an ErrCluster for a chart with a grid whose stroke is
// not finite and above nought. A chart with no grid has no stroke read.
func (c *checker) gridStroke(what string, chart Chart) error {
	if chart.Grid > 0 {
		return c.positive(what, "GridStroke", chart.GridStroke)
	}
	return nil
}

// drawn is an ErrCluster for the first line, mark or word of a chart that
// cannot be drawn: one with no size above nought, a place that is not on
// the strip, or a role the scheme lacks. A role that is empty is the
// chart's ink.
func (c *checker) drawn(what string, chart Chart) error {
	ink := fallback(chart.Ink, RoleInk)
	for i, line := range chart.Lines {
		at := fmt.Sprintf("%s line %d", what, i)
		err := first(
			chart.onStrip(at, "From", line.From),
			chart.onStrip(at, "To", line.To),
			c.positive(at, "Stroke", line.Stroke),
			c.has(at, "role", line.Role, ink),
		)
		if err != nil {
			return err
		}
	}
	for i, mark := range chart.Marks {
		at := fmt.Sprintf("%s mark %d", what, i)
		err := first(
			chart.onStrip(at, "place", mark.At),
			c.positive(at, "Radius", mark.Radius),
			c.has(at, "role", mark.Role, ink),
		)
		if err != nil {
			return err
		}
	}
	for i, word := range chart.Words {
		at := fmt.Sprintf("%s word %d", what, i)
		err := first(
			c.reads(at, "text", word.Text),
			c.positive(at, "Tall", word.Tall),
			chart.onStrip(at, "place", word.At),
			c.has(at, "role", word.Role, ink),
			word.checkAnchor(at),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// onStrip is an ErrCluster when a place is not on the chart's strip: x
// within half the Wide either side of nought and y from nought to the
// Long. A place that is not finite is not on it.
func (chart Chart) onStrip(what, field string, at artwork.Point) error {
	across := math.Abs(at.X) <= chart.Wide*half
	if across && at.Y >= 0 && at.Y <= chart.Long {
		return nil
	}
	return refuse("%s's %s %v is not on the strip", what, field, at)
}

// insets is an ErrCluster for the first inset that cannot be made. An
// inset whose scheme has no name is checked with its host's.
func (c *checker) insets() error {
	for _, inset := range c.made.Insets {
		what, err := c.named("inset", inset.Of.Name)
		if err != nil {
			return err
		}
		inner := inset.Of
		if inner.Scheme.Name == "" {
			inner.Scheme = c.made.Scheme
		}
		if err := inner.Validate(); err != nil {
			return fmt.Errorf("%w: %s does not validate: %w",
				ErrCluster, what, err)
		}
	}
	return nil
}

// lighting is an ErrCluster when the instrument's lighting has a Level
// that is not finite and not below nought, or names a role the scheme
// lacks.
func (c *checker) lighting() error {
	light := c.made.Lighting
	if err := c.nonNegative("the instrument", "lighting level",
		light.Level); err != nil {
		return err
	}
	if light.Role == "" {
		return nil
	}
	return c.has("the instrument", "lighting role", light.Role, "")
}

// collect adds the names of the signals and of the attitudes the
// instrument reads, its insets' included, to two sets.
func (made Instrument) collect(signals, attitudes map[string]bool) {
	for _, needle := range made.Needles {
		signals[needle.Signal] = true
	}
	for _, card := range made.Cards {
		signals[card.Signal] = true
	}
	for _, tape := range made.Tapes {
		signals[tape.Signal] = true
	}
	for _, counter := range made.Counters {
		signals[counter.Signal] = true
	}
	for _, board := range made.Boards {
		for _, name := range board.Signals {
			signals[name] = true
		}
	}
	for _, chart := range made.Charts {
		signals[chart.Signal] = true
	}
	for _, ball := range made.Horizons {
		attitudes[ball.Attitude] = true
	}
	for _, inset := range made.Insets {
		inset.Of.collect(signals, attitudes)
	}
}

// joints is the joint of every moving part, by name, with signals and
// attitudes taken from what is bound. It does not check anything.
func (made Instrument) joints(bound Bound) map[string]Mover {
	movers := map[string]Mover{}
	for _, needle := range made.Needles {
		movers[needle.ID] = joint.Turn{Scale: needle.Scale,
			Of: bound.Signals[needle.Signal]}
	}
	for _, card := range made.Cards {
		movers[card.ID] = joint.Turn{Scale: card.Turn,
			Of: bound.Signals[card.Signal]}
	}
	for _, tape := range made.Tapes {
		movers[tape.ID] = joint.Slide{Scale: tape.Scale,
			Of: bound.Signals[tape.Signal]}
	}
	for _, counter := range made.Counters {
		for place := range counter.Drums {
			id := PartID(counter.ID, strconv.Itoa(place))
			movers[id] = joint.Roll{
				Of:   bound.Signals[counter.Signal],
				Step: counter.Step, Place: place,
				Faces: counter.Faces}
		}
	}
	for _, board := range made.Boards {
		for place, name := range board.Signals {
			id := PartID(board.ID, strconv.Itoa(place))
			movers[id] = joint.Flap{Of: bound.Signals[name],
				Faces: board.Faces, Snap: board.Snap}
		}
	}
	for _, chart := range made.Charts {
		movers[chart.ID] = chartRun{chart: chart,
			of: bound.Signals[chart.Signal]}
	}
	for _, ball := range made.Horizons {
		movers[ball.ID] = joint.Ball{Of: bound.Attitudes[ball.Attitude],
			PitchGain: ball.PitchGain}
	}
	for _, inset := range made.Insets {
		for name, mover := range inset.Of.joints(bound) {
			movers[PartID(inset.Of.Name, name)] = mover
		}
	}
	return movers
}

// laid is everything printed on the instrument, with its insets' moved
// to their places. It does not check that the instrument validates.
func (made Instrument) laid(by artwork.Outliner) ([]Laid, error) {
	var laid []Laid
	for i, face := range made.Faces {
		at := fmt.Sprintf("face %d", i)
		printed, err := printFace(at, face, by)
		if err != nil {
			return nil, err
		}
		laid = append(laid, Laid{At: face.At, Printed: printed})
	}
	for _, card := range made.Cards {
		at := fmt.Sprintf("card %q", card.ID)
		printed, err := printFace(at, card.Face, by)
		if err != nil {
			return nil, err
		}
		laid = append(laid, Laid{Part: card.ID, At: card.At,
			Printed: printed})
	}
	for _, inset := range made.Insets {
		inner, err := inset.Of.laid(by)
		if err != nil {
			return nil, err
		}
		for _, each := range inner {
			if each.Part != "" {
				each.Part = PartID(inset.Of.Name, each.Part)
			}
			each.At = artwork.Point{X: each.At.X + inset.At.X,
				Y: each.At.Y + inset.At.Y}
			laid = append(laid, each)
		}
	}
	return laid, nil
}

// printFace is a face as printed groups: its scale, when it has one,
// and then each word as a group of its own. An error comes back wrapped
// with ErrCluster.
func printFace(what string, face Face,
	by artwork.Outliner) ([]scale.Printed, error) {
	var printed []scale.Printed
	if face.hasScale() {
		ink := fallback(face.Ink, RoleInk)
		groups, err := face.Scale.Face(face.Dial, ink, by)
		if err != nil {
			return nil, fmt.Errorf("%w: the scale of %s cannot be "+
				"drawn: %w", ErrCluster, what, err)
		}
		printed = groups
	}
	for _, word := range face.Words {
		marks, err := artwork.Lettered(word.Text, word.Font, word.Tall,
			word.At, word.Anchor, by)
		if err != nil {
			return nil, fmt.Errorf("%w: the word %q of %s cannot "+
				"be lettered: %w", ErrCluster, word.Text,
				what, err)
		}
		printed = append(printed, scale.Printed{
			Role: fallback(word.Role, RoleInk), Marks: marks})
	}
	return printed, nil
}

// HorizonWindow is the radius of the opening a horizon's ball is seen
// through, as a share of the ball's radius, when the horizon gives
// none. Picked by the cockpit work, 2026-12-15, after the first ball
// drawn sat too deep to read: at six tenths the cap stands a fifth of
// the ball's radius proud, and fills its window.
const HorizonWindow = 0.6

// Opening is a hole cut through an instrument's face plate so that
// something behind the plate is seen through it, or so that a smaller
// instrument sits in it. ID is the name of what it is cut for. At is
// its middle on the instrument's plane, in millimetres.
//
// A round opening has a Radius above nought and no Wide or Tall. A
// square one has a Wide and a Tall above nought and no Radius.
type Opening struct {
	ID     string
	At     artwork.Point
	Radius float64
	Wide   float64
	Tall   float64
}

// Covers is whether a place on the instrument's plane is inside the
// opening, its edge counted as inside. An opening that is neither
// round nor square covers nothing.
func (hole Opening) Covers(at artwork.Point) bool {
	switch {
	case hole.isRound():
		return math.Hypot(at.X-hole.At.X, at.Y-hole.At.Y) <= hole.Radius
	case hole.isSquare():
		return math.Abs(at.X-hole.At.X) <= hole.Wide*half &&
			math.Abs(at.Y-hole.At.Y) <= hole.Tall*half
	}
	return false
}

// isRound is whether the opening has a radius above nought and no
// width or height.
func (hole Opening) isRound() bool {
	return hole.Radius > 0 && hole.Wide == 0 && hole.Tall == 0
}

// isSquare is whether the opening has a width and a height above
// nought and no radius.
func (hole Opening) isSquare() bool {
	return hole.Radius == 0 && hole.Wide > 0 && hole.Tall > 0
}

// Apart is the least distance between this opening's edge and
// another's, in millimetres: nought when they touch, and below nought
// by how far one reaches into the other when they overlap.
//
// Between two round openings it is the distance between middles less
// both radii. Between two square ones it is the greater of the gaps
// along x and along y when only one is above nought, the distance
// between nearest corners when both are, and the greater of the two,
// which is then not above nought, when neither is.
//
// Between a round and a square one it is the distance from the round
// one's middle to the nearest place on the square one's edge, counted
// below nought when the middle is inside the square, less the radius.
func (hole Opening) Apart(other Opening) float64 {
	switch {
	case hole.isRound() && other.isRound():
		return math.Hypot(other.At.X-hole.At.X, other.At.Y-hole.At.Y) -
			hole.Radius - other.Radius
	case hole.isRound():
		return roundFromSquare(hole, other)
	case other.isRound():
		return roundFromSquare(other, hole)
	}
	across := math.Abs(other.At.X-hole.At.X) - (hole.Wide+other.Wide)*half
	up := math.Abs(other.At.Y-hole.At.Y) - (hole.Tall+other.Tall)*half
	if across > 0 && up > 0 {
		return math.Hypot(across, up)
	}
	return max(across, up)
}

// roundFromSquare is how far a round opening's edge is from a square
// one's: the distance from the round one's middle to the square one's
// edge, below nought when the middle is inside, less the radius.
func roundFromSquare(round, square Opening) float64 {
	across := math.Abs(round.At.X-square.At.X) - square.Wide*half
	up := math.Abs(round.At.Y-square.At.Y) - square.Tall*half
	if across > 0 || up > 0 {
		return math.Hypot(max(across, 0), max(up, 0)) - round.Radius
	}
	return max(across, up) - round.Radius
}

// Inset is how far inside the case the opening's edge stays, in
// millimetres: the least distance from the opening's edge to the edge
// of the face, which is the case less its Bezel all round. It is
// below nought by how far the opening reaches past the face.
//
// In a round case it is the face's radius less the distance from the
// case's middle to the opening's furthest place: for a round opening
// its middle's distance plus its radius, and for a square one its
// furthest corner. In a square case it is the least, over the four
// sides, of the gap between the opening's bounding box and the side.
func (hole Opening) Inset(within Case) float64 {
	reachX, reachY := hole.Radius, hole.Radius
	if !hole.isRound() {
		reachX, reachY = hole.Wide*half, hole.Tall*half
	}
	across := math.Abs(hole.At.X) + reachX
	up := math.Abs(hole.At.Y) + reachY
	if within.Radius != 0 {
		far := math.Hypot(across, up)
		if hole.isRound() {
			far = math.Hypot(hole.At.X, hole.At.Y) + hole.Radius
		}
		return within.Radius - within.Bezel - far
	}
	return min(within.Width*half-within.Bezel-across,
		within.Height*half-within.Bezel-up)
}

// Openings is the holes the instrument's face plate is cut with, in
// this order: one for each readout, one for each chart, one for each
// horizon, one for each counter, then one for each inset. An
// instrument with none of those has none. An inset's own openings are
// its own instrument's, and are not among these.
//
// A readout's is square, as wide and tall as the readout, at its
// place. A horizon's is round, of its Window, or of HorizonWindow of
// its Radius when the Window is nought, at its place. A counter's is
// square, as wide as all its drums together and as tall as one, at
// its place.
//
// An inset's is the outline of the smaller instrument's case, round
// or square as the case is, at the inset's place, under the smaller
// instrument's name.
//
// A chart's is square, as wide and tall as its window, at its place,
// and charts' openings come after the readouts' and before the
// horizons'.
func (made Instrument) Openings() []Opening {
	var holes []Opening
	for _, readout := range made.Readouts {
		holes = append(holes, Opening{ID: readout.ID, At: readout.At,
			Wide: readout.Wide, Tall: readout.Tall})
	}
	for _, chart := range made.Charts {
		holes = append(holes, Opening{ID: chart.ID, At: chart.At,
			Wide: chart.Wide, Tall: chart.Tall})
	}
	for _, ball := range made.Horizons {
		holes = append(holes, Opening{ID: ball.ID, At: ball.At,
			Radius: ball.Opening()})
	}
	for _, counter := range made.Counters {
		row := float64(counter.Drums) * counter.Wide
		holes = append(holes, Opening{ID: counter.ID, At: counter.At,
			Wide: row, Tall: counter.Tall})
	}
	for _, inset := range made.Insets {
		hole := Opening{ID: inset.Of.Name, At: inset.At}
		if box := inset.Of.Case; box.Radius != 0 {
			hole.Radius = box.Radius
		} else {
			hole.Wide, hole.Tall = box.Width, box.Height
		}
		holes = append(holes, hole)
	}
	return holes
}

// windowWithin is an ErrCluster when a horizon's Window is above its
// Radius. A Window that is not finite is refused by its own check.
func (c *checker) windowWithin(what string, ball Horizon) error {
	if ball.Window > ball.Radius {
		return refuse("%s's Window %v is above its Radius %v", what,
			ball.Window, ball.Radius)
	}
	return nil
}

// Opening is the radius of the opening the ball is seen through, in
// millimetres: its Window, or HorizonWindow of its Radius when the
// Window is nought.
func (ball Horizon) Opening() float64 {
	if ball.Window == 0 {
		return ball.Radius * HorizonWindow
	}
	return ball.Window
}

// Proud is how far the ball's cap stands in front of the back of the
// face plate, in millimetres, when the ball is as far forward as its
// opening lets it come: where the ball, cut by the plane of the
// plate's back, is a circle of the opening's radius. That is the
// ball's radius less the root of its radius squared less the
// opening's radius squared.
//
// A ball whose opening is as wide as itself stands proud by its whole
// radius. A ball that does not validate is proud by nought.
func (ball Horizon) Proud() float64 {
	r, w := ball.Radius, ball.Window
	if !(r > 0) || math.IsInf(r, 0) || !(w >= 0) || w > r {
		return 0
	}
	window := ball.Opening()
	return r - math.Sqrt(r*r-window*window)
}

// Lighting is an instrument's own light: its printed marks and its
// needles made to shine, as a panel gauge's do at night. Level is how
// brightly, as a multiple of the colour that shines, in the units a
// display's lit region shines in; nought is no light at all.
//
// Role is the colour role everything shines in, as red panel lighting
// is one colour whatever the paint. With no Role each mark and each
// needle shines in its own colour.
type Lighting struct {
	Level float64 `yaml:"level,omitempty"`
	Role  string  `yaml:"role,omitempty"`
}

// Lit is the lighting an instrument set into another has: its own
// when that has a Level, and otherwise the outer instrument's, so
// that a gauge and the smaller ones set into it light together
// unless one says otherwise.
func (light Lighting) Lit(outer Lighting) Lighting {
	if light.Level > 0 {
		return light
	}
	return outer
}

// Chart is a strip of map run behind a window and lit from behind,
// as the film of a map projector is: the instrument a pilot followed
// a planned route on before there were screens. The strip is as wide
// as the window and Long from its start to its end; the window shows
// a piece of it Tall high, and Signal says how far along the strip
// the bottom of the window is, in the strip's own units.
//
// Per is how many millimetres of strip one unit of the signal is. A
// signal below nought shows the strip's start, and one past the end
// shows its end: the strip is held at both.
//
// What is drawn on the strip is in the strip's own plane, x across
// from its middle and y along from its start, in millimetres. Lines
// are the route and whatever else is ruled on it; Marks are round
// spots, as turning points are; and Words are its lettering.
//
// Grid, when above nought, rules a line across the strip and a line
// along it every so many millimetres, from the strip's start and from
// its middle, in the ink, half as wide as GridStroke, which says how
// wide a full stroke is. A word is drawn over a mark, a mark over a
// line and a line over the grid.
//
// Ground is the colour role of the strip and Ink that of what is
// drawn with no role of its own, the face and ink roles when empty.
//
// Glow is how brightly the lamp behind the strip shines through it,
// in the units a Lighting's Level is in: the whole of what the
// window shows shines, ground and ink alike, each in its own colour
// times the Glow. With no Glow the projector is off and the strip is
// seen by the room's light alone.
type Chart struct {
	ID         string        `yaml:"id,omitempty"`
	Signal     string        `yaml:"signal,omitempty"`
	Per        float64       `yaml:"per,omitempty"`
	At         artwork.Point `yaml:"at,omitempty"`
	Wide       float64       `yaml:"wide,omitempty"`
	Tall       float64       `yaml:"tall,omitempty"`
	Long       float64       `yaml:"long,omitempty"`
	Lines      []ChartLine   `yaml:"lines,omitempty"`
	Marks      []ChartMark   `yaml:"marks,omitempty"`
	Words      []Word        `yaml:"words,omitempty"`
	Grid       float64       `yaml:"grid,omitempty"`
	GridStroke float64       `yaml:"grid-stroke,omitempty"`
	Ground     string        `yaml:"ground,omitempty"`
	Ink        string        `yaml:"ink,omitempty"`
	Glow       float64       `yaml:"glow,omitempty"`
}

// ChartLine is one straight line ruled on a chart's strip, from one
// place to another, Stroke wide, in a colour role, the chart's ink
// when empty. A route is a run of them, end to end.
type ChartLine struct {
	From   artwork.Point `yaml:"from,omitempty"`
	To     artwork.Point `yaml:"to,omitempty"`
	Stroke float64       `yaml:"stroke,omitempty"`
	Role   string        `yaml:"role,omitempty"`
}

// ChartMark is one round spot on a chart's strip: a disc of a
// radius at a place, in a colour role, the chart's ink when empty.
type ChartMark struct {
	At     artwork.Point `yaml:"at,omitempty"`
	Radius float64       `yaml:"radius,omitempty"`
	Role   string        `yaml:"role,omitempty"`
}

// Run is how far along its strip a chart shows at a value of its
// signal, in millimetres from the strip's start to the bottom of the
// window: the value times Per, held to nought at least and to Long
// less Tall at most.
func (chart Chart) Run(value float64) float64 {
	return min(max(value*chart.Per, 0), chart.Long-chart.Tall)
}

// chartRun is a chart's mover: not turned, and moved up y, in metres, by
// the chart's Run of its signal's value at the time asked.
type chartRun struct {
	chart Chart
	of    signal.Signal
}

// At is the pose at a time: the strip's Run of the signal's value then,
// in metres up y, and no turn. It reads the signal at that time alone.
func (run chartRun) At(t time.Duration) maths.Subspace {
	up := maths.V(0, run.chart.Run(run.of.At(t))/millimetresPerMetre, 0)
	return maths.NewSubspace(up, maths.Identity, 1)
}
