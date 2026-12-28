package manufacture

import (
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/scrith/mesh"
)

// canvasStands is how far a picture's paint stands off its cloth, in metres.
func canvasStands(t *testing.T, name string, wide float64) float64 {
	t.Helper()
	_, tall, err := readCanvas(name)
	if err != nil {
		t.Fatal(err)
	}
	spec := vehiclePartSpec{Name: "picture", Shape: "canvas", Picture: name, Glow: 1, Size: [3]float64{wide, wide * tall, 0}}
	b := &showcaseBuild{}
	if err := spec.canvas(b); err != nil {
		t.Fatal(err)
	}
	most := 0.0
	for _, one := range b.object.native {
		most = max(most, one.Shape.(*mesh.Mesh).Bounds().Max.Z)
	}
	return most
}

// TestPaintLiesInsideItsFrame: no picture's paint stands more than a thick
// impasto off its cloth, however many strokes were laid.
//
//	tests: vehiclePartSpec.canvas, readCanvas
//	behaviour: no packaged picture has paint standing more than a thick impasto off its cloth
//	added: 2026-12-23
func TestPaintLiesInsideItsFrame(t *testing.T) {
	t.Parallel()
	files, err := canvases.ReadDir("canvases")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(file.Name(), ".txt.gz")
		stands := canvasStands(t, name, 1.02)
		t.Logf("%s stands %.1f mm", name, stands*1000)
		if stands > canvasDeep*1.001 {
			t.Errorf("%s stands %.1f mm off its cloth", name, stands*1000)
		}
	}
}

// TestPressingKeepsTheOrderOfStrokes: of two heights at one place, the higher
// stays the higher, all the way through a deep pile.
//
//	tests: wetPaint.swell, wetPaint.pressed
//	behaviour: through a deep pile of paint a higher point stays higher after pressing
//	added: 2026-12-23
func TestPressingKeepsTheOrderOfStrokes(t *testing.T) {
	paint := newWetPaint(1, .6)
	for i := range paint.height {
		paint.height[i] = .05 + .03*float64(i%paint.wide)/float64(paint.wide)
	}
	swell := paint.swell()
	last := -1.0
	for k := range 200 {
		here := swell.pressed(maths.V(.4, .3, float64(k)*5e-4))
		if here <= last || here < 0 || here > canvasDeep {
			t.Fatalf("paint at %.1f mm is pressed to %.5f mm, after %.5f", float64(k)*.5, here*1000, last*1000)
		}
		last = here
	}
}

// TestPressingTakesOutTheSwell is the anti-test: the same small ridge stands as
// proud on a deep pile as on a shallow one.
//
//	tests: wetPaint.swell, wetPaint.pressed
//	behaviour: a small ridge stands as proud after pressing on a deep pile as on a shallow one
//	added: 2026-12-23
func TestPressingTakesOutTheSwell(t *testing.T) {
	ridge := func(deep float64) float64 {
		paint := newWetPaint(1, .6)
		for i := range paint.height {
			paint.height[i] = deep
		}
		swell := paint.swell()
		return swell.pressed(maths.V(.5, .3, deep+5e-4)) - swell.pressed(maths.V(.5, .3, deep))
	}
	thin, thick := ridge(.002), ridge(.110)
	t.Logf("%.3f mm on a thin pile, %.3f on a deep one", thin*1000, thick*1000)
	if thin < 3e-4 || thin-thick > 1e-9 || thick-thin > 1e-9 {
		t.Errorf("a ridge of 0.5 mm is %.3f mm on a thin pile and %.3f on a deep one", thin*1000, thick*1000)
	}
}
