package conifers_test

import (
	"fmt"
	"testing"

	"github.com/janearc/slayer/manufacture"
)

// A conifer is the one grown as a mesh: whorls of branches, each with its
// sleeve of needles, which the GPU traces with its own ray queries. The
// lines below are what each conifer in the book made, as `catalogue hash
// --books --seeds 1,2 --match '^plant/conifer'` printed them: how many
// things it made, and a SHA-256 of every corner, face, placement and
// material name. A change to how a conifer is grown shows as a changed
// line, and so does a change to what it refuses.

// refusedShoot is what a conifer with no loose shoot says to being asked
// for one.
const refusedShoot = `refused manufacture: conifer "%s" has no loose ` +
	`shoot representation`

// recording is one conifer at one seed and the line it made.
type recording struct {
	species string
	shoot   bool
	seed    uint64
	line    string
}

// recorded is every conifer of the book, and its shoot, at seeds 1 and 2.
var recorded = []recording{
	{"coast-redwood", false, 1,
		"2 03124de4fe177bd47001d55b60b7487153154f5aff9e9f75891abcbf6acf9751"},
	{"coast-redwood", true, 1,
		"2 1f20cb6750cedcc0d4f4289d74bd704f5b9590a71b101cb617ff9b595630925a"},
	{"coast-redwood", false, 2,
		"2 618345713a4bfa0aa2d9aaaeacc02db98b9cc49e4f122a49e0a4dc95f6e5b40a"},
	{"coast-redwood", true, 2,
		"2 07db866fe71bc4af7ffbb6640fdb36962db1d4716b21527e63a066f4a9f6f21d"},
	{"giant-sequoia", false, 1,
		"2 56e06c9e4003221c4b8c950978fd00abac66e137be79cccbcfab49843ce76940"},
	{"giant-sequoia", true, 1,
		"2 6b87baf0e7ca24f644dab068591d0cfcd302438337939baaef1c5eb442b72390"},
	{"giant-sequoia", false, 2,
		"2 ad5ebe7bec49d10f7af6b4426df3a4959954059239c20f1bda59af6cbd77989f"},
	{"giant-sequoia", true, 2,
		"2 74acb6ab46b718fb8efb6557fbc196d35ace098fa667226033dea506ce665594"},
	{"norway", false, 1,
		"2 77e74509f7a46b43c7ce28e4fba4039186291b3879c1200bebb626c83e7a02d8"},
	{"norway", true, 1, fmt.Sprintf(refusedShoot, "norway")},
	{"norway", false, 2,
		"2 eab3989710fd1b547df8b2a0d11ccbd9fe6b0bfdb4f69a352eac8555d919b38e"},
	{"norway", true, 2, fmt.Sprintf(refusedShoot, "norway")},
	{"spruce", false, 1,
		"2 f3b840bde638e7b9c78f1fe7c2702af141968b1a4cae0a91f9b4ca4a25b369d9"},
	{"spruce", true, 1, fmt.Sprintf(refusedShoot, "spruce")},
	{"spruce", false, 2,
		"2 1a5b26cd9c99a55e919aa53a49ec891fd5c0e5f67885cc712c91724b4a9e4ada"},
	{"spruce", true, 2, fmt.Sprintf(refusedShoot, "spruce")},
}

// bookOf is the conifer book.
func bookOf(t *testing.T) *manufacture.PlantBook {
	t.Helper()
	file, raw, err := manufacture.EmbeddedPlantBook("conifer")
	if err != nil {
		t.Fatal(err)
	}
	book, err := manufacture.ReadPlantBook("conifer", file, raw)
	if err != nil {
		t.Fatal(err)
	}
	return book
}

// lineOf is the line a species of the conifer book makes at a seed, as a
// tree or as a loose shoot.
func lineOf(t *testing.T, species string, shoot bool, seed uint64) string {
	t.Helper()
	options := manufacture.PlantOptions{Species: species}
	if shoot {
		form := "shoot"
		options.Representation = &form
	}
	row, err := bookOf(t).New(options)
	if err != nil {
		return "refused " + err.Error()
	}
	return manufacture.Line(row, seed, manufacture.Boxed{})
}

func TestEveryConiferIsTheOneRecorded(t *testing.T) {
	for _, one := range recorded {
		name := fmt.Sprintf("%s shoot %v seed %d", one.species, one.shoot,
			one.seed)
		t.Run(name, func(t *testing.T) {
			got := lineOf(t, one.species, one.shoot, one.seed)
			if got != one.line {
				t.Fatalf("made %q, recorded %q", got, one.line)
			}
		})
	}
}

// anti-test of TestEveryConiferIsTheOneRecorded: a line that ignored the
// seed would match the record at every seed.
func TestAConiferAtAnotherSeedIsNotTheOneRecorded(t *testing.T) {
	for _, one := range recorded {
		if one.shoot || one.species != "spruce" || one.seed != 1 {
			continue
		}
		if got := lineOf(t, one.species, false, 3); got == one.line {
			t.Fatalf("seed 3 made the line recorded for seed 1: %q", got)
		}
	}
}

// the species in the record are the species in the book, no more and no
// fewer, so that a conifer added to the book is added to the record.
func TestTheRecordHoldsEveryConiferOfTheBook(t *testing.T) {
	held := map[string]bool{}
	for _, one := range recorded {
		held[one.species] = true
	}
	species := bookOf(t).Species()
	if len(held) != len(species) {
		t.Fatalf("the book has %v, the record has %d species", species,
			len(held))
	}
	for _, name := range species {
		if !held[name] {
			t.Errorf("%s is in the book and not in the record", name)
		}
	}
}
