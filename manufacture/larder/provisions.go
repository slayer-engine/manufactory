package larder

import (
	_ "embed"
	"maps"
	"slices"
	"sync"
)

//go:embed provisions.yaml
var provisionRows []byte

// provisions is the book of what comes dry, read once.
var provisions = sync.OnceValues(func() (map[string]Contents, error) {
	var book struct{ Provisions map[string]Contents }
	err := strictly(provisionRows, &book)
	return book.Provisions, err
})

// Provisions are the names of what comes in sacks, crates, nets and on hooks.
func Provisions() []string {
	book, err := provisions()
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book))
}

// Provision is one of them, and whether there is any such.
func Provision(name string) (Contents, bool) {
	book, err := provisions()
	if err != nil {
		return Contents{}, false
	}
	found, known := book[name]
	return found, known
}
