package assess

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// leafFaces is how many triangles a tree's leaf holds at the most.
const leafFaces = 4

// tree is a box of triangles, split in two where it is looked into, so
// that the far side of a skin is never sorted.
type tree struct {
	box   maths.Box
	faces [][3]maths.Vec // until it is split
	kids  []*tree
}

// grow makes the tree of some triangles, or nil of none.
func grow(faces [][3]maths.Vec) *tree {
	if len(faces) == 0 {
		return nil
	}
	return &tree{box: boxed(faces), faces: slices.Clone(faces)}
}

// open splits a tree that holds more than a leaf's triangles: those whose
// middle is in the lower half of its longest side, and the rest.
func (node *tree) open() *tree {
	if len(node.faces) <= leafFaces {
		return node
	}
	size := node.box.Max.Sub(node.box.Min)
	axis := maths.V(1, 0, 0)
	if size.Y > size.X && size.Y >= size.Z {
		axis = maths.V(0, 1, 0)
	} else if size.Z > size.X && size.Z > size.Y {
		axis = maths.V(0, 0, 1)
	}
	middle := node.box.Min.Add(node.box.Max).Dot(axis) * 3 / 2
	low := 0
	for i, face := range node.faces {
		if face[0].Add(face[1]).Add(face[2]).Dot(axis) < middle {
			node.faces[low], node.faces[i] = face, node.faces[low]
			low++
		}
	}
	// all on one side: any halving will do
	if low == 0 || low == len(node.faces) {
		low = len(node.faces) / 2
	}
	node.kids = []*tree{
		{box: boxed(node.faces[:low]), faces: node.faces[:low]},
		{box: boxed(node.faces[low:]), faces: node.faces[low:]},
	}
	node.faces = nil
	return node
}

// boxed is the box round some triangles.
func boxed(faces [][3]maths.Vec) maths.Box {
	made := maths.NewBox(faces[0][0], faces[0][0])
	for _, face := range faces {
		for _, p := range face {
			made = joined(made, maths.NewBox(p, p))
		}
	}
	return made
}

// joined is the box round two boxes.
func joined(a, b maths.Box) maths.Box {
	return maths.NewBox(maths.V(min(a.Min.X, b.Min.X),
		min(a.Min.Y, b.Min.Y), min(a.Min.Z, b.Min.Z)),
		maths.V(max(a.Max.X, b.Max.X), max(a.Max.Y, b.Max.Y),
			max(a.Max.Z, b.Max.Z)))
}

// holds is whether a point is in a box.
func holds(box maths.Box, p maths.Vec) bool {
	return p.X >= box.Min.X && p.X <= box.Max.X && p.Y >= box.Min.Y &&
		p.Y <= box.Max.Y && p.Z >= box.Min.Z && p.Z <= box.Max.Z
}

// apart is how far two boxes are from one another, nought when they meet.
func apart(a, b maths.Box) float64 {
	gap := func(low, high, from, to float64) float64 {
		return max(0, from-high, low-to)
	}
	return maths.V(gap(a.Min.X, a.Max.X, b.Min.X, b.Max.X),
		gap(a.Min.Y, a.Max.Y, b.Min.Y, b.Max.Y),
		gap(a.Min.Z, a.Max.Z, b.Min.Z, b.Max.Z)).Len()
}

// crossings counts a ray's way through the skin from a point: each face
// left by is one, and each entered by takes one off. It also gives how
// far the last face met is.
func (node *tree) crossings(from, way maths.Vec) (count int, last float64) {
	inverse := maths.V(1/way.X, 1/way.Y, 1/way.Z)
	if !node.box.Meets(maths.Ray{At: from, Dir: way}, inverse, 0,
		math.MaxFloat64) {
		return 0, 0
	}
	for _, face := range node.open().faces {
		if far, leaving, met := meet(from, way, face); met {
			last = max(last, far)
			if leaving {
				count++
			} else {
				count--
			}
		}
	}
	for _, kid := range node.kids {
		more, far := kid.crossings(from, way)
		count, last = count+more, max(last, far)
	}
	return count, last
}

// inside is whether a point is inside the skin: two of three rays leave
// it more often than they enter it, or the other way about.
func (node *tree) inside(point maths.Vec) bool {
	if node == nil || !holds(node.box, point) {
		return false
	}
	votes := 0
	for _, way := range lean {
		if count, _ := node.crossings(point, way); count != 0 {
			votes++
		}
	}
	return votes > thrice/2
}

// meet is where a ray meets a face, and whether it leaves by it.
func meet(from, way maths.Vec, face [3]maths.Vec) (far float64,
	leaving, met bool) {
	one, two := face[1].Sub(face[0]), face[2].Sub(face[0])
	across := way.Cross(two)
	lies := one.Dot(across)
	if math.Abs(lies) < 1e-15 {
		return 0, false, false
	}
	out := from.Sub(face[0])
	u := out.Dot(across) / lies
	up := out.Cross(one)
	v := way.Dot(up) / lies
	far = two.Dot(up) / lies
	return far, lies < 0, u >= 0 && v >= 0 && u+v <= 1 && far > 0
}

// near is the least distance between two skins, looked for only under
// best, and no further once it is within stop.
func near(a, b *tree, best, stop float64) float64 {
	if a == nil || b == nil || best <= stop || apart(a.box, b.box) >= best {
		return best
	}
	a, b = a.open(), b.open()
	if len(a.kids) == 0 && len(b.kids) == 0 {
		for _, one := range a.faces {
			for _, other := range b.faces {
				best = min(best, between(one, other))
			}
		}
		return best
	}
	if len(a.kids) == 0 || len(b.kids) > 0 && wider(b.box, a.box) {
		a, b = b, a
	}
	first, second := a.kids[0], a.kids[1]
	if apart(second.box, b.box) < apart(first.box, b.box) {
		first, second = second, first
	}
	return near(second, b, near(first, b, best, stop), stop)
}

// wider is whether one box's diagonal is longer than another's.
func wider(a, b maths.Box) bool {
	return a.Max.Sub(a.Min).Len() > b.Max.Sub(b.Min).Len()
}

// point is the least distance from a point to a skin, under best.
func (node *tree) point(p maths.Vec, best float64) float64 {
	if node == nil || apart(node.box, maths.NewBox(p, p)) >= best {
		return best
	}
	for _, face := range node.open().faces {
		best = min(best, offFace(p, face))
	}
	for _, kid := range node.kids {
		best = kid.point(p, best)
	}
	return best
}
