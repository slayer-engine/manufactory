// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// smallBed is a bed for a small dog.
func smallBed() vehiclePartSpec {
	return vehiclePartSpec{Name: "bed", Shape: "dog-bed", Seed: 3,
		Size: [3]float64{.52, .19, .46}, DogBed: &vehicleDogBed{Ring: .11,
			Front: .52, Pad: .075, Slept: .022,
			Cloth: [3]float64{.1, .05, .02}, Fleece: [3]float64{.5, .4, .3}}}
}

// bedPieces are a bed's skins, in the order they are drawn: its cloth, the cord,
// the fleece and the cushion.
func bedPieces(t *testing.T, spec vehiclePartSpec) []*mesh.Mesh {
	t.Helper()
	box, err := spec.checkDogBed()
	if err != nil {
		t.Fatal(err)
	}
	b := &showcaseBuild{}
	if err := spec.dogBed(b); err != nil {
		t.Fatal(err)
	}
	var made []*mesh.Mesh
	for _, one := range b.object.native {
		skin := one.Shape.(*mesh.Mesh)
		size := skin.Bounds()
		if size.Min.X < box.Min.X || size.Max.X > box.Max.X ||
			size.Min.Y < -1e-9 || size.Max.Y > box.Max.Y ||
			size.Min.Z < box.Min.Z || size.Max.Z > box.Max.Z {
			t.Errorf("%s runs %v to %v, outside %v to %v", one.Material.Name,
				size.Min, size.Max, box.Min, box.Max)
		}
		made = append(made, skin)
	}
	return made
}

// highest is how high a skin goes near a place on the floor.
func highest(skin *mesh.Mesh, x, z, near float64) float64 {
	most := 0.0
	for _, p := range skin.Points() {
		if maths.V(p.X-x, 0, p.Z-z).Len() < near {
			most = max(most, p.Y)
		}
	}
	return most
}

// lookingOut is the share of a skin's area that looks up or, for a skin of a
// bed's ring, away from the middle of the ring's stuffing.
func lookingOut(skin *mesh.Mesh, ring *vehiclePartSpec) float64 {
	good, all := 0.0, 0.0
	for i := range skin.FaceCount() {
		a, b, c := skin.Corners(i)
		out := b.Sub(a).Cross(c.Sub(a))
		way := maths.V(0, 1, 0)
		if ring != nil {
			thick := ring.DogBed.Ring / 2
			middle := bedRound(ring.Size[0]/2-thick, ring.Size[2]/2-thick,
				math.Atan2(a.X, a.Z))
			way = a.Sub(middle).Sub(maths.V(0, ring.Size[1]*.4, 0))
		}
		all += out.Len()
		if out.Dot(way) > 0 {
			good += out.Len()
		}
	}
	return good / all
}

// TestADogsBedIsLowInFrontAndHighBehind
//
//	tests: vehiclePartSpec.dogBed, vehicleDogBed.check
//	behaviour: the ring is about half as high in front as behind, the cushion is
//	lower than the ring all round and hollow in the middle, and every skin faces
//	the eye
//	ft:id=manufacture.vehicle_dog_bed.low_in_front
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestADogsBedIsLowInFrontAndHighBehind(t *testing.T) {
	made := bedPieces(t, smallBed())
	if len(made) != 4 {
		t.Fatalf("%d skins, want 4", len(made))
	}
	cloth, fleece, pad := made[0], made[2], made[3]
	front, back := highest(cloth, 0, .20, .05), highest(cloth, 0, -.20, .05)
	middle, side := highest(pad, 0, 0, .02), highest(pad, .11, 0, .02)
	t.Logf("%.3f in front, %.3f behind; the cushion %.3f in the middle and "+
		"%.3f at the side", front, back, middle, side)
	if front < .08 || front > .12 || back < .18 || back > .20 {
		t.Errorf("the ring is %.3f high in front and %.3f behind", front, back)
	}
	if middle > side-.008 || side > front {
		t.Errorf("the cushion is %.3f in the middle and %.3f at the side",
			middle, side)
	}
	if share := lookingOut(pad, nil); share < .97 {
		t.Errorf("%.2f of the cushion looks up", share)
	}
	ring := smallBed()
	for name, skin := range map[string]*mesh.Mesh{"cloth": cloth,
		"fleece": fleece} {
		if share := lookingOut(skin, &ring); share < .85 {
			t.Errorf("%.2f of the %s looks out of the ring", share, name)
		}
	}
}

// TestABedWithNoRoomIsRefused
//
//	tests: vehicleDogBed.check
//	behaviour: a ring that fills the bed, a front lower than the cushion, a
//	hollow through it, and no bed at all are errors
//	anti-test of: TestADogsBedIsLowInFrontAndHighBehind
//	ft:id=manufacture.vehicle_dog_bed.refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestABedWithNoRoomIsRefused(t *testing.T) {
	for name, spoil := range map[string]func(*vehiclePartSpec){
		"a ring that fills it": func(s *vehiclePartSpec) { s.DogBed.Ring = .2 },
		"a low front":          func(s *vehiclePartSpec) { s.DogBed.Front = .3 },
		"a hollow through it":  func(s *vehiclePartSpec) { s.DogBed.Slept = .1 },
		"nothing":              func(s *vehiclePartSpec) { s.DogBed = nil },
	} {
		spec := smallBed()
		spoil(&spec)
		if _, err := spec.checkDogBed(); err == nil {
			t.Errorf("a bed with %s was let through", name)
		}
	}
}
