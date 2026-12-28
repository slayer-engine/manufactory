// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/mesh"
)

// medallionSpec is a small rug with a medallion, trodden in one place.
func medallionSpec() vehiclePartSpec {
	colours := make([][3]float64, rugColours)
	for i := range colours {
		colours[i] = [3]float64{.05 * float64(i+1), .1, .1}
	}
	return vehiclePartSpec{Name: "rug", Shape: "rug", Seed: 5,
		Size: [3]float64{1.2, 0, 1.8}, Rug: &vehicleRug{Knot: .0105, Pile: .014,
			Border: .20, Fringe: .05, Colours: colours,
			Medallion: &vehicleMedallion{Size: [2]float64{.7, .55}, Corner: .9,
				Kilim: .03, Worn: [][4]float64{{.2, .4, .2, .5}}}}}
}

// tiedAt is the share of the knots inside a box of the rug that are a colour.
func tiedAt(spec vehiclePartSpec, colour int, low, high [2]float64) float64 {
	const steps = 60
	count := 0
	for i := range steps {
		for j := range steps {
			x := low[0] + (high[0]-low[0])*(float64(i)+.5)/steps
			z := low[1] + (high[1]-low[1])*(float64(j)+.5)/steps
			if spec.Rug.figured(x, z, spec.Size[0], spec.Size[2]) == colour {
				count++
			}
		}
	}
	return float64(count) / (steps * steps)
}

// TestARugHasAMedallionCornersAndABorder
//
//	tests: vehicleRug.figured
//	behaviour: the medallion's ground is in the middle, the corners' in the
//	corners of the field, the border's all round it and nowhere in the field;
//	all four quarters are alike, and every colour is used
//	ft:id=manufacture.vehicle_rug_figure.medallion_corners_border
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARugHasAMedallionCornersAndABorder(t *testing.T) {
	spec := medallionSpec()
	heart := tiedAt(spec, rugHeart, [2]float64{-.22, -.30}, [2]float64{.22, .30})
	corner := tiedAt(spec, rugCorner, [2]float64{.28, .55}, [2]float64{.40, .70})
	border := tiedAt(spec, rugBorder, [2]float64{.45, -.6}, [2]float64{.54, .6})
	t.Logf("medallion %.2f of the middle, corners %.2f, border %.2f",
		heart, corner, border)
	if heart < .15 || corner < .15 || border < .3 {
		t.Errorf("medallion %.2f, corners %.2f, border %.2f", heart, corner, border)
	}
	field := [2]float64{.6 - .20, .9 - .20}
	if stray := tiedAt(spec, rugBorder, [2]float64{-field[0], -field[1]},
		field); stray > 0 {
		t.Errorf("%.3f of the field is the border's ground", stray)
	}
	used := map[int]bool{}
	for x := .005; x < .6; x += .0105 {
		for z := .005; z < .9; z += .0105 {
			one := spec.Rug.figured(x, z, 1.2, 1.8)
			used[one] = true
			for _, hand := range [3][2]float64{{-1, 1}, {1, -1}, {-1, -1}} {
				if spec.Rug.figured(hand[0]*x, hand[1]*z, 1.2, 1.8) != one {
					t.Fatalf("the quarters differ at %.3f, %.3f", x, z)
				}
			}
		}
	}
	if len(used) != rugColours {
		t.Errorf("%d colours are used of %d", len(used), rugColours)
	}
}

// TestADiamondRugIsNotAMedallion
//
//	tests: vehiclePartSpec.checkRug
//	behaviour: a medallion rug with a colour short, a border of nothing, or a
//	place worn through is refused; and a rug with no medallion still wants its
//	diamonds
//	anti-test of: TestARugHasAMedallionCornersAndABorder
//	ft:id=manufacture.vehicle_rug_figure.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADiamondRugIsNotAMedallion(t *testing.T) {
	if _, err := medallionSpec().checkRug(); err != nil {
		t.Fatal(err)
	}
	for name, spoil := range map[string]func(*vehicleRug){
		"a colour short": func(r *vehicleRug) { r.Colours = r.Colours[1:] },
		"no border":      func(r *vehicleRug) { r.Border = 0 },
		"worn through":   func(r *vehicleRug) { r.Medallion.Worn[0][3] = 1 },
		"no medallion":   func(r *vehicleRug) { r.Medallion = nil },
	} {
		spec := medallionSpec()
		spoil(spec.Rug)
		if _, err := spec.checkRug(); err == nil {
			t.Errorf("a rug with %s was let through", name)
		}
	}
}

// TestThePileIsLowerWhereItIsTrodden
//
//	tests: rugLoom.tuft, rugLoom.gone, vehiclePartSpec.medallionRug
//	behaviour: tufts in a trodden place stand half as high as others, the whole
//	stays in its box and off the floor's under side, and it ends in tassels past
//	its pile
//	ft:id=manufacture.vehicle_rug_figure.trodden
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestThePileIsLowerWhereItIsTrodden(t *testing.T) {
	trodden, far := heights(t, medallionSpec())
	t.Logf("%.1f mm where it is trodden and %.1f where it is not",
		1000*trodden, 1000*far)
	if trodden > .65*far || far < .014 {
		t.Errorf("trodden pile is %.4f m high, and the rest %.4f", trodden, far)
	}
}

// heights are how high the highest tuft is in the middle of the place where the
// rug is worn, and on the other side of the rug.
func heights(t *testing.T, spec vehiclePartSpec) (trodden, far float64) {
	t.Helper()
	box, err := spec.checkRug()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.rug(b); err != nil {
		t.Fatal(err)
	}
	const near = .04 // of the middle of each place
	long := 0.0
	for _, one := range b.object.native {
		skin := one.Shape.(*mesh.Mesh)
		size := skin.Bounds()
		if size.Min.X < box.Min.X || size.Max.X > box.Max.X ||
			size.Min.Y < 0 || size.Max.Y > box.Max.Y ||
			size.Min.Z < box.Min.Z || size.Max.Z > box.Max.Z {
			t.Errorf("wool from %v to %v, outside %v to %v",
				size.Min, size.Max, box.Min, box.Max)
		}
		long = max(long, size.Max.Z)
		trodden = max(trodden, highest(skin, .2, .4, near))
		far = max(far, highest(skin, -.2, -.4, near))
	}
	if long < spec.Size[2]/2+spec.Rug.Medallion.Kilim+.5*spec.Rug.Fringe {
		t.Errorf("it ends at %.3f, with no fringe", long)
	}
	return trodden, far
}

// TestANewRugIsAsHighAllOver
//
//	tests: rugLoom.gone
//	behaviour: a rug nobody has trodden is as high in one place as the other
//	anti-test of: TestThePileIsLowerWhereItIsTrodden
//	ft:id=manufacture.vehicle_rug_figure.a_new_rug
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestANewRugIsAsHighAllOver(t *testing.T) {
	fresh := medallionSpec()
	fresh.Rug.Medallion.Worn = nil
	one, other := heights(t, fresh)
	if share := one / other; share < .92 || share > 1.08 {
		t.Errorf("one place is %.2f as high as another", share)
	}
}
