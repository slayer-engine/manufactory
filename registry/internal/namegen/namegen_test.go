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

func TestAListWithoutRepeatsBuilds(t *testing.T) {
	if out, built := buildGenerated(t, cleanList); !built {
		t.Fatalf("a list with no repeats did not build:\n%s", out)
	}
}

func TestAShortNameClaimedTwiceDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t, cleanList+"C | alpha | - | things/c\n")
	if built || !strings.Contains(out, "duplicate key") {
		t.Fatalf("built %v, compiler said:\n%s", built, out)
	}
}

func TestAScienceNameClaimedTwiceDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t,
		cleanList+"C | gamma | Alpha alpha | things/c\n")
	if built || !strings.Contains(out, "duplicate key") {
		t.Fatalf("built %v, compiler said:\n%s", built, out)
	}
}

func TestAShortNameThatIsAnotherScienceNameDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t,
		cleanList+"C | Alpha alpha | - | things/c\n")
	if built || !strings.Contains(out, "duplicate key") {
		t.Fatalf("built %v, compiler said:\n%s", built, out)
	}
}

func TestAnIdClaimedTwiceDoesNotBuild(t *testing.T) {
	out, built := buildGenerated(t, cleanList+"A | other | - | things/c\n")
	if built {
		t.Fatalf("a repeated id built:\n%s", out)
	}
}

func TestParseRefusesWhatIsNotAFourFieldLine(t *testing.T) {
	for _, line := range []string{"A | alpha | - ", "9A | a | - | k",
		"A | | - | k", "A | a | - | "} {
		if _, err := Parse(strings.NewReader(line)); err == nil {
			t.Errorf("accepted %q", line)
		}
	}
}

func TestParseSkipsCommentsAndBlanks(t *testing.T) {
	rows, err := Parse(strings.NewReader("# note\n\nA | a | - | k\n"))
	if err != nil || len(rows) != 1 || rows[0].Science != "" {
		t.Fatalf("rows %v, error %v", rows, err)
	}
}
