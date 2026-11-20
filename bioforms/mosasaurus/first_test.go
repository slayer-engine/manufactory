package mosasaurus

import (
	"github.com/janearc/slayer/maths"
	"math"
	"testing"
)

func TestFirstClosedInMotion(t *testing.T) {
	for i := 0; i <= 24; i++ {
		skin, err := First(.4 * math.Sin(2*math.Pi*float64(i)/24))
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("open at %d", i)
		}
	}
}
func TestSecondClosedInMotion(t *testing.T) {
	for i := 0; i <= 16; i++ {
		skin, err := Second(.4 * math.Sin(2*math.Pi*float64(i)/16))
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("open at %d", i)
		}
	}
}
func TestThirdClosedInMotion(t *testing.T) {
	for i := 0; i <= 16; i++ {
		skin, err := Third(2*math.Pi*float64(i)/16, .4)
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("open at %d", i)
		}
		if i == 0 {
			requireConnected(t, skin)
		}
	}
}
func TestThirdWaveLoopsAndHeadStaysStill(t *testing.T) {
	for _, x := range []float64{-6, -4, -2, 4} {
		p := maths.V(x, .2, .1)
		a := ThirdLandmark(p, 0, .4)
		b := ThirdLandmark(p, 2*math.Pi, .4)
		if !a.Near(b, 1e-9) {
			t.Fatalf("wave fails loop at %g: %v %v", x, a, b)
		}
	}
	p := maths.V(4, .2, .1)
	if !ThirdLandmark(p, 1, .4).Near(p, 1e-9) {
		t.Fatal("head attachment drifted")
	}
}
func TestFourthClosedInMotion(t *testing.T) {
	for i := 0; i <= 16; i++ {
		skin, err := Fourth(2*math.Pi*float64(i)/16, .4)
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("open at %d", i)
		}
		if i == 0 {
			requireConnected(t, skin)
		}
	}
}
func TestFifthClosedInMotion(t *testing.T) {
	for i := 0; i <= 16; i++ {
		skin, err := Fifth(2*math.Pi*float64(i)/16, .4)
		if err != nil {
			t.Fatal(i, err)
		}
		if !skin.Closed() {
			t.Fatalf("open at %d", i)
		}
		if i == 0 {
			requireConnected(t, skin)
		}
	}
}
func TestFifthWaveLoopsAndFaceRoots(t *testing.T) {
	for _, x := range []float64{-6, -4, -2, 4} {
		p := maths.V(x, .2, .1)
		if !FifthLandmark(p, 0, .4).Near(FifthLandmark(p, 2*math.Pi, .4), 1e-9) {
			t.Fatalf("wave does not loop at %g", x)
		}
	}
	for _, side := range []float64{-1, 1} {
		for i := 0; i <= 9; i++ {
			x := 2.7 + float64(i)*.2
			p := FifthFaceSurface(x, -.12, side)
			if math.Abs(fifthField(p)) > .01 {
				t.Fatalf("mouth root not on field: %v field %g", p, fifthField(p))
			}
		}
	}
}
