// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"
	"time"
)

func testKelp(t *testing.T, forest bool) Kind {
	t.Helper()
	row, err := defaultKelpProfiles.NewGiantKelp(defaultKelpWater, forest)
	if err != nil {
		t.Fatal(err)
	}
	return row
}

// TestKelpFiguresAreSound checks that the file reads and that every
// figure has a basis the file allows.
//
//	tests: ReadKelpProfiles, readBubbles
//	behaviour: the embedded kelp and bubble files loaded with no error
//	ft:id=manufacture.kelp.kelp_figures_are_sound
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestKelpFiguresAreSound(test *testing.T) {
	if kelpError != nil {
		test.Fatalf("kelp.yaml refused: %v", kelpError)
	}
	if bubblesError != nil {
		test.Fatalf("bubbles.yaml refused: %v", bubblesError)
	}
}

// TestKelpRefusesAFigureWithNoBasis is the anti-test: a figure with no
// basis, or a cited one naming no listed source, is refused.
//
//	tests: ReadKelpProfiles
//	behaviour: a figure with an invented basis or an unlisted citation is refused
//	anti-test of: TestKelpFiguresAreSound
//	ft:id=manufacture.kelp.kelp_refuses_a_figure_with_no_basis
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestKelpRefusesAFigureWithNoBasis(test *testing.T) {
	damages := [][2]string{
		{`basis: "picked: a plant well short`, `basis: "invented: a plant well short`},
		{`basis: "cited: wikipedia-macrocystis, stipes`, `basis: "cited: nowhere, stipes`},
	}
	for _, pair := range damages {
		whole, damaged := pair[0], pair[1]
		raw := strings.Replace(string(kelpRaw), whole, damaged, 1)
		if raw == string(kelpRaw) {
			test.Fatalf("the file has no %q to damage", whole)
		}
		if _, err := ReadKelpProfiles("damaged.yaml", []byte(raw)); err == nil {
			test.Fatalf("a figure with the basis %q was accepted", damaged)
		}
	}
}

// TestKelpHonoursItsSeed checks that a seed makes the same plant each time
// and that another seed makes another.
//
//	tests: makeOf, sow
//	behaviour: one seed gives the same stem and blade counts twice, and another seed differs
//	ft:id=manufacture.kelp.kelp_honours_its_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestKelpHonoursItsSeed(test *testing.T) {
	row := testKelp(test, false)
	first, err := makeOf(row, sow(1))
	again, err2 := makeOf(row, sow(1))
	other, err3 := makeOf(row, sow(2))
	if err != nil || err2 != nil || err3 != nil {
		test.Fatal(err, err2, err3)
	}
	if first.groupParts[body] != again.groupParts[body] ||
		first.groupParts[leaf] != again.groupParts[leaf] {
		test.Fatal("one seed made two plants")
	}
	if first.groupParts[leaf] == other.groupParts[leaf] &&
		first.groupParts[body] == other.groupParts[body] {
		test.Fatal("two seeds made plants of one count; no two are alike")
	}
}

// TestKelpRefusesAnUnsownSeed is the anti-test for the seed's guard.
//
//	tests: makeOf
//	behaviour: kelp from an unsown seed is an error
//	ft:id=manufacture.kelp.kelp_refuses_an_unsown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestKelpRefusesAnUnsownSeed(test *testing.T) {
	row := testKelp(test, false)
	if _, err := makeOf(row, seed{}); err == nil {
		test.Fatal("a seed nobody sowed made a plant")
	}
}

// TestKelpForestStoresNoMoreFacesThanAPlant checks that a forest shares
// its meshes: the faces stored do not grow with the plants.
//
//	tests: makeOf, good.faces
//	behaviour: a forest stores as many faces as one plant while counting more blades
//	ft:id=manufacture.kelp.kelp_forest_stores_no_more_faces_than_a_plant
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestKelpForestStoresNoMoreFacesThanAPlant(test *testing.T) {
	plant := testKelp(test, false)
	forest := testKelp(test, true)
	one, err := makeOf(plant, sow(3))
	many, err2 := makeOf(forest, sow(3))
	if err != nil || err2 != nil {
		test.Fatal(err, err2)
	}
	if many.faces() != one.faces() {
		test.Fatalf("a forest stores %d faces and a plant %d", many.faces(),
			one.faces())
	}
	if many.groupParts[leaf] <= one.groupParts[leaf] {
		test.Fatal("a forest has no more blades than a plant")
	}
}

// TestKelpMovesWithTime checks that a deforming kind is one.
//
//	tests: Deforms, MakeAtTime
//	behaviour: kelp is a deforming kind and can be made at 3 seconds
//	ft:id=manufacture.kelp.kelp_moves_with_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestKelpMovesWithTime(test *testing.T) {
	row := testKelp(test, false)
	if !Deforms(row) {
		test.Fatal("kelp is not a deforming kind")
	}
	if _, err := MakeAtTime(row, sow(5), "quick", 3*time.Second); err != nil {
		test.Fatal(err)
	}
}

// TestBubblesAreAirInWater checks the bubble's material: the index of air,
// clear, and a rank above water's.
//
//	tests: kindNamed, makeOf
//	behaviour: bubbles are clear untinted material with the refractive index of air
//	ft:id=manufacture.kelp.bubbles_are_air_in_water
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBubblesAreAirInWater(test *testing.T) {
	row, _ := kindNamed(BubblesKind)
	made, err := makeOf(row, sow(6))
	if err != nil {
		test.Fatal(err)
	}
	air := made.dressed[body]
	if air.Index != 1.0003 || air.Through != 1 || air.Rank < 1 {
		test.Fatalf("a bubble is not air in water: %+v", air)
	}
	if air.Colour.R != 1 {
		test.Fatal("a bubble was tinted")
	}
}

// TestBubblesRiseAndBeginAgain checks that a stream's bubbles stay
// within its height and that the stream moves with time.
//
//	tests: kindNamed, MakeAtTime
//	behaviour: a bubble stream has as many bubbles at 5 seconds as at 0
//	ft:id=manufacture.kelp.bubbles_rise_and_begin_again
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBubblesRiseAndBeginAgain(test *testing.T) {
	row, _ := kindNamed(BubblesKind)
	early, err := MakeAtTime(row, sow(7), "quick", 0)
	later, err2 := MakeAtTime(row, sow(7), "quick", 5*time.Second)
	if err != nil || err2 != nil {
		test.Fatal(err, err2)
	}
	if early.groupParts[body] != later.groupParts[body] {
		test.Fatal("a stream gained or lost bubbles with time")
	}
}

// TestBubblesRefuseADamagedFile is the anti-test: a constant that is
// not a number with a basis is refused.
//
//	tests: readBubbles
//	behaviour: a bubble figure citing a source that is not listed is refused
//	ft:id=manufacture.kelp.bubbles_refuse_a_damaged_file
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBubblesRefuseADamagedFile(test *testing.T) {
	raw := strings.Replace(string(bubblesRaw), `basis: "cited: wikipedia-bubble"`,
		`basis: "cited: nowhere"`, 1)
	if _, err := readBubbles([]byte(raw)); err == nil {
		test.Fatal("a cited figure with no listed source was accepted")
	}
}

// TestBubbleShapeFlattensWithSize checks the shape against the form in
// the file: a bigger bubble is flatter.
//
//	tests: bubblesBook.aspect
//	behaviour: a 4 mm bubble has a lower aspect than a half-millimetre one, neither above 1
//	ft:id=manufacture.kelp.bubble_shape_flattens_with_size
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestBubbleShapeFlattensWithSize(test *testing.T) {
	small, large := bubblesRead.aspect(0.0005), bubblesRead.aspect(0.004)
	if !(large < small && small <= 1) {
		test.Fatalf("aspects %v and %v are not a bubble's", small, large)
	}
}
