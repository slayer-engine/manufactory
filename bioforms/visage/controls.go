package visage

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

//go:embed controls.yaml
var controlFile []byte

// Control is one number a person is made of.
type Control struct {
	Name string `yaml:"-"`
	Says string `yaml:"says"`
	// Unit is mm, degrees or share.
	Unit string `yaml:"-"`
	// Usual is the mould's own value, where it can't be measured.
	Usual float64 `yaml:"usual"`
	// Men and Women are the usual value and the spread of each.
	Men   [2]float64 `yaml:"men"`
	Women [2]float64 `yaml:"women"`
	// Range is the least and the most it may be.
	Range [2]float64 `yaml:"range"`
	// Goes is how much of its spread comes of each common factor.
	Goes map[string]float64 `yaml:"goes"`
	// From is where its numbers come from.
	From     string   `yaml:"from"`
	Measure  *measure `yaml:"measure"`
	Sideways bool     `yaml:"sideways"`
	// Moves are how far each place goes for one unit, on the left.
	Moves map[string]place `yaml:"moves"`
	// Turns, when it has any, is what it does over its usual value instead.
	Turns *turns `yaml:"turns"`

	// steps are the moves with their groups spelt out, by handle.
	steps []step
	// direct is the control's row among those that are solved together.
	direct int
}

// measure is how a control is read off a head.
type measure struct {
	From  string `yaml:"from"`
	To    string `yaml:"to"`
	Along string `yaml:"along"`
}

// step is how far one handle goes for one unit of a control.
type step struct {
	handle int
	by     maths.Vec
}

// notDirect marks a control that stands for itself.
const notDirect = -1

// survey is how usual values differ among the people of one survey.
type survey struct {
	From  string             `yaml:"from"`
	Men   map[string]float64 `yaml:"men"`
	Women map[string]float64 `yaml:"women"`
}

// book is every control there is, and how they go together.
type book struct {
	Groups   map[string]map[string]float64 `yaml:"groups"`
	Units    map[string][]string           `yaml:"units"`
	Factors  []string                      `yaml:"factors"`
	Controls map[string]*Control           `yaml:"controls"`
	Surveys  map[string]survey             `yaml:"surveys"`

	shaper *shaper
	names  []string
	// direct are the controls a ruler reads between handles, which are
	// solved together, and answer says what weights give their readings.
	direct []*Control
	answer [][]float64
}

// theBook is the controls, read once.
var theBook = sync.OnceValues(func() (*book, error) {
	shaper, err := theShaper()
	if err != nil {
		return nil, err
	}
	made := &book{shaper: shaper}
	if err := yaml.Unmarshal(controlFile, made); err != nil {
		return nil, fmt.Errorf("visage: the controls: %w", err)
	}
	return made, made.prepare()
})

// Controls are all the numbers a person is made of, in order of their names,
// so that whoever fits a face need keep no list of their own.
func Controls() ([]Control, error) {
	made, err := theBook()
	if err != nil {
		return nil, err
	}
	all := make([]Control, 0, len(made.names))
	for _, name := range made.names {
		all = append(all, *made.Controls[name])
	}
	return all, nil
}

// prepare spells the groups out, reads the mould's own measures, and finds
// what it takes to answer the ruler.
func (made *book) prepare() error {
	for name, one := range made.Controls {
		one.Name, one.Unit, one.direct = name, "mm", notDirect
		made.names = append(made.names, name)
	}
	slices.Sort(made.names)
	for unit, names := range made.Units {
		for _, name := range names {
			one, known := made.Controls[name]
			if !known {
				return fmt.Errorf("visage: no control %s has a unit", name)
			}
			one.Unit = unit
		}
	}
	for _, name := range made.names {
		one := made.Controls[name]
		var err error
		one.steps, err = made.shaper.spell(made.Groups, one.Moves)
		if err == nil {
			err = made.shaper.spellTurns(one.Turns)
		}
		if err != nil {
			return fmt.Errorf("visage: control %s: %w", name, err)
		}
		if one.Measure != nil && made.reads(one.Measure) {
			one.direct = len(made.direct)
			one.Usual = made.reading(one.Measure, nil, left)
			made.direct = append(made.direct, one)
		} else if one.Measure != nil {
			one.Usual = made.shaper.mould.reading(one.Measure)
		}
	}
	return made.solveRuler()
}

// spell gives moves of handles, and of every handle of a group, as steps in
// the order of the handles. They are added in the order of their names, so
// that the sums are always the same to the last bit.
func (made *shaper) spell(groups map[string]map[string]float64,
	all map[string]place,
) ([]step, error) {
	sums := map[int]maths.Vec{}
	var move func(to string, by maths.Vec) error
	move = func(to string, by maths.Vec) error {
		group, known := groups[to]
		for _, name := range slices.Sorted(maps.Keys(group)) {
			if err := move(name, by.Scale(group[name])); err != nil {
				return err
			}
		}
		if known {
			return nil
		}
		number, known := made.number[to]
		if !known {
			return fmt.Errorf("no handle or group is called %s", to)
		}
		sums[number] = sums[number].Add(by)
		return nil
	}
	for _, to := range slices.Sorted(maps.Keys(all)) {
		if err := move(to, all[to].vec()); err != nil {
			return nil, err
		}
	}
	steps := make([]step, 0, len(sums))
	for _, handle := range slices.Sorted(maps.Keys(sums)) {
		steps = append(steps, step{handle, sums[handle]})
	}
	for _, number := range slices.Sorted(maps.Keys(made.follow)) {
		var by maths.Vec
		for _, one := range made.follow[number] {
			by = by.Add(sums[one.handle].Scale(one.share))
		}
		if _, own := sums[number]; !own && by != (maths.Vec{}) {
			steps = append(steps, step{number, by})
		}
	}
	return steps, nil
}

// eyeCentre is the one place a ruler may start from that is not a handle.
const eyeCentre = "eye-centre"

// reads is whether a measure is between handles, or up from the eye, which
// no control moves up or down.
func (made *book) reads(ruler *measure) bool {
	known := func(name string) bool {
		_, found := made.shaper.number[strings.TrimPrefix(name, "~")]
		return found || name == eyeCentre && ruler.Along == "y"
	}
	return known(ruler.From) && known(ruler.To)
}

// reading is a ruler's reading on one side, with the handles moved. A breadth
// from side to side is twice one side's, so each side may be asked for alone.
func (made *book) reading(ruler *measure, all moves, side int) float64 {
	at := func(name string) maths.Vec {
		if name == eyeCentre {
			return maths.Vec{}
		}
		number := made.shaper.number[name]
		where := made.shaper.rest[2*number+side]
		if all != nil {
			where = where.Add(*all.handle(number, side))
		}
		if side == right {
			where = flipped(where)
		}
		return where
	}
	if strings.HasPrefix(ruler.From, "~") {
		return 2 * at(ruler.To).X
	}
	return ruler.between(at(ruler.From), at(ruler.To))
}

// between is how far it is from one place to another as the measure has it.
func (ruler *measure) between(from, to maths.Vec) float64 {
	way := to.Sub(from)
	switch ruler.Along {
	case "x":
		return way.X
	case "y":
		return way.Y
	case "z":
		return way.Z
	}
	return way.Len()
}

// solveRuler finds, for a millimetre more on each ruler, how much of every
// ruler's control it takes, since a control moves other readings than its own.
func (made *book) solveRuler() error {
	count := len(made.direct)
	table := make([][]float64, count)
	for row, ruler := range made.direct {
		table[row] = make([]float64, 2*count)
		table[row][count+row] = 1
		for column, one := range made.direct {
			all := make(moves, len(made.shaper.rest))
			one.push(all, 1, left)
			table[row][column] = made.reading(ruler.Measure, all, left) -
				ruler.Usual
		}
	}
	if !eliminate(table) {
		return fmt.Errorf("visage: two rulers read the same thing")
	}
	for row := range table {
		made.answer = append(made.answer, table[row][count:])
	}
	return nil
}

// eliminate turns the left square of a table into ones on the diagonal, by
// Gauss and Jordan, and is false when it can't be done.
func eliminate(table [][]float64) bool {
	const least = 1e-6
	for column := range table {
		best := column
		for row := column; row < len(table); row++ {
			if math.Abs(table[row][column]) > math.Abs(table[best][column]) {
				best = row
			}
		}
		if math.Abs(table[best][column]) < least {
			return false
		}
		table[column], table[best] = table[best], table[column]
		scale := 1 / table[column][column]
		for i := range table[column] {
			table[column][i] *= scale
		}
		for row := range table {
			if row == column {
				continue
			}
			share := table[row][column]
			for i := range table[row] {
				table[row][i] -= share * table[column][i]
			}
		}
	}
	return true
}

// push adds so much of a control to one side's moves. The middle takes half
// from each side.
func (one *Control) push(all moves, amount float64, side int) {
	for _, step := range one.steps {
		by := step.by.Scale(amount)
		if side == right && !one.Sideways {
			by = flipped(by)
		}
		spot := all.handle(step.handle, side)
		*spot = spot.Add(by)
	}
}

// settleMiddle gives each handle on the midline the mean of what its two
// sides were given.
func (made *shaper) settleMiddle(all moves) {
	for number, one := range made.handles {
		if !one.middle() {
			continue
		}
		mean := mixed(*all.handle(number, left), *all.handle(number, right), .5)
		*all.handle(number, left), *all.handle(number, right) = mean, mean
	}
}
