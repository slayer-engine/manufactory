package pattern

import (
	"fmt"
	"maps"
	"slices"

	"gopkg.in/yaml.v3"
)

// Name is one size a pattern gives a name to: a sum, or a fit.
type Name struct {
	Name string
	Sum  Sum
	Fit  *Fit
}

// Fit is a size found by trying: whatever makes an edge come to a length. A
// sleeve's head is as high as it must be for its edge to go into the
// armhole.
type Fit struct {
	// From and To are the least and the most it may be. The edge must grow
	// as the size does.
	From Sum `yaml:"from"`
	To   Sum `yaml:"to"`
	// Edge is the edge, as piece.edge, and As the length it is to have.
	Edge string `yaml:"edge"`
	As   Sum    `yaml:"as"`
}

// Names are a pattern's sizes. Any may use any other, and the length of any
// edge by its name, front.armhole, so long as none waits on itself.
type Names []Name

// put is the size of a name, to be said again, or a new one at the end.
func (names *Names) put(name string) *Name {
	for i := range *names {
		if (*names)[i].Name == name {
			(*names)[i] = Name{Name: name}
			return &(*names)[i]
		}
	}
	*names = append(*names, Name{Name: name})
	return &(*names)[len(*names)-1]
}

// UnmarshalYAML keeps the order of the file, and of what it is read over.
func (names *Names) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("%w: line %d: let is names and sums", ErrPattern, node.Line)
	}
	for i := 0; i < len(node.Content); i += 2 {
		one, value := names.put(node.Content[i].Value), node.Content[i+1]
		if value.Kind == yaml.MappingNode {
			one.Fit = &Fit{}
			if err := value.Decode(one.Fit); err != nil {
				return err
			}
			continue
		}
		if err := value.Decode(&one.Sum); err != nil {
			return err
		}
	}
	return nil
}

// sizes works out a pattern's names when they are asked for, and keeps them.
type sizes struct {
	garment *Garment
	known   map[string]float64
	drawn   map[string]*outline
	waiting map[string]bool
}

// newSizes knows a wearer's measures and nothing else yet.
func newSizes(garment *Garment, measures map[string]float64) *sizes {
	return &sizes{garment: garment, known: maps.Clone(measures), drawn: map[string]*outline{},
		waiting: map[string]bool{}}
}

// find is what a name stands for: a measure, a size of the pattern's own, or
// how long an edge is.
func (all *sizes) find(name string) (float64, error) {
	if value, ok := all.known[name]; ok {
		return value, nil
	}
	if all.waiting[name] {
		return 0, fmt.Errorf("%w: %s waits on itself", ErrPattern, name)
	}
	all.waiting[name] = true
	defer delete(all.waiting, name)
	value, err := all.worked(name)
	if err == nil {
		all.known[name] = value
	}
	return value, err
}

// worked works out a name that is not known yet.
func (all *sizes) worked(name string) (float64, error) {
	for _, one := range all.garment.Let {
		if one.Name != name {
			continue
		}
		value, err := 0.0, error(nil)
		if one.Fit != nil {
			value, err = all.fitted(one)
		} else {
			value, err = one.Sum.Of(all.find)
		}
		if err != nil {
			return 0, fmt.Errorf("let %s: %w", name, err)
		}
		return value, nil
	}
	piece, edge := named(name)
	if edge == "" {
		return 0, fmt.Errorf("%w: nothing is called %q", ErrPattern, name)
	}
	line, err := all.outline(piece)
	if err != nil {
		return 0, err
	}
	found := line.find(edge)
	if found == nil {
		return 0, fmt.Errorf("%w: %s has no edge %s", ErrPattern, piece, edge)
	}
	return found.length(), nil
}

// outline is a piece drawn, once.
func (all *sizes) outline(name string) (*outline, error) {
	if line, ok := all.drawn[name]; ok {
		return line, nil
	}
	piece, ok := all.garment.Pieces[name]
	if !ok {
		return nil, fmt.Errorf("%w: there is no piece %q", ErrPattern, name)
	}
	line, err := piece.drawn(all.find)
	if err != nil {
		return nil, fmt.Errorf("piece %s: %w", name, err)
	}
	all.drawn[name] = line
	return line, nil
}

// halvings is how many times a fit's range is halved: to a part in a million.
const halvings = 20

// fitted finds a size by trying.
func (all *sizes) fitted(one Name) (float64, error) {
	var ends [3]float64
	for k, sum := range [3]Sum{one.Fit.From, one.Fit.To, one.Fit.As} {
		value, err := sum.Of(all.find)
		if err != nil {
			return 0, err
		}
		ends[k] = value
	}
	low, high, want := ends[0], ends[1], ends[2]
	long := func(size float64) (float64, error) {
		// what does not hang on the size is known already and is kept
		tried := newSizes(all.garment, all.known)
		tried.known[one.Name] = size
		return tried.find(one.Fit.Edge)
	}
	for _, end := range [2]float64{low, high} {
		got, err := long(end)
		if err != nil {
			return 0, err
		}
		if (end == low) == (got > want) {
			return 0, fmt.Errorf("%w: from %.3f to %.3f, %s does not come to %.0f mm: it is %.0f at %.3f",
				ErrPattern, low, high, one.Fit.Edge, 1000*want, 1000*got, end)
		}
	}
	for range halvings {
		middle := (low + high) / 2
		got, err := long(middle)
		if err != nil {
			return 0, err
		}
		if got < want {
			low = middle
		} else {
			high = middle
		}
	}
	return (low + high) / 2, nil
}

// whole works out every size and draws every piece.
func (all *sizes) whole() (map[string]*outline, error) {
	for _, one := range all.garment.Let {
		if _, err := all.find(one.Name); err != nil {
			return nil, err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(all.garment.Pieces)) {
		if _, err := all.outline(name); err != nil {
			return nil, err
		}
	}
	return all.drawn, nil
}

// Known is a finder of names that are worked out already.
func Known(names map[string]float64) Finder {
	return func(name string) (float64, error) {
		if value, ok := names[name]; ok {
			return value, nil
		}
		return 0, fmt.Errorf("%w: nothing is called %q", ErrPattern, name)
	}
}

// Finder gives what a name in a sum stands for.
type Finder func(name string) (float64, error)
