// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package conifers_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture"
)

// init sizes this test binary before testing sets its parallelism default.
// An explicit -parallel still limits the number of concurrent mesh builds.
func init() {
	runtime.SetDefaultGOMAXPROCS()
}

// The seed records include the bark and needle highlights picked for v0.2.4.
// A conifer is the one grown as a mesh: whorls of branches, each with its
// sleeve of needles, which the GPU traces with its own ray queries. The
// lines below are what the four authored conifers made, as `slayer catalogue hash
// --books --seeds 1,2 --match '^plant/conifer'` printed them: how many
// things it made, and a SHA-256 of every field of every material and shape,
// and every placement. A change to how a conifer is grown shows as a changed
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

// recorded holds the authored references and their shoots at seeds 1 and 2.
var recorded = []recording{
	{"coast-redwood", false, 1,
		"2 913fbf0fed951b38213e40793a3cd7142221c86525f1c172dc54e6b98655134e"},
	{"coast-redwood", true, 1,
		"2 d0ae3c9a39c83d99e28d4542167bd63340a04d4919fd4736f6eff8484cb6f6ad"},
	{"coast-redwood", false, 2,
		"2 785fccfc3a2b65eb70d5941bdb3f92d49e42385004d53e4f72915da72763e5a0"},
	{"coast-redwood", true, 2,
		"2 1d7125ca6dd6da2e5536aef33df7d71ddfe940aa8d0a0e1c5ce6080fbed58c0c"},
	{"giant-sequoia", false, 1,
		"2 69aba9c93b079639d07ae9c4424a0dac3916f85c00fb367ebe30fbab6343b18e"},
	{"giant-sequoia", true, 1,
		"2 87c5bdf129fe496dee409b7df02eae71c1ec8eace586d020794ca699d8d8c3be"},
	{"giant-sequoia", false, 2,
		"2 acdde1ab4ea7764dec3b36b6786a9167a6f47a71ef79a31407a9f649c075370f"},
	{"giant-sequoia", true, 2,
		"2 cae0f6c5994b267de49690facbe899822a6d3a5f05ad68b13e454f94f5a5bf0c"},
	{"norway", false, 1,
		"2 1dc8c4d4346ef2d017f6617031ea1dc6b55bee0d2ea4c492baf4e3f00f185fe0"},
	{"norway", true, 1, fmt.Sprintf(refusedShoot, "norway")},
	{"norway", false, 2,
		"2 c340748a11be2f6a1bb126ec9a12af8d5edbe957dfd8450a2db5b9354d391692"},
	{"norway", true, 2, fmt.Sprintf(refusedShoot, "norway")},
	{"spruce", false, 1,
		"2 7710c12f83f4fc1ed376d562605aa5cc1f688549b723bbf3b04578bf9f069d6a"},
	{"spruce", true, 1, fmt.Sprintf(refusedShoot, "spruce")},
	{"spruce", false, 2,
		"2 393abe3beedc8ad8dd96a4cceaa0482e19a25e0486b692191848b34bcaac164c"},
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

// checkRecorded runs each species separately to bound the cost of an isolated test.
func checkRecorded(t *testing.T, species string) {
	t.Helper()
	t.Parallel()
	matched := false
	for _, one := range recorded {
		switch one.species {
		case "coast-redwood", "giant-sequoia", "norway", "spruce":
		default:
			t.Fatalf("add a record test for %s", one.species)
		}
		if one.species != species {
			continue
		}
		matched = true
		name := fmt.Sprintf("%s shoot %v seed %d", one.species, one.shoot,
			one.seed)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := lineOf(t, one.species, one.shoot, one.seed)
			if got != one.line {
				t.Fatalf("made %q, recorded %q", got, one.line)
			}
		})
	}
	if !matched {
		t.Fatalf("no records for %s", species)
	}
}

// TestCoastRedwoodMatchesItsRecord
//
//	tests: manufacture.Line
//	behaviour: both seeds of coast-redwood match their recorded tree and shoot lines
//	ft:id=manufacture.recorded.coast_redwood_matches_its_record
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestCoastRedwoodMatchesItsRecord(t *testing.T) { checkRecorded(t, "coast-redwood") }

// TestGiantSequoiaMatchesItsRecord
//
//	tests: manufacture.Line
//	behaviour: both seeds of giant-sequoia match their recorded tree and shoot lines
//	ft:id=manufacture.recorded.giant_sequoia_matches_its_record
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestGiantSequoiaMatchesItsRecord(t *testing.T) { checkRecorded(t, "giant-sequoia") }

// TestNorwayMatchesItsRecord
//
//	tests: manufacture.Line
//	behaviour: both seeds of norway match their recorded tree and shoot lines
//	ft:id=manufacture.recorded.norway_matches_its_record
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestNorwayMatchesItsRecord(t *testing.T) { checkRecorded(t, "norway") }

// TestSpruceMatchesItsRecord
//
//	tests: manufacture.Line
//	behaviour: both seeds of spruce match their recorded tree and shoot lines
//	ft:id=manufacture.recorded.spruce_matches_its_record
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestSpruceMatchesItsRecord(t *testing.T) { checkRecorded(t, "spruce") }

// anti-test of TestSpruceMatchesItsRecord: a line that ignored the
// seed would match the record at every seed.
//
//	tests: manufacture.Line
//	behaviour: spruce from seed 3 makes a different line from the one recorded for seed 1
//	ft:id=manufacture.recorded.a_conifer_at_another_seed_is_not_the_one_recorded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestAConiferAtAnotherSeedIsNotTheOneRecorded(t *testing.T) {
	t.Parallel()
	for _, one := range recorded {
		if one.shoot || one.species != "spruce" || one.seed != 1 {
			continue
		}
		if got := lineOf(t, one.species, false, 3); got == one.line {
			t.Fatalf("seed 3 made the line recorded for seed 1: %q", got)
		}
	}
}

// authoredNames keeps the authored references at full detail, distinct from
// the allometry profiles recorded as hulls.
func authoredNames() map[string]bool {
	held := map[string]bool{}
	for _, one := range recorded {
		held[one.species] = true
	}
	return held
}
