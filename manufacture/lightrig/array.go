package lightrig

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// Channel is one lamp that every cell of an array has: its name, its
// kind, and where it stands from the cell's centre. Cells whose row and
// column add to an even number take Even, the rest Odd.
type Channel struct {
	Name      string
	Kind      int
	Even, Odd maths.Vec
}

// Grid is the shape of an array: Rows by Columns cells, the centre of
// the first at Origin, each next one a Column or a Row step on. The two
// steps are at right angles.
type Grid struct {
	Rows, Columns       int
	Origin, Column, Row maths.Vec
	Facing              maths.Vec
}

// Array is a rig of lamps in a regular grid. A lamp's number counts the
// channels of a cell, then the cells of a row, then the rows. Nothing is
// stored for a lamp.
type Array struct {
	CellNames
	grid     Grid
	kinds    []Kind
	channels []Channel
	ofKind   [][]int
	// columns and rows are how many cells each way Find looks.
	columns, rows int
}

// NewArray is an array of the grid's cells, each with the channels.
func NewArray(grid Grid, kinds []Kind, channels []Channel) (*Array, error) {
	if err := checkKinds(kinds); err != nil {
		return nil, err
	}
	if grid.Rows <= 0 || grid.Columns <= 0 ||
		!(grid.Column.Len() > 0) || !(grid.Row.Len() > 0) {
		return nil, fmt.Errorf("%w: an array needs cells and steps",
			ErrRig)
	}
	array := &Array{grid: grid, kinds: kinds,
		channels:  append([]Channel(nil), channels...),
		ofKind:    make([][]int, len(kinds)),
		CellNames: CellNames{Rows: grid.Rows, Columns: grid.Columns}}
	offset, err := array.sort()
	if err != nil {
		return nil, err
	}
	far := offset + reach(kinds)
	array.columns = int(math.Ceil(far / grid.Column.Len()))
	array.rows = int(math.Ceil(far / grid.Row.Len()))
	return array, nil
}

// sort files each channel under its kind and its name, and says how far
// from its cell's centre the farthest stands.
func (array *Array) sort() (float64, error) {
	if len(array.channels) == 0 {
		return 0, fmt.Errorf("%w: an array needs a channel", ErrRig)
	}
	far := 0.0
	seen := map[string]bool{}
	for index, channel := range array.channels {
		if channel.Kind < 0 || channel.Kind >= len(array.kinds) {
			return 0, fmt.Errorf("%w: channel %q is of kind %d", ErrRig,
				channel.Name, channel.Kind)
		}
		if seen[channel.Name] {
			return 0, fmt.Errorf("%w: two channels are %q", ErrRig,
				channel.Name)
		}
		seen[channel.Name] = true
		array.ofKind[channel.Kind] =
			append(array.ofKind[channel.Kind], index)
		array.Channels = append(array.Channels, channel.Name)
		far = max(far, channel.Even.Len(), channel.Odd.Len())
	}
	return far, nil
}

// Len is how many lamps the array holds.
func (array *Array) Len() int {
	return array.grid.Rows * array.grid.Columns * len(array.channels)
}

// Kinds is the array's kinds of lamp.
func (array *Array) Kinds() []Kind { return array.kinds }

// Lamp is the lamp of a number, which must be below Len.
func (array *Array) Lamp(number int) Lamp {
	each := len(array.channels)
	at := number / each
	row, column := at/array.grid.Columns, at%array.grid.Columns
	return array.lampOf(row, column, array.channels[number%each])
}

// lampOf is one channel's lamp in the cell at a row and column.
func (array *Array) lampOf(row, column int, channel Channel) Lamp {
	offset := channel.Even
	if (row+column)%2 != 0 {
		offset = channel.Odd
	}
	at := array.grid.Origin.
		Add(array.grid.Column.Scale(float64(column))).
		Add(array.grid.Row.Scale(float64(row))).
		Add(offset)
	return Lamp{At: at, Facing: array.grid.Facing, Kind: channel.Kind}
}

// Find is the nearest lamp of a kind that reaches the point. It looks
// only at the cells that could hold one.
func (array *Array) Find(kind int, point maths.Vec) (int, bool) {
	if kind < 0 || kind >= len(array.kinds) {
		return 0, false
	}
	from := point.Sub(array.grid.Origin)
	row := along(from, array.grid.Row)
	column := along(from, array.grid.Column)
	best := nearest{within: array.kinds[kind].Size}
	lastRow := min(row+array.rows, array.grid.Rows-1)
	lastColumn := min(column+array.columns, array.grid.Columns-1)
	for r := max(row-array.rows, 0); r <= lastRow; r++ {
		for c := max(column-array.columns, 0); c <= lastColumn; c++ {
			array.offerCell(&best, kind, r, c, point)
		}
	}
	return best.number, best.found
}

// offerCell offers each lamp of a kind in one cell.
func (array *Array) offerCell(best *nearest, kind, row, column int,
	point maths.Vec) {
	first := (row*array.grid.Columns + column) * len(array.channels)
	for _, index := range array.ofKind[kind] {
		lamp := array.lampOf(row, column, array.channels[index])
		best.offer(first+index, lamp.At.Sub(point))
	}
}

// along is how many whole steps, to the nearest, a place is along a
// step's direction.
func along(from, step maths.Vec) int {
	return int(math.Round(from.Dot(step) / step.Dot(step)))
}

// CellNames names lamps by cell and channel without storing a name. With
// rows above one a lamp is "r3c7/red"; with one row or none it is
// "p7/red".
type CellNames struct {
	Rows, Columns int
	Channels      []string
}

// Name is the name of a lamp's number, or nothing for no lamp.
func (named CellNames) Name(number int) string {
	each := len(named.Channels)
	cells := max(named.Rows, 1) * named.Columns
	if number < 0 || each == 0 || number >= cells*each {
		return ""
	}
	at, channel := number/each, named.Channels[number%each]
	if named.Rows <= 1 {
		return "p" + strconv.Itoa(at) + "/" + channel
	}
	return "r" + strconv.Itoa(at/named.Columns) + "c" +
		strconv.Itoa(at%named.Columns) + "/" + channel
}

// Number is the number of the lamp with a name. Only the spelling that
// Name gives is a name.
func (named CellNames) Number(name string) (int, bool) {
	place, channel, found := strings.Cut(name, "/")
	if !found || place == "" {
		return 0, false
	}
	row, column, found := strings.Cut(place[1:], "c")
	if !found {
		row, column = "0", place[1:]
	}
	down, errRow := strconv.Atoi(row)
	across, errColumn := strconv.Atoi(column)
	if errRow != nil || errColumn != nil {
		return 0, false
	}
	for index, known := range named.Channels {
		if known != channel {
			continue
		}
		number := (down*named.Columns+across)*len(named.Channels) + index
		return number, named.Name(number) == name
	}
	return 0, false
}
