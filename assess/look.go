package assess

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// lookPitch is the size of a cell of a look, in metres. A ripple is several
// cells long, and a car's side is forty thousand cells.
const lookPitch = .01

// lookCells is the most cells along a look's longer side: a bigger model is
// looked at more coarsely.
const lookCells = 900

// cell is what is seen in one place of a look.
type cell struct {
	part   int // an index, or less than nought for nothing there
	deep   float64
	normal maths.Vec
}

// look is a model seen flat from one side: at each place, which part is
// nearest, how near and which way it faces.
type look struct {
	name              string
	right, up, toward maths.Vec
	low               [2]float64
	pitch             float64
	wide, high        int
	cells             []cell
}

// lookFrom are the sides a model is looked at from.
var lookFrom = []look{
	{name: "side", right: maths.V(0, 0, 1), up: maths.V(0, 1, 0), toward: maths.V(1, 0, 0)},
	{name: "front", right: maths.V(1, 0, 0), up: maths.V(0, 1, 0), toward: maths.V(0, 0, -1)},
	{name: "rear", right: maths.V(1, 0, 0), up: maths.V(0, 1, 0), toward: maths.V(0, 0, 1)},
	{name: "top", right: maths.V(0, 0, 1), up: maths.V(1, 0, 0), toward: maths.V(0, 1, 0)},
}

// looks sees the parts from every side.
func looks(parts []LookPart, box maths.Box) []look {
	var made []look
	for _, one := range lookFrom {
		low, high := box.Min, box.Max
		size := high.Sub(low)
		one.low = [2]float64{low.Dot(one.right), low.Dot(one.up)}
		wide, tall := size.Dot(one.right), size.Dot(one.up)
		one.pitch = max(lookPitch, max(wide, tall)/lookCells)
		one.wide = int(wide/one.pitch) + 1
		one.high = int(tall/one.pitch) + 1
		one.cells = make([]cell, one.wide*one.high)
		for i := range one.cells {
			one.cells[i] = cell{part: -1, deep: math.Inf(-1)}
		}
		for index, part := range parts {
			if part.Clear {
				continue
			}
			for i, face := range part.Faces {
				normals := [3]maths.Vec{}
				if part.Normals != nil {
					normals = part.Normals[i]
				} else {
					own := face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Unit()
					normals = [3]maths.Vec{own, own, own}
				}
				one.paint(index, face, normals)
			}
			for _, field := range part.Fields {
				one.march(index, field)
			}
		}
		made = append(made, one)
	}
	return made
}

// at is a cell by its column and row, and nothing past the edge.
func (one *look) at(column, row int) cell {
	if column < 0 || row < 0 || column >= one.wide || row >= one.high {
		return cell{part: -1, deep: math.Inf(-1)}
	}
	return one.cells[row*one.wide+column]
}

// put keeps what is nearer.
func (one *look) put(column, row, part int, deep float64, normal maths.Vec) {
	held := &one.cells[row*one.wide+column]
	if deep > held.deep {
		*held = cell{part: part, deep: deep, normal: normal.Unit()}
	}
}

// paint puts a face that is turned to the look into the cells it covers.
func (one *look) paint(part int, face, normals [3]maths.Vec) {
	across := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
	if across.Dot(one.toward) <= 0 {
		return
	}
	var x, y [3]float64
	for k, p := range face {
		x[k] = (p.Dot(one.right)-one.low[0])/one.pitch - .5
		y[k] = (p.Dot(one.up)-one.low[1])/one.pitch - .5
	}
	whole := (x[1]-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(y[1]-y[0])
	if whole == 0 {
		return
	}
	from := max(0, int(math.Ceil(min(x[0], x[1], x[2]))))
	to := min(one.wide-1, int(math.Floor(max(x[0], x[1], x[2]))))
	low := max(0, int(math.Ceil(min(y[0], y[1], y[2]))))
	high := min(one.high-1, int(math.Floor(max(y[0], y[1], y[2]))))
	for row := low; row <= high; row++ {
		for column := from; column <= to; column++ {
			cx, cy := float64(column), float64(row)
			b := ((cx-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(cy-y[0])) / whole
			c := ((x[1]-x[0])*(cy-y[0]) - (cx-x[0])*(y[1]-y[0])) / whole
			a := 1 - b - c
			if a < 0 || b < 0 || c < 0 {
				continue
			}
			at := face[0].Scale(a).Add(face[1].Scale(b)).Add(face[2].Scale(c))
			normal := normals[0].Scale(a).Add(normals[1].Scale(b)).
				Add(normals[2].Scale(c))
			one.put(column, row, part, at.Dot(one.toward), normal)
		}
	}
}

// marchFeel is how far either way a solid is felt, to tell which way it faces.
const (
	marchFeel = 1.5e-3 // metres either way, to feel which way it faces
)

// march walks each cell's line up to a solid.
func (one *look) march(part int, field Field) {
	box := field.box()
	span := func(way maths.Vec) (float64, float64) {
		a, b := box.Min.Dot(way), box.Max.Dot(way)
		return min(a, b), max(a, b)
	}
	left, right := span(one.right)
	low, high := span(one.up)
	back, front := span(one.toward)
	column := func(x float64) int { return int((x - one.low[0]) / one.pitch) }
	row := func(y float64) int { return int((y - one.low[1]) / one.pitch) }
	for j := max(0, row(low)); j <= min(one.high-1, row(high)); j++ {
		for i := max(0, column(left)); i <= min(one.wide-1, column(right)); i++ {
			foot := one.right.Scale(one.low[0] + (float64(i)+.5)*one.pitch).
				Add(one.up.Scale(one.low[1] + (float64(j)+.5)*one.pitch))
			deep, met := front+marchLeast, false
			for deep > back && deep > one.at(i, j).deep {
				far := field.distance(foot.Add(one.toward.Scale(deep)))
				if far < marchNear {
					met = true
					break
				}
				deep -= max(marchLeast, far*marchShare)
			}
			if !met {
				continue
			}
			at := foot.Add(one.toward.Scale(deep))
			feel := func(way maths.Vec) float64 {
				return field.distance(at.Add(way.Scale(marchFeel))) -
					field.distance(at.Sub(way.Scale(marchFeel)))
			}
			one.put(i, j, part, deep, maths.V(feel(maths.XAxis),
				feel(maths.YAxis), feel(maths.ZAxis)))
		}
	}
}
