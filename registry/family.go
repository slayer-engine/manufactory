package registry

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/plants/cereals"
	"github.com/slayer-engine/manufactory/manufacture/plants/citrus"
)

// familyKinds are the family words a scene says, each with the kind path
// its species are under. A scene names a family and a species; the
// registry finds the entry, and the family says which entries may answer.
var familyKinds = map[string]string{
	"fish":     "animals/vertebrates/fishes",
	"bird":     "animals/vertebrates/dinosaurs/theropods/birds",
	"pinniped": "animals/vertebrates/mammals/pinnipeds",
	"seasonal": "plants/seasonal",
	"citrus":   "plants/citrus",
	"conifer":  "plants/conifers",
	"cactus":   "plants/cacti",
	"cereal":   "plants/cereals",
	"theropod": "animals/vertebrates/dinosaurs/theropods",
	"squid":    "animals/molluscs/squid",
	"whale":    "animals/vertebrates/mammals/whales",
	"reptile":  "animals/vertebrates/reptiles",
	"snake":    "animals/vertebrates/reptiles/snakes",
	"sauropod": "animals/vertebrates/dinosaurs/sauropods",
	"bovid":    "animals/vertebrates/mammals/bovids",
	"canid":    "animals/vertebrates/mammals/canids",
	"fern":     "plants/ferns",
	"kelp":     "algae/kelp",
}

// familyOf is the family a kind path is a species of: the one whose path
// is the longest that begins it. A bird is under the theropods, and a
// snake under the reptiles, and each is of the family nearer to it.
func familyOf(kind string) string {
	family, longest := "", 0
	for word, path := range familyKinds {
		if strings.HasPrefix(kind, path+"/") && len(path) > longest {
			family, longest = word, len(path)
		}
	}
	return family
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

// Book is the book of profiles the registry builds a family from, by
// the name it is read under and its bytes. A test that needs a book of
// its own to read from a file starts from these, and a recipe's identity
// is taken from them. It refuses a family the registry holds no book of.
func Book(family string) (string, []byte, error) {
	switch family {
	case "fish", "bird", "pinniped", "theropod", "squid", "whale", "reptile",
		"snake", "sauropod", "bovid", "canid":
		return manufacture.EmbeddedAnimalBook(family)
	case "seasonal", "conifer", "fern", "cactus":
		return manufacture.EmbeddedPlantBook(family)
	case familyKelp:
		return manufacture.EmbeddedAlgaBook(family)
	case "cereal":
		return cereals.BookName, cereals.Embedded(), nil
	case "citrus":
		return citrus.BookName, citrus.Embedded(), nil
	}
	return "", nil, fmt.Errorf("registry: no book of the family %q", family)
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
	if file == builtinBook || strings.HasPrefix(file, builtinBook+"/") {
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
	_, held := familyKinds[family]
	if !held {
		return nil, fmt.Errorf("registry: no family %q; it has %v", family,
			Families())
	}
	entry, known := found.Named(name)
	if !known {
		return nil, fmt.Errorf("registry: no %s named %q", family, name)
	}
	if familyOf(entry.kind) != family {
		return nil, fmt.Errorf("registry: %q is a %s, not a %s", name,
			entry.kind, family)
	}
	return entry, nil
}
