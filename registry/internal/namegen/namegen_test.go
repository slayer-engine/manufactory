// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package namegen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// moduleFile is the go.mod of the throwaway module the generated file
// is built in.
const moduleFile = "module namegentest\n\ngo 1.27.4\n"

// filePermission is the mode of the files the test writes.
const filePermission = 0o644

// buildGenerated writes the file generated from a list into a module of
// its own in a temporary folder and builds it, giving the compiler's
// words and whether it built.
func buildGenerated(t *testing.T, list string) (string, bool) {
	t.Helper()
	rows, err := Parse(strings.NewReader(list))
	if err != nil {
		t.Fatal(err)
	}
	code, err := Generate(rows, "registry")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	for name, content := range map[string][]byte{"go.mod": []byte(moduleFile),
		"names_gen.go": code} {
		if err := os.WriteFile(filepath.Join(folder, name), content,
			filePermission); err != nil {
			t.Fatal(err)
		}
	}
	build := exec.Command("go", "build", "./...")
	build.Dir = folder
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local",
		"GOFLAGS=")
	out, err := build.CombinedOutput()
	return string(out), err == nil
}

const cleanList = `
A | alpha | Alpha alpha | things/a
B | beta  | -           | things/b
`

// TestAListWithoutRepeatsBuilds
//
//	tests: Parse, Generate
//	behaviour: code generated from a list with no repeats compiles
//	ft:id=registry.internal.namegen.namegen.a_list_without_repeats_builds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:objective=none
//	added: 2026-12-10
func TestAListWithoutRepeatsBuilds(t *testing.T) {
	if out, built := buildGenerated(t, cleanList); !built {
		t.Fatalf("a list with no repeats did not build:\n%s", out)
	}
}

// TestAShortNameClaimedTwiceDoesNotBuild
//
//	tests: Parse, Generate
//	behaviour: a repeated short name makes the generated code fail with a duplicate key
//	ft:id=registry.internal.namegen.namegen.a_short_name_claimed_twice_does_not_build
//	ft:role=correctness
//	ft:inputs=inline
//	ft:objective=none
//	added: 2026-12-10
func TestAShortNameClaimedTwiceDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t, cleanList+"C | alpha | - | things/c\n")
	if built || !strings.Contains(out, "duplicate key") {
		t.Fatalf("built %v, compiler said:\n%s", built, out)
	}
}

// TestAScienceNameClaimedTwiceDoesNotBuild
//
//	tests: Parse, Generate
//	behaviour: a repeated science name makes the generated code fail with a duplicate key
//	ft:id=registry.internal.namegen.namegen.a_science_name_claimed_twice_does_not_build
//	ft:role=correctness
//	ft:inputs=inline
//	ft:objective=none
//	added: 2026-12-10
func TestAScienceNameClaimedTwiceDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t,
		cleanList+"C | gamma | Alpha alpha | things/c\n")
	if built || !strings.Contains(out, "duplicate key") {
		t.Fatalf("built %v, compiler said:\n%s", built, out)
	}
}

// TestAShortNameThatIsAnotherScienceNameDoesNotBuild
//
//	tests: Parse, Generate
//	behaviour: a short name equal to another row's binomial stops the generated code compiling
//	ft:id=registry.internal.namegen.namegen.a_short_name_that_is_another_science_name_does_not_build
//	ft:role=correctness
//	ft:inputs=inline
//	ft:objective=none
//	added: 2026-12-10
func TestAShortNameThatIsAnotherScienceNameDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t,
		cleanList+"C | Alpha alpha | - | things/c\n")
	if built || !strings.Contains(out, "duplicate key") {
		t.Fatalf("built %v, compiler said:\n%s", built, out)
	}
}

// TestAnIdClaimedTwiceDoesNotBuild
//
//	tests: Parse, Generate
//	behaviour: a repeated id stops the generated code compiling
//	ft:id=registry.internal.namegen.namegen.an_id_claimed_twice_does_not_build
//	ft:role=correctness
//	ft:inputs=inline
//	ft:objective=none
//	added: 2026-12-10
func TestAnIdClaimedTwiceDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t, cleanList+"A | other | - | things/c\n")
	if built {
		t.Fatalf("a repeated id built:\n%s", out)
	}
}

// TestParseRefusesWhatIsNotAFourFieldLine
//
//	tests: Parse
//	behaviour: a line with a missing or empty field, or an id starting with a digit, is refused
//	ft:id=registry.internal.namegen.namegen.parse_refuses_what_is_not_a_four_field_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestParseRefusesWhatIsNotAFourFieldLine(t *testing.T) {
	for _, line := range []string{"A | alpha | - ", "9A | a | - | k",
		"A | | - | k", "A | a | - | "} {
		if _, err := Parse(strings.NewReader(line)); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

// TestParseSkipsCommentsAndBlanks
//
//	tests: Parse
//	behaviour: comments and blank lines are skipped, and a dash leaves the science name empty
//	ft:id=registry.internal.namegen.namegen.parse_skips_comments_and_blanks
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-10
func TestParseSkipsCommentsAndBlanks(t *testing.T) {
	rows, err := Parse(strings.NewReader("# note\n\nA | a | - | k\n"))
	if err != nil || len(rows) != 1 || rows[0].Science != "" {
		t.Fatalf("rows %v, error %v", rows, err)
	}
}
