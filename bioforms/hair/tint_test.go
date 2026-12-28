// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package hair

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// patch is a square of skin on the ground, a decimetre across.
func patch() Surface {
	return Surface{Points: []maths.Vec{maths.V(0, 0, 0), maths.V(0, 0, .1),
		maths.V(.1, 0, .1), maths.V(.1, 0, 0)}, Faces: [][3]int{{0, 1, 2}, {0, 2, 3}}}
}

// upright is a layer of hairs that stand straight up, in tones.
func upright(surface Surface, tint Tint, tones ...*thing.Material) Layer {
	return Layer{Seed: 1, Density: 2000, Segments: 4, Sides: 3, Tones: tones,
		Profile: func(site Site) Strand {
			var places []maths.Vec
			for i := range 4 {
				places = append(places, site.Point.Add(maths.V(0, .01*float64(i+1), 0)))
			}
			return Strand{Coverage: 1, Flow: maths.XAxis, Length: .04, Radius: .0002,
				Course: surface.Along(site, places, len(places)), Tint: tint}
		}}
}

// grown is what a layer grows on a skin that has been moved to points.
func grown(t *testing.T, surface Surface, layer Layer, points []maths.Vec) []thing.Thing {
	t.Helper()
	groom, err := New(surface, []Layer{layer})
	if err != nil {
		t.Fatal(err)
	}
	made, err := groom.At(points)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestAStrandOfTonesIsDrawnInPieces
//
//	tests: Groom.At
//	behaviour: a hair of three tones is three things, the lowest of the first
//	  tone, and nothing of it is lost or drawn twice
//	ft:id=bioforms.hair.a_strand_of_tones_is_drawn_in_pieces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStrandOfTonesIsDrawnInPieces(t *testing.T) {
	skin := patch()
	dark, plain, pale := &thing.Material{Name: "dark"},
		&thing.Material{Name: "plain"}, &thing.Material{Name: "pale"}
	whole := grown(t, skin, upright(skin, Tint{}, plain), skin.Points)
	split := grown(t, skin, upright(skin, Tint{Root: 0, Length: 1, End: 2,
		Grown: .25, Dipped: .75}, dark, plain, pale), skin.Points)
	if len(whole) != 1 || len(split) != 3 {
		t.Fatalf("one tone is %d things and three are %d", len(whole), len(split))
	}
	faces := 0
	for i, name := range []string{"dark", "plain", "pale"} {
		shape := split[i].Shape.(*mesh.Mesh)
		faces += shape.FaceCount()
		low := shape.Bounds().Min.Y
		if split[i].Material.Name != name || math.Abs(low-[]float64{0, .01, .03}[i]) > 1e-3 {
			t.Errorf("%s begins %.3f m up", split[i].Material.Name, low)
		}
	}
	if want := whole[0].Shape.(*mesh.Mesh).FaceCount(); faces != want {
		t.Errorf("the pieces have %d faces and the whole %d", faces, want)
	}
}

// TestAToneNobodyMixedIsRefused
//
//	tests: New
//	behaviour: a strand may not ask for a tone its layer has not got, or change
//	  past its own end, and a layer may not have a tone that is nothing
//	anti-test of: TestAStrandOfTonesIsDrawnInPieces
//	ft:id=bioforms.hair.a_tone_nobody_mixed_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAToneNobodyMixedIsRefused(t *testing.T) {
	skin, plain := patch(), &thing.Material{Name: "plain"}
	for name, wrong := range map[string]Layer{
		"a third of two":  upright(skin, Tint{End: 2}, plain, plain),
		"less than none":  upright(skin, Tint{Root: -1}, plain),
		"past the end":    upright(skin, Tint{Dipped: 1.5}, plain),
		"nothing at all":  upright(skin, Tint{}, plain, nil),
		"no tones at all": upright(skin, Tint{}),
		"one from no tone": {Profile: upright(skin, Tint{Length: 1}).Profile,
			Material: plain, Density: 2000, Segments: 4, Sides: 3},
	} {
		if _, err := New(skin, []Layer{wrong}); err == nil {
			t.Errorf("%s was taken", name)
		}
	}
}

// TestAStrandGoesWhereItIsTold
//
//	tests: Surface.Along
//	behaviour: hair along given places goes there, and when its skin is tipped
//	  over it goes over with it, whole
//	ft:id=bioforms.hair.a_strand_goes_where_it_is_told
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAStrandGoesWhereItIsTold(t *testing.T) {
	skin, plain := patch(), &thing.Material{Name: "plain"}
	layer := upright(skin, Tint{}, plain)
	still := grown(t, skin, layer, skin.Points)[0].Shape.(*mesh.Mesh).Bounds()
	if math.Abs(still.Max.Y-.04) > 1e-6 {
		t.Errorf("it stands %.4f m high and not 0.04", still.Max.Y)
	}
	tip := maths.Rotation(maths.ZAxis, -math.Pi/2)
	var tipped []maths.Vec
	for _, point := range skin.Points {
		tipped = append(tipped, tip.Out(point))
	}
	over := grown(t, skin, layer, tipped)[0].Shape.(*mesh.Mesh).Bounds()
	if math.Abs(over.Max.X-.04) > 1e-6 || over.Max.Y > 1e-3 {
		t.Errorf("tipped to the side it reaches %v", over.Max)
	}
	layer.Segments = 5
	if _, err := New(skin, []Layer{layer}); err == nil {
		t.Error("five pieces were made of four places")
	}
}
