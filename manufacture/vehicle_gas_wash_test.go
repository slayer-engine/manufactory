// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/mesh"
)

// washedTube is a tube bent right over a room, with a pale face over it.
func washedTube() vehiclePartSpec {
	gas := testGas
	gas.Band, gas.Turns = .5, 0
	gas.Wash = &vehicleGasWash{Over: .05, Wide: .07,
		Colour: [3]float64{.7, .7, .7}}
	return vehiclePartSpec{Name: "tube", Shape: "gas-tube", Seed: 4, Glow: 2,
		Size: [3]float64{11, .012, 0}, Radius: 5.1, Gas: &gas}
}

// washed is how bright each band of a tube's face is, from side to side.
func washed(t *testing.T, spec vehiclePartSpec) []float64 {
	t.Helper()
	box, err := spec.checkGasTube()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.gasTube(b); err != nil {
		t.Fatal(err)
	}
	var bright []float64
	for _, one := range b.object.native {
		if !strings.HasPrefix(one.Material.Name, "enamel by gas light") {
			continue
		}
		skin := one.Shape.(*mesh.Mesh).Bounds()
		if skin.Min.Z < box.Min.Z-1e-9 || skin.Max.Z > box.Max.Z+1e-9 ||
			skin.Min.Y < box.Min.Y || skin.Max.Y > box.Max.Y+1e-9 {
			t.Errorf("the face runs %v to %v, outside %v to %v",
				skin.Min, skin.Max, box.Min, box.Max)
		}
		bright = append(bright, one.Material.Glow.Luminance())
	}
	return bright
}

// TestATubeLightsTheFaceOverIt
//
//	tests: vehiclePartSpec.wash, vehicleGasWash.given
//	behaviour: the face over a tube is brightest along its middle, falls off
//	evenly to both sides, and has no step in it an eye would catch
//	ft:id=manufacture.vehicle_gas_wash.a_tube_lights_the_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATubeLightsTheFaceOverIt(t *testing.T) {
	const step = .12 // of the brightest, between two bands
	bright := washed(t, washedTube())
	if len(bright) != 2*washBands {
		t.Fatalf("%d bands of light, want %d", len(bright), 2*washBands)
	}
	most := bright[washBands]
	t.Logf("%.3f in the middle and %.3f at the edge", most, bright[0])
	for i := range washBands {
		here, over := bright[i], bright[len(bright)-1-i]
		if here-over > 1e-9 || over-here > 1e-9 {
			t.Errorf("band %d is %.4f, and across from it %.4f", i, here, over)
		}
		if rise := bright[i+1] - here; rise < -1e-9 || rise > step*most {
			t.Errorf("band %d is brighter by %.4f than the one outside it",
				i+1, rise)
		}
	}
	if most > washedTube().Glow || bright[0] > .6*most {
		t.Errorf("%.3f in the middle and %.3f at the edge", most, bright[0])
	}
}

// TestATubeWithNoGlowLightsNothing
//
//	tests: vehiclePartSpec.mean
//	behaviour: a face over a dead tube is dark, and a plain tube has no face
//	anti-test of: TestATubeLightsTheFaceOverIt
//	ft:id=manufacture.vehicle_gas_wash.a_dead_tube
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestATubeWithNoGlowLightsNothing(t *testing.T) {
	dead := washedTube()
	dead.Glow = 0
	for i, bright := range washed(t, dead) {
		if bright != 0 {
			t.Errorf("band %d is %.3f bright beside a dead tube", i, bright)
		}
	}
	plain := washedTube()
	plain.Gas.Wash = nil
	if bright := washed(t, plain); len(bright) != 0 {
		t.Errorf("a tube with no face over it lights %d bands", len(bright))
	}
}

// TestABadFaceOverATubeIsRefused
//
//	tests: vehicleGasWash.sound
//	behaviour: a face inside the glass, with no width, or giving back more than
//	it gets is an error
//	anti-test of: TestATubeLightsTheFaceOverIt
//	ft:id=manufacture.vehicle_gas_wash.a_bad_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestABadFaceOverATubeIsRefused(t *testing.T) {
	pale := [3]float64{.7, .7, .7}
	for name, bad := range map[string]vehicleGasWash{
		"inside the glass": {Over: .01, Wide: .07, Colour: pale},
		"no width":         {Over: .05, Colour: pale},
		"brighter than white": {Over: .05, Wide: .07,
			Colour: [3]float64{.7, 1.2, .7}},
	} {
		spec := washedTube()
		spec.Gas.Wash = &bad
		if _, err := spec.checkGasTube(); err == nil {
			t.Errorf("a face that is %s was let through", name)
		}
	}
}
