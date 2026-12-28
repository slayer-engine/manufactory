// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import "testing"

// TestProfileLookupDoesNotExposeBookStations
//
//	tests: Book.Get, Default
//	behaviour: editing a looked-up orca's stations leaves the book's as they were
//	ft:id=manufacture.profiles.profile_lookup_does_not_expose_book_stations
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-24
func TestProfileLookupDoesNotExposeBookStations(t *testing.T) {
	first, found := Default().Get("orca")
	if !found || len(first.Stations) == 0 {
		t.Fatal("missing embedded orca")
	}
	before := first.Stations[0]
	first.Stations[0][1]++
	again, found := Default().Get("orca")
	if !found || again.Stations[0] != before {
		t.Fatal("mutating a returned profile changed its book")
	}
}
