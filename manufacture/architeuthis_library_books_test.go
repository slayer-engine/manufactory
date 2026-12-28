// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// shelved counts a room's books, and how many metres of shelf they stand on.
func shelved(t *testing.T, name string) (books int, metres float64) {
	t.Helper()
	spec, err := builtinSpec(name)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range spec.Parts {
		if part.Shape != "bookcase" {
			continue
		}
		long := 0.0
		for _, room := range part.shelves() {
			long += room.to - room.from
		}
		count := part.books(newBookBindings()).count
		t.Logf("%-24s %5d books on %6.1f m", part.Name, count, long)
		books, metres = books+count, metres+long
	}
	return books, metres
}

// libraryLeast is the fewest books the library may hold. Picked: it is what
// the ship's papers have said she carries since 2026-12-23.
const libraryLeast = 5000

// TestTheLibraryHoldsItsBooks
//
//	tests: vehiclePartSpec.books, vehiclePartSpec.shelves
//	behaviour: the library's cases hold five thousand books or more
//	ft:id=manufacture.architeuthis_library_books.the_library_holds_its_books
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheLibraryHoldsItsBooks(t *testing.T) {
	books, metres := shelved(t, "architeuthis-library")
	t.Logf("%d books on %.1f m of shelf, %.1f mm each", books, metres,
		1000*metres/float64(books))
	if books < libraryLeast {
		t.Errorf("%d books, want %d or more", books, libraryLeast)
	}
}

// TestARoomWithNoShelvesHoldsNoBooks
//
//	tests: vehiclePartSpec.books
//	behaviour: a room with no bookcase counts none, so the count is of cases
//	anti-test of: TestTheLibraryHoldsItsBooks
//	ft:id=manufacture.architeuthis_library_books.a_room_with_no_shelves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestARoomWithNoShelvesHoldsNoBooks(t *testing.T) {
	if books, _ := shelved(t, "architeuthis-bath"); books != 0 {
		t.Errorf("%d books in the bath", books)
	}
}
