// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// placed is an entry of a kind made from a file.
func placed(short, kind, file string) *Entry {
	return &Entry{names: Names{Short: short}, kind: kind, file: file}
}

const akulaKind = "machines/vehicles/watercraft/submarines/akula"

// TestAThingOutOfPlaceIsRefused
//
//	tests: checkPlaces, inPlace
//	behaviour: a thing at the top, in a folder of its own devising, beside the
//	wrong kin or saying nothing is refused by name, and told where to go
//	ft:id=registry.place.out_of_place_is_refused
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAThingOutOfPlaceIsRefused(t *testing.T) {
	for name, file := range map[string]string{
		"at the top":        "akula.yaml",
		"in an old folder":  "vehicles/akula.yaml",
		"too high up":       "machines/vehicles/akula.yaml",
		"beside wrong kin":  "machines/vehicles/watercraft/surface/akula.yaml",
		"nearly the folder": "machines/vehicles/watercraft/submarines/akula-2/akula.yaml",
		"saying nothing":    "",
	} {
		err := checkPlaces([]*Entry{placed("akula", akulaKind, file)}, "")
		if !errors.Is(err, ErrOutOfPlace) || !strings.Contains(err.Error(), "akula") {
			t.Errorf("%s: %v", name, err)
		}
		if file != "" && !strings.Contains(err.Error(), "move that to manufacture/"+akulaKind) {
			t.Errorf("%s: it does not say where to go: %v", name, err)
		}
	}
}

// TestAThingInItsPlaceIsKept is the anti-test: nothing in order is refused.
//
//	tests: checkPlaces, inPlace
//	behaviour: its own folder, its kin's and its family's will all do
//	ft:id=registry.place.in_place_is_kept
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAThingInItsPlaceIsKept(t *testing.T) {
	entries := []*Entry{
		placed("akula", akulaKind, akulaKind+"/akula.yaml"),
		placed("ohio", "machines/vehicles/watercraft/submarines/ohio", "machines/vehicles/watercraft/submarines/ohio.yaml"),
		placed("a-pterosaur", "animals/vertebrates/reptiles/pterosaurs/a-pterosaur", "animals/vertebrates/reptiles/profiles.yaml"),
	}
	if err := checkPlaces(entries, "# nothing\n"); err != nil {
		t.Error(err)
	}
}

// TestTheListOfExcusesOnlyShrinks
//
//	tests: checkPlaces
//	behaviour: an old file is let off, a new one beside it is not, and an
//	excuse for a file that has moved is refused
//	ft:id=registry.place.excuses_only_shrink
//	ft:role=correctness
//	ft:inputs=table
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheListOfExcusesOnlyShrinks(t *testing.T) {
	old := placed("akula", akulaKind, "vehicles/akula.yaml")
	if err := checkPlaces([]*Entry{old}, "vehicles/akula.yaml\n"); err != nil {
		t.Errorf("an excused file: %v", err)
	}
	beside := placed("kilo", "machines/vehicles/watercraft/submarines/kilo", "vehicles/kilo.yaml")
	if err := checkPlaces([]*Entry{old, beside}, "vehicles/akula.yaml\n"); !errors.Is(err, ErrOutOfPlace) {
		t.Errorf("a new file in the old folder: %v", err)
	}
	moved := placed("akula", akulaKind, akulaKind+"/akula.yaml")
	if err := checkPlaces([]*Entry{moved}, "vehicles/akula.yaml\n"); !errors.Is(err, ErrOutOfPlace) {
		t.Errorf("an excuse no longer needed: %v", err)
	}
}

// TestEveryEntryIsMadeFromARealFile
//
//	tests: madeFrom, defaultEntries
//	behaviour: the file an entry says it is made from is there, so a place
//	cannot be claimed in words alone
//	ft:id=registry.place.files_are_real
//	ft:role=correctness
//	ft:inputs=embedded
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryEntryIsMadeFromARealFile(t *testing.T) {
	const file = "family.go"
	read := madeFrom(file, func() (map[string]entryMaker, error) {
		return map[string]entryMaker{"one": func(nameRow) *Entry { return &Entry{} }}, nil
	})
	makers, err := read()
	if err != nil {
		t.Fatal(err)
	}
	if got := makers["one"](nameRow{}).file; got != file {
		t.Errorf("entry from %q, want %q", got, file)
	}
	for entry := range defaultRegistry(t).Under("") {
		if _, err := os.Stat(filepath.Join("..", "manufacture", filepath.FromSlash(entry.file))); err != nil {
			t.Errorf("%s: %v", entry.names.Short, err)
		}
	}
}
