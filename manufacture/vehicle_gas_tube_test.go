package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/mesh"
)

var testGas = vehicleGas{Edge: [3]float64{.1, .05, .6}, Heart: [3]float64{.5, .6, 1},
	Ember: [3]float64{1, .3, .05}, Band: .05, Turns: 20}

func testTube(long float64) vehiclePartSpec {
	gas := testGas
	return vehiclePartSpec{Name: "tube", Shape: "gas-tube", Size: [3]float64{long, .02, 0}, Seed: 4, Glow: .5, Gas: &gas}
}

// gasBands counts the bright bands along a tube, and how dark the gas gets between.
func gasBands(g vehicleGas, long, r float64) (many int, least, most float64) {
	const steps = 4000
	least = 1
	at := func(k int) float64 { return g.shines(-long/2+long*float64(k)/steps, long, r, 4) }
	for k := 1; k < steps; k++ {
		here := at(k)
		most = max(most, here)
		if here > at(k-1) && here >= at(k+1) {
			many++
		}
		if x := long * float64(k) / steps; x > long/3 && x < 2*long/3 {
			least = min(least, here)
		}
	}
	return many, least, most
}

// TestGasGathersInBands: a tube has about as many bands as fit in it, and the
// gas between them is dimmer and never out.
//
//	tests: vehicleGas.shines
//	behaviour: a tube holds about as many bands as fit, the gas between them dimmer but never out
//	added: 2026-12-23
func TestGasGathersInBands(t *testing.T) {
	many, least, most := gasBands(testGas, 1.5, .02)
	t.Logf("%d bands, from %.2f to %.2f", many, least, most)
	if many < 25 || many > 33 || least < .05 || least > .5*most || most > 1 {
		t.Errorf("%d bands, from %.2f to %.2f", many, least, most)
	}
}

// TestLongerBandsAreFewer is the anti-test: the count is the band's doing.
//
//	tests: vehicleGas.shines
//	behaviour: bands three times as long come to less than half as many
//	added: 2026-12-23
func TestLongerBandsAreFewer(t *testing.T) {
	wide := testGas
	wide.Band *= 3
	short, _, _ := gasBands(testGas, 1.5, .02)
	long, _, _ := gasBands(wide, 1.5, .02)
	t.Logf("%d bands, and %d three times as long", short, long)
	if long*2 > short {
		t.Errorf("%d bands, and %d three times as long", short, long)
	}
}

// TestTheHotEndHasADarkGap: no gas glows by the ember; the other end has no gap
// so wide.
//
//	tests: vehicleGas.shines
//	behaviour: the gas is dark just past the ember at one end and lit as near to the other end
//	added: 2026-12-23
func TestTheHotEndHasADarkGap(t *testing.T) {
	if lit := testGas.shines(-.75+.02*2.5, 1.5, .02, 4); lit != 0 {
		t.Errorf("the gas is %.2f bright beside the ember", lit)
	}
	if lit := testGas.shines(.75-.02*2.5, 1.5, .02, 4); lit == 0 {
		t.Error("the gas is dark at the drawn end too")
	}
}

// TestAGasTubeStaysInItsBox: glass, gas and wire are inside the box it is given.
//
//	tests: vehiclePartSpec.checkGasTube, vehiclePartSpec.gasTube
//	behaviour: every piece of a gas tube lies inside the box that its check gives
//	added: 2026-12-23
func TestAGasTubeStaysInItsBox(t *testing.T) {
	spec := testTube(1.5)
	box, err := spec.checkGasTube()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.gasTube(b); err != nil {
		t.Fatal(err)
	}
	if len(b.object.native) < 6 {
		t.Fatalf("%d pieces", len(b.object.native))
	}
	for _, one := range b.object.native {
		skin := one.Shape.(*mesh.Mesh).Bounds()
		if skin.Min.X < box.Min.X-1e-9 || skin.Max.X > box.Max.X+1e-9 || skin.Min.Y < box.Min.Y || skin.Max.Y > box.Max.Y {
			t.Errorf("%s runs %v to %v, outside %v to %v", one.Material.Name, skin.Min, skin.Max, box.Min, box.Max)
		}
	}
}

// TestAStubbyGasTubeIsRefused is the anti-test: a tube too short to hold its
// ends is an error and no picture.
//
//	tests: vehiclePartSpec.checkGasTube
//	behaviour: a tube only five radii long is refused
//	added: 2026-12-23
func TestAStubbyGasTubeIsRefused(t *testing.T) {
	if _, err := testTube(.1).checkGasTube(); err == nil {
		t.Error("a tube five radii long was let through")
	}
}
