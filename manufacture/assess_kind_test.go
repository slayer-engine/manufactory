// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// notesOf is what assess says of a kind, by code.
func notesOf(t *testing.T, name string) map[string][]string {
	t.Helper()
	row, err := KindNamed(name)
	if err != nil {
		t.Fatal(err)
	}
	report, err := AssessKind(t.Context(), row)
	if err != nil {
		t.Fatal(err)
	}
	said := map[string][]string{}
	for _, one := range report.Findings() {
		said[one.Code] = append(said[one.Code], one.Message)
	}
	return said
}

// TestANoteOnAnEngineNamesThePartInItsRecipe
//
//	tests: AssessKind
//	behaviour: a machine from a recipe is told of by the ids in it, and
//	its inner works are never called buried
//	ft:id=manufacture.assess_kind.a_note_names_the_recipes_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestANoteOnAnEngineNamesThePartInItsRecipe(t *testing.T) {
	t.Parallel()
	said := notesOf(t, "rb26dett-power-unit")
	if n := len(said[massess.CodePartBuried]); n != 0 {
		t.Errorf("%d inner parts are called buried", n)
	}
	for _, all := range said {
		for _, one := range all {
			if !strings.Contains(one, "/") || strings.HasPrefix(one, "gadget ") {
				t.Errorf("no path in %q", one)
			}
		}
	}
}

// TestANoteOnAThingMadeInCodeNamesTheLine
//
//	tests: AssessKind, whereMade
//	behaviour: a telescope built in code is told of by file and line, and
//	parts are not stamped when nothing is being assessed
//	ft:id=manufacture.assess_kind.a_note_names_the_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestANoteOnAThingMadeInCodeNamesTheLine(t *testing.T) {
	lines := 0
	for _, all := range notesOf(t, "rubin") {
		for _, one := range all {
			if strings.Contains(one, ".go:") {
				lines++
			}
		}
	}
	if lines == 0 {
		t.Error("no note names a line of code")
	}
	if at := whereMade(); at != (madeAt{}) {
		t.Errorf("a part was stamped %+v with nothing being assessed", at)
	}
}

// TestEveryKindOfThingCanBeAsked
//
//	tests: AssessKind
//	behaviour: a statue, a person, a house, a boat and a plant each give a
//	report and no error, whatever it says
//	ft:id=manufacture.assess_kind.every_kind_can_be_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryKindOfThingCanBeAsked(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"gargoyle-orca-granite",
		"adult-human-auricle", "village-house", "ferry", "brugmansia"} {
		notesOf(t, name)
	}
}
