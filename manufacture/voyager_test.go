// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"errors"
	"reflect"
	"strconv"
	"testing"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/slayer-engine/scrith/research"
)

// voyagerTestNumbersRaw is the numbers the Voyager tests chose.
//
//go:embed testdata/voyager-test-numbers.yaml
var voyagerTestNumbersRaw []byte

// voyagerTestNumber is a number the Voyager tests chose, by its name.
func voyagerTestNumber(t *testing.T, name string) float64 {
	t.Helper()
	read, err := numbers.Read("voyager-test-numbers.yaml",
		voyagerTestNumbersRaw)
	if err != nil {
		t.Fatal(err)
	}
	number, err := read.Get(name)
	if err != nil {
		t.Fatal(err)
	}
	return number.Value()
}

// voyagerSeed is the seed the Voyager tests sow.
func voyagerSeed(t *testing.T) seed {
	t.Helper()
	number := uint64(voyagerTestNumber(t, "seed"))
	return sow(number)
}

// voyagerTwins are both twins made from the seed of the tests.
func voyagerTwins(t *testing.T) (good, good) {
	t.Helper()
	number := uint64(voyagerTestNumber(t, "seed"))
	return mustMake(t, "voyager-1", number), mustMake(t, "voyager-2", number)
}

// firstFailingPart says which part of a material first makes its mesh
// invalid, by adding the parts of the material one at a time.
func firstFailingPart(one good, material slot) string {
	var prefix surface
	for index, piece := range one.parts {
		if piece.of != material {
			continue
		}
		prefix = append(prefix, piece.skin()...)
		if _, err := prefix.meshed(); err != nil {
			return reflect.TypeOf(piece.shape).String() +
				" at part " + strconv.Itoa(index)
		}
	}
	return "no part"
}

// TestVoyagerIsAMultiSubsystemModel
//
//	tests: good.faces
//	behaviour: Voyager has at least the set counts of parts and faces
//	ft:id=manufacture.voyager.voyager_is_a_multi_subsystem_model
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestVoyagerIsAMultiSubsystemModel(t *testing.T) {
	one, _ := voyagerTwins(t)
	least := int(voyagerTestNumber(t, "least-parts"))
	if len(one.parts) < least {
		t.Fatalf("Voyager has %d parts; want at least %d", len(one.parts),
			least)
	}
	most := int(voyagerTestNumber(t, "least-faces"))
	if faces := one.faces(); faces < most {
		t.Fatalf("Voyager has %d faces; want at least %d", faces, most)
	}
}

// TestVoyagerTwinsDoNotDiverge
//
//	tests: good.skins
//	behaviour: the two Voyagers have identical skins and groups
//	ft:id=manufacture.voyager.voyager_twins_do_not_diverge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestVoyagerTwinsDoNotDiverge(t *testing.T) {
	one, two := voyagerTwins(t)
	if !reflect.DeepEqual(one.skins(), two.skins()) ||
		!reflect.DeepEqual(one.groups, two.groups) {
		t.Fatal("identical Voyager twins diverged in geometry or materials")
	}
}

// TestEveryVoyagerMaterialIsAValidSceneMesh
//
//	tests: good.skins, surface.meshed
//	behaviour: each material's skin on Voyager makes a mesh
//	ft:id=manufacture.voyager.every_voyager_material_is_a_valid_scene_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestEveryVoyagerMaterialIsAValidSceneMesh(t *testing.T) {
	one, _ := voyagerTwins(t)
	for material, skin := range one.skins() {
		if _, err := skin.meshed(); err != nil {
			t.Errorf("Voyager material slot %d is not a valid scene mesh "+
				"(first fails at %s): %v", material,
				firstFailingPart(one, material), err)
		}
	}
}

// TestVoyagerDemoKeepsItsAssemblyUnderTheFaceLimit
//
//	tests: kindNamed, MakeWithComplexity, good.faces
//	behaviour: demo Voyager has the same parts as the standard one and stays within the face limit
//	ft:id=manufacture.voyager.voyager_demo_keeps_its_assembly_under_the_face_limit
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestVoyagerDemoKeepsItsAssemblyUnderTheFaceLimit(t *testing.T) {
	one, _ := voyagerTwins(t)
	row, err := kindNamed("voyager-1")
	if err != nil {
		t.Fatal(err)
	}
	number := uint64(voyagerTestNumber(t, "seed"))
	demo, err := MakeWithComplexity(row, sow(number), "demo")
	if err != nil {
		t.Fatal(err)
	}
	limit := int(voyagerTestNumber(t, "face-limit"))
	t.Logf("Voyager per twin: %d pieces, %d standard faces, %d demo faces",
		len(one.parts), one.faces(), demo.faces())
	if len(demo.parts) != len(one.parts) || demo.faces() > limit {
		t.Fatalf("demo representation has %d parts and %d faces; want the "+
			"same assembly under the %d-face draw limit", len(demo.parts),
			demo.faces(), limit)
	}
}

// TestVoyagerSourceDimensionsArePresent
//
//	tests: research.Value
//	behaviour: six researched Voyager dimensions are all above zero
//	ft:id=manufacture.voyager.voyager_source_dimensions_are_present
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestVoyagerSourceDimensionsArePresent(t *testing.T) {
	for _, name := range []string{
		"voyager-hga-diameter-metres",
		"voyager-magnetometer-boom-metres",
		"voyager-radio-antennas-metres",
		"voyager-rtg-boom-metres",
		"voyager-science-boom-metres",
		"voyager-bus-diameter-metres",
	} {
		if value := research.Value(name); value <= spaceZero {
			t.Errorf("source dimension %q is missing: %v", name, value)
		}
	}
}

// TestVoyagerBookAndLooksAreWhole
//
//	tests: readBook, readLooks
//	behaviour: the Voyager book and looks load without error
//	ft:id=manufacture.voyager.voyager_book_and_looks_are_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestVoyagerBookAndLooksAreWhole(t *testing.T) {
	if voyagerBookError != nil {
		t.Errorf("the Voyager book is broken: %v", voyagerBookError)
	}
	if voyagerDressError != nil {
		t.Errorf("the Voyager looks are broken: %v", voyagerDressError)
	}
}

// TestVoyagerAsksForEveryNameItsBookHolds
//
//	tests: voyagerMaker.madeAt
//	behaviour: Voyager builds at quick, with no name missing from its book or left unasked
//	ft:id=manufacture.voyager.voyager_asks_for_every_name_its_book_holds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestVoyagerAsksForEveryNameItsBookHolds(t *testing.T) {
	seeded := voyagerSeed(t)
	if _, err := (voyagerMaker{}).madeAt(seeded, "quick"); err != nil {
		t.Fatalf("Voyager is refused by its own book: %v", err)
	}
}

// TestAVoyagerWithNoSeedIsRefused
//
//	tests: voyagerMaker.made
//	behaviour: a Voyager with an empty seed is refused with errGood, and a seeded one is built
//	ft:id=manufacture.voyager.a_voyager_with_no_seed_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestAVoyagerWithNoSeedIsRefused(t *testing.T) {
	_, err := (voyagerMaker{}).made(seed{})
	if !errors.Is(err, errGood) {
		t.Fatalf("a Voyager of no seed gave %v; want errGood", err)
	}
	seeded := voyagerSeed(t)
	if _, err := (voyagerMaker{}).made(seeded); err != nil {
		t.Fatalf("a Voyager of a seed was refused: %v", err)
	}
}
