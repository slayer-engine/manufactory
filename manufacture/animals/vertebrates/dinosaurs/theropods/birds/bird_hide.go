package birds

import (
	"math"
	"sort"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// A hide is a posed skin that feathers can be laid on: rings of points
// from the tail toward the head, each ring closed on itself. A feather is
// rooted at a place on it and walks back over the surface, so it follows
// the breast's swell and the neck's bend in whatever pose the skin is in.
type birdHide struct {
	rings   [][]maths.Vec
	normals [][]maths.Vec
	// runs is, for each column of points, the distance over the skin from
	// the first ring to each ring.
	runs [][]float64
	// mirrored is whether the rings are wound the other way from a body's, as
	// a left wing's are: a feather laid on them is turned over to face out.
	mirrored bool
}

// newBirdHide is the hide over rings, each of the same count of points.
func newBirdHide(rings [][]maths.Vec) birdHide {
	sides := len(rings[0])
	hide := birdHide{rings: rings, normals: make([][]maths.Vec, len(rings)),
		runs: make([][]float64, sides)}
	for r, ring := range rings {
		before, after := rings[max(r-1, 0)], rings[min(r+1, len(rings)-1)]
		middle := birdMiddle(ring)
		hide.normals[r] = make([]maths.Vec, sides)
		for k := range ring {
			along := after[k].Sub(before[k])
			round := ring[(k+1)%sides].Sub(ring[(k+sides-1)%sides])
			normal := round.Cross(along)
			if normal.Dot(ring[k].Sub(middle)) < 0 {
				normal = normal.Scale(-1)
			}
			hide.normals[r][k] = normal.Unit()
		}
	}
	for k := range hide.runs {
		hide.runs[k] = make([]float64, len(rings))
		for r := 1; r < len(rings); r++ {
			hide.runs[k][r] = hide.runs[k][r-1] +
				rings[r][k].Sub(rings[r-1][k]).Len()
		}
	}
	return hide
}

// birdMiddle is the mean of points.
func birdMiddle(points []maths.Vec) maths.Vec {
	sum := maths.Vec{}
	for _, p := range points {
		sum = sum.Add(p)
	}
	return sum.Scale(1 / float64(len(points)))
}

// at is the point of the hide at ring and side, each with a part between
// whole ones, and the way out of the skin there.
func (hide birdHide) at(ring, side float64) (maths.Vec, maths.Vec) {
	sides := len(hide.rings[0])
	ring = math.Min(math.Max(ring, 0), float64(len(hide.rings)-1))
	r := min(int(ring), len(hide.rings)-2)
	k := int(math.Floor(side))
	a, b := ring-float64(r), side-float64(k)
	k = ((k % sides) + sides) % sides
	next := (k + 1) % sides
	mix := func(grid [][]maths.Vec) maths.Vec {
		low := grid[r][k].Scale(1 - b).Add(grid[r][next].Scale(b))
		high := grid[r+1][k].Scale(1 - b).Add(grid[r+1][next].Scale(b))
		return low.Scale(1 - a).Add(high.Scale(a))
	}
	return mix(hide.rings), mix(hide.normals).Unit()
}

// back is the ring reached by walking way metres toward the first ring
// from ring down the column nearest side, and how far past the first ring
// the walk went.
func (hide birdHide) back(ring, side, way float64) (float64, float64) {
	sides := len(hide.rings[0])
	run := hide.runs[((int(math.Round(side))%sides)+sides)%sides]
	r := min(int(ring), len(run)-2)
	want := run[r] + (ring-float64(r))*(run[r+1]-run[r]) - way
	if want <= 0 {
		return 0, -want
	}
	next := min(max(sort.SearchFloat64s(run, want), 1), len(run)-1)
	step := math.Max(run[next]-run[next-1], 1e-9)
	return float64(next-1) + (want-run[next-1])/step, 0
}

// spacing is the distance between neighbouring columns at ring and side.
func (hide birdHide) spacing(ring, side float64) float64 {
	a, _ := hide.at(ring, side-.5)
	b, _ := hide.at(ring, side+.5)
	return math.Max(b.Sub(a).Len(), 1e-6)
}

// birdQuill is one contour feather to be laid on a hide: where its root
// is, its length and half width, how far it stands off the skin as a share
// of its length, its lean to one side, and its place in the paint's list.
type birdQuill struct {
	ring, side     float64
	long, half     float64
	stand, lean    float64
	number         int
	rise, ruffling float64
	// flat is how much of its arch across the vane it lacks. An arched
	// feather's tip sinks under the arch of the next, which hides a rim.
	flat float64
}

// The grid one feather is drawn on: steps down its shaft, and the places
// across its vane, the shaft in the middle.
const birdVaneSteps = 12

var birdVaneAcross = []float64{-1, -.72, -.38, -.09, 0, .09, .38, .72, 1}

// birdSheet gathers feathers into one mesh: its corners, the feather place
// of each corner, for paint, and its faces.
type birdSheet struct {
	points, places []maths.Vec
	faces          [][3]int
	far            bool // the sheets are cut coarser, to be seen from far off
}

// A far feather's steps along it and places across it: enough for its bow and
// its round end, which is all that shows of it across a room.
const birdFarSteps = 5

var birdFarAcross = []float64{-1, 0, 1}

// grid adds one sheet of steps by len(birdVaneAcross) corners, each placed
// by where and painted as feather number; under marks an underside.
func (sheet *birdSheet) grid(number int, under bool,
	where func(t, s float64) maths.Vec) {
	steps, columns := birdVaneSteps, birdVaneAcross
	if sheet.far {
		steps, columns = birdFarSteps, birdFarAcross
	}
	first, across := len(sheet.points), len(columns)
	face := 0.0
	if under {
		face = birdUnderside
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		for _, s := range columns {
			sheet.points = append(sheet.points, where(t, s))
			sheet.places = append(sheet.places,
				maths.V(t+face, s, float64(number)))
		}
	}
	for i := 0; i < steps; i++ {
		for j := 0; j+1 < across; j++ {
			a := first + i*across + j
			b, c, d := a+1, a+across, a+across+1
			if under {
				sheet.faces = append(sheet.faces, [3]int{a, c, b},
					[3]int{b, c, d})
				continue
			}
			sheet.faces = append(sheet.faces, [3]int{a, b, c},
				[3]int{b, d, c})
		}
	}
}

// birdContourShape is the share of its half width a contour feather has t
// of the way from root to tip: a broad oval, rounded at the tip.
func birdContourShape(t float64) float64 {
	const least, full = .06, .52 // picked
	if t < full {
		return .45 + .55*math.Sin(math.Pi/2*t/full)
	}
	over := (t - full) / (1 - full)
	return math.Max(least, math.Sqrt(math.Max(0, 1-over*over)))
}

// lay adds quill to the sheet, laid on the hide.
func (sheet *birdSheet) lay(hide birdHide, quill birdQuill) {
	const camber = .22 // the vane's edges below its shaft, of the half width
	sheet.grid(quill.number, false, func(t, s float64) maths.Vec {
		ring, past := hide.back(quill.ring, quill.side, t*quill.long)
		off := s*quill.half*birdContourShape(t) + t*quill.long*quill.lean
		turn := off / hide.spacing(ring, quill.side)
		limit := float64(len(hide.rings[0])) / 5
		turn = math.Min(math.Max(turn, -limit), limit)
		point, out := hide.at(ring, quill.side+turn)
		if past > 0 {
			ahead, _ := hide.at(1.5, quill.side)
			start, _ := hide.at(0, quill.side)
			point = point.Add(start.Sub(ahead).Unit().Scale(past))
		}
		lift := quill.rise + quill.long*quill.stand*math.Pow(t, 1.4) +
			quill.half*camber*(1-s*s)*birdContourShape(t) +
			quill.ruffling*quill.half*s*t
		if quill.flat > 0 {
			// taken off after, so that a feather that keeps its arch is the
			// same to the last bit; the witness holds it
			lift -= quill.flat * quill.half * camber * (1 - s*s) * birdContourShape(t)
		}
		return point.Add(out.Scale(lift))
	})
}

// birdFingerFrom is how far down an outer primary its vane narrows, and
// birdFingerWide the share of its width it keeps: the notch that parts a
// soaring bird's wingtip into fingers. Picked.
const (
	birdFingerFrom = .42
	birdFingerWide = .52
	birdFingerEase = .16
)

// vane adds the feather whose form is blade, carried by frame, as two
// sheets a vane's thickness apart. fingered notches its outer vane.
func (sheet *birdSheet) vane(blade birdVane, frame skeleton.Frame,
	number int, fingered bool) {
	const camber = .16
	span := blade.tip.Sub(blade.root)
	side := span.Unit().Cross(blade.up).Unit()
	out := side.Cross(span.Unit()).Unit()
	where := func(t, s float64) maths.Vec {
		half := blade.width / 2 * birdVaneShape(t)
		if fingered {
			ease := math.Min(math.Max((t-birdFingerFrom)/birdFingerEase, 0), 1)
			half *= 1 - (1-birdFingerWide)*ease*ease*(3-2*ease)
		}
		drop := blade.bow*span.Len()*math.Sin(math.Pi*t) + camber*half*s*s
		return blade.root.Add(span.Scale(t)).Add(side.Scale(s * half)).
			Sub(out.Scale(drop))
	}
	sheet.grid(number, false, func(t, s float64) maths.Vec {
		return frame.Apply(where(t, s).Add(out.Scale(blade.thick)))
	})
	sheet.grid(number, true, func(t, s float64) maths.Vec {
		return frame.Apply(where(t, s).Sub(out.Scale(blade.thick)))
	})
}

// climb is the furthest any column of the hide runs over the skin from one
// ring up to another: a row of feathers set by it leaves no column bare
// where the skin turns away faster on one side than the other.
func (hide birdHide) climb(from, to float64) float64 {
	last := len(hide.rings) - 1
	low := min(int(from), last-1)
	high := min(int(to), last-1)
	furthest := 0.0
	for _, run := range hide.runs {
		a := run[low] + (math.Min(from, float64(last))-float64(low))*
			(run[low+1]-run[low])
		b := run[high] + (math.Min(to, float64(last))-float64(high))*
			(run[high+1]-run[high])
		furthest = math.Max(furthest, b-a)
	}
	return furthest
}
