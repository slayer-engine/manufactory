package pattern

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// Flat is a place on the flat cloth, in metres.
type Flat [2]float64

// The hands a piece is cut for. Both is a piece cut once.
const (
	Both  = 0
	Left  = 1
	Right = -1
)

// Panel is one piece of cloth as cut, filled with triangles.
type Panel struct {
	Name string
	// Hand is Left, Right or Both.
	Hand  int
	Cloth string
	Lay   Laid
	// Points are its places and Faces its triangles, all turning the same
	// way. The first Rim points go round its outline.
	Points []Flat
	Faces  [][3]int
	Rim    int
	// Edges are the points along each named edge, in the order the file
	// goes. A folded piece's other half's have Mirrored after the name.
	Edges map[string][]int
}

// Mirrored marks an edge of a folded piece that is on the right hand.
const Mirrored = "@right"

// Laid is a Lay with its sums worked out.
type Laid struct {
	On, Side string
	At, Off  float64
	From, To Flat
}

// Seam is two edges sewn together, as places in Cut's panels.
type Seam struct {
	One, Two End
	// Long and Short are the two edges' lengths. The longer is eased in.
	Long, Short float64
}

// End is one edge of one panel.
type End struct {
	Panel int
	Edge  string
}

// Cut is a garment cut for one wearer.
type Cut struct {
	Garment *Garment
	Panels  []Panel
	Seams   []Seam
	// Held is the share each held edge is drawn in to.
	Held map[End]float64
	// Names is every size the pattern named, and the wearer's measures.
	Names map[string]float64
	// Grain is the side of a triangle it was asked for.
	Grain float64
}

// Cut cuts a pattern to a wearer's measures, in triangles about grain wide.
func (made *Garment) Cut(measures map[string]float64, grain float64) (*Cut, error) {
	all := newSizes(made, measures)
	drawn, err := all.whole()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", made.Name, err)
	}
	cut := &Cut{Garment: made, Names: all.known, Grain: grain, Held: map[End]float64{}}
	counts, err := made.counts(drawn, grain)
	if err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(drawn)) {
		if err := cut.panels(name, drawn[name], counts); err != nil {
			return nil, fmt.Errorf("%s, piece %s: %w", made.Name, name, err)
		}
	}
	if err := cut.sewn(); err != nil {
		return nil, fmt.Errorf("%s: %w", made.Name, err)
	}
	return cut, nil
}

// named is a piece and an edge out of piece.edge.
func named(whole string) (piece, edge string) {
	piece, edge, _ = strings.Cut(whole, ".")
	return piece, edge
}

// counts is how many steps each edge is cut in. Edges sewn together have the
// same, so the longer is eased into the shorter.
func (made *Garment) counts(drawn map[string]*outline, grain float64) (map[string]int, error) {
	counts, group := map[string]int{}, map[string]string{}
	root := func(name string) string {
		for group[name] != "" {
			name = group[name]
		}
		return name
	}
	for _, seam := range made.Seams {
		for _, whole := range seam {
			piece, edge := named(whole)
			if line, ok := drawn[piece]; !ok || line.find(edge) == nil {
				return nil, fmt.Errorf("%w: %s sews %q, and there is no such edge", ErrPattern, made.Name, whole)
			}
		}
		one, two := root(seam[0]), root(seam[1])
		if one != two {
			group[two] = one
		}
	}
	for piece, line := range drawn {
		for _, edge := range line.edges {
			whole := root(piece + "." + edge.name)
			counts[whole] = max(counts[whole], int(math.Ceil(edge.length()/grain)), 1)
		}
	}
	for piece, line := range drawn {
		for _, edge := range line.edges {
			whole := piece + "." + edge.name
			counts[whole] = counts[root(whole)]
		}
	}
	return counts, nil
}

// panels cuts a piece, once or for both hands.
func (cut *Cut) panels(name string, line *outline, counts map[string]int) error {
	piece := cut.Garment.Pieces[name]
	laid, err := piece.Lay.laid(Known(cut.Names))
	if err != nil {
		return err
	}
	cloth := piece.Cloth
	if cloth == "" {
		cloth = cut.Garment.Cloth
	}
	panel := Panel{Name: name, Cloth: cloth, Lay: laid, Edges: map[string][]int{}}
	line.walk(&panel, piece.Fold, func(edge string) int { return counts[name+"."+edge] })
	if err := panel.fill(cut.Grain); err != nil {
		return err
	}
	if !piece.Pair {
		cut.Panels = append(cut.Panels, panel)
		return nil
	}
	for _, hand := range []int{Left, Right} {
		panel.Hand = hand
		cut.Panels = append(cut.Panels, panel)
	}
	return nil
}

// laid works out a lay's sums.
func (lay Lay) laid(names Finder) (Laid, error) {
	made := Laid{On: lay.On, Side: lay.Side}
	for _, one := range []struct {
		sum  Sum
		into *float64
	}{{lay.At, &made.At}, {lay.Off, &made.Off}} {
		if one.sum == "" {
			continue
		}
		value, err := one.sum.Of(names)
		if err != nil {
			return made, err
		}
		*one.into = value
	}
	if made.On != Strap {
		return made, nil
	}
	if lay.From == nil || lay.To == nil {
		return made, fmt.Errorf("%w: a strap is laid from a place behind to one in front", ErrPattern)
	}
	var err error
	if made.From, err = Place(*lay.From, names); err != nil {
		return made, err
	}
	made.To, err = Place(*lay.To, names)
	return made, err
}

// Place works out a place's two sums.
func Place(at [2]Sum, names Finder) (Flat, error) {
	var made Flat
	for k, sum := range at {
		value, err := sum.Of(names)
		if err != nil {
			return made, err
		}
		made[k] = value
	}
	return made, nil
}

// Ends are the edges a name stands for: one, or one for each hand.
func (cut *Cut) Ends(whole string) map[int]End {
	piece, edge := named(whole)
	found := map[int]End{}
	for i, panel := range cut.Panels {
		if panel.Name != piece {
			continue
		}
		if panel.Hand != Both {
			found[panel.Hand] = End{i, edge}
			continue
		}
		if len(panel.Edges[edge+Mirrored]) > 0 {
			return map[int]End{Left: {i, edge}, Right: {i, edge + Mirrored}}
		}
		if len(panel.Edges[edge]) > 0 {
			return map[int]End{Both: {i, edge}}
		}
	}
	return found
}

// sewn finds the two edges of every seam, on every hand.
func (cut *Cut) sewn() error {
	for _, seam := range cut.Garment.Seams {
		one, two := cut.Ends(seam[0]), cut.Ends(seam[1])
		if seam[0] == seam[1] {
			cut.join(one[Left], one[Right])
			continue
		}
		joined := false
		for _, hand := range []int{Both, Left, Right} {
			a, first := one[hand]
			b, second := two[hand]
			if first && second {
				cut.join(a, b)
				joined = true
			}
		}
		if !joined {
			return fmt.Errorf("%w: %s and %s are not cut for the same hands", ErrPattern, seam[0], seam[1])
		}
	}
	for whole, sum := range cut.Garment.Held {
		share, err := sum.Of(Known(cut.Names))
		if err != nil {
			return fmt.Errorf("held %s: %w", whole, err)
		}
		ends := cut.Ends(whole)
		if len(ends) == 0 || !(share > 0) {
			return fmt.Errorf("%w: held %s: %g of an edge", ErrPattern, whole, share)
		}
		for _, end := range ends {
			cut.Held[end] = share
		}
	}
	return nil
}

// join keeps a seam and how long its two edges are.
func (cut *Cut) join(one, two End) {
	long, short := cut.Long(one), cut.Long(two)
	if long < short {
		long, short = short, long
	}
	cut.Seams = append(cut.Seams, Seam{One: one, Two: two, Long: long, Short: short})
}

// Long is how long an edge is on the flat.
func (cut *Cut) Long(end End) float64 {
	panel, total := cut.Panels[end.Panel], 0.0
	line := panel.Edges[end.Edge]
	for k := range len(line) - 1 {
		a, b := panel.Points[line[k]], panel.Points[line[k+1]]
		total += math.Hypot(b[0]-a[0], b[1]-a[1])
	}
	return total
}
