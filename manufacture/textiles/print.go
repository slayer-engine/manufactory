package textiles

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"math"
	"path"
	"strings"
	"sync"

	"github.com/slayer-engine/scrith/maths/noise"
	"gopkg.in/yaml.v3"
)

// ErrPrint is a print there is not, or one that cannot be drawn.
var ErrPrint = errors.New("wardrobe/textiles: no such print")

// Print is a pattern on a cloth: shapes laid on a ground, over and over. It
// is printed before the cloth is cut, so it breaks where two pieces are sewn.
// All sizes are metres and all angles degrees; up is up the piece.
type Print struct {
	Name string `yaml:"-"`
	Says string `yaml:"says"`
	// Repeat is how far across and up it is before it comes again.
	Repeat [2]float64 `yaml:"repeat"`
	Ground Colour     `yaml:"ground"`
	// Motifs are the things drawn, each the shapes it is made of from the
	// lowest up, and Placed is where they are in one repeat.
	Motifs map[string][]Mark `yaml:"motifs"`
	Placed []Placed          `yaml:"placed"`
	// Scales has the ground pressed all over, as leather is.
	Scales *Scales `yaml:"scales"`
	// Ripstop has a thicker thread woven in every so far, both ways.
	Ripstop *Ripstop `yaml:"ripstop"`
	laid    []laid
}

// Ripstop is a thread of another colour, so far apart and so wide.
type Ripstop struct {
	Apart  float64 `yaml:"apart"`
	Wide   float64 `yaml:"wide"`
	Colour Colour  `yaml:"colour"`
}

// colour is the cloth's at a place, over its own colour.
func (one *Ripstop) colour(own Colour, x, y float64) Colour {
	off := func(at float64) float64 { return math.Abs(at - one.Apart*math.Round(at/one.Apart)) }
	return own.toward(one.Colour, 1.5-min(off(x), off(y))/(one.Wide/2))
}

// Scales are pressed into a leather in rows, each beside the gaps of the last
// and no two alike: about so long across and so high up, dark in the grooves
// and paler where each stands highest.
type Scales struct {
	Long   float64 `yaml:"long"`
	High   float64 `yaml:"high"`
	Groove Colour  `yaml:"groove"`
	Crown  Colour  `yaml:"crown"`
}

// colour is a pressed leather's at a place, over its own colour.
func (one *Scales) colour(own Colour, x, y float64) Colour {
	const odd, wide = .30, .17 // of a scale: how far one is out of its row, and a groove's width
	row := math.Floor(y / one.High)
	nearest, next := math.Inf(1), math.Inf(1)
	for up := row - 1; up <= row+1; up++ {
		half := math.Mod(math.Abs(up), 2) / 2
		column := math.Floor(x/one.Long - half)
		for across := column - 1; across <= column+1; across++ {
			u := x/one.Long - half - across - .5 - odd*noise.Gradient(79, across*3.7+.31, up*2.9+.17, 0)
			v := y/one.High - up - .5 - odd*noise.Gradient(83, across*2.3+.53, up*3.1+.71, 0)
			// a scale's corners are blunt: between an oval and a box
			far := math.Pow(math.Pow(math.Abs(u), 3)+math.Pow(math.Abs(v), 3), 1./3)
			switch {
			case far < nearest:
				nearest, next = far, nearest
			case far < next:
				next = far
			}
		}
	}
	in := next - nearest
	return one.Groove.toward(own, in/wide).toward(one.Crown, (in-wide)/(1-wide)*.8)
}

// Placed is one motif in the repeat.
type Placed struct {
	Motif string     `yaml:"motif"`
	At    [2]float64 `yaml:"at"`
	Size  float64    `yaml:"size"`
	Turn  float64    `yaml:"turn"`
	// Flip has it face the other way.
	Flip bool `yaml:"flip"`
}

// Mark is one shape of a motif. What is set says which it is: petals round a
// middle, a disc, a star, seeds over a disc, a leaf between two places, a blob
// inside a smooth line, or a stroke along one.
type Mark struct {
	Petals int     `yaml:"petals"`
	From   float64 `yaml:"from"`
	To     float64 `yaml:"to"`
	Turn   float64 `yaml:"turn"`
	Disc   float64 `yaml:"disc"`
	// Star is how far out the five points of one go.
	Star  float64 `yaml:"star"`
	Seeds int     `yaml:"seeds"`
	// At is the middle of a disc, or of petals, when it is not the motif's.
	At     [2]float64   `yaml:"at"`
	Leaf   [][2]float64 `yaml:"leaf"`
	Blob   [][2]float64 `yaml:"blob"`
	Stroke [][2]float64 `yaml:"stroke"`
	// Wide is a petal's or a leaf's, or a stroke's at its two ends.
	Wide Widths `yaml:"wide"`
	// Colour is its own, and Shade what it goes to at the tip, or at a
	// blob's foot; Vein is a leaf's.
	Colour Colour  `yaml:"colour"`
	Shade  *Colour `yaml:"shade"`
	Vein   *Colour `yaml:"vein"`
	// Brush lays petals or a leaf on in streaks in place of Colour, and Line
	// is ink over them. With a Line alone there is no paint under it.
	Brush *Brush `yaml:"brush"`
	Line  *Line  `yaml:"line"`
	run   [][2]float64
}

// Widths is one width, or a list of them.
type Widths []float64

// UnmarshalYAML reads either.
func (wide *Widths) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.SequenceNode {
		var all []float64
		err := node.Decode(&all)
		*wide = all
		return err
	}
	*wide = make(Widths, 1)
	return node.Decode(&(*wide)[0])
}

// laid is a motif where it is printed, ready to be looked up.
type laid struct {
	Placed
	marks        []Mark
	sine, cosine float64
	reach        float64
}

// The print's own roughness: ink on cloth has no ruled edge. Picked.
const (
	inkWander = .0007 // metres an edge wanders
	inkOver   = 170.  // wanders to a metre
	inkUneven = .09   // how unevenly ink takes
	markSteps = 10    // places to each step of a smooth line
)

// Check makes a print ready, or refuses it.
func (print *Print) Check() error {
	if !(print.Repeat[0] > .01 && print.Repeat[1] > .01 && max(print.Repeat[0], print.Repeat[1]) < 3) {
		return fmt.Errorf("%w: %s repeats every %v metres", ErrPrint, print.Name, print.Repeat)
	}
	for _, one := range print.Placed {
		marks, known := print.Motifs[one.Motif]
		if !known {
			return fmt.Errorf("%w: %s places %q, which is not drawn", ErrPrint, print.Name, one.Motif)
		}
		if one.Size == 0 {
			one.Size = 1
		}
		put := laid{Placed: one}
		put.sine, put.cosine = math.Sincos(one.Turn * math.Pi / 180)
		for _, mark := range marks {
			made, reach, err := mark.ready()
			if err != nil {
				return fmt.Errorf("%s, %s: %w", print.Name, one.Motif, err)
			}
			put.marks = append(put.marks, made)
			put.reach = max(put.reach, reach*one.Size+2*inkWander)
		}
		if put.reach > min(print.Repeat[0], print.Repeat[1])/2 {
			return fmt.Errorf("%w: %s's %s reaches %.3f metres, past half its repeat", ErrPrint, print.Name, one.Motif, put.reach)
		}
		print.laid = append(print.laid, put)
	}
	return nil
}

// ready draws a mark's line, and says how far from the motif's middle it goes.
func (mark Mark) ready() (Mark, float64, error) {
	away := math.Hypot(mark.At[0], mark.At[1])
	far := func(line [][2]float64) float64 {
		most := 0.0
		for _, at := range line {
			most = max(most, math.Hypot(at[0], at[1]))
		}
		return most
	}
	thick := 0.0
	for _, wide := range mark.Wide {
		thick = max(thick, wide/2)
	}
	if mark.Brush != nil || mark.Line != nil {
		if mark.Petals == 0 && len(mark.Leaf) != 2 {
			return mark, 0, fmt.Errorf("%w: only petals and leaves are laid on with a brush", ErrPrint)
		}
		if brush := mark.Brush; brush != nil && (len(brush.Colours) < 2 || !(brush.Hair > 0)) {
			return mark, 0, fmt.Errorf("%w: a brush has two colours or more on it, and hairs", ErrPrint)
		}
	}
	switch {
	case mark.Petals > 0 && len(mark.Wide) == 1 && mark.To > mark.From:
		return mark, away + 1.1*mark.To, nil
	case mark.Disc > 0:
		return mark, away + mark.Disc, nil
	case mark.Star > 0:
		return mark, away + mark.Star, nil
	case len(mark.Leaf) == 2 && len(mark.Wide) == 1:
		return mark, far(mark.Leaf) + thick, nil
	case len(mark.Blob) > 2:
		mark.run = smoothly(mark.Blob, true)
		return mark, far(mark.run), nil
	case len(mark.Stroke) > 1 && len(mark.Wide) == 2:
		mark.run = smoothly(mark.Stroke, false)
		return mark, far(mark.run) + thick, nil
	}
	return mark, 0, fmt.Errorf("%w: a mark is petals, a disc, a star, a leaf, a blob or a stroke, with its widths", ErrPrint)
}

// smoothly is a smooth line through some places.
func smoothly(line [][2]float64, closed bool) [][2]float64 {
	count := len(line)
	at := func(k int) [2]float64 {
		if closed {
			return line[(k+count)%count]
		}
		return line[min(max(k, 0), count-1)]
	}
	steps := count - 1
	if closed {
		steps = count
	}
	var run [][2]float64
	for k := range steps {
		a, b, c, d := at(k-1), at(k), at(k+1), at(k+2)
		for step := range markSteps {
			t := float64(step) / markSteps
			var one [2]float64
			for axis := range one {
				one[axis] = b[axis] + .5*t*(c[axis]-a[axis]+t*(2*a[axis]-5*b[axis]+4*c[axis]-d[axis]+
					t*(3*(b[axis]-c[axis])+d[axis]-a[axis])))
			}
			run = append(run, one)
		}
	}
	if !closed {
		run = append(run, line[count-1])
	}
	return run
}

// At is the print's colour at a place on the cloth.
func (print *Print) At(x, y float64) Colour {
	colour := print.Ground
	if print.Scales != nil {
		colour = print.Scales.colour(colour, x, y)
	}
	if print.Ripstop != nil {
		colour = print.Ripstop.colour(colour, x, y)
	}
	wander := inkWander * noise.Fractal(71, x*inkOver, y*inkOver, 0, 2)
	for i := range print.laid {
		one := &print.laid[i]
		dx, dy := x-one.At[0], y-one.At[1]
		dx -= print.Repeat[0] * math.Round(dx/print.Repeat[0])
		dy -= print.Repeat[1] * math.Round(dy/print.Repeat[1])
		if dx*dx+dy*dy > one.reach*one.reach {
			continue
		}
		u, v := (dx*one.cosine+dy*one.sine)/one.Size, (dy*one.cosine-dx*one.sine)/one.Size
		if one.Flip {
			u = -u
		}
		for k := range one.marks {
			if ink, on := one.marks[k].ink(u, v, wander/one.Size); on {
				colour = ink
			}
		}
	}
	uneven := 1 + inkUneven*noise.Fractal(73, x*420, y*420, 0, 3)
	return Colour{colour[0] * uneven, colour[1] * uneven, colour[2] * uneven}
}

// ink is a mark's colour at a place of its motif, and whether it is there.
func (mark *Mark) ink(u, v, wander float64) (Colour, bool) {
	u, v = u-mark.At[0], v-mark.At[1]
	switch {
	case mark.Brush != nil || mark.Line != nil:
		return mark.painted(u, v)
	case mark.Petals > 0:
		return mark.petal(u, v, wander)
	case mark.Seeds > 0:
		return mark.seed(u, v, wander)
	case mark.Disc > 0:
		far := math.Hypot(u, v) / mark.Disc
		return mark.shaded(far * far), far+wander/mark.Disc < 1
	case mark.Star > 0:
		// one of its ten halves: from a point, up, to the corner beside it
		const half, blunt = math.Pi / 5, .382 // blunt is the corners' distance for points of one
		round := math.Abs(math.Remainder(math.Atan2(u, v), 2*half))
		far := math.Hypot(u, v) / mark.Star
		out, aside := far*math.Cos(round), far*math.Sin(round)
		cornerOut, cornerAside := blunt*math.Cos(half), blunt*math.Sin(half)
		return mark.shaded(far), out+aside*(1-cornerOut)/cornerAside+wander/mark.Star < 1
	case len(mark.Leaf) == 2:
		return mark.leaf(u, v, wander)
	case len(mark.Blob) > 0:
		low, high := mark.run[0][1], mark.run[0][1]
		for _, at := range mark.run {
			low, high = min(low, at[1]), max(high, at[1])
		}
		return mark.shaded((high - v) / (high - low)), within(mark.run, u+wander, v+wander)
	}
	far, share := along(mark.run, u, v)
	return mark.shaded(share), far+wander < (mark.Wide[0]+share*(mark.Wide[1]-mark.Wide[0]))/2
}

// shaded is a mark's colour a share of the way to its tip.
func (mark *Mark) shaded(share float64) Colour {
	if mark.Shade == nil {
		return mark.Colour
	}
	return mark.Colour.toward(*mark.Shade, share)
}

// toward is a colour a share of the way to another.
func (from Colour) toward(to Colour, share float64) Colour {
	share = min(max(share, 0), 1)
	for k := range from {
		from[k] += share * (to[k] - from[k])
	}
	return from
}

// petal is one of a ring of petals, no two quite as long.
func (mark *Mark) petal(u, v, wander float64) (Colour, bool) {
	each := 2 * math.Pi / float64(mark.Petals)
	round := math.Atan2(v, u) - mark.Turn*math.Pi/180
	index := math.Round(round / each)
	kept := math.Mod(index+float64(mark.Petals), float64(mark.Petals))
	long := (mark.To - mark.From) * (1 + .10*math.Sin(5.3*kept+mark.Turn))
	round += .10*each*math.Sin(3.7*kept) - index*each
	far := math.Hypot(u, v)
	share := (far*math.Cos(round) - mark.From) / long
	if share <= 0 || share >= 1 {
		return Colour{}, false
	}
	// widest a third of the way out, and drawn to a point
	half := mark.Wide[0] / 2 * 1.75 * math.Pow(share, .55) * math.Pow(1-share, .62)
	colour := mark.shaded(1 - share)
	if math.Abs(far*math.Sin(round)) < .05*mark.Wide[0]*(1-share) && mark.Vein != nil {
		colour = *mark.Vein
	}
	return colour, math.Abs(far*math.Sin(round))+wander < half
}

// seed is one of many dots laid as a sunflower lays them. (Vogel 1979.)
func (mark *Mark) seed(u, v, wander float64) (Colour, bool) {
	far := math.Hypot(u, v)
	if far > mark.Disc {
		return Colour{}, false
	}
	const golden = 2.399963 // radians
	size := .42 * mark.Disc / math.Sqrt(float64(mark.Seeds))
	near := far * far / (mark.Disc * mark.Disc) * float64(mark.Seeds)
	span := 2 * math.Sqrt(near) * 2.5
	for k := max(int(near-span)-2, 0); k < min(int(near+span)+2, mark.Seeds); k++ {
		sine, cosine := math.Sincos(golden * float64(k))
		out := mark.Disc * math.Sqrt((float64(k)+.5)/float64(mark.Seeds))
		if math.Hypot(u-out*cosine, v-out*sine)+.3*wander < size {
			return mark.shaded(far / mark.Disc), true
		}
	}
	return Colour{}, false
}

// leaf is a leaf from its stalk to its tip, with veins.
func (mark *Mark) leaf(u, v, wander float64) (Colour, bool) {
	from, to := mark.Leaf[0], mark.Leaf[1]
	x, y := to[0]-from[0], to[1]-from[1]
	long := math.Hypot(x, y)
	x, y = x/long, y/long
	share := ((u-from[0])*x + (v-from[1])*y) / long
	aside := (v-from[1])*x - (u-from[0])*y
	if share <= 0 || share >= 1 {
		return Colour{}, false
	}
	half := mark.Wide[0] / 2 * 1.9 * math.Pow(share, .6) * math.Pow(1-share, .7)
	colour := mark.shaded(share)
	if mark.Vein != nil {
		// a rib down the middle, and others that slant off it
		slant := math.Mod((share-.9*math.Abs(aside)/long)*7+7, 1)
		if math.Abs(aside) < .035*mark.Wide[0] || math.Abs(slant-.5) < .07 {
			colour = *mark.Vein
		}
	}
	return colour, math.Abs(aside)+wander < half
}

// within is whether a place is inside a closed line.
func within(line [][2]float64, u, v float64) bool {
	in := false
	for k, one := range line {
		two := line[(k+1)%len(line)]
		if (one[1] > v) != (two[1] > v) && u < one[0]+(v-one[1])/(two[1]-one[1])*(two[0]-one[0]) {
			in = !in
		}
	}
	return in
}

// along is how far a place is from a line, and how far along it that is.
func along(line [][2]float64, u, v float64) (far, share float64) {
	far = math.Inf(1)
	for k := range len(line) - 1 {
		one, two := line[k], line[k+1]
		x, y := two[0]-one[0], two[1]-one[1]
		t := 0.0
		if square := x*x + y*y; square > 0 {
			t = min(max(((u-one[0])*x+(v-one[1])*y)/square, 0), 1)
		}
		if off := math.Hypot(u-one[0]-t*x, v-one[1]-t*y); off < far {
			far, share = off, (float64(k)+t)/float64(len(line)-1)
		}
	}
	return far, share
}

// printed is every print's file.
//
//go:embed prints
var printed embed.FS

// prints is every print, by name, read once.
var prints = sync.OnceValues(func() (map[string]*Print, error) {
	files, err := printed.ReadDir("prints")
	made := map[string]*Print{}
	for _, file := range files {
		raw, err := printed.ReadFile(path.Join("prints", file.Name()))
		if err != nil {
			return nil, err
		}
		one, err := ReadPrint(strings.TrimSuffix(file.Name(), ".yaml"), raw)
		if err != nil {
			return nil, err
		}
		made[one.Name] = one
	}
	return made, err
})

// ReadPrint is a print from its file.
func ReadPrint(name string, raw []byte) (*Print, error) {
	made := &Print{Name: name}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(made); err != nil {
		return nil, fmt.Errorf("%w: %s: %w", ErrPrint, name, err)
	}
	return made, made.Check()
}

// PrintNamed is a print of the book.
func PrintNamed(name string) (*Print, error) {
	all, err := prints()
	if err != nil {
		return nil, err
	}
	one, ok := all[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrPrint, name)
	}
	return one, nil
}
