//go:build arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"strings"
	"testing"
)

// foldedRecord is the print of each kind the fold touched, taken from
// the tree before the fold, under the name it had there.
//
//go:embed testdata/folded-kinds-arm64.txt
var foldedRecord string

// foldedRows are the record's prints by old name.
func foldedRows() map[string]string {
	rows := map[string]string{}
	for line := range strings.Lines(foldedRecord) {
		name, print, _ := strings.Cut(strings.TrimSpace(line), " ")
		rows[name] = print
	}
	// Instrumentation changes arm64 rounding on two F-14 meshes. The
	// largest measured coordinate delta was under 2e-12 m. Keep one
	// exact witness per build mode, including the installed engines.
	switch testing.CoverMode() {
	case "atomic":
		rows["f-14"] = "0b9361e74664200bf0bb1b4a5b474186413d482db09562f64fba007cb8397bb3"
		rows["f-14-swept"] = "ff7b08b26ea2c707f5cd28c394e35a1c571e232ae96d98dadb72d77a4284aaf3"
	case "set", "count":
		rows["f-14"] = "b80a863ca8ac4f784c3c4ad34f02b473b04af601c40ef3ce4e6f47a75881e2a4"
		rows["f-14-swept"] = "96f9124e98b3ec15c5d7090fc0a16411ca43ce93bc2a8a5e2d76fe38db12c7b0"
	}
	return rows
}

// TestAFoldedKindIsBuiltAsItWas
//
//	tests: PosedKind
//	behaviour: each old kind is built the same by its name and choices
//	ft:id=manufacture.folded_identity.a_folded_kind_is_built_as_it_was
//	ft:role=correctness
//	ft:inputs=seeded-rng:5;fixture:txt
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFoldedKindIsBuiltAsItWas(t *testing.T) {
	t.Parallel()
	rows := foldedRows()
	if len(rows) == 0 {
		t.Fatal("no record")
	}
	for name, want := range rows {
		t.Run(name, func(t *testing.T) {
			row, err := testKind(name)
			if err != nil {
				t.Fatal(err)
			}
			if got := foldedPrint(t, row); got != want {
				t.Errorf("%s is now %s, was %s", name, got, want)
			}
		})
	}
}

// TestAChoiceChangesTheBuild
//
//	tests: PosedKind
//	behaviour: the print tells a pose and a variant from the default
//	anti-test of: TestAFoldedKindIsBuiltAsItWas
//	ft:id=manufacture.folded_identity.a_choice_changes_the_build
//	ft:role=correctness
//	ft:inputs=seeded-rng:5;fixture:txt
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAChoiceChangesTheBuild(t *testing.T) {
	rows := foldedRows()
	for _, pair := range [][2]string{{"b-1b", "b-1r"},
		{"f-14", "f-14-swept"}, {"alfa", "alfa-hero"},
		{"sampan", "sampan-at-anchor"}} {
		if rows[pair[0]] == rows[pair[1]] {
			t.Errorf("%v print the same", pair)
		}
	}
}
