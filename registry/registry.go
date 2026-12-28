package registry

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

// Registry is the index of every entry: find one by name, walk a family
// by kind path. It builds nothing.
type Registry struct {
	entries []*Entry
	byName  map[string]*Entry
}

// Default is the registry of everything manufactory's entries cover,
// with seasons answered by the phenology given. A nil phenology leaves
// every plant's season unknown, with that reason. It is refused when a
// row of the name table has no entry, or an entry no row.
func Default(phenology Phenology) (*Registry, error) {
	entries, err := defaultEntries()
	if err != nil {
		return nil, err
	}
	return assemble(phenology, entries), nil
}

// assemble indexes entries by both names, in kind order, and gives each
// the phenology. A name claimed twice cannot reach here from the name
// table: it does not compile.
func assemble(phenology Phenology, entries []*Entry) *Registry {
	found := &Registry{entries: slices.Clone(entries),
		byName: map[string]*Entry{}}
	slices.SortFunc(found.entries, func(left, right *Entry) int {
		return cmp.Compare(left.kind, right.kind)
	})
	for _, entry := range found.entries {
		entry.phenology = phenology
		found.byName[entry.names.Short] = entry
		if entry.names.Science != "" {
			found.byName[entry.names.Science] = entry
		}
	}
	return found
}

// Named is the entry with a short name or a science name.
func (found *Registry) Named(name string) (*Entry, bool) {
	entry, known := found.byName[name]
	return entry, known
}

// Under walks every entry at or under a kind path, in kind order. The
// empty path is every entry.
func (found *Registry) Under(path string) iter.Seq[*Entry] {
	path = strings.Trim(path, "/")
	return func(yield func(*Entry) bool) {
		for _, entry := range found.entries {
			if under(entry.kind, path) && !yield(entry) {
				return
			}
		}
	}
}

// under says whether a kind is at or below a path.
func under(kind, path string) bool {
	return path == "" || kind == path || strings.HasPrefix(kind, path+"/")
}

// defaultEntries makes an entry for each row of the name table: a
// living thing from its family's profile book, a built thing from its
// own. It refuses a row with no entry to make, or an entry made for no
// row.
func defaultEntries() ([]*Entry, error) {
	makers, err := profileMakers()
	if err != nil {
		return nil, err
	}
	entries, err := entriesOf(nameRows, builtThings(), makers)
	if err != nil {
		return nil, err
	}
	if err := checkPlaces(entries, misplacedList); err != nil {
		return nil, err
	}
	powered, err := poweredBy()
	if err != nil {
		return nil, err
	}
	givePowers(entries, powered)
	return entries, nil
}

// entriesOf makes an entry for each row, from the built thing or the
// profile it names. A built thing or a profile that no row names is
// refused.
func entriesOf(rows []nameRow, built map[string]builtThing,
	makers map[string]entryMaker) ([]*Entry, error) {
	entries := make([]*Entry, 0, len(rows))
	for _, row := range rows {
		entry, err := entryOf(row, built, makers)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		delete(built, row.ID)
		delete(makers, row.Short)
	}
	if len(built) > 0 {
		return nil, fmt.Errorf("registry: built things %v have no row in "+
			"names.list", slices.Sorted(maps.Keys(built)))
	}
	return entries, profilesLeft(makers)
}

// entryOf is the entry of one row of the name table.
func entryOf(row nameRow, built map[string]builtThing,
	makers map[string]entryMaker) (*Entry, error) {
	if thing, found := built[row.ID]; found {
		entry := newEntry(row, thing.attributes, thing.maker)
		entry.sort, entry.source, entry.file = thing.sort, thing.source, thing.file
		return entry, nil
	}
	if maker, found := makers[row.Short]; found {
		return maker(row), nil
	}
	return nil, fmt.Errorf("registry: %q in names.list is neither a "+
		"built thing nor a profile", row.ID)
}
