package primates

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// The lines of a weathered face. Every one is laid beside the face's marks,
// none at a height of its own, and all in metres.

// faceLine is one line of a face, as the places it runs through in the chart.
// Depth and wide are its own, in metres. Heavy is how much the skin above it,
// to the left of its way, folds over it. Aged says it comes with age, and not
// with squinting.
type faceLine struct {
	points      [][2]float64
	depth, wide float64
	heavy       float64
	aged        bool
	low, high   [2]float64
}

// lineRoom is how far a line is felt either side of it, in its own widths.
const lineRoom = 6

// boxed is the line with the box it can be felt in.
func (line faceLine) boxed() faceLine {
	line.low = [2]float64{math.Inf(1), math.Inf(1)}
	line.high = [2]float64{math.Inf(-1), math.Inf(-1)}
	room := lineRoom * line.wide
	for _, at := range line.points {
		for k := range at {
			line.low[k] = min(line.low[k], at[k]-room)
			line.high[k] = max(line.high[k], at[k]+room)
		}
	}
	return line
}

// at is how far out the line pushes the skin at a place, below nought in the
// line itself, and how deep in the line the place is, from nought to one.
func (line faceLine) at(x, y float64) (out, deep float64) {
	if x < line.low[0] || x > line.high[0] || y < line.low[1] || y > line.high[1] {
		return 0, 0
	}
	away, along, left := math.Inf(1), 0.0, 1.0
	last := float64(len(line.points) - 1)
	for i := range len(line.points) - 1 {
		from, to := line.points[i], line.points[i+1]
		dx, dy := to[0]-from[0], to[1]-from[1]
		share := max(0, min(1, ((x-from[0])*dx+(y-from[1])*dy)/(dx*dx+dy*dy)))
		ox, oy := x-from[0]-share*dx, y-from[1]-share*dy
		if far := math.Hypot(ox, oy); far < away {
			away, along = far, (float64(i)+share)/last
			left = math.Copysign(1, dx*oy-dy*ox)
		}
	}
	ends := maths.Smooth(0, .22, along) * (1 - maths.Smooth(.70, 1, along))
	off := away / line.wide
	deep = ends * (.55*bell(off) + .45*bell(off/.42))
	puff := .22 * bell((off-2.1)/1.1)
	fold := line.heavy * max(0, left) * bell((off-1.9)/1.6)
	return line.depth * (ends*(puff+fold) - deep), deep
}

// mirrored is the line on the other side of the face. It runs the other way,
// so that the skin above it is still on its left.
func (line faceLine) mirrored() faceLine {
	points := make([][2]float64, len(line.points))
	for i, at := range line.points {
		points[len(points)-1-i] = [2]float64{-at[0], at[1]}
	}
	line.points = points
	return line
}

// lineDraw gives a seed's own numbers, from minus one to one.
func lineDraw(seed uint64) func(a, b int64) float64 {
	return func(a, b int64) float64 { return 2*noise.Hash2(seed, a, b) - 1 }
}

// lines are all the lines of a face from a seed, each side its own.
func (marks faceMarks) lines(seed uint64) []faceLine {
	draw := lineDraw(noise.Mix(seed + 5))
	lines := append(marks.browLines(draw), marks.frownLines(draw)...)
	for index, side := range humanSides {
		draw := lineDraw(noise.Mix(seed + uint64(index) + 11))
		for _, set := range [][]faceLine{marks.foldLines(), marks.crowsFeet(draw),
			marks.lidWrinkles(draw), marks.cheekLines(draw)} {
			for _, line := range set {
				if side.sign < 0 {
					line = line.mirrored()
				}
				lines = append(lines, line)
			}
		}
	}
	for i := range lines {
		lines[i] = lines[i].boxed()
	}
	return lines
}

// browLines are the lines across the brow: four long ones, no two of a depth
// and each off the middle by its own way, and short ones between them.
func (marks faceMarks) browLines(draw func(a, b int64) float64) []faceLine {
	var lines []faceLine
	for k, long := range [...]struct{ up, reach, depth float64 }{
		{.40, .031, .00034}, {.56, .042, .00050}, {.73, .038, .00036}, {.90, .029, .00024}} {
		n := int64(k)
		middle := .0045 * draw(n, 92)
		lines = append(lines, marks.browLine(draw, n, long.up+.02*draw(n, 93),
			middle, long.reach+.004*draw(n, 90), long.depth*(1+.25*draw(n, 91))))
	}
	const short = 7
	for k := range short {
		n := int64(20 + k)
		middle := math.Copysign(.020, draw(n, 92)) + .014*draw(n, 94)
		lines = append(lines, marks.browLine(draw, n, .62+.30*draw(n, 93), middle,
			.0085+.0030*draw(n, 90), .00020+.00006*draw(n, 91)))
	}
	return lines
}

// browLine is one line across the brow, so far up it, rising over the eyes as
// the brows do.
func (marks faceMarks) browLine(draw func(a, b int64) float64, number int64,
	up, middle, reach, depth float64,
) faceLine {
	const step = .0055 // metres from one turn to the next, however long the line
	steps := max(3, int(2*reach/step))
	height := marks.hairline.Y - marks.glabella.Y
	tilt := .05 * draw(number, 95)
	var points [][2]float64
	for i := range steps + 1 {
		across := reach * (2*float64(i)/float64(steps) - 1)
		x := middle + across
		arch := .0040 * bell((math.Abs(x)-.8*marks.browPeak.X)/.017) * (1 - .5*up)
		sag := .0008 * draw(number, int64(i))
		points = append(points, [2]float64{x,
			marks.glabella.Y + up*height + arch + sag + tilt*across})
	}
	return faceLine{points: points, depth: depth, wide: .00115 + .0002*draw(number, 96),
		heavy: .15}
}

// frownLines are the two that stand between the brows, one longer, and those
// across the root of the nose.
func (marks faceMarks) frownLines(draw func(a, b int64) float64) []faceLine {
	brow, root := marks.glabella, marks.noseRoot
	var lines []faceLine
	for k, x := range [...]float64{.0078, -.0066} {
		lean := math.Copysign(.0022, x)
		tall := 1 - .35*float64(k)
		lines = append(lines, faceLine{points: [][2]float64{
			beside(brow, x-lean, -.0070), beside(brow, x, 0),
			beside(brow, x+.4*lean, .0070*tall+.0010*draw(70, int64(k))),
			beside(brow, x+.3*lean, .0140*tall)},
			depth: .00070 - .00026*float64(k), wide: .00125, heavy: .25})
	}
	for k, up := range [...]float64{-.0020, .0020} {
		lines = append(lines, faceLine{points: [][2]float64{beside(root, .0100, up+.0014),
			beside(root, .0045, up), beside(root, -.0045, up+.0003),
			beside(root, -.0095, up+.0016)},
			depth: .00050 - .00018*float64(k), wide: .00100, heavy: .2})
	}
	return lines
}

// foldLines are the deep ones that come with age, on the left. The skin above
// each is on the left of its way, so they run from the nose outward.
func (marks faceMarks) foldLines() []faceLine {
	eye, wing, mouth := marks.eye, marks.noseWing, marks.mouthCorner
	return []faceLine{
		// the fold of the upper lid
		{points: [][2]float64{beside(eye, -.0120, .0045), beside(eye, -.0070, .0083),
			beside(eye, -.0005, .0096), beside(eye, .0060, .0090),
			beside(eye, .0120, .0062), beside(eye, .0165, .0020)},
			depth: .00120, wide: .00125, heavy: .45, aged: true},
		// under the bag of the lower lid, from the inner corner
		{points: [][2]float64{beside(eye, -.0130, -.0055), beside(eye, -.0090, -.0115),
			beside(eye, -.0035, -.0158), beside(eye, .0030, -.0173),
			beside(eye, .0090, -.0155), beside(eye, .0135, -.0120)},
			depth: .00130, wide: .00190, heavy: .30, aged: true},
		// the second one, on the cheek
		{points: [][2]float64{beside(eye, -.0065, -.0205), beside(eye, -.0005, -.0238),
			beside(eye, .0060, -.0248), beside(eye, .0125, -.0225)},
			depth: .00060, wide: .00170, heavy: .2, aged: true},
		// from the wing of the nose to the mouth, and past its corner
		{points: [][2]float64{beside(wing, .0020, .0045), beside(wing, .0065, -.0010),
			beside(mouth, -.0005, .0090), beside(mouth, .0035, .0015),
			beside(mouth, .0060, -.0065), beside(mouth, .0065, -.0145)},
			depth: .00200, wide: .00230, heavy: .60, aged: true},
	}
}

// crowsFeet fan out from the outer corner of the eye.
func (marks faceMarks) crowsFeet(draw func(a, b int64) float64) []faceLine {
	const feet = 8
	var lines []faceLine
	for k := range feet {
		n := int64(k)
		angle := .62 - .185*float64(k) + .05*draw(1, n)
		start := .0025 + .0022*(1+draw(2, n))
		long := .0150 + .0055*draw(3, n) - .0008*math.Abs(float64(k)-3)
		bend := -.22 + .12*draw(4, n)
		at := beside(marks.outerCorner, start*math.Cos(angle), start*math.Sin(angle))
		points := [][2]float64{at}
		const steps = 6
		for i := range steps {
			turn := angle + bend*float64(i)/steps + .07*draw(5+n, int64(i))
			at[0] += long / steps * math.Cos(turn)
			at[1] += long / steps * math.Sin(turn)
			points = append(points, at)
		}
		deep := .00055 + .00018*draw(20, n)
		if k%2 == 1 {
			deep *= .62
		}
		lines = append(lines, faceLine{points: points, depth: deep,
			wide: .00095 + .0002*draw(21, n), heavy: .3})
	}
	return lines
}

// lidWrinkles run along under the lower lid.
func (marks faceMarks) lidWrinkles(draw func(a, b int64) float64) []faceLine {
	half := (marks.outerCorner.X - marks.innerCorner.X) / 2
	var lines []faceLine
	for k := range 5 {
		n := int64(k)
		var points [][2]float64
		from, to := -.55+.25*draw(30, n), 1.10+.12*draw(31, n)
		const steps = 8
		for i := range steps + 1 {
			across := mix(from, to, float64(i)/steps)
			edge := lidContour(max(-1, min(1, across))).lower - eyeHeight
			down := .0022 + .00165*float64(k) + .00025*draw(32+n, int64(i))
			points = append(points, beside(marks.eye, half*across,
				edge-down*(1+.25*max(0, across))))
		}
		lines = append(lines, faceLine{points: points, heavy: .15,
			depth: .00026 + .00007*draw(40, n), wide: .00062})
	}
	return lines
}

// cheekLines are the long fine creases down the side of the cheek, ahead of
// the ear and above the beard.
func (marks faceMarks) cheekLines(draw func(a, b int64) float64) []faceLine {
	var lines []faceLine
	for k := range 7 {
		n := int64(k)
		out := -.0035 + .0030*float64(k) + .0008*draw(50, n)
		var points [][2]float64
		for i := range 7 {
			down := float64(i) / 6
			points = append(points, beside(marks.cheekbone,
				out+.0045*down*down+.0006*draw(51+n, int64(i)),
				.0025*draw(60, n)-(.024+.004*draw(61, n))*down))
		}
		lines = append(lines, faceLine{points: points, wide: .00100,
			depth: .00030 + .00010*draw(62, n), heavy: .1})
	}
	return lines
}
