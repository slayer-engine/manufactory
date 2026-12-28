package larder

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/typography"
	"gopkg.in/yaml.v3"
)

// Label is what a jar or a tin says on it. There is no blank one: a label with
// no art is refused.
type Label struct {
	// Art is a row of labels.yaml: its paper, its border and where things go.
	Art string `yaml:"art"`
	// Words are its lines, where the art leaves them to be said: $1, $2.
	Words []string `yaml:"words"`
	// Picture is the drawing on it, where the art leaves that to be said.
	Picture string `yaml:"picture"`
	// Inks changes one ink for another, by name, all over the label.
	Inks map[string]string `yaml:"inks"`
}

// mark is one shape of a drawing, in a square a hundred on a side.
type mark struct {
	Ink   string
	Loop  [][2]float64 // filled, its corners rounded into a curve
	Line  [][2]float64 // a stroke
	Dot   [3]float64   // across, up and radius
	Wide  float64      // the stroke's width
	Taper bool         // narrows to nothing at its end
	Sharp bool         // straight from place to place
	Round int          // copies in a circle
	About [2]float64   // the circle's middle
}

// put is a drawing set on a label, its middle at a place, in millimetres.
type put struct {
	Drawing string
	At      [2]float64
	Size    float64
	Turn    float64 // degrees
	Mirror  bool
}

// line is a line of words, set about a place. High is a capital's height.
type line struct {
	Words, Ink string
	Font       string // hand, or one of go's own
	At         [2]float64
	High       float64
	Slope      float64 // degrees
	Space      float64 // between letters, as a share of their height
	Most       float64 // as wide as it may be; it is set smaller to fit
}

// art is how a label is laid out, in millimetres from its lower left.
type art struct {
	Size   [2]float64
	Ground string
	Tiled  bool // it goes round and round a tin
	Edges  []struct {
		Ink          string
		In, Wide     float64
		Corner       float64
		Hollowed     bool // its corners bitten out, as an old label's are
		Filled, Oval bool
	}
	Puts  []put
	Lines []line
}

// labelBook is labels.yaml.
type labelBook struct {
	Inks     map[string][3]float64
	Drawings map[string][]mark
	Arts     map[string]art
	Hand     map[string]struct {
		Wide    float64
		Strokes []string
	}
}

//go:embed labels.yaml
var labelRows []byte

// labels is the book, read once.
var labels = sync.OnceValues(func() (labelBook, error) {
	var book labelBook
	err := strictly(labelRows, &book)
	return book, err
})

// strictly reads a book and refuses a word it does not know.
func strictly(rows []byte, into any) error {
	reader := yaml.NewDecoder(bytes.NewReader(rows))
	reader.KnownFields(true)
	return reader.Decode(into)
}

// Arts are the names of the labels there are.
func Arts() []string {
	book, err := labels()
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book.Arts))
}

// Drawings are the names of the pictures a label may have.
func Drawings() []string {
	book, err := labels()
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book.Drawings))
}

// printer sets one label.
type printer struct {
	label  Label
	book   labelBook
	art    art
	proof  *proof
	faults []error
}

// Check says what is wrong with a label without keeping it.
func (label Label) Check() error {
	_, err := label.setting()
	return err
}

// key names a label by all that is on it.
func (label Label) key() string {
	swaps := make([]string, 0, len(label.Inks))
	for _, from := range slices.Sorted(maps.Keys(label.Inks)) {
		swaps = append(swaps, from+" "+label.Inks[from])
	}
	return strings.Join([]string{label.Art, strings.Join(label.Words, "|"),
		label.Picture, strings.Join(swaps, "|")}, "/")
}

// printedLabels keeps each label by its key once it has been printed: one
// shelf has forty alike.
var printedLabels sync.Map

// oncePrinted is a label that is printed the first time it is wanted.
type oncePrinted struct {
	once  sync.Once
	print *Print
	err   error
}

// setting is the label printed, or what is wrong with it.
func (label Label) setting() (*Print, error) {
	found, _ := printedLabels.LoadOrStore(label.key(), &oncePrinted{})
	one := found.(*oncePrinted)
	one.once.Do(func() { one.print, one.err = label.print() })
	return one.print, one.err
}

// print sets the label.
func (label Label) print() (*Print, error) {
	book, err := labels()
	if err != nil {
		return nil, err
	}
	laid, known := book.Arts[label.Art]
	if !known {
		return nil, fmt.Errorf("%w: a label's art %q is not one of %s",
			ErrLarder, label.Art, strings.Join(Arts(), ", "))
	}
	by := &printer{label: label, book: book, art: laid}
	by.proof = newProof(laid.Size[0], laid.Size[1], by.ink(laid.Ground))
	by.edges()
	for _, one := range laid.Puts {
		by.draw(one)
	}
	for _, one := range laid.Lines {
		by.write(one)
	}
	return by.proof.printed(laid.Tiled, by.ink(laid.Ground)),
		errors.Join(by.faults...)
}

// fault keeps something wrong with the label.
func (by *printer) fault(format string, about ...any) {
	by.faults = append(by.faults, fmt.Errorf("%w: label %q: "+format,
		append([]any{ErrLarder, by.label.Art}, about...)...))
}

// ink is an ink by its name, or what the label has in its place.
func (by *printer) ink(name string) maths.Light {
	if other, swapped := by.label.Inks[name]; swapped {
		name = other
	}
	colour, known := by.book.Inks[name]
	if !known {
		by.fault("ink %q is not one of %s", name,
			strings.Join(slices.Sorted(maps.Keys(by.book.Inks)), ", "))
	}
	return light(colour)
}

// edges draws the label's borders and panels, one inside another.
func (by *printer) edges() {
	for _, one := range by.art.Edges {
		wide, high := by.art.Size[0]-2*one.In, by.art.Size[1]-2*one.In
		plan := Plan{Wide: wide / 2, Deep: high / 2, Corner: one.Corner}
		if one.Oval {
			plan.Corner = min(wide, high) / 2
		}
		loop := plan.loop(by.art.Size, one.Hollowed)
		if one.Filled {
			by.proof.fill([][][2]float64{loop}, by.ink(one.Ink))
			continue
		}
		by.proof.stroke(append(loop, loop[0]), plainPen(one.Wide),
			by.ink(one.Ink))
	}
}

// loop is a plan drawn on a label of a size, its corners bitten out or not.
func (plan Plan) loop(size [2]float64, hollowed bool) [][2]float64 {
	var loop [][2]float64
	for _, here := range plan.stations() {
		p := plan.at(here, 0)
		if hollowed {
			// a quarter circle about the corner itself, the other way
			turn := [2]float64{here.out[1], here.out[0]}
			for axis := range p {
				hand := math.Copysign(1, here.middle[axis])
				p[axis] = here.middle[axis] + hand*plan.Corner*
					(1-math.Abs(turn[axis]))
			}
		}
		loop = append(loop, [2]float64{p[0] + size[0]/2, p[1] + size[1]/2})
	}
	return loop
}

// plainPen is a pen of one width.
func plainPen(wide float64) func(float64, [2]float64) float64 {
	return func(float64, [2]float64) float64 { return wide }
}

// draw sets a drawing on the label.
func (by *printer) draw(one put) {
	name := one.Drawing
	if name == "$" {
		name = by.label.Picture
	}
	marks, known := by.book.Drawings[name]
	if !known {
		by.fault("picture %q is not one of %s", name,
			strings.Join(Drawings(), ", "))
		return
	}
	for _, each := range marks {
		for copied := range max(1, each.Round) {
			turn := fullTurn * float64(copied) / float64(max(1, each.Round))
			by.mark(each, one.places(turn, each.About), one.Size/100)
		}
	}
}

// places is how a drawing's places come to be on the label.
func (one put) places(turn float64, about [2]float64) func([2]float64,
) [2]float64 {
	return func(p [2]float64) [2]float64 {
		sine, cosine := math.Sincos(turn)
		x, y := p[0]-about[0], p[1]-about[1]
		x, y = about[0]+x*cosine-y*sine-50, about[1]+x*sine+y*cosine-50
		if one.Mirror {
			x = -x
		}
		sine, cosine = math.Sincos(one.Turn * maths.Degree)
		scale := one.Size / 100
		return [2]float64{one.At[0] + scale*(x*cosine-y*sine),
			one.At[1] + scale*(x*sine+y*cosine)}
	}
}

// mark inks one shape of a drawing.
func (by *printer) mark(one mark, at func([2]float64) [2]float64,
	scale float64) {
	colour := by.ink(one.Ink)
	moved := func(line [][2]float64, closed bool) [][2]float64 {
		made := make([][2]float64, len(line))
		for i, p := range line {
			made[i] = at(p)
		}
		if one.Sharp {
			return made
		}
		return smoothed(made, closed)
	}
	switch {
	case len(one.Loop) > 2:
		by.proof.fill([][][2]float64{moved(one.Loop, true)}, colour)
	case len(one.Line) > 1:
		wide := one.Wide * scale
		by.proof.stroke(moved(one.Line, false), func(share float64,
			_ [2]float64) float64 {
			if one.Taper {
				return wide * (1 - .92*share*share)
			}
			return wide
		}, colour)
	case one.Dot[2] > 0:
		middle := at([2]float64{one.Dot[0], one.Dot[1]})
		by.proof.stroke([][2]float64{middle, middle},
			plainPen(2*one.Dot[2]*scale), colour)
	default:
		by.fault("a mark is a loop, a line or a dot")
	}
}

// write sets a line of words, smaller if there is no room for it.
func (by *printer) write(one line) {
	words := one.Words
	if number, asked := strings.CutPrefix(words, "$"); asked {
		which, err := strconv.Atoi(number)
		if err != nil || which < 1 {
			by.fault("a line asks for %q", words)
			return
		}
		if which > len(by.label.Words) {
			if which == 1 {
				by.fault("it wants words: what is in it")
			}
			return
		}
		words = by.label.Words[which-1]
	}
	const least = .55 // smaller than this it cannot be read beside the rest
	letters, wide := by.lettered(one, words)
	most := one.Most
	if most <= 0 {
		most = by.art.Size[0] - 4
	}
	fit := min(1, most/wide)
	if fit < least {
		by.fault("%q is too long: it would be %.0f mm wide in %.0f", words,
			wide, most)
		return
	}
	sine, cosine := math.Sincos(one.Slope * maths.Degree)
	for _, letter := range letters {
		letter(func(p [2]float64) [2]float64 {
			x, y := (p[0]-wide/2)*fit, p[1]*fit
			return [2]float64{one.At[0] + x*cosine - y*sine,
				one.At[1] + x*sine + y*cosine}
		}, fit)
	}
}

// setLetter inks one letter, wherever the line puts it.
type setLetter func(at func([2]float64) [2]float64, fit float64)

// lettered is a line's letters and how wide it is, in millimetres.
func (by *printer) lettered(one line, words string) ([]setLetter, float64) {
	if one.Font == "hand" {
		return by.penned(one, words)
	}
	const capital = .72 // of an em, in go's fonts
	colour := by.ink(one.Ink)
	face, err := typography.Named(one.Font, "")
	if err != nil {
		by.fault("%v", err)
		return nil, 1
	}
	var letters []setLetter
	pen, size := 0.0, one.High/capital
	for _, letter := range words {
		alone := typography.Text{Words: string(letter), Size: size}
		drawn, err := typography.Outlines(face, alone)
		glyph, missing := face.Index(letter)
		if err != nil || missing != nil {
			by.fault("%q: %v", string(letter), errors.Join(err, missing))
			return nil, 1
		}
		step, err := face.Advance(glyph)
		if err != nil {
			by.fault("%q: %v", string(letter), err)
			return nil, 1
		}
		wide := step * size / face.Units()
		letters = append(letters, by.outlined(drawn, pen+wide/2, colour))
		pen += wide + one.Space*one.High
	}
	return letters, max(pen-one.Space*one.High, 1e-6)
}

// outlined inks a letter's outline about a place along the line.
func (by *printer) outlined(drawn []typography.Outline, middle float64,
	colour maths.Light) setLetter {
	return func(at func([2]float64) [2]float64, _ float64) {
		var loops [][][2]float64
		for _, letter := range drawn {
			for _, ring := range letter.Rings {
				loop := make([][2]float64, len(ring))
				for i, p := range ring {
					loop[i] = at([2]float64{middle + letter.At.X + p.X,
						letter.At.Y + p.Y})
				}
				loops = append(loops, loop)
			}
		}
		if len(loops) > 0 {
			by.proof.fill(loops, colour)
		}
	}
}

// Sheet is the label as paint, for a skin of a size in metres.
func (label Label) Sheet(wide, high float64) (*Print, error) {
	kept, err := label.setting()
	if err != nil {
		return nil, err
	}
	return kept.over(wide, high), nil
}

// Material is the label as a material, on paper or on tin.
func (label Label) Material(wide, high float64, lacquered bool) (
	*thing.Material, error) {
	paint, err := label.Sheet(wide, high)
	if err != nil {
		return nil, err
	}
	made := &thing.Material{Name: "label " + label.key(), Texture: paint,
		Colour: paint.ground, Gloss: .08, Index: 1.4}
	if lacquered {
		made.Name += ", lacquered"
		made.Gloss, made.Index, made.Satin = .9, 1.5, .22
	}
	return made, nil
}
