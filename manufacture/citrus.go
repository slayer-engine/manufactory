package manufacture

import (
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/plants/citrus"
	"github.com/slayer-engine/scrith/maths"
)

// citrusTree is a citrus in a tub, from its row of the citrus book. The
// package citrus grows it; its soil is at y nought. It is evergreen, and
// flowers and fruits at once, so it has no season and no stage.
type citrusTree struct{ profile citrus.Profile }

// citrusBook is the embedded citrus book, read and checked once.
var citrusBook = sync.OnceValues(func() (*citrus.Book, error) {
	return citrus.Read(citrus.BookName, citrus.Embedded())
})

// citrusRows is a kind for every row of the citrus book.
func citrusRows() map[string]maker {
	book, err := citrusBook()
	if err != nil {
		panic(err)
	}
	rows := map[string]maker{}
	for _, name := range book.Kinds() {
		row, _ := book.Get(name)
		rows[name] = citrusTree{profile: row}
	}
	return rows
}

// owner is the package that grows it.
func (citrusTree) owner() string { return packagePath[citrus.Profile]() }

// extent is the tree's box, said from where its wood and leaves are.
func (row citrusTree) extent(from seed) (maths.Box, error) {
	if !from.made() {
		return maths.Box{}, errGood
	}
	return citrus.Bounds(row.profile, from.number)
}

// made is the tree of a seed.
func (row citrusTree) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	things, err := citrus.Make(row.profile, from.number)
	if err != nil {
		return good{}, err
	}
	return good{native: things}, nil
}

// madeAt is the same tree at every detail: it is seen from across a room.
func (row citrusTree) madeAt(from seed, _ string) (good, error) {
	return row.made(from)
}

// rungs of a citrus are all four, each the same.
func (citrusTree) rungs() []string { return Complexities() }
