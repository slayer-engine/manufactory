package strew

import "github.com/janearc/slayer/maths"

// layWall stacks one wall: along each run between its corners, course on
// course, each course's stones half a step on from the one below, each
// founded on the ground under the wall's line, lifted by its course and
// leaned over by the wall's batter, and its cope on top where it has one.
func (strew Strew) layWall(laid *Laid, number int, wall Wall,
	heights []float64, ground Ground) {
	courses := wall.laid()
	for corner := 1; corner < len(wall.Line); corner++ {
		for course := range courses {
			for stone := range wall.along(corner, course) {
				draw := strew.drawer(wallRealm+uint64(number),
					corner*courses+course, stone)
				spot, kept := strew.walling(ground, wall, corner, course,
					stone, draw, heights)
				if kept {
					laid.placed = append(laid.placed, spot)
					laid.walled++
				}
			}
		}
	}
}

// wallPlace is where a stone of a course lies along the run that ends at a
// corner, and the way the run goes: none past the run's end.
func (wall Wall) wallPlace(corner, course,
	stone int) (x, z float64, way maths.Vec, lies bool) {
	from, to := wall.Line[corner-1], wall.Line[corner]
	run := maths.V(to[0]-from[0], 0, to[1]-from[1])
	along := (float64(stone) + half*float64(course%2+1)) * wall.step(course)
	if along > run.Len() {
		return 0, 0, maths.Vec{}, false
	}
	way = run.Unit()
	return from[0] + way.X*along, from[1] + way.Z*along, way, true
}

// walling is one stone of a wall and whether it lies: on the ground under
// its place on the line, its course's length along the run, skewed and
// sized as drawn, its foot sunk as a stone of its length is, lifted by its
// course and moved right of the line by the batter of its lift.
func (strew Strew) walling(ground Ground, wall Wall, corner, course,
	stone int, draw func(int) float64, heights []float64) (placed, bool) {
	x, z, way, lies := wall.wallPlace(corner, course, stone)
	if !lies || strew.cleared(x, z) {
		return placed{}, false
	}
	point, _, found := ground.Under(x, z)
	if !found {
		return placed{}, false
	}
	length := wall.length(course) * (1 + wallStray*(2*draw(drawSize)-1))
	kind := int(draw(drawShape) * float64(len(heights)))
	depth := strew.sink(length) * heights[kind] * length
	lift := wall.lift(course)
	right := way.Cross(maths.YAxis).Scale(wall.Batter * lift)
	turn := maths.Orientation{X: way, Y: maths.YAxis,
		Z: way.Cross(maths.YAxis)}.Then(maths.Rotation(maths.YAxis,
		wallSkew*(2*draw(drawTurn)-1)))
	foot := maths.V(x+right.X, point.Y+lift-depth, z+right.Z)
	return placed{space: maths.NewSubspace(foot, turn, length), shape: kind,
		colour: int(draw(drawColour) * float64(strew.Colours)),
		ground: point, depth: depth}, true
}
