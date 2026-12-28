// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package registry

import (
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
)

// TestEveryJIsFoundByHerClass
//
//	tests: OfClass, Entry.Class
//	behaviour: asking for a class of the whole registry gives the boats whose
//	own files say it, sure of every one, each where her class lives
//	ft:id=registry.yachts.every_j_is_found_by_her_class
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryJIsFoundByHerClass(t *testing.T) {
	class, err := sailing.ClassNamed("j")
	if err != nil {
		t.Fatal(err)
	}
	result := Select(defaultRegistry(t).Under(""), OfClass("j"))
	if result.SetAside != 0 {
		t.Errorf("it could not tell of %d", result.SetAside)
	}
	var names []string
	for _, entry := range result.Kept {
		names = append(names, entry.Names().Short)
		if !under(entry.Kind(), class.Path) {
			t.Errorf("%s is at %s", entry.Names().Short, entry.Kind())
		}
	}
	if !slices.Contains(names, "black-j") {
		t.Errorf("the j's are %v", names)
	}
}

// TestWhatIsOfNoClassIsNoJ
//
//	tests: OfClass, Entry.Class
//	behaviour: a boat of no class, a machine and an animal say that a class
//	does not apply, and no boat is found by a class there is not
//	anti-test of: TestEveryJIsFoundByHerClass
//	ft:id=registry.yachts.what_is_of_no_class_is_no_j
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestWhatIsOfNoClassIsNoJ(t *testing.T) {
	found := defaultRegistry(t)
	for _, name := range []string{"sampan", "ohio", "b-1"} {
		entry, known := found.Named(name)
		if !known || entry.Class().State != NotApplicable {
			t.Errorf("%s is of a class", name)
		}
	}
	if kept := Select(found.Under(""), OfClass("k")).Kept; len(kept) != 0 {
		t.Errorf("%d boats are of a class there is not", len(kept))
	}
}

// TestABoatWithNoRowIsToldTheRow
//
//	tests: profilesLeft, rowsFor, identifier
//	behaviour: the refusal of a boat that has no row has in it the very row
//	that the list has for her
//	ft:id=registry.yachts.a_boat_with_no_row_is_told_the_row
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABoatWithNoRowIsToldTheRow(t *testing.T) {
	err := profilesLeft(map[string]entryMaker{"black-j": nil})
	row := nameRows[slices.IndexFunc(nameRows, func(row nameRow) bool {
		return row.Short == "black-j"
	})]
	want := row.ID + " | black-j | - | " + row.Kind
	if err == nil || !strings.Contains(err.Error(), want) ||
		!strings.Contains(err.Error(), "go generate") {
		t.Errorf("the refusal has not the row %q: %v", want, err)
	}
	if got := identifier("49er-skiff"); got != "The49erSkiff" {
		t.Errorf("a name in code may not be %q", got)
	}
}

// TestAThingWithNoFolderIsToldNoRow
//
//	tests: rowsFor, checkPlaces
//	behaviour: no row is made up for what is not a vehicle in its own folder,
//	and a boat out of her class's folder is told which to move to
//	anti-test of: TestABoatWithNoRowIsToldTheRow
//	ft:id=registry.yachts.a_thing_with_no_folder_is_told_no_row
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAThingWithNoFolderIsToldNoRow(t *testing.T) {
	if rows := rowsFor([]string{"b-1", "a-tapir"}); rows != "" {
		t.Errorf("rows were made up: %s", rows)
	}
	const wrong = "machines/vehicles/watercraft/surface/black-j"
	stray := &Entry{names: Names{Short: "black-j"}, kind: wrong,
		file: manufacture.VehicleFile("black-j")}
	if err := checkPlaces([]*Entry{stray}, ""); err == nil ||
		!strings.Contains(err.Error(), wrong) {
		t.Errorf("a yacht among the ferries: %v", err)
	}
}
