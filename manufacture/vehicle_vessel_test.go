package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/larder"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

func testVessel(form, holds string) vehiclePartSpec {
	return vehiclePartSpec{Name: "vessel", Shape: "vessel", Seed: 5, Vessel: &vehicleVessel{Form: form, Holds: holds}}
}

func drawnVessel(t *testing.T, spec vehiclePartSpec) map[string]thing.Thing {
	t.Helper()
	b := &showcaseBuild{}
	if err := spec.vessel(b); err != nil {
		t.Fatal(err)
	}
	made := map[string]thing.Thing{}
	for _, one := range b.object.native {
		made[one.Material.Name] = one
	}
	return made
}

// lineVolume is what a line of [radius, y] holds once it is turned.
func lineVolume(line [][2]float64) float64 {
	volume := 0.
	for i := range len(line) - 1 {
		p, q := line[i], line[i+1]
		volume += math.Pi / 3 * (q[1] - p[1]) * (p[0]*p[0] + p[0]*q[0] + q[0]*q[0])
	}
	return volume
}

// stowedVessel makes a vessel with something in it and says what is out of its
// box.
func stowedVessel(t *testing.T, form, holds string) {
	t.Helper()
	spec := testVessel(form, holds)
	box, err := spec.checkVessel()
	if err != nil {
		t.Fatal(err)
	}
	for name, one := range drawnVessel(t, spec) {
		skin := one.Shape.(*mesh.Mesh).Bounds()
		if skin.Min.X < box.Min.X || skin.Min.Y < box.Min.Y ||
			skin.Max.X > box.Max.X || skin.Max.Y > box.Max.Y {
			t.Errorf("%s of %s: %s runs %v, out of %v", form, holds, name,
				skin, box)
		}
	}
}

// TestEveryVesselHoldsEverything: each form can be made with fruit in it, and
// each thing there is can be put in a jar, and stays in the box it gives. What
// is dry is refused.
//
//	tests: vehiclePartSpec.checkVessel, vehiclePartSpec.vessel, vessels
//	behaviour: every form and content is made inside its box, and a jar of something dry is refused
//	added: 2026-12-23
func TestEveryVesselHoldsEverything(t *testing.T) {
	t.Parallel()
	book, err := vessels()
	if err != nil {
		t.Fatal(err)
	}
	for form := range book.Forms {
		stowedVessel(t, form, "cherries")
	}
	for holds, inside := range book.Contents {
		if inside.Index == 0 {
			if _, err := testVessel("jar", holds).checkVessel(); err == nil {
				t.Errorf("a jar takes %s, which is dry", holds)
			}
			continue
		}
		stowedVessel(t, "squat-jar", holds)
	}
	t.Logf("%d forms of %d things", len(book.Forms), len(book.Contents))
}

// TestABottleHoldsABottleful: a claret bottle full to its neck holds three
// quarters of a litre, near enough, and a pound jar about a third of one.
//
//	tests: vehicleVessel.read, vesselForm.liquidLine
//	behaviour: three shapes of bottle and a jar, filled, each hold as many litres as they should
//	added: 2026-12-23
func TestABottleHoldsABottleful(t *testing.T) {
	for name, want := range map[string][2]float64{"claret": {.60, .85}, "champagne": {.65, .95}, "swing-top": {.80, 1.20}, "jar": {.22, .36}} {
		form, _, _, err := vehicleVessel{Form: name}.read()
		if err != nil {
			t.Fatal(err)
		}
		litres := 1000 * lineVolume(form.liquidLine(form.Foot+(form.high()-form.Foot)*form.Full))
		t.Logf("%s: %.2f l", name, litres)
		if !(litres >= want[0] && litres <= want[1]) {
			t.Errorf("a %s holds %.2f l, not %.2f to %.2f", name, litres, want[0], want[1])
		}
	}
}

// TestLiquidTouchesTheGlass: the liquid runs into the wall and not through it,
// so there is no skin of air between them.
//
//	tests: vesselForm.liquidLine, vesselForm.hollow, vesselForm.out
//	behaviour: the edge of the liquid lies between the inner and outer faces of the glass
//	added: 2026-12-23
func TestLiquidTouchesTheGlass(t *testing.T) {
	form, _, _, err := vehicleVessel{Form: "claret"}.read()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range form.liquidLine(.2) {
		if p[0] == 0 || p[1] < form.Foot+.007 {
			continue
		}
		if in, out := form.hollow(p[1]), form.out(p[1]); !(p[0] > in && p[0] < out) {
			t.Errorf("at %.3f m the liquid is %.4f m out, the glass %.4f to %.4f", p[1], p[0], in, out)
		}
	}
}

// TestWhatIsInItStaysInIt: no berry or strip of peel comes through the glass or
// up out of the liquid.
//
//	tests: larder.Fill, vesselForm.hollow
//	behaviour: kimchi packed in a jar stays inside the glass and under the level, some of it on the glass
//	added: 2026-12-23
func TestWhatIsInItStaysInIt(t *testing.T) {
	form, inside, _, err := vehicleVessel{Form: "crock-jar",
		Holds: "kimchi"}.read()
	if err != nil {
		t.Fatal(err)
	}
	const level = .12
	made, err := larder.Fill("kimchi", inside.Bits,
		larder.RoundCell(form.Foot, level, form.hollow), 3)
	if err != nil {
		t.Fatal(err)
	}
	pressed, all := 0, 0
	for _, one := range made {
		for _, p := range one.Shape.(*mesh.Mesh).Points() {
			gap := form.hollow(p.Y) - math.Hypot(p.X, p.Z)
			if !(gap >= .0003) || p.Y > level || p.Y < form.Foot {
				t.Fatalf("%s is at %v, %.4f m from the glass",
					one.Material.Name, p, gap)
			}
			all++
			if gap < .0025 {
				pressed++
			}
		}
	}
	if pressed*20 < all {
		t.Errorf("%d of %d places are on the glass: it is not packed",
			pressed, all)
	}
}

// turnedLeast is the most a mesh's own normals turn from its faces, as a
// cosine.
func turnedLeast(skin *mesh.Mesh) float64 {
	least := 1.0
	for i := range skin.FaceCount() {
		a, b, c := skin.Corners(i)
		flat := b.Sub(a).Cross(c.Sub(a)).Unit()
		normals, _ := skin.CornerNormals(i)
		for _, normal := range normals {
			least = min(least, normal.Dot(flat))
		}
	}
	return least
}

// TestGlassIsShadedRound: a bottle's skin turns from flat to flat as a curve
// does, and keeps its edges. The anti-test is the mesh with no normals of its
// own, which is what bottles were: every flat of it shows.
//
//	tests: lathed
//	behaviour: a turned skin is smooth with normals near its faces, and a bare mesh is not smooth
//	added: 2026-12-23
func TestGlassIsShadedRound(t *testing.T) {
	line := [][2]float64{{0, 0}, {.04, 0}, {.04, .2}, {0, .2}}
	round, err := lathed(line, 48, math.Inf(-1))
	if err != nil {
		t.Fatal(err)
	}
	turned := turnedLeast(round)
	if !round.Smooth() || turned > .9999 || turned < .99 {
		t.Errorf("round %v, its normals within %.5f of its faces",
			round.Smooth(), turned)
	}
	bare, err := mesh.New(round.Points(), round.Faces(), nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if bare.Smooth() {
		t.Error("a mesh with no normals says it is round: this can go")
	}
}

// TestFillingItMoreFillsIt, and the anti-test: with nothing in it there is glass
// and a closure and no more.
//
//	tests: vehiclePartSpec.vessel
//	behaviour: filling a bottle further raises the wine, and an empty one is only two things
//	added: 2026-12-23
func TestFillingItMoreFillsIt(t *testing.T) {
	tall := func(full float64) float64 {
		spec := testVessel("claret", "red-wine")
		spec.Vessel.Full = full
		return drawnVessel(t, spec)["red-wine"].Shape.(*mesh.Mesh).Bounds().Max.Y
	}
	if low, high := tall(.3), tall(.6); !(high-low >= .07) {
		t.Errorf("filled to .3 it is %.3f m deep, to .6 %.3f", low, high)
	}
	if made := drawnVessel(t, testVessel("claret", "")); len(made) != 2 {
		t.Errorf("an empty bottle is %d things", len(made))
	}
}

// TestTheSkinsFaceOut: light bends the wrong way in a skin that is inside out.
//
//	tests: vesselForm.glassLine, lathed
//	behaviour: the glass encloses a volume above nought, and a turned side faces outward
//	added: 2026-12-23
func TestTheSkinsFaceOut(t *testing.T) {
	form, _, _, err := vehicleVessel{Form: "jar"}.read()
	if err != nil {
		t.Fatal(err)
	}
	if v := lineVolume(form.glassLine()); v <= 0 {
		t.Errorf("the glass is %.6f m³", v)
	}
	shape, err := lathed([][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}}, 48,
		math.Inf(-1))
	if err != nil {
		t.Fatal(err)
	}
	hit := false
	for i := range shape.FaceCount() {
		a, b, c := shape.Corners(i)
		if out := b.Sub(a).Cross(c.Sub(a)); math.Abs(a.Y-b.Y) < 1e-9 && a.Y == 0 && c.Y > 0 {
			hit = true
			if out.Dot(maths.V(a.X, 0, a.Z)) <= 0 {
				t.Fatal("a turned side faces in")
			}
		}
	}
	if !hit {
		t.Error("no side was looked at")
	}
}

// TestAWrongNameSaysTheRightOnes: whoever writes one cannot see it, so the
// error has to say what there is.
//
//	tests: vehiclePartSpec.checkVessel
//	behaviour: an unknown form or content is refused with the names there are
//	added: 2026-12-23
func TestAWrongNameSaysTheRightOnes(t *testing.T) {
	_, err := testVessel("bucket", "").checkVessel()
	if err == nil || !strings.Contains(err.Error(), "swing-top") {
		t.Errorf("a bucket: %v", err)
	}
	_, err = testVessel("jar", "gravel").checkVessel()
	if err == nil || !strings.Contains(err.Error(), "marmalade") {
		t.Errorf("a jar of gravel: %v", err)
	}
}

// TestNoTwoLiquidsBendLightAlike: slayer knows one clear thing from another by
// its index, and refuses a picture with two that share one.
//
//	tests: vessels
//	behaviour: each liquid and glass has a refractive index of its own, between 1.3 and 1.6
//	added: 2026-12-23
func TestNoTwoLiquidsBendLightAlike(t *testing.T) {
	book, err := vessels()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[float64]string{}
	check := func(name string, index float64) {
		if !(index > 1.3 && index < 1.6) {
			t.Errorf("%s has index %v", name, index)
		}
		if other, taken := seen[index]; taken {
			t.Errorf("%s and %s both have index %v", name, other, index)
		}
		seen[index] = name
	}
	for name, one := range book.Contents {
		if one.Index != 0 { // nought is dry
			check(name, one.Index)
		}
	}
	for name, one := range book.Glasses {
		check(name, one.Index)
	}
}

// TestACloudyBottleLiesDown
//
//	tests: lathed, glassPile.broad
//	behaviour: a bottle of cloudy mead can be made lying as well as standing,
//	  and what is left out of it is only faces that are lines
//	ft:id=manufacture.vehicle_vessel.a_cloudy_bottle_lies_down
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACloudyBottleLiesDown(t *testing.T) {
	for _, lying := range []bool{false, true} {
		spec := testVessel("swing-top", "mead-cloudy")
		spec.Vessel.Lying, spec.Vessel.Sides = lying, 48
		if len(drawnVessel(t, spec)) < 2 {
			t.Errorf("lying %v, there is nothing in the bottle", lying)
		}
	}
	pile := glassPile{corners: []maths.Vec{{}, maths.V(.01, 0, 0),
		maths.V(.02, 0, 0), maths.V(0, .01, 0)},
		faces: [][3]int{{0, 1, 2}, {0, 1, 3}}}
	if broad := pile.broad(); len(broad) != 1 || broad[0] != [3]int{0, 1, 3} {
		t.Errorf("of a line and a face, %v were kept", broad)
	}
}

// TestALyingBottleWetsItsCork: laid down, the wine reaches the cork and is flat
// on top; the anti-test is the same bottle stood up, which does neither.
//
//	tests: vehiclePartSpec.vessel, vesselForm.high
//	behaviour: wine in a lying bottle reaches the cork and is flat on top, unlike in a standing one
//	added: 2026-12-23
func TestALyingBottleWetsItsCork(t *testing.T) {
	stood, laid := testVessel("claret", "red-wine"), testVessel("claret", "red-wine")
	laid.Vessel.Lying = true
	form, _, _, err := laid.Vessel.read()
	if err != nil {
		t.Fatal(err)
	}
	cork := form.high() - vesselCork
	up := drawnVessel(t, stood)["red-wine"].Shape.(*mesh.Mesh).Bounds()
	down := drawnVessel(t, laid)["red-wine"].Shape.(*mesh.Mesh).Bounds()
	if math.Abs(down.Max.Y-cork) > 1e-9 || up.Max.Y > cork-.005 {
		t.Errorf("the cork is at %.3f m; lying the wine reaches %.3f, standing %.3f", cork, down.Max.Y, up.Max.Y)
	}
	if top := -down.Min.Z; !(top < .85*down.Max.Z) {
		t.Errorf("lying, the wine is %.4f m deep over the middle and %.4f under it", top, down.Max.Z)
	}
	if math.Abs(up.Min.Z+up.Max.Z) > 1e-6 {
		t.Errorf("standing, the wine leans: %.4f to %.4f", up.Min.Z, up.Max.Z)
	}
}
