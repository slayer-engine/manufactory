// Package registry is manufactory's index of everything it can make.
// Ask it for one thing by name, walk a family by kind path, and filter
// what you walk by what the things are. Nothing is built while you ask:
// an entry makes nothing until its constructor is called.
//
// An attribute is never just a value. Each answers known (the value and
// where it came from), unknown (and why) or not applicable. A filter
// keeps the known matches and says how many it set aside as unknown.
//
// The names are in names.list; go generate turns them into names_gen.go,
// where a name claimed twice does not compile.
package registry

import (
	"errors"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
)

//go:generate go run ./gen

// Names are the two names that find an entry: a short one (orca,
// spruce) and the science name (Orcinus orca), which a built thing or a
// profile that gives none leaves empty.
type Names struct {
	Short, Science string
}

// Options say which one of a thing we want. Only those a constructor
// reads have any effect: View selects a view of a display (cutaway),
// Afterburner fits a display's plume, Season a seasonal plant's season,
// Pose an animal's pose, Count the size of a school, Study a named study
// and Representation a form (a shoot, a skin).
//
// A vehicle or boat reads Pose too (wings swept, at anchor), and Variant,
// which of its kind it is (b-1 "r", alfa "painted").
//
// Seconds is the time of a theropod's stride and Phase the beat of a
// squid's. Condition and Forest say a kelp's water and whether it stands
// in a forest. Component picks one part of an assembly or engine, and
// Bank and Cylinder one piston of an engine's.
//
// Left empty, an option is not given, and a family that does not take
// one refuses it.
type Options struct {
	View           string
	Afterburner    bool
	Season         string
	Pose           string
	Variant        string
	Count          int
	Study          string
	Representation string
	Seconds        float64
	Phase          float64
	Condition      string
	Forest         bool
	Component      string
	Bank           string
	Cylinder       int
}

// Maker is an entry's constructor: it builds the thing from options.
type Maker func(Options) (manufacture.Kind, error)

// SeasonRule says how an entry answers what it is doing in a season.
type SeasonRule int

// The ways a season is answered.
const (
	// SeasonNotApplicable is for built things: a machine has no season.
	SeasonNotApplicable SeasonRule = iota
	// SeasonFromPlants asks gophernology, by the science name.
	SeasonFromPlants
	// SeasonUnsourced is for animals, whose seasons (breeding,
	// migration, moult) have no source yet.
	SeasonUnsourced
)

// Attributes are what an entry says of itself. An answer left out is
// unknown, with no reason given.
type Attributes struct {
	Range  Answer[Range]
	Era    Answer[Era]
	Size   Answer[Size]
	Season SeasonRule
	// Powers names, by short name, the things this thing powers.
	Powers Answer[[]string]
}

// Entry is one thing manufactory can make: its names, its place in the
// kind tree, its attributes and its constructor. It is a promise and
// makes nothing until New is called.
type Entry struct {
	names Names
	kind  string
	// file is what the thing is made from, under manufacture: see place.go.
	file       string
	attributes Attributes
	maker      Maker
	// measure answers Size when first asked, for an entry whose size is
	// not read with its row.
	measure func() Answer[Size]
	// class is the racing class a vessel is built to, or nothing.
	class     string
	whale     bool
	crop      func() (cereals.Profile, error)
	phenology Phenology
	// sort and source are set for an assembly or an engine, whose
	// description is a profile a scene's recipe takes its identity from.
	sort   string
	source func(Options) (Source, error)
}

// newEntry is an entry of a row of the name table.
func newEntry(row nameRow, attributes Attributes, maker Maker) *Entry {
	return &Entry{names: Names{Short: row.Short, Science: row.Science},
		kind: row.Kind, attributes: attributes, maker: maker}
}

// Names are the entry's short and science names.
func (entry *Entry) Names() Names { return entry.names }

// Kind is the entry's path in the kind tree: taxa for a living thing,
// machines and the like for a built one. Its own folder is last.
func (entry *Entry) Kind() string { return entry.kind }

// Range is where the thing lives.
func (entry *Entry) Range() Answer[Range] { return entry.attributes.Range }

// Era is when the thing lived.
func (entry *Entry) Era() Answer[Era] { return entry.attributes.Era }

// Size is how big the thing grows.
func (entry *Entry) Size() Answer[Size] {
	if entry.measure != nil {
		return entry.measure()
	}
	return entry.attributes.Size
}

// Class is the racing class the thing is built to, as her own file says it: j. It
// does not apply to what is built to none.
func (entry *Entry) Class() Answer[string] {
	if entry.class == "" {
		return NotApplicableAnswer[string]()
	}
	return KnownAnswer(entry.class, Provenance{Basis: Authored,
		By: byVehicleClass})
}

// Powers is the relation: the short names of what this thing powers.
func (entry *Entry) Powers() Answer[[]string] {
	return entry.attributes.Powers
}

// errNoCrop is the refusal of Crop for an entry that is not a cereal.
var errNoCrop = errors.New("registry: entry is not a cereal crop")

// Crop is the profile of a cereal, which a field is laid with: a cereal
// is not built as a Kind. Any other entry refuses.
func (entry *Entry) Crop() (cereals.Profile, error) {
	if entry.crop == nil {
		return cereals.Profile{}, errNoCrop
	}
	return entry.crop()
}

// errNoMaker is the refusal of an entry with no constructor.
var errNoMaker = errors.New("registry: entry has no constructor")

// New builds the thing the entry stands for, as the constructor the
// entry wraps builds it. It is the only call that makes anything.
func (entry *Entry) New(options Options) (manufacture.Kind, error) {
	if entry.maker == nil {
		return manufacture.Kind{}, errNoMaker
	}
	return entry.maker(options)
}
