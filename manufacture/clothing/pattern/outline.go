package pattern

import (
	"fmt"
	"math"
)

// curve is one named edge as a cubic between two places.
type curve struct {
	name   string
	places [4]Flat
}

// outline is a piece's edges, in order round it.
type outline struct{ edges []curve }

// find is an edge by its name.
func (line *outline) find(name string) *curve {
	for i := range line.edges {
		if line.edges[i].name == name {
			return &line.edges[i]
		}
	}
	return nil
}

// toward is a place a share of the way from one to another.
func toward(from, to Flat, share float64) Flat {
	return Flat{from[0] + (to[0]-from[0])*share, from[1] + (to[1]-from[1])*share}
}

// at is a place along a curve.
func (edge curve) at(share float64) Flat {
	run := edge.places
	for left := len(run) - 1; left > 0; left-- {
		for k := range left {
			run[k] = toward(run[k], run[k+1], share)
		}
	}
	return run[0]
}

// curveSteps is how finely a curve's length is measured.
const curveSteps = 64

// length is how long a curve is.
func (edge curve) length() float64 {
	total, last := 0.0, edge.at(0)
	for k := 1; k <= curveSteps; k++ {
		next := edge.at(float64(k) / curveSteps)
		total += math.Hypot(next[0]-last[0], next[1]-last[1])
		last = next
	}
	return total
}

// evenly is so many steps along a curve, each as long as the next.
func (edge curve) evenly(steps int) []Flat {
	whole := edge.length()
	made := []Flat{edge.at(0)}
	gone, last := 0.0, edge.at(0)
	for k := 1; k <= curveSteps*4 && len(made) < steps; k++ {
		next := edge.at(float64(k) / (curveSteps * 4))
		step := math.Hypot(next[0]-last[0], next[1]-last[1])
		for want := whole * float64(len(made)) / float64(steps); gone+step >= want && len(made) < steps; {
			made = append(made, toward(last, next, (want-gone)/step))
			want = whole * float64(len(made)) / float64(steps)
		}
		gone, last = gone+step, next
	}
	return append(made, edge.at(1))
}

// drawn works out a piece's corners and edges.
func (piece Piece) drawn(names Finder) (*outline, error) {
	corners := map[string]Flat{}
	for name, at := range piece.Points {
		place, err := Place(at, names)
		if err != nil {
			return nil, fmt.Errorf("point %s: %w", name, err)
		}
		corners[name] = place
	}
	at, ok := corners[piece.From]
	if !ok || len(piece.Edges) < 2 {
		return nil, fmt.Errorf("%w: it wants a point to start from and two edges or more", ErrPattern)
	}
	made, first := &outline{}, at
	for _, edge := range piece.Edges {
		to, ok := corners[edge.To]
		if !ok {
			return nil, fmt.Errorf("%w: edge %s goes to %q, which is no point", ErrPattern, edge.Edge, edge.To)
		}
		bent, err := edge.bent(at, to, names)
		if err != nil {
			return nil, err
		}
		made.edges = append(made.edges, bent)
		at = to
	}
	if at != first {
		return nil, fmt.Errorf("%w: its edges do not come back to %s", ErrPattern, piece.From)
	}
	if piece.Fold != "" && made.find(piece.Fold) == nil {
		return nil, fmt.Errorf("%w: it is folded on %q, which is no edge", ErrPattern, piece.Fold)
	}
	return made, nil
}

// bent is an edge as a cubic. One handle is a quadratic's, raised.
func (edge Edge) bent(from, to Flat, names Finder) (curve, error) {
	made := curve{name: edge.Edge, places: [4]Flat{from, toward(from, to, 1.0/3), toward(from, to, 2.0/3), to}}
	var handles []Flat
	for _, by := range edge.By {
		at, err := Place(by, names)
		if err != nil {
			return made, fmt.Errorf("edge %s: %w", edge.Edge, err)
		}
		handles = append(handles, at)
	}
	switch len(handles) {
	case 0:
	case 1:
		made.places[1], made.places[2] = toward(from, handles[0], 2.0/3), toward(to, handles[0], 2.0/3)
	case 2:
		made.places[1], made.places[2] = handles[0], handles[1]
	default:
		return made, fmt.Errorf("%w: edge %s has more than two handles", ErrPattern, edge.Edge)
	}
	return made, nil
}

// walk puts the outline's points into a panel, opening out a fold.
func (line *outline) walk(panel *Panel, fold string, steps func(string) int) {
	start := 0
	for i, edge := range line.edges {
		if edge.name == fold {
			start = i + 1 // begin just past the fold
		}
	}
	count := len(line.edges)
	run := make([]curve, 0, count)
	for k := range count {
		if edge := line.edges[(start+k)%count]; fold == "" || edge.name != fold {
			run = append(run, edge)
		}
	}
	for _, edge := range run {
		panel.along(edge.name, edge.evenly(steps(edge.name)))
	}
	if fold != "" {
		for i := len(run) - 1; i >= 0; i-- {
			panel.mirror(run[i].name)
		}
	}
	// the last place is the first again
	last := len(panel.Points) - 1
	panel.Points = panel.Points[:last]
	for _, ids := range panel.Edges {
		for k, id := range ids {
			if id == last {
				ids[k] = 0
			}
		}
	}
	panel.Rim = last
}

// along adds an edge's places after the first, which is there already.
func (panel *Panel) along(name string, places []Flat) {
	if len(panel.Points) == 0 {
		panel.Points = append(panel.Points, places[0])
	}
	ids := []int{len(panel.Points) - 1}
	for _, at := range places[1:] {
		ids = append(ids, len(panel.Points))
		panel.Points = append(panel.Points, at)
	}
	panel.Edges[name] = ids
}

// mirror adds an edge again on the other side of the fold, walked back.
func (panel *Panel) mirror(name string) {
	ids := panel.Edges[name]
	other := make([]int, len(ids))
	other[len(ids)-1] = len(panel.Points) - 1
	for k := len(ids) - 2; k >= 0; k-- {
		at := panel.Points[ids[k]]
		other[k] = len(panel.Points)
		panel.Points = append(panel.Points, Flat{-at[0], at[1]})
	}
	panel.Edges[name+Mirrored] = other
}
