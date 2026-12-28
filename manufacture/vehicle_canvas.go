package manufacture

import (
	"bytes"
	"compress/gzip"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"strconv"
	"strings"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A canvas is a painting made of its strokes. Each is a ridged dab of paint
// that stands off the cloth and glows in its own colour, so the picture can be
// seen in a dark room. A surface that glows lights nothing by itself: the
// room's file gives the lamps that carry the picture's light.
//
// A picture is a file of strokes, one to a line: the colour as linear light,
// the brush's radius, then the points of its path, across and up from the lower
// left corner. Lengths are thousandths of the picture's width. The first line
// is the word size and the picture's height in the same measure. Those built in
// are packed with gzip, which loses nothing and is a third of the size.

//go:embed canvases/*.txt.gz
var canvases embed.FS

const (
	canvasAcross = 7      // points over a stroke, so its ridges can be seen
	canvasRise   = .16    // how thick paint stands, of the brush's radius
	canvasThick  = 9e-4   // the most it stands, in metres
	canvasDeep   = 6e-3   // the most all the paint stands, one stroke on another
	canvasSwell  = .035   // of the width, over which the pile is taken to swell
	canvasGive   = 2.5e-3 // how far from the swell paint is before it is flattened
	canvasCells  = 500    // cells over the picture that hold how high the paint is
	canvasRidge  = .30    // how deep the bristles cut, of that thickness
	canvasLift   = 1.2e-5 // metres a stroke clears the paint it is laid over
	canvasStain  = .06    // how thick the darkest paint is, of the lightest
	canvasGloss  = .35
)

type canvasStroke struct {
	colour [3]float64
	radius float64
	path   [][2]float64
}

// readCanvas reads a picture's strokes and its height over its width.
func readCanvas(name string) ([]canvasStroke, float64, error) {
	data, err := canvasFile(name, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("no picture called %q", name)
	}
	return parseCanvas(name, data)
}

// canvasFile is a picture's file, packed or plain: from beside a recipe, or
// else the one built in, which is packed.
func canvasFile(name string, beside func(string) ([]byte, error)) ([]byte, error) {
	if beside != nil {
		for _, end := range []string{".txt.gz", ".txt"} {
			data, err := beside("canvases/" + name + end)
			if err == nil || !errors.Is(err, fs.ErrNotExist) {
				return data, err
			}
		}
	}
	return canvases.ReadFile("canvases/" + name + ".txt.gz")
}

// canvasMost is the most a picture's file may be, unpacked.
const canvasMost = 32 << 20

// unpacked is a file as it was before it was packed, or as it is if it never was.
func unpacked(data []byte) ([]byte, error) {
	if !bytes.HasPrefix(data, []byte{0x1f, 0x8b}) {
		return data, nil
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	plain, err := io.ReadAll(io.LimitReader(reader, canvasMost+1))
	if err == nil && len(plain) > canvasMost {
		err = fmt.Errorf("over %d MiB unpacked", canvasMost>>20)
	}
	return plain, err
}

// parseCanvas is readCanvas for a file already read.
func parseCanvas(name string, packed []byte) ([]canvasStroke, float64, error) {
	data, err := unpacked(packed)
	if err != nil {
		return nil, 0, fmt.Errorf("picture %q: %w", name, err)
	}
	var strokes []canvasStroke
	tall := 0.0
	for number, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		words := strings.Fields(line)
		if len(words) == 2 && words[0] == "size" {
			if tall, err = strconv.ParseFloat(words[1], 64); err != nil || !(tall > 0) {
				return nil, 0, fmt.Errorf("picture %q: size %q", name, words[1])
			}
			continue
		}
		if len(words) < 8 || len(words)%2 != 0 {
			return nil, 0, fmt.Errorf("picture %q line %d: want a colour, a radius and two or more points",
				name, number+1)
		}
		v := make([]float64, len(words))
		for i, word := range words {
			if v[i], err = strconv.ParseFloat(word, 64); err != nil || math.IsNaN(v[i]) || math.IsInf(v[i], 0) {
				return nil, 0, fmt.Errorf("picture %q line %d: %q is not a length", name, number+1, word)
			}
		}
		one := canvasStroke{colour: [3]float64{v[0], v[1], v[2]}, radius: v[3]}
		for i := 4; i < len(v); i += 2 {
			one.path = append(one.path, [2]float64{v[i], v[i+1]})
		}
		strokes = append(strokes, one)
	}
	if tall == 0 || len(strokes) == 0 {
		return nil, 0, fmt.Errorf("picture %q has no size or no strokes", name)
	}
	return strokes, tall / 1000, nil
}

// canvas draws the part's picture, facing z, its middle at the part's own.
func (spec vehiclePartSpec) canvas(b *showcaseBuild) error {
	strokes, tall, err := readCanvas(spec.Picture)
	if spec.strokes != nil {
		strokes, tall, err = parseCanvas(spec.Picture, spec.strokes)
	}
	if err != nil {
		return err
	}
	wide := spec.Size[0]
	if math.Abs(spec.Size[1]/wide-tall) > .01 {
		return fmt.Errorf("picture %q is %.3f as tall as it is wide, and the canvas %.3f",
			spec.Picture, tall, spec.Size[1]/wide)
	}
	type pile struct {
		corners []maths.Vec
		faces   [][3]int
	}
	under := newWetPaint(wide, spec.Size[1])
	piles := map[[3]float64]*pile{}
	var order [][3]float64
	for _, one := range strokes {
		into := piles[one.colour]
		if into == nil {
			into = &pile{}
			piles[one.colour] = into
			order = append(order, one.colour)
		}
		into.corners, into.faces = one.lay(into.corners, into.faces, wide/1000,
			maths.V(-wide/2, -spec.Size[1]/2, 0), under)
	}
	swell := under.swell()
	for _, colour := range order {
		for i, at := range piles[colour].corners {
			at.Z = swell.pressed(maths.V(at.X+wide/2, at.Y+spec.Size[1]/2, at.Z))
			piles[colour].corners[i] = at
		}
		dabs, err := mesh.New(piles[colour].corners, piles[colour].faces, nil, true)
		if err != nil {
			return fmt.Errorf("picture %q: %w", spec.Picture, err)
		}
		paint := maths.RGB(colour[0], colour[1], colour[2])
		b.object.native = append(b.object.native, thing.Thing{Shape: dabs,
			Motion: thing.Still(maths.Local()),
			Material: &thing.Material{
				Name:   fmt.Sprintf("glowing paint, %s, %.4f %.4f %.4f", spec.Picture, colour[0], colour[1], colour[2]),
				Colour: maths.RGB(min(.03+.6*colour[0], .8), min(.03+.6*colour[1], .8), min(.03+.6*colour[2], .8)),
				Gloss:  canvasGloss, Index: 1.48, Satin: .5,
				Glow: paint.Scale(spec.Glow)}})
	}
	return nil
}

// lay adds the stroke's dab to the corners and faces it is given: a ribbon
// along the path, arched and ridged across, thin where the brush lands and
// where it leaves.
func (one canvasStroke) lay(corners []maths.Vec, faces [][3]int, unit float64,
	from maths.Vec, under *wetPaint) ([]maths.Vec, [][3]int) {
	path := make([]maths.Vec, len(one.path))
	for i, p := range one.path {
		path[i] = maths.V(p[0]*unit, p[1]*unit, 0)
	}
	// round its two ends by carrying the path on a little
	last := len(path) - 1
	head, tail := path[0].Sub(path[1]).Unit(), path[last].Sub(path[last-1]).Unit()
	radius := one.radius * unit
	type station struct {
		at    maths.Vec
		width float64
	}
	stations := []station{{path[0].Add(head.Scale(radius * .9)), .35}}
	for i, p := range path {
		width := 1.0
		if i == last {
			width = .82
		}
		stations = append(stations, station{p, width})
	}
	stations = append(stations, station{path[last].Add(tail.Scale(radius * .8)), .22})
	// thick lights and thin darks: the dark goes on like a stain
	bright := math.Cbrt(.2126*one.colour[0] + .7152*one.colour[1] + .0722*one.colour[2])
	thick := min(canvasRise*radius, canvasThick) * (canvasStain + (1-canvasStain)*bright*bright)
	// a brush rides over the paint already there
	beds := make([]float64, len(stations))
	for i, here := range stations {
		beds[i] = under.highest(here.at, radius*here.width) + canvasLift
	}
	for i, here := range stations {
		under.raise(here.at, radius*here.width, beds[i]+thick*here.width)
		before, after := stations[max(i-1, 0)].at, stations[min(i+1, len(stations)-1)].at
		along := after.Sub(before).Unit()
		side := maths.V(-along.Y, along.X, 0)
		for k := range canvasAcross {
			t := 2*float64(k)/(canvasAcross-1) - 1
			rise := (1 - t*t) * thick * here.width
			if k%2 == 1 {
				rise *= 1 - canvasRidge
			}
			corners = append(corners, from.Add(here.at).
				Add(side.Scale(t*radius*here.width)).Add(maths.V(0, 0, beds[i]+rise)))
		}
		if i == 0 {
			continue
		}
		row := len(corners) - 2*canvasAcross
		for k := range canvasAcross - 1 {
			a, c := row+k, row+k+canvasAcross
			faces = append(faces, [3]int{a, a + 1, c}, [3]int{a + 1, c + 1, c})
		}
	}
	return corners, faces
}

// checkCanvas is the canvas's box, or what is wrong with it.
func (spec vehiclePartSpec) checkCanvas() (maths.Box, error) {
	if !vehicleDims(spec.Size[0], spec.Size[1]) || spec.Picture == "" {
		return maths.Box{}, fmt.Errorf("canvas requires a picture and size [width, height, 0]")
	}
	if !(spec.Glow >= 0) || spec.Glow > 100 {
		return maths.Box{}, fmt.Errorf("canvas glow %g is not from 0 to 100", spec.Glow)
	}
	x, y := spec.Size[0]/2, spec.Size[1]/2
	return maths.NewBox(maths.V(-1.06*x, -1.06*y, 0), maths.V(1.06*x, 1.06*y, .02*x)), nil
}

// wetPaint is how high the paint stands at each place on a canvas, so that a
// later stroke lies over an earlier one and never under it.
type wetPaint struct {
	cell       float64
	wide, tall int
	height     []float64
}

// newWetPaint is a canvas of a size with no paint on it yet.
func newWetPaint(wide, tall float64) *wetPaint {
	cell := wide / canvasCells
	made := &wetPaint{cell: cell, wide: canvasCells, tall: int(math.Ceil(tall / cell))}
	made.height = make([]float64, made.wide*made.tall)
	return made
}

// over calls each with every cell within reach of a place.
func (paint *wetPaint) over(at maths.Vec, reach float64, each func(*float64)) {
	x, y, r := at.X/paint.cell, at.Y/paint.cell, reach/paint.cell+.71
	for j := max(int(y-r), 0); j <= min(int(y+r), paint.tall-1); j++ {
		for i := max(int(x-r), 0); i <= min(int(x+r), paint.wide-1); i++ {
			if math.Hypot(float64(i)+.5-x, float64(j)+.5-y) <= r {
				each(&paint.height[j*paint.wide+i])
			}
		}
	}
}

// highest is how high the paint is at its highest within reach of a place.
func (paint *wetPaint) highest(at maths.Vec, reach float64) float64 {
	top := 0.0
	paint.over(at, reach, func(here *float64) { top = max(top, *here) })
	return top
}

// raise brings the paint within reach of a place up to a height, at least.
func (paint *wetPaint) raise(at maths.Vec, reach, to float64) {
	paint.over(at, reach, func(here *float64) { *here = max(*here, to) })
}

// swell is the slow rise and fall of the pile. Strokes lie on each other like
// shingles, and ten thousand of them climb far higher than paint does.
func (paint *wetPaint) swell() *wetPaint {
	slow := &wetPaint{cell: paint.cell, wide: paint.wide, tall: paint.tall,
		height: append([]float64(nil), paint.height...)}
	reach := int(math.Round(canvasSwell * canvasCells / 2))
	// three running means one after another are as good as a bell curve
	for range 3 {
		smooth := func(many, lines, step, hop int) {
			line := make([]float64, many+1)
			for l := range lines {
				for i := range many {
					line[i+1] = line[i] + slow.height[l*hop+i*step]
				}
				for i := range many {
					from, to := max(i-reach, 0), min(i+reach+1, many)
					slow.height[l*hop+i*step] = (line[to] - line[from]) / float64(to-from)
				}
			}
		}
		smooth(slow.wide, slow.tall, 1, slow.wide)
		smooth(slow.tall, slow.wide, slow.wide, 1)
	}
	return slow
}

// pressed is how high paint at a place stands once the swell is taken out and
// the rest is squeezed to what paint can be. It never puts one height over
// another at the same place that was not over it before.
func (paint *wetPaint) pressed(at maths.Vec) float64 {
	x := min(max(at.X/paint.cell-.5, 0), float64(paint.wide-1))
	y := min(max(at.Y/paint.cell-.5, 0), float64(paint.tall-1))
	i, j := min(int(x), paint.wide-2), min(int(y), paint.tall-2)
	u, v := x-float64(i), y-float64(j)
	low := paint.height[j*paint.wide+i]*(1-u) + paint.height[j*paint.wide+i+1]*u
	high := paint.height[(j+1)*paint.wide+i]*(1-u) + paint.height[(j+1)*paint.wide+i+1]*u
	off := (at.Z - low*(1-v) - high*v) / canvasGive
	// flattens slowly, so that paint far above or below still keeps its order
	return canvasDeep * (.5 + .5*off/(1+math.Abs(off)))
}
