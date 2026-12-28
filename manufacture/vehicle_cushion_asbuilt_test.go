//go:build arm64

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// settledCushions keeps the original plain and sat-on meshes. The buttoned
// covers include the pleat and crease changes in eda57289 and 73a8e208.
var settledCushions = []struct {
	name, print string
	spec        vehiclePartSpec
}{
	{"plain", "d6c02c5fcd6be4702c0abeedf059573e247773aa2e2a283723173cb6864379f4",
		vehiclePartSpec{Size: [3]float64{.42, .52, .035}, Seed: 612}},
	{"sat on", "04f51184523f3aca660e81ddcf089be957ab2248f68e94187220f84e18adf467",
		vehiclePartSpec{Size: [3]float64{.62, 1.19, .155}, Seed: 544,
			Upholstery: &vehicleUpholstery{Welt: .0055, Seats: 2, Sat: .042,
				Wear: .85}}},
	{"buttoned", "f8e0afd3a1954f83926199831c0da823fd7e56eeec25dd5c9dc30a5b4e6e643e",
		vehiclePartSpec{Size: [3]float64{1.19, .56, .15}, Seed: 545,
			Upholstery: &vehicleUpholstery{Buttons: [2]int{6, 3},
				Welt: .0055, Wear: .6}}},
	{"chair back", "4902d619ab40de027ed0f15c6d2a6eca10f8eb4946ca306fefc00f681007efb9",
		vehiclePartSpec{Size: [3]float64{.43, .52, .08}, Seed: 564,
			Upholstery: &vehicleUpholstery{Buttons: [2]int{4, 4},
				Welt: .005, Wear: .7}}},
}

// cushionPrint hashes every corner and every normal of a cushion's pieces,
// where each stands, and what each is made of.
func cushionPrint(spec vehiclePartSpec) string {
	print := sha256.New()
	for _, piece := range cushionPieces(spec) {
		made := piece.shape.(bentSkin)
		// The record predates three new finishes ahead of leather. Its
		// number is part of the print, so encode leather as it was then.
		if piece.of != showcaseLeather {
			return fmt.Sprintf("unexpected finish %d", piece.of)
		}
		const originalLeather = 22
		fmt.Fprintf(print, "%d %x\n", originalLeather, piece.space.Out(made.surface[0][0]))
		for i, f := range made.surface {
			fmt.Fprintf(print, "%x %x\n", f, made.corners[i])
		}
	}
	return fmt.Sprintf("%x", print.Sum(nil))
}

// TestAnOldCushionIsTheSameToTheByte
//
//	tests: cushion.draw
//	behaviour: a cushion that asks for nothing new is built as it was before
//	ft:id=manufacture.vehicle_cushion.an_old_cushion_is_the_same_to_the_byte
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
//
// It could be wrong if a new default leaked into an old cushion, or if a sum
// were done in another order: either moves the last bits of a corner.
func TestAnOldCushionIsTheSameToTheByte(t *testing.T) {
	for _, one := range settledCushions {
		if got := cushionPrint(one.spec); got != one.print {
			t.Errorf("%s is now %s, was %s", one.name, got, one.print)
		}
	}
}
