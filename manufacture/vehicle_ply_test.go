package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

func testShell() vehiclePartSpec {
	return vehiclePartSpec{Name: "shell", Shape: "bent-ply", Size: [3]float64{.65, .40, .011}, Seed: 3,
		Ply: &vehiclePly{Curl: .08, Foot: .03, Head: -.01, Layers: 7, Face: [3]float64{.1, .03, .01}, Core: [3]float64{.4, .3, .2},
			Pad: &plyPad{Thick: .1, Colour: [3]float64{.03, .02, .02}, Buttons: [][2]float64{{-.13, 0}, {.13, 0}}, Creases: []float64{0}}}}
}

// TestAShellComesForwardAtItsSides: the sides curl toward the sitter, and the
// sheet is as thick there as it is in the middle.
//
//	tests: vehiclePly.place
//	behaviour: a curled shell's side comes 8 cm forward and keeps its thickness there
//	added: 2026-12-23
func TestAShellComesForwardAtItsSides(t *testing.T) {
	p := testShell().Ply
	middle, side := p.place(0, 0, .65, .40, 0), p.place(.325, 0, .65, .40, 0)
	if gone := side.Z - middle.Z; gone < .079 || gone > .081 {
		t.Errorf("the side is %.3f m forward of the middle, not .08", gone)
	}
	if thick := side.Sub(p.place(.325, 0, .65, .40, -.011)).Len(); thick < .0109 || thick > .0111 {
		t.Errorf("the shell is %.4f m thick at its side", thick)
	}
}

// TestAFlatSheetStaysFlat is the anti-test: with no curl nothing comes forward.
//
//	tests: vehiclePly.place
//	behaviour: a sheet with no curl has nothing forward at its corner
//	added: 2026-12-23
func TestAFlatSheetStaysFlat(t *testing.T) {
	p := vehiclePly{Layers: 5}
	if z := p.place(.3, .15, .65, .40, 0).Z; z != 0 {
		t.Errorf("a flat sheet is %.4f m forward at its corner", z)
	}
}

// TestAButtonDrawsThePadIn: the pad is well down at a button and full away
// from it.
//
//	tests: plyPad.drawn
//	behaviour: a pad is drawn well in at a button, stands full away from it, and without buttons is full
//	added: 2026-12-23
func TestAButtonDrawsThePadIn(t *testing.T) {
	pad := testShell().Ply.Pad
	at, away := pad.drawn(.13, 0), pad.drawn(0, .12)
	t.Logf("%.2f of its height at a button, %.2f away from one", at, away)
	if at > .5 || away < .85 {
		t.Errorf("%.2f of its height at a button, %.2f away from one", at, away)
	}
	if plain := (plyPad{Thick: .1}).drawn(.13, 0); plain != 1 {
		t.Errorf("a pad with no buttons is drawn in to %.2f", plain)
	}
}

// TestAShellShowsItsLayersAndStaysInItsBox: a rim for every veneer, two faces,
// a cover, a welt and two buttons.
//
//	tests: vehiclePartSpec.checkPly, vehiclePartSpec.ply
//	behaviour: a shell is made of thirteen pieces, none reaching past the box its check gives
//	added: 2026-12-23
func TestAShellShowsItsLayersAndStaysInItsBox(t *testing.T) {
	spec := testShell()
	box, err := spec.checkPly()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.ply(b); err != nil {
		t.Fatal(err)
	}
	if want := 7 + 2 + 1 + 1 + 2; len(b.object.native) != want {
		t.Errorf("%d pieces, want %d", len(b.object.native), want)
	}
	for _, one := range b.object.native {
		skin := one.Shape.(*mesh.Mesh).Bounds()
		if skin.Min.Z < box.Min.Z || skin.Max.Z > box.Max.Z || skin.Max.X > box.Max.X || skin.Max.Y > box.Max.Y {
			t.Errorf("%s runs to %v, outside %v", one.Material.Name, skin.Max, box.Max)
		}
	}
}

// TestAnUprightShellHasItsGrainUpIt: both faces of an upright shell have the
// grain running up it and, the anti-test, a shell that does not say so has it
// running across.
//
//	tests: vehiclePartSpec.ply
//	behaviour: the grain runs up both faces of an upright shell and across one that is not upright
//	added: 2026-12-23
func TestAnUprightShellHasItsGrainUpIt(t *testing.T) {
	for upright, want := range map[bool]maths.Vec{true: maths.V(0, 1, 0), false: maths.V(1, 0, 0)} {
		spec := testShell()
		spec.Ply.Upright = upright
		b := &showcaseBuild{}
		if err := spec.ply(b); err != nil {
			t.Fatal(err)
		}
		faces := 0
		for _, one := range b.object.native {
			if wood, ok := one.Material.Texture.(weathering.Timber); ok {
				faces++
				if wood.Along != want {
					t.Errorf("upright %t: the grain runs %v, want %v", upright, wood.Along, want)
				}
			}
		}
		if faces != 2 {
			t.Errorf("upright %t: %d veneered faces, want 2", upright, faces)
		}
	}
}

// TestEvenPlyIsRefused is the anti-test: an even number of layers warps.
//
//	tests: vehiclePartSpec.checkPly
//	behaviour: a ply of six layers is refused
//	added: 2026-12-23
func TestEvenPlyIsRefused(t *testing.T) {
	spec := testShell()
	spec.Ply.Layers = 6
	if _, err := spec.checkPly(); err == nil {
		t.Error("six layers were let through")
	}
}

// TestAHoopFacesOut: a closed welt laid one way round is a skin that looks out,
// and the anti-test, laid the other way, is inside out and refused.
//
//	tests: hoop, plyOutline
//	behaviour: a welt laid one way round is taken, and laid the other way is refused as inside out
//	added: 2026-12-23
func TestAHoopFacesOut(t *testing.T) {
	welt := func(way float64) error {
		var edges []func(int) maths.Vec
		for i := range 9 {
			s, c := math.Sincos(way * 2 * math.Pi * float64(i%8) / 8)
			edges = append(edges, func(k int) maths.Vec {
				x, y := plyOutline(k)
				return maths.V(x*(1+.02*c), y*(1+.02*c), .02*s)
			})
		}
		_, err := hoop(edges...)
		return err
	}
	if err := welt(1); err != nil {
		t.Error(err)
	}
	if welt(-1) == nil {
		t.Error("a welt that is inside out was let through")
	}
}
