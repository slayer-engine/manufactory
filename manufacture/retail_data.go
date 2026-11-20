package manufacture

import (
	"bytes"
	_ "embed"
	"fmt"
	"slices"
	"sort"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	"gopkg.in/yaml.v3"
)

//go:embed retail-units.yaml
var retailUnitsData []byte

// retailBookRead is the street-level retail data, read once from the
// embedded file, or why the file is not good.
var retailBookRead, retailBookError = readRetailBook(retailUnitsData)

// retailLevels are the detail levels a frontage is made at, coarsest
// first: a lit opening, then its counter, door and sign, then its stools
// and bowls.
var retailLevels = []string{"hull", "quick", "demo"}

// retailLevel is the place of a detail level among the levels, nought
// for none named, which is the coarsest, and minus one for a name that
// is no level.
func retailLevel(name string) int {
	if name == "" {
		return 0
	}
	return slices.Index(retailLevels, name)
}

// The sizes of a list in the data: a box, a prism, a place across a
// front, a rectangle, a step, a range, a colour.
const (
	retailBoxNumbers    = 6
	retailPrismNumbers  = 5
	retailPointNumbers  = 3
	retailRectNumbers   = 4
	retailRangeNumbers  = 2
	retailColourNumbers = 3
)

// retailBook is everything the data says of street-level retail: how
// long a run is, the shell every unit has, the materials, the props
// that stand on the pavement, and the unit types.
type retailBook struct {
	Run       retailRun                 `yaml:"run"`
	Shell     retailShell               `yaml:"shell"`
	Materials map[string]retailMaterial `yaml:"materials"`
	Props     map[string]retailProp     `yaml:"props"`
	Units     map[string]retailUnit     `yaml:"units"`
}

// retailRun is how many units a frontage has.
type retailRun struct {
	Units int `yaml:"units"`
}

// retailShell is the thicknesses every unit's walls and slabs share, in
// metres.
type retailShell struct {
	Floor     float64 `yaml:"floor"`
	Slab      float64 `yaml:"slab"`
	Wall      float64 `yaml:"wall"`
	Partition float64 `yaml:"partition"`
}

// retailMaterial is a look: its colour, what it glows, and its gloss.
type retailMaterial struct {
	Colour []float64 `yaml:"colour"`
	Glow   []float64 `yaml:"glow"`
	Gloss  float64   `yaml:"gloss"`
}

// retailPart is one box or prism, which count and step repeat, drawn
// from a detail level on.
type retailPart struct {
	Says     string    `yaml:"says"`
	Material string    `yaml:"material"`
	Box      []float64 `yaml:"box"`
	Prism    []float64 `yaml:"prism"`
	Axis     string    `yaml:"axis"`
	Count    int       `yaml:"count"`
	Step     []float64 `yaml:"step"`
	From     string    `yaml:"from"`
}

// retailLight is a point of light inside or before a unit.
type retailLight struct {
	At        []float64 `yaml:"at"`
	Heat      float64   `yaml:"heat"`
	Luminance float64   `yaml:"luminance"`
	From      string    `yaml:"from"`
}

// retailScatter is a few flat things, stickers or tags, put by the seed
// in a rectangle of the wall plane.
type retailScatter struct {
	Says      string    `yaml:"says"`
	Region    []float64 `yaml:"region"`
	Z         float64   `yaml:"z"`
	Count     int       `yaml:"count"`
	Size      []float64 `yaml:"size"`
	Materials []string  `yaml:"materials"`
	From      string    `yaml:"from"`
}

// retailPropUse is a prop a unit may have: how likely, and over what
// range of x and z the seed stands it.
type retailPropUse struct {
	Prop   string    `yaml:"prop"`
	Chance float64   `yaml:"chance"`
	X      []float64 `yaml:"x"`
	Z      []float64 `yaml:"z"`
	From   string    `yaml:"from"`
}

// retailProp is a thing that stands on the pavement, its parts in its
// own frame, at its foot.
type retailProp struct {
	Says  string       `yaml:"says"`
	Parts []retailPart `yaml:"parts"`
}

// retailUnit is one type of shopfront.
type retailUnit struct {
	Says    string          `yaml:"says"`
	Bays    int             `yaml:"bays"`
	Weight  float64         `yaml:"weight"`
	Depth   float64         `yaml:"depth"`
	Opening []float64       `yaml:"opening"`
	Wall    string          `yaml:"wall"`
	Floor   string          `yaml:"floor"`
	Ceiling string          `yaml:"ceiling"`
	Inner   string          `yaml:"inner"`
	Sides   string          `yaml:"sides"`
	Sign    []float64       `yaml:"sign"`
	Parts   []retailPart    `yaml:"parts"`
	Lights  []retailLight   `yaml:"lights"`
	Scatter []retailScatter `yaml:"scatter"`
	Props   []retailPropUse `yaml:"props"`
}

// readRetailBook reads the data and checks it, so that a unit that does
// not fit its bays, or names a look there is not, makes no frontage.
func readRetailBook(raw []byte) (retailBook, error) {
	var book retailBook
	reading := yaml.NewDecoder(bytes.NewReader(raw))
	reading.KnownFields(true)
	if err := reading.Decode(&book); err != nil {
		return retailBook{}, fmt.Errorf("manufacture: retail units: %w", err)
	}
	if err := book.check(); err != nil {
		return retailBook{}, fmt.Errorf("manufacture: retail units: %w", err)
	}
	return book, nil
}

// unitNames are the unit types, in the order their names sort.
func (book retailBook) unitNames() []string {
	names := make([]string, 0, len(book.Units))
	for name := range book.Units {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// slots are the numbers of the materials, in the order their names
// sort, so that a material has the same slot in every frontage.
func (book retailBook) slots() map[string]slot {
	names := make([]string, 0, len(book.Materials))
	for name := range book.Materials {
		names = append(names, name)
	}
	sort.Strings(names)
	slots := map[string]slot{}
	for index, name := range names {
		slots[name] = slot(index)
	}
	return slots
}

// look is a material as slayer's things have it.
func (book retailBook) look(name string) *thing.Material {
	data := book.Materials[name]
	look := &thing.Material{Name: "frontage " + name, Gloss: data.Gloss,
		Colour: maths.RGB(data.Colour[0], data.Colour[1], data.Colour[2])}
	if len(data.Glow) == retailColourNumbers {
		look.Glow = maths.RGB(data.Glow[0], data.Glow[1], data.Glow[2])
	}
	return look
}
