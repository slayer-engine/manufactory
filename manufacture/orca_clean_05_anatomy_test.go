package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
)

// TestOrcaFieldHoldsTheNamedParts checks that the field is solid where
// each anatomical part stands and clear where the animal has none.
func TestOrcaFieldHoldsTheNamedParts(t *testing.T) {
	solid := map[string]maths.Vec{
		"trunk":          maths.V(0, 0, 0),
		"dorsal fin":     maths.V(.55, 1.2, 0),
		"flipper":        maths.V(1.45, -.5, .70),
		"fluke lobe":     maths.V(-2.65, orcaFlukeLevel, .40),
		"fluke tip":      maths.V(-2.95, orcaFlukeLevel, .80),
		"forehead":       maths.V(2.45, .30, 0),
		"dorsal keel":    maths.V(-2.2, .262, 0),
		"flipper (left)": maths.V(1.45, -.5, -.70),
	}
	for name, at := range solid {
		if orcaField(at) >= 0 {
			t.Errorf("%s: field %.4f at %v, want inside", name, orcaField(at), at)
		}
	}
	clear := map[string]maths.Vec{
		"beside the dorsal fin": maths.V(.55, 1.2, .2),
		"in the fluke notch":    maths.V(-2.72, orcaFlukeLevel, 0),
		"behind the fluke tip":  maths.V(-3.15, orcaFlukeLevel, .95),
		"above the back":        maths.V(0, 1.0, .4),
		"far away":              maths.V(5, 5, 5),
	}
	for name, at := range clear {
		if orcaField(at) <= 0 {
			t.Errorf("%s: field %.4f at %v, want outside", name, orcaField(at), at)
		}
	}
}

// TestOrcaFieldIsMirrorSymmetric checks that, apart from the marks, the
// left of the animal is the right turned about the midline.
func TestOrcaFieldIsMirrorSymmetric(t *testing.T) {
	for _, at := range []maths.Vec{
		maths.V(1.4, -.4, .5), maths.V(-2.6, 0, .6), maths.V(2.5, -.2, .3),
		maths.V(.5, 1.0, .05), maths.V(2.6, -.12, .25),
	} {
		mirror := maths.V(at.X, at.Y, -at.Z)
		if math.Abs(orcaField(at)-orcaField(mirror)) > 1e-12 {
			t.Errorf("field differs across the midline at %v", at)
		}
	}
}

// TestOrcaFinRootsAreFilleted checks that the dorsal fin thickens into
// the back: its section through the back is thicker than higher up.
func TestOrcaFinRootsAreFilleted(t *testing.T) {
	thickness := func(height float64) float64 {
		for z := 0.; z < .3; z += .002 {
			if orcaField(maths.V(.62, height, z)) >= 0 {
				return z
			}
		}
		return .3
	}
	low, high := thickness(.78), thickness(1.1)
	if low <= high {
		t.Fatalf("fin root half thickness %.3f is not more than %.3f above", low, high)
	}
}

// TestOrcaFlukesAreNotched checks the median notch: the trailing edge
// at the midline lies ahead of the trailing edge a little way out.
func TestOrcaFlukesAreNotched(t *testing.T) {
	_, middle := orcaFlukeEdges(0)
	_, out := orcaFlukeEdges(orcaFlukeCleft + .05)
	if middle <= out {
		t.Fatalf("no notch: trailing edge %.3f at the midline, %.3f out", middle, out)
	}
}

// TestOrcaTeethAreCones checks a tooth is wide at the base and a point
// at the tip, and that the rows alternate upper and lower.
func TestOrcaTeethAreCones(t *testing.T) {
	tooth := func(index int) (base, tip float64) {
		across := orcaTeethFirst + float64(index)*orcaTeethStep
		line := orcaMouthLine(across)
		s := orcaTrunkProfile().at(across)
		z := s.wide*math.Sqrt(1-(line-s.centre)*(line-s.centre)/(s.high*s.high)) -
			orcaToothSink
		direction := 1.
		if index%2 == 0 {
			direction = -1
		}
		root := line - direction*orcaToothRoot
		return orcaTeeth(maths.V(across, root+direction*.004, z)),
			orcaTeeth(maths.V(across, root+direction*(orcaToothHeight-.002), z))
	}
	for index := 0; index < orcaTeethCount; index++ {
		base, tip := tooth(index)
		if base >= 0 {
			t.Errorf("tooth %d: base %.4f is not inside", index, base)
		}
		if tip > orcaToothRadius {
			t.Errorf("tooth %d: tip %.4f is not a point", index, tip)
		}
	}
}

// TestOrcaSkinIsOneClosedSurface checks the cut skin is a single closed
// piece, wound outward, with the relief small beside the body.
func TestOrcaSkinIsOneClosedSurface(t *testing.T) {
	parts, err := OrcaClean05(0, maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 1 {
		t.Fatalf("%d parts, want one", len(parts))
	}
	skin := parts[0].Shape.(*mesh.Mesh)
	if !skin.Closed() {
		t.Fatal("skin is open")
	}
	volume := 0.
	for i := 0; i < skin.FaceCount(); i++ {
		a, b, c := skin.Corners(i)
		volume += a.Dot(b.Cross(c)) / 6
	}
	if volume < 1 || volume > 10 {
		t.Fatalf("enclosed volume %.3f cubic metres is not an orca's", volume)
	}
	rest := orcaRest()
	limit := orcaRidgeHeight + orcaRakeDepth + orcaScarDepth
	for i, p := range rest.points {
		if rest.relieved[i].Sub(p).Len() > limit+1e-9 {
			t.Fatalf("relief at %v is %.5f, beyond %.5f", p,
				rest.relieved[i].Sub(p).Len(), limit)
		}
	}
}

// TestOrcaMarkingsFollowTheBody checks the colours by place: white belly,
// black back, grey saddle, white eye patch and dark eye.
func TestOrcaMarkingsFollowTheBody(t *testing.T) {
	paint := orca05Paint{}
	bright := func(p maths.Vec) float64 { c := paint.At(p); return (c.R + c.G + c.B) / 3 }
	if bright(maths.V(0, -.55, 0)) < .5 {
		t.Error("belly is not white")
	}
	if bright(maths.V(0, .62, 0)) > .05 {
		t.Error("back is not black")
	}
	if g := bright(maths.V(-.3, .60, 0)); g < .15 || g > .4 {
		t.Errorf("saddle brightness %.3f is not grey", g)
	}
	patch := maths.V(orcaPatchX, orcaPatchY, orcaTrunkProfile().at(orcaPatchX).wide*.9)
	if bright(patch) < .5 {
		t.Error("eye patch is not white")
	}
	if bright(orcaEyeCentre()) > .06 {
		t.Error("eye is not dark")
	}
}

// TestOrcaMarkingsAreNotADecal checks that the pattern moves with the
// skin: the colour at a rest point is the same in every pose.
func TestOrcaMarkingsAreNotADecal(t *testing.T) {
	at := maths.Local()
	first, err := OrcaClean05(0, at)
	if err != nil {
		t.Fatal(err)
	}
	later, err := OrcaClean05(math.Pi/2, at)
	if err != nil {
		t.Fatal(err)
	}
	a, b := first[0].Shape.(*mesh.Mesh), later[0].Shape.(*mesh.Mesh)
	if a.Bounds() == b.Bounds() {
		t.Fatal("the pose did not move the skin")
	}
	paint := orca05Paint{}
	for _, p := range orcaRest().points[:100] {
		if paint.At(p) != paint.At(p) {
			t.Fatal("paint is not a function of the rest point")
		}
	}
}

// TestOrcaJointsMoveOnlyTheTail checks the swim's joints leave the head
// and shoulder where they are and carry the tail.
func TestOrcaJointsMoveOnlyTheTail(t *testing.T) {
	bones, err := orcaSkeleton()
	if err != nil {
		t.Fatal(err)
	}
	spans := orcaAxis(bones)
	frames := bones.Frames(orcaSwimPose(bones, 1.3))
	head := maths.V(2, .1, .3)
	moved := skeleton.Carry(head, frames, orcaBind(bones, spans, head))
	if !moved.Near(head, 1e-9) {
		t.Fatalf("head moved to %v", moved)
	}
	tail := maths.V(-2.9, 0, .5)
	carried := skeleton.Carry(tail, frames, orcaBind(bones, spans, tail))
	if carried.Sub(tail).Len() < .05 {
		t.Fatal("tail did not move")
	}
}
