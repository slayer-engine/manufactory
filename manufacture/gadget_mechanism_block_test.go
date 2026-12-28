package manufacture

import (
	"context"
	"strings"
	"testing"

	massess "github.com/slayer-engine/manufactory/assess"
)

// guideFour reads the long-block guide's example with the packaged
// libraries, for one component of it.
func guideFour(t *testing.T, text, component string) (Kind, error) {
	t.Helper()
	return ReadGadgetAssemblyWithLibraries("example.yaml", []byte(text),
		component, func(name string) ([]byte, error) {
			return propulsionProfiles.ReadFile("propulsion/" + name)
		})
}

// TestTheLongBlockExampleHasNothingToAnswerFor checks that what the guide
// teaches builds, is cast, and draws no note.
//
//	tests: AssessKind, ReadGadgetAssemblyWithLibraries
//	behaviour: the guide's long block example builds and its assessment reports nothing
//	added: 2026-12-22
func TestTheLongBlockExampleHasNothingToAnswerFor(t *testing.T) {
	row, err := guideFour(t, massess.LongBlockExample, "")
	if err != nil {
		t.Fatal(err)
	}
	report, err := AssessKind(context.Background(), row)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range report.Findings() {
		t.Errorf("%s", one.Message)
	}
}

// TestACutawayLeavesTheCastingsOff checks that the cutaway shows the
// plates alone.
//
//	tests: gadgetAssemblyView, ReadGadgetAssemblyWithLibraries
//	behaviour: a cutaway view of the long block example holds none of the castings
//	added: 2026-12-22
func TestACutawayLeavesTheCastingsOff(t *testing.T) {
	row, err := guideFour(t, massess.LongBlockExample, "cutaway")
	if err != nil {
		t.Fatal(err)
	}
	view, _, err := gadgetAssemblyView(row)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range view.parts {
		if strings.Contains(part.path, "long-block") {
			t.Fatalf("%s is in the cutaway", part.path)
		}
	}
}

// TestALongBlockRefusesABankItCannotFind checks that a mistyped bank and a
// bracket to nothing are told.
//
//	tests: ReadGadgetAssemblyWithLibraries
//	behaviour: a long block whose bank or bracket names nothing is refused
//	added: 2026-12-22
func TestALongBlockRefusesABankItCannotFind(t *testing.T) {
	for old, new := range map[string]string{
		"id: inline-head":        "id: other-head",
		"hold: accessories/pump": "hold: accessories/absent",
	} {
		text := strings.Replace(massess.LongBlockExample, old, new, 1)
		if _, err := guideFour(t, text, ""); err == nil {
			t.Errorf("%s was accepted", new)
		}
	}
}
