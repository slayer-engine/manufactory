// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"testing"
)

// aboardExample is a machine with a shell it is shown in when it is alone, and
// a longer shaft for when it is in its ship.
const aboardExample = `version: gadget-assembly/v1
name: example
title: An engine and its shell
fiction: true
geometry-notes: made up
parts:
  - {id: drum, solid: {kind: cylinder, finish: steel, radius: 0.5, length: 1}}
  - id: shell
    aboard: false
    parts:
      - {id: skin, solid: {kind: ring, finish: steel, radius: 1, bore: 0.9, length: 2}}
  - {id: shaft-on, aboard: true, at: [0,0,1], solid: {kind: cylinder, finish: steel, radius: 0.1, length: 1}}
`

// partPaths are the parts of the example that one component of it has.
func partPaths(t *testing.T, component string) []string {
	t.Helper()
	spec, err := readMechanism([]byte(aboardExample))
	if err != nil {
		t.Fatal(err)
	}
	view, err := mechanismSelection(spec, component)
	if err != nil {
		t.Fatalf("%q: %v", component, err)
	}
	paths := make([]string, 0, len(view.parts))
	for _, part := range view.parts {
		paths = append(paths, part.path)
	}
	return paths
}

// TestAMachineAboardLeavesItsShellBehind
//
//	tests: mechanismNode.seen, mechanismSelection
//	behaviour: a part that is only for the machine alone is there in every view
//	  but aboard, one that is only for aboard is there in no other, and what
//	  says neither is in all of them
//	ft:id=manufacture.gadget_mechanism.aboard_leaves_its_shell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAMachineAboardLeavesItsShellBehind(t *testing.T) {
	alone := []string{"drum", "shell/skin"}
	for _, view := range []string{"", "assembled", "exploded", "cutaway"} {
		if got := partPaths(t, view); !slices.Equal(got, alone) {
			t.Errorf("%q has %v, want %v", view, got, alone)
		}
	}
	if got, want := partPaths(t, "aboard"),
		[]string{"drum", "shaft-on"}; !slices.Equal(got, want) {
		t.Errorf("aboard has %v, want %v", got, want)
	}
}

// TestAPartThatIsNotAboardCannotBeAskedFor is the anti-test.
//
//	tests: mechanismSelection
//	behaviour: asked for the shell by its name aboard, or the longer shaft
//	  alone, it says that there are no such parts
//	anti-test of: TestAMachineAboardLeavesItsShellBehind
//	ft:id=manufacture.gadget_mechanism.not_aboard_not_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPartThatIsNotAboardCannotBeAskedFor(t *testing.T) {
	spec, err := readMechanism([]byte(aboardExample))
	if err != nil {
		t.Fatal(err)
	}
	for _, component := range []string{"aboard/shell", "assembled/shaft-on"} {
		if _, err := mechanismSelection(spec, component); err == nil {
			t.Errorf("%s was found", component)
		}
	}
}
