// Package visage is a human head that can be looked at from a hand's breadth:
// one closed skin on a cage of few points, a person as numbers, and what each
// muscle of the face does to it.
//
// Lengths are millimetres. X is toward the head's own left, Y up and Z ahead,
// and nought is midway between the middles of the two eyes.
package visage

import (
	"github.com/slayer-engine/manufactory/manufacture/geometry/cage"
	"github.com/slayer-engine/scrith/maths"
)

// The grid round the head: columns from the front's middle, nought, round its
// left to the back's middle, twenty, and minus nineteen to minus one round its
// right; rows from the edge of the crown, nought, down to the bust's foot.
const (
	around     = 40
	backColumn = around / 2
	rowCount   = 39
	// crownSide is how many faces the crown's square cap is wide and deep:
	// its four sides together meet the whole first row.
	crownSide = around / 4
	noPoint   = -1
)

// opening is a hole in the grid between two rows and two columns.
type opening struct{ top, bottom, front, back int }

// The openings, by the ring that fills each. The mouth's spans the middle.
var (
	eyeOpening     = opening{6, 10, 3, 9}
	mouthOpening   = opening{17, 21, -6, 6}
	nostrilOpening = opening{13, 16, 1, 3}
	earOpening     = opening{6, 16, 12, 15}
)

// holds is whether a grid point is strictly inside an opening, where the grid
// has no point of its own.
func (hole opening) holds(row, column int) bool {
	return row > hole.top && row < hole.bottom &&
		column > hole.front && column < hole.back
}

// covers is whether a grid face, named by its first row and column, is cut
// away by an opening.
func (hole opening) covers(row, column int) bool {
	return row >= hole.top && row < hole.bottom &&
		column >= hole.front && column < hole.back
}

// mirrored is the same opening on the head's right.
func (hole opening) mirrored() opening {
	return opening{hole.top, hole.bottom, -hole.back, -hole.front}
}

// walk is an opening's edge as rows and columns, counterclockwise as seen
// from outside, starting at the given row of its back edge.
func (hole opening) walk(start int) [][2]int {
	var made [][2]int
	for row := start; row > hole.top; row-- {
		made = append(made, [2]int{row, hole.back})
	}
	for column := hole.back; column > hole.front; column-- {
		made = append(made, [2]int{hole.top, column})
	}
	for row := hole.top; row < hole.bottom; row++ {
		made = append(made, [2]int{row, hole.front})
	}
	for column := hole.front; column < hole.back; column++ {
		made = append(made, [2]int{hole.bottom, column})
	}
	for row := hole.bottom; row > start; row-- {
		made = append(made, [2]int{row, hole.back})
	}
	return made
}

// features are the parts of a face that rings fill, by name, and where on the
// back edge of its opening each one's rings begin.
var features = map[string]struct {
	hole  opening
	start int
}{
	"eye":     {eyeOpening, 8},
	"nostril": {nostrilOpening, 16},
	"ear":     {earOpening, 11},
	"mouth":   {mouthOpening, 19},
}

// The two sides of a head.
const (
	left  = 0
	right = 1
)

// frame is the head's net and where everything is in it.
type frame struct {
	net  cage.Net
	grid [rowCount][around]int
	// crown is the cap's points inside its edge, across and back.
	crown [crownSide + 1][crownSide + 1]int
	// rings are each feature's closed rings on each side, the opening's own
	// edge first. The mouth has only one, kept as the left's.
	rings map[string][2][][]int
	// faces are the first and last net face of each feature's rings.
	faces map[string][2][2]int
}

// column is a column's place in the grid's rows.
func column(of int) int { return (of + around) % around }

// at is the point at a row and a column.
func (made *frame) at(row, of int) int { return made.grid[row][column(of)] }

// point adds a point to the net.
func (made *frame) point() int {
	made.net.Count++
	return made.net.Count - 1
}

// face adds a face to the net.
func (made *frame) face(corners ...int) {
	made.net.Faces = append(made.net.Faces, corners)
}

// newFrame joins the head's net. Rings says how many rings each feature has
// inside its opening.
func newFrame(rings map[string]int) *frame {
	made := &frame{rings: map[string][2][][]int{},
		faces: map[string][2][2]int{}}
	made.joinGrid()
	made.joinCrown()
	for _, name := range featureNames {
		var both [2][][]int
		var faces [2][2]int
		for side := range both {
			if name == "mouth" && side == right {
				break
			}
			first := len(made.net.Faces)
			both[side] = made.fill(name, side, rings[name])
			faces[side] = [2]int{first, len(made.net.Faces)}
		}
		made.rings[name], made.faces[name] = both, faces
	}
	foot := make([]int, around)
	for i := range foot {
		foot[i] = made.at(rowCount-1, around-1-i)
	}
	made.face(foot...)
	return made
}

// featureNames is the order in which features are joined, which fixes the
// numbers of their points.
var featureNames = [...]string{"eye", "nostril", "mouth", "ear"}

// holes are every opening in the grid.
func holes() []opening {
	return []opening{eyeOpening, eyeOpening.mirrored(), mouthOpening,
		nostrilOpening, nostrilOpening.mirrored(), earOpening,
		earOpening.mirrored()}
}

// joinGrid makes the grid and its faces, leaving out what the openings cut.
func (made *frame) joinGrid() {
	cuts := holes()
	for row := range rowCount {
		for of := -backColumn + 1; of <= backColumn; of++ {
			made.grid[row][column(of)] = noPoint
			if !inside(cuts, row, of) {
				made.grid[row][column(of)] = made.point()
			}
		}
	}
	for row := range rowCount - 1 {
		for of := -backColumn; of < backColumn; of++ {
			if !cut(cuts, row, of) {
				made.face(made.at(row+1, of), made.at(row+1, of+1),
					made.at(row, of+1), made.at(row, of))
			}
		}
	}
}

// inside is whether any opening has a grid point strictly inside it.
func inside(cuts []opening, row, of int) bool {
	for _, hole := range cuts {
		if hole.holds(row, of) {
			return true
		}
	}
	return false
}

// cut is whether any opening cuts a grid face away.
func cut(cuts []opening, row, of int) bool {
	for _, hole := range cuts {
		if hole.covers(row, of) {
			return true
		}
	}
	return false
}

// joinCrown closes the top with a square of faces, so that no point there has
// more than four neighbours and the crown has no pinch.
func (made *frame) joinCrown() {
	const half = crownSide / 2
	for back := range crownSide + 1 {
		for across := range crownSide + 1 {
			switch {
			case back == 0:
				made.crown[across][back] = made.at(0, across-half)
			case across == crownSide:
				made.crown[across][back] = made.at(0, half+back)
			case back == crownSide:
				made.crown[across][back] = made.at(0, half+2*crownSide-across)
			case across == 0:
				made.crown[across][back] = made.at(0, -half-back)
			default:
				made.crown[across][back] = made.point()
			}
		}
	}
	for back := range crownSide {
		for across := range crownSide {
			made.face(made.crown[across][back], made.crown[across+1][back],
				made.crown[across+1][back+1], made.crown[across][back+1])
		}
	}
}

// fill joins closed rings inside a feature's opening, one within another, and
// closes the last. On the right they run the other way round, so that a ring's
// numbers mean the same places on both sides.
func (made *frame) fill(name string, side, count int) [][]int {
	feature := features[name]
	edge := feature.hole.walk(feature.start)
	rim := make([]int, len(edge))
	for i, at := range edge {
		if side == right {
			at[1] = -at[1]
		}
		rim[i] = made.at(at[0], at[1])
	}
	rings := [][]int{rim}
	for range count {
		next := make([]int, len(rim))
		for i := range next {
			next[i] = made.point()
		}
		for i := range rim {
			after := (i + 1) % len(rim)
			made.turned(side, rim[i], rim[after], next[after], next[i])
		}
		rings, rim = append(rings, next), next
	}
	made.turned(side, rim...)
	return rings
}

// turned adds a face, its corners the other way round on the right.
func (made *frame) turned(side int, corners ...int) {
	face := append([]int(nil), corners...)
	if side == right {
		for i, corner := range corners {
			face[len(face)-1-i] = corner
		}
	}
	made.face(face...)
}

// flipped is a place seen in the head's own mirror.
func flipped(at maths.Vec) maths.Vec {
	at.X = -at.X
	return at
}
