// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// coachedCars are the facts of a car of each kind, and the words by which its
// kind is told. None of them is a car in the library but in its kind.
var coachedCars = map[string]struct{ facts, kind string }{
	"saloon": {"{year: 1999, doors: 4, body: saloon, length: 4.35, " +
		"width: 1.77, height: 1.415, wheelbase: 2.51, tyre: 0.634}", "boxy"},
	"wide": {"{year: 1975, doors: 2, body: coupe, length: 4.291, " +
		"width: 1.775, height: 1.32, wheelbase: 2.272, tyre: 0.62}",
		"wide-hipped"},
	"racer": {"{year: 1962, doors: 2, body: coupe, length: 4.325, " +
		"width: 1.60, height: 1.21, wheelbase: 2.40, tyre: 0.66}", "racing"},
	"small": {"{year: 1969, doors: 2, body: coupe, length: 4.14, " +
		"width: 1.63, height: 1.285, wheelbase: 2.305, tyre: 0.635}",
		"small round"},
	"tourer": {"{year: 1934, doors: 2, body: open, length: 3.55, " +
		"width: 1.38, height: 1.35, wheelbase: 2.39, tyre: 0.70}",
		"before the war"},
}

// coached is what an author is told of a file.
func coached(t *testing.T, file string) string {
	t.Helper()
	said, err := CoachVehicle(context.Background(), "car.yaml", []byte(file))
	if err != nil {
		t.Fatal(err)
	}
	return said
}

// begun is the whole file an author is handed for some facts.
func begun(t *testing.T, facts string) string {
	t.Helper()
	said := coached(t, "name: a-car\nfacts: "+facts+"\n")
	_, file, whole := strings.Cut(said, "version: 1\n")
	if !whole {
		t.Fatalf("no file was handed over:\n%s", said)
	}
	return "version: 1\n" + file
}

// opened finds an opening to be changed: the line as it is, and as it is to be.
var opened = regexp.MustCompile(
	`is now\n(.*)\n  Write in its place:\n(.*)\n`)

// railLine finds a rail on its line, and its name.
var railLine = regexp.MustCompile(`(?m)^      - \{name: ([a-z0-9-]+), .*$`)

// pasted does what a text says and nothing else, as an author would who
// cannot see: rails by name, openings by line, and new parts at the end.
func pasted(t *testing.T, file, said string) string {
	t.Helper()
	for _, change := range opened.FindAllStringSubmatch(said, -1) {
		if !strings.Contains(file, change[1]) {
			t.Fatalf("the file has no line %q", change[1])
		}
		file = strings.Replace(file, change[1], change[2], 1)
	}
	_, block, _ := strings.Cut(said, "WHAT TO WRITE")
	for _, rail := range railLine.FindAllStringSubmatch(block, -1) {
		old := regexp.MustCompile(`(?m)^      - \{name: ` + rail[1] + `, .*$`)
		file = old.ReplaceAllString(file, rail[0])
	}
	for line := range strings.Lines(block) {
		if strings.HasPrefix(line, "  - {name: ") {
			file += line
		}
	}
	return file
}

// TestABodyToBeginFromIsRight
//
//	tests: CoachVehicle
//	behaviour: the body handed over for each kind of car is valid and unfaulted, its glass pasted in too
//	ft:id=manufacture.vehicle_coach.a_body_to_begin_from_is_right
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABodyToBeginFromIsRight(t *testing.T) {
	t.Parallel()
	schema, err := jsonschema.NewCompiler().Compile(
		filepath.Join("vehicles", "vehicle.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for name, car := range coachedCars {
		t.Run(name, func(t *testing.T) {
			handed := coached(t, "name: a-car\nfacts: "+car.facts)
			if !strings.Contains(handed, car.kind) &&
				!strings.Contains(handed, strings.ReplaceAll(car.kind, "-", " ")) {
				t.Errorf("not told as %s:\n%.400s", car.kind, handed)
			}
			file := begun(t, car.facts)
			var document map[string]any
			if err := yaml.Unmarshal([]byte(file), &document); err != nil {
				t.Fatal(err)
			}
			delete(document, "known-by") // empty until its author fills it in
			if err := schema.Validate(document); err != nil {
				t.Error(err)
			}
			said := coached(t, file)
			if !strings.Contains(said, "wrong with the bare body.") {
				t.Fatalf("the bare body is faulted:\n%s", said)
			}
			if car.kind == "before the war" {
				return // it has no glass to cut
			}
			said = coached(t, pasted(t, file, said))
			if !strings.Contains(said, "wrong with the openings and the glass.") {
				t.Errorf("the glass given is faulted:\n%s", said)
			}
		})
	}
}

// TestASmallAuthorIsLedBack
//
//	tests: CoachVehicle
//	behaviour: wide arches, a flat nose and a stray box are each said first, and the written fix works
//	ft:id=manufacture.vehicle_coach.a_small_author_is_led_back
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASmallAuthorIsLedBack(t *testing.T) {
	t.Parallel()
	file := begun(t, coachedCars["saloon"].facts)
	oval := regexp.MustCompile(`oval: \[(\S+),(\S+),\S+,\S+\]`)
	wide := oval.ReplaceAllString(file, "oval: [$1,$2,0.74,0.74]")
	said := coached(t, wide)
	if !strings.Contains(said, "\n1. WHEEL ARCHES THAT DO NOT FIT") {
		t.Fatalf("the arches are not said first:\n%s", said)
	}
	said = coached(t, pasted(t, wide, said))
	if !strings.Contains(said, "wrong with the bare body.") {
		t.Errorf("the mend did not mend it:\n%s", said)
	}
	// Each rail begins as wide as it is four points back: a board on the
	// saloon, whose nose is wide, and a plate on the racer, whose nose is round.
	point := `\[(\S+?),(\S+?),(\S+?)\]`
	first := regexp.MustCompile(`points: \[` + strings.Repeat(point+",", 4))
	for _, name := range []string{"saloon", "racer"} {
		flat := first.ReplaceAllString(begun(t, coachedCars[name].facts),
			"points: [[$1,$11,$12],")
		said = coached(t, flat)
		if !strings.Contains(said, "\n1. A NOSE THAT IS A FLAT PLATE") {
			t.Fatalf("%s: the nose is not said first:\n%s", name, said)
		}
		said = coached(t, pasted(t, flat, said))
		if !strings.Contains(said, "wrong with the bare body.") {
			t.Errorf("%s: the mend did not mend the nose:\n%s", name, said)
		}
	}
	boxed := file + "  - {name: cabin/interior, shape: box, finish: dark, " +
		"mirror: true, at: [0.35,0.6,0], size: [0.7,0.9,4.0]}\n"
	said = coached(t, boxed)
	if !strings.Contains(said, "\n1. A DARK BOX THAT STANDS OUT") ||
		!strings.Contains(said, "Take the part cabin/interior out") {
		t.Errorf("the box is not said first:\n%s", said)
	}
}

// TestTheFirstThingSaidIsTheWorst
//
//	tests: CoachVehicle
//	behaviour: at most three faults are told in full, body before glass, and the rest are only named
//	ft:id=manufacture.vehicle_coach.the_first_thing_said_is_the_worst
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestTheFirstThingSaidIsTheWorst(t *testing.T) {
	t.Parallel()
	file := begun(t, coachedCars["saloon"].facts)
	file = strings.ReplaceAll(file, "finish: gunmetal, ", "")
	file = strings.Replace(file, "width: 1.77", "width: 1.69", 1)
	file = regexp.MustCompile(`at: \[(\S+),0.317,`).
		ReplaceAllString(file, "at: [$1,0.4,")
	file += "  - {name: glass/door, shape: trace, finish: window-glass, " +
		"mirror: true, trace: {part: body/shell, view: side, outline: " +
		"[[-0.3,0.95],[0.3,0.95],[0.3,1.1],[-0.1,1.1]], deep: 0.01}}\n"
	said := coached(t, file)
	for number, want := range []string{"A SIZE THAT IS NOT", "A TYRE THAT",
		"WHEEL"} {
		if number < 2 && !strings.Contains(said, "\n"+
			fmt.Sprint(number+1)+". "+want) {
			t.Errorf("thing %d is not %q", number+1, want)
		}
	}
	if strings.Contains(said, "\n4. ") || !strings.Contains(said,
		"for later: ") || !strings.Contains(said, "no windscreen") {
		t.Errorf("more than three are said, or the rest not named")
	}
	if strings.Contains(said, "the colour of the body") {
		t.Errorf("the finish is spoken of before its stage")
	}
	if t.Failed() {
		t.Log(said)
	}
}

// daytonaSaid is what a fair author would say of the Shelby Daytona coupe of
// 1964: its published facts, and the five things it is known by.
const daytonaSaid = `facts: {year: 1964, doors: 2, body: coupe, length: 4.15, width: 1.72, height: 1.18, wheelbase: 2.286, tyre: 0.68}
known-by:
  - {name: a roof that falls straight to the tail, part: body/shell, seen: side, shows: straight, at: [0.62, 0.95]}
  - {name: a tail chopped off upright, part: body/shell, seen: rear, shows: chopped, at: [1]}
  - {name: a long low nose between raised wings, part: body/shell, seen: front, shows: raised, at: [0.05, 0.3]}
  - {name: a break where the bonnet meets the screen, part: body/shell, seen: side, shows: break, at: [0.4]}
  - {name: pipes along the sills, part: exhaust/pipe, seen: side}
parts:
`

// TestASmoothCarThatIsNobodysIsToldSo
//
//	tests: CoachVehicle
//	behaviour: a smooth car without its known shapes is told which it lacks and what to look up
//	ft:id=manufacture.vehicle_coach.a_smooth_car_that_is_nobodys_is_told_so
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASmoothCarThatIsNobodysIsToldSo(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("testdata", "daytona-round-3.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	said := coached(t, strings.Replace(string(raw), "\nparts:\n",
		"\n"+daytonaSaid, 1))
	for _, want := range []string{
		"\n1. A BODY WITHOUT THE SHAPES THIS CAR IS KNOWN BY",
		`"a roof that falls straight to the tail" is said to be a straight`,
		"But the outline", "is one curve", `"a long low nose between raised wings"`, "look up"} {
		if !strings.Contains(said, want) {
			t.Errorf("it does not say %q", want)
		}
	}
	for _, not := range []string{"WHAT TO WRITE",
		`"a tail chopped off upright" is said`} {
		if strings.Contains(said, not) {
			t.Errorf("it says %q", not)
		}
	}
	if t.Failed() {
		t.Log(said)
	}
}

// TestAFileWithNothingIsAskedForFacts
//
//	tests: CoachVehicle
//	behaviour: files with no facts, millimetre sizes or unreadable or unbuildable parts are told why
//	ft:id=manufacture.vehicle_coach.a_file_with_nothing_is_asked_for_facts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFileWithNothingIsAskedForFacts(t *testing.T) {
	for _, one := range []struct{ file, want string }{
		{"", "wheelbase:   # front hub to rear hub"},
		{"name: some-car", "name: some-car\n"},
		{"name: a\nfacts: {length: 4350}", "Write length: 4.35"},
		{"name: [", "cannot be read"},
		{"version: 1\nname: a\nparts: [{name: b, shape: brick}]",
			"cannot be built yet"},
	} {
		if said := coached(t, one.file); !strings.Contains(said, one.want) {
			t.Errorf("%q: want %q in\n%s", one.file, one.want, said)
		}
	}
}
