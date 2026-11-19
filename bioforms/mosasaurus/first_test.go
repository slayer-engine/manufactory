package mosasaurus

import (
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
