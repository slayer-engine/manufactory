package pattern

import (
	"fmt"
	"math"
)

// The filling's numbers. A lattice of even triangles is laid askew to the
// grain, so that no fold is favoured by the way the cloth was cut up.
const (
	askew     = .41 // radians the lattice is turned; picked, no round share
	rimRoom   = .62 // grains a point inside keeps from the outline
	rimRoomed = .95 // and where an edge was lost for having one too near
	settles   = 12  // times the inside points are evened out
	refills   = 6   // times it is tried again with more room
)

// fill puts points inside the outline and joins them all in triangles.
func (panel *Panel) fill(grain float64) error {
	rim := panel.Points[:panel.Rim]
	if twice(rim) < 0 {
		panel.turnRound()
		rim = panel.Points[:panel.Rim]
	}
	room := func(Flat) float64 { return rimRoom }
	var lost []Flat
	for range refills {
		points := append([]Flat(nil), rim...)
		points = append(points, lattice(rim, grain, room)...)
		faces := kept(points, triangles(points), rim)
		for range settles {
			evened(points, faces, panel.Rim)
		}
		faces = kept(points, triangles(points), rim)
		missing := unmet(faces, panel.Rim)
		if len(missing) == 0 {
			panel.Points, panel.Faces = points, faces
			return nil
		}
		for _, k := range missing {
			lost = append(lost, toward(rim[k], rim[(k+1)%panel.Rim], .5))
		}
		room = func(at Flat) float64 {
			for _, near := range lost {
				if apart(at, near) < 2*grain {
					return rimRoomed
				}
			}
			return rimRoom
		}
	}
	return fmt.Errorf("%w: its outline crosses itself, or is thinner than half of %.0f mm, near %.3v",
		ErrPattern, 1000*grain, lost[len(lost)-1])
}

// Fill is a flat shape filled with triangles about grain wide. The first rim
// of its points go round it, and it runs anticlockwise.
func Fill(corners []Flat, grain float64) (points []Flat, faces [][3]int, rim int, err error) {
	panel := Panel{}
	for k, from := range corners {
		to := corners[(k+1)%len(corners)]
		steps := max(int(math.Ceil(apart(from, to)/grain)), 1)
		for step := range steps {
			panel.Points = append(panel.Points, toward(from, to, float64(step)/float64(steps)))
		}
	}
	panel.Rim = len(panel.Points)
	err = panel.fill(grain)
	return panel.Points, panel.Faces, panel.Rim, err
}

// turnRound makes an outline that runs clockwise run the other way.
func (panel *Panel) turnRound() {
	count := panel.Rim
	points := make([]Flat, count)
	for i, at := range panel.Points[:count] {
		points[(count-i)%count] = at
	}
	panel.Points = points
	for _, ids := range panel.Edges {
		for k, id := range ids {
			ids[k] = (count - id) % count
		}
	}
}

// twice is twice the area inside a closed line, less than nought when it
// runs clockwise.
func twice(line []Flat) float64 {
	total := 0.0
	for k, one := range line {
		two := line[(k+1)%len(line)]
		total += one[0]*two[1] - two[0]*one[1]
	}
	return total
}

// apart is how far one place is from another.
func apart(one, two Flat) float64 { return math.Hypot(one[0]-two[0], one[1]-two[1]) }

// Inside is whether a place is within a closed line.
func Inside(line []Flat, at Flat) bool {
	in := false
	for k, one := range line {
		two := line[(k+1)%len(line)]
		if (one[1] > at[1]) != (two[1] > at[1]) &&
			at[0] < one[0]+(at[1]-one[1])/(two[1]-one[1])*(two[0]-one[0]) {
			in = !in
		}
	}
	return in
}

// ToLine is how far a place is from a run of places, and round to the first
// again when it is closed.
func ToLine(line []Flat, at Flat, closed bool) float64 {
	best := math.Inf(1)
	count := len(line)
	if !closed {
		count--
	}
	for k := range count {
		one, two := line[k], line[(k+1)%len(line)]
		x, y := two[0]-one[0], two[1]-one[1]
		square := x*x + y*y
		share := 0.0
		if square > 0 {
			share = min(max(((at[0]-one[0])*x+(at[1]-one[1])*y)/square, 0), 1)
		}
		best = min(best, apart(at, toward(one, two, share)))
	}
	return best
}

// lattice is the places of an even net that are well inside a line.
func lattice(line []Flat, grain float64, room func(Flat) float64) []Flat {
	low, high := line[0], line[0]
	for _, at := range line {
		low = Flat{min(low[0], at[0]), min(low[1], at[1])}
		high = Flat{max(high[0], at[0]), max(high[1], at[1])}
	}
	middle := toward(low, high, .5)
	reach := int(apart(low, high)/grain) + 2
	sine, cosine := math.Sincos(askew)
	var made []Flat
	for row := -reach; row <= reach; row++ {
		for column := -reach; column <= reach; column++ {
			x := (float64(column) + .5*float64(row&1)) * grain
			y := float64(row) * grain * math.Sqrt(3) / 2
			at := Flat{middle[0] + x*cosine - y*sine, middle[1] + x*sine + y*cosine}
			if Inside(line, at) && ToLine(line, at, true) > room(at)*grain {
				made = append(made, at)
			}
		}
	}
	return made
}

// within is whether a place is inside the circle round a triangle that runs
// anticlockwise.
func within(a, b, c, at Flat) bool {
	ax, ay := a[0]-at[0], a[1]-at[1]
	bx, by := b[0]-at[0], b[1]-at[1]
	cx, cy := c[0]-at[0], c[1]-at[1]
	return (ax*ax+ay*ay)*(bx*cy-cx*by)-(bx*bx+by*by)*(ax*cy-cx*ay)+(cx*cx+cy*cy)*(ax*by-bx*ay) > 0
}

// triangles joins places so that no place is in another triangle's circle.
// (Bowyer and Watson, 1981.)
func triangles(points []Flat) [][3]int {
	const far = 50 // metres: well outside any piece of cloth
	count := len(points)
	all := append(append([]Flat(nil), points...), Flat{-far, -far}, Flat{far, -far}, Flat{0, far})
	faces := [][3]int{{count, count + 1, count + 2}}
	for i, at := range points {
		type side struct{ from, to int }
		open := map[side]bool{}
		var order []side
		left := faces[:0]
		for _, face := range faces {
			if !within(all[face[0]], all[face[1]], all[face[2]], at) {
				left = append(left, face)
				continue
			}
			for k := range face {
				one := side{face[k], face[(k+1)%len(face)]}
				open[one] = true
				order = append(order, one)
			}
		}
		faces = left
		for _, one := range order {
			if !open[side{one.to, one.from}] {
				faces = append(faces, [3]int{one.from, one.to, i})
			}
		}
	}
	return faces
}

// kept are the triangles that lie inside the outline.
func kept(points []Flat, faces [][3]int, rim []Flat) [][3]int {
	var made [][3]int
	for _, face := range faces {
		if max(face[0], face[1], face[2]) >= len(points) {
			continue
		}
		a, b, c := points[face[0]], points[face[1]], points[face[2]]
		middle := Flat{(a[0] + b[0] + c[0]) / 3, (a[1] + b[1] + c[1]) / 3}
		if twice([]Flat{a, b, c}) > 1e-12 && Inside(rim, middle) {
			made = append(made, face)
		}
	}
	return made
}

// evened moves each inside point halfway to the middle of its neighbours.
func evened(points []Flat, faces [][3]int, rim int) {
	sum, count := make([]Flat, len(points)), make([]float64, len(points))
	for _, face := range faces {
		for k, id := range face {
			for _, other := range [2]int{face[(k+1)%3], face[(k+2)%3]} {
				sum[id][0] += points[other][0]
				sum[id][1] += points[other][1]
				count[id]++
			}
		}
	}
	for i := rim; i < len(points); i++ {
		if count[i] > 0 {
			points[i] = toward(points[i], Flat{sum[i][0] / count[i], sum[i][1] / count[i]}, .5)
		}
	}
}

// unmet are the steps of the outline that are no triangle's side.
func unmet(faces [][3]int, rim int) []int {
	met := make([]bool, rim)
	for _, face := range faces {
		for k, from := range face {
			if to := face[(k+1)%3]; from < rim && to == (from+1)%rim {
				met[from] = true
			}
		}
	}
	var lost []int
	for k, ok := range met {
		if !ok {
			lost = append(lost, k)
		}
	}
	return lost
}
