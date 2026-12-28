package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// A library has thousands of books and not thousands of shapes of book. A
// binding is a book's proportions, taken in steps too small to tell; it is cut
// once for a vehicle, and each book of those proportions is that binding at its
// own height. Its cloth is its own, so two of one shape seldom look it.

// How the proportions are stepped, as shares of a book's height.
const (
	bindingThick = .10 // from one thickness to the next, as a logarithm
	bindingDeep  = .12 // and from one depth
	bindingHigh  = .24 // metres, the height one is cut at
)

// The pieces of a binding that are of one look each.
const (
	bindingCover = iota
	bindingLeaves
	bindingGilt
)

// binding is one piece of a book of some proportions.
type binding struct {
	piece       int
	thick, deep int
	bands       bool // raised across the spine, on a cover
}

// bookBindings are the pieces cut so far for one vehicle.
type bookBindings struct {
	skins map[binding]*mesh.Mesh
	fault error
}

// newBookBindings is a bindery with nothing cut.
func newBookBindings() *bookBindings {
	return &bookBindings{skins: map[binding]*mesh.Mesh{}}
}

// stepped is a book as thick and as deep as the nearest binding there is, never
// deeper than it was, so that it stays on its shelf.
func (one shelvedBook) stepped() shelvedBook {
	made := one.binding(bindingLeaves)
	one.thick = one.high * math.Exp(bindingThick*float64(made.thick))
	one.deep = one.high * math.Exp(bindingDeep*float64(made.deep))
	return one
}

// binding is which piece of which binding a book has.
func (one shelvedBook) binding(piece int) binding {
	const rounding = 1e-6 // a book already stepped steps to itself
	return binding{piece: piece,
		thick: int(math.Round(math.Log(one.thick/one.high) / bindingThick)),
		deep: int(math.Floor(math.Log(one.deep/one.high)/bindingDeep +
			rounding)),
		bands: piece == bindingCover && one.bands}
}

// cut is the skin of a book's piece, cut the first time it is asked for.
func (kept *bookBindings) cut(one shelvedBook, piece int) *mesh.Mesh {
	key := one.binding(piece)
	if made, known := kept.skins[key]; known {
		return made
	}
	share := bindingHigh / one.high
	one.thick, one.deep, one.high = one.thick*share, one.deep*share, bindingHigh
	var sewn prismPile
	switch piece {
	case bindingCover:
		one.cover(&sewn)
	case bindingLeaves:
		one.leaves(&sewn)
	case bindingGilt:
		one.gilt(&sewn)
	}
	made, err := mesh.New(sewn.pile.corners, sewn.pile.faces, nil, false)
	if err != nil && kept.fault == nil {
		kept.fault = fmt.Errorf("a book's binding: %w", err)
	}
	kept.skins[key] = made
	return made
}

// spine is how far out a book's back is at a place across it: it is round.
func (one shelvedBook) spine(x float64) float64 {
	u := 2*x/one.thick - 1
	return one.deep + min(.22*one.thick, .006)*(1-u*u)
}

// still leaves a place where it is.
func still(p maths.Vec) maths.Vec { return p }

// cover is a book's boards and back, and the bands across it.
func (one shelvedBook) cover(sewn *prismPile) {
	line := [][2]float64{{0, 0}, {one.thick, 0}}
	for i := range bookSpine + 1 {
		x := one.thick * (1 - float64(i)/bookSpine)
		line = append(line, [2]float64{x, one.spine(x)})
	}
	sewn.prism(line, 0, one.high, still)
	if one.bands {
		for _, up := range []float64{.18, .36, .54, .72, .88} {
			sewn.prism(one.strip(.0022), up*one.high-.0022,
				up*one.high+.0022, still)
		}
	}
}

// leaves are the edges of a book's paper, seen from over it.
func (one shelvedBook) leaves(sewn *prismPile) {
	board := min(.0028, one.thick/5)
	sewn.block(board, one.thick-board, one.high, one.high+.0006, bookSquare,
		one.deep-bookSquare, still)
}

// gilt are the gold lines across its back.
func (one shelvedBook) gilt(sewn *prismPile) {
	for _, up := range []float64{.10, .62, .685, .93} {
		sewn.prism(one.strip(.0006), up*one.high-.0009, up*one.high+.0009,
			still)
	}
}

// strip is a band across the back, standing proud of it.
func (one shelvedBook) strip(proud float64) [][2]float64 {
	line := [][2]float64{
		{one.thick * .02, one.spine(one.thick*.02) - .001},
		{one.thick * .98, one.spine(one.thick*.98) - .001}}
	for i := range bookSpine + 1 {
		x := one.thick * (.98 - .96*float64(i)/bookSpine)
		line = append(line, [2]float64{x, one.spine(x) + proud})
	}
	return line
}

// library is a case's books, each a few pieces, in groups of one look.
type library struct {
	*bookBindings
	bound        [][]shape.MeshMember // one for each cloth
	leaves, gilt []shape.MeshMember
	count        int
}

// put stands a book with its left foot and back at a place's nought.
func (l *library) put(one shelvedBook, at maths.Subspace) {
	l.count++
	at.Scale = one.high / bindingHigh
	member := func(piece int) shape.MeshMember {
		return shape.MeshMember{Mesh: l.cut(one, piece), Space: at}
	}
	l.bound[one.cloth] = append(l.bound[one.cloth], member(bindingCover))
	l.leaves = append(l.leaves, member(bindingLeaves))
	if one.gilded {
		l.gilt = append(l.gilt, member(bindingGilt))
	}
}
