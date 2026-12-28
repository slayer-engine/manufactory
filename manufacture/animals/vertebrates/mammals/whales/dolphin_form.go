package whales

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals"
	"github.com/slayer-engine/scrith/maths"
)

// DolphinForm is a beaked dolphin's shape and marks, as a row of the book.
// Every length in it is in hundredths of the animal's own, so that one row
// makes an animal of any size: places along the body are measured from the
// snout back to the notch of the flukes, heights from the body's own middle
// line, widths from its midline out.
type DolphinForm struct {
	// Middle is where the middle of its mass is, along the body.
	Middle float64 `yaml:"middle"`
	// Body is its sections from the forehead back, and Beak the beak's: along,
	// top, bottom, half width, height of the widest place, and how square it
	// is, 2 for round, less for a keel.
	Body [][6]float64 `yaml:"body"`
	Beak [][6]float64 `yaml:"beak"`
	// Mouth, Eye and Blowhole are what the head has in it.
	Mouth    DolphinMouth    `yaml:"mouth"`
	Eye      DolphinEye      `yaml:"eye"`
	Blowhole DolphinBlowhole `yaml:"blowhole"`
	// Fin, Flukes and Flippers are what it swims and steers by.
	Fin      DolphinFin     `yaml:"fin"`
	Flukes   DolphinFlukes  `yaml:"flukes"`
	Flippers DolphinFlipper `yaml:"flippers"`
	// Back is how many bones the neck, chest, loin and tail have.
	Back [4]int `yaml:"back"`
	// Bends is how far each of those bends in all, in degrees: up or down,
	// then to either side.
	Bends [4][2]float64 `yaml:"bends"`
	// Hinge is where the flukes begin to pitch by themselves, along the body.
	Hinge float64 `yaml:"hinge"`
	// Marks is where its colours lie, and Colours what they are.
	Marks   DolphinMarks   `yaml:"marks"`
	Colours DolphinColours `yaml:"colours"`
}

// DolphinMouth is the line of the mouth, from its corner to the beak's tip,
// each along and height, and how many teeth each side of each jaw has.
type DolphinMouth struct {
	Corner [2]float64 `yaml:"corner"`
	Tip    [2]float64 `yaml:"tip"`
	Teeth  int        `yaml:"teeth"`
}

// DolphinEye is where the eye is, along and height, and its ball's radius.
type DolphinEye struct {
	At     [2]float64 `yaml:"at"`
	Radius float64    `yaml:"radius"`
}

// DolphinBlowhole is where it is along the top of the head, and half its
// width.
type DolphinBlowhole struct {
	At   float64 `yaml:"at"`
	Half float64 `yaml:"half"`
}

// DolphinFin is the fin on the back: where its front and back edges leave
// the body, how high its foot and its tip are, how far along the tip is, how
// late its front edge sweeps back, how hollow its back edge is, and its half
// thickness.
type DolphinFin struct {
	Front  float64 `yaml:"front"`
	Back   float64 `yaml:"back"`
	Foot   float64 `yaml:"foot"`
	High   float64 `yaml:"high"`
	Tip    float64 `yaml:"tip"`
	Sweep  float64 `yaml:"sweep"`
	Hollow float64 `yaml:"hollow"`
	Thick  float64 `yaml:"thick"`
}

// DolphinFlukes is the tail: as a fin that lies flat, its foot the midline
// and its tip half the span out; Level is its height, and Notch how deep the
// cut in the middle of its back edge is, and half how wide.
type DolphinFlukes struct {
	Front  float64    `yaml:"front"`
	Back   float64    `yaml:"back"`
	Span   float64    `yaml:"span"`
	Tip    float64    `yaml:"tip"`
	Level  float64    `yaml:"level"`
	Sweep  float64    `yaml:"sweep"`
	Hollow float64    `yaml:"hollow"`
	Notch  [2]float64 `yaml:"notch"`
	Thick  float64    `yaml:"thick"`
}

// DolphinFlipper is the right flipper; the left is its mirror. Root is the
// middle of its root, along, height and out from the midline; Toward the way
// it lies at rest, back, up and out; Long its length, Wide its root from
// front to back, Trail how far its tip lies behind its own middle line.
type DolphinFlipper struct {
	Root   [3]float64 `yaml:"root"`
	Toward [3]float64 `yaml:"toward"`
	Long   float64    `yaml:"long"`
	Wide   float64    `yaml:"wide"`
	Trail  float64    `yaml:"trail"`
	Sweep  float64    `yaml:"sweep"`
	Hollow float64    `yaml:"hollow"`
	Thick  float64    `yaml:"thick"`
}

// DolphinMarks is where the colours meet. A line is points along the body
// and up it: minus one is the middle of the belly, one the middle of the
// back. Above Cape is the cape; between Cape and Belly the flank, which
// changes from its front colour to its rear one at Cross; under Belly, white.
type DolphinMarks struct {
	Cape      [][2]float64    `yaml:"cape"`
	CapeSoft  float64         `yaml:"cape-soft"`
	Belly     [][2]float64    `yaml:"belly"`
	BellySoft float64         `yaml:"belly-soft"`
	Cross     float64         `yaml:"cross"`
	CrossSoft float64         `yaml:"cross-soft"`
	Stripes   []DolphinStripe `yaml:"stripes"`
	Lips      float64         `yaml:"lips"`
	FinPale   float64         `yaml:"fin-pale"`
	Mottle    float64         `yaml:"mottle"`
}

// DolphinStripe is a dark line on each flank through points along, up, and
// half its width there, and how dark it is, up to one.
type DolphinStripe struct {
	Through [][3]float64 `yaml:"through"`
	Soft    float64      `yaml:"soft"`
	Dark    float64      `yaml:"dark"`
}

// DolphinColours are the reflectances of its skin, its mouth and its eyes,
// dry: the wet over them is a layer of its own, told by the row's satin.
type DolphinColours struct {
	Cape, Front, Rear, Belly, Stripe, Mouth, Tooth, Scar, Iris, Pupil maths.Light
}

// dolphinLeastRows is the fewest sections that make a body or a beak.
const dolphinLeastRows = 4

// check refuses a form that cannot be built, saying which part of it.
func (form *DolphinForm) check() error {
	for _, part := range []struct {
		name string
		rows [][6]float64
	}{{"body", form.Body}, {"beak", form.Beak}} {
		if err := checkSections(part.name, part.rows); err != nil {
			return err
		}
	}
	marks := form.Marks
	for name, line := range map[string][][2]float64{"cape": marks.Cape,
		"belly": marks.Belly} {
		if len(line) < 2 || !rising(line) {
			return fmt.Errorf("marks: %s needs points that go back along "+
				"the body", name)
		}
	}
	for i, stripe := range marks.Stripes {
		if len(stripe.Through) < 2 {
			return fmt.Errorf("marks: stripe %d needs two points", i+1)
		}
	}
	return form.checkParts()
}

// rising is whether each point of a line is further along than the last.
func rising(line [][2]float64) bool {
	for i := 1; i < len(line); i++ {
		if !(line[i][0] > line[i-1][0]) {
			return false
		}
	}
	return true
}

// checkSections refuses sections that are too few, out of order or empty.
func checkSections(name string, rows [][6]float64) error {
	if len(rows) < dolphinLeastRows {
		return fmt.Errorf("%s needs %d sections or more", name, dolphinLeastRows)
	}
	for i, row := range rows {
		top, bottom, wide, middle, corner := row[1], row[2], row[3], row[4], row[5]
		if !(wide > 0 && top > middle && middle > bottom && corner >= 1) ||
			(i > 0 && !(row[0] > rows[i-1][0])) {
			return fmt.Errorf("%s section %d: along must grow, half width be "+
				"over nought, its widest place lie between top and bottom, and "+
				"its corner be 1 or more", name, i+1)
		}
	}
	return nil
}

// checkParts refuses fins, a back or a head with a number that makes none.
func (form *DolphinForm) checkParts() error {
	fin, tail, flipper := form.Fin, form.Flukes, form.Flippers
	switch {
	case !(fin.High > fin.Foot && fin.Back > fin.Front && fin.Thick > 0 && fin.Sweep >= 1):
		return fmt.Errorf("fin: high over foot, back behind front, a sweep of 1 or more")
	case !(tail.Span > 0 && tail.Back > tail.Front && tail.Thick > 0 && tail.Sweep >= 1 && tail.Notch[1] > 0):
		return fmt.Errorf("flukes: a span, back behind front, a sweep of 1 or more, a notch")
	case !(flipper.Long > 0 && flipper.Wide > 0 && flipper.Thick > 0 && flipper.Sweep >= 1):
		return fmt.Errorf("flippers: long, wide and thick over nought, a sweep of 1 or more")
	case !(form.Eye.Radius > 0 && form.Blowhole.Half > 0 && form.Mouth.Corner[0] > form.Mouth.Tip[0]):
		return fmt.Errorf("head: an eye, a blowhole, and a mouth whose corner is behind its tip")
	}
	for i, count := range form.Back {
		if count < 1 || !(form.Bends[i][0] > 0 && form.Bends[i][1] > 0) {
			return fmt.Errorf("back: each of neck, chest, loin and tail has bones and bends")
		}
	}
	return nil
}

// DolphinSelf is what makes one dolphin somebody: laid over its species'
// form without cutting its skin again.
type DolphinSelf struct {
	// Fin is its fin against the species': how high, one the same; how far
	// its tip leans back, in hundredths; and the nicks in its back edge.
	Fin DolphinOwnFin `yaml:"fin"`
	// Dark is how dark its dark parts are, one the same as the species.
	Dark float64 `yaml:"dark"`
	// Tan is how strong the colour of its front patch is, one the same.
	Tan float64 `yaml:"tan"`
	// Shift is how far its flank's lines are moved up, in shares.
	Shift float64 `yaml:"shift"`
	// Scars are the marks others and the sea have left on it.
	Scars []DolphinScar `yaml:"scars"`
}

// DolphinOwnFin is one animal's fin: see DolphinSelf. A nick is how far up
// the fin, from nought to one, how deep, and half how wide, in hundredths.
type DolphinOwnFin struct {
	Height float64      `yaml:"height"`
	Lean   float64      `yaml:"lean"`
	Nicks  [][3]float64 `yaml:"nicks"`
}

// DolphinScar is healed skin on one flank: lines side by side, as another
// dolphin's teeth leave, or one line for a scratch. From and To are along
// the body and up it; Wide is half a line's width and Gap how far apart the
// lines are, in hundredths; Pale is how much of the skin's colour has gone.
type DolphinScar struct {
	Side  string     `yaml:"side"`
	From  [2]float64 `yaml:"from"`
	To    [2]float64 `yaml:"to"`
	Lines int        `yaml:"lines"`
	Wide  float64    `yaml:"wide"`
	Gap   float64    `yaml:"gap"`
	Pale  float64    `yaml:"pale"`
}

// The most that makes one dolphin unlike its kind. Chosen: past these it
// would be another kind, or hurt.
const (
	selfFinMost  = 1.5 // times the species' fin
	selfFinLeast = .5
	selfLeanMost = 6.0 // hundredths
	selfNicks    = 12  // nicks in a fin
	selfScars    = 64  // scars on a skin
	selfLines    = 9   // lines in one scar
)

// check refuses an animal too unlike its kind, or a scar on no side.
func (own *DolphinSelf) check() error {
	fin := own.Fin
	if fin.Height != 0 && (fin.Height < selfFinLeast || fin.Height > selfFinMost) {
		return fmt.Errorf("fin: height is times the species', %g to %g",
			selfFinLeast, selfFinMost)
	}
	if math.Abs(fin.Lean) > selfLeanMost || len(fin.Nicks) > selfNicks ||
		len(own.Scars) > selfScars {
		return fmt.Errorf("fin or scars: lean at most %g, %d nicks, %d scars",
			selfLeanMost, selfNicks, selfScars)
	}
	for i, nick := range fin.Nicks {
		if !(nick[2] > 0) {
			return fmt.Errorf("fin: nick %d needs a width over nought", i+1)
		}
	}
	for i, scar := range own.Scars {
		if (scar.Side != "left" && scar.Side != "right") || scar.Lines < 1 ||
			scar.Lines > selfLines || !(scar.Wide > 0) {
			return fmt.Errorf("scar %d: side is left or right, lines 1 to %d, "+
				"wide over nought", i+1, selfLines)
		}
	}
	return nil
}

// dolphinCurve is a smooth line through points, by the slope its neighbours
// give each one, held at its ends.
type dolphinCurve struct{ at, value []float64 }

// slope is the slope at point i, across its neighbours.
func (curve dolphinCurve) slope(i int) float64 {
	low, high := max(i-1, 0), min(i+1, len(curve.at)-1)
	return (curve.value[high] - curve.value[low]) /
		(curve.at[high] - curve.at[low])
}

// read is the line's value at a place.
func (curve dolphinCurve) read(x float64) float64 {
	last := len(curve.at) - 1
	if x <= curve.at[0] {
		return curve.value[0]
	}
	if x >= curve.at[last] {
		return curve.value[last]
	}
	i := 0
	for x > curve.at[i+1] {
		i++
	}
	return mammals.Hermite(curve.at[i], curve.at[i+1], curve.value[i],
		curve.value[i+1], curve.slope(i), curve.slope(i+1), x)
}

// markCurve is the curve through a mark's points.
func markCurve(line [][2]float64) dolphinCurve {
	var curve dolphinCurve
	for _, point := range line {
		curve.at = append(curve.at, point[0])
		curve.value = append(curve.value, point[1])
	}
	return curve
}
