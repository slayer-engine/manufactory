package geometry

import "github.com/slayer-engine/scrith/maths"

// Halve cuts in two every edge that long says is too long, and parts each
// face beside one to suit. Faces keep their winding, and since both faces
// beside an edge are cut at the one new corner, no crack can open.
//
// Add makes the corner between two others and returns its index. It is asked
// once an edge, the lesser index first. Call Halve again to go finer.
func Halve(faces [][3]int, long func(a, b int) bool, add func(a, b int) int) [][3]int {
	middles := map[[2]int]int{}
	middle := func(a, b int) int {
		// the lesser first, so that both faces beside an edge name it alike
		key := [2]int{min(a, b), max(a, b)}
		if index, known := middles[key]; known {
			return index
		}
		index := -1
		if long(key[0], key[1]) {
			index = add(key[0], key[1])
		}
		middles[key] = index
		return index
	}
	parted := make([][3]int, 0, len(faces))
	for _, face := range faces {
		parted = part(parted, face, [3]int{middle(face[0], face[1]),
			middle(face[1], face[2]), middle(face[2], face[0])})
	}
	return parted
}

// part adds the pieces of one face, whose edges from each corner to the next
// have these middles, or minus one where an edge is whole.
func part(faces [][3]int, face, middles [3]int) [][3]int {
	cut := 0
	for _, index := range middles {
		if index >= 0 {
			cut++
		}
	}
	// turn the face until its cut edges come first, or its whole one last
	for range 2 {
		if cut == 0 || cut == 3 || cut == 1 && middles[0] >= 0 || cut == 2 && middles[2] < 0 {
			break
		}
		face = [3]int{face[1], face[2], face[0]}
		middles = [3]int{middles[1], middles[2], middles[0]}
	}
	a, b, c := face[0], face[1], face[2]
	ab, bc, ca := middles[0], middles[1], middles[2]
	switch cut {
	case 0:
		return append(faces, face)
	case 1:
		return append(faces, [3]int{a, ab, c}, [3]int{ab, b, c})
	case 2:
		return append(faces, [3]int{ab, b, bc}, [3]int{a, ab, bc}, [3]int{a, bc, c})
	}
	return append(faces, [3]int{a, ab, ca}, [3]int{ab, b, bc}, [3]int{ca, bc, c},
		[3]int{ab, bc, ca})
}

// Between is the place halfway between two corners of a smooth skin, lifted
// off the straight line onto the curve their normals say it has.
func Between(a, b, normalA, normalB maths.Vec) maths.Vec {
	middle := a.Add(b).Scale(.5)
	fromA := normalA.Scale(middle.Sub(a).Dot(normalA))
	fromB := normalB.Scale(middle.Sub(b).Dot(normalB))
	return middle.Sub(fromA.Add(fromB).Scale(.25))
}
