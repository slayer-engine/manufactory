package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A quilt is a real sheet of cloth let fall on a bed. It is a net of points
// that keep their distance from one another, so it can bend and cannot shrink:
// with more cloth than there is bed the rest has to stand up in folds, and what
// passes the edge hangs. Nothing about where a fold goes is drawn by hand.
//
// It is pieced from square patches in rings about its middle, each puffed
// between its seams.

type vehicleBedding struct {
	// Bed is the mattress's width and length. Its top is the part's own
	// place, its middle the part's middle, and z runs to the foot.
	Bed [2]float64 `yaml:"bed"`
	// Patches are how many squares there are across and along, Patch the
	// side of one, and Puff how high its middle stands over its seams.
	Patches [2]int  `yaml:"patches"`
	Patch   float64 `yaml:"patch"`
	Puff    float64 `yaml:"puff"`
	// Shift moves the middle of the cloth from the bed's, before it falls.
	Shift [2]float64 `yaml:"shift"`
	// Slept is how far, in metres, the cloth was pushed down the bed by
	// whoever got out, most at the side they left by.
	Slept float64 `yaml:"slept"`
	// Loose is how much more cloth there is than the place it lies in, as a
	// share: nought is a made bed, and a sixth is one slept in.
	Loose float64 `yaml:"loose"`
	// Heft is how heavy the cloth is for its stiffness, nought to one. Nought
	// stands up in rolls and holds its corners out; one has weight in its hem,
	// lies down on the bed, and folds where it passes a corner.
	Heft float64 `yaml:"heft,omitempty"`
	// Wall is set where the side of least x is against a wall.
	Wall bool `yaml:"wall"`
	// Frame is the bedstead round the mattress: how far its rail's top is under
	// the mattress's, how far out it goes past the mattress, and how far down
	// the floor is. Nought is a mattress alone.
	Frame [3]float64 `yaml:"frame"`
	// Nests are where something heavy lies on it: x, z and how wide.
	Nests [][3]float64 `yaml:"nests"`
	// Sheet is what lies on the bed under it. It falls first, and the quilt
	// falls on that and on the bed.
	Sheet *vehicleBedding `yaml:"sheet,omitempty"`
	under *bedHeights
	// Colours are the rings', from the middle out, and round again.
	Colours [][3]float64 `yaml:"colours"`
}

const (
	quiltCells  = 4 // cloth cells along a patch
	quiltFine   = 2 // drawn cells along each of those
	quiltTurns  = 420
	quiltPulls  = 6
	quiltFall   = .0011 // metres a turn's gravity moves a free point
	quiltHold   = .965  // speed a point keeps from turn to turn
	quiltRub    = .55   // of its slide a point loses where it lies on the bed
	quiltRound  = .035  // the radius of the mattress's edge
	quiltHang   = .60   // how far down the bed's sides go
	quiltRim    = .034  // how high it is pushed up round them
	quiltPocket = .014  // how high cloth stands where something lies on it
	quiltStiff  = .16   // of a sharp turn is undone at each pull
	// Heft is times these: how much less stiff the cloth is, how much more it
	// weighs, and how much more again in its hem.
	heftSoftens = 5.
	heftWeighs  = 1.6
	heftHems    = 2.4
)

// weight is how far a turn's gravity moves the point in a row and a column.
func (q vehicleBedding) weight(net quiltNet, i, j int) float64 {
	whole := quiltFall * .35 * (1 + heftWeighs*q.Heft)
	edge := min(i, j, net.wide-1-i, net.long-1-j)
	if edge < quiltCells/2 {
		whole *= 1 + heftHems*q.Heft
	}
	return whole
}

// checkQuilt refuses a quilt no cloth could be cut for, and gives the box its
// fall keeps inside.
func (spec vehiclePartSpec) checkQuilt() (maths.Box, error) {
	q := spec.Quilt
	if q == nil || !vehicleDims(q.Bed[0], q.Bed[1], q.Patch) {
		return maths.Box{}, fmt.Errorf("quilt requires a bed, patches and the side of a patch")
	}
	if q.Patches[0] < 2 || q.Patches[1] < 2 || q.Patches[0] > 60 || q.Patches[1] > 60 {
		return maths.Box{}, fmt.Errorf("quilt patches %v are not from 2 to 60 each way", q.Patches)
	}
	if len(q.Colours) == 0 || !(q.Puff >= 0 && q.Puff < q.Patch/2) || !(q.Slept >= 0 && q.Slept < q.Bed[1]/2) {
		return maths.Box{}, fmt.Errorf("quilt wants a colour, a puff under half a patch, and slept under half the bed")
	}
	if !(q.Heft >= 0 && q.Heft <= 1) {
		return maths.Box{}, fmt.Errorf("quilt's heft is %g, not from 0 to 1", q.Heft)
	}
	if q.Sheet != nil {
		sheet := spec
		sheet.Quilt = q.Sheet
		if q.Sheet.Sheet != nil || q.Sheet.Bed != q.Bed {
			return maths.Box{}, fmt.Errorf("a quilt lies on one sheet, on the same bed")
		}
		if _, err := sheet.checkQuilt(); err != nil {
			return maths.Box{}, fmt.Errorf("sheet: %w", err)
		}
	}
	x := math.Max(q.Bed[0], q.Patch*float64(q.Patches[0]))/2 + math.Abs(q.Shift[0]) + .1
	z := math.Max(q.Bed[1], q.Patch*float64(q.Patches[1]))/2 + math.Abs(q.Shift[1]) + .1
	return maths.NewBox(maths.V(-x, -quiltHang-.1, -z), maths.V(x, .35, z)), nil
}

// bedHeights is how high the sheet stands over the top of the bed.
type bedHeights struct {
	wide, long int
	x, z       float64
	high       []float64
}

const (
	sheetCell  = .012 // metres between the heights kept
	sheetClear = .009 // that the quilt keeps off the sheet
)

// heights is the height of the highest cloth over each place on the bed.
func (q vehicleBedding) heights(net quiltNet) *bedHeights {
	made := &bedHeights{x: q.Bed[0] / 2, z: q.Bed[1] / 2}
	made.wide, made.long = int(q.Bed[0]/sheetCell)+1, int(q.Bed[1]/sheetCell)+1
	made.high = make([]float64, made.wide*made.long)
	for i := range made.high {
		made.high[i] = -1
	}
	const fine = 3
	for j := range (net.long-1)*fine + 1 {
		for i := range (net.wide-1)*fine + 1 {
			p := net.spline(float64(i)/fine, float64(j)/fine)
			a, b := int((p.X+made.x)/sheetCell), int((p.Z+made.z)/sheetCell)
			// a cell each way round, so nothing shows between the points
			for v := max(b-1, 0); v <= min(b+1, made.long-1); v++ {
				for u := max(a-1, 0); u <= min(a+1, made.wide-1); u++ {
					if p.Y > -quiltRound {
						made.high[v*made.wide+u] = max(made.high[v*made.wide+u], p.Y)
					}
				}
			}
		}
	}
	return made
}

// at is the lowest a quilt may be at a place, far down where there is no sheet.
func (made *bedHeights) at(x, z float64) float64 {
	a, b := int((x+made.x)/sheetCell), int((z+made.z)/sheetCell)
	if x < -made.x || z < -made.z || a >= made.wide || b >= made.long || made.high[b*made.wide+a] < -quiltRound {
		return -10
	}
	return made.high[b*made.wide+a] + sheetClear
}

type quiltNet struct {
	wide, long int
	at, was    []maths.Vec
	cell       float64
}

// fallen is the cloth after it has come to rest.
func (q vehicleBedding) fallen(seed uint64) quiltNet {
	net := quiltNet{wide: q.Patches[0]*quiltCells + 1, long: q.Patches[1]*quiltCells + 1,
		cell: q.Patch / quiltCells}
	net.at = make([]maths.Vec, net.wide*net.long)
	bedX, bedZ := q.Bed[0]/2, q.Bed[1]/2
	for j := range net.long {
		for i := range net.wide {
			// more is gathered in some places than in others
			u, v := (float64(i)-float64(net.wide-1)/2)*net.cell, (float64(j)-float64(net.long-1)/2)*net.cell
			gather := noise.Fractal(seed+3, u*1.1, 0, v*1.1, 2)
			x := u*(1-q.Loose) + q.Loose*.22*gather + q.Shift[0]
			z := v*(1-q.Loose*.8) + q.Loose*.22*noise.Fractal(seed+4, u*1.1, 0, v*1.1, 2) + q.Shift[1]
			// whoever got out pushed the head end down the bed as they went
			down := math.Exp(-math.Pow((z+bedZ*.75)/(bedZ*.55), 2))
			side := maths.Smooth(-bedX*.7, bedX*.8, x)
			z += q.Slept * down * (.25 + .75*side)
			x -= q.Slept * .35 * down * side
			if q.Wall {
				x = math.Max(x, -bedX+.004*float64(i%3))
			}
			// long soft rolls that lie across the bed on a slant, not bumps
			roll := noise.Fractal(seed, (x+.5*z)*4.6, 0, (z-.5*x)*1.5, 3)
			lift := .03 + (.03+.55*q.Loose)*max(roll+.12, 0)
			net.at[j*net.wide+i] = maths.V(x, lift, z)
		}
	}
	net.was = append([]maths.Vec(nil), net.at...)
	for turn := range quiltTurns {
		for i := range net.at {
			step := net.at[i].Sub(net.was[i]).Scale(quiltHold)
			net.was[i] = net.at[i]
			net.at[i] = net.at[i].Add(step).Add(maths.V(0,
				-q.weight(net, i%net.wide, i/net.wide), 0))
		}
		for range quiltPulls {
			net.pull(1, 0, 1, .9)
			net.pull(0, 1, 1, .9)
			net.pull(1, 1, math.Sqrt2, .35)
			net.pull(1, -1, math.Sqrt2, .35)
			// a quilt is thick: it will not turn sharply
			stiff := quiltStiff / (1 + heftSoftens*q.Heft)
			net.pull(3, 0, 3, stiff)
			net.pull(0, 3, 3, stiff)
		}
		q.rest(&net, turn)
	}
	return net
}

// pull brings every pair of points so many cells apart back toward the
// distance the cloth has between them.
func (net *quiltNet) pull(across, along int, cells, share float64) {
	far := cells * net.cell
	for j := 0; j < net.long; j++ {
		for i := 0; i+across < net.wide; i++ {
			other := j + along
			if other < 0 || other >= net.long {
				continue
			}
			a, b := j*net.wide+i, other*net.wide+i+across
			apart := net.at[b].Sub(net.at[a])
			length := apart.Len()
			if length == 0 {
				continue
			}
			give := share
			if cells == 3 && length > far {
				continue // stiff against folding, and no other way
			}
			move := apart.Scale(give * .5 * (length - far) / length)
			net.at[a], net.at[b] = net.at[a].Add(move), net.at[b].Sub(move)
		}
	}
}

// rest keeps the cloth out of the bed, the wall and what lies on it.
func (q vehicleBedding) rest(net *quiltNet, turn int) {
	bedX, bedZ := q.Bed[0]/2, q.Bed[1]/2
	for i, p := range net.at {
		if q.Wall && p.X < -bedX {
			p.X = -bedX
		}
		// over a sheet it stays a sheet's thickness out at the sides as well
		over := 0.0
		if q.under != nil {
			over = sheetClear
		}
		p = q.clear(p, net.was[i], bedX+over, bedZ+over, 0)
		if q.Frame[1] > 0 {
			p = q.clear(p, net.was[i], bedX+q.Frame[1]+over, bedZ+q.Frame[1]+over, -q.Frame[0]+over)
			p.Y = max(p.Y, -q.Frame[2])
		}
		if q.under != nil {
			p.Y = max(p.Y, q.under.at(p.X, p.Z))
		}
		for _, nest := range q.Nests {
			gone := math.Hypot(p.X-nest[0], p.Z-nest[1]) / (nest[2] / 2)
			if p.Y > 0 && gone < 1.25 && turn > quiltTurns/3 {
				most := quiltPocket + .10*math.Pow(math.Max(gone-.8, 0)/.45, 2)
				p.Y = math.Min(p.Y, math.Max(most, 0))
			}
			// what was under a sleeper is pushed up round them
			if near := math.Abs(p.X) < bedX && math.Abs(p.Z) < bedZ; near && turn > quiltTurns/3 {
				p.Y = math.Max(p.Y, quiltRim*math.Exp(-math.Pow((gone-1.28)/.17, 2)))
			}
		}
		net.at[i] = p
	}
}

// clear is a point put out of a box with round edges, of these half widths and
// this top, and slowed by the rub of it where it touched.
func (q vehicleBedding) clear(p, before maths.Vec, wide, long, top float64) maths.Vec {
	inX, inZ := math.Abs(p.X)-(wide-quiltRound), math.Abs(p.Z)-(long-quiltRound)
	inY := p.Y - top + quiltRound
	out := maths.V(math.Max(inX, 0), math.Max(inY, 0), math.Max(inZ, 0))
	away := out.Len() + math.Min(math.Max(inX, math.Max(inY, inZ)), 0) - quiltRound
	if away >= 0 {
		return p
	}
	switch {
	case out.Len() > 0:
		push := out.Unit().Scale(-away)
		p = p.Add(maths.V(math.Copysign(push.X, p.X), push.Y, math.Copysign(push.Z, p.Z)))
	case inY >= inX && inY >= inZ:
		p.Y -= away
	case inX >= inZ:
		p.X -= math.Copysign(away, p.X)
	default:
		p.Z -= math.Copysign(away, p.Z)
	}
	slide := p.Sub(before)
	slide.Y = 0
	return p.Sub(slide.Scale(quiltRub + (.97-quiltRub)*math.Min(q.Loose*8, 1)))
}

// spline is a smooth surface through the cloth's net, near its points.
func (net quiltNet) spline(x, z float64) maths.Vec {
	i, j := min(int(x), net.wide-2), min(int(z), net.long-2)
	weights := func(t float64) [4]float64 {
		return [4]float64{(1 - t) * (1 - t) * (1 - t) / 6, (3*t*t*t - 6*t*t + 4) / 6,
			(-3*t*t*t + 3*t*t + 3*t + 1) / 6, t * t * t / 6}
	}
	across, along := weights(x-float64(i)), weights(z-float64(j))
	point := func(i, j int) maths.Vec {
		ci, cj := min(max(i, 0), net.wide-1), min(max(j, 0), net.long-1)
		at := net.at[cj*net.wide+ci]
		// past an edge the cloth goes on as it was going
		if ci != i {
			at = at.Scale(2).Sub(net.at[cj*net.wide+min(max(2*ci-i, 0), net.wide-1)])
		}
		if cj != j {
			at = at.Scale(2).Sub(net.at[min(max(2*cj-j, 0), net.long-1)*net.wide+ci])
		}
		return at
	}
	var sum maths.Vec
	for b := range 4 {
		for a := range 4 {
			sum = sum.Add(point(i+a-1, j+b-1).Scale(across[a] * along[b]))
		}
	}
	return sum
}

// quilt draws the part's quilt, a mesh for each colour, its shading carried
// over the seams between them.
func (spec vehiclePartSpec) quilt(b *showcaseBuild) error {
	q := *spec.Quilt
	if q.Sheet != nil {
		sheet := spec
		sheet.Quilt, sheet.Seed, sheet.Name = q.Sheet, spec.Seed+1, spec.Name+" sheet"
		if err := sheet.quilt(b); err != nil {
			return err
		}
		q.under = q.Sheet.heights(q.Sheet.fallen(sheet.Seed))
	}
	net := q.fallen(spec.Seed)
	const each = quiltCells * quiltFine
	wide, long := q.Patches[0]*each+1, q.Patches[1]*each+1
	flat := make([]maths.Vec, wide*long)
	for j := range long {
		for i := range wide {
			flat[j*wide+i] = net.spline(float64(i)/quiltFine, float64(j)/quiltFine)
		}
	}
	normalsOf := func(points []maths.Vec) []maths.Vec {
		normals := make([]maths.Vec, len(points))
		for j := range long {
			for i := range wide {
				east := points[j*wide+min(i+1, wide-1)].Sub(points[j*wide+max(i-1, 0)])
				south := points[min(j+1, long-1)*wide+i].Sub(points[max(j-1, 0)*wide+i])
				normals[j*wide+i] = south.Cross(east).Unit()
			}
		}
		return normals
	}
	up := normalsOf(flat)
	puffed := make([]maths.Vec, len(flat))
	arch := func(k int) float64 {
		t := 2*float64(k%each)/each - 1
		return 1 - t*t*t*t
	}
	for j := range long {
		for i := range wide {
			at := j*wide + i
			crease := .75 + .35*noise.Fractal(spec.Seed+9, float64(i)*.31, 0, float64(j)*.31, 2)
			puffed[at] = flat[at].Add(up[at].Scale(.004 + q.Puff*crease*math.Sqrt(arch(i)*arch(j))))
		}
	}
	normals := normalsOf(puffed)
	for index, colour := range q.Colours {
		var corners, shade []maths.Vec
		var faces [][3]int
		for row := range q.Patches[1] {
			for column := range q.Patches[0] {
				ring := ringOf(column, q.Patches[0]) + ringOf(row, q.Patches[1])
				if ring%len(q.Colours) != index {
					continue
				}
				first := len(corners)
				for j := range each + 1 {
					for i := range each + 1 {
						at := (row*each+j)*wide + column*each + i
						corners, shade = append(corners, puffed[at]), append(shade, normals[at])
					}
				}
				for j := range each {
					for i := range each {
						a := first + j*(each+1) + i
						c := a + each + 1
						faces = append(faces, [3]int{a, c, a + 1}, [3]int{a + 1, c, c + 1})
					}
				}
			}
		}
		if len(faces) == 0 {
			continue
		}
		piece, err := mesh.New(corners, faces, shade, true)
		if err != nil {
			return fmt.Errorf("quilt: %w", err)
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: piece,
			Motion: thing.Still(maths.Local()),
			Material: &thing.Material{Name: fmt.Sprintf("quilting cotton, %s, %d", spec.Name, index),
				Colour: maths.RGB(colour[0], colour[1], colour[2])}})
	}
	return nil
}

// ringOf is how far a patch lies from the middle one of so many.
func ringOf(place, many int) int {
	return max(2*place-many+1, many-1-2*place) / 2
}
