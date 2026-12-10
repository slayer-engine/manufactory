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
// conifer from the profile book, a built thing from its own. It refuses a
// row with no entry to make, or an entry made for no row.
func defaultEntries() ([]*Entry, error) {
	conifers, err := coniferProfiles()
	if err != nil {
		return nil, err
	}
	built := builtThings()
	entries := make([]*Entry, 0, len(nameRows))
	for _, row := range nameRows {
		entry, err := entryOf(row, conifers, built)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
		delete(built, row.ID)
	}
	if len(built) > 0 {
		return nil, fmt.Errorf("registry: built things %v have no row in "+
			"names.list", slices.Sorted(maps.Keys(built)))
	}
	return entries, nil
}

// entryOf is the entry of one row of the name table.
func entryOf(row nameRow, conifers map[string]coniferRow,
	built map[string]builtThing) (*Entry, error) {
	if thing, found := built[row.ID]; found {
		return newEntry(row, thing.attributes, thing.maker), nil
	}
	if profile, found := conifers[row.Short]; found {
		return coniferEntry(row, profile), nil
	}
	return nil, fmt.Errorf("registry: %q in names.list is neither a "+
		"built thing nor a conifer profile", row.ID)
}
