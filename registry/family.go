package registry

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// familyKinds are the family words a scene says, each with the kind path
// its species are under. A scene names a family and a species; the
// registry finds the entry, and the family says which entries may answer.
var familyKinds = map[string]string{
	"fish":     "animals/vertebrates/fishes",
	"bird":     "animals/vertebrates/dinosaurs/theropods/birds",
	"pinniped": "animals/vertebrates/mammals/pinnipeds",
	"seasonal": "plants/seasonal",
	"conifer":  "plants/conifers",
	"cactus":   "plants/cacti",
	"cereal":   "plants/cereals",
}

// Families are the family words a scene may say, sorted: the families
// whose species the registry holds.
func Families() []string {
	words := make([]string, 0, len(familyKinds))
	for word := range familyKinds {
		words = append(words, word)
	}
	slices.Sort(words)
	return words
}

// InFamily says whether the registry holds the species of a family word,
// so a scene need name no book for it.
func InFamily(family string) bool {
	_, held := familyKinds[family]
	return held
}

// bookFolders are the folder names that say a path is into manufactory's
// own books.
var bookFolders = []string{"manufacture", "manufactory"}

// builtinBook is the file a scene once said for a family's own book.
const builtinBook = "@builtin"

// IsBookPath says whether a file a scene names is manufactory's own book:
// the built-in one, or a path through one of manufactory's folders. A
// scene names things now, and the registry builds them; it names no such
// file.
func IsBookPath(file string) bool {
	if file == builtinBook {
		return true
	}
	for _, part := range strings.Split(filepath.ToSlash(file), "/") {
		if slices.Contains(bookFolders, part) {
			return true
		}
	}
	return false
}

// Find is the entry of a family's species, by short name or science
// name. It refuses a family the registry does not hold, a name it does
// not know, and a name that is a thing of another family.
func (found *Registry) Find(family, name string) (*Entry, error) {
	path, held := familyKinds[family]
	if !held {
		return nil, fmt.Errorf("registry: no family %q; it has %v", family,
			Families())
	}
	entry, known := found.Named(name)
	if !known {
		return nil, fmt.Errorf("registry: no %s named %q", family, name)
	}
	if !strings.HasPrefix(entry.kind, path+"/") {
		return nil, fmt.Errorf("registry: %q is a %s, not a %s", name,
			entry.kind, family)
	}
	return entry, nil
}
